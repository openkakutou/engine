package evaluator

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

func TestInputTime_TheCaseOfTheLetterTellsADirectionFromAButton(t *testing.T) {
	var ctx Context
	ctx.InputTimes[2], ctx.InputTimes[5] = 4, -7 // B and b
	for expr, want := range map[string]int{"InputTime(B)": 4, "inputtime(b)": -7, "InputTime(B) = 4 && inputTime(U) = 0": 1} {
		v, err := Evaluate(expr, ctx)
		if err != nil || v.Int() != want {
			t.Errorf("%s = %v, %v, want %d", expr, v, err, want)
		}
	}
	for _, expr := range []string{"InputTime(q)", "InputTime(1)", "InputTime(L)"} {
		if _, err := Evaluate(expr, ctx); err == nil {
			t.Errorf("%s: no error", expr)
		}
	}
}

// v1.0.0, bytecode.go:3357 and 3397.
func TestInputTime_IsUndefinedForAHelperWithoutKeys(t *testing.T) {
	ctx := Context{IsHelper: true}
	ctx.InputTimes[0] = 1
	v, err := Evaluate("InputTime(U) = 1", ctx)
	if err != nil || v.Bool() {
		t.Errorf("without keyctrl: %v, %v, want false", v, err)
	}
	ctx.KeyCtrl[0] = true
	if v, err = Evaluate("InputTime(U) = 1", ctx); err != nil || !v.Bool() {
		t.Errorf("with keyctrl: %v, %v, want true", v, err)
	}
}

func TestPalFXVar_ReadsTheTimeOfTheBackgroundAlone(t *testing.T) {
	v, err := Evaluate("PalFXVar(bg.time)", Context{BGPalFX: match.BGPalFX{Time: 12, Shown: true}})
	if err != nil || v.Int() != 12 {
		t.Errorf("bg.time = %v, %v, want 12", v, err)
	}
	if _, err := Evaluate("PalFXVar(all.time)", Context{}); err == nil {
		t.Error("all.time: no error")
	}
}
