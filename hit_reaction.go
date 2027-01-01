package engine

import (
	"math"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/statemachine"
)

// striker is who lands a hit, Ikemen GO's hitting char (hitResultCheck's c,
// char.go:11414): the player or the helper whose HitDef hit, or the owner
// of the projectile that hit.
type striker struct {
	slot int
	rt   *FighterRuntime
	// projectile is the projectile that hit, nil for a HitDef.
	projectile *Projectile
	// serial is the helper's, 0 for the player.
	serial int
}

// ref names the char that hit.
func (s striker) ref() evaluator.TargetRef {
	return evaluator.TargetRef{Slot: s.slot, Serial: s.serial}
}

// airJuggle is the juggle points a char has to spend on a target (data.airjuggle).
func airJuggle(ctx *evaluator.Context) int { return ctx.Consts.Lookup("data.airjuggle").Int() }

// scl is the localscl the HitDef's numbers are written in: the striker's, or the
// one a projectile was thrown with.
func (s striker) scl() float64 {
	if s.projectile != nil {
		return s.projectile.LocalScl()
	}
	return s.rt.Context.Scl()
}

// attackerHitPause is the hit pause a player gets on its hit, a tick of which
// is gone when the tick of the hit ends (countDownHitPauses): pausetime plus 1
// for an Ikemen GO character or one of Mugen 1.x (hpFix), pausetime itself for
// the others, where "attacker hitpauses were off by 1 frame in WinMugen", 1 at
// least (char.go:14262-14266, 14348, 14360).
func attackerHitPause(attacker *evaluator.Context, pause int) int {
	if attacker.IkemenChar || attacker.MugenVersion[0] == 1 {
		pause++
	}
	return max(pause, 1)
}

// pauseOnContact gives the fighter the hit pause of its attack that touched, or that was reversed, unless a hit has
// landed on it before in the tick, a HitOverride with keepstate included (v1.0.0, char.go:13620-13637).
func (rt *FighterRuntime) pauseOnContact(pause int) {
	if !rt.gotHitTick {
		rt.HitPause = attackerHitPause(&rt.Context, pause)
	}
}

// hitSide is the teamside of the HitDef that hit: the projectile's or the
// fighter's.
func (s striker) hitSide() match.Side {
	if s.projectile != nil {
		return s.projectile.Side
	}
	return s.rt.hitDefSide()
}

// shakeScreen reports the envshake of a HitDef or ReversalDef that landed as a HitEnvShake event
// of the player, its amplitude in the common space (v1.0.0, char.go:11677-11690). Ikemen GO sets it
// after the tick's shake is worked out (system.go:2872, 2888): it moves the screen from the next tick on,
// where an EnvShake controller's does in its own.
func shakeScreen(player, striker *evaluator.Context, shake combat.EnvShake) {
	if shake.Time <= 0 {
		return
	}
	ampl := math.Trunc(match.ToCommon(float64(shake.Ampl), striker.Scl()))
	value := func(name string, v float64) evaluator.EventParam {
		return evaluator.EventParam{Name: name, Values: []float64{v}}
	}
	event := evaluator.ControllerEvent{Type: "HitEnvShake", Params: []evaluator.EventParam{
		value("time", float64(shake.Time)), value("freq", shake.Freq), value("ampl", ampl),
		value("mul", shake.Mul), value("dir", shake.Dir), value("decay", 1),
	}}
	if shake.HasPhase {
		event.Params = append(event.Params, value("phase", shake.Phase))
	}
	player.Events = append(player.Events, event)
}

// giveSprPriority gives the fighter whose HitDef or ReversalDef landed its p1sprpriority, when
// written (char.go:11637-11639).
func giveSprPriority(ctx *evaluator.Context, params combat.HitDefParams) {
	if params.P1SprPriority != nil {
		ctx.SprPriority = *params.P1SprPriority
	}
}

// hitDef is the HitDef that hit, its numbers resolved.
func (s striker) hitDef() cns.Controller {
	if s.projectile != nil {
		return s.projectile.HitDef
	}
	return s.rt.armedHitDef()
}

// givePalFX puts the palfx of a HitDef or ReversalDef on the fighter it hit (char.go:12230-12233).
func givePalFX(hitDef cns.Controller, striker, hit *evaluator.Context) {
	if pf, ok := statemachine.HitPalFX(hitDef, striker); ok {
		hit.PalFX = pf
	}
}

