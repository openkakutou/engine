package evaluator

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// The place the distances of a bound MUGEN fighter are counted from includes the offset a PosSet or a PosAdd gave its
// bind for the tick (distX and distY, v1.0.0, char.go:8989, 9007): y as written, down positive, so up in the engine's.
func TestDistancePlace_OfABoundFighter_CountsWhatAPosAddGaveItsBind(t *testing.T) {
	ctx := &Context{Bind: HelperBind{Time: 1, Pos: [2]float64{10, 4}}, BindPosAdd: [2]float64{5, 2}}
	binder := Placement{Valid: true, FighterState: match.FighterState{Position: match.Position{X: 100, Y: 0}, Facing: match.FacingRight}, Scl: 1}
	got := DistancePlace(ctx, binder)
	if got.X != 115 || got.Y != -6 {
		t.Errorf("place = %v, want 115, -6 (binder + bind + what the PosAdd gave, y down as written)", got)
	}
}
