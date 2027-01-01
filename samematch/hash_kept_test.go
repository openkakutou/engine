package samematch

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// The scale of the boxes a TransformClsn left is state that lasts: a context that has one does not digest as one that has none,
// and a fighter that never wrote one digests as it did before the field existed (unset, it is not read).
func TestDigest_ReadsTheScaleOfTheBoxesOnlyWhenSet(t *testing.T) {
	var plain, scaled evaluator.Context
	scaled.ClsnScaleKept = evaluator.ClsnScaleKept{Mul: [2]float64{2, 1}, Set: true}
	if Digest(&plain) == Digest(&scaled) {
		t.Error("a scale of the boxes of 2 digests as none")
	}
	other := scaled
	other.ClsnScaleKept.Mul[0] = 3
	if Digest(&scaled) == Digest(&other) {
		t.Error("scales of 2 and 3 digest the same")
	}
}
