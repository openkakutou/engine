package engine

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/hitdetect"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/statemachine"
)

// hitGetter is a char in the hit detection: a player or a helper, with its runtime.
type hitGetter struct {
	ref evaluator.TargetRef
	rt  *FighterRuntime
}

// isPlayer reports a player: a helper takes no power and pushes nobody back.
func (g hitGetter) isPlayer() bool { return g.ref.Serial == 0 }

// isPlayerType is a player, or a helper that counts as one (evaluator.Context.PlayerType).
func (g hitGetter) isPlayerType() bool { return g.isPlayer() || g.rt.Context.PlayerType }

// hitPhase is the hit detection of one tick (collisionDetection, char.go:14917-14980): the
// match as the actions, the push and the projectiles' moves left it.
type hitPhase struct {
	state    *match.TeamState
	programs *[match.MaxPlayers]FighterProgram
	runtimes *[match.MaxPlayers]FighterRuntime
	frames   *[match.MaxPlayers]air.Frame
	clock    comboClock
	sounds   *[match.MaxPlayers][]evaluator.SoundEvent
	// chars are the players and helpers on the field, in run order; getters the same in the order
	// their hits are looked at.
	*hitLists
}

// comboClock is what a hit needs of the tick's configuration, not the whole of it: the
// pointers of a TickConfig kept in a hitPhase would send them to the heap at every tick.
type comboClock struct{ tick, window int }

// hitLists are the lists a hit phase works on: names, not pointers, which would send the match
// to the heap.
type hitLists struct {
	chars, getters []evaluator.TargetRef
	// traded are the pairs whose attacks both land, one with a p1stateno (trades).
	traded [][2]evaluator.TargetRef
}

// phaseLists are kept from one hit phase to the next so that a tick without a hit allocates
// nothing: the simulation runs on one thread.
var phaseLists hitLists

// gather lists the chars that acted in the tick and can hit, be hit or push: none on standby
// itself (char.go:14124, 14146, 14553), nor a helper that is gone.
func (p *hitPhase) gather(actors []actor) {
	p.chars = p.chars[:0]
	for _, a := range actors {
		ref := evaluator.TargetRef{Slot: a.slot, Serial: a.serial}
		rt := runtimeOf(p.runtimes, ref)
		if rt == nil {
			continue
		}
		// One on standby too (update, v1.0.0, char.go:12314-12428).
		rt.Context.Defence = rt.Context.FinalDefence()
		if !rt.Context.Standby {
			p.chars = append(p.chars, ref)
		}
	}
}

// char is the char ref names, with its runtime.
func (p *hitPhase) char(ref evaluator.TargetRef) hitGetter {
	return hitGetter{ref: ref, rt: runtimeOf(p.runtimes, ref)}
}

// begin notes, on each char, what the hits of the tick read as it was before the first one.
func (p *hitPhase) begin() {
	for _, ref := range p.chars {
		rt := p.char(ref).rt
		unhittableForItsPause(&rt.Context)
		undarkenForItsPause(p.runtimes, ref)
		rt.hitTmp = hitTmp(rt)
		rt.fellBefore = rt.Context.GetHit.Fall
		rt.acts = !rt.heldByPause && rt.HitPause == 0
		rt.changing = rt.Context.StateEntryPending
		rt.reversalStood = rt.Context.ReversalAttr != 0 && !rt.Context.ReversalSpent
		rt.hitActive = rt.Context.MoveType != 'I' || rt.reversalStood
		rt.hitMoveType = rt.Context.MoveType
		rt.tradeLost = false
		rt.hitBefore, rt.helpersHitBefore = rt.HitDefHits, len(rt.hitDefHelpers)
	}
}

// frame is the animation frame whose boxes a char shows.
func (p *hitPhase) frame(c hitGetter) air.Frame {
	if c.isPlayer() {
		return p.frames[c.ref.Slot]
	}
	if h := findHelper(p.runtimes[c.ref.Slot].Helpers, c.ref.Serial); h != nil {
		return h.Frame
	}
	return air.Frame{}
}