// knockbackFacing is the direction the defender is knocked toward (byf,
// char.go:11644-11651, 12168-12176): the projectile's facing, else the
// striker's own once p1facing has turned it.
func (s striker) knockbackFacing() match.Facing {
	if s.projectile != nil {
		return s.projectile.Facing
	}
	// A turn the fighter asked for in this tick counts (c.p1facing, char.go:12171).
	switch s.rt.Context.PendingFacing {
	case 1:
		return match.FacingRight
	case -1:
		return match.FacingLeft
	}
	return s.rt.Context.Facing
}

// hitReaction is what the parts of applyHitReaction share while one landed hit is applied to both fighters.
// params is the HitDef as the parts leave it (the guard times, the juggle spent): the get-hit variables it gives
// at the end are those.
type hitReaction struct {
	state    *match.TeamState
	programs *[match.MaxPlayers]FighterProgram
	runtimes *[match.MaxPlayers]FighterRuntime
	by       striker
	getter   hitGetter
	params   combat.HitDefParams
	hit      combat.HitResult
	guarded  bool

	attackerCtx *evaluator.Context
	ctx         *evaluator.Context
	defender    FighterProgram
	// facingAtHit is the attacker's facing as the hit lands, facingWhenHit the defender's.
	facingAtHit, facingWhenHit match.Facing
	// override is the HitOverride the hit met, caught telling that one caught it.
	override evaluator.HitOverride
	caught   bool
	// alreadySent is a defender that an earlier hit of the tick sent into a state; sentIntoState one this hit
	// sends into the state p2stateno, of the attacker's states or its own (p2StateSlot).
	alreadySent, sentIntoState bool
	// hitCount is the hits the defender has taken in the combo, this one counted.
	hitCount int
}

// applyHitReaction applies a landed hit's HitDef to both fighters on the
// tick it lands (a no-op for a miss): the striker is frozen for
// pausetime[0] ticks; the defender records its get-hit variables, shakes for
// pausetime[1] ticks without freezing, and takes the get-hit state matching
// its current StateDef type (first letter, case-insensitive; omitted = S) --
// S 5000, C 5010, A 5020 -- which it enters on its next tick (pendState). A
// projectile's owner gets neither the contact, the pause, the hit count nor
// p1facing: they are the projectile's (char.go:14525-14535), p1stateno is still
// the owner's. A defender whose stance is L/U, or whose character has no such
// state, keeps its current state (the variables still apply), no error. It
// returns the error of a HitOverride state the defender's state entry could
// not evaluate. See .vibe/decisions/018 and 039.
func applyHitReaction(state *match.TeamState, programs *[match.MaxPlayers]FighterProgram, runtimes *[match.MaxPlayers]FighterRuntime, by striker, getter hitGetter, params combat.HitDefParams, hit combat.HitResult, guarded bool) error {
	if !hit.Hit {
		return nil
	}
	r := hitReaction{state: state, programs: programs, runtimes: runtimes, by: by, getter: getter, params: params, hit: hit, guarded: guarded}
	r.attackerCtx, r.ctx, r.defender = &by.rt.Context, &getter.rt.Context, programs[getter.ref.Slot]
	r.noteContact()
	r.catchHit()
	r.takeTarget()
	r.shakeAndPriority()
	r.countCombo()
	r.markSent()
	r.countHits()
	defer r.giveGetHit()
	if guarded && hit.TypeNone {
		return r.guardOfTypeNone()
	}
	if guarded {
		return r.guard()
	}
	r.pauseAndTurn()
	if hit.TypeNone {
		r.hitOfTypeNone()
		return nil
	}
	// One an earlier hit of the tick sent into a custom state takes the damage of the
	// next ones and nothing else of them (ghvset, char.go:11617, 13147).
	if r.alreadySent {
		return nil
	}
	r.setGetHit()
	return r.enterGetHit()
}

