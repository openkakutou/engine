package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/statemachine"
	"math"
	"slices"
)

// runtimeOf is the runtime of the char ref names, nil for a helper that is gone.
func runtimeOf(runtimes *[match.MaxPlayers]FighterRuntime, ref evaluator.TargetRef) *FighterRuntime {
	rt := &runtimes[ref.Slot]
	if ref.Serial == 0 {
		return rt
	}
	if h := findHelper(rt.Helpers, ref.Serial); h != nil {
		return &h.FighterRuntime
	}
	return nil
}

// addTarget puts ref at the end of the char's targets unless it is one already (addTarget,
// char.go:10152-10156).
func addTarget(holder *evaluator.Context, ref evaluator.TargetRef) {
	if slices.Contains(holder.Targets, ref) {
		return
	}
	holder.Targets = append(slices.Clip(holder.Targets), ref)
}

// removeTarget takes ref off the char's targets (char.go:10414-10421).
func removeTarget(holder *evaluator.Context, ref evaluator.TargetRef) {
	i := slices.Index(holder.Targets, ref)
	if i < 0 {
		return
	}
	holder.Targets = slices.Delete(slices.Clone(holder.Targets), i, i+1)
}

// jugglePoints are the points holder has left on target, airJuggle when it is no target of
// its (ghv.getJuggle, char.go:1300-1308).
func jugglePoints(target *evaluator.Context, holder evaluator.TargetRef, airJuggle int) int {
	for _, t := range target.TargetedBy {
		if t.TargetRef == holder {
			return t.Juggle
		}
	}
	return airJuggle
}

// noteTargetedBy makes holder the last char whose target the char is, its juggle points
// kept, airJuggle for a new one (ghv.addId, char.go:1318-1322).
func noteTargetedBy(target *evaluator.Context, holder evaluator.TargetRef, airJuggle int) {
	if n := len(target.TargetedBy); n > 0 && target.TargetedBy[n-1].TargetRef == holder {
		return
	}
	left := jugglePoints(target, holder, airJuggle)
	forgetTargetedBy(target, holder)
	target.TargetedBy = append(slices.Clip(target.TargetedBy), evaluator.TargetedBy{TargetRef: holder, Juggle: left})
}

// forgetTargetedBy takes holder off the chars whose target the char is (ghv.dropPlayerId,
// char.go:1309-1316).
func forgetTargetedBy(target *evaluator.Context, holder evaluator.TargetRef) {
	i := slices.IndexFunc(target.TargetedBy, func(t evaluator.TargetedBy) bool { return t.TargetRef == holder })
	if i < 0 {
		return
	}
	target.TargetedBy = slices.Delete(slices.Clone(target.TargetedBy), i, i+1)
}

// dropTargets drops the targets that are in no hit state before anyone acts, one
// whose state change waits for its turn excepted; a ReversalDef, spent or not,
// keeps its fighter's. A dropped one whose hit had a type forgets the hit's id, and the
// last target takes its place (Char.dropTargets, char.go:10386-10411, 12490).
func dropTargets(runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	drop := func(_ evaluator.TargetRef, holder *FighterRuntime) {
		if len(holder.Context.Targets) == 0 || holder.Context.ReversalAttr != 0 {
			return
		}
		kept := slices.Clone(holder.Context.Targets)
		for i := 0; i < len(kept); {
			rt := runtimeOf(runtimes, kept[i])
			if rt == nil || rt.Context.MoveType == 'H' || rt.Context.StateEntryPending {
				i++
				continue
			}
			kept[i] = kept[len(kept)-1]
			kept = kept[:len(kept)-1]
			if rt.Context.GetHit.Type != 0 {
				rt.Context.GetHit.HitID = -1
			}
		}
		holder.Context.Targets = kept
	}
	forEachChar(runtimes, live, drop)
}

// exitTargets takes the chars that left their hit states, or lie in 5150, off
// everyone's targets once all have acted (exitTarget in Char.update, char.go:
// 10421-10438, 12977-12979): they are free of a bind and of the juggle points spent on
// them. A fighter hit by a ReversalDef stays, as do the targets of a fighter whose
// ReversalDef stands.
func exitTargets(runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	exit := func(ref evaluator.TargetRef, target *FighterRuntime) {
		hit := target.Context.MoveType == 'H'
		if hit {
			target.reversed = false
		}
		if hit && target.Context.StateNo != koState {
			return
		}
		exitTarget(runtimes, ref, target)
	}
	forEachChar(runtimes, live, exit)
}

