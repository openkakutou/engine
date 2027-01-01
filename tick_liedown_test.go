package engine

import (
	"testing"

	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/zss"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

const lieDownZss = `
[StateDef 5110; type: L; movetype: H; physics: N; ctrl: 0;]
null{}

[StateDef 5120; type: S; physics: N; ctrl: 0;]
null{}
`

// lieDown steps a fighter lying in 5110 with 10 ticks to lie, a random seed
// of seed, over the inputs, and returns the ticks it still has to lie and the
// seed left.
func lieDown(t *testing.T, seed int32, inputs ...input.TickInput) (left int, seedLeft int32) {
	t.Helper()
	prog := NewFighterProgram(nil, nil, cmd.CommandFile{}).WithScripts([]zss.Script{mustScript(t, lieDownZss)})
	m := newE2EMatchAt(t, prog, 5110)
	m.runtimes[0].Context.GetHit.DownRecoverTime = 10
	m.runtimes[0].Context.GetHit.DownRecover = true
	m.state.RandSeed = seed
	for _, in := range inputs {
		if err := m.step(in); err != nil {
			t.Fatal(err)
		}
	}
	return m.runtimes[0].Context.GetHit.DownRecoverTime, m.state.RandSeed
}

// char.go:13231-13242: a key pressed (counter 1) while lying down shortens
// the time left by RandI(1, (time+1)/2); the time also counts down by one
// each tick lying in 5110 (char.go:12702), before that.
// The draw is Rand(1, 5) = 1 + Random() / (IMax/5 + 1), IMax/5 + 1 =
// 429496730: from seed 100000 Random() = 100000 * 16807 = 1680700000, so 3
// more; from seed 1 Random() = 16807, so none more.
func TestTick_LyingFighterShortensItsLieDownByPressingAKey(t *testing.T) {
	press := input.TickInput{Buttons: map[string]bool{"a": true}}
	for _, tc := range []struct {
		name     string
		seed     int32
		inputs   []input.TickInput
		wantLeft int
		wantSeed int32
	}{
		{"pressing after 3 more than the minimum", 100000, []input.TickInput{press}, 10 - 1 - 4, 1680700000},
		{"pressing, the minimum", 1, []input.TickInput{press}, 10 - 1 - 1, 16807},
		{"no key, no draw", 100000, []input.TickInput{{}}, 10 - 1, 100000},
		{"a held key is not a press", 100000, []input.TickInput{press, press}, 10 - 1 - 4 - 1, 1680700000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			left, seed := lieDown(t, tc.seed, tc.inputs...)
			if left != tc.wantLeft || seed != tc.wantSeed {
				t.Fatalf("time left %d, seed %d; want %d, %d", left, seed, tc.wantLeft, tc.wantSeed)
			}
		})
	}
}

// Char.tick is run by every char, and a helper without keyctrl has the commands of its player (v1.0.0,
// char.go:12525-12534, 12657-12669; the match probe-redirect, tick 310).
func TestTick_AHelperLyingDownReadsTheKeysOfItsPlayer(t *testing.T) {
	prog := NewFighterProgram(nil, nil, cmd.CommandFile{}).WithScripts([]zss.Script{mustScript(t, lieDownZss)})
	m := newE2EMatchAt(t, prog, 5120)
	helper, err := prog.NewRuntime(match.FighterState{Health: 1000, StateNo: 5110})
	if err != nil {
		t.Fatal(err)
	}
	helper.Context.IsHelper, helper.Context.HelperSerial = true, 1
	helper.Context.GetHit.DownRecoverTime, helper.Context.GetHit.DownRecover = 10, true
	m.runtimes[0].Helpers = []Helper{{FighterRuntime: helper, Serial: 1}}
	m.state.RandSeed = 100000
	if err := m.step(input.TickInput{Buttons: map[string]bool{"a": true}}); err != nil {
		t.Fatal(err)
	}
	left := m.runtimes[0].Helpers[0].Context.GetHit.DownRecoverTime
	if left != 10-1-4 || m.state.RandSeed != 1680700000 {
		t.Errorf("time left %d, seed %d; want 5 and 1680700000", left, m.state.RandSeed)
	}
}

