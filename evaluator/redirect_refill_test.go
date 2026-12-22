package evaluator

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// A redirection reads the fighter it names as it is when the expression runs:
// nothing of an earlier read is kept (evalRedirect refills the Context it
// reads from every time).

func redirectCtx() *Context {
	ctx := &Context{}
	ctx.IsHelper = true
	ctx.Root = Opponent{Valid: true}
	ctx.P2 = Opponent{Valid: true}
	return ctx
}

func evalInt(t *testing.T, expr string, ctx *Context) int {
	t.Helper()
	v, err := EvaluateMut(expr, ctx)
	if err != nil {
		t.Fatalf("%q: %v", expr, err)
	}
	return v.Int()
}

func TestEvaluate_RedirectedVariable_ReadsTheValueItHasAtEachEvaluation(t *testing.T) {
	ctx := redirectCtx()
	ctx.Root.Vars[1] = 5
	if got := evalInt(t, "Root,Var(1)", ctx); got != 5 {
		t.Fatalf("first read = %d, want 5", got)
	}
	ctx.Root.Vars[1] = 7
	if got := evalInt(t, "Root,Var(1)", ctx); got != 7 {
		t.Errorf("read after the root set var(1) to 7 = %d, want 7", got)
	}
}

func TestEvaluate_RedirectedToAHelper_FollowsTheHelpersThereAre(t *testing.T) {
	ctx := redirectCtx()
	ctx.IsHelper = false
	helper := Opponent{Valid: true, HelperID: 3}
	helper.Vars[0] = 9
	ctx.Helpers = []Opponent{helper}
	if got := evalInt(t, "Helper(3),Var(0)", ctx); got != 9 {
		t.Fatalf("with the helper = %d, want 9", got)
	}
	ctx.Helpers = nil
	if got := evalInt(t, "Helper(3),Var(0)", ctx); got != 0 {
		t.Errorf("after the helper was destroyed = %d, want 0", got)
	}
	helper.Vars[0] = 4
	ctx.Helpers = []Opponent{{Valid: true, HelperID: 8}, helper}
	if got := evalInt(t, "Helper(3),Var(0)", ctx); got != 4 {
		t.Errorf("with another helper spawned before it = %d, want 4", got)
	}
}

func TestEvaluate_RedirectedToTheTarget_FollowsTheEnemyThatIsHit(t *testing.T) {
	ctx := redirectCtx()
	ctx.HasTarget = true
	ctx.P2.MoveType = 'H'
	ctx.P2.Vars[2] = 11
	if got := evalInt(t, "Target,Var(2)", ctx); got != 11 {
		t.Fatalf("hit target = %d, want 11", got)
	}
	ctx.P2.MoveType = 'I'
	if got := evalInt(t, "Target,Var(2)", ctx); got != 0 {
		t.Errorf("target out of its hit state = %d, want 0 (no target)", got)
	}
	ctx.P2 = Opponent{Valid: true, MoveType: 'H'}
	ctx.P2.Vars[2] = 6
	if got := evalInt(t, "Target,Var(2)", ctx); got != 6 {
		t.Errorf("another enemy hit = %d, want 6", got)
	}
}

func TestEvaluate_RedirectionOfARootThenOfTheEnemy_DoesNotKeepTheRootsOpponent(t *testing.T) {
	ctx := redirectCtx()
	ctx.P2.Position = match.Position{X: 30}
	ctx.Root.Position = match.Position{X: 10}
	// The root faces the same opponent as its helper does: its P2Dist is 20.
	if got := evalInt(t, "Root,P2Dist X", ctx); got != 20 {
		t.Fatalf("Root,P2Dist X = %d, want 20", got)
	}
	// The enemy has no opponent in its own snapshot: 0, not the root's 20.
	if got := evalInt(t, "P2,P2Dist X", ctx); got != 0 {
		t.Errorf("P2,P2Dist X after a root read = %d, want 0", got)
	}
	ctx.P2.Position = match.Position{X: 50}
	if got := evalInt(t, "Root,P2Dist X", ctx); got != 40 {
		t.Errorf("Root,P2Dist X after the enemy moved = %d, want 40", got)
	}
}

func TestEvaluate_AssignmentInARedirection_IsDroppedAndNotSeenByTheNextRead(t *testing.T) {
	ctx := redirectCtx()
	ctx.Root.Vars[1] = 5
	evalInt(t, "Root,Var(1) := 9", ctx)
	if got := evalInt(t, "Root,Var(1)", ctx); got != 5 {
		t.Errorf("read after a := in a redirection = %d, want 5 (it writes a copy)", got)
	}
	if ctx.Root.Vars[1] != 5 {
		t.Errorf("the root's var(1) = %d, want 5", ctx.Root.Vars[1])
	}
}

func TestEvaluate_RandomInARedirection_DrawsFromAFreshSeedEachTime(t *testing.T) {
	ctx := redirectCtx()
	ctx.RandSeed = 12345
	first := evalInt(t, "Root,Random", ctx)
	second := evalInt(t, "Root,Random", ctx)
	if first != second {
		t.Errorf("two draws in redirections = %d, %d, want the same (the redirected Context starts from seed 0)", first, second)
	}
	if ctx.RandSeed != 12345 {
		t.Errorf("the fighter's seed = %d, want 12345 (unchanged)", ctx.RandSeed)
	}
}

func TestEvaluate_RedirectionsChainedDeeperThanTheScratchLevels_ReadTheSameAsShallowOnes(t *testing.T) {
	ctx := redirectCtx()
	ctx.IsHelper = false
	// Helper 1 of helper 1 of ... six levels down, var(0) = 3 in the last.
	chain := Opponent{Valid: true, HelperID: 1}
	chain.Vars[0] = 3
	for range 5 {
		chain = Opponent{Valid: true, HelperID: 1, Helpers: []Opponent{chain}}
	}
	ctx.Helpers = []Opponent{chain}
	expr := "Helper(1),Helper(1),Helper(1),Helper(1),Helper(1),Helper(1),Var(0)"
	if got := evalInt(t, expr, ctx); got != 3 {
		t.Errorf("six chained redirections = %d, want 3", got)
	}
	if got := evalInt(t, "Helper(1),Helper(1),Var(0)", ctx); got != 0 {
		t.Errorf("two chained redirections = %d, want 0 (var(0) of the second level)", got)
	}
}

// Felicia's search helper evaluates dozens of these per run of a state it
// runs 2500 times in a tick (backlog item 108).
func BenchmarkEvaluate_RedirectedTriggers(b *testing.B) {
	ctx := redirectCtx()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := EvaluateMut("Root,Facing != Enemy(Root,Var(57)),Facing", ctx); err != nil {
			b.Fatal(err)
		}
	}
}