// exitTarget takes the char ref, of runtime target, off everyone's targets.
func exitTarget(runtimes *[match.MaxPlayers]FighterRuntime, ref evaluator.TargetRef, target *FighterRuntime) {
	if target.reversed {
		return
	}
	for _, by := range target.Context.TargetedBy {
		holder := runtimeOf(runtimes, by.TargetRef)
		if holder != nil && holder.Context.ReversalAttr == 0 {
			removeTarget(&holder.Context, ref)
		}
	}
	target.Context.GetHit.Bind = evaluator.TargetBind{}
	target.Context.TargetedBy = nil
}

// untieDestroyedHelpers takes the helpers that ran DestroySelf this tick off everyone's targets,
// and off the chars that hold their own (Char.destroy, char.go:7075-7094).
func untieDestroyedHelpers(runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	forEachChar(runtimes, live, func(ref evaluator.TargetRef, rt *FighterRuntime) {
		if !rt.Context.Destroyed {
			return
		}
		exitTarget(runtimes, ref, rt)
		for _, held := range rt.Context.Targets {
			if target := runtimeOf(runtimes, held); target != nil {
				forgetTargetedBy(&target.Context, ref)
			}
		}
	})
}

// forEachChar calls do on every live player and its helpers.
func forEachChar(runtimes *[match.MaxPlayers]FighterRuntime, live []int, do func(evaluator.TargetRef, *FighterRuntime)) {
	for _, i := range live {
		do(evaluator.TargetRef{Slot: i}, &runtimes[i])
		for h := range runtimes[i].Helpers {
			helper := &runtimes[i].Helpers[h]
			do(evaluator.TargetRef{Slot: i, Serial: helper.Serial}, &helper.FighterRuntime)
		}
	}
}

// lentTarget is a target of the fighter whose turn it is, which its Target*
// controllers act on: a copy, given back when the turn ends, since what a
// Context points to lives on the heap and the runtimes do not.
type lentTarget struct {
	ref evaluator.TargetRef
	ctx evaluator.Context
	// changed is set once a controller has acted on it.
	changed bool
	// prepared is the basic action it has not acted on yet (FighterRuntime.prepared), nil once a
	// TargetState has taken it out of that state.
	prepared *preparedChange
	// asserted are its flags as the others see them (FighterRuntime.shownFlags): ctx has those of the tick before
	// until its turn.
	asserted evaluator.AssertFlags
}

// lendTargets readies the targets of rt, whose turn begins.
func (m *turnHooks) lendTargets(rt *FighterRuntime, state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime) {
	m.targets = m.targets[:0]
	for _, ref := range rt.Context.Targets {
		target := runtimeOf(runtimes, ref)
		if target == nil {
			continue
		}
		m.targets = append(m.targets, lentTarget{ref: ref, ctx: target.Context, prepared: target.prepared, asserted: target.shownFlags()})
		if ref.Serial == 0 {
			m.targets[len(m.targets)-1].ctx.FighterState = state.Fighters[ref.Slot]
		}
	}
}

// takeTargetsBack gives the targets, as the turn left them, back to the match:
// one that acts later starts from it.
func (m *turnHooks) takeTargetsBack(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime) {
	for i := range m.targets {
		lent := &m.targets[i]
		if !lent.changed {
			continue
		}
		target := runtimeOf(runtimes, lent.ref)
		if target == nil {
			continue
		}
		target.Context, target.prepared = lent.ctx, lent.prepared
		if lent.ref.Serial == 0 {
			state.Fighters[lent.ref.Slot] = lent.ctx.FighterState
		}
	}
	m.targets = m.targets[:0]
	m.giveAddedHits(state, runtimes)
}

