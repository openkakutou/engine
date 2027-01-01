package engine

import (
	"slices"
	"strconv"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/hitdetect"
	"github.com/openkakutou/engine/v2/match"
)

// reversible is the ReversalDef's attrCheck of the attacker's HitDef (v1.0.0, char.go:10610-10664): the attacker
// can be hit, its HitDef is one a ReversalDef may take, and its attr and guardflag are among those asked for.
func reversible(reverser, attacker *FighterRuntime) bool {
	rev, att := &reverser.Context, &attacker.Context
	if att.UnhittableTime > 0 || !attacker.hitActive || !attacker.reversalStood && !attacker.standingAttack() {
		return false
	}
	attack := attacker.HitDef
	if attacker.reversalStood {
		attack = attacker.reversalDef()
	}
	if !evaluator.ReversalMatches(rev.ReversalAttr, att.HitDefAttr) || ignoresReversal(attack) {
		return false
	}
	guardFlag, unguardable := combat.ParseGuardFlag(attack.Parameters["guardflag"]), att.Asserted.Has("unguardable")
	if raw, ok := rev.Reversal["reversal.guardflag"]; ok && (combat.ParseGuardFlag(raw)&guardFlag == 0 || unguardable) {
		return false
	}
	if raw, ok := rev.Reversal["reversal.guardflag.not"]; ok && combat.ParseGuardFlag(raw)&guardFlag != 0 && !unguardable {
		return false
	}
	return true
}

// reversalDef is the fighter's ReversalDef as the controller of a hit.
func (rt *FighterRuntime) reversalDef() cns.Controller {
	return cns.Controller{Type: "ReversalDef", Parameters: rt.Context.Reversal}
}

// winsReversal reports that the ReversalDef of reverser is not beaten by one of attacker, that would reverse it in
// return: the first of the two looked at gives way (hittableByChar, v1.0.0, char.go:10740-10747).
func (p *hitPhase) winsReversal(reverser, attacker hitGetter) bool {
	if !attacker.rt.reversalStood || attacker.rt.hasReversed(reverser.ref) || !p.answers(attacker, reverser) {
		return true
	}
	attacker.rt.tradeLost = true
	return reverser.rt.tradeLost
}

// ignoresReversal is a HitDef's ignorereversaldef.
func ignoresReversal(hitDef cns.Controller) bool {
	n, err := strconv.ParseFloat(strings.TrimSpace(hitDef.Parameters["ignorereversaldef"]), 64)
	return err == nil && n > 0
}

// attacksTouch reports that the attack boxes of the two chars touch (a ReversalDef's p2clsncheck is 1).
func (p *hitPhase) attacksTouch(reverser, attacker hitGetter) bool {
	a, b := &reverser.rt.Context, &attacker.rt.Context
	return hitdetect.BoxesOverlapIn(a.DrawnAt(a.Position), a.Facing, p.frame(reverser).Clsn1, spaceOf(a), b.DrawnAt(b.Position), b.Facing, p.frame(attacker).Clsn1, spaceOf(b))
}

// hasReversed reports that the char's ReversalDef has already reversed ref.
func (rt *FighterRuntime) hasReversed(ref evaluator.TargetRef) bool {
	if ref.Serial != 0 {
		return slices.Contains(rt.Context.ReversedHelpers, ref)
	}
	return rt.Context.ReversedSlots&(1<<ref.Slot) != 0
}

