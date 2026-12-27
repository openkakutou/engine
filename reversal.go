package engine

import (
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/hitdetect"
	"github.com/openkakutou/engine/v2/match"
)

// reverse lands the reverser's ReversalDef on the attacker's HitDef when it
// reverses it and their attack boxes touch (v1.0.0, char.go:13519-13616): the attacker's HitDef is spent and its move counts
// as reversed (MoveReversed); the reverser gets its pausetime, spark and
// hitsound, enters p1stateno, and sends the attacker to p2stateno in its own
// states. The ReversalDef refuses this attacker from then on, whatever HitDef
// it runs next, and an attacker whose HitDef has already hit the reverser
// (hitdefTargets of both, char.go:13519-13520).
// shortcut: reversal against helpers and projectiles, and the HitDef
// priority rules, are not modelled.
func reverse(state *match.TeamState, frames *[match.MaxPlayers]air.Frame, programs *[match.MaxPlayers]FighterProgram, runtimes *[match.MaxPlayers]FighterRuntime, reverser, attacker int, cfg TickConfig, hitSounds *[match.MaxPlayers][]evaluator.SoundEvent) error {
	rt := &runtimes[reverser]
	att := &runtimes[attacker]
	rev := &rt.Context
	if rev.ReversalAttr == 0 || !hitDefReady(att) || rev.ReversedSlots&(1<<attacker) != 0 || att.HitDefHits&(1<<reverser) != 0 || !evaluator.ReversalMatches(rev.ReversalAttr, att.Context.HitDefAttr) {
		return nil
	}
	if !hitdetect.BoxesOverlapIn(boxPlace(rev), rev.Facing, frames[reverser].Clsn1, spaceOf(rev), boxPlace(&att.Context), att.Context.Facing, frames[attacker].Clsn1, spaceOf(&att.Context)) {
		return nil
	}
	hitDef := resolveHitDef(cns.Controller{Type: "ReversalDef", Parameters: rev.Reversal}, rev)
	params := combat.ParseHitDefAt(hitDef.Parameters, originLs(rev))
	rev.ReversedSlots |= 1 << attacker
	// The reverser gets the HitDef's getpower on its hit (char.go:14275); the
	// reversed attacker gets nothing (no hitgivepower is read there).
	params.Attr, _ = evaluator.ParseAttr(hitDef.Parameters["attr"], true)
	writtenDamage, _ := combat.Damages(combat.DamageParams{Damage: hitDef.Parameters["damage"]})
	rev.PendingHitPower += hitGetPower(rev, &params, writtenDamage)[0]
	att.HitDefHits = allSlots
	giveSprPriority(rev, params)
	att.Context.SprPriority = params.P2SprPriority
	att.Context.MoveReversedTime = 1
	// The reversal is a hit of the reverser's: MoveContact and MoveHit read 1.
	rev.MoveContactTime, rev.ContactGuarded = 1, false
	addTarget(rev, evaluator.TargetRef{Slot: attacker})
	noteTargetedBy(&att.Context, evaluator.TargetRef{Slot: reverser}, airJuggle(rev))
	if att.Context.MoveType != 'H' {
		att.reversed = true
	}
	// Both sides take the reverser's version: one tick less for a WinMUGEN
	// reverser (hpFix, char.go:14343, 14348).
	rt.HitPause = attackerHitPause(rev, params.PauseTime[0])
	att.HitPause = attackerHitPause(rev, params.PauseTime[1])
	rev.Events = append(rev.Events, hitSpark(rev, &att.Context, hitDef.Parameters, false))
	if snd, ok := hitSound(hitDef.Parameters["hitsound"], rev); ok {
		hitSounds[reverser] = append(hitSounds[reverser], snd)
	}
	// The turns are asked for the end of the next action (setFacing(p1facing),
	// char.go:12591-12592); a ReversalDef's hit result is -1, so its own p1facing
	// flips nothing (char.go:11650-11656) and p2facing reads the reverser's facing.
	att.Context.PendingFacing = 0
	switch params.P2Facing {
	case 1:
		att.Context.PendingFacing = pendingFacing(att.Context.Facing, rev.Facing.Opposite())
	case -1:
		att.Context.PendingFacing = pendingFacing(att.Context.Facing, rev.Facing)
	}
	givePalFX(hitDef, rev, &att.Context)
	shakeScreen(rev, rev, params.EnvShake)
	if params.P1StateNo >= 0 {
		// stateChange1: the number changes now, the state is entered at the
		// reverser's next tick (char.go:14490).
		pendStateChange(programs[reverser], rev, params.P1StateNo)
	}
	if params.P2StateNo >= 0 && programs[reverser].hasState(params.P2StateNo) {
		// stateChange1 as for a HitDef's p2stateno: the number and the rescaling
		// at the reversal, the state entered at the attacker's next tick, its
		// movetype H and no control (char.go:11597-11609).
		c := &att.Context
		c.InOpponentStates, c.StateOwner = true, reverser
		c.FollowStateOwner()
		pendGivenState(c, params.P2StateNo)
		c.MoveType = 'H'
	}
	// After the change of space (v1.0.0, char.go:10969-10976, then 13556).
	att.Context.GetHit = reversedGetHit(params, &att.Context, rev.Scl())
	att.Context.GetHit.StrikerSlot = reverser
	att.Context.GetHit.TeamSide = int(hitDefSide(hitDef, rev)) + 2
	state.Fighters[reverser] = rev.FighterState
	state.Fighters[attacker] = att.Context.FighterState
	return nil
}

// reversedGetHit is the get-hit variables of the attacker a ReversalDef of params reverses, its reverser's
// space of ratio reverserScl: those of a fighter that was never hit, but for the ReversalDef's attr, id and
// fall, and for what adds up from hit to hit: the damage, the hits and falls counted, the fall flag (v1.0.0,
// char.go:13571-13616; selectiveReset, 1138-1195).
// shortcut: forcenofall, which drops the fall flag, is not read, as for a HitDef.
func reversedGetHit(params combat.HitDefParams, attacker *evaluator.Context, reverserScl float64) evaluator.GetHit {
	old := &attacker.GetHit
	g := evaluator.GetHit{
		Active:          true,
		HitTime:         -1,
		Yaccel:          combat.DefaultYAccel(originLs(attacker)),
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
	g.Fall = old.Fall || falls
	if g.Fall {
		g.AnimType = params.FallAnimType
	}
	giveFall(&g, params, reverserScl, attacker.Scl())
	return g
}
