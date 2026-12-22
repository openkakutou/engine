package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/statemachine"
)

// applyTargetOps applies the Target* controllers the attacker ran this tick
// to its target, the defender while the attacker has hit it and it is still
// being hit (Ikemen GO's getTarget, char.go:10387-10404; the controllers in
// bytecode.go): TargetBind places it at the attacker plus pos, x toward the
// attacker's facing, and binds it for time ticks; TargetFacing turns it the
// attacker's way (value > 0) or away; TargetState sends it into the
// attacker's state value (a custom state); TargetLifeAdd adds value to its
// life, scaled by its defence unless absolute, never killing it without
// kill; TargetPowerAdd adds power; TargetVelSet / TargetVelAdd set or add to
// its velocity, x toward its facing; TargetDrop lets it go.
func applyTargetOps(attacker, defender *evaluator.Context, attackerProg FighterProgram, attackerSlot int) error {
	ops := attacker.TargetOps
	attacker.TargetOps = nil
	for _, op := range ops {
		if !attacker.HasTarget || defender.MoveType != 'H' {
			return nil
		}
		switch op.Kind {
		case "bindtotarget":
			bindToTarget(attacker, defender, op)
		case "targetbind":
			// pos is in the attacker's space, the place in the target's
			// (char.go:8608-8612, 10272-10282).
			attScl, defScl := attacker.Scl(), defender.Scl()
			x := match.ToCommon(attacker.Position.X, attScl) + match.ToCommon(op.X*facingSign(attacker.Facing), attScl)
			y := match.ToCommon(attacker.Position.Y, attScl) - match.ToCommon(op.Y, attScl)
			defender.Position.X = match.FromCommon(x, defScl)
			defender.Position.Y = match.FromCommon(y, defScl)
			defender.PosMoved = [2]bool{true, true}
			defender.GetHit.BindTime = max(op.Time, 1)
		case "targetfacing":
			defender.Facing = attacker.Facing
			if op.Value < 0 {
				defender.Facing = attacker.Facing.Opposite()
			}
		case "targetstate":
			def, ok := attackerProg.stateHeader(op.Value)
			if !ok {
				continue
			}
			defender.PrevStateNo, defender.StateNo = defender.StateNo, op.Value
			defender.InOpponentStates, defender.StateOwner = true, attackerSlot
			if _, err := enterState(defender, def); err != nil {
				return err
			}
		case "targetlifeadd":
			add := float64(op.Value)
			if !op.Absolute {
				if def := defender.Consts.Lookup("data.defence").Number; def > 0 {
					add /= def / 100
				}
			}
			life := defender.Health + int(add)
			if !op.Kill && life <= 0 {
				life = 1
			}
			defender.Health = max(life, 0)
		case "targetpoweradd":
			defender.Power = max(defender.Power+op.Value, 0)
		case "targetvelset", "targetveladd":
			// The speed is in the attacker's space (char.go:8750-8805).
			attScl, defScl := attacker.Scl(), defender.Scl()
			x := match.Rescale(op.X, attScl, defScl) * facingSign(defender.Facing)
			if op.Kind == "targetveladd" {
				x += defender.Velocity.X
			}
			if op.HasX {
				defender.Velocity.X = x
			}
			if op.HasY {
				y := match.Rescale(-op.Y, attScl, defScl)
				if op.Kind == "targetveladd" {
					y += defender.Velocity.Y
				}
				defender.Velocity.Y = y
			}
		case "hitadd":
			defender.GetHit.HitCount += op.Value
		case "targetdrop":
			attacker.HasTarget = false
			defender.GetHit.BindTime = 0
		}
	}
	return nil
}

// bindToTarget is BindToTarget (char.go:8618-8650): the fighter moves to its
// target plus pos (x toward the target's facing, from its head or middle
// when asked), then binds the target where it stands, for time.
func bindToTarget(c, target *evaluator.Context, op evaluator.TargetOp) {
	x, y := op.X, op.Y
	// The target's own head and mid are in its space, the fighter's pos in the
	// fighter's (char.go:8624-8637).
	cScl, tScl := c.Scl(), target.Scl()
	switch op.Value {
	case statemachine.BindHead:
		x += match.Rescale(target.Consts.Lookup("size.head.pos.x").Number, tScl, cScl)
		y += match.Rescale(target.Consts.Lookup("size.head.pos.y").Number, tScl, cScl)
	case statemachine.BindMid:
		x += match.Rescale(target.Consts.Lookup("size.mid.pos.x").Number, tScl, cScl)
		y += match.Rescale(target.Consts.Lookup("size.mid.pos.y").Number, tScl, cScl)
	}
	if op.HasX {
		c.Position.X = match.Rescale(target.Position.X, tScl, cScl) + x*facingSign(target.Facing)
		c.PosMoved[0] = true
	}
	if op.HasY {
		c.Position.Y = match.Rescale(target.Position.Y, tScl, cScl) - y
		c.PosMoved[1] = true
	}
	target.GetHit.BindTime = max(op.Time, 1)
}