// hits lands the HitDefs and the ReversalDefs: each char in turn is hit by the attacks that reach it, in the
// order the attackers acted, those with a ReversalDef looked at first, then those with a HitDef, then by id
// (collisionDetection, hitDetectionPlayer, v1.0.0, char.go:14158-14207, 13432-13657).
func (p *hitPhase) hits() error {
	p.getters, p.traded = p.getters[:0], p.traded[:0]
	attacked := false
	for _, ref := range p.chars {
		p.getters = append(p.getters, ref)
		attacked = attacked || attackRank(p.char(ref).rt) > 0
	}
	if !attacked {
		return nil
	}
	slices.SortStableFunc(p.getters, func(a, b evaluator.TargetRef) int {
		one, other := p.char(a), p.char(b)
		if rank := attackRank(other.rt) - attackRank(one.rt); rank != 0 {
			return rank
		}
		return p.idOrder(one) - p.idOrder(other)
	})
	p.reversals()
	if p.hasTrade() {
		return p.hitsByAttacker()
	}
	for _, ref := range p.getters {
		if err := p.hitsOn(p.char(ref)); err != nil {
			return err
		}
	}
	return nil
}

// reversals lands every ReversalDef before the first HitDef: an attack that is reversed hits nobody else (nightly
// 4aa65050, char.go:14696, 15519-15569). In v1.0.0 it still hits those looked at before its own fighter
// (char.go:13445-13657), see hitsOn. A ReversalDef of hitonce 1 then stops no second attack: that one hits in the same
// tick (hitPrecheck, char.go:11677), where v1.0.0 makes it wait for the next.
func (p *hitPhase) reversals() {
	for _, ref := range p.getters {
		getter := p.char(ref)
		if getter.rt.Context.Ikemen100Bugs {
			return
		}
		for _, other := range p.chars {
			reverser := p.char(other)
			if other != ref && reverser.rt.Context.ReversalAttr != 0 {
				p.reverse(reverser, getter)
			}
		}
	}
	for _, ref := range p.chars {
		rt := p.char(ref).rt
		if rt.Context.ReversalSpent {
			rt.reversalStood = false
		}
	}
}

// attackRank is 2 for a char whose ReversalDef stands, 1 for one whose HitDef does, else 0
// (getPr, v1.0.0, char.go:14167-14175).
func attackRank(rt *FighterRuntime) int {
	switch {
	case rt.reversalStood:
		return 2
	case rt.standingAttack():
		return 1
	}
	return 0
}

// idOrder sorts chars as their ids do: the players, then the helpers as they were made.
func (p *hitPhase) idOrder(c hitGetter) int {
	if !c.isPlayer() {
		return match.MaxPlayers + findHelper(p.runtimes[c.ref.Slot].Helpers, c.ref.Serial).Born
	}
	before := 0
	for slot := range match.MaxPlayers {
		if evaluator.IDBefore(p.state.Joined, slot, c.ref.Slot) {
			before++
		}
	}
	return before
}

// hitsOn lands on getter every attack that reaches it.
func (p *hitPhase) hitsOn(getter hitGetter) error {
	for _, ref := range p.chars {
		if ref == getter.ref {
			continue
		}
		attacker := p.char(ref)
		if attacker.rt.Context.ReversalAttr != 0 {
			if attacker.rt.Context.Ikemen100Bugs {
				p.reverse(attacker, getter)
			}
			continue
		}
		if err := p.hitOne(attacker, getter); err != nil {
			return err
		}
	}
	return nil
}

// hitOne lands the attacker's HitDef on the getter when it reaches it and nothing stops it.
func (p *hitPhase) hitOne(attacker, getter hitGetter) error {
	if !p.canHit(attacker, getter) || !p.beats(attacker, getter) || !p.boxesTouch(attacker, getter) {
		return nil
	}
	traded := p.trades(attacker, getter)
	if p.refuses(attacker, getter, attacker.rt.hitParams(), traded) {
		return nil
	}
	return p.land(attacker, getter, traded)
}

// hasTrade reports that two attacks of the tick trade (trades), before any has landed.
func (p *hitPhase) hasTrade() bool {
	for _, ref := range p.chars {
		attacker := p.char(ref)
		if attacker.rt.Context.Ikemen100Bugs {
			return false
		}
		if attacker.rt.Context.ReversalAttr != 0 || !attacker.rt.standingAttack() || attacker.rt.hitParams().P1StateNo < 0 {
			continue
		}
		for _, other := range p.chars {
			getter := p.char(other)
			if other == ref || !p.canHit(attacker, getter) || !p.boxesTouch(attacker, getter) {
				continue
			}
			if p.trades(attacker, getter) {
				p.traded = p.traded[:0]
				return true
			}
		}
	}
	return false
}

