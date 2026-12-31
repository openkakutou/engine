package statemachine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// TargetBind has no value parameter: Ikemen GO does not read one a file writes
// (compiler_functions.go:2979-3004), Giran's "value = 0,0" included.
func TestApplyController_TargetBind_AValueIsNotRead(t *testing.T) {
	var ops []evaluator.TargetOp
	apply(t, controller("TargetBind", "value", "90,-120", "pos", "5, -6"), evaluator.Context{ActOnTarget: recordOps(&ops)})
	if len(ops) != 1 || ops[0].X != 5 || ops[0].Y != -6 {
		t.Errorf("target controllers = %+v, want one bind at 5, -6", ops)
	}
}

// recordOps is an ActOnTarget that only keeps what it is given.
func recordOps(ops *[]evaluator.TargetOp) func(runner, on *evaluator.Context, op evaluator.TargetOp) {
	return func(_, _ *evaluator.Context, op evaluator.TargetOp) { *ops = append(*ops, op) }
}
