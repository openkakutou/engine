package engine

import (
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// catchingOverride is the first HitOverride slot catching a hit of params on
// the defender, whether the hit is guarded or not; none does once an earlier hit of the tick has
// sent the defender into a state (v1.0.0, char.go:10903-10945).
func catchingOverride(defender *FighterRuntime, params combat.HitDefParams, attacker *evaluator.Context, projectile bool) (evaluator.HitOverride, int, bool) {
	if defender.sentByAHit() {
		return evaluator.HitOverride{}, 0, false
	}
	for i, o := range defender.Context.HitOverrides {
		if o.Time != 0 && evaluator.OverrideMatches(o.Attr, params.Attr, attacker.StateType, projectile) && overrideGuardFlagsAllow(o, params, attacker) {
			return o, i + 1, true
		}
	}
	return evaluator.HitOverride{}, 0, false
}

// overrideGuardFlagsAllow is the guardflag and guardflag.not check of a
// HitOverride slot (char.go:11551-11558): the hit must share one of the flags
// of guardflag and none of guardflag.not; an unguardable attacker's hit never
// meets guardflag and always passes guardflag.not.
func overrideGuardFlagsAllow(o evaluator.HitOverride, params combat.HitDefParams, attacker *evaluator.Context) bool {
	unguardable := attacker.Asserted.Has("unguardable")
	if o.HasGuardFlag && (o.GuardFlag&params.GuardFlag == 0 || unguardable) {
		return false
	}
	if o.HasGuardFlagNot && o.GuardFlagNot&params.GuardFlag != 0 && !unguardable {
		return false
	}
	return true
}

// noteOverridden is what MoveHitVar(Overridden) reads of a hit, one that misses for its missonoverride included. A hit
// on a fighter an earlier one of the tick has sent into a state looks at no HitOverride and leaves it (v1.0.0,
// char.go:10903-10937).
func noteOverridden(attacker *evaluator.Context, defender *FighterRuntime, caught bool) {
	if !defender.sentByAHit() {
		attacker.MoveHit.Overridden = caught
	}
}

// heldOverride is the slot an earlier hit of this tick was caught by, which a
// later hit goes to as well: hoverIdx stays until the update (char.go:11566, 12985).
func heldOverride(defender *evaluator.Context) (evaluator.HitOverride, bool) {
	if defender.HoverSlot == 0 {
		return evaluator.HitOverride{}, false
	}
	return defender.HitOverrides[defender.HoverSlot-1], true
}

// catchOverride is the HitOverride a hit meets: the slot that catches it, else
// the one an earlier hit of the tick was caught by. It is remembered for the tick.
func catchOverride(defender *FighterRuntime, params combat.HitDefParams, attacker *evaluator.Context, projectile bool) (evaluator.HitOverride, bool) {
	override, slot, caught := catchingOverride(defender, params, attacker, projectile)
	if caught {
		defender.Context.HoverSlot = slot
		defender.Context.HitOverridden = true
		return override, true
	}
	return heldOverride(&defender.Context)
}

// enterNoneOverrideState enters the stateno of the HitOverride that caught a hit of
// type none, guarded or not: it is entered whatever the sign of the result
// (char.go:13218-13223), once however many hits of the tick it caught, and no
// get-hit change runs, so the control stays until the state's header.
func enterNoneOverrideState(getter hitGetter, defender FighterProgram, override evaluator.HitOverride) {
	ctx := &getter.rt.Context
	if override.KeepState || override.StateNo < 0 {
		return
	}
	if ctx.StateEntryPending && ctx.StateNo == override.StateNo {
		return
	}
	leaveCustomState(ctx)
	ctrl := ctx.Ctrl
	enterOverrideState(ctx, defender, override.StateNo, 0)
	ctx.Ctrl = ctrl
}

// enterNoneHit is what a hit of type none leaves after the turns and p1stateno: the
// defender is no hit fighter (no get-hit variables, no shake, no get-hit state),
// but p2stateno still sends it into that state, of the attacker's states or its own, with its move type H and
// no control (char.go:11597-11607), the way a throw is made: p2StateNo is that state, of the character in slot
// statesSlot (a state it lacks is entered empty, warned), which the defender is not yet sent into by an earlier hit.
func enterNoneHit(programs *[match.MaxPlayers]FighterProgram, statesSlot int, getter hitGetter, p2StateNo int) {
	ctx := &getter.rt.Context
	ctx.ChangeMoveType('H')
	enterStatesOf(ctx, programs, statesSlot, getter.ref.Slot)
	warnIfMissing(ctx, programs[statesSlot], p2StateNo)
	pendGivenState(ctx, p2StateNo)
	getter.rt.changing = true
	ctx.PrevStateNo = customStatePrev(ctx)
}

// hitTypeNone reports a hit whose type is none for the stance the defender
// is in, which counts no hit (char.go:12083).
func hitTypeNone(params combat.HitDefParams, stateType byte) bool {
	if stateType == 'A' {
		return params.AirType == 0
	}
	return params.GroundType == 0
}
