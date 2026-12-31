package evaluator

import "testing"

// BenchmarkRead_OnAnotherFighter times a trigger read three ways, for the decision of backlog item
// 146 (docs/tick-cost.md): on the reader itself; on another fighter through the copy the reader
// holds, which a redirection reads as the engine does; and on the real Context of that fighter,
// which is read with the reading state of the reader (what enterRedirect sets besides the fighter's
// own fields) and has nothing written on it. Ctrl takes the general path of a redirection,
// StateNo the one that reads the field in the copy. Run with
// go test ./evaluator -run '^$' -bench BenchmarkRead_OnAnotherFighter.
// Not built with the tag comparereadings, which makes every read dearer.
func BenchmarkRead_OnAnotherFighter(b *testing.B) {
	reader := &Context{}
	reader.Ctrl, reader.StateNo = true, 10
	reader.P2 = Opponent{Valid: true, Ctrl: true}
	reader.P2.StateNo = 20
	other := &Context{}
	other.Ctrl, other.StateNo = true, 20
	for _, trigger := range []string{"Ctrl", "StateNo"} {
		own, through := benchExpr(b, trigger), benchExpr(b, "p2, "+trigger)
		b.Run(trigger+"/the reader itself", func(b *testing.B) {
			for b.Loop() {
				evalOnce(b, own, reader)
			}
		})
		b.Run(trigger+"/another through the copy", func(b *testing.B) {
			for b.Loop() {
				evalOnce(b, through, reader)
			}
		})
		b.Run(trigger+"/another's real Context", func(b *testing.B) {
			for b.Loop() {
				before := current
				current = readState{at: other, runner: reader, scl: reader.readerScl(), hitID: reader.playerHitID(), isIkemen: reader.readerIsIkemen()}
				evalOnce(b, own, other)
				current = before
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
