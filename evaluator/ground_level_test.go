package evaluator

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// Pos Y is the height above the ground less the ground level a GroundLevelOffset gave, and GroundLevel reads that offset, both
// in the space of the reader (bytecode.go:2310, 3631).
func TestEval_GroundLevelOffset_MovesPosYAndIsReadByGroundLevel(t *testing.T) {
	ctx := Context{FighterState: match.FighterState{Position: match.Position{Y: 4}}, GroundLevelOffset: 10}
	for expr, want := range map[string]float64{"Pos Y": -14, "GroundLevel": 10} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
	ctx.GroundLevelOffset = 0
	for expr, want := range map[string]float64{"Pos Y": -4, "GroundLevel": 0} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("without an offset %s = %v, want %v", expr, got, want)
		}
	}
}
