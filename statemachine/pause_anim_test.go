package statemachine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// T-Hawk writes "anim = F 30": the prefix is taken off, the rest is the number
// (getDataPrefix, compiler.go:6425-6460).
func TestApplyController_SuperPauseAnim_TakesThePrefixOff(t *testing.T) {
	for raw, common := range map[string]bool{"F 30": true, "F30": true, "30": true, "S30": false, "s 30": false} {
		ctx := apply(t, controller("SuperPause", "anim", raw), evaluator.Context{})
		if ctx.SuperPause.Anim != 30 || ctx.SuperPause.AnimCommon != common {
			t.Errorf("anim %q = %d, common %v, want 30, %v", raw, ctx.SuperPause.Anim, ctx.SuperPause.AnimCommon, common)
		}
	}
}
