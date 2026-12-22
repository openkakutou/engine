package statemachine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// Expected values: Ikemen GO's Random from seed 12345 (common.go:20-27) and
// RandF (common.go:64-66) on float32, worked out apart from the engine:
// RandF(-5, 5) = -4.033834457397461 (seed then 207482415), then
// RandF(-1.5, 1.5) = 1.001983880996704 (seed then 1790989824), then a third
// draw leaves the seed at 2035175616.
const (
	randomSeed       = 12345
	drawnX           = -4.033834457397461
	drawnY           = 1.001983880996704
	seedAfterTwo     = 1790989824
	seedAfterThree   = 2035175616
	posXPlusDrawn    = 95.9661636352539
	posYPlusDrawn    = -18.998016357421875
	seedAfterOneDraw = 207482415
)

// Explod's random adds a draw of RandF(-v/2, v/2) to each of pos's parts
// (bytecode.go:6843-6851).
func TestApplyController_Explod_OffsetsItsPositionByRandom(t *testing.T) {
	ctx := evaluator.Context{RandSeed: randomSeed}
	if err := applyCtrl(t, &ctx, "Explod", map[string]string{"anim": "0", "pos": "100,-20", "random": "10,3"}); err != nil {
		t.Fatal(err)
	}
	if len(ctx.NewExplods) != 1 {
		t.Fatalf("%d explods, want 1", len(ctx.NewExplods))
	}
	if got := ctx.NewExplods[0].Pos; got != [2]float64{posXPlusDrawn, posYPlusDrawn} {
		t.Errorf("pos = %v, want [%v %v]", got, posXPlusDrawn, posYPlusDrawn)
	}
	if ctx.RandSeed != seedAfterTwo {
		t.Errorf("seed = %d, want %d", ctx.RandSeed, seedAfterTwo)
	}
}

// A third part is drawn too (the engine has no depth to give it to).
func TestApplyController_Explod_DrawsForTheThirdPartOfRandom(t *testing.T) {
	ctx := evaluator.Context{RandSeed: randomSeed}
	if err := applyCtrl(t, &ctx, "Explod", map[string]string{"anim": "0", "random": "10,3,6"}); err != nil {
		t.Fatal(err)
	}
	if ctx.RandSeed != seedAfterThree {
		t.Errorf("seed = %d, want %d", ctx.RandSeed, seedAfterThree)
	}
}

// Without random, nothing is drawn.
func TestApplyController_Explod_DrawsNothingWithoutRandom(t *testing.T) {
	ctx := evaluator.Context{RandSeed: randomSeed}
	if err := applyCtrl(t, &ctx, "Explod", map[string]string{"anim": "0", "pos": "1,2"}); err != nil {
		t.Fatal(err)
	}
	if ctx.RandSeed != randomSeed {
		t.Errorf("seed = %d, want %d", ctx.RandSeed, randomSeed)
	}
}

// ModifyExplod draws once for all the explods it changes
// (bytecode.go:7276-7297) and only when it finds one.
func TestApplyController_ModifyExplod_DrawsRandomOnceWhenAnExplodMatches(t *testing.T) {
	ctx := evaluator.Context{RandSeed: randomSeed, ExplodIDs: []int{7, 7}, IkemenChar: true}
	if err := applyCtrl(t, &ctx, "ModifyExplod", map[string]string{"id": "7", "random": "10,3"}); err != nil {
		t.Fatal(err)
	}
	m := ctx.ModifiedExplods[0]
	if m.PosOffset != [2]float64{drawnX, drawnY} {
		t.Errorf("offset = %v, want [%v %v]", m.PosOffset, drawnX, drawnY)
	}
	if ctx.RandSeed != seedAfterTwo {
		t.Errorf("seed = %d, want %d", ctx.RandSeed, seedAfterTwo)
	}
}

func TestApplyController_ModifyExplod_DrawsNothingWhenNoExplodMatches(t *testing.T) {
	ctx := evaluator.Context{RandSeed: randomSeed, ExplodIDs: []int{3}, IkemenChar: true}
	if err := applyCtrl(t, &ctx, "ModifyExplod", map[string]string{"id": "7", "random": "10,3"}); err != nil {
		t.Fatal(err)
	}
	if ctx.RandSeed != randomSeed {
		t.Errorf("seed = %d, want %d", ctx.RandSeed, randomSeed)
	}
}

// A MUGEN character's ModifyExplod without a postype reads no position
// parameter (paramLock, bytecode.go:7177).
func TestApplyController_ModifyExplod_DrawsNothingForAMugenCharacterWithoutPostype(t *testing.T) {
	ctx := evaluator.Context{RandSeed: randomSeed, ExplodIDs: []int{7}}
	if err := applyCtrl(t, &ctx, "ModifyExplod", map[string]string{"id": "7", "random": "10"}); err != nil {
		t.Fatal(err)
	}
	if ctx.RandSeed != randomSeed {
		t.Errorf("seed = %d, want %d", ctx.RandSeed, randomSeed)
	}
}

// An Explod made earlier in the same tick is one ModifyExplod finds.
func TestApplyController_ModifyExplod_FindsAnExplodMadeThisTick(t *testing.T) {
	ctx := evaluator.Context{RandSeed: randomSeed, IkemenChar: true}
	if err := applyCtrl(t, &ctx, "Explod", map[string]string{"id": "7", "anim": "0"}); err != nil {
		t.Fatal(err)
	}
	if err := applyCtrl(t, &ctx, "ModifyExplod", map[string]string{"id": "7", "random": "10"}); err != nil {
		t.Fatal(err)
	}
	if ctx.RandSeed != seedAfterOneDraw {
		t.Errorf("seed = %d, want %d", ctx.RandSeed, seedAfterOneDraw)
	}
}

// GameMakeAnim's random is drawn here, and the drawn offsets are given to the
// game with the event, so it adds them to pos without a generator of its own
// (bytecode.go:7829-7843).
func TestApplyController_GameMakeAnim_ReportsTheRandomOffsetItDrew(t *testing.T) {
	ctx := evaluator.Context{RandSeed: randomSeed}
	if err := applyCtrl(t, &ctx, "GameMakeAnim", map[string]string{"value": "5", "pos": "10,0", "random": "10,3"}); err != nil {
		t.Fatal(err)
	}
	got := ctx.Events[0].Param("randomoffset").Values
	if !sameValues(got, []float64{drawnX, drawnY}) {
		t.Errorf("randomoffset = %v, want [%v %v]", got, drawnX, drawnY)
	}
	if ctx.RandSeed != seedAfterTwo {
		t.Errorf("seed = %d, want %d", ctx.RandSeed, seedAfterTwo)
	}
}