// reverse lands the reverser's ReversalDef on the attacker's HitDef when it
// reverses it and their attack boxes touch (v1.0.0, char.go:13519-13616): the attacker's HitDef is spent and its move counts
// as reversed (MoveReversed); the reverser gets its pausetime, spark and
// hitsound, enters p1stateno, and sends the attacker to p2stateno in its own
// states. The ReversalDef refuses this attacker from then on, whatever HitDef
// it runs next, and an attacker whose HitDef has already hit the reverser
// (hitdefTargets of both, char.go:13519-13520).
// shortcut: reversal against projectiles is not modelled.
func (p *hitPhase) reverse(reverser, attacker hitGetter) {
	rt, att := reverser.rt, attacker.rt
	rev := &rt.Context
	source := rt.reversalDef()
	if rev.ReversalSpent || rt.hasReversed(attacker.ref) || att.hadHit(reverser.ref) || !reversible(rt, att) || !affectsSide(source, hitDefSide(source, rev), att.Context.Side) {
		return
	}
	if !p.winsReversal(reverser, attacker) || !p.attacksTouch(reverser, attacker) {
		return
	}
	r := reversalHit{p: p, reverser: reverser, attacker: attacker, att: att, rev: rev}
	r.hitDef = resolveHitDef(source, rev)
	r.params = combat.ParseHitDefAt(r.hitDef.Parameters, rev.OriginScl())
	r.params.Attr, _ = evaluator.ParseAttr(r.hitDef.Parameters["attr"], true)
	r.unhittable = reversalUnhittableTime(&r.params)
	if p.refuses(reverser, attacker, &r.params, false) {
		return
	}
	if !r.meetOverride() {
		return
	}
	r.markReversed()
	r.takeTarget()
	r.pauseAndSound()
	r.turnAndChangeStates()
	r.giveGetHit()
}

// reversalHit is what the parts of reverse share while one ReversalDef lands on one attacker.
type reversalHit struct {
	p          *hitPhase
	reverser   hitGetter
	attacker   hitGetter
	att        *FighterRuntime
	rev        *evaluator.Context
	hitDef     cns.Controller
	params     combat.HitDefParams
	unhittable [2]int
	override   evaluator.HitOverride
	caught     bool
}

// meetOverride meets the HitOverride the attacker may catch the reversal with, and tells whether the reversal
// goes on: one whose override it misses does not.
func (r *reversalHit) meetOverride() bool {
	override, _, caught := catchingOverride(r.att, r.params, r.rev, false)
	misses := caught && r.params.MissesOverride(false)
	noteOverridden(r.rev, r.att, caught && !misses)
	if misses {
		return false
	}
	if caught {
		override, _ = catchOverride(r.att, r.params, r.rev, false)
	}
	r.override, r.caught = override, caught
	return true
}

// markReversed counts the reversal on both fighters: the attacker is refused from now on, its move is reversed,
// and the reverser has a hit of its own.
func (r *reversalHit) markReversed() {
	rev, att, params, hitDef := r.rev, r.att, &r.params, r.hitDef
	if r.attacker.ref.Serial != 0 {
		rev.ReversedHelpers = append(slices.Clip(rev.ReversedHelpers), r.attacker.ref)
	} else {
		rev.ReversedSlots |= 1 << r.attacker.ref.Slot
	}
	// The reverser gets the HitDef's getpower on its hit (char.go:14275); the
	// reversed attacker gets nothing (no hitgivepower is read there).
	writtenDamage, _ := combat.Damages(combat.DamageParams{Damage: hitDef.Parameters["damage"]})
	power := hitGetPower(rev, params, writtenDamage)[0]
	rev.PendingHitPower += power
	rev.MoveHit.Power += power
	rev.NoteMoveHit(&att.Context)
	att.Context.NoteMoveHit(rev)
	att.HitDefHits, att.Context.ReversalSpent = allSlots, att.Context.ReversalAttr != 0
	// One of hitonce 1, the default of a throw, reverses one attacker (13517, 13641-13643).
	rev.ReversalSpent = rev.ReversalSpent || hitOnce(hitDef)
	giveSprPriority(rev, *params)
	att.Context.SprPriority = params.P2SprPriority
	att.Context.MoveReversedTime, att.Context.MoveContactTime = 1, 0
	// The reversal is a hit of the reverser's: MoveContact and MoveHit read 1.
	rev.MoveContactTime, rev.MoveReversedTime, rev.ContactGuarded = 1, 0, false
}

// takeTarget makes the attacker a target of the reverser, unless a HitOverride caught the reversal.
func (r *reversalHit) takeTarget() {
	rev, att := r.rev, r.att
	if !r.caught {
		if hitOnce(r.hitDef) {
			keepOnlyTarget(r.p.runtimes, rev, r.reverser.ref, r.attacker.ref)
		}
		addTarget(rev, r.attacker.ref)
		noteTargetedBy(&att.Context, r.reverser.ref, airJuggle(rev))
	}
	if att.Context.MoveType != 'H' {
		att.reversed = true
	}
}