// hitsByAttacker lands the hits of a tick with a trade: those of each attacker in turn, by id (nightly 4aa65050,
// char.go:14696-14950). With a third fighter in reach, who enters its p1stateno depends on that order. Every other tick
// keeps v1.0.0's, where each char in turn takes the hits that reach it.
func (p *hitPhase) hitsByAttacker() error {
	for _, ref := range p.getters {
		attacker := p.char(ref)
		if attacker.rt.Context.ReversalAttr != 0 {
			continue
		}
		for _, other := range p.getters {
			if other == ref {
				continue
			}
			if err := p.hitOne(attacker, p.char(other)); err != nil {
				return err
			}
		}
	}
	return nil
}

// canHit is what an attack must pass before its boxes are looked at (hitPrecheck,
// char.go:11168-11218): it is not spent, it affects the getter's side, the attacker has the
// juggle points, it has not hit the getter yet, and the getter's defences let it through.
func (p *hitPhase) canHit(attacker, getter hitGetter) bool {
	rt := attacker.rt
	if !hitDefReady(rt) || rt.hitDefHas(getter.ref) {
		return false
	}
	if !affectsSide(rt.HitDef, rt.HitDefSide, getter.rt.Context.Side) || !p.hasJuggle(attacker, getter) {
		return false
	}
	return hittable(getter, attacker.ref, rt.hitParams(), rt.attackAttr())
}

// hasJuggle reports that the attacker has the juggle points its attack costs left on the
// getter; a MUGEN character needs them only on a target, an Ikemen GO one only on a falling
// fighter (char.go:11179-11190).
func (p *hitPhase) hasJuggle(attacker, getter hitGetter) bool {
	ctx := &attacker.rt.Context
	if ctx.Asserted.Has("nojugglecheck") || ctx.Juggle <= jugglePoints(&getter.rt.Context, attacker.ref, airJuggle(ctx)) {
		return true
	}
	if ctx.IkemenChar {
		return getter.rt.hitTmp < 2
	}
	return !slices.Contains(ctx.Targets, getter.ref)
}

// hittable is attrCheck (char.go:11037-11143) for a HitDef or a projectile's, of params and
// attr, given by the char striker: the getter's unhittable time, the chain ids, hitflag and
// the HitBy slots.
func hittable(getter hitGetter, striker evaluator.TargetRef, params *combat.HitDefParams, attr int32) bool {
	ctx := &getter.rt.Context
	if ctx.UnhittableTime > 0 || params.Attr == 0 {
		return false
	}
	g := &ctx.GetHit
	if params.ChainID >= 0 && g.HitID != params.ChainID {
		return false
	}
	last := len(ctx.TargetedBy) - 1
	if g.HitShakeTime > 0 || (last >= 0 && ctx.TargetedBy[last].TargetRef == striker) {
		byStriker := g.StrikerSlot == striker.Slot && g.StrikerSerial == striker.Serial
		for _, id := range params.NoChainID {
			if id >= 0 && g.HitID == id && byStriker {
				return false
			}
		}
	}
	if !combat.HitFlagAllows(params.HitFlag, ctx.StateType, getter.rt.hitTmp) {
		return false
	}
	if params.HitFlag&combat.HitPlus != 0 && inGuardState(ctx.StateNo) {
		return false
	}
	return evaluator.HittableBy(ctx.HitBy, attr)
}

// beats reports that the attack of attacker, a HitDef the getter's defences let through, is not beaten by the
// attack of the getter's own (hittableByChar, v1.0.0, char.go:10706-10788): two equal ones both land, each in
// the turn of the one it hits; a throw or any attack that makes its fighter unhittable is drawn against another
// of the kind.
func (p *hitPhase) beats(attacker, getter hitGetter) bool {
	own := getter.rt
	reverses := own.reversalStood
	if own.hadHit(attacker.ref) || (reverses && own.hasReversed(attacker.ref)) {
		return true
	}
	if !reverses && (!own.standingAttack() || !own.hitActive || own.Context.StateType == 'L') {
		return true
	}
	if reverses {
		return !p.answers(getter, attacker)
	}
	mine, myType := hitPriority(attacker.rt.HitDef)
	theirs, theirType := hitPriority(own.HitDef)
	switch {
	case theirs != mine:
		return theirs < mine || !p.answers(getter, attacker)
	case theirType == "dodge" || myType == "dodge" || myType == "miss":
		return !p.answers(getter, attacker)
	case theirType == "hit" && own.hitParams().UnhittableTime[0] > 0 && hitOnce(attacker.rt.HitDef) && p.answers(getter, attacker):
		own.tradeLost = true
		return attacker.rt.tradeLost || p.draw(0, 1) == 1
	}
	return true
}

