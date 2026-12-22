package statemachine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// projscale is the projectile's own drawing scale, 1, 1 when absent or with a
// single value for x (bytecode.go:8856-8860).
func TestApplyController_Projectile_ReadsProjscale(t *testing.T) {
	for name, tc := range map[string]struct {
		params map[string]string
		want   [2]float64
	}{
		"both":   {map[string]string{"projanim": "1", "projscale": "0.5, 2"}, [2]float64{0.5, 2}},
		"x only": {map[string]string{"projanim": "1", "projscale": "3"}, [2]float64{3, 1}},
		"absent": {map[string]string{"projanim": "1"}, [2]float64{1, 1}},
	} {
		var ctx evaluator.Context
		if err := applyCtrl(t, &ctx, "Projectile", tc.params); err != nil {
			t.Fatal(err)
		}
		if got := ctx.NewProjectiles[0].Scale; got != tc.want {
			t.Errorf("%s: scale = %v, want %v", name, got, tc.want)
		}
	}
}

// A Helper's size.* parameters are kept under the names Const() reads
// (bytecode.go:6191-6226): the sizeboxes' back and top are positive there.
func TestApplyController_Helper_ReadsItsSizeParameters(t *testing.T) {
	var ctx evaluator.Context
	params := map[string]string{"stateno": "0", "size.xscale": "0.5", "size.ground.back": "12", "size.head.pos": "-3, -70", "size.proj.doscale": "1"}
	if err := applyCtrl(t, &ctx, "Helper", params); err != nil {
		t.Fatal(err)
	}
	want := map[string]float64{"size.xscale": 0.5, "size.ground.back": 12, "size.head.pos.x": -3, "size.head.pos.y": -70, "size.proj.doscale": 1}
	got := ctx.NewHelpers[0].Size
	if len(got) != len(want) {
		t.Errorf("size = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("size[%s] = %v, want %v", k, got[k], v)
		}
	}
}
