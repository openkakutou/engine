package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

func fullStun() evaluator.Stun {
	return evaluator.Stun{CountsDizzyPoints: true, CountsGuardPoints: true,
		DizzyPoints: 1000, DizzyPointsMax: 1000, GuardPoints: 1000, GuardPointsMax: 1000}
}

// Defaults and scale: v1.0.0, char.go:930-960 and 11352-11371; the constants 1.8, 1.5, 0 and -0.33 of a character that
// writes none.
func TestNoteStunPoints(t *testing.T) {
	for _, c := range []struct {
		name                 string
		attr                 string
		params               map[string]string
		guarded              bool
		attacker             evaluator.AttackMuls
		wantDizzy, wantGuard int
	}{
		{"a hit of 40 takes 72 dizzy points", "S, NA", map[string]string{"damage": "40, 8"}, false, evaluator.AttackMuls{}, 72, 0},
		{"a guard takes 60 guard points, from the damage of the hit", "S, NA", map[string]string{"damage": "40, 8"}, true, evaluator.AttackMuls{}, 0, 60},
		{"a hyper takes no dizzy points", "S, HA", map[string]string{"damage": "100"}, false, evaluator.AttackMuls{}, 0, 0},
		{"a hyper guarded gives guard points back", "S, HA", map[string]string{"damage": "100"}, true, evaluator.AttackMuls{}, 0, -33},
		{"written", "S, NA", map[string]string{"damage": "40", "dizzypoints": "5", "guardpoints": "7"}, false, evaluator.AttackMuls{}, 5, 0},
		{"written, guarded", "S, NA", map[string]string{"damage": "40", "dizzypoints": "5", "guardpoints": "7"}, true, evaluator.AttackMuls{}, 0, 7},
		{"AttackMulSet's dizzypoints", "S, NA", map[string]string{"damage": "40"}, false,
			evaluator.AttackMuls{AttackMul: 3, HasAttackMul: true, AttackMulDizzyPoints: 2, HasAttackMulDizzyPoints: true}, 144, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			attacker := evaluator.Context{AttackMuls: c.attacker}
			defender := evaluator.Context{Stun: fullStun()}
			params := combat.ParseHitDef(c.params)
			params.Attr, _ = evaluator.ParseAttr(c.attr, true)
			noteStunPoints(&defender, &attacker, &params, c.params, c.guarded)
			if defender.PendingDizzyPoints != c.wantDizzy || defender.PendingGuardPoints != c.wantGuard {
				t.Errorf("pending %d dizzy and %d guard points, want %d and %d",
					defender.PendingDizzyPoints, defender.PendingGuardPoints, c.wantDizzy, c.wantGuard)
			}
		})
	}
}

func TestNoteStunPoints_NoneForADizzyFighterOrUnderItsFlags(t *testing.T) {
	written := map[string]string{"damage": "40"}
	params := combat.ParseHitDef(written)
	dizzy := evaluator.Context{Stun: evaluator.Stun{Dizzy: true}}
	noteStunPoints(&dizzy, &evaluator.Context{}, &params, written, false)
	if dizzy.PendingDizzyPoints != 0 {
		t.Errorf("a dizzy fighter loses %d dizzy points, want none", dizzy.PendingDizzyPoints)
	}
	var kept evaluator.Context
	kept.Asserted.Set("nodizzypointsdamage", true)
	kept.Asserted.Set("noguardpointsdamage", true)
	noteStunPoints(&kept, &evaluator.Context{}, &params, written, false)
	noteStunPoints(&kept, &evaluator.Context{}, &params, written, true)
	if kept.PendingDizzyPoints != 0 || kept.PendingGuardPoints != 0 {
		t.Errorf("under the flags: %d and %d points, want none", kept.PendingDizzyPoints, kept.PendingGuardPoints)
	}
}

// v1.0.0, char.go:12068-12079 and 8835-8857.
func TestTakeStunPoints(t *testing.T) {
	ctx := evaluator.Context{Stun: fullStun(), MoveType: 'H'}
	ctx.PendingDizzyPoints, ctx.PendingGuardPoints = 72, 60
	takeStunPoints(&ctx)
	if ctx.DizzyPoints != 928 || ctx.GuardPoints != 940 || ctx.PendingDizzyPoints != 0 || ctx.PendingGuardPoints != 0 {
		t.Errorf("points %+v, want 928 dizzy and 940 guard, nothing pending", ctx.Stun)
	}
	ctx.PendingDizzyPoints = 5000
	takeStunPoints(&ctx)
	if ctx.DizzyPoints != 0 {
		t.Errorf("dizzy points %d, want 0 and no less", ctx.DizzyPoints)
	}
	ctx.MoveType, ctx.PendingGuardPoints = 'I', 60
	takeStunPoints(&ctx)
	if ctx.GuardPoints != 940 || ctx.PendingGuardPoints != 0 {
		t.Errorf("out of a hit state: %d guard points, %d pending, want 940 and the rest forgotten", ctx.GuardPoints, ctx.PendingGuardPoints)
	}
	off := evaluator.Context{Stun: fullStun(), MoveType: 'H'}
	off.CountsDizzyPoints, off.PendingDizzyPoints = false, 72
	takeStunPoints(&off)
	if off.DizzyPoints != 1000 {
		t.Errorf("points that do not count: %d, want 1000", off.DizzyPoints)
	}
}

