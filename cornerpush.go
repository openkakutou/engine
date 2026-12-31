package engine

import (
	"math"

	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// A char that hits a fighter standing at the screen's edge is pushed back, by
// the HitDef's cornerpush.veloff of the fighter's stance (guard. and airguard.
// when the hit is guarded), each tick it moves, times velmul each time
// (Ikemen GO v1.0.0's mhv.cornerpush_veloff, set at char.go:11690-11712, checked
// and moved by checkCornerPush and posUpdate, 9718-9866).

// cornerPushGroup is the index of the corner push group that applies to a
// fighter in stateType hit (ground, air, down) or guarding (ground, air), -1
// for none: a guarding fighter cannot be lying down.
func cornerPushGroup(stateType byte, guarded bool) int {
	const ground, air, down, guard, airGuard = 0, 1, 2, 3, 4
	switch {
	case stateType == 'A' && guarded:
		return airGuard
	case guarded && (stateType == 'S' || stateType == 'C'):
		return guard
	case stateType == 'S' || stateType == 'C':
		return ground
	case stateType == 'A':
		return air
	case stateType == 'L' && !guarded:
		return down
	}
	return -1
}

// setCornerPush gives the striker the corner push of a hit that lands on the
// defender, as it stands when hit (v1.0.0, char.go:11690-11712), the HitDef's distances
// being those it was read with (HitDefParams.IkemenStates): the distance goes
// along the striker's facing at the hit, p1facing turning it only afterwards
// (11639-11649, 12037). It is not set by a projectile, nor by a hit a HitOverride
// of the fighter hit catches (hoverIdx, 11632-11634); the caller sees to it.
func setCornerPush(striker, defender *evaluator.Context, params combat.HitDefParams, guarded bool, facingAtHit match.Facing) {
	group := cornerPushGroup(defender.StateType, guarded)
	if group < 0 {
		return
	}
	airAttr := evaluator.IsAirAttack(params.Attr)
	off, mul := params.CornerPush(airAttr)
	facing := 1.0
	if facingAtHit == match.FacingLeft {
		facing = -1
	}
	striker.CornerVelOff = match.Float32(off[group] * facing)
	striker.CornerVelMul = mul[group]
}

// checkCornerPush is how far the char c is pushed this tick and what its
// distance is multiplied by afterwards (v1.0.0, char.go:9718-9789): the whole
// distance when a fighter it hit is at the edge of the screen, or gets there
// with its next step. A multiplier of 0 ends the push, as when nobody it hit is
// left; 1 changes nothing. getters are the fighters c hit.
func checkCornerPush(c *evaluator.Context, getters []*evaluator.Context, screen [2]float64, superPause bool) (dist, mul float64) {
	// In Mugen the push stops during a SuperPause, not during a Pause.
	if c.CornerVelOff == 0 || superPause {
		return 0, 1
	}
	mul = 1
	anyFound := false
	for _, getter := range getters {
		if getter.MoveType != 'H' {
			continue
		}
		anyFound = true
		// An Ikemen GO attacker waits for the shake of the fighter hit. v1.0.0 reads its version in posUpdate, in the
		// turn (minus 0, char.go:12029): that of the states it runs.
		if c.StatesOwnerIsIkemen() && getter.GetHit.HitShakeTime > 0 {
			continue
		}
		mul = cornerPushMul(c, getter)
		scl := getter.Scl()
		nextPos := match.ToCommon(match.Float32(getter.Position.X+getter.Velocity.X), scl)
		cornered := nextPos <= screen[0] || nextPos >= screen[1]
		if !cornered || !getter.ScreenBound {
			continue
		}
		return c.CornerVelOff, mul
	}
	if !anyFound {
		return 0, 0
	}
	return 0, mul
}

// cornerPushMul is the multiplier the distance takes after this tick: the
// HitDef's when it writes one (v1.0.0 has not the parameter), else the default of
// the version of the states the char runs as it pushes: 0.7 for a MUGEN character,
// the friction of the fighter hit for an Ikemen GO one (posUpdate, char.go:9746-9761).
func cornerPushMul(c, getter *evaluator.Context) float64 {
	if c.CornerVelMul >= 0 {
		return c.CornerVelMul
	}
	if !c.StatesOwnerIsIkemen() {
		return mugenCornerPushMul
	}
	if getter.StateType == 'C' || getter.StateType == 'L' {
		return getter.Consts.Lookup("movement.crouch.friction").Number
	}
	return getter.Consts.Lookup("movement.stand.friction").Number
}

// mugenCornerPushMul is the multiplier of the corner push of a MUGEN character (char.go:9750-9753).
const mugenCornerPushMul = 0.7

// fadeCornerPush multiplies the distance by what checkCornerPush gave once
// the char moved, ending it under 1 in the common space (v1.0.0, char.go:9858-9864).
func fadeCornerPush(c *evaluator.Context) {
	if c.CornerVelOff == 0 {
		return
	}
	c.CornerVelOff = match.Float32(c.CornerVelOff * c.CornerMul)
	if math.Abs(c.CornerVelOff) < match.FromCommon(1, c.Scl()) {
		c.CornerVelOff = 0
	}
}

// prepareCornerPush gives a char the push and the multiplier of this tick
// before it acts: checkCornerPush reads the fighters it hit as the tick finds
// them, the one hit last first (Ikemen GO loops backwards through the run order
// for the last valid target): the players, and the helpers of the player type, whose get-hit variables name the char
// as striker, a projectile excluded. A char with no distance left allocates
// nothing.
// shortcut: the order is that of the slots, not the run order, which only
// matters when one char hit several players in a team match.
func prepareCornerPush(c *evaluator.Context, runtimes *[match.MaxPlayers]FighterRuntime, live []int, slot, serial int, superPause bool, screen [2]float64) {
	if c.CornerVelOff == 0 {
		c.CornerDist, c.CornerMul = 0, 1
		return
	}
	hitByIt := func(ctx *evaluator.Context) bool {
		hit := &ctx.GetHit
		return hit.Active && !hit.ByProjectile && hit.StrikerSlot == slot && hit.StrikerSerial == serial
	}
	var buf [match.MaxPlayers]*evaluator.Context
	getters := buf[:0]
	for i := len(live) - 1; i >= 0; i-- {
		rt := &runtimes[live[i]]
		for h := len(rt.Helpers) - 1; h >= 0; h-- {
			helper := &rt.Helpers[h].Context
			if helper.PlayerType && hitByIt(helper) {
				getters = append(getters, helper)
			}
		}
		if hitByIt(&rt.Context) {
			getters = append(getters, &rt.Context)
		}
	}
	c.CornerDist, c.CornerMul = checkCornerPush(c, getters, screen, superPause)
}