// char.go:11773-11787: a hit on a fighter lying on the ground gives it down.velocity, air.velocity where it is not
// written, for down.hittime ticks, 20 by default, one more from a MUGEN character; without down.bounce it bounces no more. One above the ground takes
// air.velocity.
func TestTick_AHitOnAFighterLyingDownReadsTheDownParameters(t *testing.T) {
	for _, c := range []struct {
		name             string
		params           map[string]string
		y                float64
		xvel, yvel, fall float64
		hitTime          int
		keepsFallXvel    bool
	}{
		{"written", map[string]string{"down.velocity": "-3, -4", "down.hittime": "9"}, 0, 3, -4, 0, 10, false},
		{"by default", nil, 0, 5, -6, 0, 21, false},
		{"y by default", map[string]string{"down.velocity": "-3"}, 0, 3, -6, 0, 21, false},
		{"not thrown up", map[string]string{"down.velocity": "-3, 0"}, 0, 3, 0, -7, 21, true},
		{"bouncing", map[string]string{"down.velocity": "-3, -4", "down.bounce": "1"}, 0, 3, -4, -7, 21, true},
		{"above the ground", map[string]string{"down.velocity": "-3, -4", "down.bounce": "1"}, 2, 5, -6, -7, 21, true},
	} {
		params := mergeParams(map[string]string{"hitflag": "MAFD", "ground.velocity": "-1", "ground.hittime": "5", "air.velocity": "-5, -6", "air.hittime": "7", "fall.xvelocity": "2", "fall.yvelocity": "-7"}, c.params)
		p2 := hitInOneTick(t, params, func(_, defender *FighterRuntime) {
			defender.Context.StateType, defender.Context.Physics, defender.Context.Position.Y = 'L', 'N', c.y
		})
		g := p2.GetHit
		if !g.Active || g.Xvel != c.xvel || g.Yvel != c.yvel || g.HitTime != c.hitTime || g.FallYvel != c.fall || g.HasFallXvel != c.keepsFallXvel {
			t.Errorf("%s: velocity %v, %v for %d ticks, fall velocity %v (x %v), want %v, %v for %d, %v (%v)", c.name, g.Xvel, g.Yvel, g.HitTime, g.FallYvel, g.HasFallXvel, c.xvel, c.yvel, c.hitTime, c.fall, c.keepsFallXvel)
		}
	}
}

// A fighter lying in 5110 whose character has no state 5120 enters it empty all the same (v1.0.0, char.go:12021): it
// keeps the state type L and the move type H of the state it lay in.
func TestTick_LyingFighterWithoutState5120EntersItEmpty(t *testing.T) {
	prog := NewFighterProgram(nil, nil, cmd.CommandFile{}).WithScripts([]zss.Script{mustScript(t, "[StateDef 5110; type: L; movetype: H; physics: N; ctrl: 0;]\nnull{}")})
	m := newE2EMatchAt(t, prog, 5110)
	for range 2 {
		if err := m.step(input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
	got := m.runtimes[0].Context
	if got.StateNo != 5120 || got.StateType != 'L' || got.MoveType != 'H' {
		t.Errorf("state %d, type %c, move type %c, want 5120, L, H", got.StateNo, got.StateType, got.MoveType)
	}
}

// A fighter that lies in 5110 of another character's states gets up in that character's 5120, changeState taking the
// states of the current owner (char.go:6758-6760, 12021-12022): here P2's, whose 5120 sets var(0) to 9. The match
// probe-target, tick 697.
func TestTick_AFighterLyingInAnothersStatesGetsUpInThoseStates(t *testing.T) {
	state, progs, rts := projMatch(t, hurtProgram(), 100)
	progs[0].States[5120] = varSetState(5120, 0, "5")
	progs[1].States[5110] = standing(5110)
	progs[1].States[5120] = varSetState(5120, 0, "9")
	state.Fighters[match.SideP1].StateNo = 5110
	rts[0].Context.StateNo, rts[0].Context.Time = 5110, 3
	rts[0].Context.InOpponentStates, rts[0].Context.StateOwner = true, 1
	res, _ := runProj(t, state, progs, rts, 1)
	got := res.Fighters[match.SideP1].Context
	if got.StateNo != 5120 || got.Vars[0] != 9 || len(got.Warnings) != 0 {
		t.Errorf("state %d, var(0) %d, warnings %v; want 5120, 9 and none", got.StateNo, got.Vars[0], got.Warnings)
	}
}
