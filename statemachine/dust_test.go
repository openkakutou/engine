package statemachine

import (
	"math"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

func TestApplyController_MakeDust_MakesOneDustEverySpacingTicks(t *testing.T) {
	for _, tc := range []struct {
		name    string
		params  map[string]string
		elapsed int
		asserts string
		want    int
	}{
		{"the default spacing is 3", map[string]string{"pos": "4,-2"}, 3, "", 1},
		{"too early", map[string]string{"pos": "4,-2"}, 2, "", 0},
		{"a spacing of its own", map[string]string{"pos": "4,-2", "spacing": "1"}, 1, "", 1},
		{"a spacing under 1 is 1", map[string]string{"pos": "4,-2", "spacing": "0"}, 0, "", 0},
		{"pos2 shows nothing", map[string]string{"pos": "4,-2", "pos2": "9,9"}, 3, "", 1},
		{"asserted away", map[string]string{"pos": "4,-2"}, 3, "nomakedust", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := evaluator.Context{DustSpacing: tc.elapsed}
			if tc.asserts != "" {
				ctx.Asserted = evaluator.AssertFlagSet(tc.asserts)
			}
			if err := applyCtrl(t, &ctx, "MakeDust", tc.params); err != nil {
				t.Fatal(err)
			}
			if len(ctx.NewExplods) != tc.want {
				t.Fatalf("%d explods, want %d", len(ctx.NewExplods), tc.want)
			}
			if tc.want == 0 {
				if ctx.DustSpacing != tc.elapsed {
					t.Errorf("spacing count = %d, want it kept at %d", ctx.DustSpacing, tc.elapsed)
				}
				return
			}
			made := ctx.NewExplods[0]
			if made.ID != -1 || made.Anim != 120 || !made.Common || made.SprPriority != math.MaxInt32 || made.LayerNo != 0 || made.RemoveTime != -2 {
				t.Errorf("made %+v", made)
			}
			if !sameValues(made.Pos[:], []float64{4, -2}) {
				t.Errorf("pos = %v, want 4, -2", made.Pos)
			}
			if ctx.DustSpacing != 0 {
				t.Errorf("spacing count = %d, want 0", ctx.DustSpacing)
			}
		})
	}
}

func TestApplyController_MakeDust_ThatDoesNotEvaluateIsAnError(t *testing.T) {
	for _, params := range []map[string]string{{"pos": "nosuchthing(1),0"}, {"spacing": "nosuchthing(1)"}} {
		ctx := evaluator.Context{DustSpacing: 9}
		if err := applyCtrl(t, &ctx, "MakeDust", params); err == nil {
			t.Errorf("%v: no error", params)
		}
	}
}

func TestGroundDust_ComesFromASlideOrALandingOnTheGround(t *testing.T) {
	for _, tc := range []struct {
		name string
		with func(*evaluator.Context)
		want int
	}{
		{"a slide in a hit state", func(*evaluator.Context) {}, 1},
		{"less than a unit", func(c *evaluator.Context) { c.Position.X = 100.5 }, 0},
		{"lying down", func(c *evaluator.Context) { c.StateType = 'L' }, 0},
		{"in the air", func(c *evaluator.Context) { c.Position.Y = -1 }, 0},
		{"a walk", func(c *evaluator.Context) { c.MoveType = 'I' }, 0},
		{"a landing", func(c *evaluator.Context) { c.MoveType, c.StateNo = 'I', 52 }, 1},
		{"in a pause", func(c *evaluator.Context) { c.PauseTime = 1 }, 0},
		{"in a super pause", func(c *evaluator.Context) { c.SuperTime = 1 }, 0},
		{"too soon after the last", func(c *evaluator.Context) { c.DustSpacing = 2 }, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := evaluator.Context{DustSpacing: 3, DustX: 100}
			ctx.StateNo, ctx.StateType, ctx.MoveType, ctx.Position.X = 5001, 'S', 'H', 101
			tc.with(&ctx)
			GroundDust(&ctx)
			if len(ctx.NewExplods) != tc.want {
				t.Errorf("%d explods, want %d", len(ctx.NewExplods), tc.want)
			}
			if ctx.DustX != float32(ctx.Position.X) {
				t.Errorf("place kept = %v, want %v", ctx.DustX, ctx.Position.X)
			}
		})
	}
}
