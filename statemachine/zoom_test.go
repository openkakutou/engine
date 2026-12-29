package statemachine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// zoom.Run (v1.0.0, bytecode.go:11687-11746).
func TestApplyController_ZoomIsReportedInTheCommonSpace(t *testing.T) {
	ctx := evaluator.Context{LocalScl: 0.25}
	if err := applyCtrl(t, &ctx, "Zoom", map[string]string{"pos": "40, -200", "scale": "1.25", "lag": ".25", "time": "26"}); err != nil {
		t.Fatal(err)
	}
	if len(ctx.Events) != 1 || ctx.Events[0].Type != "Zoom" {
		t.Fatalf("events = %+v, want one Zoom", ctx.Events)
	}
	for name, want := range map[string][]float64{"pos": {10, -50}, "scale": {1.25}, "lag": {0.25}, "time": {26}} {
		if got := ctx.Events[0].Param(name).Values; !sameValues(got, want) {
			t.Errorf("%s %v, want %v", name, got, want)
		}
	}
}

func TestApplyController_ZoomLeavesOutWhatIsOutOfRange(t *testing.T) {
	var ctx evaluator.Context
	if err := applyCtrl(t, &ctx, "Zoom", map[string]string{"scale": "0", "lag": "1.5", "endlag": "-1", "time": "3"}); err != nil {
		t.Fatal(err)
	}
	if params := ctx.Events[0].Params; len(params) != 1 || params[0].Name != "time" {
		t.Errorf("params = %+v, want time alone", params)
	}
	if len(ctx.Warnings) != 3 {
		t.Errorf("warnings = %q, want 3", ctx.Warnings)
	}
}
