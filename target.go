package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/statemachine"
	"math"
)

// dropTargets drops the targets that are in no hit state before anyone acts, one
// whose state change waits for its turn excepted; a ReversalDef, spent or not,
// keeps its fighter's (Char.dropTargets, char.go:10386-10411, 12490).
func dropTargets(runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	drop := func(holder *FighterRuntime) {
		if !holder.Context.HasTarget || holder.Context.ReversalAttr != 0 {
			return
		}
		target := &runtimes[holder.targetSlot].Context
		if target.MoveType != 'H' && !target.StateEntryPending {
			holder.Context.HasTarget = false
		}
	}
	forEachChar(runtimes, live, drop)
}

// exitTargets takes the fighters that left their hit states, or lie in 5150, off
// everyone's targets once all have acted (exitTarget in Char.update, char.go:
// 10421-10438, 12977-12979): they are free of a bind. A fighter hit by a
// ReversalDef stays, as do the targets of a fighter whose ReversalDef stands.
func exitTargets(runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	for _, slot := range live {
		target := &runtimes[slot]
		hit := target.Context.MoveType == 'H'
		if hit {
			target.reversed = false
		}
		if (hit && target.Context.StateNo != koState) || target.reversed {
			continue
		}
		target.Context.GetHit.BindTime = 0
		forEachChar(runtimes, live, func(holder *FighterRuntime) {
			if holder.targetSlot == slot && holder.Context.ReversalAttr == 0 {
				holder.Context.HasTarget = false
			}
		})
	}
}

// forEachChar calls do on every live player and its helpers.
func forEachChar(runtimes *[match.MaxPlayers]FighterRuntime, live []int, do func(*FighterRuntime)) {
	for _, i := range live {
		do(&runtimes[i])
		for h := range runtimes[i].Helpers {
			do(&runtimes[i].Helpers[h].FighterRuntime)
		}
	}
}

