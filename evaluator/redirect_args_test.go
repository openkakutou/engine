package evaluator

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// The match probe-clsn; v1.0.0, compiler.go:1124-1126 (OC_nordrun) and 1198-1200 (OC_rdreset).
// OC_run, v1.0.0, bytecode.go:2029-2032: the redirected fighter reads its Cond itself, lengths included.
func TestRedirection_CondKeepsTheLengthsOfTheRedirected(t *testing.T) {
	ctx := Context{P2: Opponent{Valid: true, LocalScl: 0.5}, LocalScl: 1}
	ctx.P2.Side, ctx.P2.Velocity.X = match.SideP2, 8
	for text, want := range map[string]float64{"enemy, Vel X": 4, "enemy, Cond(1, Vel X, 0)": 8, "enemy, IfElse(1, enemy, Vel X, 0)": 4} {
		if got := evalFloat(t, text, ctx); got != want {
			t.Errorf("%s = %v, want %v", text, got, want)
		}
	}
}

// A match has one seed (sys.randseed, v1.0.0, common.go:28-66).
func TestRedirection_DrawsRandomFromTheSeedOfTheMatch(t *testing.T) {
	for _, text := range []string{"enemy, Random", "enemy, RandomRange(0, 999)"} {
		expr, err := Parse(text)
		if err != nil {
			t.Fatal(err)
		}
		ctx := Context{P2: Opponent{Valid: true}, RandSeed: 4321}
		plain := Context{RandSeed: 4321}
		got, err := expr.EvalMut(&ctx)
		if err != nil {
			t.Fatal(err)
		}
		if want := drawRandom(&plain); got.Int() != int(want) || ctx.RandSeed != plain.RandSeed {
			t.Errorf("%s = %v with the seed at %d after, want %d and %d", text, got, ctx.RandSeed, want, plain.RandSeed)
		}
	}
}

func TestRedirection_ReadsItsArgumentsOnTheReader(t *testing.T) {
	ctx := Context{P2: Opponent{Valid: true}}
	ctx.P2.Side = match.SideP2
	ctx.Vars[0], ctx.Vars[2], ctx.Vars[3] = 2, 12, 13
	ctx.P2.Vars[0], ctx.P2.Vars[2], ctx.P2.Vars[3] = 3, 22, 23
	for text, want := range map[string]float64{
		"enemy, Var(Var(0))":                22,
		"enemy, Var(enemy, Var(0))":         23,
		"enemy, Ceil(Var(0))":               2,
		"enemy, IfElse(1, Var(0), 0)":       2,
		"enemy, Cond(1, Var(0), 0)":         3,
		"enemy, playerid(ID), Var(3)":       13,
		"enemy, Var(0)":                     3,
		"enemy, enemy, Var(Var(0))":         12,
		"enemy, enemy, Var(0)":              2,
		"enemy, enemy(Var(3) - 13), Var(0)": 2,
	} {
		if got := evalFloat(t, text, ctx); got != want {
			t.Errorf("%s = %v, want %v", text, got, want)
		}
	}
}

// "player(1), Cond(...)" of player 1 is a plain Cond.
func TestRedirection_CondOnTheReaderItself(t *testing.T) {
	ctx := Context{P2: Opponent{Valid: true}, RandSeed: 4321}
	ctx.P2.Side = match.SideP2
	expr, err := Parse("player(1), Cond(Random >= 0, Var(1) := 7, 0)")
	if err != nil {
		t.Fatal(err)
	}
	current = readState{}
	writes := 0
	ctx.WriteOther = func(*Context, TargetRef, VarOp) error {
		writes++
		return nil
	}
	got, err := expr.EvalMut(&ctx)
	if err != nil || got.Int() != 7 || ctx.Vars[1] != 7 || writes != 0 {
		t.Errorf("= %v, %v, with var(1) = %d and %d writes to others, want 7, 7 and none", got, err, ctx.Vars[1], writes)
	}
}
