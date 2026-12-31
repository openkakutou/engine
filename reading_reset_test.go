package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// A host that recovers from a panic in the middle of a read through a redirection, and ticks on, gets the right
// reads from the next tick: the fighter that was being read is read as it is, not as the interrupted reading left it.
func TestTick_AfterARecoveredPanicInARedirectedRead_TheNextTickReadsRight(t *testing.T) {
	read := ctrlWith("VarSet", "1", map[string]string{"v": "0", "value": "P2Dist X"})
	state, progs, rts := projMatch(t, hurtProgramWith(read), 100)
	progs[1] = hurtProgramWith(read)
	reader := &evaluator.Context{P2: &tickWork.runtimes[1].Context}
	reader.SeeExplod = func(_, _ *evaluator.Context, _, _ int) (evaluator.ExplodState, bool) { panic("a host hook failed") }
	func() {
		defer func() { _ = recover() }()
		_, _ = evaluator.EvaluateMut("P2, ExplodVar(900, 0, Time)", reader)
	}()
	res, _ := runProj(t, state, progs, rts, 1)
	for side, want := range map[match.Side]int{match.SideP1: 100, match.SideP2: 100} {
		if got := res.Fighters[side].Context.Vars[0]; got != want {
			t.Errorf("side %d read P2Dist X as %d, want %d", side, got, want)
		}
	}
}