// pauseAndSound freezes both fighters, and gives the reverser its spark and its hit sound.
func (r *reversalHit) pauseAndSound() {
	att, rev, params, hitDef, p := r.att, r.rev, &r.params, r.hitDef, r.p
	// Both sides take the reverser's version: one tick less for a WinMUGEN
	// reverser (hpFix, char.go:14343, 14348).
	if hitTypeFor(*params, att.Context.StateType) != 0 {
		r.reverser.rt.pauseOnContact(params.PauseTime[0])
		// Its hits count for its side, and for the attacker as hits received (hitResultCheck, v1.0.0, char.go:11447-11453).
		att.Context.ReceivedHits += params.NumHits
		addComboHits(p.state, p.runtimes, hitDefSide(hitDef, rev), params.NumHits)
	}
	if !att.gotHitTick {
		att.HitPause = attackerHitPause(rev, params.PauseTime[1])
	}
	rev.Events = append(rev.Events, reversalSpark(rev, att, hitDef.Parameters))
	if snd, ok := hitSound(hitDef, false, rev, r.attacker.ref); ok {
		p.sounds[r.reverser.ref.Slot] = append(p.sounds[r.reverser.ref.Slot], snd)
	}
}

// turnAndChangeStates turns the fighters the reversal asks to turn, and changes the states it gives.
func (r *reversalHit) turnAndChangeStates() {
	att, rev, params := r.att, r.rev, &r.params
	programs := r.p.programs
	reverserSlot := r.reverser.ref.Slot
	// The turns are asked for the end of the next action (setFacing(p1facing),
	// char.go:12037-12038); a ReversalDef's hit result is -1, so its own p1facing
	// flips nothing (char.go:11639-11651) and p2facing reads the reverser's facing.
	att.Context.PendingFacing = 0
	switch params.P2Facing {
	case 1:
		att.Context.PendingFacing = pendingFacing(att.Context.Facing, rev.Facing.Opposite())
	case -1:
		att.Context.PendingFacing = pendingFacing(att.Context.Facing, rev.Facing)
	}
	givePalFX(r.hitDef, rev, &att.Context)
	shakeScreen(rev, rev, params.EnvShake)
	if !r.caught && params.P1StateNo >= 0 {
		// stateChange1: the number changes now, the state is entered at the
		// reverser's next tick (char.go:14490).
		pendStateChange(programs[reverserSlot], rev, params.P1StateNo)
		r.reverser.rt.changing = true
	}
	if !r.caught && params.P2StateNo >= 0 && programs[reverserSlot].hasState(params.P2StateNo) {
		// stateChange1 as for a HitDef's p2stateno: the number and the rescaling
		// at the reversal, the state entered at the attacker's next tick, its
		// movetype H and no control (char.go:11597-11609).
		c := &att.Context
		takeStatesOf(c, programs[reverserSlot], reverserSlot)
		c.FollowStateOwner()
		pendGivenState(c, params.P2StateNo)
		c.ChangeMoveType('H')
		att.changing = true
	}
	if r.caught {
		enterNoneOverrideState(r.attacker, programs[r.attacker.ref.Slot], r.override)
	}
}

// giveGetHit gives the attacker the get-hit variables of the reversal, scores it, and makes the fighters unhittable for a while.
func (r *reversalHit) giveGetHit() {
	att, rev := r.att, r.rev
	// After the change of space (v1.0.0, char.go:10969-10976, then 13556).
	att.Context.GetHit = reversedGetHit(r.params, &att.Context, rev.Scl())
	att.Context.GetHit.HasStriker = true
	att.Context.GetHit.StrikerSlot, att.Context.GetHit.StrikerSerial = r.reverser.ref.Slot, r.reverser.ref.Serial
	att.Context.GetHit.TeamSide = int(hitDefSide(r.hitDef, rev)) + 2
	r.p.score(rev, r.attacker, r.params, false)
	// The reversed fighter cannot be hit for a while, nor the reverser when unhittabletime says so
	// (v1.0.0, char.go:13549-13551, 13645-13647).
	if r.unhittable[1] >= 0 {
		att.Context.UnhittableTime = r.unhittable[1]
	}
	if r.unhittable[0] >= 0 {
		rev.UnhittableTime = r.unhittable[0]
	}
}

