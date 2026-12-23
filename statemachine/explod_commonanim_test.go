package statemachine

import (
	"github.com/openkakutou/character/air"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// An Explod whose animation the common fightfx does not have is invalid
// (commitExplod, char.go:7385-7394): it is not made and NumExplod does not
// count it, but its random draws were taken before (bytecode.go:6843-6851).
func TestApplyController_Explod_OfACommonAnimationTheFightFxLacksIsNotMade(t *testing.T) {
	ctx := evaluator.Context{RandSeed: randomSeed, CommonAnims: map[int]bool{100: true}}
	if err := applyCtrl(t, &ctx, "Explod", map[string]string{"anim": "F701", "id": "701", "random": "10,3"}); err != nil {
		t.Fatal(err)
	}
	if len(ctx.NewExplods) != 0 || len(ctx.ExplodIDs) != 0 {
		t.Errorf("explods %d, ids %v; want none made and none counted", len(ctx.NewExplods), ctx.ExplodIDs)
	}
	if ctx.RandSeed != seedAfterTwo {
		t.Errorf("seed = %d, want %d (the two draws still happen)", ctx.RandSeed, seedAfterTwo)
	}
}

// One the common fightfx has is made, and so is any when no list is given.
func TestApplyController_Explod_OfACommonAnimationTheFightFxHasIsMade(t *testing.T) {
	for name, anims := range map[string]map[int]bool{"listed": {701: true}, "no list": nil} {
		ctx := evaluator.Context{CommonAnims: anims}
		if err := applyCtrl(t, &ctx, "Explod", map[string]string{"anim": "F701", "id": "701"}); err != nil {
			t.Fatal(err)
		}
		if len(ctx.NewExplods) != 1 || len(ctx.ExplodIDs) != 1 {
			t.Errorf("%s: explods %d, ids %v; want one made and counted", name, len(ctx.NewExplods), ctx.ExplodIDs)
		}
	}
}

// The character's own animation numbers are not the fightfx's: S701 or a bare
// 701 is not looked up in the common list.
func TestApplyController_Explod_OfTheFightersOwnAnimationIsNotLookedUpInTheFightFx(t *testing.T) {
	ctx := evaluator.Context{CommonAnims: map[int]bool{100: true}}
	if err := applyCtrl(t, &ctx, "Explod", map[string]string{"anim": "701"}); err != nil {
		t.Fatal(err)
	}
	if len(ctx.NewExplods) != 1 {
		t.Errorf("explods %d, want 1", len(ctx.NewExplods))
	}
}

// An Explod of an animation the character itself lacks is invalid as well
// (commitExplod, char.go:7385-7394), after its draws; a context with no
// animation table at all makes it.
func TestApplyController_Explod_OfAnAnimationTheCharacterLacksIsNotMade(t *testing.T) {
	anims := map[int]air.Animation{5: {Number: 5, Frames: []air.Frame{{Time: 1}}}}
	for name, tc := range map[string]struct {
		anims map[int]air.Animation
		anim  string
		want  int
	}{"has it": {anims, "5", 1}, "lacks it": {anims, "6", 0}, "S prefix lacks it": {anims, "S6", 0}, "no table": {nil, "6", 1}} {
		ctx := evaluator.Context{RandSeed: randomSeed, Anims: tc.anims}
		if err := applyCtrl(t, &ctx, "Explod", map[string]string{"anim": tc.anim, "random": "10,3"}); err != nil {
			t.Fatal(err)
		}
		if len(ctx.NewExplods) != tc.want || len(ctx.ExplodIDs) != tc.want {
			t.Errorf("%s: explods %d, ids %v; want %d", name, len(ctx.NewExplods), ctx.ExplodIDs, tc.want)
		}
		if ctx.RandSeed != seedAfterTwo {
			t.Errorf("%s: seed = %d, want %d (the draws happen before)", name, ctx.RandSeed, seedAfterTwo)
		}
	}
}
