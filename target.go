package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/statemachine"
	"math"
)

// dropTargets drops the targets that are in no hit state before anyone acts, one
// whose state change waits for its turn excepted; a ReversalDef, spent or not,
// keeps its fighter's. A dropped one whose hit had a type forgets the hit's id
// (Char.dropTargets, char.go:10386-10411, 12490).
func dropTargets(runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	drop := func(holder *FighterRuntime) {
		if !holder.Context.HasTarget || holder.Context.ReversalAttr != 0 {
			return
		}
		target := &runtimes[holder.targetSlot].Context
		if target.MoveType != 'H' && !target.StateEntryPending {
			holder.Context.HasTarget = false
			if target.GetHit.Type != 0 {
				target.GetHit.HitID = -1
			}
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
		target.Context.GetHit.Bind = evaluator.TargetBind{}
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

// lentTarget is the target of the fighter whose turn it is, which its Target*
// controllers act on: a copy, given back when the turn ends, since what a
// Context points to lives on the heap and the runtimes do not.
type lentTarget struct {
	ctx evaluator.Context
	// lent is set for a fighter that has a target as its turn begins, changed
	// once a controller has acted on it.
	lent, changed bool
}

// lendTarget readies the target of rt, whose turn begins.
func (m *turnHooks) lendTarget(rt *FighterRuntime, state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime) {
	m.target.lent, m.target.changed = rt.Context.HasTarget, false
	if !m.target.lent {
		return
	}
	m.target.ctx = runtimes[rt.targetSlot].Context
	m.target.ctx.FighterState = state.Fighters[rt.targetSlot]
}

// takeTargetBack gives the target of slot, as the turn left it, back to the match:
// one that acts later starts from it.
func (m *turnHooks) takeTargetBack(slot int, state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime) {
	if !m.target.changed {
		return
	}
	m.target.lent, m.target.changed = false, false
	runtimes[slot].Context = m.target.ctx
	state.Fighters[slot] = m.target.ctx.FighterState
}

// actOnTarget is Context.ActOnTarget: a Target* controller that attacker just
// ran, or its HitAdd, acts on its target, and what attacker reads of it is as it
// now stands (the targetX.Run of bytecode.go:10399-10775).
func actOnTarget(attacker *evaluator.Context, op evaluator.TargetOp) {
	m := attacker.Hooks.(*turnHooks)
	if !m.target.lent || !attacker.HasTarget {
		return
	}
	target := &m.target.ctx
	if !choosesTarget(op, target) {
		return
	}
	lifeBefore := target.Health
	m.act(attacker, target, op)
	holdLifeOfTheAlive(target, lifeBefore)
	m.target.changed = true
	showTarget(attacker, target)
}

// choosesTarget is getTarget(id, index) for the fighter's one target: it needs
// the controller's hit id and to be the first of those (char.go:8561-8586).
// TargetDrop looks at every target (bytecode.go:10775) and HitAdd at the first.
func choosesTarget(op evaluator.TargetOp, target *evaluator.Context) bool {
	if op.Kind == "targetdrop" || op.Kind == "hitadd" {
		return true
	}
	if op.ID >= 0 && target.GetHit.HitID != op.ID {
		return false
	}
	return op.Index <= 0
}

// showTarget refreshes what the attacker, and in a team match the fighters that
// act after it, read of its target.
func showTarget(attacker, target *evaluator.Context) {
	seen := snapshotOf(target.FighterState, target)
	if len(attacker.Players) > 0 {
		attacker.Players[attacker.TargetSlot] = seen
	}
	if attacker.TargetSlot == attacker.P2Slot {
		seen.TickStart, seen.HasTickStart = attacker.P2.TickStart, attacker.P2.HasTickStart
		attacker.P2 = seen
	}
}

// act does one controller: TargetBind and BindToTarget bind the target for time;
// TargetFacing turns it the attacker's way (value > 0) or away; TargetState sends
// it into the attacker's state value (a custom state); TargetLifeAdd adds value to
// its life, scaled by its defence unless absolute, never killing it without kill;
// TargetPowerAdd adds power; TargetVelSet and TargetVelAdd set or add to its
// velocity, x toward its facing; TargetDrop lets it go.
func (m *turnHooks) act(attacker, target *evaluator.Context, op evaluator.TargetOp) {
	switch op.Kind {
	case "bindtotarget":
		bindToTarget(attacker, target, op)
		// It holds the target where it stands (targetBind from bindToTarget, char.go:8651-8656).
		attScl, tarScl := attacker.Scl(), target.Scl()
		x := match.ToCommon(target.Position.X, tarScl) - match.ToCommon(attacker.Position.X, attScl)
		y := match.ToCommon(target.Position.Y, tarScl) - match.ToCommon(attacker.Position.Y, attScl)
		m.bind(attacker, target, op.Time, x*facingSign(attacker.Facing), y)
	case "targetbind":
		// pos is in the attacker's space (char.go:8608-8612).
		attScl := attacker.Scl()
		m.bind(attacker, target, op.Time, match.ToCommon(op.X, attScl), -match.ToCommon(op.Y, attScl))
	case "targetfacing":
		if op.Value > 0 {
			target.Facing = attacker.Facing
		}
		if op.Value < 0 {
			target.Facing = attacker.Facing.Opposite()
		}
	case "targetstate":
		m.sendTarget(target, op.Value)
	case "targetlifeadd":
		targetLifeAdd(attacker, target, op)
	case "targetredlifeadd":
		targetRedLifeAdd(target, op)
	case "targetpoweradd":
		target.Power = min(max(target.Power+op.Value, 0), target.PowerMax())
	case "targetvelset", "targetveladd":
		targetVelocity(attacker, target, op)
	case "hitadd":
		target.GetHit.HitCount += op.Value
	case "targetdrop":
		// The flag is the runner's own (char.go:8851): no helper is ever hit here.
		dropTarget(attacker, target, op, m.serial == 0 && m.rt.gotHitTick)
	}
}

// bind is targetBind (char.go:8604-8616): the target is placed once the binder has
// acted (updateBinding). A time of 0 binds nothing, and a binder its own target
// held is free (setBindTime, setBindToId, char.go:10192-10223).
func (m *turnHooks) bind(binder, target *evaluator.Context, time int, x, y float64) {
	if binder.GetHit.Bind.IsBy(binder.TargetSlot, 0) {
		binder.GetHit.Bind = evaluator.TargetBind{}
	}
	target.GetHit.Bind = evaluator.TargetBind{}
	if time != 0 {
		target.GetHit.Bind = evaluator.TargetBind{Held: true, Slot: m.slot, Serial: m.serial, Time: time, X: x, Y: y}
	}
}

// sendTarget is TargetState (char.go:8739-8752): the target's state number changes
// and its control goes (stateChange1); the state is entered, header and all, when
// the target next acts out of a hit pause (stateChange2, char.go:6943-6945). One
// the attacker lacks is entered empty (char.go:6880-6887).
func (m *turnHooks) sendTarget(target *evaluator.Context, number int) {
	if number < 0 {
		return
	}
	warnIfMissing(target, m.prog, number)
	target.InOpponentStates, target.StateOwner = true, m.slot
	target.FollowStateOwner()
	pendState(target, number)
}

// targetLifeAdd scales the value like a damage of the opposite sign: divided by the
// final defence unless absolute, 1 at least when it is a loss, no more than the
// life, one life left without kill, rounded (computeDamage, char.go:8889-8917,
// called with an attack multiplier of 1 from targetLifeAdd, char.go:8660).
func targetLifeAdd(attacker, target *evaluator.Context, op evaluator.TargetOp) {
	if op.Value == 0 {
		// computeDamage returns 0 at once for a damage of 0 (char.go:8892).
		return
	}
	damage := -float64(op.Value)
	if def := target.FinalDefence(); !op.Absolute && def != 0 {
		damage /= def
	}
	if damage > 0 && damage < 1 {
		damage = 1
	}
	damage = min(damage, float64(target.Health))
	// A MUGEN state owner's TargetLifeAdd without kill heals a target with no life to 1
	// (computeDamage, char.go:8909-8914; stWgi is the owner of the target's state).
	stateOwnerIsIkemen := target.IkemenChar
	if target.InOpponentStates {
		stateOwnerIsIkemen = attacker.IkemenChar
	}
	if !op.Kill && damage >= float64(target.Health) && (target.Health > 0 || !stateOwnerIsIkemen) {
		damage = float64(target.Health - 1)
	}
	taken := int(math.Round(damage))
	life := min(max(target.Health-taken, 0), statemachine.MaxHealth(target))
	lost := target.Health - life
	if lost > 0 {
		target.ReceivedDamage += lost
	}
	target.Health = life
	// TargetLifeAdd takes the red life too, by default.lifetoredlifemul of
	// the life it took, unless redlife = 0, and a heal raises it the same way;
	// noredlifedamage is not read here (char.go:8660-8671).
	if !op.NoRedLife && lost != 0 {
		mul := attacker.Consts.Lookup("default.lifetoredlifemul").Number
		if evaluator.IsHyper(target.GetHit.Attr) {
			mul = attacker.Consts.Lookup("super.lifetoredlifemul").Number
		}
		statemachine.SetRedLifeTo(target, target.RedLife-int(math.Round(float64(lost)*mul)))
	}
	if target.Health == 0 {
		target.RedLife = 0
	}
}

// targetRedLifeAdd adds the value to the red life, scaled like a damage (defence
// unless absolute, a value of less than 1 counting 1, no more than the life)
// (char.go:8719-8727).
func targetRedLifeAdd(target *evaluator.Context, op evaluator.TargetOp) {
	add := float64(op.Value)
	// computeDamage divides by the final defence (char.go:8897).
	if def := target.FinalDefence(); !op.Absolute && def > 0 {
		add /= def
	}
	if add > 0 && add < 1 {
		add = 1
	}
	add = min(add, float64(target.Health))
	if !target.Asserted.Has("noredlifedamage") {
		statemachine.SetRedLifeTo(target, target.RedLife+int(math.Round(add)))
	}
}

// targetVelocity is TargetVelSet and TargetVelAdd: the speed is in the attacker's
// space, x toward the target's facing (char.go:8750-8805).
func targetVelocity(attacker, target *evaluator.Context, op evaluator.TargetOp) {
	attScl, tarScl := attacker.Scl(), target.Scl()
	x := match.Rescale(op.X, attScl, tarScl) * facingSign(target.Facing)
	y := match.Rescale(-op.Y, attScl, tarScl)
	if op.Kind == "targetveladd" {
		x += target.Velocity.X
		y += target.Velocity.Y
	}
	if op.HasX {
		target.Velocity.X = x
	}
	if op.HasY {
		target.Velocity.Y = y
	}
}

// dropTarget is TargetDrop: the target with the hit id excludeid stays (none does
// when it is below 0) and with keepone the ones that stay are picked from at
// random, a draw even for one. Without excludeid, a target held by an attacker
// still flagged as hit (CSF_gethit, attackerHit) goes to 5050 (targetDrop, char.go:
// 8820-8858).
func dropTarget(attacker, target *evaluator.Context, op evaluator.TargetOp, attackerHit bool) {
	stays := op.ExcludeID >= 0 && target.GetHit.HitID == op.ExcludeID
	if stays && op.KeepOne {
		evaluator.RandomRange(attacker, 0, 0)
	}
	if stays {
		return
	}
	attacker.HasTarget = false
	if attackerHit && op.ExcludeID < 0 && target.GetHit.Bind.Held {
		letFall(target)
	}
	target.GetHit.Bind = evaluator.TargetBind{}
}

// letFall frees a bound fighter its binder can hold no more and sends it to its own
// state 5050, its control as it was (selfState(5050, -1, -1, -1), char.go:7061-7069).
func letFall(bound *evaluator.Context) {
	bound.GetHit.Bind = evaluator.TargetBind{}
	leaveCustomState(bound)
	bound.FollowStateOwner()
	ctrl := bound.Ctrl
	pendState(bound, 5050)
	bound.Ctrl = ctrl
}

// letFallFromDestroyed lets fall the fighters bound to a helper that ran DestroySelf
// this tick (Char.destroy, char.go:7079-7091).
func letFallFromDestroyed(runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	for _, i := range live {
		bind := &runtimes[i].Context.GetHit.Bind
		if !bind.Held || bind.Serial == 0 {
			continue
		}
		binder := binderOf(runtimes, bind)
		if binder == nil || binder.Context.Destroyed {
			letFall(&runtimes[i].Context)
		}
	}
}

// updateBinding is what the end of a binder's action does to the target it holds
// (updateBinding, char.go:10226-10260, from actionRun, 12736-12743): the target
// takes the binder's velocity, the facings multiplying out in the world, over a
// TargetVelSet of the turn, and its place from the binder, which has moved and been
// clamped to the screen (12728); a bind whose time is over ends. A binder in its hit
// pause does it too, one held by a pause does not.
func updateBinding(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, binder *FighterRuntime, slot, serial int) {
	if !binder.Context.HasTarget || binder.heldByPause {
		return
	}
	target := &runtimes[binder.targetSlot].Context
	if !target.GetHit.Bind.IsBy(slot, serial) {
		return
	}
	if target.GetHit.Bind.Time == 0 {
		target.GetHit.Bind = evaluator.TargetBind{}
	} else {
		target.Velocity = binder.Context.Velocity
		bindTo(&binder.Context, target)
		state.Fighters[binder.targetSlot] = target.FighterState
	}
	refreshSnapshot(state, runtimes, binder.targetSlot)
}

// bindTo puts a bound fighter at its place from its binder, the camera following it
// as it follows the binder (bindToPlayer, char.go:10263-10290).
func bindTo(binder, bound *evaluator.Context) {
	bind := &bound.GetHit.Bind
	binderScl, scl := binder.Scl(), bound.Scl()
	x := match.ToCommon(binder.Position.X, binderScl) + bind.X*facingSign(binder.Facing)
	y := match.ToCommon(binder.Position.Y, binderScl) + bind.Y
	bound.Position = match.Position{X: match.FromCommon(x, scl), Y: match.FromCommon(y, scl)}.Float32()
	bound.PosMoved = [2]bool{true, true}
	bound.InterPos.X = match.Float32(bound.Position.X + match.Rescale(binder.InterPos.X-binder.Position.X, binderScl, scl))
	bound.InterPos.Y = match.Float32(bound.Position.Y + match.Rescale(binder.InterPos.Y-binder.Position.Y, binderScl, scl))
	bound.HeldPos = bound.InterPos
}

// rebindIfPushed puts a bound fighter back at its place when its binder was pushed
// and it was not (char.go:14905-14918).
func rebindIfPushed(runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	for _, i := range live {
		bound := &runtimes[i].Context
		bind := &bound.GetHit.Bind
		if !bind.Held || bind.Time == 0 || bind.Serial != 0 || bound.Pushed {
			continue
		}
		if binder := &runtimes[bind.Slot].Context; binder.Pushed {
			bindTo(binder, bound)
		}
	}
}

// stepBinds takes a tick off the binds once the hits are resolved, unless a pause
// holds the binder; the bind itself stays until the binder has acted
// (updateBinding). A fighter whose binder was hit in this tick falls (Char.tick,
// char.go:13071-13084); hit in it too, it reads the get-hit state of its stance as
// its previous one (13147-13162).
func stepBinds(runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	for _, i := range live {
		bound := &runtimes[i]
		bind := &bound.Context.GetHit.Bind
		if !bind.Held || bind.Time <= 0 {
			continue
		}
		binder := binderOf(runtimes, bind)
		if binder == nil || binder.gotHitTick {
			letFall(&bound.Context)
			if bound.gotHitTick {
				bound.Context.PrevStateNo = customStatePrev(&bound.Context)
			}
			continue
		}
		if !binder.heldByPause {
			bind.Time--
		}
	}
}

// binderOf is the fighter that holds bind, nil for a helper that is gone.
func binderOf(runtimes *[match.MaxPlayers]FighterRuntime, bind *evaluator.TargetBind) *FighterRuntime {
	rt := &runtimes[bind.Slot]
	if bind.Serial == 0 {
		return rt
	}
	if h := findHelper(rt.Helpers, bind.Serial); h != nil {
		return &h.FighterRuntime
	}
	return nil
}

// bindToTarget is BindToTarget (char.go:8618-8650): the fighter moves to its
// target plus pos (x toward the target's facing, from its head or middle
// when asked).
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
}
