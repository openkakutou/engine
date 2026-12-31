package evaluator

import "testing"

// BenchmarkRead_OnAnotherFighter times a trigger read three ways, for the decision of backlog item
// 146 (docs/tick-cost.md): on the reader itself; on another fighter through the copy the reader
// holds, which a redirection reads as the engine does; and on the real Context of that fighter,
// which has the marks of the reader for the time of the reading (what enterRedirect sets besides
// the fighter's own fields) and gets them back. Ctrl takes the general path of a redirection,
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
				lent := lendMarks(other, reader)
				evalOnce(b, own, other)
				lent.giveBack(other)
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

// marks are what a reader leaves on the Context it reads, other than the fighter's own fields.
type marks struct {
	readerScl      float64
	readerHitID    int
	readerIsIkemen bool
	outOfState     bool
	runner         *Context
}

// lendMarks gives other the marks reader leaves in a redirection, and returns what it had. The P2
// is not one of them: Context.P2 is a value, setting it is one more copy of a fighter.
func lendMarks(other, reader *Context) marks {
	had := marks{other.ReaderScl, other.ReaderHitID, other.ReaderIsIkemen, other.OutOfState, redirectRunner}
	other.ReaderScl, other.ReaderHitID = reader.readerScl(), reader.playerHitID()
	other.ReaderIsIkemen, other.OutOfState = reader.readerIsIkemen(), true
	redirectRunner = reader
	return had
}

func (m marks) giveBack(other *Context) {
	other.ReaderScl, other.ReaderHitID, other.ReaderIsIkemen, other.OutOfState = m.readerScl, m.readerHitID, m.readerIsIkemen, m.outOfState
	redirectRunner = m.runner
}