// addHits is hitAdd for the hits received (v1.0.0, char.go:7521-7553): the first target takes them or, for a
// fighter without a target, each player of the other side that is being hit; the combo of the fighter's side counts
// them each time.
func (m *turnHooks) addHits(attacker *evaluator.Context, hits int) {
	if len(attacker.Targets) > 0 {
		for _, target := range m.chosenTargets(attacker, evaluator.TargetOp{Kind: "hitadd", Value: hits}) {
			if isSelf(attacker, target.ref) {
				attacker.ReceivedHits += hits
			} else {
				target.ctx.ReceivedHits += hits
				target.changed = true
				showTarget(attacker, target)
			}
			m.countComboHits(attacker, hits)
		}
		return
	}
	if attacker.Side < 0 {
		return
	}
	for slot := range match.MaxPlayers {
		enemy := playerSeenBy(attacker, slot)
		isEnemySlot := match.Side(slot&1) != attacker.Side
		if enemy == nil || !isEnemySlot || (enemy.ReceivedHits == 0 && enemy.MoveType != 'H') {
			continue
		}
		enemy.ReceivedHits += hits
		if slot == attacker.P2Slot {
			attacker.P2.ReceivedHits = enemy.ReceivedHits
		}
		m.addedHits[slot] += hits
		m.countComboHits(attacker, hits)
	}
}

// playerSeenBy is what a fighter reads of the player of slot, nil when there is none.
func playerSeenBy(ctx *evaluator.Context, slot int) *evaluator.Opponent {
	if len(ctx.Players) > 0 && ctx.Players[slot].Valid {
		return &ctx.Players[slot]
	}
	if len(ctx.Players) == 0 && slot == ctx.P2Slot {
		return &ctx.P2
	}
	return nil
}

// countComboHits is addComboHits (v1.0.0, fightscreen.go:6059); a fighter of no team has no combo.
func (m *turnHooks) countComboHits(attacker *evaluator.Context, hits int) {
	if attacker.Side < 0 {
		return
	}
	attacker.ComboCount += hits
	m.comboHits += hits
}

// giveAddedHits gives the match what the HitAdds of the turn counted, and the players the power
// given to their helpers.
func (m *turnHooks) giveAddedHits(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime) {
	for slot := range runtimes {
		if !state.IsPresent(slot) {
			continue
		}
		ctx := &runtimes[slot].Context
		ctx.ReceivedHits += m.addedHits[slot]
		if m.addedPower[slot] != 0 {
			ctx.Power = ctx.ClampPower(ctx.Power + m.addedPower[slot])
		}
		countedInTurn := slot == m.slot && m.serial == 0
		if slot&1 == m.slot&1 && !countedInTurn {
			runtimes[slot].Context.ComboCount += m.comboHits
		}
	}
	m.addedHits, m.comboHits, m.addedPower = [match.MaxPlayers]int{}, 0, [match.MaxPlayers]int{}
}

// lent is the target of the turn ref names, nil when it is gone.
func (m *turnHooks) lent(ref evaluator.TargetRef) *lentTarget {
	for i := range m.targets {
		if m.targets[i].ref == ref {
			return &m.targets[i]
		}
	}
	return nil
}

// actOnTarget is Context.ActOnTarget: a Target* controller that attacker just
// ran, or its HitAdd, acts on its targets, and what attacker reads of them is as they
// now stand (the targetX.Run of bytecode.go:10399-10775).
func actOnTarget(attacker *evaluator.Context, op evaluator.TargetOp) {
	m := attacker.Hooks.(*turnHooks)
	if op.Kind == "targetdrop" {
		m.dropTargets(attacker, op)
		return
	}
	if op.Kind == "hitadd" {
		m.addHits(attacker, op.Value)
		return
	}
	for _, target := range m.chosenTargets(attacker, op) {
		if isSelf(attacker, target.ref) {
			m.actOnSelf(attacker, target, op)
			continue
		}
		lifeBefore := target.ctx.Health
		m.act(attacker, target, op)
		holdLifeOfTheAlive(&target.ctx, lifeBefore)
		target.changed = true
		showTarget(attacker, target)
	}
}

func isSelf(ctx *evaluator.Context, ref evaluator.TargetRef) bool {
	return ref == evaluator.TargetRef{Slot: ctx.SelfSlot(), Serial: ctx.HelperSerial}
}

// actOnSelf is op for a fighter that made itself its own target (TargetAdd): it acts on what the turn has made of it, not
// on the copy lent when the turn began.
func (m *turnHooks) actOnSelf(attacker *evaluator.Context, self *lentTarget, op evaluator.TargetOp) {
	self.ctx = *attacker
	m.act(attacker, self, op)
	holdLifeOfTheAlive(&self.ctx, attacker.Health)
	*attacker = self.ctx
}

