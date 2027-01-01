package statemachine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	namedCases["transformclsn"] = namedCase{
		params: map[string]string{"scale": differs + ", 2", "angle": differs},
		observe: func(runner, enemy *evaluator.Context) []any {
			return []any{runner.ClsnChanges.Angle, enemy.ClsnChanges.Angle, enemy.ClsnChanges.ScaleMul, enemy.ClsnChanges.Scaled}
		},
		want: []any{0.0, 3.0, [2]float64{3, 2}, true},
	}
	namedCases["overrideclsn"] = namedCase{
		params:  map[string]string{"group": "Clsn1", "index": differs, "rect": differs + ", " + differs + ", 9, 9"},
		prepare: func(runner, enemy *evaluator.Context) { runner.LocalScl, enemy.LocalScl = 0.5, 0.25 },
		observe: func(runner, enemy *evaluator.Context) []any {
			if len(enemy.ClsnChanges.Overrides) == 0 {
				return []any{len(runner.ClsnChanges.Overrides), 0, 0}
			}
			o := enemy.ClsnChanges.Overrides[0]
			return []any{len(runner.ClsnChanges.Overrides), o.Index, o.Rect}
		},
		want: []any{0, 3, [4]float64{6, 6, 18, 18}},
	}
}

// transformClsn.Run (bytecode.go:14934-14957): a scale multiplies what the scale already was, its second value only when
// it is given; an angle adds to the one there is.
func TestTransformClsn_MultipliesTheScaleAndAddsTheAngle(t *testing.T) {
	var ctx evaluator.Context
	run(t, &ctx, "TransformClsn", map[string]string{"scale": "2, 3", "angle": "10"})
	run(t, &ctx, "TransformClsn", map[string]string{"scale": "0.5", "angle": "5"})
	want := evaluator.ClsnChanges{Scaled: true, ScaleMul: [2]float64{1, 3}, Angle: 15}
	if ctx.ClsnChanges.Scaled != want.Scaled || ctx.ClsnChanges.ScaleMul != want.ScaleMul || ctx.ClsnChanges.Angle != want.Angle {
		t.Errorf("changes %+v, want %+v", ctx.ClsnChanges, want)
	}
}

// An angle alone leaves the scale unchanged.
func TestTransformClsn_AnAngleAlone_DoesNotScale(t *testing.T) {
	var ctx evaluator.Context
	run(t, &ctx, "TransformClsn", map[string]string{"angle": "10"})
	if ctx.ClsnChanges.Scaled || ctx.ClsnChanges.Angle != 10 {
		t.Errorf("changes %+v, want an angle of 10 and no scale", ctx.ClsnChanges)
	}
}

// overrideClsn.Run (bytecode.go:15427-15470): the rect is normalised, its parts left out are 0, the index is 0 without one; a
// group of none, or none at all, forgets every override.
func TestOverrideClsn_AddsAnOverrideAndNoneForgetsThem(t *testing.T) {
	var ctx evaluator.Context
	run(t, &ctx, "OverrideClsn", map[string]string{"group": "clsn2", "rect": "10, 5, -10"})
	run(t, &ctx, "OverrideClsn", map[string]string{"group": "Size", "index": "-1", "rect": "1, 2, 3, 4"})
	want := []evaluator.ClsnOverride{{Group: 2, Index: 0, Rect: [4]float64{-10, 0, 10, 5}}, {Group: 3, Index: -1, Rect: [4]float64{1, 2, 3, 4}}}
	if len(ctx.ClsnChanges.Overrides) != 2 || ctx.ClsnChanges.Overrides[0] != want[0] || ctx.ClsnChanges.Overrides[1] != want[1] {
		t.Errorf("overrides %v, want %v", ctx.ClsnChanges.Overrides, want)
	}
	run(t, &ctx, "OverrideClsn", map[string]string{"group": "none"})
	if len(ctx.ClsnChanges.Overrides) != 0 {
		t.Errorf("overrides %v after none, want no override", ctx.ClsnChanges.Overrides)
	}
	run(t, &ctx, "OverrideClsn", map[string]string{"group": "clsn1", "rect": "1, 1, 2, 2"})
	run(t, &ctx, "OverrideClsn", map[string]string{"rect": "1, 1, 2, 2"})
	if len(ctx.ClsnChanges.Overrides) != 0 {
		t.Errorf("overrides %v after one with no group, want none (it is group 0)", ctx.ClsnChanges.Overrides)
	}
}

func TestOverrideClsn_RefusesAGroupThatIsNoBox(t *testing.T) {
	var ctx evaluator.Context
	if _, err := ApplyController(controllerOf("OverrideClsn", map[string]string{"group": "clsn3"}), &ctx, nil); err == nil {
		t.Error("clsn3 accepted, want an error as v1.0.0's compiler gives (compiler.go:6530)")
	}
}

func controllerOf(typ string, params map[string]string) cns.Controller {
	return cns.Controller{Type: typ, Parameters: params}
}
