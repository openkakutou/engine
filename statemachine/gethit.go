package statemachine

import (
	"fmt"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// The get-hit and fall controllers common1's hit, fall, lie-down and get-up
// states use, each grounded in Ikemen GO's bytecode.go Run method and the
// char.go method it calls (commit 54d4148a).

func init() {
	RegisterController("HitVelSet", applyHitVelSet)
	RegisterController("HitFallSet", applyHitFallSet)
	RegisterController("HitFallVel", applyHitFallVel)
	RegisterController("HitFallDamage", applyHitFallDamage)
	RegisterController("PosFreeze", applyPosFreeze)
	RegisterController("DefenceMulSet", applyDefenceMulSet)
	registerActing("AssertSpecial", applyAssertSpecial)
	RegisterController("HitBy", func(ctrl cns.Controller, ctx *evaluator.Context) error {
		return applyHitBy(ctrl, ctx, false)
	})
	RegisterController("NotHitBy", func(ctrl cns.Controller, ctx *evaluator.Context) error {
		return applyHitBy(ctrl, ctx, true)
	})
}

// applyHitBy is HitBy (not false) or NotHitBy, Ikemen GO's hitBySub
// (compiler_functions.go) and hitBy.runSub (bytecode.go:5517-5566): value
// fills slot 0 and value2 slot 1 (ignored when value is given); attr fills
// the given slot, and without a slot nothing is set; time defaults to 1, a
// slot past the eighth is the first.
func applyHitBy(ctrl cns.Controller, ctx *evaluator.Context, not bool) error {
	slot, raw := -1, ""
	value, hasValue := ctrl.Parameters["value"]
	value2, hasValue2 := ctrl.Parameters["value2"]
	// A parameter written empty is given (stateParam, compiler.go:6411-6422):
	// its empty attr hits nothing.
	switch {
	case hasValue:
		slot, raw = 0, value
	case hasValue2:
		slot, raw = 1, value2
	case ctrl.Parameters["attr"] != "":
		raw = ctrl.Parameters["attr"]
		s, hasSlot, err := evalOptional(ctrl, "slot", ctx)
		if err != nil {
			return err
		}
		if hasSlot {
			slot = max(int(s), 0)
		}
	default:
		return fmt.Errorf("%s needs value, value2 or attr", ctrl.Type)
	}
	attr, err := evaluator.ParseAttr(raw, false)
	if err != nil {
		return fmt.Errorf("%s attr %q: %w", ctrl.Type, raw, err)
	}
	time, hasTime, err := evalOptional(ctrl, "time", ctx)
	if err != nil {
		return err
	}
	if !hasTime {
		time = 1
	}
	stack, _, err := evalOptional(ctrl, "stack", ctx)
	if err != nil {
		return err
	}
	if slot < 0 {
		return nil
	}
	if slot >= len(ctx.HitBy) {
		slot = 0
	}
	ctx.HitBy[slot] = evaluator.HitBySlot{Attr: attr, Time: int(time), Not: not, Stack: stack != 0}
	return nil
}

// applyHitVelSet gives the fighter its get-hit velocity on each axis whose
// parameter is true (hitVelSet.Run): x the knock-back x, in world space
// (ghv.xvel times the facing, moved again by the facing), y the get-hit y.
func applyHitVelSet(ctrl cns.Controller, ctx *evaluator.Context) error {
	x, hasX, err := evalOptional(ctrl, "x", ctx)
	if err != nil {
		return err
	}
	y, hasY, err := evalOptional(ctrl, "y", ctx)
	if err != nil {
		return err
	}
	if hasX && x != 0 {
		ctx.Velocity.X = match.Float32(ctx.GetHit.Xvel)
	}
	if hasY && y != 0 {
		ctx.Velocity.Y = match.Float32(worldY(ctx.GetHit.Yvel))
	}
	return nil
}

// applyHitFallSet is hitFallSet (bytecode.go hitFallSet.Run, char.go:
// 9591-9604): value -1 (the default) keeps the fall flag, else sets it;
// xvel and yvel replace the fall velocities.
func applyHitFallSet(ctrl cns.Controller, ctx *evaluator.Context) error {
	value, hasValue, err := evalOptional(ctrl, "value", ctx)
	if err != nil {
		return err
	}
	if hasValue && value >= 0 {
		ctx.GetHit.Fall = value != 0
	}
	xv, hasX, err := evalOptional(ctrl, "xvel", ctx)
	if err != nil {
		return err
	}
	if hasX {
		ctx.GetHit.FallXvel, ctx.GetHit.HasFallXvel = xv, true
	}
	yv, hasY, err := evalOptional(ctrl, "yvel", ctx)
	if err != nil {
		return err
	}
	if hasY {
		ctx.GetHit.FallYvel = yv
	}
	return nil
}

// applyHitFallVel is hitFallVel (char.go:9579-9589): in a hit state, the fall
// velocities become the fighter's, x relative to its facing and only when
// set.
func applyHitFallVel(_ cns.Controller, ctx *evaluator.Context) error {
	if ctx.MoveType != 'H' {
		return nil
	}
	if ctx.GetHit.HasFallXvel {
		ctx.Velocity.X = match.Float32(worldX(ctx.GetHit.FallXvel, ctx.Facing))
	}
	ctx.Velocity.Y = match.Float32(worldY(ctx.GetHit.FallYvel))
	return nil
}

// applyHitFallDamage is hitFallDamage (char.go:9572-9577): in a hit state the
// fall damage is taken once, divided by the final defence as any loss of life
// (lifeAdd with fall.kill, char.go:8922-8936), then cleared.
func applyHitFallDamage(_ cns.Controller, ctx *evaluator.Context) error {
	if ctx.MoveType != 'H' {
		return nil
	}
	if ctx.GetHit.FallDamage != 0 {
		addLife(ctx, -float64(ctx.GetHit.FallDamage), true, ctx.GetHit.FallKill)
	}
	ctx.GetHit.FallDamage = 0
	return nil
}

// applyPosFreeze is posFreeze (bytecode.go posFreeze.Run): value, 1 by
// default, keeps the fighter's position this tick.
func applyPosFreeze(ctrl cns.Controller, ctx *evaluator.Context) error {
	value, hasValue, err := evalOptional(ctrl, "value", ctx)
	if err != nil {
		return err
	}
	if !hasValue || value != 0 {
		ctx.PosFreeze = true
	}
	return nil
}

// applyDefenceMulSet is defenceMulSet (bytecode.go:11851-11888): value (1),
// mulType 1 sets the defence multiplier to it, 0 to its inverse; onHit
// delays it to the hits taken. A MUGEN character defaults to onHit 1 and
// mulType 0, an Ikemen GO one to onHit 0 and mulType 1.
func applyDefenceMulSet(ctrl cns.Controller, ctx *evaluator.Context) error {
	value, hasValue, err := evalOptional(ctrl, "value", ctx)
	if err != nil {
		return err
	}
	if !hasValue {
		value = 1
	}
	ikemenStates := ctx.RunsIkemenStates()
	onHit, mulType := !ikemenStates, 0.0
	if ikemenStates {
		mulType = 1
	}
	onHitValue, hasOnHit, err := evalOptional(ctrl, "onhit", ctx)
	if err != nil {
		return err
	}
	if hasOnHit {
		onHit = onHitValue != 0
	}
	mulTypeValue, hasMulType, err := evalOptional(ctrl, "multype", ctx)
	if err != nil {
		return err
	}
	if hasMulType {
		mulType = mulTypeValue
	}
	if mulType != 0 {
		ctx.CustomDefence = value
	} else if value != 0 {
		ctx.CustomDefence = 1 / value
	}
	ctx.DefenceMulOnHit = onHit
	return nil
}

// assertFlagParams are the AssertSpecial parameters naming a flag (v1.0.0, compiler_functions.go:310-355).
var assertFlagParams = [...]string{"flag", "flag2", "flag3", "flag4", "flag5", "flag6", "flag7", "flag8"}

// applyAssertSpecial is assertSpecial.Run (v1.0.0, bytecode.go:5035-5085): each flag parameter is asserted, or cleared
// with enabled 0, for the fighter on. A flag of the match has no owner: the runner asserts it, and clearing it takes it
// from everyone.
func applyAssertSpecial(ctrl cns.Controller, runner, on *evaluator.Context) error {
	enabled, hasEnabled, err := evalOptional(ctrl, "enabled", runner)
	if err != nil {
		return err
	}
	set := !hasEnabled || enabled != 0
	named := false
	for _, key := range assertFlagParams {
		name, ok := ctrl.Parameters[key]
		if !ok {
			continue
		}
		named = true
		// NoKO is for everyone in MUGEN (v1.0.0, bytecode.go:5059-5077).
		if strings.EqualFold(strings.TrimSpace(name), "noko") && !runner.RunsIkemenStates() {
			name = "globalnoko"
		}
		if err := assertFlag(runner, on, name, set); err != nil {
			return fmt.Errorf("AssertSpecial %s: %w", key, err)
		}
	}
	if !named {
		return fmt.Errorf("AssertSpecial flag not specified")
	}
	return nil
}

// assertFlag sets or clears one flag at once: on the fighter on, or on the runner for a flag of the match, which is the
// match's too, and which clearing takes away from every fighter that asserted it.
func assertFlag(runner, on *evaluator.Context, name string, set bool) error {
	if !evaluator.OfTheMatch(name) {
		return on.Asserted.Set(name, set)
	}
	if err := runner.SpecialFlags.Set(name, set); err != nil {
		return err
	}
	if !set {
		runner.EachChar(func(fighter *evaluator.Context) { takeFlag(fighter, runner, name) })
	}
	return runner.Asserted.Set(name, set)
}

// takeFlag clears a flag of the match from a fighter but the runner, whose own controllers set and clear it in their order.
func takeFlag(fighter, runner *evaluator.Context, name string) {
	if fighter != runner {
		_ = fighter.Asserted.Set(name, false)
	}
}