// noteContact counts the hit on the attacker: the contact, the hit or guard count.
func (r *hitReaction) noteContact() {
	attackerCtx, params := r.attackerCtx, &r.params
	if r.by.projectile != nil {
		return
	}
	// The contact counter starts at 1 on the tick of the hit (Ikemen GO
	// char.go:14270-14271, 13125-13126).
	// A guarded hit of type none (result -2) gives no contact and no guard count
	// (char.go:14261, 14353).
	guardedNone := r.guarded && r.hit.TypeNone
	if !guardedNone {
		attackerCtx.MoveContactTime, attackerCtx.MoveReversedTime = 1, 0
		attackerCtx.ContactGuarded = r.guarded
	}
	// A hit adds its numhits to the attacker's hit count, a guard to its guard
	// count, a hit also 1 to the unique count (char.go:13125-13130, 14353).
	if guardedNone {
		// nothing more
	} else if r.guarded {
		attackerCtx.GuardCount += params.NumHits
	} else {
		attackerCtx.HitCount += params.NumHits
		attackerCtx.UniqHitCount++
	}
}

// catchHit frees a defender bound by the striker, and meets the HitOverride the hit may be caught by.
func (r *hitReaction) catchHit() {
	by, ctx := r.by, r.ctx
	r.facingAtHit = r.attackerCtx.Facing
	// A hit of its binder frees a bound fighter, another's leaves it bound (char.go:11670-11672).
	if !r.hit.TypeNone && ctx.GetHit.Bind.IsBy(by.slot, by.serial) {
		ctx.GetHit.Bind = evaluator.TargetBind{}
	}
	// The HitOverride a hit meets, caught (a slot, or one an earlier hit of the
	// tick met) or not, guarded or not.
	r.override, r.caught = catchOverride(r.getter.rt, r.params, r.attackerCtx, by.projectile != nil)
	if by.projectile == nil {
		r.attackerCtx.NoteMoveHit(ctx)
	}
}

// takeTarget makes the defender a target of the striker, unless a HitOverride caught the hit.
func (r *hitReaction) takeTarget() {
	by, attackerCtx := r.by, r.attackerCtx
	// The one hit becomes a target of the char or of the projectile's owner, unless a
	// HitOverride caught it (char.go:12133-12161).
	if r.caught {
		return
	}
	if by.projectile == nil && by.rt.hitOnce() {
		keepOnlyTarget(r.runtimes, attackerCtx, by.ref(), r.getter.ref)
	}
	addTarget(attackerCtx, r.getter.ref)
	noteTargetedBy(r.ctx, by.ref(), airJuggle(attackerCtx))
}

// shakeAndPriority shakes the screen and gives the sprite priorities, unless an earlier hit sent the defender.
func (r *hitReaction) shakeAndPriority() {
	by, ctx, params := r.by, r.ctx, &r.params
	// One an earlier hit of the tick sent into a state takes nothing of this one but its damage
	// (ghvset, v1.0.0, char.go:10993, 11606-11609). A guarded hit does not shake the screen (char.go:11637-11690).
	r.alreadySent = r.getter.rt.sentByAHit()
	if !r.caught && !r.guarded && !r.alreadySent {
		shakeScreen(&r.runtimes[by.slot].Context, r.attackerCtx, params.EnvShake)
	}
	if !r.alreadySent {
		if by.projectile == nil {
			giveSprPriority(r.attackerCtx, *params)
		}
		ctx.SprPriority = params.P2SprPriority
		// Every hit that sets the get-hit variables forgets the turn an earlier one
		// asked, a guard and a caught hit too (getter.p1facing = 0, char.go:12168).
		ctx.PendingFacing = 0
	}
}

// countCombo adds the hit to the defender's received hits and to the combo count.
func (r *hitReaction) countCombo() {
	// The hit adds its numhits to the defender's received hits and to the
	// combo count of the HitDef's teamside (addComboHits(hd.teamside, hd.numhits), char.go:11454), unless a
	// HitOverride caught it or its type is none for the defender's stance.
	if !r.guarded && !r.caught && !r.hit.TypeNone {
		r.ctx.ReceivedHits += r.params.NumHits
		addComboHits(r.state, r.runtimes, r.by.hitSide(), r.params.NumHits)
	}
}

// p2StateSlot is the slot whose states p2stateno puts the defender in: the attacker's, or its own with p2getp1state 0
// (char.go:10973-10976).
func (r *hitReaction) p2StateSlot() int {
	if r.params.GetsStatesOfAttacker() {
		return r.by.statesSlot()
	}
	return r.getter.ref.Slot
}

