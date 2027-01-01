package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// Ikemen GO gives the camera charright as two products and a sum in float32, interPos*localscl + edge*localscl
// (char.go:12272-12273), not the sum times the ratio: at a ratio of 1/3, a body at -400.3 with an edge of 17 is
// at -127.76667 and not -127.76666.
func TestCameraTargetOf_EdgesAreTheTwoProductsAddedInFloat32(t *testing.T) {
	ctx := &evaluator.Context{LocalScl: 1.0 / 3, MoveCamera: [2]bool{true, true}}
	ctx.Facing = match.FacingRight
	ctx.InterPos.X = float64(float32(-400.3))
	ctx.Body.Edge = [2]float64{17, 0}

	got := CameraTargetOf(ctx)

	if want := float64(float32(-127.76667)); got.Right != want {
		t.Errorf("right edge %v, want %v", got.Right, want)
	}
	if want := float64(float32(-400.3) * float32(1.0/3)); got.Left != want {
		t.Errorf("left edge %v, want %v, the position alone", got.Left, want)
	}
}
