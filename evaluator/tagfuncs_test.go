package evaluator

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// The expressions tag.zss uses (data/tag.zss: min, max, randomRange,
// gameOption, map assignment, gameMode, redLife).
func TestEvaluate_TagZssFunctions(t *testing.T) {
	ctx := Context{FighterState: match.FighterState{Health: 600}, RedLife: 640, RandSeed: 1, GameMode: "versus", Team: TeamInfo{LifeShare: true}}
	tests := []struct {
		expr string
		want float64
	}{
		{"min(3, 5)", 3},
		{"max(3, 5)", 5},
		{"min(-2, 1)", -2},
		{"max(2.5, 1)", 2.5},
		{"gameOption(Options.Team.LifeShare)", 1},
		{"gameOption(Options.Time)", 0},
		{"gameMode = \"versus\"", 1},
		{"gameMode = \"survivalcoop\"", 0},
		{"gameMode != \"survivalcoop\"", 1},
		{"redLife", 640},
	}
	for _, tt := range tests {
		v, err := EvaluateMut(tt.expr, &ctx)
		if err != nil {
			t.Errorf("%s: %v", tt.expr, err)
			continue
		}
		if v.Float() != tt.want {
			t.Errorf("%s = %v, want %v", tt.expr, v.Float(), tt.want)
		}
	}
}

func TestEvaluate_RandomRange_StaysInRangeAndAdvancesTheSeed(t *testing.T) {
	ctx := Context{RandSeed: 1}
	v, err := EvaluateMut("randomRange(1, 100)", &ctx)
	if err != nil {
		t.Fatal(err)
	}
	if v.Int() < 1 || v.Int() > 100 || ctx.RandSeed == 1 {
		t.Errorf("randomRange(1, 100) = %d, seed %d, want a value in 1..100 and an advanced seed", v.Int(), ctx.RandSeed)
	}
	// Ikemen GO's Random from seed 1 is 16807 (common.go:30-37), and
	// Rand(1, 100) = 1 + 16807/(IMax/100+1) = 1 + 16807/21474837 = 1.
	if v.Int() != 1 {
		t.Errorf("randomRange(1, 100) from seed 1 = %d, want 1", v.Int())
	}
}

func TestEvaluate_MapAssignment_StoresUnderTheNameAndReadsBack(t *testing.T) {
	ctx := Context{}
	if _, err := EvaluateMut("map(_iksys_tagActive) := 1 + 2", &ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := EvaluateMut("map(\"other\") := 7", &ctx); err != nil {
		t.Fatal(err)
	}
	for expr, want := range map[string]float64{"map(_iksys_tagActive)": 3, "map(other)": 7, "map(unset)": 0} {
		v, err := EvaluateMut(expr, &ctx)
		if err != nil || v.Float() != want {
			t.Errorf("%s = %v, %v, want %v", expr, v.Float(), err, want)
		}
	}
}