// trades reports that attacker, whose attack reaches getter, meets there one of the same priority, one of the two
// with a p1stateno: both land whichever is looked at first, and nobody enters a p1stateno (clsnTradeCheck, nightly
// 4aa65050, char.go:11778). In v1.0.0 the first that lands makes the other miss (char.go:10831). The pair is noted: the
// first hit changes what the second is decided from.
func (p *hitPhase) trades(attacker, getter hitGetter) bool {
	if attacker.rt.Context.Ikemen100Bugs {
		return false
	}
	if slices.Contains(p.traded, [2]evaluator.TargetRef{getter.ref, attacker.ref}) {
		return true
	}
	if getter.rt.Context.ReversalAttr != 0 || !getter.rt.standingAttack() || !getter.rt.hitActive {
		return false
	}
	mine, its := attacker.rt.hitParams(), getter.rt.hitParams()
	if mine.P1StateNo < 0 && its.P1StateNo < 0 {
		return false
	}
	// What makes its fighter unhittable, as a throw does, cannot be traded: beats draws it.
	if mine.UnhittableTime[0] > 0 || its.UnhittableTime[0] > 0 {
		return false
	}
	myPriority, myType := hitPriority(attacker.rt.HitDef)
	itsPriority, itsType := hitPriority(getter.rt.HitDef)
	if myPriority != itsPriority || myType != "hit" || itsType != "hit" {
		return false
	}
	if !p.canHit(getter, attacker) || !p.boxesTouch(getter, attacker) {
		return false
	}
	p.traded = append(p.traded, [2]evaluator.TargetRef{attacker.ref, getter.ref})
	return true
}

// answers reports that the attack of getter, its ReversalDef included, reaches attacker back (countercheck,
// v1.0.0, char.go:10723-10737): the juggle points and the side it affects are not looked at.
func (p *hitPhase) answers(getter, attacker hitGetter) bool {
	if attacker.rt.tradeLost && slices.Contains(getter.rt.Context.Targets, attacker.ref) {
		return false
	}
	if getter.rt.reversalStood {
		return !attacker.rt.hadHit(getter.ref) && reversible(getter.rt, attacker.rt) && p.attacksTouch(getter, attacker)
	}
	if getter.rt.HitDefHits == allSlots && getter.rt.Context.MoveReversedTime == 1 {
		return false // reversed in this tick, it has no hitflag left (char.go:13542)
	}
	return hittable(attacker, getter.ref, getter.rt.hitParams(), getter.rt.attackAttr()) && p.boxesTouch(getter, attacker)
}

// attackAttr is the attr the fighter's HitDef meets HitBy with: of its state type, not of its attr, for a MUGEN
// character (attrCheck, v1.0.0, char.go:10680-10697).
func (rt *FighterRuntime) attackAttr() int32 {
	if rt.Context.IkemenChar {
		return rt.Context.HitDefAttr
	}
	return evaluator.WithStateType(rt.Context.HitDefAttr, rt.Context.StateType)
}

// boxesTouch reports that the attacker's hit boxes touch the getter's hurt boxes.
// shortcut: p2clsncheck and p2clsnrequire are not read.
func (p *hitPhase) boxesTouch(attacker, getter hitGetter) bool {
	a, g := &attacker.rt.Context, &getter.rt.Context
	return hitdetect.BoxesOverlapIn(a.DrawnAt(a.Position), a.Facing, p.frame(attacker).Clsn1, spaceOf(a), g.DrawnAt(g.Position), g.Facing, p.frame(getter).Clsn2, spaceOf(g))
}

// draw is a Random between lo and hi from the match's seed.
func (p *hitPhase) draw(lo, hi int32) int32 {
	ctx := evaluator.Context{RandSeed: p.state.RandSeed}
	v := evaluator.RandomRange(&ctx, lo, hi)
	p.state.RandSeed = ctx.RandSeed
	return v
}

