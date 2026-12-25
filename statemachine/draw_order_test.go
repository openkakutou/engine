package statemachine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// explodSub (compiler_functions.go:862-1146): an Explod evaluates every parameter, angle among them, in one order, its
// random between pos and vel. The hit sparks of a corpus character turn by angle = random%180, a draw the
// real program makes at each.
func TestApplyController_AnExplodDrawsForEveryParameterInTheCompilersOrder(t *testing.T) {
	const seed = 4242
	draws := func(n int) (values [5]float64, last int32) {
		ctx := evaluator.Context{RandSeed: seed}
		for i := range n {
			v, err := evaluator.EvaluateMut("Random", &ctx)
			if err != nil {
				t.Fatal(err)
			}
			values[i] = v.Number
		}
		return values, ctx.RandSeed
	}
	ctx := evaluator.Context{RandSeed: seed}
	// The controller runs again and again: a second Explod draws as the first one did.
	other := evaluator.Context{RandSeed: 99}
	ctrl := cns.Controller{Type: "Explod", Parameters: map[string]string{
		"anim": "S10+random", "pos": "random, 0", "random": "4", "angle": "random%180", "removetime": "random",
	}}
	for _, c := range []*evaluator.Context{&other, &ctx} {
		if _, err := ApplyController(ctrl, c, nil); err != nil {
			t.Fatal(err)
		}
	}
	want, last := draws(5)
	if ctx.RandSeed != last {
		t.Fatalf("seed %d after the Explod, want %d: five draws (pos, random, removetime, anim, angle)", ctx.RandSeed, last)
	}
	e := ctx.NewExplods[0]
	// random = 4 moves pos by up to 2 either way.
	if d := e.Pos[0] - want[0]; d < -2 || d > 2 {
		t.Errorf("pos %v, want %v within 2", e.Pos[0], want[0])
	}
	if e.RemoveTime != int(want[2]) || e.Anim != 10+int(want[3]) {
		t.Errorf("removetime %d and anim %d, want %v and %v", e.RemoveTime, e.Anim, want[2], 10+want[3])
	}
}