// What a ModifyPlayer gave stays: v1.0.0, system.go:4304-4317 (a new round) and char.go:6902-6903 (a helper).
func TestStunMaxes_AreKeptByANewRoundAndGivenToAHelper(t *testing.T) {
	last := evaluator.Context{Stun: fullStun()}
	last.DizzyPointsMax, last.DizzyPoints, last.GuardPointsMax, last.GuardPoints = 200, 10, 300, 20
	next := evaluator.Context{Stun: fullStun()}
	keepBetweenRounds(&next, &last)
	if next.DizzyPointsMax != 200 || next.DizzyPoints != 200 || next.GuardPointsMax != 300 || next.GuardPoints != 300 {
		t.Errorf("after a new round: %+v, want 200 and 300, full", next.Stun)
	}

	helper := map[string]string{"id": "7", "stateno": "0"}
	_, rts := stunTick(t, []cns.Controller{
		ctrlWith("ModifyPlayer", "1", map[string]string{"dizzypointsmax": "200", "guardpointsmax": "300"}), ctrlWith("Helper", "!IsHelper", helper),
	}, TickConfig{})
	if len(rts[0].Helpers) != 1 {
		t.Fatalf("%d helpers, want 1", len(rts[0].Helpers))
	}
	made := rts[0].Helpers[0].Context
	if made.DizzyPointsMax != 200 || made.DizzyPoints != 200 || made.GuardPointsMax != 300 || made.GuardPoints != 300 {
		t.Errorf("the helper: %+v, want 200 and 300, full", made.Stun)
	}
}

// computeDamage without kill (v1.0.0, char.go:8687-8691).
func TestTargetStunPoints_OfATargetWithNoLife(t *testing.T) {
	add := evaluator.TargetOp{Value: 10, Absolute: true}
	ikemen := evaluator.Context{IkemenChar: true}
	mugen := evaluator.Context{}
	if got := targetStunPoints(&mugen, &ikemen, add); got != 10 {
		t.Errorf("in its own states, of Ikemen GO: %v, want 10", got)
	}
	if got := targetStunPoints(&ikemen, &mugen, add); got != -1 {
		t.Errorf("in its own states, of MUGEN: %v, want -1", got)
	}
}

