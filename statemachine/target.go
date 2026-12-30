package statemachine

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	RegisterController("ChangeAnim2", applyChangeAnim2)
	for _, t := range [...]string{"BindToTarget", "TargetBind", "TargetFacing", "TargetState", "TargetLifeAdd", "TargetRedLifeAdd", "TargetDizzyPointsAdd", "TargetGuardPointsAdd", "TargetPowerAdd", "TargetScoreAdd", "TargetVelSet", "TargetVelAdd", "TargetDrop"} {
		RegisterController(t, redirectable(applyTargetOp))
	}
	RegisterController("TargetAdd", redirectable(applyTargetAdd))
}

// applyChangeAnim2 is ChangeAnim with the animation of the state's owner, the
// opponent in a custom state (bytecode.go changeAnim2): it shows its
// opponent's animation.
func applyChangeAnim2(ctrl cns.Controller, ctx *evaluator.Context) error {
	return changeAnim(ctrl, ctx, ctx.InOpponentStates)
}

// applyTargetAdd is targetAdd.Run (v1.0.0, bytecode.go:14906-14927, targetAddSctrl, char.go:9893-9907): the player or the
// helper with the id playerid becomes a target of the fighter, which counts it at once; the engine notes on the target
// who holds it at the end of the turn.
func applyTargetAdd(ctrl cns.Controller, ctx *evaluator.Context) error {
	id, err := evalRequired(ctrl, "playerid", ctx)
	if err != nil {
		return err
	}
	ref, found := ctx.RefOfID(int(id))
	if !found {
		ctx.Warnings = append(ctx.Warnings, fmt.Sprintf("Invalid player ID for TargetAdd: %d", int(id)))
		return nil
	}
	if slices.Contains(ctx.Targets, ref) {
		return nil
	}
	ctx.Targets = append(slices.Clip(ctx.Targets), ref)
	ctx.AddedTargets = append(ctx.AddedTargets, ref)
	return nil
}

// addedTarget reports a fighter that added a target in this turn: the engine reaches that one only once the turn is over,
// so what the fighter does to its targets from then on waits for it.
func addedTarget(ctx *evaluator.Context) (self evaluator.TargetRef, added bool) {
	return evaluator.TargetRef{Slot: ctx.SelfSlot(), Serial: ctx.HelperSerial}, len(ctx.AddedTargets) > 0
}

// Binding points of BindToTarget (Ikemen GO HMF).
const (
	BindFoot = iota
	BindMid
	BindHead
)

// bindPoint is BindToTarget's third pos value: Head, Mid, else Foot.
func bindPoint(raw string) int {
	point := strings.ToLower(strings.TrimSpace(raw))
	switch {
	case strings.HasPrefix(point, "h"):
		return BindHead
	case strings.HasPrefix(point, "m"):
		return BindMid
	}
	return BindFoot
}

// applyTargetOp evaluates a Target* controller and has the engine act on the
// fighter's target at once (Ikemen GO targetBind.Run and siblings, bytecode.go):
// TargetBind's pos (x, y) and time (1), TargetFacing's and TargetState's
// value, TargetLifeAdd's value, kill (1) and absolute (0), TargetPowerAdd's
// value, TargetVelSet / TargetVelAdd's x and y; BindToTarget's pos (x, y and
// the target's Foot, Mid or Head) and time (1).
// id and index choose the target among the fighter's, excludeid and keepone are TargetDrop's
// (getTarget, targetDrop, char.go:8561-8586, 8790-8858).
func applyTargetOp(ctrl cns.Controller, ctx *evaluator.Context) error {
	if self, added := addedTarget(ctx); added {
		return handOver(ctrl, ctx, self)
	}
	op := evaluator.TargetOp{Kind: strings.ToLower(ctrl.Type), Time: 1, Kill: true, ID: -1, Index: -1, ExcludeID: -1, KeepOne: true}
	for _, p := range []struct {
		key string
		dst *int
	}{{"id", &op.ID}, {"index", &op.Index}, {"excludeid", &op.ExcludeID}} {
		v, ok, err := evalOptional(ctrl, p.key, ctx)
		if err != nil {
			return err
		}
		if ok {
			*p.dst = int(v)
		}
	}
	if v, ok, err := evalOptional(ctrl, "keepone", ctx); err != nil {
		return err
	} else if ok {
		op.KeepOne = v != 0
	}
	if raw, ok := ctrl.Parameters["pos"]; ok {
		for i, part := range evaluator.SplitList(raw) {
			if i == 2 {
				// BindToTarget's third pos value: Foot, Mid or Head.
				op.Value = bindPoint(part)
				break
			}
			if part == "" {
				break
			}
			v, err := evalPart(ctrl, "pos", part, ctx)
			if err != nil {
				return err
			}
			if i == 0 {
				op.X, op.HasX = v.Float(), true
			} else {
				op.Y, op.HasY = v.Float(), true
			}
		}
	}
	x, hasX, err := evalOptional(ctrl, "x", ctx)
	if err != nil {
		return err
	}
	if hasX {
		op.X, op.HasX = x, true
	}
	y, hasY, err := evalOptional(ctrl, "y", ctx)
	if err != nil {
		return err
	}
	if hasY {
		op.Y, op.HasY = y, true
	}
	if op.Kind == "targetscoreadd" {
		points, _, err := evalOptional(ctrl, "value", ctx)
		if err != nil {
			return err
		}
		op.Score = float32(points)
	}
	ints := []struct {
		key string
		dst *int
	}{{"value", &op.Value}, {"time", &op.Time}}
	if op.Kind == "targetbind" || op.Kind == "bindtotarget" {
		ints = ints[1:] // neither has a value: one written is not read (compiler_functions.go:2979-3004)
	}
	if op.Kind == "targetscoreadd" {
		ints = ints[1:] // read above, once: a Random in it draws once
	}
	for _, p := range ints {
		v, ok, err := evalOptional(ctrl, p.key, ctx)
		if err != nil {
			return err
		}
		if ok {
			*p.dst = int(v)
		}
	}
	bools := []struct {
		key string
		dst *bool
	}{{"kill", &op.Kill}, {"absolute", &op.Absolute}}
	for _, p := range bools {
		v, ok, err := evalOptional(ctrl, p.key, ctx)
		if err != nil {
			return err
		}
		if ok {
			*p.dst = v != 0
		}
	}
	if dizzy, ok, err := evalOptional(ctrl, "dizzy", ctx); err != nil {
		return err
	} else if ok && op.Kind == "targetlifeadd" {
		op.NoDizzy = dizzy == 0
	}
	if redLife, ok, err := evalOptional(ctrl, "redlife", ctx); err != nil {
		return err
	} else if ok && op.Kind == "targetlifeadd" {
		op.NoRedLife = redLife == 0
	}
	if ctx.ActOnTarget != nil {
		ctx.ActOnTarget(ctx, op)
	}
	return nil
}
