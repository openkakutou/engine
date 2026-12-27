package statemachine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// ModifyExplod evaluates its id once (bytecode.go modifyExplod.Run): an id
// reading Random draws one number, not two.
func TestApplyController_ModifyExplod_EvaluatesItsIDOnce(t *testing.T) {
	ctx := evaluator.Context{RandSeed: 12345}
	once := ctx
	if _, err := evaluator.EvaluateMut("Random", &once); err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyController(controller("ModifyExplod", "id", "Random"), &ctx, func(int) bool { return true }); err != nil {
		t.Fatal(err)
	}
	if ctx.RandSeed != once.RandSeed {
		t.Errorf("seed after ModifyExplod = %d, want %d (one Random draw)", ctx.RandSeed, once.RandSeed)
	}
	if n := len(ctx.ModifiedExplods); n != 1 {
		t.Fatalf("%d modifications, want 1", n)
	}
}

// A .cns file writes a postype by its first letter (paramPostype, v1.0.0, compiler.go:6270-6297):
// "L" is left. Seen in chaka-moves-1, tick 210.
func TestPosTypeOf_ReadsTheFirstLetter(t *testing.T) {
	for raw, want := range map[string]string{"L": "left", "P2": "p2", "p2head": "p2", "p": "p1", "Front": "front", " back ": "back", "r": "right", "none": "none", "x": "x", "": ""} {
		if got := posTypeOf(raw); got != want {
			t.Errorf("posTypeOf(%q) = %q, want %q", raw, got, want)
		}
	}
}