// chosenTargets is getTarget(id, index), all of them, those of a hit id, or the one of an
// index among those (char.go:8561-8586); BindToTarget takes the first (8618), and HitAdd the first of
// any id (v1.0.0, char.go:7521-7553).
func (m *turnHooks) chosenTargets(attacker *evaluator.Context, op evaluator.TargetOp) []*lentTarget {
	m.chosen = m.chosen[:0]
	for _, ref := range attacker.Targets {
		target := m.lent(ref)
		if target == nil {
			continue
		}
		if op.Kind != "hitadd" && op.ID >= 0 && target.ctx.GetHit.HitID != op.ID {
			continue
		}
		m.chosen = append(m.chosen, target)
	}
	index := op.Index
	if op.Kind == "bindtotarget" {
		index = max(index, 0)
	}
	if op.Kind == "hitadd" {
		index = 0
	}
	if index < 0 {
		return m.chosen
	}
	if index >= len(m.chosen) {
		return nil
	}
	return m.chosen[index : index+1]
}

// showTarget refreshes what the attacker, and in a team match the fighters that
// act after it, read of its target.
func showTarget(attacker *evaluator.Context, target *lentTarget) {
	seen := snapshotOf(target.ctx.FighterState, &target.ctx)
	seen.Asserted = target.asserted
	target.prepared.showOn(&seen)
	if target.ref.Serial != 0 {
		showHelper(attacker, target.ref, seen)
		return
	}
	if len(attacker.Players) > 0 {
		attacker.Players[target.ref.Slot] = seen
	}
	if target.ref.Slot == attacker.P2Slot {
		seen.TickStart, seen.HasTickStart = attacker.P2.TickStart, attacker.P2.HasTickStart
		attacker.P2 = seen
	}
}

// showHelper puts seen, a helper that is a target, where the attacker reads it.
func showHelper(attacker *evaluator.Context, ref evaluator.TargetRef, seen evaluator.Opponent) {
	put := func(helpers []evaluator.Opponent) []evaluator.Opponent {
		i := slices.IndexFunc(helpers, func(h evaluator.Opponent) bool { return h.HelperSerial == ref.Serial })
		if i < 0 {
			return helpers
		}
		shown := slices.Clone(helpers)
		shown[i] = seen
		return shown
	}
	if len(attacker.Players) > 0 {
		attacker.Players[ref.Slot].Helpers = put(attacker.Players[ref.Slot].Helpers)
	}
	if ref.Slot == attacker.P2Slot {
		attacker.P2.Helpers = put(attacker.P2.Helpers)
	}
}

// act does one controller: TargetBind and BindToTarget bind the target for time;
// TargetFacing turns it the attacker's way (value > 0) or away; TargetState sends
// it into the attacker's state value (a custom state); TargetLifeAdd adds value to
// its life, scaled by its defence unless absolute, never killing it without kill;
// TargetPowerAdd adds power; TargetVelSet and TargetVelAdd set or add to its
// velocity, x toward its facing.
func (m *turnHooks) act(attacker *evaluator.Context, lent *lentTarget, op evaluator.TargetOp) {
	target := &lent.ctx
	switch op.Kind {
	case "bindtotarget":
		bindToTarget(attacker, target, op)
		// It holds the target where it stands (targetBind from bindToTarget, char.go:8651-8656).
		attScl, tarScl := attacker.Scl(), target.Scl()
		x := match.ToCommon(target.Position.X, tarScl) - match.ToCommon(attacker.Position.X, attScl)
		y := match.ToCommon(target.Position.Y, tarScl) - match.ToCommon(attacker.Position.Y, attScl)
		m.bind(attacker, lent, op.Time, x*facingSign(attacker.Facing), y)
	case "targetbind":
		// pos is in the attacker's space (char.go:8608-8612).
		attScl := attacker.Scl()
		m.bind(attacker, lent, op.Time, match.ToCommon(op.X, attScl), -match.ToCommon(op.Y, attScl))
	case "targetfacing":
		if op.Value > 0 {
			target.Facing = attacker.Facing
		}
		if op.Value < 0 {
			target.Facing = attacker.Facing.Opposite()
		}
	case "targetstate":
		m.sendTarget(lent, op.Value)
	case "targetlifeadd":
		targetLifeAdd(attacker, target, lent.asserted, op)
	case "targetredlifeadd":
		targetRedLifeAdd(target, lent.asserted, op)
	case "targetdizzypointsadd":
		if !target.Dizzy && !lent.asserted.Has("nodizzypointsdamage") {
			statemachine.AddDizzyPoints(target, targetStunPoints(attacker, target, op))
		}
	case "targetguardpointsadd":
		if !lent.asserted.Has("noguardpointsdamage") {
			statemachine.AddGuardPoints(target, targetStunPoints(attacker, target, op))
		}
	case "targetpoweradd":
		if target.IsHelper && !target.PlayerType {
			return
		}
		target.Power = target.ClampPower(target.Power + op.Value)
		if lent.ref.Serial != 0 {
			m.addedPower[lent.ref.Slot] += op.Value // its power is its player's (char.go:8461-8469)
		}
	case "targetscoreadd":
		// v1.0.0, char.go:8503-8512
		if !target.IsHelper || target.PlayerType {
			statemachine.AddScore(&attacker.Score, target.Side, lent.asserted, op.Score)
		}
	case "targetvelset", "targetveladd":
		targetVelocity(attacker, target, op)
	}
}

