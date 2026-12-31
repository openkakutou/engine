package engine

import (
	"math"

	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// fallShakeAmpl is fall.envshake.ampl in the defender's space, truncated as
// Ikemen GO does when the two spaces differ (char.go:11737).
func fallShakeAmpl(ampl, attackerScl, defenderScl float64) float64 {
	if attackerScl == defenderScl {
		return ampl
	}
	return math.Trunc(match.Rescale(ampl, attackerScl, defenderScl))
}

// setGuardTimes gives an attack without a guard.hittime its ground.hittime (nightly 4aa65050, char.go:982). v1.0.0
// gives the ground.slidetime of an attacker in the states of a MUGEN character (char.go:878-884), which stays the
// default of guard.slidetime, and so of guard.ctrltime, for that attacker.
func setGuardTimes(params *combat.HitDefParams, attacker *evaluator.Context) {
	if params.GuardHitTime >= 0 {
		return
	}
	params.GuardHitTime = params.GroundHitTime
	// v1.0.0 reads the version in the HitDef controller, in the turn (minus 0, bytecode.go:7997): that of the
	// states the attacker ran then.
	if attacker.StatesOwnerIsIkemen() {
		return
	}
	if params.GuardSlideTime < 0 {
		params.GuardSlideTime = params.GroundSlideTime
	}
	if attacker.Ikemen100Bugs {
		params.GuardHitTime = params.GroundSlideTime
	}
}

// guardReaction is a guarded hit's effect on the defender, Ikemen GO
// char.go:11710-11729 and 13163-13173: the guard pause, hit, slide and
// control times (chained by character version, char.go:935-946), the guard
// velocity, no fall, and the guard hit state for its stance (150 standing,
// 152 crouching, 154 in the air), entered without control at the next tick:
// selfState there only changes the number, the state machine not running
// (changeStateEx enters at once with c.minus 0 only, char.go:6985, 13045).
// It records the guard variables and returns that state, 0 for none; the
// caller enters it.
func guardReaction(ctx *evaluator.Context, defender FighterProgram, params combat.HitDefParams, attackerFacing match.Facing, ko bool, attackerScl, defenderScl float64) int {
	hitTime := params.GuardHitTime
	slideTime := params.GuardSlideTime
	if slideTime < 0 {
		slideTime = hitTime
	}
	ctrlTime := params.GuardCtrlTime
	if ctrlTime < 0 {
		ctrlTime = slideTime
	}
	byf := 1.0
	if attackerFacing == match.FacingLeft {
		byf = -1
	}
	g := evaluator.GetHit{
		Active: true, Guarded: true,
		HitShakeTime: params.GuardPauseTime[1], HitTime: hitTime, SlideTime: slideTime, CtrlTime: ctrlTime,
		GroundType: params.GroundType, AirType: params.AirType, Yaccel: match.Rescale(params.YAccel, attackerScl, defenderScl),
		HitID: params.HitID, Type: hitTypeFor(params, ctx.StateType),
		DownRecoverTime: ctx.GetHit.DownRecoverTime,
		DownRecover:     ctx.GetHit.DownRecover,
		FallCount:       ctx.GetHit.FallCount,
		XOff:            ctx.GetHit.XOff,
		YOff:            ctx.GetHit.YOff,
		Bind:            ctx.GetHit.Bind,
		Xvel:            match.Rescale(-params.GuardVelocityX*byf, attackerScl, defenderScl),
		AirVelocity:     airVelocity(&params, byf, attackerScl, defenderScl),
	}
	target := 150
	switch ctx.StateType {
	case 'C':
		target = 152
	case 'A':
		target = 154
		g.Xvel = match.Rescale(-params.AirGuardVelocityX*byf, attackerScl, defenderScl)
		g.Yvel = match.Rescale(params.AirGuardVelocityY, attackerScl, defenderScl)
		if params.AirGuardCtrlTime >= 0 {
			g.CtrlTime = params.AirGuardCtrlTime
		}
	}
	if ko {
		// The guards of the tick take the whole life: the get-hit state, its
		// fall (char.go:13163-13164, 12013-12019).
		target = 5000
		if ctx.StateType == 'A' {
			target = 5020
		}
		knockOut(ctx, &g, params.FallAnimType)
		warnIfMissing(ctx, defender, target)
	}
	ctx.GetHit = g
	if ko || defender.hasState(target) {
		return target
	}
	return 0
}

// guardKills reports that the guarded hits of the tick take the defender's
// whole life, when it has no noko and no noguardko to survive them: it then
// goes to the get-hit state with a KO fall, not to the guard state, which
// Ikemen GO enters only while ghv.damage < life (char.go:13163-13164).
func guardKills(ctx *evaluator.Context) bool {
	return ctx.PendingHitDamage >= ctx.Health && !ctx.NoKO && !ctx.Asserted.Has("noguardko")
}

// airVelocity is ghv.air_velocity: the air.velocity of the HitDef in the defender's space, x away from an attacker
// whose facing is byf (v1.0.0, char.go:11303-11304).
func airVelocity(params *combat.HitDefParams, byf, attackerScl, defenderScl float64) [2]float64 {
	return [2]float64{
		match.Rescale(-params.AirVelocityX*byf, attackerScl, defenderScl),
		match.Rescale(params.AirVelocityY, attackerScl, defenderScl),
	}
}

// getHitFor is the defender's get-hit variables for a landed hit, as Ikemen GO
// copies them from the HitDef (char.go:11680-11838): the velocity, fall flag
// and control time of the air branch for a fighter in the air and of the ground
// one otherwise, the fall flag kept from an earlier hit it has not recovered
// from, and the animation type chosen by gethitAnimtype (char.go:8102-8114).
//
// shortcut: a defender lying down (type L) takes the ground branch, where
// Ikemen GO uses down.velocity and down.hittime (char.go:11773-11787); Tick does
// not put a lying fighter into a get-hit state yet.
func getHitFor(params combat.HitDefParams, defender *evaluator.Context, mugenAttacker bool, attackerFacing match.Facing, attackerScl, defenderScl float64) evaluator.GetHit {
	g := evaluator.GetHit{
		Active:          true,
		HitShakeTime:    params.PauseTime[1],
		SlideTime:       params.GroundSlideTime,
		GroundType:      params.GroundType,
		AirType:         params.AirType,
		Type:            hitTypeFor(params, defender.StateType),
		Yaccel:          match.Rescale(params.YAccel, attackerScl, defenderScl),
		DownRecoverTime: downRecoverTime(params, defender),
		DownRecover:     params.DownRecover,
		HitID:           params.HitID,
		Fall:            defender.GetHit.Fall && !params.ForceNoFall, // v1.0.0, char.go:11076-11078
		FallCount:       defender.GetHit.FallCount,
		XOff:            defender.GetHit.XOff,
		YOff:            defender.GetHit.YOff,
		Bind:            defender.GetHit.Bind,
	}
	giveFall(&g, params, attackerScl, defenderScl)
	// ghv.xvel = velocity x * -attacker facing (char.go:11690-11793).
	byf := 1.0
	if attackerFacing == match.FacingLeft {
		byf = -1
	}
	g.AirVelocity = airVelocity(&params, byf, attackerScl, defenderScl)
	airborne := defender.StateType == 'A'
	switch {
	case airborne:
		g.Xvel = match.Rescale(-params.AirVelocityX*byf, attackerScl, defenderScl)
		g.Yvel = match.Rescale(params.AirVelocityY, attackerScl, defenderScl)
		g.Fall = g.Fall || params.AirFall
		g.CtrlTime = params.AirHitTime
	case defender.StateType == 'L':
		// One above the ground takes the air velocity (char.go:11773-11792).
		velocityX, velocityY := params.AirVelocityX, params.AirVelocityY
		if defender.Position.Y == 0 {
			velocityX, velocityY = params.DownVelocityX, params.DownVelocityY
			if !params.DownBounce && velocityY != 0 {
				g.FallXvel, g.HasFallXvel, g.FallYvel = 0, false, 0
			}
		}
		g.Xvel = match.Rescale(-velocityX*byf, attackerScl, defenderScl)
		g.Yvel = match.Rescale(velocityY, attackerScl, defenderScl)
		g.Fall = g.Fall || params.GroundFall
		g.CtrlTime = params.DownHitTime
	default:
		g.Xvel = match.Rescale(-params.GroundVelocityX*byf, attackerScl, defenderScl)
		g.Yvel = match.Rescale(params.GroundVelocityY, attackerScl, defenderScl)
		g.Fall = g.Fall || params.GroundFall
		g.CtrlTime = params.GroundHitTime
		if g.Fall && g.Yvel == 0 {
			g.Yvel = match.Rescale(-0.001, attackerScl, defenderScl) // v1.0.0, char.go:11166-11169, "some form of internal workaround"
		}
	}
	const animTypeBack = 3
	switch {
	case g.Fall:
		g.AnimType = params.FallAnimType
	case airborne:
		g.AnimType = params.AirAnimType
	case params.AnimType >= animTypeBack && g.Yvel == 0:
		g.AnimType = 2 // Hard
	default:
		g.AnimType = params.AnimType
	}
	g.HitTime = getHitTime(params, defender.StateType, g.Yvel, mugenAttacker)
	return g
}

// giveFall gives g the fall of the HitDef or the ReversalDef of params, its lengths in the defender's
// space (v1.0.0, char.go:11119-11134, 13594-13608).
func giveFall(g *evaluator.GetHit, params combat.HitDefParams, attackerScl, defenderScl float64) {
	g.FallXvel, g.HasFallXvel = match.Rescale(params.FallXVelocity, attackerScl, defenderScl), params.HasFallXVelocity
	g.FallYvel = match.Rescale(params.FallYVelocity, attackerScl, defenderScl)
	g.FallRecover, g.FallRecoverTime = params.FallRecover, params.FallRecoverTime
	g.FallDamage, g.FallKill = params.FallDamage, params.FallKill
	g.FallEnvShake = evaluator.EnvShake{
		Time: params.FallEnvShakeTime, Freq: params.FallEnvShakeFreq,
		Ampl: fallShakeAmpl(params.FallEnvShakeAmpl, attackerScl, defenderScl), Phase: params.FallEnvShakePhase,
	}
}

// knockOut makes the get-hit variables g of a hit that takes the defender's
// whole life those of a KO (char.go:12012-12055): it falls, with the HitDef's
// fall.animtype, unless it asserts nokofall; and unless it asserts
// nokovelocity, or is a helper, its knock-back gets the KO velocities of its
// constants: in the air x moves further out when it is not 0, on the ground
// first times ko.xmul when the fighter is not thrown up, then the same;
// y moves up by ko.add and is brought down to ko.ymin when above it, y being
// negative upward; a lying fighter's
// velocity stays. Velocities are float32.
func knockOut(ctx *evaluator.Context, g *evaluator.GetHit, fallAnimType int) {
	if !ctx.Asserted.Has("nokofall") {
		g.Fall, g.AnimType = true, fallAnimType
	}
	if ctx.IsHelper || ctx.Asserted.Has("nokovelocity") || ctx.StateType == 'L' {
		return
	}
	stance := "ground"
	if ctx.StateType == 'A' {
		stance = "air"
	}
	addX := float32(ctx.Consts.Lookup("velocity." + stance + ".gethit.ko.add.x").Float())
	addY := float32(ctx.Consts.Lookup("velocity." + stance + ".gethit.ko.add.y").Float())
	minY := float32(ctx.Consts.Lookup("velocity." + stance + ".gethit.ko.ymin").Float())
	xvel, yvel := float32(g.Xvel), float32(g.Yvel)
	if stance == "ground" && yvel == 0 {
		xvel *= float32(ctx.Consts.Lookup("velocity.ground.gethit.ko.xmul").Float())
	}
	switch {
	case xvel > 0:
		xvel += addX * -1
	case xvel < 0:
		xvel += addX
	}
	if yvel <= 0 {
		yvel += addY
		yvel = min(yvel, minY)
	}
	g.Xvel, g.Yvel = float64(xvel), float64(yvel)
}

// swapHitTypesFromBehind turns a low hit type into a high one and the other way
// round when the attacker stands behind the fighter hit, both facing the same
// way (char.go:12178-12184); the fighter's facing is the one it had before the
// hit turned it. attackerFacing is knockbackFacing (byf there).
func swapHitTypesFromBehind(g *evaluator.GetHit, defenderFacing, attackerFacing match.Facing) {
	if defenderFacing != attackerFacing {
		return
	}
	const hitHigh, hitLow = 1, 2
	g.GroundType = swapHighLow(g.GroundType, hitHigh, hitLow)
	g.AirType = swapHighLow(g.AirType, hitHigh, hitLow)
}

func swapHighLow(hitType, high, low int) int {
	if hitType == high {
		return low
	}
	if hitType == low {
		return high
	}
	return hitType
}

// getHitTime is how long the get-hit state lasts: air.hittime for a fighter in
// the air and for a ground hit that lifts it (a vertical velocity, the fall's
// -0.001 included), down.hittime for one lying down (11773-11774), else ground.hittime
// (char.go:11801-11805); never negative
// (11807-11809), and one more for the hit of a MUGEN attacker, whose fighters
// could guard a tick later than in Ikemen GO (11811-11813).
func getHitTime(params combat.HitDefParams, stateType byte, yvel float64, mugenAttacker bool) int {
	hitTime := params.GroundHitTime
	switch {
	case stateType == 'L':
		hitTime = params.DownHitTime
	case stateType == 'A' || yvel != 0:
		hitTime = params.AirHitTime
	}
	hitTime = max(hitTime, 0)
	if mugenAttacker && hitTime > 0 {
		hitTime++
	}
	return hitTime
}

// downRecoverTime is the lie-down time a hit gives (char.go:11823-11830):
// the HitDef's down.recovertime, else the defender's data.liedown.time, each
// only shortening the time left of a defender already lying down.
func downRecoverTime(params combat.HitDefParams, defender *evaluator.Context) int {
	t := params.DownRecoverTime
	if t < 0 {
		t = defender.Consts.Lookup("data.liedown.time").Int()
	}
	if defender.StateType == 'L' && defender.GetHit.DownRecoverTime < t {
		return defender.GetHit.DownRecoverTime
	}
	return t
}

// forceStance is forcestand and forcecrouch: they change the defender's state
// type on the way to the get-hit state (char.go:13180-13184).
func forceStance(params combat.HitDefParams, ctx *evaluator.Context) {
	if params.ForceStand && ctx.StateType == 'C' {
		ctx.ChangeStateType('S')
	} else if params.ForceCrouch && ctx.StateType == 'S' {
		ctx.ChangeStateType('C')
	}
}

// getHitState is the get-hit state a hit takes the fighter to (char.go:
// 13174-13200): 5080 for a fighter lying on the ground, 5070 for a trip, else
// 5000, 5010 or 5020 by stance, after forcestand and forcecrouch have changed
// it; a crouching fighter the hit knocks out stands (and so enters 5000)
// unless noko.
func getHitState(params combat.HitDefParams, ctx *evaluator.Context) int {
	if ctx.StateType == 'L' && ctx.Position.Y == 0 {
		return 5080
	}
	if hitTypeIsTrip(ctx) {
		return 5070
	}
	forceStance(params, ctx)
	switch ctx.StateType {
	case 'S':
		return 5000
	case 'C':
		if ctx.PendingHitDamage >= ctx.Health && !ctx.NoKO {
			return 5000
		}
		return 5010
	}
	return 5020
}

// hitTypeIsTrip reports that the hit took the fighter, in its stance, with
// the hit type trip (ghv._type, char.go:11630-11635).
func hitTypeIsTrip(ctx *evaluator.Context) bool {
	const trip = 3
	return ctx.GetHit.Type == trip
}

// hitTypeFor is the hit type of a HitDef for a fighter of stateType: air.type in the
// air, ground.type else (ghv._type, char.go:11630-11636).
func hitTypeFor(params combat.HitDefParams, stateType byte) int {
	if stateType == 'A' {
		return params.AirType
	}
	return params.GroundType
}