// applyTargetOps applies the Target* controllers the attacker ran this tick
// to its target, the defender while the attacker has hit it and it is still
// being hit (Ikemen GO's getTarget, char.go:10387-10404; the controllers in
// bytecode.go): TargetBind places it at the attacker plus pos, x toward the
// attacker's facing, and binds it for time ticks; TargetFacing turns it the
// attacker's way (value > 0) or away; TargetState sends it into the
// attacker's state value (a custom state); TargetLifeAdd adds value to its
// life, scaled by its defence unless absolute, never killing it without
// kill; TargetPowerAdd adds power; TargetVelSet / TargetVelAdd set or add to
// its velocity, x toward its facing; TargetDrop lets it go. A target bound by
// TargetBind also takes the attacker's velocity.
func applyTargetOps(attacker, defender *evaluator.Context, attackerProg FighterProgram, attackerSlot int) (entered bool, hold *bindHold, err error) {
	ops := attacker.TargetOps
	attacker.TargetOps = nil
	lifeBefore := defender.Health
	defer func() { holdLifeOfTheAlive(defender, lifeBefore) }()
	// entered reports a state the batch sent the target into: the engine enters
	// it at once where Ikemen GO queues it for the target's next action, so
	// the caller keeps the target's animation from stepping this tick.
	// enteredDef is that state, whose header velset comes after the binder's velocity (see targetbind).
	var enteredDef *entryHeader
	bound := false
	// hold is where the last bind of the batch keeps the target from the
	// attacker (bindPos): the target goes there once the attacker has acted
	// (updateBinding, char.go:12736-12743), not as each bind is read.
	for _, op := range ops {
		if !attacker.HasTarget {
			break
		}
		// getTarget(id, index): the single target is chosen when it has that hit id and
		// is the first of those; TargetDrop looks at all of them (char.go:8561-8586, 10775).
		if op.Kind != "targetdrop" && op.Kind != "hitadd" && ((op.ID >= 0 && defender.GetHit.HitID != op.ID) || op.Index > 0) {
			continue
		}
		switch op.Kind {
		case "bindtotarget":
			bindToTarget(attacker, defender, op)
			bound = op.Time != 0
			if op.Time == 0 {
				hold = nil
				break
			}
			// It holds the target where it stands, in place of an earlier bind
			// (targetBind from bindToTarget, char.go:8651-8656).
			attScl, defScl := attacker.Scl(), defender.Scl()
			hold = &bindHold{
				x: match.ToCommon(defender.Position.X, defScl) - match.ToCommon(attacker.Position.X, attScl),
				y: match.ToCommon(defender.Position.Y, defScl) - match.ToCommon(attacker.Position.Y, attScl),
			}
		case "targetbind":
			// pos is in the attacker's space, the place in the target's
			// (char.go:8608-8612, 10272-10282); the target is placed when the
			// ops are done.
			attScl := attacker.Scl()
			hold = &bindHold{x: match.ToCommon(op.X*facingSign(attacker.Facing), attScl), y: -match.ToCommon(op.Y, attScl)}
			bound = op.Time != 0
			defender.GetHit.BindTime = max(op.Time, 0)
			if op.Time == 0 {
				hold = nil
			}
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
			if defender.HitPauseTime > 0 {
				// A target held in a hit pause has its state number changed (stateChange1) and its
				// header, velocity and animation run when it next acts (stateChange2).
				defender.Time = 0
				defender.Persistent = [evaluator.MaxPersistent]int32{}
				defender.StateEntryPending = true
				continue
			}
			if _, err := enterState(defender, def); err != nil {
				return entered, nil, err
			}
			enteredDef = &def
			entered = true
		case "targetlifeadd":
			// The value is a damage of the opposite sign, scaled like one: divided by the final
			// defence unless absolute, 1 at least when it is a loss, no more than the life, one
			// life left without kill, rounded (computeDamage, char.go:8889-8917, called with an
			// attack multiplier of 1 from targetLifeAdd, char.go:8660).
			if op.Value == 0 {
				// computeDamage returns 0 at once for a damage of 0 (char.go:8892).
				continue
			}
			damage := -float64(op.Value)
			if !op.Absolute {
				if def := defender.FinalDefence(); def != 0 {
					damage /= def
				}
			}
			if damage > 0 && damage < 1 {
				damage = 1
			}
			if damage > float64(defender.Health) {
				damage = float64(defender.Health)
			}
			// A MUGEN state owner's TargetLifeAdd without kill heals a target with no life to 1
			// (computeDamage, char.go:8909-8914; stWgi is the owner of the target's state).
			stateOwnerIsIkemen := defender.IkemenChar
			if defender.InOpponentStates {
				stateOwnerIsIkemen = attacker.IkemenChar
			}
			if !op.Kill && damage >= float64(defender.Health) && (defender.Health > 0 || !stateOwnerIsIkemen) {
				damage = float64(defender.Health - 1)
			}
			taken := int(math.Round(damage))
			life := min(max(defender.Health-taken, 0), statemachine.MaxHealth(defender))
			if life < defender.Health {
				defender.ReceivedDamage += defender.Health - life
			}
			lost := defender.Health - life
			defender.Health = life
			// TargetLifeAdd takes the red life too, by default.lifetoredlifemul of
			// the life it took, unless redlife = 0, and a heal raises it the same way;
			// noredlifedamage is not read here (char.go:8660-8671).
			if !op.NoRedLife && lost != 0 {
				mul := attacker.Consts.Lookup("default.lifetoredlifemul").Number
				if evaluator.IsHyper(defender.GetHit.Attr) {
					mul = attacker.Consts.Lookup("super.lifetoredlifemul").Number
				}
				statemachine.SetRedLifeTo(defender, defender.RedLife-int(math.Round(float64(lost)*mul)))
			}
			if defender.Health == 0 {
				defender.RedLife = 0
			}
		case "targetredlifeadd":
			// The value scaled like a damage (defence unless absolute, a loss of
			// less than 1 counting 1, no more than the life) is added to the red
			// life (char.go:8719-8727).
			add := float64(op.Value)
			if !op.Absolute {
				// computeDamage divides by the final defence (char.go:8897).
				if def := defender.FinalDefence(); def > 0 {
					add /= def
				}
			}
			if add > 0 && add < 1 {
				add = 1
			}
			add = min(add, float64(defender.Health))
			if !defender.Asserted.Has("noredlifedamage") {
				statemachine.SetRedLifeTo(defender, defender.RedLife+int(math.Round(add)))
			}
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
			// The targets with the hit id excludeid stay (all go when it is below 0) and with
			// keepone one of them is picked at random, a draw even for one target
			// (targetDrop, char.go:8820-8858).
			stays := op.ExcludeID >= 0 && defender.GetHit.HitID == op.ExcludeID
			if stays && op.KeepOne {
				evaluator.RandomRange(attacker, 0, 0)
			}
			if !stays {
				attacker.HasTarget = false
				defender.GetHit.BindTime = 0
				hold, bound = nil, false
			}
		}
	}
	// A bound target takes the velocity of its binder once the binder has
	// acted (updateBinding, char.go:10246-10257, at the end of actionRun,
	// 12736-12743), over a TargetVelSet of the tick: the facings multiply out in
	// the world. The state it was sent into in this batch is entered at its own
	// turn, after the copy, so the axes that state's header writes keep their
	// value.
	if bound {
		if enteredDef == nil || !headerWritesVelSet(*enteredDef, "velset.x", 0) {
			defender.Velocity.X = attacker.Velocity.X
		}
		if enteredDef == nil || !headerWritesVelSet(*enteredDef, "velset.y", 1) {
			defender.Velocity.Y = attacker.Velocity.Y
		}
	}
	return entered, hold, nil
}

// placeHeldTarget puts the target where the last bind of the batch holds it,
// from the binder as it stands now: once the binder has acted and been clamped
// to the screen (xScreenBound, char.go:12728, before updateBinding, 12736-12743).
func placeHeldTarget(attacker, defender *evaluator.Context, hold *bindHold) {
	if hold == nil {
		return
	}
	attScl, defScl := attacker.Scl(), defender.Scl()
	defender.Position.X = match.Float32(match.FromCommon(match.ToCommon(attacker.Position.X, attScl)+hold.x, defScl))
	defender.Position.Y = match.Float32(match.FromCommon(match.ToCommon(attacker.Position.Y, attScl)+hold.y, defScl))
	defender.PosMoved = [2]bool{true, true}
}

// bindHold is a target's place relative to its binder, in the common space.
type bindHold struct{ x, y float64 }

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
		c.Position.X = match.Float32(match.Rescale(target.Position.X, tScl, cScl) + x*facingSign(target.Facing))
		c.PosMoved[0] = true
	}
	if op.HasY {
		c.Position.Y = match.Float32(match.Rescale(target.Position.Y, tScl, cScl) - y)
		c.PosMoved[1] = true
	}
	target.GetHit.BindTime = max(op.Time, 0)
}
