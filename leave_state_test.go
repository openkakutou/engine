package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// A fighter that a hit takes out of the states of a character of another localcoord is in its own space from the tick
// of the hit, not from the tick it enters its state (stateChange1, v1.0.0, char.go:6572-6614; the match
// akainu-vs-saitama-by-boyboyz of the store, tick 1040).
func TestLeaveCustomState_TheFighterIsInItsOwnSpaceAtOnce(t *testing.T) {
	ctx := evaluator.Context{FighterState: match.FighterState{Position: match.Position{X: 90, Y: 45}}, InOpponentStates: true, LocalScl: 0.5}
	leaveCustomState(&ctx)
	if ctx.InOpponentStates || ctx.Scl() != 1 || ctx.Position != (match.Position{X: 45, Y: 22.5}) {
		t.Errorf("opponent's states %v, ratio %v, position %v, want false, 1 and 45, 22.5", ctx.InOpponentStates, ctx.Scl(), ctx.Position)
	}
}