// markSent tells whether p2stateno sends the defender into a state, and whether the hit is a counter hit.
func (r *hitReaction) markSent() {
	// p2stateno sends the defender into the state of that number, the attacker's or its own,
	// instead of its get-hit state.
	r.sentIntoState = !r.caught && r.params.P2StateNo >= 0 && !r.alreadySent
	if r.sentIntoState && !r.guarded {
		r.getter.rt.hitMoveType = 'H'
	}
	// A hit or projectile that lands on a fighter in the middle of its own attack is a
	// counter hit, its move type being the one it has once it has acted, H once a hit sent it
	// into a custom state (v1.0.0, char.go:10979, 11444-11446); a guarded one, or one of type
	// none, leaves the flag as it was.
	if !r.guarded && !r.hit.TypeNone {
		r.attackerCtx.CounterHit = r.getter.rt.hitMoveType == 'A'
	}
}

// countHits counts the hits the defender takes in the combo.
func (r *hitReaction) countHits() {
	ctx := r.ctx
	// The defender's hits taken in the combo, counted while it stays hit and not on a
	// guard, and the damage of this one (ghv.hitcount, ghv.damage, char.go:11464, 11813-11817).
	r.hitCount = ctx.GetHit.HitCount
	inCombo := (ctx.MoveType == 'H' || r.getter.rt.gotHitTick) && !ctx.GetHit.Guarded
	if !r.guarded && !inCombo {
		r.hitCount = 0
	}
	if !r.guarded {
		r.hitCount++
	}
}

// giveGetHit gives the defender the variables of the hit when the reaction ends, whichever way it ends.
func (r *hitReaction) giveGetHit() {
	ctx, by, hit, params := r.ctx, r.by, r.hit, &r.params
	if r.alreadySent {
		// Of a later hit it keeps the damage alone (ghvset, v1.0.0, char.go:10993-11068, 11346).
		if !hit.TypeNone {
			ctx.GetHit.Damage = ctx.PendingHitDamage
		}
		return
	}
	ctx.GetHit.TeamSide = int(by.hitSide()) + 2
	ctx.GetHit.HasStriker, ctx.GetHit.StrikerSlot, ctx.GetHit.StrikerSerial = true, by.slot, by.serial
	ctx.GetHit.ByProjectile = by.projectile != nil
	if hit.TypeNone {
		// A hit of type none writes only the variables set by default
		// (char.go:11621-11641): no hit count, attr or damage.
		ctx.GetHit.HitID = params.HitID
		ctx.GetHit.GroundType, ctx.GetHit.AirType = params.GroundType, params.AirType
		ctx.GetHit.Type = hitTypeFor(*params, ctx.StateType)
		return
	}
	ctx.GetHit.HitCount = r.hitCount
	ctx.GetHit.Damage = ctx.PendingHitDamage
	ctx.GetHit.Attr = params.Attr
}

// guardOfTypeNone applies a guarded hit of type none.
func (r *hitReaction) guardOfTypeNone() error {
	// Guarded, type none (result -2): the attacker's guard pause and the target
	// stay (char.go:14359-14361, 12159), the guard itself does not.
	if r.by.projectile == nil {
		r.by.rt.pauseOnContact(r.params.GuardPauseTime[0])
	}
	if r.caught {
		enterNoneOverrideState(r.getter, r.defender, r.override)
	}
	return nil
}

// guard applies a guarded hit.
func (r *hitReaction) guard() error {
	by, getter, ctx, attackerCtx := r.by, r.getter, r.ctx, r.attackerCtx
	if by.projectile == nil {
		by.rt.pauseOnContact(r.params.GuardPauseTime[0])
	}
	hitBefore := getter.rt.gotHitTick
	if !hitBefore {
		getter.rt.changing = false
	}
	getter.rt.noteHitTick()
	target := guardReaction(ctx, r.params, by.knockbackFacing(), guardKills(ctx), by.scl(), ctx.Scl())
	snapToAttacker(by, ctx, &r.params, false)
	holdsPauseMoveTime(r.state, getter.rt)
	// A HitOverride forcing the guard still catches the hit: keepstate
	// leaves the fighter as it is (char.go:13134), a stateno replaces the
	// guard state (char.go:13205-13212).
	if r.caught && r.override.KeepState {
		keepState(ctx, hitBefore)
		return nil
	}
	if by.projectile == nil && !r.caught && getter.isPlayerType() {
		setCornerPush(attackerCtx, ctx, r.params, true, r.facingAtHit)
	}
	hitMoveType(ctx, hitBefore)
	if r.caught && r.override.StateNo >= 0 {
		leaveCustomState(ctx)
		enterOverrideState(ctx, r.defender, r.override.StateNo, target)
		return nil
	}
	leaveCustomState(ctx)
	warnIfMissing(ctx, r.defender, target)
	pendState(ctx, target)
	return nil
}

