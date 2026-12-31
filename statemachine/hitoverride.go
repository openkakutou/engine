package statemachine

import (
	"fmt"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	registerActing("HitOverride", applyHitOverride)
}

// applyHitOverride is HitOverride (bytecode.go:11047-11100): slot (0 to 7, 0
// past them), attr, stateno (-1), time (1; 0 and below -1 are 1), keepstate.
// forceguard, forceair, guardflag and guardflag.not are read as
// bytecode.go:11047-11100 does.
func applyHitOverride(ctrl cns.Controller, runner, on *evaluator.Context) error {
	o := evaluator.HitOverride{StateNo: -1, Time: 1}
	attr, err := evaluator.ParseAttr(ctrl.Parameters["attr"], false)
	if err != nil {
		return fmt.Errorf("HitOverride attr: %w", err)
	}
	o.Attr = attr
	slot := 0
	ints := []struct {
		key string
		dst *int
	}{{"slot", &slot}, {"stateno", &o.StateNo}, {"time", &o.Time}}
	for _, p := range ints {
		v, ok, err := evalOptional(ctrl, p.key, runner)
		if err != nil {
			return err
		}
		if ok {
			*p.dst = int(v)
		}
	}
	if slot < 0 || slot > 7 {
		slot = 0
	}
	if o.Time < -1 || o.Time == 0 {
		o.Time = 1
	}
	keep, hasKeep, err := evalOptional(ctrl, "keepstate", runner)
	if err != nil {
		return err
	}
	o.KeepState = hasKeep && keep != 0
	force, hasForce, err := evalOptional(ctrl, "forceguard", runner)
	if err != nil {
		return err
	}
	o.ForceGuard = hasForce && force != 0
	air, hasAir, err := evalOptional(ctrl, "forceair", runner)
	if err != nil {
		return err
	}
	o.ForceAir = hasAir && air != 0
	o.GuardFlag, o.HasGuardFlag = guardFlagParam(ctrl, "guardflag")
	o.GuardFlagNot, o.HasGuardFlagNot = guardFlagParam(ctrl, "guardflag.not")
	on.HitOverrides[slot] = o
	return nil
}

// guardFlagParam is a HitOverride's guardflag or guardflag.not: the flags
// written, and whether the parameter is there at all.
func guardFlagParam(ctrl cns.Controller, key string) (int32, bool) {
	raw, ok := ctrl.Parameters[key]
	if !ok {
		return 0, false
	}
	return combat.ParseGuardFlag(raw), true
}
