package evaluator

import (
	"math"
	"testing"
)

// char.go:13001: the final defence is [Data] defence times DefenceMulSet,
// the SuperPause p2defmul and the fall multipliers, over 100.
func TestFinalDefence_IncludesTheSuperAndFallMultipliers(t *testing.T) {
	c := Context{SuperDefenceMul: 1.5, FallDefenceMul: 2}
	if got := c.FinalDefence(); got != 3 {
		t.Errorf("FinalDefence = %v, want 1 * 1.5 * 2 = 3", got)
	}
	var plain Context
	if got := plain.FinalDefence(); got != 1 {
		t.Errorf("FinalDefence without multipliers = %v, want 1", got)
	}
}

// char.go:12428 of v1.0.0 reckons it in float32: a guard damage of 2 over a defence of 80 is
// just under 2.5, so 2 and not 3 (ranma-ranko-vs-rayman of the collection, tick 296).
func TestFinalDefence_IsAFloat32(t *testing.T) {
	consts := parseConstantsText(t, "[Data]\ndefence = 80\n")
	c := Context{Consts: consts}
	if got := math.Round(2 / c.FinalDefence()); got != 2 {
		t.Errorf("2 over a defence of 80 = %v, want 2", got)
	}
}