// pauseAndTurn freezes the striker and turns the fighters the hit asks to turn.
func (r *hitReaction) pauseAndTurn() {
	by, ctx, attackerCtx, params := r.by, r.ctx, r.attackerCtx, &r.params
	// A hit of type none stops nobody (the attacker's hit pause needs a type that is
	// not none, char.go:14346-14347) and makes the defender no hit fighter.
	if by.projectile == nil && !r.hit.TypeNone {
		by.rt.pauseOnContact(params.PauseTime[0])
	}

	r.facingWhenHit = ctx.Facing
	// p1facing and p2facing turn the fighters at the end of their next action
	// (setFacing(p1facing) after posUpdate, char.go:12037-12038), from the
	// attacker's facing as its own p1facing -1 flips it (byf, char.go:11639-11651,
	// 12194-12209); a hit a HitOverride caught turns nobody and gives no p1stateno
	// (char.go:12187-12190).
	if !r.caught && !r.alreadySent {
		byf := attackerCtx.Facing
		if by.projectile != nil {
			byf = by.projectile.Facing
		} else if params.P1Facing < 0 {
			byf = byf.Opposite()
			attackerCtx.PendingFacing = pendingFacing(attackerCtx.Facing, byf)
		}
		switch params.P2Facing {
		case 1:
			ctx.PendingFacing = pendingFacing(ctx.Facing, byf.Opposite())
		case -1:
			ctx.PendingFacing = pendingFacing(ctx.Facing, byf)
		}
		if params.P1StateNo >= 0 {
			pendP1State(r.programs, attackerCtx, by.statesSlot(), by.slot, params.P1StateNo)
			by.rt.changing = true
		}
		givePalFX(by.hitDef(), attackerCtx, ctx)
	}
}

// hitOfTypeNone applies a hit of type none, which makes the defender no hit fighter.
func (r *hitReaction) hitOfTypeNone() {
	if r.caught {
		enterNoneOverrideState(r.getter, r.defender, r.override)
		return
	}
	spendJuggle(r.by, r.getter, &r.params)
	if r.sentIntoState {
		enterNoneHit(r.programs, r.p2StateSlot(), r.getter, r.params.P2StateNo)
	}
}

// setGetHit gives the defender the get-hit variables of the hit and knocks it out when it is its last one.
func (r *hitReaction) setGetHit() {
	by, ctx, params := r.by, r.ctx, &r.params
	// The change of space of a p2stateno comes first, so what the hit gives is in
	// the lengths of the states it enters, the attacker's or the defender's own (stateChange1, v1.0.0, char.go:10969-10976, before
	// scaleratio, 11053).
	if r.sentIntoState {
		enterStatesOf(ctx, r.programs, r.p2StateSlot(), r.getter.ref.Slot)
	}
	ctx.GetHit = getHitFor(*params, ctx, !r.attackerCtx.IkemenChar, by.knockbackFacing(), by.scl(), ctx.Scl())
	swapHitTypesFromBehind(&ctx.GetHit, r.facingWhenHit, by.knockbackFacing())
	snapToAttacker(by, ctx, params, true)
	// shortcut: the KO is decided by the hit that sets the get-hit variables,
	// not by an earlier hit of the tick.
	if ctx.PendingHitDamage >= ctx.Health {
		knockOut(ctx, &ctx.GetHit, params.FallAnimType)
	}
	if params.UnhittableTime[1] >= 0 {
		ctx.UnhittableTime = params.UnhittableTime[1]
	}
	if !r.caught {
		spendJuggle(by, r.getter, params)
	}
	holdsPauseMoveTime(r.state, r.getter.rt)
}

