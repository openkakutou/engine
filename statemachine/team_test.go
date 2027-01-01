package statemachine

import (
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// bytecode.go:7597-7605, 8849-8856, 14639: 0 is neutral (-1), 1 and 2
// the teams (0 and 1), anything else no side.
func TestTeamSideParam_MapsZeroToTwoOntoNeutralAndTheTeams(t *testing.T) {
	cases := []struct {
		raw   string
		side  match.Side
		valid bool
	}{
		{"0", -1, true}, {"1", match.SideP1, true}, {"2", match.SideP2, true},
		{"3", 0, false}, {"-1", 0, false}, {"1 + 1", match.SideP2, true},
	}
	for _, tc := range cases {
		ctx := evaluator.Context{}
		side, valid, err := TeamSideParam(tc.raw, &ctx)
		if err != nil || side != tc.side || valid != tc.valid {
			t.Errorf("TeamSideParam(%q) = %v, %v, %v, want %v, %v", tc.raw, side, valid, err, tc.side, tc.valid)
		}
	}
	if _, _, err := TeamSideParam("nosuchtrigger", &evaluator.Context{}); err == nil {
		t.Error("TeamSideParam of an unknown trigger returned no error")
	}
}

func TestModifyPlayer_TeamSide_ChangesTheFightersSideAndIgnoresOtherNumbers(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want match.Side
	}{{"2", match.SideP2}, {"0", -1}, {"1", match.SideP1}, {"3", match.SideP1}, {"-1", match.SideP1}} {
		ctx := evaluator.Context{}
		run(t, &ctx, "ModifyPlayer", map[string]string{"teamside": tc.raw})
		if ctx.Side != tc.want {
			t.Errorf("ModifyPlayer teamside = %s: Side %v, want %v", tc.raw, ctx.Side, tc.want)
		}
	}
	ctx := evaluator.Context{FighterState: match.FighterState{Side: match.SideP2}}
	run(t, &ctx, "ModifyPlayer", map[string]string{})
	if ctx.Side != match.SideP2 {
		t.Errorf("ModifyPlayer without teamside changed the side to %v", ctx.Side)
	}
}

func TestGetHitVarSet_TeamSide_IsReadBackByGetHitVar(t *testing.T) {
	ctx := evaluator.Context{}
	read := func() float64 {
		v, err := evaluator.Evaluate("GetHitVar(teamside)", ctx)
		if err != nil {
			t.Fatal(err)
		}
		return v.Float()
	}
	if got := read(); got != -1 {
		t.Errorf("GetHitVar(teamside) before any hit = %v, want -1 (ghv.teamside -2, char.go:1224)", got)
	}
	run(t, &ctx, "GetHitVarSet", map[string]string{"teamside": "2"})
	if got := read(); got != 2 {
		t.Errorf("GetHitVar(teamside) after GetHitVarSet teamside = 2: %v, want 2", got)
	}
	run(t, &ctx, "GetHitVarSet", map[string]string{"teamside": "0"})
	if got := read(); got != 0 {
		t.Errorf("GetHitVar(teamside) after GetHitVarSet teamside = 0: %v, want 0", got)
	}
}

// getHitVarSet.Run (v1.0.0, bytecode.go:14780-14781): chainid is the hit id of ghv, which GetHitVar(chainid) reads.
func TestGetHitVarSet_ChainID_IsReadBackByGetHitVar(t *testing.T) {
	ctx := evaluator.Context{}
	run(t, &ctx, "GetHitVarSet", map[string]string{"chainid": "42"})
	v, err := evaluator.Evaluate("GetHitVar(chainid)", ctx)
	if err != nil {
		t.Fatal(err)
	}
	if v.Int() != 42 || ctx.GetHit.HitID != 42 {
		t.Errorf("GetHitVar(chainid) = %v and the hit id %d, want 42 and 42", v, ctx.GetHit.HitID)
	}
	if len(ctx.Unsupported) != 0 {
		t.Errorf("reported unsupported: %v", ctx.Unsupported)
	}
}

func TestProjectile_TeamSide_IsTheThrowersUnlessGiven(t *testing.T) {
	for _, tc := range []struct {
		params map[string]string
		want   match.Side
	}{
		{map[string]string{}, match.SideP2},
		{map[string]string{"teamside": "1"}, match.SideP1},
		{map[string]string{"teamside": "0"}, -1},
		{map[string]string{"teamside": "5"}, match.SideP2},
	} {
		ctx := evaluator.Context{FighterState: match.FighterState{Side: match.SideP2}}
		tc.params["projanim"] = "100"
		run(t, &ctx, "Projectile", tc.params)
		if spawns := spawnsOf(&ctx); len(spawns) != 1 || spawns[0].TeamSide != tc.want {
			t.Errorf("Projectile %v: spawns %+v, want one with TeamSide %v", tc.params, spawns, tc.want)
		}
	}
}

