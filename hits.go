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
)

// hitGetter is a char in the hit detection: a player or a helper, with its runtime.
type hitGetter struct {
	ref evaluator.TargetRef
	rt  *FighterRuntime
}

// isPlayer reports a player: a helper takes no power and pushes nobody back.
func (g hitGetter) isPlayer() bool { return g.ref.Serial == 0 }

// hitPhase is the hit detection of one tick (collisionDetection, char.go:14917-14980): the
// match as the actions, the push and the projectiles' moves left it.
type hitPhase struct {
	state    *match.TeamState
	programs *[match.MaxPlayers]FighterProgram
	runtimes *[match.MaxPlayers]FighterRuntime
	frames   *[match.MaxPlayers]air.Frame
	clock    comboClock
	sounds   *[match.MaxPlayers][]evaluator.SoundEvent
	// chars are the players and helpers on the field, in run order; won the pairs {hits, is
	// hit} a trade between two attacks let land this tick (hitTradeWinners, char.go:
	// 11269-11312); attackers and candidates what hits and hitsOf work on.
	*hitLists
}

// comboClock is what a hit needs of the tick's configuration, not the whole of it: the
// pointers of a TickConfig kept in a hitPhase would send them to the heap at every tick.
type comboClock struct{ tick, window int }

// hitLists are the lists a hit phase works on: names, not pointers, which would send the match
// to the heap.
type hitLists struct {
	chars, attackers, candidates []evaluator.TargetRef
	won                          [][2]evaluator.TargetRef
}

// phaseLists are kept from one hit phase to the next so that a tick without a hit allocates
// nothing: the simulation runs on one thread.
var phaseLists hitLists

