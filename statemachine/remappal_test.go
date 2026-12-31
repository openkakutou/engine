package statemachine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// remapPal.Run evaluates each parameter once (bytecode.go:12068-12082). A
// character that draws its colour ("dest = 1, 1 + random % 6") moves the
// match's one random sequence by one draw, and the event tells the palette that
// was drawn.
func TestRemapPal_ADrawnPaletteIsDrawnOnce(t *testing.T) {
	once := evaluator.Context{RandSeed: 12345}
	drawn, err := evaluator.EvaluateMut("1 + random % 6", &once)
	if err != nil {
		t.Fatal(err)
	}
	ctx := evaluator.Context{RandSeed: 12345}
	ctrl := cns.Controller{Type: "RemapPal", Parameters: map[string]string{"source": "1, 1", "dest": "1, 1 + random % 6"}}
	if err := applyRemapPal(ctrl, &ctx, &ctx); err != nil {
		t.Fatal(err)
	}
	if ctx.RandSeed != once.RandSeed {
		t.Errorf("seed after RemapPal = %d, want %d (one Random draw)", ctx.RandSeed, once.RandSeed)
	}
	want := [2]int{1, drawn.Int()}
	if len(ctx.PalRemapOps) != 1 || ctx.PalRemapOps[0].Dest != want {
		t.Fatalf("remaps = %+v, want one to %v", ctx.PalRemapOps, want)
	}
	reported := ctx.Events[0].Param("dest").Values
	if len(reported) != 2 || int(reported[1]) != want[1] {
		t.Errorf("the event's dest = %v, want %v", reported, want)
	}
}

// A state's parameters are a map: the draws of an event follow the names, not
// the map, or the same match played twice would differ.
func TestControllerEvent_TwoRandomParametersAreDrawnInTheSameOrderEachTime(t *testing.T) {
	ctrl := cns.Controller{Type: "EnvColor", Parameters: map[string]string{"time": "random", "value": "random", "under": "random", "a": "random"}}
	var first []float64
	for try := range 40 {
		ctx := evaluator.Context{RandSeed: 99}
		e := controllerEvent("EnvColor", ctrl, &ctx)
		got := []float64{e.Param("time").Values[0], e.Param("value").Values[0], e.Param("under").Values[0], e.Param("a").Values[0]}
		if try == 0 {
			first = got
			continue
		}
		for i := range got {
			if got[i] != first[i] {
				t.Fatalf("try %d drew %v, the first %v", try, got, first)
			}
		}
	}
}
