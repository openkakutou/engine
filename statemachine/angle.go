package statemachine

import (
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	RegisterController("AngleDraw", applyAngleDraw)
	RegisterController("AngleSet", func(ctrl cns.Controller, ctx *evaluator.Context) error {
		return applyAngle(ctrl, ctx, func(_, v float64) float64 { return v })
	})
	RegisterController("AngleAdd", func(ctrl cns.Controller, ctx *evaluator.Context) error {
		return applyAngle(ctrl, ctx, func(cur, v float64) float64 { return cur + v })
	})
	RegisterController("AngleMul", func(ctrl cns.Controller, ctx *evaluator.Context) error {
		return applyAngle(ctrl, ctx, func(cur, v float64) float64 { return cur * v })
	})
}

// applyAngle is AngleSet, AngleAdd and AngleMul (v1.0.0, bytecode.go:10711-10799): value, x and y (0 for one not
// written) set, added to or multiplying the angle of their own.
func applyAngle(ctrl cns.Controller, ctx *evaluator.Context, op func(cur, v float64) float64) error {
	for _, angle := range anglesOf(ctx) {
		v, _, err := evalOptional(ctrl, angle.param, ctx)
		if err != nil {
			return err
		}
		*angle.of = op(*angle.of, v)
	}
	return nil
}

type writtenAngle struct {
	param string
	of    *float64
}

// anglesOf are the angles of the fighter and the parameter that writes each.
func anglesOf(ctx *evaluator.Context) [3]writtenAngle {
	return [3]writtenAngle{{"value", &ctx.Angle}, {"x", &ctx.AngleX}, {"y", &ctx.AngleY}}
}

// applyAngleDraw is angleDraw.Run: the fighter is drawn rotated this tick,
// value, x and y setting the angles first, scale multiplying the drawing scale.
func applyAngleDraw(ctrl cns.Controller, ctx *evaluator.Context) error {
	for _, angle := range anglesOf(ctx) {
		v, ok, err := evalOptional(ctrl, angle.param, ctx)
		if err != nil {
			return err
		}
		if ok {
			*angle.of = v
		}
	}
	if raw, ok := ctrl.Parameters["scale"]; ok {
		for i, part := range evaluator.SplitList(raw) {
			if i > 1 || part == "" {
				break
			}
			s, err := evalPart(ctrl, "scale", part, ctx)
			if err != nil {
				return err
			}
			ctx.AngleDrawScale[i] *= s.Float()
		}
	}
	ctx.AngleDraw = true
	return nil
}
