package evaluator

import (
	"reflect"
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// A redirection reads the fighter it names where it stands when the expression runs.

func redirectCtx() *Context {
	ctx := &Context{}
	ctx.IsHelper, ctx.HelperSerial = true, 1
	ctx.Root = &Context{}
	ctx.P2 = &Context{}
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
	helper := &Context{HelperID: 3}
	helper.Vars[0] = 9
	ctx.Helpers = []*Context{helper}
	if got := evalInt(t, "Helper(3),Var(0)", ctx); got != 9 {
		t.Fatalf("with the helper = %d, want 9", got)
	}
	ctx.Helpers = nil
	if got := evalInt(t, "Helper(3),Var(0)", ctx); got != 0 {
		t.Errorf("after the helper was destroyed = %d, want 0", got)
	}
	helper.Vars[0] = 4
	ctx.Helpers = []*Context{{HelperID: 8}, helper}
	if got := evalInt(t, "Helper(3),Var(0)", ctx); got != 4 {
		t.Errorf("with another helper spawned before it = %d, want 4", got)
	}
}

func TestEvaluate_RedirectedToTheTarget_FollowsTheEnemyThatIsHit(t *testing.T) {
	ctx := redirectCtx()
	ctx.Targets = []TargetRef{{Slot: 1}}
	ctx.P2.MoveType = 'H'
	ctx.P2.Vars[2] = 11
	if got := evalInt(t, "Target,Var(2)", ctx); got != 11 {
		t.Fatalf("hit target = %d, want 11", got)
	}
	ctx.Targets = nil
	if got := evalInt(t, "Target,Var(2)", ctx); got != 0 {
		t.Errorf("without a target = %d, want 0", got)
	}
	ctx.Targets = []TargetRef{{Slot: 1}}
	ctx.P2 = &Context{MoveType: 'H'}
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
	// The enemy has no opponent of its own: 0, not the root's 20.
	if got := evalInt(t, "P2,P2Dist X", ctx); got != 0 {
		t.Errorf("P2,P2Dist X after a root read = %d, want 0", got)
	}
	ctx.P2.Position = match.Position{X: 50}
	if got := evalInt(t, "Root,P2Dist X", ctx); got != 40 {
		t.Errorf("Root,P2Dist X after the enemy moved = %d, want 40", got)
	}
}

// varSet on the redirected char, v1.0.0, bytecode.go:2402-2405: the write is seen at once.
func TestEvaluate_AssignmentInARedirection_WritesToTheFighterItNames(t *testing.T) {
	ctx := redirectCtx()
	ctx.Root.Vars[1] = 5
	expr, err := Parse("Root,Var(1) := 9 + Var(2)")
	if err != nil {
		t.Fatal(err)
	}
	ctx.Vars[1], ctx.Vars[2], ctx.Root.Vars[2] = 7, 1, 100
	got, err := expr.EvalMut(ctx)
	if err != nil || got.Int() != 10 {
		t.Fatalf("the expression = %v, %v, want 10: its value is the reader's", got, err)
	}
	if ctx.Root.Vars[1] != 10 || ctx.Vars[1] != 7 {
		t.Errorf("var(1) of the root = %d and of the reader = %d, want 10 and 7", ctx.Root.Vars[1], ctx.Vars[1])
	}
}

func TestEvaluate_RedirectionsChainedDeeperThanTheScratchLevels_ReadTheSameAsShallowOnes(t *testing.T) {
	ctx := redirectCtx()
	ctx.IsHelper = false
	// Helper 1 of helper 1 of ... six levels down, var(0) = 3 in the last.
	chain := &Context{HelperID: 1}
	chain.Vars[0] = 3
	for range 5 {
		chain = &Context{HelperID: 1, Helpers: []*Context{chain}}
	}
	ctx.Helpers = []*Context{chain}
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

// A := in a redirection writes in the fighter it names only: a variable of the root (var(60) and up, fvar(40) and up,
// sysfvar, map) is not read in P2 afterwards.
func TestEvaluate_AssignmentOfAVariableOfTheRoot_IsNotSeenByTheNextRedirectionToP2(t *testing.T) {
	for _, tc := range []struct{ assign, read string }{
		{"Root,var(70) := 1", "P2,var(70)"},
		{"Root,fvar(45) := 1.5", "P2,fvar(45)"},
		{"Root,sysfvar(0) := 2.5", "P2,sysfvar(0)"},
		{"Root,map(x) := 3", "P2,map(x)"},
	} {
		ctx := redirectCtx()
		ctx.P2.Side = match.SideP2
		if _, err := EvaluateMut(tc.assign, ctx); err != nil {
			t.Fatalf("%q: %v", tc.assign, err)
		}
		v, err := EvaluateMut(tc.read, ctx)
		if err != nil {
			t.Fatalf("%q: %v", tc.read, err)
		}
		if v.Number != 0 {
			t.Errorf("%q after %q = %v, want 0 (the assignment is the root's)", tc.read, tc.assign, v.Number)
		}
	}
}

// A := in a redirection writes the variables and the maps of the fighter it names, not those of the fighter that reads.
func TestEvaluate_AssignmentInARedirection_DoesNotWriteTheFightersOwnMapsOrVariables(t *testing.T) {
	ctx := redirectCtx()
	ctx.Maps = map[string]Value{}
	ctx.Root.Vars[2] = 4
	for _, expr := range []string{"Root,var(2) := 9", "Root,map(y) := 1", "Root,var(70) := 5"} {
		if _, err := EvaluateMut(expr, ctx); err != nil {
			t.Fatalf("%q: %v", expr, err)
		}
	}
	if ctx.Root.Vars[2] != 9 || len(ctx.Maps) != 0 || len(ctx.ExtraVars) != 0 || ctx.Vars[2] != 0 {
		t.Errorf("after the assignments: root var(2) %d, maps %v, extra vars %v, own var(2) %d, want 9, none, none, 0", ctx.Root.Vars[2], ctx.Maps, ctx.ExtraVars, ctx.Vars[2])
	}
}

// Nothing a redirection that writes nothing reads leaves a trace in the fighter it read: after a battery of redirected
// triggers, Random included, it is as it was (the match's random seed is the reader's).
func TestEvaluate_RedirectedTriggers_LeaveTheFighterReadAsItWas(t *testing.T) {
	ctx := redirectCtx()
	ctx.RandSeed = 777
	ctx.Root.Vars[3] = 2
	ctx.Root.Position = match.Position{X: 12, Y: -3}
	want := *ctx.Root
	for _, expr := range []string{"Root,Random", "Root,Var(3) + Pos X", "Root,P2Dist X", "Root,Time", "Root,StateNo = 0", "Root,Anim"} {
		evalInt(t, expr, ctx)
	}
	if !reflect.DeepEqual(*ctx.Root, want) {
		t.Errorf("the fighter a redirection read is not as it was")
	}
}

// A fighter read through a redirection has a P2 of its own, the enemy nearest to it: the reader,
// seen from the other side (Char.p2, v1.0.0, char.go:5136-5146, 14247-14317).
func TestEvaluate_RedirectedP2_IsTheReaderOneOnOne(t *testing.T) {
	ctx := &Context{}
	ctx.Side, ctx.StateNo, ctx.Position = match.SideP2, 1050, match.Position{X: -30}
	ctx.P2 = &Context{}
	ctx.P2.Side, ctx.P2.Position, ctx.P2.Facing = match.SideP1, match.Position{X: 45}, match.FacingLeft
	if got := evalInt(t, "enemynear,P2Dist X", ctx); got != 75 {
		t.Errorf("enemynear,P2Dist X = %d, want 75", got)
	}
	if got := evalInt(t, "enemy,P2StateNo", ctx); got != 1050 {
		t.Errorf("enemy,P2StateNo = %d, want the reader's 1050", got)
	}
	ctx.OverKO = true
	if got := evalInt(t, "enemynear,P2Dist X", ctx); got != 0 {
		t.Errorf("with the reader KO = %d, want 0", got)
	}
	helper := &Context{}
	helper.Side, helper.IsHelper, helper.Position = match.SideP2, true, match.Position{X: 500}
	helper.P2 = ctx.P2
	helper.Root = &Context{}
	helper.Root.Side, helper.Root.Position = match.SideP2, match.Position{X: -30}
	if got := evalInt(t, "enemynear,P2Dist X", helper); got != 75 {
		t.Errorf("read by a helper = %d, want 75, the distance to its player", got)
	}
}

func TestEvaluate_RedirectedP2_IsItsNearestEnemyInATeam(t *testing.T) {
	ctx := &Context{}
	ctx.Side, ctx.Position, ctx.Team.Slot = match.SideP1, match.Position{X: -100}, 0
	ctx.Players = make([]*Context, match.MaxPlayers)
	for slot, x := range []float64{-100, 60, 20, 150} {
		p := &Context{}
		ctx.Players[slot] = p
		p.Players = ctx.Players
		p.Side, p.Position, p.Facing, p.Team.Slot = match.Side(slot%2), match.Position{X: x}, match.FacingLeft, slot
	}
	if got := evalInt(t, "enemy(0),P2Dist X", ctx); got != 40 {
		t.Errorf("enemy(0),P2Dist X = %d, want 40, to the reader's partner", got)
	}
}

// Seen from the other side, the reader is the enemy: Enemy, EnemyNear and NumEnemy find it, KO or not, where
// the P2 leaves it out (v1.0.0, char.go:14281-14293; drill-versions, tick 366).
func TestEvaluate_RedirectedEnemies_AreTheReader(t *testing.T) {
	ctx := &Context{}
	ctx.Side, ctx.StateNo = match.SideP2, 1050
	ctx.P2 = &Context{}
	ctx.P2.Side = match.SideP1
	for _, stateNo := range []int{1050, 5150} {
		ctx.StateNo, ctx.OverKO = stateNo, stateNo == 5150
		if got := evalInt(t, "EnemyNear, NumEnemy", ctx); got != 1 {
			t.Errorf("in state %d: EnemyNear, NumEnemy = %d, want 1", stateNo, got)
		}
		if got := evalInt(t, "EnemyNear, Enemy, StateNo", ctx); got != stateNo {
			t.Errorf("EnemyNear, Enemy, StateNo = %d, want %d", got, stateNo)
		}
	}
}

// P2BodyDist Y is the gap between the bodies when an Ikemen GO character reads it, of another too
// (v1.0.0, char.go:9137-9145; drill-versions-ik, tick 372).
func TestEvaluate_RedirectedP2BodyDistY_FollowsTheReadersVersion(t *testing.T) {
	ctx := &Context{IkemenChar: true, MugenVersion: [2]int{1, 1}}
	ctx.Side, ctx.Position = match.SideP1, match.Position{Y: 200}
	ctx.P2 = &Context{MugenVersion: [2]int{1, 0}}
	ctx.P2.Side = match.SideP2
	bodies := evalInt(t, "EnemyNear, P2BodyDist Y", ctx)
	ctx.IkemenChar, ctx.MugenVersion = false, [2]int{1, 0}
	points := evalInt(t, "EnemyNear, P2BodyDist Y", ctx)
	if points != -200 || bodies == points {
		t.Errorf("read by a MUGEN character %d, by an Ikemen GO one %d, want -200 and the gap between the bodies", points, bodies)
	}
}