// gather lists the chars that acted in the tick and can hit, be hit or push: none on standby
// itself (char.go:14124, 14146, 14553), nor a helper that is gone.
func (p *hitPhase) gather(actors []actor) {
	p.chars, p.won = p.chars[:0], p.won[:0]
	for _, a := range actors {
		ref := evaluator.TargetRef{Slot: a.slot, Serial: a.serial}
		if rt := runtimeOf(p.runtimes, ref); rt != nil && !rt.Context.Standby {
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
		rt.hitTmp = hitTmp(rt)
		rt.fellBefore = rt.Context.GetHit.Fall
		rt.acts = !rt.heldByPause && rt.HitPause == 0
		rt.changing = rt.Context.StateEntryPending
		rt.hitActive = rt.Context.MoveType != 'I'
		rt.hitMoveType = rt.Context.MoveType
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

// hits lands the HitDefs, the chars that have one in the order of their ids
// (collisionDetection, char.go:14917-14970).
func (p *hitPhase) hits() error {
	p.attackers = p.attackers[:0]
	for _, ref := range p.chars {
		if hitDefReady(p.char(ref).rt) {
			p.attackers = append(p.attackers, ref)
		}
	}
	if len(p.attackers) > 1 {
		slices.SortStableFunc(p.attackers, func(a, b evaluator.TargetRef) int {
			return p.idOrder(p.char(a)) - p.idOrder(p.char(b))
		})
	}
	for _, ref := range p.attackers {
		if err := p.hitsOf(p.char(ref)); err != nil {
			return err
		}
	}
	return nil
}

// idOrder sorts chars as their ids do: the players, then the helpers as they were made.
func (p *hitPhase) idOrder(c hitGetter) int {
	if !c.isPlayer() {
		return match.MaxPlayers + findHelper(p.runtimes[c.ref.Slot].Helpers, c.ref.Serial).Born
	}
	before := 0
	for slot := range match.MaxPlayers {
		if evaluator.IDBefore(slot, c.ref.Slot) {
			before++
		}
	}
	return before
}

// hitsOf lands the HitDef of attacker on every char it reaches, the nearest first, a HitOnce
// one on the first only (hitDetectionPlayer, char.go:14122-14376).
func (p *hitPhase) hitsOf(attacker hitGetter) error {
	p.candidates = p.candidates[:0]
	for _, ref := range p.chars {
		if ref != attacker.ref && p.canHit(attacker, p.char(ref)) {
			p.candidates = append(p.candidates, ref)
		}
	}
	if len(p.candidates) > 1 {
		slices.SortStableFunc(p.candidates, func(a, b evaluator.TargetRef) int {
			return compareFloats(gapBetween(attacker, p.char(a)), gapBetween(attacker, p.char(b)))
		})
	}
	for _, ref := range p.candidates {
		getter := p.char(ref)
		if attacker.rt.HitDefHits == allSlots {
			break
		}
		lands, traded := p.trade(attacker, getter)
		if !lands || p.refuses(attacker, getter, attacker.rt.hitParams(), traded) {
			continue
		}
		if err := p.land(attacker, getter, traded); err != nil {
			return err
		}
	}
	return nil
}

// gapBetween is the distance along x between two chars, in the common space.
func gapBetween(a, b hitGetter) float64 {
	gap := match.ToCommon(a.rt.Context.Position.X, a.rt.Context.Scl()) - match.ToCommon(b.rt.Context.Position.X, b.rt.Context.Scl())
	return max(gap, -gap)
}

func compareFloats(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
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
	// A MUGEN character's attack meets HitBy with the state type of its fighter, not of its
	// attr (attrCheck, char.go:11120-11134).
	attr := rt.Context.HitDefAttr
	if !rt.Context.IkemenChar {
		attr = evaluator.WithStateType(attr, rt.Context.StateType)
	}
	return hittable(getter, attacker.ref, rt.hitParams(), attr)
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

// trade reports whether the attack lands on the getter, its boxes touching and no attack of
// the getter's that reaches it back beating it, and whether both land (clsnTradeCheck,
// char.go:11277-11313). Each pair is decided once a tick.
func (p *hitPhase) trade(attacker, getter hitGetter) (lands, traded bool) {
	mine, theirs := [2]evaluator.TargetRef{attacker.ref, getter.ref}, [2]evaluator.TargetRef{getter.ref, attacker.ref}
	won, lost := slices.Contains(p.won, mine), slices.Contains(p.won, theirs)
	if won || lost {
		return won, won && lost
	}
	if !p.boxesTouch(attacker, getter) {
		return false, false
	}
	if attacker.rt.Context.StateType == 'L' || getter.rt.Context.StateType == 'L' ||
		!p.canHit(getter, attacker) || !p.boxesTouch(getter, attacker) {
		return true, false
	}
	attackerHits, getterHits := p.resolveTrade(attacker.rt, getter.rt)
	if attackerHits {
		p.won = append(p.won, mine)
	}
	if getterHits {
		p.won = append(p.won, theirs)
	}
	return attackerHits, attackerHits && getterHits
}

// boxesTouch reports that the attacker's hit boxes touch the getter's hurt boxes.
// shortcut: p2clsncheck and p2clsnrequire are not read.
func (p *hitPhase) boxesTouch(attacker, getter hitGetter) bool {
	a, g := &attacker.rt.Context, &getter.rt.Context
	return hitdetect.BoxesOverlapIn(boxPlace(a), a.Facing, p.frame(attacker).Clsn1, spaceOf(a), boxPlace(g), g.Facing, p.frame(getter).Clsn2, spaceOf(g))
}

// boxPlace is where the boxes of a char stand: its position moved by its size.draw.offset, x
// toward its facing, and by what its Offset controller gave it this tick (offsetX, offsetY,
// char.go:10440-10446, 10943-10948).
func boxPlace(ctx *evaluator.Context) match.Position {
	x := ctx.Consts.Lookup("size.draw.offset.x").Float()*facingSign(ctx.Facing) + ctx.DrawOffset[0]
	y := ctx.Consts.Lookup("size.draw.offset.y").Float() + ctx.DrawOffset[1]
	if x == 0 && y == 0 {
		return ctx.Position
	}
	return match.Position{X: ctx.Position.X + x, Y: ctx.Position.Y - y}.Float32()
}

// resolveTrade says which of two HitDefs that reach each other lands (resolveHitTrade,
// char.go:11221-11262): the higher priority; at the same priority a Dodge lands nobody, a
// Miss loses to a Hit, two Misses land nobody; two Hits both land, unless one makes its
// attacker unhittable on contact, as a throw does: then one is drawn.
func (p *hitPhase) resolveTrade(a, b *FighterRuntime) (aHits, bHits bool) {
	aPriority, aType := hitPriority(a.HitDef)
	bPriority, bType := hitPriority(b.HitDef)
	if aPriority != bPriority {
		return aPriority > bPriority, bPriority > aPriority
	}
	if aType == "dodge" || bType == "dodge" {
		return false, false
	}
	if aType == "miss" || bType == "miss" {
		return bType == "miss" && aType != "miss", aType == "miss" && bType != "miss"
	}
	if a.hitParams().UnhittableTime[0] > 0 || b.hitParams().UnhittableTime[0] > 0 {
		wins := p.draw(0, 1) == 1
		return wins, !wins
	}
	return true, true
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
// or is on its way to one, or the getter was thrown this tick.
func (p *hitPhase) refuses(attacker, getter hitGetter, params *combat.HitDefParams, traded bool) bool {
	owner := attacker.rt.hitDefOwner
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

// stateOwner is the slot whose states the fighter of slot runs.
func (rt *FighterRuntime) stateOwner(slot int) int {
	if rt.Context.InOpponentStates {
		return rt.Context.StateOwner
	}
	return slot
}

// land lands the attacker's HitDef on the getter.
func (p *hitPhase) land(attacker, getter hitGetter, traded bool) error {
	rt := attacker.rt
	hit, guarded, params := strike(p.runtimes, attacker.ref.Slot, getter, rt.HitDef, &rt.Context, false, p.clock, p.sounds)
	if !hit.Hit {
		return nil
	}
	rt.spendHitDef(getter.ref)
	// In a trade the attacker was hit too, which cancels its p1stateno and the p2stateno
	// that goes with it (char.go:11596-11600, 12211-12214).
	if traded && params.P1StateNo >= 0 {
		params.P1StateNo, params.P2StateNo = -1, -1
	}
	by := striker{slot: attacker.ref.Slot, rt: rt, serial: attacker.ref.Serial}
	if err := applyHitReaction(p.state, p.programs, p.runtimes, by, getter, params, hit, guarded); err != nil {
		return fmt.Errorf("engine: Tick: side %v: %w", match.SideOfSlot(attacker.ref.Slot), err)
	}
	if params.UnhittableTime[0] >= 0 {
		rt.Context.UnhittableTime = params.UnhittableTime[0]
	}
	return nil
}

// hitDefHas reports that the fighter's HitDef has already hit ref (hitdefTargets,
// char.go:10167-10174).
func (rt *FighterRuntime) hitDefHas(ref evaluator.TargetRef) bool {
	if ref.Serial != 0 {
		return slices.Contains(rt.hitDefHelpers, ref)
	}
	return rt.HitDefHits&(1<<ref.Slot) != 0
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
// it, the unhittable time a throw gives by default included (char.go:1062-1078).
func parseHitDef(hitDef cns.Controller, from *evaluator.Context) combat.HitDefParams {
	params := combat.ParseHitDefAt(hitDef.Parameters, originLs(from))
	params.Attr, _ = evaluator.ParseAttr(hitDef.Parameters["attr"], true)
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
	if !hitdetect.BoxesOverlapIn(boxPlace(ctx), ctx.Facing, p.frame(getter).Clsn1, spaceOf(ctx), proj.Position, proj.Facing, frame.Clsn2, proj.space()) {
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
