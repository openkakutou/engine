package evaluator

import (
	"runtime"
	"testing"
)

// evalOnOwnStack evaluates exprs on a Context of its own stack, whose lists and
// snapshots the compiler may put there too, then lets that stack go.
func evalOnOwnStack(exprs []*Expression) (failed error) {
	done := make(chan error)
	go func() {
		parent := Opponent{Valid: true, IsHelper: true}
		ctx := Context{IsHelper: true, HasTarget: true}
		ctx.Root = Opponent{Valid: true, Helpers: []Opponent{{Valid: true, HelperID: 4}}}
		ctx.P2 = Opponent{Valid: true, MoveType: 'H'}
		ctx.TargetState = TargetStateNote{Set: true, No: 3}
		ctx.Helpers = []Opponent{{Valid: true, HelperID: 3, IsHelper: true, ParentIsOwner: true, RootIsOwner: true, ParentSnap: &parent, RootSnap: &parent}}
		var first error
		for _, e := range exprs {
			if _, err := e.EvalMut(&ctx); err != nil && first == nil {
				first = err
			}
		}
		done <- first
	}()
	return <-done
}

// What the evaluator keeps between evaluations (the Contexts of redirections, the
// helper and the target read last) holds no pointer to the caller's stack: the
// collector stops the program when it finds one after that stack is gone.
func TestEvalMut_AContextOnTheStack_LeavesNoPointerToIt(t *testing.T) {
	var exprs []*Expression
	for _, text := range []string{"helper(3), parent, pos x", "helper(3), root, numhelper", "helper(3), pos x", "root, numhelper(4)", "root, pos x", "target, pos x", "p2, pos x", "parent, pos x"} {
		exprs = append(exprs, mustParse(t, text))
	}
	for range 300 {
		if err := evalOnOwnStack(exprs); err != nil {
			t.Fatal(err)
		}
		runtime.GC()
	}
}