// refuses reports a hit that boxes and attributes let through but the getter's or the
// attacker's change of state does not (the start of hitResultCheck, char.go:11437-11461): the
// getter is on its way to another player's state, the attacker of a p1stateno was hit first
// or is on its way to one, unless the two attacks trade, or the getter was thrown this tick.
func (p *hitPhase) refuses(attacker, getter hitGetter, params *combat.HitDefParams, traded bool) bool {
	owner := attacker.rt.attackOwner()
	if getter.rt.changing && getter.rt.stateOwner(getter.ref.Slot) != owner {
		if !getter.rt.gotHitTick && getter.rt.acts {
			return true
		}
		if getter.rt.gotHitTick && params.P2StateNo >= 0 {
			return true
		}
	}
	att := attacker.rt
	if params.P1StateNo >= 0 && !traded {
		if att.gotHitTick || (att.changing && att.stateOwner(attacker.ref.Slot) != owner) {
			return true
		}
	}
	return getter.rt.gotHitTick && evaluator.IsThrow(getter.rt.Context.GetHit.Attr)
}

// attackOwner is the slot whose state gave the fighter's HitDef or ReversalDef (hitdef.statePN, v1.0.0, char.go:841).
func (rt *FighterRuntime) attackOwner() int {
	if rt.Context.ReversalAttr != 0 {
		return rt.Context.ReversalOwner
	}
	return rt.hitDefOwner
}

// stateOwner is the slot whose states the fighter of slot runs.
func (rt *FighterRuntime) stateOwner(slot int) int {
	if rt.Context.InOpponentStates {
		return rt.Context.StateOwner
	}
	return slot
}

// land lands the attacker's HitDef on the getter. In a trade a p1stateno is not entered, nor the p2stateno that goes
// with it (nightly 4aa65050, char.go:12105, 12731).
func (p *hitPhase) land(attacker, getter hitGetter, traded bool) error {
	rt := attacker.rt
	hit, guarded, params := strike(p.runtimes, attacker.ref.Slot, getter, rt.HitDef, &rt.Context, false, p.clock, p.sounds)
	if !hit.Hit {
		return nil
	}
	if traded && params.P1StateNo >= 0 {
		params.P1StateNo, params.P2StateNo = -1, -1
	}
	rt.spendHitDef(getter.ref)
	by := striker{slot: attacker.ref.Slot, rt: rt, serial: attacker.ref.Serial}
	if err := applyHitReaction(p.state, p.programs, p.runtimes, by, getter, params, hit, guarded); err != nil {
		return fmt.Errorf("engine: Tick: side %v: %w", match.SideOfSlot(attacker.ref.Slot), err)
	}
	p.score(&rt.Context, getter, params, guarded)
	if params.UnhittableTime[0] >= 0 {
		rt.Context.UnhittableTime = params.UnhittableTime[0]
	}
	return nil
}

// score gives the points of a hit, which a guard does not give: the first value to the side of who hits, the second to
// that of the player hit (v1.0.0, char.go:11456-11465).
func (p *hitPhase) score(attacker *evaluator.Context, getter hitGetter, params combat.HitDefParams, guarded bool) {
	if guarded {
		return
	}
	hit := &getter.rt.Context
	if !attacker.Asserted.Has("noscore") && params.Score[0] != 0 {
		statemachine.AddScore(&p.state.Score, attacker.Side, attacker.Asserted, params.Score[0])
		hit.GetHit.Score = params.Score[0]
	}
	if getter.isPlayerType() {
		statemachine.AddScore(&p.state.Score, hit.Side, hit.Asserted, params.Score[1])
	}
}

// hitDefHas reports that the fighter's HitDef has already hit ref (hitdefTargets,
// char.go:10167-10174).
func (rt *FighterRuntime) hitDefHas(ref evaluator.TargetRef) bool {
	if ref.Serial != 0 {
		return slices.Contains(rt.hitDefHelpers, ref)
	}
	return rt.HitDefHits&(1<<ref.Slot) != 0
}

// standingAttack reports a HitDef that was not spent, on the only one it hits or by a reversal, before this
// tick: at the end of the tick of its contact Ikemen GO makes its attr one that is none (updateStateType, v1.0.0,
// char.go:1018-1022, 12999-13003).
func (rt *FighterRuntime) standingAttack() bool {
	return rt.HitDef.Type != "" && rt.hitBefore != allSlots
}

// hadHit reports that the fighter's HitDef had hit ref before this tick: Ikemen GO notes the hits of a tick at
// its end (hitdefTargetsBuffer, v1.0.0, char.go:13005-13009).
func (rt *FighterRuntime) hadHit(ref evaluator.TargetRef) bool {
	if ref.Serial != 0 {
		return slices.Contains(rt.hitDefHelpers[:min(rt.helpersHitBefore, len(rt.hitDefHelpers))], ref)
	}
	return rt.hitBefore&(1<<ref.Slot) != 0
}

