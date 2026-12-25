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
