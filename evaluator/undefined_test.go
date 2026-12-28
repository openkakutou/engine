package evaluator

import "testing"

// What has nothing to read is undefined: it counts as 0 and false, but its ! is not true, an
// interval with it is neither in nor out, and most functions keep it (v1.0.0,
// bytecode.go:1095-1895; match ramlethal-ex-moves-2, tick 412: a ReversalDef on
// "!target,ishelper" does not run without a target).
func TestEval_UndefinedCountsAsZeroButIsKept(t *testing.T) {
	kept := []string{
		"target,stateno", "!target,ishelper", "!(target,ishelper)", "!!target,ishelper",
		"target,statetype = S", "target,statetype != S", `target,name != "Ryu"`,
		"target,stateno = [0, 10]", "target,stateno != [5, 10]", "5 = [0, 1/0]",
		"1/0", "!(1/0)", "5 % 0", "1.0/0", "Ln(0)", "Ln(-1)", "Log(2, 0)", "Log(0, 2)", "ACos(2)",
		"abs(target,stateno)", "floor(1/0)", "ceil(1/0)", "sin(1/0)", "max(1/0, 5)", "min(5, 1/0)",
		"RandomRange(1/0, 5)", "Round(1/0, 2)", "SelfAnimExist(target,anim)", "NumHelper(target,helperid)", "NumTarget(1/0)",
		"P2Dist X", "P2BodyDist X", "!P2Dist X", "AnimElemTime(1)", "!AnimElemTime(1)", "!(AnimElem = 1)",
		"var(0-1)", "IfElse(1, 1/0, 5)", "Cond(1/0, 5, 1/0)",
	}
	for _, expr := range kept {
		if got := mustEval(t, expr, Context{}); got.Kind != KindUndefined || got.Number != 0 {
			t.Errorf("%s = %+v, want undefined", expr, got)
		}
	}
	counted := map[string]float64{
		"(target,stateno) = 0": 1, "(target,stateno) != 5": 1, "(target,stateno) + 3": 3, "(target,stateno) > 0 - 1": 1,
		"-(1/0) = 0": 1, "(1/0) || 1": 1, "(1/0) && 1": 0, "(1/0) ^^ 1": 1, "Float(1/0)": 0, "Const240p(1/0)": 0,
		"IfElse(1/0, 2, 3)": 3, "~(1/0)": -1,
	}
	for expr, want := range counted {
		if got := mustEval(t, expr, Context{}); got.Kind == KindUndefined || got.Number != want {
			t.Errorf("%s = %+v, want %v", expr, got, want)
		}
	}
}

// Max and Min give a float, of two ints too (v1.0.0, bytecode.go:1790-1812).
func TestEval_MaxAndMinAreFloats(t *testing.T) {
	for expr, want := range map[string]float64{"Max(7, 3) / 2": 3.5, "Min(7, 3) / 2": 1.5} {
		if got := evalFloat(t, expr, Context{}); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

// An int is an int32: a number written past its end is that end, and an operation past it
// wraps (v1.0.0, compiler.go:709-715, bytecode.go:1421-1498).
func TestEval_IntsAreInt32(t *testing.T) {
	for expr, want := range map[string]float64{
		"999999999999999999999999999999999": 2147483647,
		"2147483647 + 1":                    -2147483648, "65536 * 65536": 0, "0 - 2147483647 - 2": 2147483647,
	} {
		if got := evalFloat(t, expr, Context{}); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}