// spendHitDef notes that the fighter's HitDef has hit ref: a HitOnce one is spent for every
// char (char.go:11193-11195, 14363-14365).
func (rt *FighterRuntime) spendHitDef(ref evaluator.TargetRef) {
	switch {
	case hitOnce(rt.HitDef):
		rt.HitDefHits = allSlots
	case ref.Serial != 0:
		rt.hitDefHelpers = append(slices.Clip(rt.hitDefHelpers), ref)
	default:
		rt.HitDefHits |= 1 << ref.Slot
	}
}

// hitParams is the fighter's HitDef parsed, once for as long as it is armed.
func (rt *FighterRuntime) hitParams() *combat.HitDefParams {
	if rt.parsedHitDef == nil {
		params := parseHitDef(rt.HitDef, &rt.Context)
		rt.parsedHitDef = &params
	}
	return rt.parsedHitDef
}

// parseHitDef is hitDef's parameters as from, its fighter or its projectile's place, lands
// it, the unhittable time a throw gives by default included (char.go:1062-1078). What the HitDef leaves out and the
// version decides is filled with the one it kept when its controller ran (Context.HitDefIkemen), not the one from has now.
func parseHitDef(hitDef cns.Controller, from *evaluator.Context) combat.HitDefParams {
	params := combat.ParseHitDefAt(hitDef.Parameters, from.OriginScl())
	params.Attr, _ = evaluator.ParseAttr(hitDef.Parameters["attr"], true)
	params.IkemenStates = from.HitDefIkemen
	setGuardTimes(&params, from.Ikemen100Bugs)
	times := &params.UnhittableTime
	if times[0] != combat.Unwritten && times[1] != combat.Unwritten {
		return params
	}
	if evaluator.IsThrow(params.Attr) {
		*times = [2]int{params.PauseTime[0] + 1, params.PauseTime[0] + 1}
	}
	for i := range times {
		if times[i] == combat.Unwritten {
			times[i] = -1
		}
	}
	return params
}

// cancelsProjectile cancels a projectile whose hurt boxes the getter's hit boxes touch when its
// HitDef has the hitflag P, which its owner's ProjCancelTime reads; the HitDef's p1stateno is
// entered (char.go:14481-14495).
func (p *hitPhase) cancelsProjectile(getter hitGetter, owner *FighterRuntime, proj *Projectile, frame air.Frame) bool {
	rt := getter.rt
	if rt.HitDef.Type == "" || !rt.hitActive || !affectsSide(rt.HitDef, rt.HitDefSide, proj.Side) {
		return false
	}
	params := rt.hitParams()
	if params.HitFlag&combat.HitP == 0 {
		return false
	}
	ctx := &rt.Context
	if !hitdetect.BoxesOverlapIn(ctx.DrawnAt(ctx.Position), ctx.Facing, p.frame(getter).Clsn1, spaceOf(ctx), proj.Position, proj.Facing, frame.Clsn2, proj.space()) {
		return false
	}
	if params.P1StateNo >= 0 {
		pendStateChange(p.programs[getter.ref.Slot], ctx, params.P1StateNo)
		rt.changing = true
	}
	proj.Status = ProjectileCancelled
	owner.Context.ProjContact = evaluator.ProjContact{Kind: evaluator.ProjContactCancel, ID: proj.ID}
	return true
}

// projectileHits lands the projectiles, on each char in run order, those of each player in turn
// (hitDetectionProjectile, char.go:14377-14549).
func (p *hitPhase) projectileHits() error {
	for _, ref := range p.chars {
		getter := p.char(ref)
		for slot := range p.runtimes {
			if len(p.runtimes[slot].Projectiles) == 0 {
				continue
			}
			if err := p.projectilesOn(getter, slot); err != nil {
				return err
			}
		}
	}
	return nil
}

