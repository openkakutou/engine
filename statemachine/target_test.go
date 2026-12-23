package statemachine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// TargetBind has no value parameter: Ikemen GO does not read one a file writes
// (compiler_functions.go:2979-3004), Giran's "value = 0,0" included.
func TestApplyController_TargetBind_AValueIsNotRead(t *testing.T) {
	ctx := apply(t, controller("TargetBind", "value", "90,-120", "pos", "5, -6"), evaluator.Context{})
	if len(ctx.TargetOps) != 1 || ctx.TargetOps[0].X != 5 || ctx.TargetOps[0].Y != -6 {
		t.Errorf("TargetOps = %+v, want one bind at 5, -6", ctx.TargetOps)
	}
}
