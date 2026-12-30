package statemachine

import (
	"math"
	"strings"

	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	registerStun("DizzySet", applyStunFlag(func(ctx *evaluator.Context) *bool { return &ctx.Dizzy }))
	registerStun("GuardBreakSet", applyStunFlag(func(ctx *evaluator.Context) *bool { return &ctx.GuardBreak }))
	registerStun("DizzyPointsAdd", applyStunPointsAdd(AddDizzyPoints))
	registerStun("GuardPointsAdd", applyStunPointsAdd(AddGuardPoints))
	registerStun("DizzyPointsSet", applyStunPointsSet(SetDizzyPoints))
	registerStun("GuardPointsSet", applyStunPointsSet(SetGuardPoints))
}

// registerStun registers a controller of the dizziness or of the guard, which acts on the fighter that runs it.
// shortcut: with the redirectid of another it does nothing, and is reported in Unsupported as "dizzyset:redirectid".
func registerStun(name string, run ResolvedHandler) {
	registerResolved(name, func(c *ResolvedController, ctx *evaluator.Context) error {
		id, redirected, err := c.evalParam(redirectIDIndex, ctx)
		if err != nil {
			return err
		}
		named, _ := ctx.RefOfID(int(id))
		if self := (evaluator.TargetRef{Slot: ctx.SelfSlot(), Serial: ctx.HelperSerial}); redirected && named != self {
			reportUnsupported(ctx, strings.ToLower(name)+":redirectid")
			return nil
		}
		return run(c, ctx)
	})
}

// applyStunFlag is dizzySet.Run and guardBreakSet.Run (v1.0.0, bytecode.go:12093-12130): value is the flag.
func applyStunFlag(flag func(ctx *evaluator.Context) *bool) ResolvedHandler {
	return func(c *ResolvedController, ctx *evaluator.Context) error {
		value, err := c.evalRequired(valueParamValue, ctx)
		if err != nil {
			return err
		}
		*flag(ctx) = value != 0
		return nil
	}
}

// applyStunPointsAdd is dizzyPointsAdd.Run and guardPointsAdd.Run (v1.0.0, bytecode.go:12044-12061, 12140-12157):
// value, divided by the final defence unless absolute.
func applyStunPointsAdd(add func(ctx *evaluator.Context, points float64)) ResolvedHandler {
	return func(c *ResolvedController, ctx *evaluator.Context) error {
		absolute, _, err := c.evalParam(lifeAddAbsolute, ctx)
		if err != nil {
			return err
		}
		value, err := c.evalRequired(redLifeAddValue, ctx)
		if err != nil {
			return err
		}
		points := float64(int(value))
		if defence := ctx.FinalDefence(); absolute == 0 && defence != 0 {
			points /= defence
		}
		add(ctx, points)
		return nil
	}
}

// applyStunPointsSet is dizzyPointsSet.Run and guardPointsSet.Run (v1.0.0, bytecode.go:12070-12084, 12166-12180).
func applyStunPointsSet(set func(ctx *evaluator.Context, points int)) ResolvedHandler {
	return func(c *ResolvedController, ctx *evaluator.Context) error {
		value, err := c.evalRequired(valueParamValue, ctx)
		if err != nil {
			return err
		}
		set(ctx, int(value))
		return nil
	}
}

// AddDizzyPoints adds points, rounded, to the dizzy points (dizzyPointsAdd, v1.0.0, char.go:8823-8833).
func AddDizzyPoints(ctx *evaluator.Context, points float64) {
	if points != 0 {
		SetDizzyPoints(ctx, ctx.DizzyPoints+int(math.Round(points)))
	}
}

// AddGuardPoints adds points, rounded, to the guard points (guardPointsAdd, v1.0.0, char.go:8841-8851).
func AddGuardPoints(ctx *evaluator.Context, points float64) {
	if points != 0 {
		SetGuardPoints(ctx, ctx.GuardPoints+int(math.Round(points)))
	}
}

// SetDizzyPoints sets the dizzy points within 0 and their max, when they count and the round lets damage through
// (dizzyPointsSet, v1.0.0, char.go:8835-8839).
func SetDizzyPoints(ctx *evaluator.Context, points int) {
	if ctx.CountsDizzyPoints && !ctx.RoundNoDamage {
		ctx.DizzyPoints = min(max(points, 0), ctx.DizzyPointsMax)
	}
}

// SetGuardPoints is SetDizzyPoints for the guard points (guardPointsSet, v1.0.0, char.go:8853-8857).
func SetGuardPoints(ctx *evaluator.Context, points int) {
	if ctx.CountsGuardPoints && !ctx.RoundNoDamage {
		ctx.GuardPoints = min(max(points, 0), ctx.GuardPointsMax)
	}
}
