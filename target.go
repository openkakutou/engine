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
		if len(holder.Context.Targets) == 0 || holder.Context.HadReversalDef() {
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
		if holder != nil && !holder.Context.HadReversalDef() {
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

// fighterOf is the one lookup of a char by its ref while a turn lasts: the runtime of a player, of a helper of its list, or
// of a helper the turn made for it that its list does not hold yet (a char of sys.chars as soon as newHelper has run,
// v1.0.0, char.go:6856). nil for a helper that is gone. The runtime is good until the turn makes another helper.
func (m *turnHooks) fighterOf(runtimes *[match.MaxPlayers]FighterRuntime, ref evaluator.TargetRef) *FighterRuntime {
	rt := runtimeOf(runtimes, ref)
	if rt != nil {
		return rt
	}
	return m.madeInTurn(ref)
}

// madeInTurn is the runtime of a helper of the batches the turn made, nil for any other.
func (m *turnHooks) madeInTurn(ref evaluator.TargetRef) *FighterRuntime {
	batch := m.madeFor(ref.Slot)
	if batch == nil {
		return nil
	}
	h := findHelper(batch.helpers, ref.Serial)
	if h == nil {
		return nil
	}
	return &h.FighterRuntime
}

// madeFor is the batch of what the turn has made for the player of slot, nil when it made nothing for it.
func (m *turnHooks) madeFor(slot int) *helperBatch {
	if slot == m.slot {
		if !m.started {
			return nil
		}
		return &m.b
	}
	for i := range m.others {
		if m.others[i].slot == slot {
			return &m.others[i].b
		}
	}
	return nil
}

// targetOf is the runtime of the char ref names, looked up as the controller runs: nil for a helper that is gone or that
// ran DestroySelf (playerID, v1.0.0, sys.go:1646-1662).
func (m *turnHooks) targetOf(ref evaluator.TargetRef) *FighterRuntime {
	rt := m.fighterOf(m.players, ref)
	if rt == nil || rt.Context.Destroyed {
		return nil
	}
	return rt
}

// flaggedHit is whether by has CSF_gethit (got hit this tick).
func (m *turnHooks) flaggedHit(by evaluator.TargetRef) bool {
	rt := m.fighterOf(m.players, by)
	return rt != nil && rt.gotHitTick
}

// addHits is hitAdd for the hits received (v1.0.0, char.go:7521-7553): the first target takes them or, for a
// fighter without a target, each player of the other side that is being hit; the combo of the fighter's side counts
// them each time.
func (m *turnHooks) addHits(attacker *evaluator.Context, hits int) {
	if len(attacker.Targets) > 0 {
		for _, chosen := range m.chosenTargets(attacker, evaluator.TargetOp{Kind: "hitadd", Value: hits}) {
			chosen.rt.Context.ReceivedHits += hits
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
		m.countComboHits(attacker, hits)
	}
}

// playerSeenBy is what a fighter reads of the player of slot, nil when there is none.
func playerSeenBy(ctx *evaluator.Context, slot int) *evaluator.Context {
	if len(ctx.Players) > 0 {
		return ctx.Players[slot]
	}
	if slot == ctx.P2Slot {
		return ctx.P2
	}
	return nil
}

// countComboHits is addComboHits for the side of the fighter (v1.0.0, fightscreen.go:6059).
func (m *turnHooks) countComboHits(attacker *evaluator.Context, hits int) {
	addComboHits(m.state, m.players, attacker.Side, hits)
}

// addComboHits adds hits to the combo of the teamside, which each player of it holds and every fighter of it reads through its
// player (the one sys.comboCount[side] of v1.0.0, fightscreen.go:6059-6063). A side below 0, of no team, has no combo.
func addComboHits(state *match.TeamState, players *[match.MaxPlayers]FighterRuntime, side match.Side, hits int) {
	if side < 0 {
		return
	}
	for slot := range match.MaxPlayers {
		if state.IsPresent(slot) && players[slot].Context.Side == side {
			players[slot].Context.ComboCount += hits
		}
	}
}

// actOnTarget is Context.ActOnTarget: a Target* controller that runner just ran, or its HitAdd, acts on the targets of
// attacker, which is runner or the fighter its redirectid names, and what runner reads of them is as they now stand
// (the targetX.Run of bytecode.go:9690-10080, 13444-13600, hitAdd.Run, 11608). The match's values, the seed and the score are runner's.
func actOnTarget(runner, attacker *evaluator.Context, op evaluator.TargetOp) {
	m := runner.Hooks.(*turnHooks)
	if op.Kind == "targetdrop" {
		m.dropTargets(runner, attacker, op)
		return
	}
	if op.Kind == "hitadd" {
		m.addHits(attacker, op.Value)
		return
	}
	for _, chosen := range m.chosenTargets(attacker, op) {
		m.act(runner, attacker, chosen, op)
	}
}

// noteTarget is Context.NoteTarget: it tells the char ref that holder holds it (ghv.addId, v1.0.0, char.go:9905-9906).
func noteTarget(runner, holder *evaluator.Context, ref evaluator.TargetRef) {
	m := runner.Hooks.(*turnHooks)
	target := m.targetOf(ref)
	if target == nil {
		return
	}
	noteTargetedBy(&target.Context, holder.Ref(), airJuggle(holder))
}

// chosenTarget is a target a controller acts on: the char and its runtime, found once.
type chosenTarget struct {
	ref evaluator.TargetRef
	rt  *FighterRuntime
}

// chosenTargets is getTarget(id, index), all of them, those of a hit id, or the one of an
// index among those (char.go:8561-8586); BindToTarget takes the first (8618), and HitAdd the first of
// any id (v1.0.0, char.go:7521-7553). A char that cannot be a target is not counted. The list is the hooks' own,
// good until the next call.
func (m *turnHooks) chosenTargets(attacker *evaluator.Context, op evaluator.TargetOp) []chosenTarget {
	m.chosen = m.chosen[:0]
	for _, ref := range attacker.Targets {
		target := m.targetOf(ref)
		if target == nil {
			continue
		}
		if op.Kind != "hitadd" && op.ID >= 0 && target.Context.GetHit.HitID != op.ID {
			continue
		}
		m.chosen = append(m.chosen, chosenTarget{ref: ref, rt: target})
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

// act does one controller: TargetBind and BindToTarget bind the target for time;
// TargetFacing turns it the attacker's way (value > 0) or away; TargetState sends
// it into the attacker's state value (a custom state); TargetLifeAdd adds value to
// its life, scaled by its defence unless absolute, never killing it without kill;
// TargetPowerAdd adds power; TargetVelSet and TargetVelAdd set or add to its
// velocity, x toward its facing.
func (m *turnHooks) act(runner, attacker *evaluator.Context, chosen chosenTarget, op evaluator.TargetOp) {
	target := &chosen.rt.Context
	switch op.Kind {
	case "bindtotarget":
		bindToTarget(attacker, target, op)
		// It holds the target where it stands (targetBind from bindToTarget, char.go:8651-8656).
		attScl, tarScl := attacker.Scl(), target.Scl()
		x := match.ToCommon(target.Position.X, tarScl) - match.ToCommon(attacker.Position.X, attScl)
		y := match.ToCommon(target.Position.Y, tarScl) - match.ToCommon(attacker.Position.Y, attScl)
		m.bind(attacker, chosen, op.Time, x*facingSign(attacker.Facing), y)
	case "targetbind":
		// pos is in the attacker's space (char.go:8608-8612).
		attScl := attacker.Scl()
		m.bind(attacker, chosen, op.Time, match.ToCommon(op.X, attScl), -match.ToCommon(op.Y, attScl))
	case "targetfacing":
		if op.Value > 0 {
			target.Facing = attacker.Facing
		}
		if op.Value < 0 {
			target.Facing = attacker.Facing.Opposite()
		}
	case "targetstate":
		m.sendTarget(targetStatesOwner(runner, attacker), chosen.ref.Slot, target, op.Value)
	case "targetlifeadd":
		targetLifeAdd(attacker, target, op)
	case "targetredlifeadd":
		targetRedLifeAdd(target, op)
	case "targetdizzypointsadd":
		if !target.Dizzy && !target.Asserted.Has("nodizzypointsdamage") {
			statemachine.AddDizzyPoints(target, targetStunPoints(attacker, target, op))
		}
	case "targetguardpointsadd":
		if !target.Asserted.Has("noguardpointsdamage") {
			statemachine.AddGuardPoints(target, targetStunPoints(attacker, target, op))
		}
	case "targetpoweradd":
		if target.IsHelper && !target.PlayerType {
			return
		}
		owner := target.Player()
		owner.Power = owner.ClampPower(owner.Power + op.Value)
	case "targetscoreadd":
		// v1.0.0, char.go:8503-8512
		if !target.IsHelper || target.PlayerType {
			statemachine.AddScore(&runner.Score, target.Side, target.Asserted, op.Score)
		}
	case "targetvelset", "targetveladd":
		targetVelocity(attacker, target, op)
	}
}

// bind is targetBind (char.go:8604-8616): the target is placed once the binder has
// acted (updateBinding). A time of 0 binds nothing, and a binder its own target
// held is free (setBindTime, setBindToId, char.go:9909-9940). A fighter its own target is bound to no one:
// setBindToId lets go of the bind it has just made (char.go:9923-9937).
func (m *turnHooks) bind(binder *evaluator.Context, chosen chosenTarget, time int, x, y float64) {
	by := binder.Ref()
	if binder.GetHit.Bind.IsBy(chosen.ref.Slot, chosen.ref.Serial) {
		binder.GetHit.Bind = evaluator.TargetBind{}
	}
	target := &chosen.rt.Context
	target.GetHit.Bind = evaluator.TargetBind{}
	if time == 0 || chosen.ref == by {
		return
	}
	target.GetHit.Bind = evaluator.TargetBind{Held: true, Slot: by.Slot, Serial: by.Serial, Time: time, X: x, Y: y}
}

// targetStatesOwner is the player whose states TargetState gives (targetState, v1.0.0, char.go:8516-8526): the one
// whose state the attacker is in, its own in the -2 and -4 of the runner. The attacker is not the runner with a
// redirectid, and is then out of its turn.
func targetStatesOwner(runner, attacker *evaluator.Context) int {
	if attacker == runner {
		return runner.CodeOwnerSlot()
	}
	if attacker.InOpponentStates {
		return attacker.StateOwner
	}
	return attacker.SelfSlot()
}

// sendTarget is TargetState (char.go:8739-8752): the target, in slot self, goes to the state number of the character
// in slot owner: its number changes and its control goes (stateChange1); the state is entered, header and all, when
// the target next acts out of a hit pause (stateChange2, char.go:6704-6706). One
// that character lacks is entered empty (char.go:6639-6647). A target whose keys have moved it this tick
// is in that state already, made before anyone acted: it is its PrevStateNo (v1.0.0, char.go:13385-13387;
// drill-prepared, tick 574).
func (m *turnHooks) sendTarget(owner, self int, target *evaluator.Context, number int) {
	if number < 0 {
		return
	}
	enterStatesOf(target, m.programs, owner, self)
	warnIfMissing(target, m.programs[owner], number)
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
	if !op.Kill && damage >= float64(target.Health) && (target.Health > 0 || !inIkemenStates(attacker, target)) {
		damage = float64(target.Health - 1)
	}
	taken := int(math.Round(damage))
	life := min(max(target.Health-taken, 0), statemachine.MaxHealth(target))
	lost := target.Health - life
	if lost > 0 {
		target.ReceivedDamage += lost
	}
	statemachine.SetLife(target, life)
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
	if !op.NoDizzy && !target.Dizzy && !target.Asserted.Has("nodizzypointsdamage") {
		mul := attacker.LifeMultiplier(target.GetHit.Attr, "lifetodizzypointsmul")
		statemachine.AddDizzyPoints(target, -float64(taken)*mul)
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

// dropTargets is TargetDrop: the targets with the hit id excludeid stay (none does
// when it is below 0) and with keepone one of them only, picked at random, a draw even for
// one. Without excludeid, a target held by a char still flagged as hit (CSF_gethit) goes to
// 5050 (targetDrop, char.go:8585-8640).
func (m *turnHooks) dropTargets(runner, attacker *evaluator.Context, op evaluator.TargetOp) {
	by := attacker.Ref()
	// The flag is the char's own that runs it (char.go:8629), not its player's for a helper.
	hit := m.flaggedHit(by)
	stay := make([]chosenTarget, 0, len(attacker.Targets))
	for _, ref := range attacker.Targets {
		target := m.targetOf(ref)
		if target == nil {
			continue
		}
		if op.ExcludeID >= 0 && target.Context.GetHit.HitID == op.ExcludeID {
			stay = append(stay, chosenTarget{ref: ref, rt: target})
			continue
		}
		if hit && op.ExcludeID < 0 && isTargetBound(&target.Context) {
			letFall(&target.Context)
		}
		letGo(by, &target.Context)
	}
	if op.KeepOne && op.ExcludeID >= 0 && len(stay) > 0 {
		kept := stay[evaluator.RandomRange(runner, 0, int32(len(stay)-1))]
		for _, other := range stay {
			if other.ref != kept.ref {
				letGo(by, &other.rt.Context)
			}
		}
		stay = []chosenTarget{kept}
	}
	attacker.Targets = make([]evaluator.TargetRef, 0, len(stay))
	for _, held := range stay {
		attacker.Targets = append(attacker.Targets, held.ref)
	}
}

// isTargetBound reports that one of the chars whose target the char is has bound it (char.go:8116).
func isTargetBound(ctx *evaluator.Context) bool {
	bind := &ctx.GetHit.Bind
	return slices.ContainsFunc(ctx.TargetedBy, func(by evaluator.TargetedBy) bool { return bind.IsBy(by.Slot, by.Serial) })
}

// letGo frees a target dropped by the char by, whoever bound it.
func letGo(by evaluator.TargetRef, target *evaluator.Context) {
	if isTargetBound(target) {
		target.GetHit.Bind = evaluator.TargetBind{}
	}
	forgetTargetedBy(target, by)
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
func updateBinding(runtimes *[match.MaxPlayers]FighterRuntime, binder *FighterRuntime, slot, serial int) {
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
		}
	}
}

// bindTo puts a bound fighter at its place from its binder, the camera following it
// as it follows the binder (bindToPlayer, char.go:10263-10290).
func bindTo(binder, bound *evaluator.Context) {
	bind := &bound.GetHit.Bind
	binderScl, scl := binder.Scl(), bound.Scl()
	x := match.ToCommon(binder.Position.X, binderScl) + (bind.X+match.ToCommon(bound.BindPosAdd[0], scl))*facingSign(binder.Facing)
	y := match.ToCommon(binder.Position.Y, binderScl) + bind.Y - match.ToCommon(bound.BindPosAdd[1], scl)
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
