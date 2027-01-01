package evaluator

import "testing"

// With nobody for P2 each read of it is undefined, and an undefined value compares as 0 (v1.0.0, bytecode.go:1099-1112,
// 1525-1534, 1584-1593): the condition of the Statedef -4 of data/tag.zss (:225-236) is true, as it is for a P2 that has
// just come in and was last in the state it is compared to.
func TestEvaluate_ReadsOfNobodyCompareAsZero(t *testing.T) {
	ctx := Context{}
	for _, expr := range []string{
		"(P2, Time) <= 0 && (P2, PrevStateNo) = (P2, Const(data.life))",
		"(P2, Time) = 0",
		"(P2, Life) = (P2, Const(data.life))",
	} {
		v, err := Evaluate(expr, ctx)
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		if !v.Bool() {
			t.Errorf("%s with nobody for P2 = false, want true", expr)
		}
	}
	ctx.P2 = &Context{}
	ctx.P2.Time = 5
	if v, err := Evaluate("(P2, Time) <= 0", ctx); err != nil || v.Bool() {
		t.Errorf("(P2, Time) <= 0 with a P2 that is 5 ticks in = %v, %v, want false", v, err)
	}
}
