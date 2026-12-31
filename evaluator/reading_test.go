package evaluator

import (
	"testing"
)

// The reading of a redirection nests: the one inside reads for the same fighter as the one outside
// (enemy(root,var(1)), helper(5), parent, x), the one outside is back when the one inside ends, and
// nothing is left once the last one has ended.
func TestRedirection_Nested_ReadsForTheOutermostReaderAndPutsEachBack(t *testing.T) {
	current = readState{}
	reader := &Context{LocalScl: 2}
	reader.Root = &Context{}
	reader.Root.GetHit.HitID = 77
	reader.IsHelper = true
	first := enterRedirect(&Context{LocalScl: 4}, reader, noP2)
	second := enterRedirect(&Context{LocalScl: 8}, first, noP2)
	if got := second.readerScl(); got != 2 {
		t.Errorf("inner reading scales to %v, want the reader's 2", got)
	}
	if got := reader.readerScl(); got != 2 || current.at != second {
		t.Errorf("while inside, the reader itself reads %v, want its own 2", got)
	}
	if second.runner() != reader || first.runner() != first {
		t.Errorf("the runner of the inner reading is %p, want the reader %p", second.runner(), reader)
	}
	leaveRedirect()
	if current.at != first || first.readerScl() != 2 || first.readerHitID() != 77 || first.runner() != reader {
		t.Errorf("after the inner reading, the outer one is not back: scale %v, hit %d", first.readerScl(), first.readerHitID())
	}
	leaveRedirect()
	if current != (readState{}) {
		t.Errorf("a reading is left after the last one ended: %+v", current)
	}
}

// A redirected expression that fails puts the reading back too.
func TestRedirection_Failing_PutsTheReadingBack(t *testing.T) {
	current = readState{}
	ctx := redirectCtx()
	for _, expr := range []string{"Root, Var(1) := StageVar(camera.nothing)", "Root, Var(1) := StageVar(camera.nothing) + Root, Var(2)"} {
		if _, err := EvaluateMut(expr, ctx); err == nil {
			t.Fatalf("%q did not fail, the test shows nothing", expr)
		}
		if current != (readState{}) || len(redirectStack) != 0 {
			t.Errorf("after %q failed, a reading is left: %+v with %d levels left", expr, current, len(redirectStack))
		}
	}
}

// What a redirection gives to the fighter it reads stays beside the reading: the fighter itself is
// not marked, before, while another is read, or after.
func TestRedirection_LeavesTheFighterReadUnmarked(t *testing.T) {
	current = readState{}
	reader := &Context{LocalScl: 2}
	target := &Context{LocalScl: 4, InState: true}
	redirected := enterRedirect(target, reader, ownP2)
	if redirected != target || !redirected.InState || redirected.P2 != nil {
		t.Errorf("the Context read is not the fighter itself, left as it was: InState %v, P2 %v", redirected.InState, redirected.P2)
	}
	if !redirected.outOfState() {
		t.Errorf("a fighter read through a redirection is out of the state it is in")
	}
	leaveRedirect()
	if redirected.outOfState() || redirected.readerScl() != 4 {
		t.Errorf("once read, the fighter is marked: out of its state %v, scale %v", redirected.outOfState(), redirected.readerScl())
	}
}

// A read that panics while another fighter is read leaves the reading of it behind; ResetReading, which a tick
// begins with, clears it.
func TestResetReading_AfterARecoveredPanicInARedirectedRead_LeavesNoReading(t *testing.T) {
	current = readState{}
	reader := redirectCtx()
	reader.SeeExplod = func(_, _ *Context, _, _ int) (ExplodState, bool) { panic("a host hook failed") }
	func() {
		defer func() { _ = recover() }()
		_, _ = EvaluateMut("P2, ExplodVar(900, 0, Time)", reader)
	}()
	if current.at != reader.P2 || len(redirectStack) != 1 {
		t.Fatalf("after the panic the reading is %+v with %d levels, want it on P2 with 1: the test shows nothing", current, len(redirectStack))
	}
	ResetReading()
	if current != (readState{}) || len(redirectStack) != 0 {
		t.Errorf("after ResetReading a reading is left: %+v with %d levels", current, len(redirectStack))
	}
}