// v1.0.0, char.go:12091-12143: out of a hit state a dizzy fighter keeps its shake, so its hit time waits.
func TestTick_ADizzyFighterKeepsTheShakeOfAHit(t *testing.T) {
	shakeAfter := func(dizzy string) (int, int) {
		state, progs, rts := targetPair(t, []cns.Controller{ctrlWith("DizzySet", "1", map[string]string{"value": dizzy})}, nil)
		rts[0].Context.GetHit = evaluator.GetHit{Active: true, HitShakeTime: 5, HitTime: 9}
		rts[0].Context.MoveType = 'I'
		res, err := Tick(*state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		hit := res.Fighters[0].Context.GetHit
		return hit.HitShakeTime, hit.HitTime
	}
	if shake, hit := shakeAfter("1"); shake != 5 || hit != 9 {
		t.Errorf("dizzy: shake %d, hit time %d, want 5 and 9", shake, hit)
	}
	if shake, hit := shakeAfter("0"); shake != 0 || hit != 8 {
		t.Errorf("not dizzy: shake %d, hit time %d, want 0 and 8", shake, hit)
	}
}

func stunTick(t *testing.T, p1 []cns.Controller, cfg TickConfig) (match.MatchState, [2]FighterRuntime) {
	t.Helper()
	state, progs, rts := targetPair(t, p1, nil)
	cfg.Bounds, cfg.Tick, cfg.ComboWindow = testBounds(), 1, 60
	res, err := Tick(*state, progs, rts, [2]input.TickInput{}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	return res.State, res.Fighters
}

func TestTick_StunControllers(t *testing.T) {
	counts := TickConfig{DizzyPoints: true, GuardPoints: true}
	set := func(typ string, params ...string) cns.Controller {
		written := map[string]string{}
		for i := 0; i < len(params); i += 2 {
			written[params[i]] = params[i+1]
		}
		return ctrlWith(typ, "1", written)
	}
	for _, c := range []struct {
		name string
		ctrl []cns.Controller
		cfg  TickConfig
		slot int
		read func(*evaluator.Context) any
		want any
	}{
		{"DizzySet", []cns.Controller{set("DizzySet", "value", "1")}, TickConfig{}, 0, func(c *evaluator.Context) any { return c.Dizzy }, true},
		{"GuardBreakSet for another does nothing to who runs it", []cns.Controller{set("GuardBreakSet", "value", "1", "redirectid", "enemy,ID")}, TickConfig{}, 0, func(c *evaluator.Context) any { return c.GuardBreak }, false},
		{"GuardBreakSet for itself", []cns.Controller{set("GuardBreakSet", "value", "1", "redirectid", "ID")}, TickConfig{}, 0, func(c *evaluator.Context) any { return c.GuardBreak }, true},
		{"DizzyPointsSet", []cns.Controller{set("DizzyPointsSet", "value", "300")}, counts, 0, func(c *evaluator.Context) any { return c.DizzyPoints }, 300},
		{"DizzyPointsSet does nothing when they do not count", []cns.Controller{set("DizzyPointsSet", "value", "300")}, TickConfig{}, 0, func(c *evaluator.Context) any { return c.DizzyPoints }, 1000},
		{"GuardPointsAdd", []cns.Controller{set("GuardPointsAdd", "value", "-250", "absolute", "1")}, counts, 0, func(c *evaluator.Context) any { return c.GuardPoints }, 750},
		{"GuardPointsAdd past the max", []cns.Controller{set("GuardPointsAdd", "value", "50")}, counts, 0, func(c *evaluator.Context) any { return c.GuardPoints }, 1000},
		{"TargetDizzyPointsAdd", []cns.Controller{set("TargetDizzyPointsAdd", "value", "-400")}, counts, 1, func(c *evaluator.Context) any { return c.DizzyPoints }, 600},
		{"TargetGuardPointsAdd", []cns.Controller{set("TargetGuardPointsAdd", "value", "-400")}, counts, 1, func(c *evaluator.Context) any { return c.GuardPoints }, 600},
		{"TargetLifeAdd takes 1.8 dizzy points a life point", []cns.Controller{set("TargetLifeAdd", "value", "-100")}, counts, 1, func(c *evaluator.Context) any { return c.DizzyPoints }, 820},
		{"TargetLifeAdd with dizzy = 0", []cns.Controller{set("TargetLifeAdd", "value", "-100", "dizzy", "0")}, counts, 1, func(c *evaluator.Context) any { return c.DizzyPoints }, 1000},
		{"ModifyPlayer lowers the max and the points", []cns.Controller{set("ModifyPlayer", "dizzypointsmax", "200")}, counts, 0, func(c *evaluator.Context) any { return [2]int{c.DizzyPoints, c.DizzyPointsMax} }, [2]int{200, 200}},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, rts := stunTick(t, c.ctrl, c.cfg)
			if got := c.read(&rts[c.slot].Context); got != c.want {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

// v1.0.0, char.go:5422-5425: the flags take the control without a CtrlSet, which comes back with them.
func TestContext_ADizzyOrGuardBrokenFighterHasNoControl(t *testing.T) {
	for _, stun := range []evaluator.Stun{{Dizzy: true}, {GuardBreak: true}} {
		ctx := evaluator.Context{Ctrl: true, Stun: stun}
		v, err := evaluator.Evaluate("ctrl", ctx)
		if err != nil || v.Bool() {
			t.Errorf("%+v: ctrl = %v, %v, want false", stun, v, err)
		}
	}
}

// v1.0.0, char.go:12104: what the hits gave a dizzy fighter outlives its hit state, so the combo goes on.
func TestForgetHitsReceived_KeepsThoseOfADizzyFighter(t *testing.T) {
	rt := FighterRuntime{Context: evaluator.Context{MoveType: 'I', ReceivedDamage: 90, ReceivedHits: 3}}
	rt.Context.Dizzy = true
	forgetHitsReceived(&rt)
	if rt.Context.ReceivedHits != 3 {
		t.Errorf("a dizzy fighter has received %d hits, want 3", rt.Context.ReceivedHits)
	}
	rt.Context.Dizzy = false
	forgetHitsReceived(&rt)
	if rt.Context.ReceivedHits != 0 {
		t.Errorf("once it is no longer dizzy: %d hits, want 0", rt.Context.ReceivedHits)
	}
}

// PalFXVar(bg.time): v1.0.0, system.go:1728-1762 and 2871.
func TestTick_TheTimeOfABGPalFXIsReadByBothFightersAndCountsDown(t *testing.T) {
	state, rts := stunTick(t, []cns.Controller{ctrlWith("BGPalFX", "1", map[string]string{"time": "30", "add": "10,0,0"})}, TickConfig{})
	if got := state.BGPalFX.Left(); got != 29 {
		t.Errorf("time left after the tick %d, want 29", got)
	}
	if got := rts[1].Context.BGPalFX.Left(); got != 0 {
		t.Errorf("P2, who acts after it in the same tick, reads %d, want 0", got)
	}
	state, _ = stunTick(t, []cns.Controller{ctrlWith("BGPalFX", "1", map[string]string{"time": "30", "id": "2"})}, TickConfig{})
	if got := state.BGPalFX.Left(); got != 0 {
		t.Errorf("a BGPalFX of some elements alone leaves %d, want 0", got)
	}
}