// reversalUnhittableTime is the unhittabletime of a ReversalDef: by default the reversed fighter's is pausetime
// + 1, and the reverser has one only with the attr of a throw (v1.0.0, char.go:966-981).
func reversalUnhittableTime(params *combat.HitDefParams) [2]int {
	times := params.UnhittableTime
	if times[0] != combat.Unwritten && times[1] != combat.Unwritten {
		return times
	}
	times[1] = params.PauseTime[0] + 1
	if evaluator.IsThrow(params.Attr) {
		times[0] = params.PauseTime[0] + 1
	}
	if times[0] == combat.Unwritten {
		times[0] = -1
	}
	return times
}

// reversedGetHit is the get-hit variables of the attacker a ReversalDef of params reverses, its reverser's
// space of ratio reverserScl: those of a fighter that was never hit, but for the ReversalDef's attr, id and
// fall, and for what adds up from hit to hit: the damage, the hits and falls counted, the fall flag (v1.0.0,
// char.go:13571-13616; selectiveReset, 1138-1195).
func reversedGetHit(params combat.HitDefParams, attacker *evaluator.Context, reverserScl float64) evaluator.GetHit {
	old := &attacker.GetHit
	g := evaluator.GetHit{
		Active:          true,
		HitTime:         -1,
		Yaccel:          combat.DefaultYAccel(attacker.OriginScl()),
		Attr:            params.Attr,
		HitID:           params.HitID,
		Damage:          old.Damage,
		HitCount:        old.HitCount,
		FallCount:       old.FallCount,
		XOff:            old.XOff,
		YOff:            old.YOff,
		Bind:            old.Bind,
		DownRecover:     params.DownRecover,
		DownRecoverTime: params.DownRecoverTime,
	}
	if g.DownRecoverTime < 0 {
		g.DownRecoverTime = attacker.Consts.Lookup("data.liedown.time").Int()
	}
	falls := params.GroundFall
	if attacker.StateType == 'A' {
		falls = params.AirFall
	}
	g.Fall = (old.Fall || falls) && !params.ForceNoFall
	if g.Fall {
		g.AnimType = params.FallAnimType
	}
	giveFall(&g, params, reverserScl, attacker.Scl())
	return g
}

// reversalSpark is the spark of a ReversalDef, whose roles are the other way round (hitspark(getter, c), v1.0.0,
// char.go:11468-11515, 11540-11542): it is on the edge of the reverser that faces the attacker, sparkxy towards the
// attacker's back, at the height of the attacker, the y of its own HitDef's sparkxy added. It is placed on the attacker.
func reversalSpark(rev *evaluator.Context, attacker *FighterRuntime, params map[string]string) evaluator.ControllerEvent {
	att := &attacker.Context
	spark := hitSpark(rev, att, params, false, false)
	own, its := sparkXY(params, rev), sparkXY(attacker.HitDef.Parameters, att)
	front, back := rev.Body.Widths(rev.Consts, rev.Scl())
	edge := -back
	if rev.Facing != att.Facing {
		edge = front
	}
	x := rev.Position.X + edge*facingSign(rev.Facing) - own[0]*facingSign(att.Facing)
	y := match.FromCommon(match.ToCommon(att.Position.Y, att.Scl()), rev.Scl()) - own[1] - its[1]
	spark.Params[1].Values, spark.Params[2].Values = []float64{x}, []float64{y}
	at := match.Position{X: match.Rescale(att.Position.X, att.Scl(), rev.Scl()), Y: match.Rescale(att.Position.Y, att.Scl(), rev.Scl())}
	noteSpark(rev, spark, at, att.Facing)
	return placeSpark(spark, att, rev.Scl())
}
