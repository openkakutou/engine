package statemachine

import (
	"fmt"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func shiftOf(t *testing.T, ctx *evaluator.Context, input, output string) {
	t.Helper()
	run(t, ctx, "ShiftInput", map[string]string{"input": input, "output": output})
}

// shiftInput.Run (bytecode.go:15378-15416): a source already mapped gets the new destination, another is added; a source
// of none alone does nothing, with a destination of none it forgets every pair.
func TestShiftInput_AddsReplacesAndForgets(t *testing.T) {
	var ctx evaluator.Context
	shiftOf(t, &ctx, "a", "b")
	shiftOf(t, &ctx, "U", "none")
	shiftOf(t, &ctx, "a", "x")
	if got := fmt.Sprint(ctx.InputShift); got != "[[4 7] [0 -1]]" {
		t.Errorf("pairs %s, want [[4 7] [0 -1]] (a moved to x, U dropped)", got)
	}
	shiftOf(t, &ctx, "none", "L")
	if len(ctx.InputShift) != 2 {
		t.Errorf("a source of none with a destination changed the pairs: %v", ctx.InputShift)
	}
	shiftOf(t, &ctx, "NONE", "none")
	if len(ctx.InputShift) != 0 {
		t.Errorf("none to none left %v, want no pair", ctx.InputShift)
	}
}

// B and F, and names that are no key, are refused as v1.0.0 refuses them when it reads the character.
func TestShiftInput_RefusesWhatIsNoKey(t *testing.T) {
	for _, name := range []string{"B", "F", "q", "", "LL"} {
		var ctx evaluator.Context
		_, err := ApplyController(cns.Controller{Type: "ShiftInput", Parameters: map[string]string{"input": name, "output": "a"}}, &ctx, nil)
		if err == nil {
			t.Errorf("input %q accepted, want an error", name)
		}
	}
}

// v1.0.0 writes the pairs on the fighter that runs the controller, a redirectid naming another fighter or not
// (shiftInput.Run uses c, not crun, bytecode.go:15395-15413).
func TestShiftInput_WithARedirectID_StillWritesOnTheRunner(t *testing.T) {
	runner, enemy := redirectedPair()
	params := map[string]string{"redirectid": "enemynear, ID", "input": "a", "output": "b"}
	if err := controllers["shiftinput"].runText(cns.Controller{Type: "ShiftInput", Parameters: params}, runner); err != nil {
		t.Fatal(err)
	}
	if len(runner.InputShift) != 1 || len(enemy.InputShift) != 0 {
		t.Errorf("pairs on the runner %v, on the enemy %v, want one on the runner and none on the enemy", runner.InputShift, enemy.InputShift)
	}
}
