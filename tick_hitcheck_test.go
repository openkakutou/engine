package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// hitInOneTick plays one tick in which P1's HitDef, with params, meets P2 as prepare
// left it, and returns P2.
func hitInOneTick(t *testing.T, params map[string]string, prepare func(attacker, defender *FighterRuntime)) evaluator.Context {
	t.Helper()
	state, progs, rts := projMatch(t, timedHitProgram("Time = 0", params), 20)
	prepare(&rts[0], &rts[1])
	state.Fighters[1] = rts[1].Context.FighterState
	res, _ := runProj(t, state, progs, rts, 1)
	return res.Fighters[match.SideP2].Context
}

// The times the fighter hit the ground in the combo survive the next hit of it, guarded or not
// (selectiveReset, char.go:1244-1274): the second bounce then halves the lie-down time (12955-12967).
func TestTick_AHitKeepsTheFallCountOfTheCombo(t *testing.T) {
	p2 := hitInOneTick(t, nil, func(_, defender *FighterRuntime) {
		defender.Context.MoveType, defender.Context.GetHit.Fall, defender.Context.GetHit.FallCount = 'H', true, 1
	})
	if !p2.GetHit.Active || p2.GetHit.FallCount != 1 {
		t.Errorf("hit %v, fall count %d after it, want 1", p2.GetHit.Active, p2.GetHit.FallCount)
	}
}

// GetHitVar(hitcount) counts the hits of the combo, not a guard, which leaves it (char.go:11464, 11715-11817):
// Donkey Kong scales his damage by the count his enemy reads.
func TestTick_AGuardedHitLeavesTheHitCountOfTheCombo(t *testing.T) {
	for _, c := range []struct {
		name             string
		guarding, inHit  bool
		guardedBefore    bool
		before, wantHits int
	}{
		{"a guard", true, false, false, 3, 3},
		{"the first hit", false, false, false, 3, 1},
		{"a hit of the combo", false, true, false, 3, 4},
		{"a hit after a guard", false, true, true, 3, 1},
	} {
		p2 := hitInOneTick(t, map[string]string{"guardflag": "MA"}, func(_, defender *FighterRuntime) {
			ctx := &defender.Context
			ctx.GetHit.HitCount, ctx.GetHit.Guarded = c.before, c.guardedBefore
			if c.guarding {
				ctx.StateNo, ctx.Guarding = 130, true
			}
			if c.inHit {
				ctx.MoveType = 'H'
			}
		})
		if p2.GetHit.HitCount != c.wantHits || p2.GetHit.Guarded != c.guarding {
			t.Errorf("%s: hit count %d (guarded %v), want %d", c.name, p2.GetHit.HitCount, p2.GetHit.Guarded, c.wantHits)
		}
	}
}
