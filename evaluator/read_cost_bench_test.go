package evaluator

import "testing"

// BenchmarkRead_OnAnotherFighter times a trigger read on the reader itself and on another fighter, for the
// decision of backlog item 146 (docs/tick-cost.md). Ctrl takes the general path of a redirection (enterRedirect: the
// reading state is set beside the fighter and put back), StateNo the one that reads the field in the fighter
// (intField.onOpponent). Run with
// go test ./evaluator -run '^$' -bench BenchmarkRead_OnAnotherFighter.
func BenchmarkRead_OnAnotherFighter(b *testing.B) {
	reader := &Context{}
	reader.Ctrl, reader.StateNo = true, 10
	reader.P2 = &Context{Ctrl: true}
	reader.P2.StateNo = 20
	for _, trigger := range []string{"Ctrl", "StateNo"} {
		own, through := benchExpr(b, trigger), benchExpr(b, "p2, "+trigger)
		b.Run(trigger+"/the reader itself", func(b *testing.B) {
			for b.Loop() {
				evalOnce(b, own, reader)
			}
		})
		b.Run(trigger+"/another fighter", func(b *testing.B) {
			for b.Loop() {
				evalOnce(b, through, reader)
			}
		})
	}
}

func benchExpr(b *testing.B, expr string) *Expression {
	b.Helper()
	e, err := cachedParse(expr)
	if err != nil {
		b.Fatal(err)
	}
	return e
}

// evalOnce is not a helper (b.Helper costs more than the read it wraps).
func evalOnce(b *testing.B, e *Expression, ctx *Context) {
	if _, err := e.EvalMut(ctx); err != nil {
		b.Fatal(err)
	}
}
