package statemachine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// envShake.Run (v1.0.0, bytecode.go:10302-10333): ampl in the common space, a whole number before and
// after; freq from 0 up, phase within 180.
func TestApplyController_EnvShakeIsInTheCommonSpaceAndWithinItsLimits(t *testing.T) {
	ctx := evaluator.Context{LocalScl: 0.5}
	if err := applyCtrl(t, &ctx, "EnvShake", map[string]string{"time": "12", "ampl": "-7.9", "freq": "-3", "phase": "270"}); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]float64{"time": 12, "ampl": -3, "freq": 0, "phase": 180} {
		if got := ctx.Events[0].Param(name).Values; !sameValues(got, []float64{want}) {
			t.Errorf("%s %v, want %v", name, got, want)
		}
	}
}

// fallEnvShake.Run (bytecode.go:11121): the hit's amplitude times the fighter's ratio.
func TestApplyController_FallEnvShakeIsInTheCommonSpace(t *testing.T) {
	ctx := evaluator.Context{LocalScl: 0.5}
	ctx.GetHit.FallEnvShake = evaluator.EnvShake{Time: 12, Freq: 60, Ampl: -5}
	if err := applyCtrl(t, &ctx, "FallEnvShake", nil); err != nil {
		t.Fatal(err)
	}
	if got := ctx.Events[0].Param("ampl").Values; !sameValues(got, []float64{-2.5}) {
		t.Errorf("ampl %v, want -2.5", got)
	}
}