// enterGetHit sends the defender into its get-hit state, or the state a HitOverride or p2stateno gives.
func (r *hitReaction) enterGetHit() error {
	getter, ctx, params := r.getter, r.ctx, r.params
	// A HitOverride catching the hit keeps the fighter as it is with keepstate
	// (no get-hit change, hit pause and move type kept: char.go:11562, 13134),
	// else it goes on to the get-hit change, and its stateno, when not
	// negative, replaces the state (char.go:13205-13212); p2stateno is ignored
	// (char.go:11540-11600).
	if r.caught && r.override.KeepState {
		keepState(ctx, getter.rt.gotHitTick)
		if !getter.rt.gotHitTick {
			getter.rt.changing = false
		}
		// CSF_gethit is set by any hit that lands, keepstate or not (char.go:11958).
		getter.rt.gotHitTick, getter.rt.Context.HitLastTick = true, true
		return nil
	}
	overrideState := -1
	if r.caught {
		overrideState = r.override.StateNo
	}
	if r.by.projectile == nil && !r.caught && getter.isPlayerType() {
		setCornerPush(r.attackerCtx, ctx, params, false, r.facingAtHit)
	}
	hitBefore := getter.rt.gotHitTick
	if !hitBefore {
		getter.rt.changing = false // char.go:11954-11956
	}
	getter.rt.noteHitTick()
	// Ikemen GO makes the defender's move type H before entering the get-hit
	// state, whose StateDef may then set its own (char.go:13123-13129).
	if r.sentIntoState {
		ctx.ChangeMoveType('H') // p2stateno changes it first (v1.0.0, char.go:10979)
	}
	hitMoveType(ctx, hitBefore)
	if overrideState >= 0 {
		leaveCustomState(ctx)
		enterOverrideState(ctx, r.defender, overrideState, getHitState(params, ctx))
		return nil
	}
	if r.sentIntoState {
		warnIfMissing(ctx, r.programs[r.p2StateSlot()], params.P2StateNo)
		pendGivenState(ctx, params.P2StateNo)
		getter.rt.changing = true
		// The get-hit change of its stance came first (char.go:13147-13162).
		ctx.PrevStateNo = customStatePrev(ctx)
		return nil
	}
	target := getHitState(params, ctx)
	if target != 0 {
		// The common get-hit states are the attacker's with p2getp1state (char.go:12571-12573); a character
		// without the get-hit state enters it empty, warned (char.go:6639-6647).
		statesSlot := getter.ref.Slot
		if params.GetsStatesOfAttacker() {
			statesSlot = r.by.slot
		}
		warnIfMissing(ctx, r.programs[statesSlot], target)
		enterStatesOf(ctx, r.programs, statesSlot, getter.ref.Slot)
		pendState(ctx, target)
	}
	return nil
}

// keepState is a hit a HitOverride keepstate caught: the first of the tick makes the
// fighter forget a state change that waited to be entered, the number staying
// (stchtmp = false, char.go:11954-11956), hitBefore telling another came first.
func keepState(ctx *evaluator.Context, hitBefore bool) {
	if !hitBefore {
		ctx.StateEntryPending = false
	}
}

// leaveCustomState sends a fighter in its opponent's custom state back to its
// own states and animations, as any hit's get-hit change does (changeStateEx
// with the getter's own player number, selfState for a guard, char.go:12596-
// 12625, 6639-6647); p2stateno, which sends it to a custom state, does not.
func leaveCustomState(ctx *evaluator.Context) {
	// The animation stays the opponent's until the new state's anim changes it, or the
	// fighter's own is not there: only a valid ChangeAnim moves animPN (char.go:5013-5031).
	ctx.InOpponentStates = false
	ctx.FollowStateOwner()
}

// sentByAHit reports that a hit of this tick has sent the fighter into a state (stchtmp and
// CSF_gethit, v1.0.0, char.go:10903): the later ones change nothing of where it goes.
func (rt *FighterRuntime) sentByAHit() bool {
	return rt.changing && rt.gotHitTick
}

// pendP1State is p1stateno's change of the state of the fighter in slot self, in the states of the character in slot
// owner that ran its HitDef (stateChange1(hd.p1stateno, hd.statePN), v1.0.0, char.go:11652, 13782): a state that character
// lacks is entered empty, warned.
func pendP1State(programs *[match.MaxPlayers]FighterProgram, ctx *evaluator.Context, owner, self, number int) {
	enterStatesOf(ctx, programs, owner, self)
	warnIfMissing(ctx, programs[owner], number)
	pendState(ctx, number)
}

// pendStateChange is the change of a fighter to a state as pendState makes it, left out when the character lacks the
// state (the intro skip's, to state 0).
func pendStateChange(prog FighterProgram, ctx *evaluator.Context, number int) {
	if !prog.hasState(number) {
		return
	}
	pendState(ctx, number)
}

