package combat

// FillInput is what the fill of a HitDef needs of the fighter that runs it, as plain values the caller works out: the
// fill is pure and reads nothing else.
type FillInput struct {
	// OriginScl is the ratio the defaults of the lengths are divided by (Context.OriginScl).
	OriginScl float64
	// Attr is the attr of the HitDef; Throw and Air say what the fill needs of it.
	Attr       int32
	Throw, Air bool
	// Reversal is that the HitDef is a ReversalDef.
	Reversal bool
	// IkemenStates is that the states that run the HitDef are an Ikemen GO character's.
	IkemenStates bool
	// Bugs is Ikemen100Bugs.
	Bugs bool
	// Multipliers are the constants that turn life into something else, the super ones for a hyper attr.
	Multipliers LifeMultipliers
}

// LifeMultipliers are the constants of the fighter that turn the damage of a HitDef into power, red life and points.
type LifeMultipliers struct {
	AttackPower, GetHitPower, RedLife, DizzyPoints, GuardPoints float64
}

// ResolveHitDef is the parameters a HitDef writes with everything it leaves out filled in, as v1.0.0 does once, when its
// controller runs (finalizeParams, char.go:831-1010). damage is the damage as written, not the one the defence scales.
func ResolveHitDef(written map[string]string, damage string, in FillInput) HitDefParams {
	params := ParseHitDefAt(written, in.OriginScl)
	params.Attr = in.Attr
	params.IkemenStates = in.IkemenStates
	setGuardTimes(&params, in.Bugs)
	chainGuardTimes(&params)
	fillUnhittableTime(&params, in.Throw, in.Reversal)
	fillShares(&params, in.Multipliers, damage)
	fillCornerPush(&params, in.Air)
	return params
}

// setGuardTimes gives an attack without a guard.hittime its ground.hittime (nightly 4aa65050, char.go:982). v1.0.0
// gives the ground.slidetime of a HitDef run by the states of a MUGEN character (char.go:878-884), which stays the
// default of guard.slidetime, and so of guard.ctrltime, for that attack. bugs is Ikemen100Bugs.
func setGuardTimes(params *HitDefParams, bugs bool) {
	if params.GuardHitTime >= 0 {
		return
	}
	params.GuardHitTime = params.GroundHitTime
	if params.IkemenStates {
		return
	}
	if params.GuardSlideTime < 0 {
		params.GuardSlideTime = params.GroundSlideTime
	}
	if bugs {
		params.GuardHitTime = params.GroundSlideTime
	}
}

// fillUnhittableTime gives the unhittable times that are not written their default: the pause time plus one for the
// fighter a ReversalDef reverses and for both of a throw, else -1 (char.go:984-998).
func fillUnhittableTime(params *HitDefParams, throw, reversal bool) {
	times := &params.UnhittableTime
	if times[0] != Unwritten && times[1] != Unwritten {
		return
	}
	if reversal {
		times[1] = params.PauseTime[0] + 1
	}
	if throw {
		*times = [2]int{params.PauseTime[0] + 1, params.PauseTime[0] + 1}
	}
	for i := range times {
		if times[i] == Unwritten {
			times[i] = -1
		}
	}
}

// chainGuardTimes gives guard.slidetime, guard.ctrltime and airguard.ctrltime, one after the other, the time before
// them when they are not written (char.go:880-887).
func chainGuardTimes(params *HitDefParams) {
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
func fillCornerPush(params *HitDefParams, air bool) {
	params.CornerPushVelOff = params.CornerPush(air)
	params.HasCornerPushVelOff = [5]bool{true, true, true, true, true}
}

// fillShares gives the values that follow the damage their default when the HitDef does not write them: the power it
// gives and takes, the red life, and the dizzy and guard points (char.go:934-963).
func fillShares(params *HitDefParams, mul LifeMultipliers, damage string) {
	hitDamage, guardDamage := Damages(DamageParams{Damage: damage})
	if !params.HasGetPower {
		params.GetPower, params.HasGetPower = powerOf(mul.AttackPower, hitDamage), true
	}
	if !params.HasGivePower {
		params.GivePower, params.HasGivePower = powerOf(mul.GetHitPower, hitDamage), true
	}
	redLifeMul := float32(mul.RedLife)
	for i, lost := range [2]int{hitDamage, guardDamage} {
		if !params.HasRedLife[i] {
			params.RedLife[i], params.HasRedLife[i] = int(redLifeMul*float32(lost)), true
		}
	}
	if params.DizzyPoints == Unwritten {
		params.DizzyPoints = int(float32(hitDamage) * float32(mul.DizzyPoints))
	}
	if params.GuardPoints == Unwritten {
		params.GuardPoints = int(float32(hitDamage) * float32(mul.GuardPoints))
	}
}

// powerOf is the power {on hit, on guard} the damage gives by a constant, in float32 as Ikemen GO computes it.
func powerOf(mul float64, hitDamage int) [2]int {
	onHit := int(float32(mul) * float32(hitDamage))
	return [2]int{onHit, HalfPower(onHit)}
}
