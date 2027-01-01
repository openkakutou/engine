package engine

import (
	"maps"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/statemachine"
)

// resolveHitDef is hitDef with its numbers evaluated in the fighter's context
// (statemachine.ResolveHitDef): the Reversal of a ReversalDef is read the same way.
func resolveHitDef(hitDef cns.Controller, ctx *evaluator.Context) cns.Controller {
	return statemachine.ResolveHitDef(hitDef, ctx)
}

// parseHitDef is the HitDef of a fighter as it lands, resolved with the version its controller kept when it ran
// (Context.HitDefIkemen).
func parseHitDef(hitDef cns.Controller, from *evaluator.Context) combat.HitDefParams {
	return resolveParams(hitDef, from, from.HitDefIkemen)
}

// resolveParams is hitDef's parameters with everything the HitDef leaves out filled in, as v1.0.0 does once, when its
// controller runs (finalizeParams, char.go:831-1010): owner is the fighter that runs it, its localscl, constants and
// bugs settings decide, and ikemenStates says that the states that run it are an Ikemen GO character's. What it
// fills is not worked out again when the HitDef lands, nor when a ModifyProjectile changes the projectile.
func resolveParams(hitDef cns.Controller, owner *evaluator.Context, ikemenStates bool) combat.HitDefParams {
	params := combat.ParseHitDefAt(hitDef.Parameters, owner.OriginScl())
	params.Attr, _ = evaluator.ParseAttr(hitDef.Parameters["attr"], true)
	params.IkemenStates = ikemenStates
	setGuardTimes(&params, owner.Ikemen100Bugs)
	chainGuardTimes(&params)
	fillUnhittableTime(&params)
	fillShares(&params, owner, hitDef.Parameters["damage"])
	fillCornerPush(&params)
	return params
}

// fillUnhittableTime gives the unhittable times that are not written their default: the pause time and one for a throw
// (char.go:984-998).
func fillUnhittableTime(params *combat.HitDefParams) {
	times := &params.UnhittableTime
	if times[0] != combat.Unwritten && times[1] != combat.Unwritten {
		return
	}
	if evaluator.IsThrow(params.Attr) {
		*times = [2]int{params.PauseTime[0] + 1, params.PauseTime[0] + 1}
	}
	for i := range times {
		if times[i] == combat.Unwritten {
			times[i] = -1
		}
	}
}

// chainGuardTimes gives guard.slidetime, guard.ctrltime and airguard.ctrltime, one after the other, the time before
// them when they are not written (char.go:880-887).
func chainGuardTimes(params *combat.HitDefParams) {
	if params.GuardSlideTime < 0 {
		params.GuardSlideTime = params.GuardHitTime
	}
	if params.GuardCtrlTime < 0 {
		params.GuardCtrlTime = params.GuardSlideTime
	}
	if params.AirGuardCtrlTime < 0 {
		params.AirGuardCtrlTime = params.GuardCtrlTime
	}
}

// fillCornerPush gives the five corner push distances their default, which depends on the version and on the attr
// (char.go:919-933).
func fillCornerPush(params *combat.HitDefParams) {
	params.CornerPushVelOff = params.CornerPush(evaluator.IsAirAttack(params.Attr))
	params.HasCornerPushVelOff = [5]bool{true, true, true, true, true}
}

// fillShares gives the values that follow the damage their default when the HitDef does not write them: the power it
// gives and takes, the red life, and the dizzy and guard points, by the constants of owner, the super ones for a hyper
// (char.go:934-963). The damage is the one written, not the one the defence scales.
func fillShares(params *combat.HitDefParams, owner *evaluator.Context, damage string) {
	hitDamage, guardDamage := combat.Damages(combat.DamageParams{Damage: damage})
	if !params.HasGetPower {
		params.GetPower, params.HasGetPower = powerOf(owner, params.Attr, "attack.lifetopowermul", hitDamage), true
	}
	if !params.HasGivePower {
		params.GivePower, params.HasGivePower = powerOf(owner, params.Attr, "gethit.lifetopowermul", hitDamage), true
	}
	redLifeMul := float32(lifeMultiplier(owner, params.Attr, "lifetoredlifemul"))
	for i, lost := range [2]int{hitDamage, guardDamage} {
		if !params.HasRedLife[i] {
			params.RedLife[i], params.HasRedLife[i] = int(redLifeMul*float32(lost)), true
		}
	}
	if params.DizzyPoints == combat.Unwritten {
		params.DizzyPoints = int(float32(hitDamage) * float32(lifeMultiplier(owner, params.Attr, "lifetodizzypointsmul")))
	}
	if params.GuardPoints == combat.Unwritten {
		params.GuardPoints = int(float32(hitDamage) * float32(lifeMultiplier(owner, params.Attr, "lifetoguardpointsmul")))
	}
}

// lifeMultiplier is the constant of owner that turns life into something else: super.<name> for a hyper, else
// default.<name>.
func lifeMultiplier(owner *evaluator.Context, attr int32, name string) float64 {
	if evaluator.IsHyper(attr) {
		return owner.Consts.Lookup("super." + name).Number
	}
	return owner.Consts.Lookup("default." + name).Number
}

// powerOf is the power {on hit, on guard} the damage gives by a constant, in float32 as Ikemen GO computes it.
func powerOf(owner *evaluator.Context, attr int32, name string, hitDamage int) [2]int {
	onHit := int(float32(lifeMultiplier(owner, attr, name)) * float32(hitDamage))
	return [2]int{onHit, combat.HalfPower(onHit)}
}

// modifyIgnores are the parameters of a HitDef that ModifyProjectile does not write: it has no case for them
// (modifyProjectile.Run, bytecode.go:8433-9560, against hitDef.runSub, 7577-7990).
var modifyIgnores = []string{
	"ground.cornerpush.veloff", "air.cornerpush.veloff", "down.cornerpush.veloff", "guard.cornerpush.veloff",
	"airguard.cornerpush.veloff", "crouch.friction", "stand.friction", "sparkscale", "guard.sparkscale",
	"ignorereversaldef", "keepstate", "missonoverride", "p1facing", "p1getp2facing", "p1sprpriority", "sprpriority",
	"unhittabletime",
}

// modifyIgnoredPrefix starts the palfx.* parameters, which ModifyProjectile does not write either: its default case takes
// only the afterimage ones (bytecode.go:9516).
const modifyIgnoredPrefix = "palfx."

// modifiedHitDef is the HitDef of a projectile with the parameters a ModifyProjectile writes, those it does not
// write left out: the parameters as they are after it, and the HitDef as it lands.
func modifiedHitDef(hitDef cns.Controller, params *combat.HitDefParams, written map[string]string) (cns.Controller, *combat.HitDefParams) {
	changes := maps.Clone(written)
	for _, key := range modifyIgnores {
		delete(changes, key)
	}
	maps.DeleteFunc(changes, func(key, _ string) bool { return strings.HasPrefix(key, modifyIgnoredPrefix) })
	parameters := maps.Clone(hitDef.Parameters)
	maps.Copy(parameters, changes)
	modified := *params
	modified.Overlay(changes)
	if raw, ok := changes["attr"]; ok {
		modified.Attr, _ = evaluator.ParseAttr(raw, true)
	}
	return cns.Controller{Type: hitDef.Type, Parameters: parameters}, &modified
}
