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

// GameMakeAnim makes an explod of its fighter with the id 0, a common animation unless S is written, moved by what
// its random draws (v1.0.0, bytecode.go:7214-7271; the match homer-vs-computer-riesz, tick 805).
func TestApplyController_GameMakeAnim_MakesAnExplod(t *testing.T) {
	for _, tc := range []struct {
		value, under string
		common       bool
		layer        int
	}{{"5", "0", true, 1}, {"S5", "1", false, 0}} {
		ctx := evaluator.Context{RandSeed: randomSeed}
		if err := applyCtrl(t, &ctx, "GameMakeAnim", map[string]string{"value": tc.value, "pos": "10,0", "random": "10,3", "under": tc.under}); err != nil {
			t.Fatal(err)
		}
		if len(ctx.NewExplods) != 1 {
			t.Fatalf("value %s: %d explods, want 1", tc.value, len(ctx.NewExplods))
		}
		made := ctx.NewExplods[0]
		if made.ID != 0 || made.Anim != 5 || made.Common != tc.common || made.LayerNo != tc.layer || made.PosType != "p1" {
			t.Errorf("value %s: made %+v", tc.value, made)
		}
		if !sameValues(made.Pos[:], []float64{float64(float32(10) + float32(drawnX)), drawnY}) {
			t.Errorf("value %s: pos = %v, want 10 + %v, %v", tc.value, made.Pos, drawnX, drawnY)
		}
		if ctx.RandSeed != seedAfterTwo {
			t.Errorf("value %s: seed = %d, want %d", tc.value, ctx.RandSeed, seedAfterTwo)
		}
	}
}

// The shards of a broken guard draw their animation after the prefix GO (guardbreak.zss, v1.0.0): one of the three, and the
// next Explod draws the next number.
func TestApplyController_Explod_DrawsAnAnimationOfThePrefixGO(t *testing.T) {
	ctx := evaluator.Context{RandSeed: randomSeed, IkemenChar: true, GoFxAnims: map[int]int{5400: 32, 5401: 32, 5402: 32}}
	made := map[int]bool{}
	for range 40 {
		if err := applyCtrl(t, &ctx, "Explod", map[string]string{"anim": "GO 5400 + randomRange(0, 2)"}); err != nil {
			t.Fatal(err)
		}
		e := ctx.NewExplods[len(ctx.NewExplods)-1]
		if !e.GoFx || !e.Common {
			t.Fatalf("explod %+v, want one of data/gofx", e)
		}
		made[e.Anim] = true
	}
	if len(ctx.NewExplods) != 40 || len(made) != 3 || !made[5400] || !made[5401] || !made[5402] {
		t.Errorf("%d explods of the animations %v, want 40 of 5400 to 5402", len(ctx.NewExplods), made)
	}
}
