package evaluator

import (
	"testing"

	"github.com/openkakutou/character/air"
)

// A comma with no number after it compares with 0, as no comma does: an
// integer that cannot be read there is 0 (evaluateComparison, required false,
// compiler.go:1115-1134). Zangief (CVS2) writes "(AnimElem=3,)" in state 1350.
func TestEvaluate_AnimElemWithACommaAndNothingAfter_IsTheElementsFirstTick(t *testing.T) {
	anims := map[int]air.Animation{0: {Frames: []air.Frame{{Time: 4}, {Time: 4}, {Time: 4}}}}
	for _, c := range []struct {
		expr    string
		elapsed int
		want    bool
	}{
		{"(AnimElem = 3,)", 8, true},
		{"(AnimElem = 3,)", 9, false},
		{"AnimElem = 3, && 1", 8, true},
		{"AnimElem = 3, && 1", 9, false},
		{"ifelse(1, (AnimElem = 3,), (AnimElem = 2))", 8, true},
		{"AnimElem = 3, 1", 9, true},
	} {
		got, err := EvaluateMut(c.expr, &Context{Anims: anims, AnimElapsed: c.elapsed})
		if err != nil {
			t.Errorf("%q at %d: %v", c.expr, c.elapsed, err)
			continue
		}
		if got.Bool() != c.want {
			t.Errorf("%q at %d = %v, want %v", c.expr, c.elapsed, got, c.want)
		}
	}
}