// projectilesOn lands the projectiles of the player of slot on the getter: of those with a
// projectile's attr (NP, SP, HP) one a tick.
func (p *hitPhase) projectilesOn(getter hitGetter, slot int) error {
	rt := &p.runtimes[slot]
	anims := p.programs[slot].animationTable()
	touchedByProjectile := false
	for i := range rt.Projectiles {
		proj := &rt.Projectiles[i]
		if proj.Hits <= 0 {
			continue
		}
		// A player's own projectile of its own teamside does not hit it (char.go:14402-14406).
		if getter.ref == (evaluator.TargetRef{Slot: slot}) && getter.rt.Context.Side == proj.Side {
			continue
		}
		if !affectsSide(proj.HitDef, proj.Side, getter.rt.Context.Side) {
			continue
		}
		frame := currentFrame(anims[proj.Anim], proj.AnimTime)
		if p.cancelsProjectile(getter, rt, proj, frame) {
			continue
		}
		from := &tickWork.projectile
		*from = rt.Context
		from.Position, from.Facing, from.LocalScl = proj.Position, proj.Facing, proj.LocalScl()
		from.AttackMuls, from.HitDefIkemen = proj.AttackMuls, proj.HitDefIkemen
		params := parseHitDef(proj.HitDef, from)
		ofProjectile := evaluator.IsProjectileAttr(params.Attr)
		if (touchedByProjectile && ofProjectile) || !p.projectileCanHit(getter, slot, proj, &params) {
			continue
		}
		if !hitBoxesTouch(proj.Position, proj.Facing, frame.Clsn1, proj.space(), &getter.rt.Context, p.frame(getter).Clsn2) {
			continue
		}
		touchedByProjectile = touchedByProjectile || ofProjectile
		if getter.rt.gotHitTick && evaluator.IsThrow(getter.rt.Context.GetHit.Attr) {
			continue
		}
		hit, guarded, params := strike(p.runtimes, slot, getter, proj.HitDef, from, true, p.clock, p.sounds)
		if !hit.Hit {
			continue
		}
		proj.contact = true
		proj.HitPause = projectileHitPause(params, guarded, rt.Context.MugenVersion)
		rt.Context.ProjContact = evaluator.ProjContact{Kind: evaluator.ProjContactHit, ID: proj.ID}
		if guarded {
			rt.Context.ProjContact.Kind = evaluator.ProjContactGuarded
		}
		by := striker{slot: slot, rt: rt, projectile: proj}
		if err := applyHitReaction(p.state, p.programs, p.runtimes, by, getter, params, hit, guarded); err != nil {
			return err
		}
		p.score(&rt.Context, getter, params, guarded)
	}
	return nil
}

// projectileCanHit is what a projectile must pass before its boxes are looked at
// (char.go:14497-14512): its owner's juggle points, asked of any fighter unless the owner is an
// Ikemen GO character, the getter not on its way to another state, its own pauses, and the
// getter's defences.
func (p *hitPhase) projectileCanHit(getter hitGetter, slot int, proj *Projectile, params *combat.HitDefParams) bool {
	owner := &p.runtimes[slot].Context
	left := jugglePoints(&getter.rt.Context, evaluator.TargetRef{Slot: slot}, airJuggle(owner))
	cost := params.AirJuggle
	if proj.juggleSpent {
		cost = 0
	}
	juggles := owner.Asserted.Has("nojugglecheck") || cost <= left || (owner.IkemenChar && getter.rt.hitTmp < 2)
	if !juggles {
		return false
	}
	if getter.rt.changing && (getter.rt.gotHitTick || getter.rt.acts) {
		return false
	}
	if (proj.HitPause > 0 && !proj.contact) || proj.missLeft > 0 {
		return false
	}
	// One of a fighter lying down hits nobody (char.go:11431-11434).
	if owner.StateType == 'L' {
		return false
	}
	return hittable(getter, evaluator.TargetRef{Slot: slot}, params, params.Attr)
}

// spendJuggle takes what a hit costs off the points its char has left on the getter, when the
// getter was falling before the hit or falls after it; a HitDef's cost is spent whatever is
// checked (char.go:12215-12228).
func spendJuggle(by striker, getter hitGetter, params *combat.HitDefParams) {
	ctx := &getter.rt.Context
	if !getter.rt.fellBefore && !ctx.GetHit.Fall {
		return
	}
	holder := &by.rt.Context
	cost := holder.Juggle
	if by.projectile != nil {
		cost = params.AirJuggle
		if by.projectile.juggleSpent {
			cost = 0
		}
	}
	last := len(ctx.TargetedBy) - 1
	if last >= 0 && !holder.Asserted.Has("nojugglecheck") {
		ctx.TargetedBy = slices.Clone(ctx.TargetedBy)
		ctx.TargetedBy[last].Juggle -= cost
	}
	if by.projectile == nil {
		holder.Juggle = 0
	}
}

