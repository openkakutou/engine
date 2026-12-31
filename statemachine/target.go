package statemachine

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	registerActing("ChangeAnim2", applyChangeAnim2)
	for _, t := range [...]string{"BindToTarget", "TargetBind", "TargetFacing", "TargetState", "TargetLifeAdd", "TargetRedLifeAdd", "TargetDizzyPointsAdd", "TargetGuardPointsAdd", "TargetPowerAdd", "TargetScoreAdd", "TargetVelSet", "TargetVelAdd", "TargetDrop"} {
		registerActing(t, applyTargetOp)
	}
	registerActing("TargetAdd", applyTargetAdd)
}

// applyChangeAnim2 is ChangeAnim with the animation of the owner of the states of the fighter on, the opponent in a
// custom state (bytecode.go:5529-5570): it shows its opponent's animation.
func applyChangeAnim2(ctrl cns.Controller, runner, on *evaluator.Context) error {
	return changeAnim(ctrl, runner, on, on.InOpponentStates)
}

// applyTargetAdd is targetAdd.Run (v1.0.0, bytecode.go:14906-14927, targetAddSctrl, char.go:9893-9907): the player or the
// helper with the id playerid becomes a target of the fighter on, which counts it at once; the engine notes on the target
// who holds it, also at once, when it was a target already too (ghv.addId).
func applyTargetAdd(ctrl cns.Controller, runner, on *evaluator.Context) error {
	id, err := evalRequired(ctrl, "playerid", runner)
	if err != nil {
		return err
	}
	ref, found := runner.RefOfID(int(id))
	if !found {
		runner.Warnings = append(runner.Warnings, fmt.Sprintf("Invalid player ID for TargetAdd: %d", int(id)))
		return nil
	}
	if !slices.Contains(on.Targets, ref) {
		on.Targets = append(slices.Clip(on.Targets), ref)
	}
	if runner.ActOnTarget != nil {
		runner.ActOnTarget(runner, on, evaluator.TargetOp{Kind: "targetadd", Ref: ref})
	}
	return nil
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

// applyTargetOp evaluates a Target* controller on runner and has the engine act at once on the targets of on
// (Ikemen GO targetBind.Run and siblings, bytecode.go):
// TargetBind's pos (x, y) and time (1), TargetFacing's and TargetState's
// value, TargetLifeAdd's value, kill (1) and absolute (0), TargetPowerAdd's
// value, TargetVelSet / TargetVelAdd's x and y; BindToTarget's pos (x, y and
// the target's Foot, Mid or Head) and time (1).
// id and index choose the target among the fighter's, excludeid and keepone are TargetDrop's
// (getTarget, targetDrop, char.go:8561-8586, 8790-8858).
func applyTargetOp(ctrl cns.Controller, runner, on *evaluator.Context) error {
	op := evaluator.TargetOp{Kind: strings.ToLower(ctrl.Type), Time: 1, Kill: true, ID: -1, Index: -1, ExcludeID: -1, KeepOne: true}
	for _, p := range []struct {
		key string
		dst *int
	}{{"id", &op.ID}, {"index", &op.Index}, {"excludeid", &op.ExcludeID}} {
		v, ok, err := evalOptional(ctrl, p.key, runner)
		if err != nil {
			return err
		}
		if ok {
			*p.dst = int(v)
		}
	}
	if v, ok, err := evalOptional(ctrl, "keepone", runner); err != nil {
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
			v, err := evalPart(ctrl, "pos", part, runner)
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
	x, hasX, err := evalOptional(ctrl, "x", runner)
	if err != nil {
		return err
	}
	if hasX {
		op.X, op.HasX = x, true
	}
	y, hasY, err := evalOptional(ctrl, "y", runner)
	if err != nil {
		return err
	}
	if hasY {
		op.Y, op.HasY = y, true
	}
	if op.Kind == "targetscoreadd" {
		points, _, err := evalOptional(ctrl, "value", runner)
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
		v, ok, err := evalOptional(ctrl, p.key, runner)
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
		v, ok, err := evalOptional(ctrl, p.key, runner)
		if err != nil {
			return err
		}
		if ok {
			*p.dst = v != 0
		}
	}
	if dizzy, ok, err := evalOptional(ctrl, "dizzy", runner); err != nil {
		return err
	} else if ok && op.Kind == "targetlifeadd" {
		op.NoDizzy = dizzy == 0
	}
	if redLife, ok, err := evalOptional(ctrl, "redlife", runner); err != nil {
		return err
	} else if ok && op.Kind == "targetlifeadd" {
		op.NoRedLife = redLife == 0
	}
	scale := spaceScale(runner, on)
	op.X, op.Y = op.X*scale, op.Y*scale
	if runner.ActOnTarget != nil {
		runner.ActOnTarget(runner, on, op)
	}
	return nil
}