// The life max the match gives (system.go:4342-4398) caps LifeAdd and LifeSet
// in place of the character's [Data] life.
func TestLifeSet_WithAMatchLifeMax_StopsThere(t *testing.T) {
	ctx := evaluator.Context{LifeMax: 750}
	ctx.Health = 100
	run(t, &ctx, "LifeSet", map[string]string{"value": "5000"})
	if ctx.Health != 750 {
		t.Errorf("Health = %d, want 750", ctx.Health)
	}
	ctx.Health = 700
	run(t, &ctx, "LifeAdd", map[string]string{"value": "500"})
	if ctx.Health != 750 {
		t.Errorf("Health after LifeAdd = %d, want 750", ctx.Health)
	}
}

func TestModifyPlayerAndGetHitVarSet_ParametersTheyDoNotRead_AreReportedUnsupported(t *testing.T) {
	for typ, unread := range map[string]string{"ModifyPlayer": "displayname", "GetHitVarSet": "airtype"} {
		ctx := evaluator.Context{}
		_, err := ApplyController(cns.Controller{Type: typ, Parameters: map[string]string{"teamside": "1", unread: "500", "redirectid": "56", "persistent": "0"}}, &ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		want := []string{strings.ToLower(typ) + ":" + unread}
		if !slices.Equal(ctx.Unsupported, want) {
			t.Errorf("%s: Unsupported = %v, want %v (teamside and redirectid are read, persistent is the state machine's)", typ, ctx.Unsupported, want)
		}
	}
}

func TestModifyPlayer_OnlyTeamSide_ReportsNothing(t *testing.T) {
	ctx := evaluator.Context{}
	if _, err := ApplyController(cns.Controller{Type: "ModifyPlayer", Parameters: map[string]string{"teamside": "2"}}, &ctx, nil); err != nil {
		t.Fatal(err)
	}
	if len(ctx.Unsupported) != 0 {
		t.Errorf("Unsupported = %v, want none", ctx.Unsupported)
	}
}

// A ModifyPlayer that changes the teamside of a char that is no player type clears that char's lists alone (v1.0.0,
// bytecode.go:14639-14648): the runner keeps its P2. One that changes a player's, or its own, makes the runner choose again.
func TestApplyModifyPlayer_TheRunnerChoosesItsP2AgainForAPlayerOrItself(t *testing.T) {
	ctrl := cns.Controller{Type: "ModifyPlayer", Parameters: map[string]string{"teamside": "2"}}
	helper := func() *evaluator.Context { return &evaluator.Context{IsHelper: true} }
	player := func() *evaluator.Context { return &evaluator.Context{} }
	for name, c := range map[string]struct {
		on   func() *evaluator.Context
		self bool
		want int
	}{
		"a helper that is not a player type": {helper, false, 0},
		"a player":                           {player, false, 1},
		"the runner itself, a helper":        {helper, true, 1},
	} {
		t.Run(name, func(t *testing.T) {
			calls := 0
			runner := &evaluator.Context{IsHelper: true}
			runner.SidesChanged = func(*evaluator.Context) { calls++ }
			on := c.on()
			if c.self {
				on = runner
			}
			if err := applyModifyPlayer(ctrl, runner, on); err != nil {
				t.Fatal(err)
			}
			if calls != c.want {
				t.Errorf("SidesChanged called %d times, want %d", calls, c.want)
			}
		})
	}
}

// ModifyPlayer powermax is the fighter's largest power from then on, below 0 it is 0, and the power it holds
// is clamped to it at once (v1.0.0, bytecode.go:14618-14624); a later PowerAdd stops there (setPower, char.go:8796-8807).
func TestModifyPlayer_PowerMax_IsTheLargestPowerFromThenOn(t *testing.T) {
	ctx := evaluator.Context{}
	ctx.Power = 800
	run(t, &ctx, "ModifyPlayer", map[string]string{"powermax": "500"})
	if ctx.PowerMax() != 500 || ctx.Power != 500 {
		t.Errorf("after powermax 500: PowerMax %d, Power %d, want 500 and 500", ctx.PowerMax(), ctx.Power)
	}
	ctx.Power = 100
	run(t, &ctx, "PowerAdd", map[string]string{"value": "1000"})
	if ctx.Power != 500 {
		t.Errorf("PowerAdd 1000 under powermax 500: Power %d, want 500", ctx.Power)
	}
	run(t, &ctx, "ModifyPlayer", map[string]string{"powermax": "-20"})
	if ctx.PowerMax() != 0 || ctx.Power != 0 {
		t.Errorf("after powermax -20: PowerMax %d, Power %d, want 0 and 0", ctx.PowerMax(), ctx.Power)
	}
}