// keepOnlyTarget lets every target of a HitOnce HitDef's fighter but the one it just hit go
// (targetDrop, char.go:8822-8835, 12133-12136).
func keepOnlyTarget(runtimes *[match.MaxPlayers]FighterRuntime, holder *evaluator.Context, self, kept evaluator.TargetRef) {
	for _, ref := range holder.Targets {
		rt := runtimeOf(runtimes, ref)
		if ref == kept || rt == nil {
			continue
		}
		if isTargetBound(&rt.Context) {
			rt.Context.GetHit.Bind = evaluator.TargetBind{}
		}
		forgetTargetedBy(&rt.Context, self)
	}
	if slices.Contains(holder.Targets, kept) {
		holder.Targets = []evaluator.TargetRef{kept}
		return
	}
	holder.Targets = nil
}

// hitTmp is Ikemen GO's hittmp for a char (char.go:12657-12661, 12950, 14339-14341): 0 when not
// hit, 1 when hit, 2 when hit and falling, -1 since a ReversalDef reversed it.
func hitTmp(rt *FighterRuntime) int {
	if rt.Context.MoveType != 'H' {
		if rt.reversed {
			return -1
		}
		return 0
	}
	if rt.Context.GetHit.Fall {
		return 2
	}
	return 1
}

// hitPriority is a HitDef's priority and trade type, 4 and Hit when it does
// not write them (char.go:755-756): "priority = 3, Miss".
func hitPriority(hitDef cns.Controller) (priority int, tradeType string) {
	priority, tradeType = 4, "hit"
	parts := evaluator.SplitList(hitDef.Parameters["priority"])
	if len(parts) > 0 {
		if n, err := strconv.Atoi(strings.TrimSpace(parts[0])); err == nil {
			priority = n
		}
	}
	if len(parts) > 1 {
		tradeType = strings.ToLower(strings.TrimSpace(parts[1]))
	}
	return priority, tradeType
}

// snapToAttacker notes how far the hit moves the fighter to leave it between mindist and maxdist of
// the attacker, or of its projectile, along the way the attacker faces; y on a hit, or on a guard in
// the air (char.go:11827-11905).
// shortcut: snap's fourth value, the time it holds the fighter, is not read.
func snapToAttacker(by striker, ctx *evaluator.Context, params *combat.HitDefParams, hit bool) {
	from := by.rt.Context.Position
	if by.projectile != nil {
		from = by.projectile.Position
	}
	ratio, x, y := by.scl()/ctx.Scl(), ctx.Position.X, -ctx.Position.Y
	dir := facingSign(by.knockbackFacing())
	snapX, snapY := math.NaN(), math.NaN()
	if near := from.X + dir*params.MinDist[0]; params.HasMinDist[0] && (x-near)*dir < 0 {
		snapX = near
	}
	if far := from.X + dir*params.MaxDist[0]; params.HasMaxDist[0] && (x/ratio-far)*dir > 0 {
		snapX = far
	}
	if hit || ctx.StateType == 'A' {
		if near := -from.Y + params.MinDist[1]; params.HasMinDist[1] && y/ratio < near {
			snapY = near
		}
		if far := -from.Y + params.MaxDist[1]; params.HasMaxDist[1] && y/ratio > far {
			snapY = far
		}
	}
	if !math.IsNaN(snapX) {
		ctx.GetHit.XOff = snapX*ratio - x
	}
	if !math.IsNaN(snapY) {
		ctx.GetHit.YOff = snapY*ratio - y
	}
}

// settleSnaps moves the fighters whose hit asked for it once everyone has acted, those that acted in
// their hit state (Char.update, char.go:12896-12912).
func settleSnaps(runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	forEachChar(runtimes, live, func(_ evaluator.TargetRef, rt *FighterRuntime) {
		ctx := &rt.Context
		g := &ctx.GetHit
		if (g.XOff == 0 && g.YOff == 0) || ctx.MoveType != 'H' || rt.heldByPause || rt.HitPause > 0 {
			return
		}
		ctx.Position = match.Position{X: ctx.Position.X + g.XOff, Y: ctx.Position.Y - g.YOff}.Float32()
		ctx.InterPos, ctx.HeldPos = ctx.Position, ctx.Position
		g.XOff, g.YOff = 0, 0
	})
}
