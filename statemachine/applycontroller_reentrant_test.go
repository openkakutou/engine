package statemachine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// A handler that applies a controller to another fighter leaves the Context of the fighter it acts for as it is: the
// one that follows still writes on it.
func TestApplyController_FromAHandlerOnAnotherFighter_LeavesTheActingFighterAlone(t *testing.T) {
	other := &evaluator.Context{}
	RegisterController("ReentrantForTest", func(ctrl cns.Controller, ctx *evaluator.Context) error {
		ctx.Vars[1] = 4
		_, err := ApplyController(cns.Controller{Type: "VarSet", Parameters: map[string]string{"v": "2", "value": "8"}}, other, nil)
		ctx.Vars[3] = 6
		return err
	})
	acting := &evaluator.Context{}
	if _, err := ApplyController(cns.Controller{Type: "ReentrantForTest"}, acting, nil); err != nil {
		t.Fatalf("ApplyController: %v", err)
	}
	if acting.Vars[1] != 4 || acting.Vars[3] != 6 || acting.Vars[2] != 0 {
		t.Errorf("acting fighter vars 1, 2, 3 = %d, %d, %d, want 4, 0, 6", acting.Vars[1], acting.Vars[2], acting.Vars[3])
	}
	if other.Vars[2] != 8 {
		t.Errorf("other fighter var(2) = %d, want 8", other.Vars[2])
	}
}
