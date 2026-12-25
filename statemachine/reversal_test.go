package statemachine

import (
	"strconv"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// A ReversalDef evaluates its numbers each time it runs, whether it reverses or not (bytecode.go:8686-8695): Iroha's
// draws one of two p1stateno a tick.
func TestApplyController_AReversalDefDrawsWhereItRuns(t *testing.T) {
	ctrl := cns.Controller{Type: "ReversalDef", Parameters: map[string]string{"reversal.attr": "A, NA", "p1stateno": "1350+(random%2)*30"}}
	ctx, drawn := evaluator.Context{RandSeed: 4242}, evaluator.Context{RandSeed: 4242}
	for range 2 {
		if _, err := ApplyController(ctrl, &ctx, nil); err != nil {
			t.Fatal(err)
		}
		v, err := evaluator.EvaluateMut("1350+(random%2)*30", &drawn)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := ctx.Reversal["p1stateno"], strconv.Itoa(v.Int()); got != want || ctx.RandSeed != drawn.RandSeed {
			t.Errorf("p1stateno %q and seed %d, want %q and %d", got, ctx.RandSeed, want, drawn.RandSeed)
		}
	}
}