// bind is targetBind (char.go:8604-8616): the target is placed once the binder has
// acted (updateBinding). A time of 0 binds nothing, and a binder its own target
// held is free (setBindTime, setBindToId, char.go:10192-10223).
func (m *turnHooks) bind(binder *evaluator.Context, lent *lentTarget, time int, x, y float64) {
	if binder.GetHit.Bind.IsBy(lent.ref.Slot, lent.ref.Serial) {
		binder.GetHit.Bind = evaluator.TargetBind{}
	}
	target := &lent.ctx
	target.GetHit.Bind = evaluator.TargetBind{}
	if time != 0 {
		target.GetHit.Bind = evaluator.TargetBind{Held: true, Slot: m.slot, Serial: m.serial, Time: time, X: x, Y: y}
	}
}

// sendTarget is TargetState (char.go:8739-8752): the target's state number changes
// and its control goes (stateChange1); the state is entered, header and all, when
// the target next acts out of a hit pause (stateChange2, char.go:6943-6945). One
// the attacker lacks is entered empty (char.go:6880-6887). A target whose keys have moved it this tick
// is in that state already: it is its PrevStateNo (v1.0.0, char.go:13385-13387; drill-prepared, tick 574).
func (m *turnHooks) sendTarget(lent *lentTarget, number int) {
	if number < 0 {
		return
	}
	target := &lent.ctx
	if lent.prepared != nil {
		lent.prepared.applyTo(target)
		lent.prepared = nil
	}
	warnIfMissing(target, m.prog, number)
	target.InOpponentStates, target.StateOwner = true, m.slot
	target.FollowStateOwner()
	pendGivenState(target, number)
}

// inIkemenStates is whether the states the target runs, its own or the attacker's, are of an Ikemen GO character
// (stWgi().ikemenver).
func inIkemenStates(attacker, target *evaluator.Context) bool {
	if target.InOpponentStates {
		return attacker.IkemenChar
	}
	return target.IkemenChar
}