// pendState is the change of a fighter to state number as the hit makes it
// (stateChange1, char.go:6560-6702, with control removed as the get-hit
// change's ctrl 0 does, changeStateEx(5000, pn, -1, 0), char.go:6742-6744,
// 12614-12619): the number changes at the hit, and the state is entered, its
// header and controllers run, at the start of the fighter's next tick
// (stateChange2, char.go:6704-6725), shaking or not.
func pendState(ctx *evaluator.Context, number int) {
	ctx.ResetCounters()
	pendGivenState(ctx, number)
}

// pendGivenState is pendState for a state another fighter gives (p2stateno, TargetState): given
// in a hit pause of the fighter it carries its persistent counters into the state, for good since
// Ikemen GO's State +1 ran last (currentSctrlIndex -1, v1.0.0, char.go:6643-6668, 12643-12655).
func pendGivenState(ctx *evaluator.Context, number int) {
	statemachine.PendState(ctx, number)
	ctx.Ctrl = false
}

// holdsPauseMoveTime lets a fighter that is hit in a SuperPause or a Pause
// move for the time of its shake, as the pause's move time is at least the
// shake (char.go:11948-11953): it acts, so its damage is taken and its get-hit
// state is entered at once.
func holdsPauseMoveTime(state *match.TeamState, rt *FighterRuntime) {
	shake := rt.Context.GetHit.HitShakeTime
	if state.SuperTime > 0 {
		rt.SuperMoveTime = max(rt.SuperMoveTime, shake)
	} else if state.PauseTime > 0 {
		rt.PauseMoveTime = max(rt.PauseMoveTime, shake)
	}
}

// hitMoveType makes the move type of a fighter hit H, the one of before kept from the tick's first hit: Ikemen GO makes
// the change once, after all the hits (v1.0.0, char.go:12561-12564).
func hitMoveType(ctx *evaluator.Context, hitBefore bool) {
	if hitBefore {
		ctx.MoveType = 'H'
	} else {
		ctx.ChangeMoveType('H')
	}
	ctx.KeepPrevMoveType = true
}

// noteHitTick is what a hit or a guard that lands marks the fighter with (CSF_gethit and ghv.frame, v1.0.0,
// char.go:11326-11328).
func (rt *FighterRuntime) noteHitTick() {
	rt.gotHit, rt.gotHitTick = true, true
	rt.Context.HitLastTick = true
}

// forgetHitsReceived ends the count of the hits and the damage a player or a helper has received once it is out of
// its hit states, or guards: as its own actions end, unless a pause or its hit pause holds it (v1.0.0,
// char.go:12085-12121).
func forgetHitsReceived(rt *FighterRuntime) {
	ctx := &rt.Context
	if rt.heldByPause || rt.HitPause > 0 {
		return
	}
	if ctx.MoveType != 'H' && ctx.Dizzy {
		return // the combo goes on (v1.0.0, char.go:12104)
	}
	if ctx.MoveType != 'H' || ctx.GetHit.Guarded {
		ctx.ReceivedDamage, ctx.ReceivedHits = 0, 0
		ctx.GetHit.Score = 0
	}
}

// pendingFacing is the facing a fighter turns to at the end of its next action
// (Ikemen GO's p1facing): 1 right, -1 left, 0 when it already looks that way.
func pendingFacing(now, to match.Facing) int {
	if now == to {
		return 0
	}
	return int(facingSign(to))
}

// customStatePrev is the previous state a fighter hit into a custom state reads
// (char.go:13147-13162): the get-hit state of its stance.
func customStatePrev(ctx *evaluator.Context) int {
	switch {
	case ctx.StateType == 'L' && ctx.Position.Y == 0:
		return 5080
	case hitTypeIsTrip(ctx):
		return 5070
	case ctx.StateType == 'S':
		return 5000
	case ctx.StateType == 'C':
		return 5010
	}
	return 5020
}

// enterOverrideState is the HitOverride's stateChange1 over the get-hit change
// (char.go:13205-13211): the number changes at the hit and the state is entered
// when the fighter next acts, one the character lacks entered empty
// (char.go:6639-6647); the get-hit state is its previous state.
func enterOverrideState(ctx *evaluator.Context, prog FighterProgram, number, getHit int) {
	warnIfMissing(ctx, prog, number)
	pendState(ctx, number)
	if getHit != 0 {
		ctx.PrevStateNo = getHit
	}
}
