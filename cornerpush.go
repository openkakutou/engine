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
// (Ikemen GO's mhv.cornerpush_veloff and _velmul, set at char.go:12247-12273,
// checked and moved by checkCornerPush and posUpdate, 9982-10147).

// legacyCornerPush reports that the HitDef's corner push defaults are MUGEN's
// for this character: no ikemenversion, or the constant
// legacy.cornerpushdefaults above 0; not for a constant of 0 (char.go:977-985).
func legacyCornerPush(c *evaluator.Context) bool {
	legacy := c.Consts.Lookup("legacy.cornerpushdefaults").Float()
	if legacy < 0 {
		return !c.IkemenChar
	}
	return legacy > 0
}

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
// defender, as it stands when hit (char.go:12247-12273): the distance goes
// along the striker's facing at the hit, p1facing turning it only afterwards
// (12194-12197, 12591). It is not set by a projectile, nor by a hit a HitOverride
// of the fighter hit catches (hoverIdx, char.go:12187-12190); the caller sees to it.
func setCornerPush(striker, defender *evaluator.Context, params combat.HitDefParams, guarded bool, facingAtHit match.Facing) {
	group := cornerPushGroup(defender.StateType, guarded)
	if group < 0 {
		return
	}
	airAttr := evaluator.IsAirAttack(params.Attr)
	off, mul := params.CornerPush(legacyCornerPush(striker), airAttr)
	facing := 1.0
	if facingAtHit == match.FacingLeft {
		facing = -1
	}
	striker.CornerVelOff = match.Float32(off[group] * facing)
	striker.CornerVelMul = mul[group]
}

// checkCornerPush is how far the char c is pushed this tick and what its
// distance is multiplied by afterwards (char.go:9982-10070): the whole
// distance when a fighter it hit stands at the edge of the screen, less what
// that fighter moves to reach it. A multiplier of 0 ends the push, as when
// nobody it hit is left; 1 changes nothing. getters are the fighters c hit.
func checkCornerPush(c *evaluator.Context, getters []*evaluator.Context, screen [2]float64, superPause bool) (dist, mul float64) {
	dist, mul = 0, 1
	// In Mugen the push stops during a SuperPause, not during a Pause.
	if c.CornerVelOff == 0 || superPause {
		return dist, mul
	}
	anyFound := false
	for _, getter := range getters {
		if getter.MoveType != 'H' {
			continue
		}
		anyFound = true
		// An Ikemen GO attacker waits for the shake of the fighter hit.
		if c.IkemenChar && getter.GetHit.HitShakeTime > 0 {
			continue
		}
		mul = cornerPushMul(c, getter)
		scl := getter.Scl()
		nextPos := match.ToCommon(match.Float32(getter.Position.X+getter.Velocity.X), scl)
		cornered := nextPos <= screen[0] || nextPos >= screen[1]
		if !cornered || !getter.ScreenBound {
			continue
		}
		dist = c.CornerVelOff
		// The fighter that is close to the edge keeps the total distance: what
		// it moves to reach it is taken off. Its move is in the common space
		// and the distance in the char's, as in Ikemen GO.
		pos := match.ToCommon(getter.Position.X, scl)
		move := nextPos - pos
		if nextPos > screen[1] {
			move = screen[1] - pos
		} else if nextPos < screen[0] {
			move = screen[0] - pos
		}
		if math.Abs(move) < math.Abs(dist) {
			dist = match.Float32(dist - math.Copysign(1, dist)*math.Abs(move))
		} else {
			dist = 0
		}
		return dist, mul
	}
	if !anyFound {
		return 0, 0
	}
	return dist, mul
}

// cornerPushMul is the multiplier the distance takes after this tick: the
// HitDef's, or for a negative one the friction of the fighter hit
// (char.go:10015-10024, getStandFriction and getCrouchFriction).
func cornerPushMul(c, getter *evaluator.Context) float64 {
	if c.CornerVelMul >= 0 {
		return c.CornerVelMul
	}
	if getter.StateType == 'C' || getter.StateType == 'L' {
		return getter.Consts.Lookup("movement.crouch.friction").Number
	}
	return getter.Consts.Lookup("movement.stand.friction").Number
}

// fadeCornerPush multiplies the distance by what checkCornerPush gave once
// the char moved, ending it under 1 in the common space (char.go:10142-10146).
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
// for the last valid target): the players whose get-hit variables name the char
// as striker, a projectile excluded. A char with no distance left allocates
// nothing.
// shortcut: the order is that of the slots, not the run order, which only
// matters when one char hit several players in a team match.
func prepareCornerPush(c *evaluator.Context, runtimes *[match.MaxPlayers]FighterRuntime, live []int, slot, serial int, superPause bool, screen [2]float64) {
	if c.CornerVelOff == 0 {
		c.CornerDist, c.CornerMul = 0, 1
		return
	}
	var buf [match.MaxPlayers]*evaluator.Context
	n := 0
	for i := len(live) - 1; i >= 0; i-- {
		ctx := &runtimes[live[i]].Context
		hit := &ctx.GetHit
		if hit.Active && !hit.ByProjectile && hit.StrikerSlot == slot && hit.StrikerSerial == serial {
			buf[n] = ctx
			n++
		}
	}
	c.CornerDist, c.CornerMul = checkCornerPush(c, buf[:n], screen, superPause)
}