// targetLifeAdd scales the value like a damage of the opposite sign: divided by the
// final defence unless absolute, 1 at least when it is a loss, no more than the
// life, one life left without kill, rounded (computeDamage, char.go:8889-8917,
// called with an attack multiplier of 1 from targetLifeAdd, char.go:8660).
func targetLifeAdd(attacker, target *evaluator.Context, asserted evaluator.AssertFlags, op evaluator.TargetOp) {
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
	if !op.Kill && damage >= float64(target.Health) && (target.Health > 0 || !inIkemenStates(attacker, target)) {
		damage = float64(target.Health - 1)
	}
	taken := int(math.Round(damage))
	life := min(max(target.Health-taken, 0), statemachine.MaxHealth(target))
	lost := target.Health - life
	if lost > 0 {
		target.ReceivedDamage += lost
	}
	// Nothing changes the life of one that is alive once over.hittime has passed (lifeSet, v1.0.0, char.go:8738-8741).
	if target.RoundNoDamage && !target.KnockedOut {
		life = target.Health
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
	// Then the dizzy points, unless dizzy = 0 (v1.0.0, char.go:8449-8456).
	if !op.NoDizzy && !target.Dizzy && !asserted.Has("nodizzypointsdamage") {
		mul := lifeToPoints(attacker, target.GetHit.Attr, "lifetodizzypointsmul")
		statemachine.AddDizzyPoints(target, -float64(taken)*mul)
	}
}

// targetRedLifeAdd adds the value to the red life, scaled like a damage (defence
// unless absolute, a value of less than 1 counting 1, no more than the life)
// (char.go:8719-8727).
func targetRedLifeAdd(target *evaluator.Context, asserted evaluator.AssertFlags, op evaluator.TargetOp) {
	add := float64(op.Value)
	// computeDamage divides by the final defence (char.go:8897).
	if def := target.FinalDefence(); !op.Absolute && def > 0 {
		add /= def
	}
	if add > 0 && add < 1 {
		add = 1
	}
	add = min(add, float64(target.Health))
	if !asserted.Has("noredlifedamage") {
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

// dropTargets is TargetDrop: the targets with the hit id excludeid stay (none does
// when it is below 0) and with keepone one of them only, picked at random, a draw even for
// one. Without excludeid, a target held by a char still flagged as hit (CSF_gethit) goes to
// 5050 (targetDrop, char.go:8820-8860).
func (m *turnHooks) dropTargets(attacker *evaluator.Context, op evaluator.TargetOp) {
	stay := make([]evaluator.TargetRef, 0, len(attacker.Targets))
	for _, ref := range attacker.Targets {
		target := m.lent(ref)
		if target == nil {
			continue
		}
		if op.ExcludeID >= 0 && target.ctx.GetHit.HitID == op.ExcludeID {
			stay = append(stay, ref)
			continue
		}
		// The flag is the runner's own (char.go:8851), not its player's for a helper.
		if m.runnerHit && op.ExcludeID < 0 && isTargetBound(&target.ctx) {
			letFall(&target.ctx)
		}
		m.letGo(attacker, target)
	}
	if op.KeepOne && op.ExcludeID >= 0 && len(stay) > 0 {
		kept := stay[evaluator.RandomRange(attacker, 0, int32(len(stay)-1))]
		for _, ref := range stay {
			if ref != kept {
				m.letGo(attacker, m.lent(ref))
			}
		}
		stay = []evaluator.TargetRef{kept}
	}
	attacker.Targets = stay
}

// isTargetBound reports that one of the chars whose target the char is has bound it (char.go:8116).
func isTargetBound(ctx *evaluator.Context) bool {
	bind := &ctx.GetHit.Bind
	return slices.ContainsFunc(ctx.TargetedBy, func(by evaluator.TargetedBy) bool { return bind.IsBy(by.Slot, by.Serial) })
}

// letGo frees a target dropped by the char whose turn it is, whoever bound it.
func (m *turnHooks) letGo(attacker *evaluator.Context, target *lentTarget) {
	if isTargetBound(&target.ctx) {
		target.ctx.GetHit.Bind = evaluator.TargetBind{}
	}
	forgetTargetedBy(&target.ctx, evaluator.TargetRef{Slot: m.slot, Serial: m.serial})
	target.changed = true
	showTarget(attacker, target)
}

// letFall frees a bound fighter its binder can hold no more and sends it to its own
// state 5050, its control as it was (selfState(5050, -1, -1, -1), char.go:7061-7069).
func letFall(bound *evaluator.Context) {
	bound.GetHit.Bind = evaluator.TargetBind{}
	leaveCustomState(bound)
	ctrl := bound.Ctrl
	pendState(bound, 5050)
	bound.Ctrl = ctrl
}

// letFallFromDestroyed lets fall the fighters still bound to a helper that ran DestroySelf
// this tick: those a pause kept its turn from freeing (Char.destroy, v1.0.0, char.go:6783-6790).
func letFallFromDestroyed(runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	forEachChar(runtimes, live, func(_ evaluator.TargetRef, bound *FighterRuntime) {
		bind := &bound.Context.GetHit.Bind
		if !bind.Held || bind.Serial == 0 {
			return
		}
		binder := binderOf(runtimes, bind)
		if binder == nil || binder.Context.Destroyed {
			letFall(&bound.Context)
		}
	})
}

// updateBinding is what the end of a binder's action does to the target it holds
// (updateBinding, char.go:10226-10260, from actionRun, 12736-12743): the target
// takes the binder's velocity, the facings multiplying out in the world, over a
// TargetVelSet of the turn, and its place from the binder, which has moved and been
// clamped to the screen (12728); a bind whose time is over ends. A binder in its hit
// pause does it too, one held by a pause does not. A helper that ran DestroySelf in the turn
// holds nothing any more: its target goes on as it was (playerID gives no destroyed helper,
// v1.0.0, char.go:9952-9956, 12182-12186; match ronald-moves-2, tick 479).
func updateBinding(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, binder *FighterRuntime, slot, serial int) {
	if binder.heldByPause {
		return
	}
	for _, ref := range binder.Context.Targets {
		rt := runtimeOf(runtimes, ref)
		if rt == nil || !rt.Context.GetHit.Bind.IsBy(slot, serial) {
			continue
		}
		target := &rt.Context
		if target.GetHit.Bind.Time == 0 || binder.Context.Destroyed {
			target.GetHit.Bind = evaluator.TargetBind{}
		} else {
			target.Velocity = binder.Context.Velocity
			bindTo(&binder.Context, target)
			if ref.Serial == 0 {
				state.Fighters[ref.Slot] = target.FighterState
			}
		}
		refreshSnapshot(state, runtimes, ref.Slot)
	}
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

// rebindIfPushed puts each bound char, by BindToParent or BindToRoot as by a target bind, back at its
// place when its binder was pushed and it was not. One pass in run order: what is bound to a char put
// back follows when it comes after it (rebindIfPushed, v1.0.0, char.go:14146-14157).
func rebindIfPushed(runtimes *[match.MaxPlayers]FighterRuntime, actors []actor) {
	for _, a := range actors {
		rt := runtimeOf(runtimes, evaluator.TargetRef{Slot: a.slot, Serial: a.serial})
		if rt == nil || rt.Context.Pushed {
			continue
		}
		bound := &rt.Context
		followed := bound.InterPos
		binder := putBackIfPushed(runtimes, a)
		if binder == nil {
			continue
		}
		drawWhereBinderIs(binder, bound, followed)
		bound.Pushed = true
	}
}

// putBackIfPushed binds the char again when its binder was pushed, and gives that binder; nil when it
// has none or none was pushed.
func putBackIfPushed(runtimes *[match.MaxPlayers]FighterRuntime, a actor) *evaluator.Context {
	root := &runtimes[a.slot]
	if h := findHelper(root.Helpers, a.serial); h != nil && h.Context.Bind.Time != 0 {
		to := helperBinder(root, h)
		if to == nil || !to.Pushed {
			return nil
		}
		bindHelper(root, h)
		return to
	}
	bound := &runtimeOf(runtimes, evaluator.TargetRef{Slot: a.slot, Serial: a.serial}).Context
	bind := &bound.GetHit.Bind
	if !bind.Held || bind.Time == 0 {
		return nil
	}
	by := binderOf(runtimes, bind)
	if by == nil || !by.Context.Pushed {
		return nil
	}
	bindTo(&by.Context, bound)
	return &by.Context
}

// stepBinds takes a tick off the binds once the hits are resolved, unless a pause
// holds the binder; the bind itself stays until the binder has acted
// (updateBinding). A fighter whose binder was hit in this tick falls (Char.tick,
// char.go:13071-13084); hit in it too, it reads the get-hit state of its stance as
// its previous one (13147-13162).
func stepBinds(runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	forEachChar(runtimes, live, func(_ evaluator.TargetRef, bound *FighterRuntime) {
		bind := &bound.Context.GetHit.Bind
		if !bind.Held || bind.Time <= 0 {
			return
		}
		binder := binderOf(runtimes, bind)
		if binder == nil || binder.gotHitTick {
			letFall(&bound.Context)
			if bound.gotHitTick {
				bound.Context.PrevStateNo = customStatePrev(&bound.Context)
			}
			return
		}
		if !binder.heldByPause {
			bind.Time--
		}
	})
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
		c.ChooseP2()
	}
	if op.HasY {
		c.Position.Y = match.Float32(match.Rescale(target.Position.Y, tScl, cScl) - y)
		c.PosMoved[1] = true
	}
}
