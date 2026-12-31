package statemachine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// ModifyExplod evaluates its id once (bytecode.go modifyExplod.Run): an id
// reading Random draws one number, not two.
func TestApplyController_ModifyExplod_EvaluatesItsIDOnce(t *testing.T) {
	ctx := evaluator.Context{RandSeed: 12345, IkemenChar: true}
	ctx.ExplodIDs = everyID()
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

// everyID is an explod for each number Random can give.
func everyID() []int {
	ids := make([]int, 1000)
	for i := range ids {
		ids[i] = i
	}
	return ids
}

// A ModifyExplod of an id nobody has reads nothing more: its other parameters draw no Random
// (v1.0.0, bytecode.go:6615-6627).
func TestApplyController_ModifyExplod_WithoutItsExplodReadsNothing(t *testing.T) {
	ctx := evaluator.Context{RandSeed: 12345, ExplodIDs: []int{3}}
	if _, err := ApplyController(controller("ModifyExplod", "id", "4", "scale", "Random"), &ctx, nil); err != nil {
		t.Fatal(err)
	}
	if ctx.RandSeed != 12345 || len(ctx.ModifiedExplods) != 0 {
		t.Errorf("seed %d, %d modifications, want 12345 and none", ctx.RandSeed, len(ctx.ModifiedExplods))
	}
}

// The parameters of a PlaySnd the engine makes nothing of draw their Random all the same (match
// gohan-z2-moves-3, tick 1321), as those of the controllers it only reports.
func TestApplyController_UnreadParametersDrawTheirRandom(t *testing.T) {
	for _, c := range [][]string{
		{"PlaySnd", "value", "1, 0", "freqmul", ".9 + (random / 5000.0)"},
		{"EnvColor", "value", "Random, 0, 0"},
		{"VictoryQuote", "value", "Random"},
	} {
		ctx := evaluator.Context{RandSeed: 12345}
		once := ctx
		if _, err := evaluator.EvaluateMut("Random", &once); err != nil {
			t.Fatal(err)
		}
		if _, err := ApplyController(controller(c[0], c[1:]...), &ctx, nil); err != nil {
			t.Fatal(err)
		}
		if ctx.RandSeed != once.RandSeed {
			t.Errorf("%s: seed %d, want %d (one draw)", c[0], ctx.RandSeed, once.RandSeed)
		}
	}
}

// An absent explod's ModifyExplod still reads its remappal, before its id, and a MUGEN character's
// without a postype still reads its friction (v1.0.0, compiler_functions.go:858-863,
// bytecode.go:6777).
func TestApplyController_ModifyExplod_DrawsWhatIsReadAllTheSame(t *testing.T) {
	for _, params := range [][]string{
		{"id", "4", "remappal", "1, Random"},
		{"id", "3", "friction", "Random"},
	} {
		ctx := evaluator.Context{RandSeed: 12345, ExplodIDs: []int{3}}
		once := ctx
		if _, err := evaluator.EvaluateMut("Random", &once); err != nil {
			t.Fatal(err)
		}
		if _, err := ApplyController(controller("ModifyExplod", params...), &ctx, nil); err != nil {
			t.Fatal(err)
		}
		if ctx.RandSeed != once.RandSeed {
			t.Errorf("%v: seed %d, want %d (one draw)", params, ctx.RandSeed, once.RandSeed)
		}
	}
}

// The size.* parameters of a Helper are read in the compiler's order, in every run (v1.0.0,
// compiler_functions.go:680-742), and none at all once the player has all the helpers it may.
func TestApplyController_Helper_ReadsItsSizesInOrder(t *testing.T) {
	draws := evaluator.Context{RandSeed: 12345}
	var want [2]float64
	for i := range want {
		v, err := evaluator.EvaluateMut("Random", &draws)
		if err != nil {
			t.Fatal(err)
		}
		want[i] = v.Float()
	}
	ctrl := controller("Helper", "size.xscale", "Random", "size.yscale", "Random")
	for range 50 {
		ctx := evaluator.Context{RandSeed: 12345}
		if _, err := ApplyController(ctrl, &ctx, nil); err != nil {
			t.Fatal(err)
		}
		size := ctx.NewHelpers[0].Size
		if size["size.xscale"] != want[0] || size["size.yscale"] != want[1] {
			t.Fatalf("sizes %v, want xscale %v then yscale %v", size, want[0], want[1])
		}
	}
	full := evaluator.Context{RandSeed: 12345, Helpers: make([]*evaluator.Context, evaluator.HelperMax)}
	if _, err := ApplyController(ctrl, &full, nil); err != nil {
		t.Fatal(err)
	}
	if full.RandSeed != 12345 {
		t.Errorf("a refused helper drew: seed %d", full.RandSeed)
	}
}
