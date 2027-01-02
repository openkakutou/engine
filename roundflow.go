package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/engine/v2/statemachine"
)

// roundStartState is the state a fighter enters at a round's start
// (system.go:2595): common1's initialisation, which goes on to the intro.
const roundStartState = 5900

// setRoundProgress gives a fighter the round's state for this tick: 2 (the
// fight) without one.
func setRoundProgress(ctx *evaluator.Context, p *RoundProgress) {
	if p == nil {
		ctx.RoundStart, ctx.InputWait = 0, false
		ctx.RoundState, ctx.RoundEnd, ctx.RoundTimerMax, ctx.RoundNoDamage, ctx.RoundEnded = 2, evaluator.RoundEnd{}, 0, false, false
		return
	}
	ctx.RoundStart, ctx.InputWait = p.Start, p.InputWait
	ctx.RoundState, ctx.RoundTimerMax, ctx.RoundNoDamage, ctx.RoundEnded = p.State, p.TimerMax, p.NoDamage, p.Ended
	ctx.RoundEnd = evaluator.RoundEnd{MatchOver: p.MatchOver}
	switch p.Result.Outcome {
	case round.OutcomeKO:
		ctx.RoundEnd = evaluator.RoundEnd{Decided: true, Winner: p.Result.Winner, KO: true, MatchOver: p.MatchOver}
		giveWinKind(&ctx.RoundEnd, p)
	case round.OutcomeTimeout:
		ctx.RoundEnd = evaluator.RoundEnd{Decided: true, Winner: p.Result.Winner, MatchOver: p.MatchOver}
		giveWinKind(&ctx.RoundEnd, p)
	case round.OutcomeDoubleKO:
		ctx.RoundEnd = evaluator.RoundEnd{Decided: true, Draw: true, KO: true, MatchOver: p.MatchOver}
	case round.OutcomeTimeoutDraw:
		ctx.RoundEnd = evaluator.RoundEnd{Decided: true, Draw: true, MatchOver: p.MatchOver}
	}
	ctx.RoundEnd.Wins, ctx.RoundEnd.ConsecutiveWins = p.Wins, p.ConsecutiveWins
}

// DefaultClutchThreshold is clutch.threshold, in percent of the life, when no lifebar gives one
// (v1.0.0, fightscreen.go:3186).
const DefaultClutchThreshold = 10

// winKind is what WinPerfect, WinClutch, WinSpecial and WinHyper read of a side's win: its winType (perfect or clutch) and its
// winTrigger (special or hyper).
type winKind struct{ perfect, clutch, special, hyper bool }

// stepsAgainInTick tells whether a tick that takes the round back to the fight steps the round once more. A round decided steps
// once in a tick, on its first frame (fightscreen.go:3475-3477), a round in the fight on its last one (tickNextFrame, 3485-3487):
// a tick of several frames, in the KO slow motion, runs the step again with the fight on, and the time goes down.
func stepsAgainInTick(pacer round.Pacer, slow round.Slow) bool { return pacer.Next(slow) > 1 }

// roundRecord is what v1.0.0 keeps of the round's decisions (finishType, winTeam, winType, winTrigger): it puts them back
// at a new round alone, not when a decision no longer holds and the round goes on (system.go:2476-2479, 3488-3491).
type roundRecord struct {
	// result is the last decision, Outcome none until one.
	result round.RoundResult
	// kinds are the winType (perfect, clutch) and winTrigger (special, hyper) of each side.
	kinds [2]winKind
	// knocked has a bit set for each player whose KO was met.
	knocked uint8
}

// kindOf is the kind of the win of result, the one its winner's side keeps; none for a round nobody won.
func (rec *roundRecord) kindOf(result round.RoundResult) winKind {
	if result.Outcome != round.OutcomeKO && result.Outcome != round.OutcomeTimeout {
		return winKind{}
	}
	return rec.kinds[result.Winner]
}

// decide takes a decision in, as roundEndDecision does each step (v1.0.0, system.go:3495-3630): a side knocked out, whatever
// the intro, lets the other rise to perfect or clutch; a time over starts both over as plain, its winner rising; a new finish
// type finds the special and hyper attacks of the sides whose enemy is knocked out.
func (rec *roundRecord) decide(result round.RoundResult, state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, threshold int) {
	rec.seeKnockOuts(state)
	knocked := rec.knockedOut(result, state)
	for loser, ko := range knocked {
		if ko {
			rec.rise(1-loser, state, runtimes, threshold)
		}
	}
	if result.Outcome == round.OutcomeTimeout || result.Outcome == round.OutcomeTimeoutDraw {
		for side := range rec.kinds {
			rec.kinds[side].perfect, rec.kinds[side].clutch = false, false
		}
		if result.Outcome == round.OutcomeTimeout {
			rec.rise(int(result.Winner), state, runtimes, threshold)
		}
	}
	if rec.result.Outcome != result.Outcome {
		for side, enemyKnocked := range [2]bool{knocked[1], knocked[0]} {
			if enemyKnocked {
				rec.noteAttacks(side, state, runtimes)
			}
		}
	}
	rec.result = result
}

// knockedOut says which sides are knocked out: the fighters' flags, and the side the result says lost by a KO.
func (rec *roundRecord) knockedOut(result round.RoundResult, state *match.TeamState) [2]bool {
	knocked := [2]bool{round.KnockedOut(state, match.SideP1), round.KnockedOut(state, match.SideP2)}
	switch result.Outcome {
	case round.OutcomeKO:
		knocked[1-result.Winner] = true
	case round.OutcomeDoubleKO:
		knocked = [2]bool{true, true}
	}
	return knocked
}

// seeKnockOuts puts back to plain the kind of the side of each player that has just been knocked out (lifeSet gives winType the
// plain kind of the attack at each KO of a player that is not neutral, char.go:8747-8770), and forgets one that stands again,
// whose next KO counts.
func (rec *roundRecord) seeKnockOuts(state *match.TeamState) {
	for slot := range match.MaxPlayers {
		if !state.IsPresent(slot) || !state.Fighters[slot].KnockedOut {
			rec.knocked &^= 1 << slot
			continue
		}
		if state.Fighters[slot].Side < 0 || rec.knocked&(1<<slot) != 0 {
			continue
		}
		rec.knocked |= 1 << slot
		other := &rec.kinds[1-slot&1]
		other.perfect, other.clutch = false, false
	}
}

// rise gives side the perfect kind when checkPerfect holds for it, else the clutch one when checkClutch does, only a plain
// kind going up (SetPerfect and SetClutch).
func (rec *roundRecord) rise(side int, state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, threshold int) {
	kind := &rec.kinds[side]
	if kind.perfect || kind.clutch {
		return
	}
	ratio := float32(threshold) / 100
	switch {
	case everyFighter(state, runtimes, side, func(life, most int) bool { return life >= most }):
		kind.perfect = true
	case everyFighter(state, runtimes, side, func(life, most int) bool { return float32(life) <= float32(most)*ratio }):
		kind.clutch = true
	}
}

// everyFighter reports that every present fighter of side that is not neutral, one on standby included, has a life ok accepts
// given its most life (checkPerfect and checkClutch, v1.0.0, system.go:3495-3523); a side with none does.
func everyFighter(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, side int, ok func(life, most int) bool) bool {
	for slot := side; slot < match.MaxPlayers; slot += 2 {
		if !state.IsPresent(slot) || state.Fighters[slot].Side < 0 {
			continue
		}
		if !ok(state.Fighters[slot].Health, runtimes[slot].Context.MaxLife()) {
			return false
		}
	}
	return true
}

// noteAttacks takes the winTrigger of a side from the attack that last hit each of its targets: a hyper one is enough, a
// special one counts when no other has been met (system.go:3611-3630).
func (rec *roundRecord) noteAttacks(side int, state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime) {
	var found winKind
	for slot := side; slot < match.MaxPlayers; slot += 2 {
		if !state.IsPresent(slot) || state.Fighters[slot].Side < 0 {
			continue
		}
		found.noteTargets(&runtimes[slot].Context, runtimes)
		for h := range runtimes[slot].Helpers {
			found.noteTargets(&runtimes[slot].Helpers[h].Context, runtimes)
		}
	}
	kind := &rec.kinds[side]
	switch {
	case found.hyper:
		kind.hyper, kind.special = true, false
	case found.special && !kind.hyper:
		kind.special = true
	}
}

// noteTargets reads the attack that last hit each of the winner's targets.
func (k *winKind) noteTargets(winner *evaluator.Context, runtimes *[match.MaxPlayers]FighterRuntime) {
	for _, ref := range winner.Targets {
		target := runtimeOf(runtimes, ref)
		if target == nil {
			continue
		}
		attr := target.Context.GetHit.Attr
		k.hyper = k.hyper || evaluator.IsHyper(attr)
		k.special = k.special || evaluator.IsSpecial(attr)
	}
}

// giveWinKind copies the kind of the win of a decided round.
func giveWinKind(end *evaluator.RoundEnd, p *RoundProgress) {
	end.Perfect, end.Clutch, end.Special, end.Hyper = p.Perfect, p.Clutch, p.Special, p.Hyper
}

// NewRoundRuntime is a fighter's runtime at a round's start, as Ikemen GO
// starts it (v1.0.0, system.go:2536-2554): in state 5900 with animation 0 and no
// control. A character without that state stays in it, empty, until the fight starts. Its
// Context.FighterState is the fighter's match state for the round.
func (p FighterProgram) NewRoundRuntime(fighter match.FighterState) (FighterRuntime, error) {
	fighter.StateNo = roundStartState
	rt, err := p.NewRuntime(fighter)
	if err != nil {
		return rt, err
	}
	rt.Context.Ctrl = false
	return rt, nil
}

// StartFight is the fight's start (system.go:3353-3368): a living fighter
// gets control and, unless it asserts nointroreset, goes back to state 0. It
// changes the runtimes and the match state alike.
func StartFight(programs [2]FighterProgram, state *match.MatchState, runtimes *[2]FighterRuntime) error {
	for i := range runtimes {
		if err := startFighter(programs[i], &runtimes[i], &state.Fighters[i]); err != nil {
			return err
		}
	}
	return nil
}

// startFighter is StartFight for one fighter, whose match state is fs.
func startFighter(program FighterProgram, rt *FighterRuntime, fs *match.FighterState) error {
	if rt.Context.Health <= 0 {
		return nil
	}
	rt.Context.Ctrl = true
	if rt.Context.StateNo != 0 && !rt.Context.Asserted.Has("nointroreset") {
		program.selfState(rt, 0)
	}
	*fs = rt.Context.FighterState
	return nil
}

// ResetPositions puts every living fighter that does not assert nointroreset
// back at its starting place, facing and rest, as the intros end
// (stepRoundState, system.go:3345-3355; posReset, char.go:7743-7758). It changes
// the runtimes and the match state alike.
func ResetPositions(state *match.MatchState, runtimes *[2]FighterRuntime, starts [2]match.FighterState) {
	for i := range runtimes {
		rt := &runtimes[i]
		if rt.Context.Asserted.Has("nointroreset") {
			continue
		}
		placeAtStart(&rt.Context, starts[i])
		state.Fighters[i] = rt.Context.FighterState
	}
}

// placeAtStart is posReset: the start position and facing, no velocity.
func placeAtStart(ctx *evaluator.Context, start match.FighterState) {
	ctx.Position = start.Position
	ctx.InterPos, ctx.HeldPos = start.Position, start.Position // setPosX(x, true), char.go:7773-7775
	ctx.Facing = start.Facing
	ctx.Velocity = match.Velocity{}
}

// SkipIntros is the skip of the characters' intros (runIntroSkip,
// system.go:2770-2788): the pauses and the darkening end (resetGblEffect,
// system.go:2329-2338), and every fighter loses its helpers, projectiles, explods
// and target, goes back to its starting place and facing, at rest, and to
// state 0 without control. It changes the runtimes and the match state alike.
func SkipIntros(programs [2]FighterProgram, state *match.MatchState, runtimes *[2]FighterRuntime, starts [2]match.FighterState) error {
	state.PauseTime, state.SuperTime, state.SuperDarken = 0, 0, false
	for i := range runtimes {
		if err := skipFighterIntro(programs[i], &runtimes[i], &state.Fighters[i], starts[i]); err != nil {
			return err
		}
	}
	return nil
}

// skipFighterIntro is what the skip does to one fighter.
func skipFighterIntro(program FighterProgram, rt *FighterRuntime, fs *match.FighterState, start match.FighterState) error {
	rt.Helpers, rt.Projectiles, rt.Explods = nil, nil, nil
	rt.Context.Texts, rt.leftTexts = nil, nil
	rt.Context.ExplodIDs, rt.Context.ExplodOwnPal = nil, nil
	rt.Context.Targets, rt.Context.TargetedBy = nil, nil
	placeAtStart(&rt.Context, start)
	rt.Context.Ctrl = false
	// The number changes now and the state is entered at the start of the
	// fighter's next tick (stateChange2): the recorded Hiryu is still of state
	// type A, its anim still the intro's, on the tick it is in state 0.
	pendStateChange(program, &rt.Context, 0)
	*fs = rt.Context.FighterState
	return nil
}

// anyButton reports a button pressed by either player (IB_anybutton: not a
// direction).
func anyButton(in [2]input.TickInput) bool {
	return anyButtonOf(in[0]) || anyButtonOf(in[1])
}

func anyButtonOf(in input.TickInput) bool {
	for _, down := range in.Buttons {
		if down {
			return true
		}
	}
	return false
}

// EnterPoses sends the fighters to their round-end poses
// (system.go:3510-3536): a living fighter not in a hit pause enters 180 when
// it won, 170 when it lost, 175 on a draw. It changes the runtimes and the
// match state alike.
func EnterPoses(programs [2]FighterProgram, state *match.MatchState, runtimes *[2]FighterRuntime, result round.RoundResult) error {
	for i := range runtimes {
		if err := poseFighter(programs[i], &runtimes[i], &state.Fighters[i], match.Side(i), result); err != nil {
			return err
		}
	}
	return nil
}

// poseFighter is EnterPoses for one fighter of the given side, whose match
// state is fs.
func poseFighter(program FighterProgram, rt *FighterRuntime, fs *match.FighterState, side match.Side, result round.RoundResult) error {
	if rt.Context.KnockedOut || rt.HitPause > 0 {
		return nil
	}
	pose := 175
	if result.Outcome == round.OutcomeKO || result.Outcome == round.OutcomeTimeout {
		pose = 170
		if result.Winner == side {
			pose = 180
		}
	}
	program.selfState(rt, pose)
	*fs = rt.Context.FighterState
	return nil
}

// Settled reports a fighter at rest for RoundState 4 (system.go:3446-3460):
// over_ko, which a knocked out fighter is once it has reached state 5150, or in
// control, idle and standing.
func Settled(rt *FighterRuntime) bool {
	c := &rt.Context
	if c.OverKO {
		return true
	}
	return c.Ctrl && c.MoveType == 'I' && c.StateType == 'S'
}

// koState is the state a knocked out fighter ends in (SCF_over_ko).
const koState = 5150

// koSound is the sound of a KO, 11,0 at percent of its volume (actionFinish, v1.0.0, char.go:12221-12231).
func koSound(ctx *evaluator.Context, percent int) evaluator.SoundEvent {
	return evaluator.SoundEvent{Group: 11, Channel: -1, From: ctx.HelperSerial, Mix: statemachine.OwnMix(ctx, percent)}
}

// koEcho counts the frames since the KO of a character with ko.echo, and gives the volume its sound is heard again at:
// half, then a quarter, 59 and 119 frames later, whatever the slow motion (v1.0.0, char.go:12445-12460, updated on
// every frame, system.go:2879). 0 when it is not heard this tick, which takes frames.
func (rt *FighterRuntime) koEcho(silent bool, frames int) (percent int) {
	if rt.koEchoTimer == 0 {
		return 0
	}
	if silent || !rt.Context.KnockedOut {
		rt.koEchoTimer = 0
		return 0
	}
	for range max(frames, 1) {
		switch rt.koEchoTimer {
		case 60:
			percent = 50
		case 120:
			percent = 25
		}
		rt.koEchoTimer++
	}
	return percent
}

// finishActions is the end of the action of every player and helper, once all have acted (actionFinish, v1.0.0,
// char.go:12194-12255, 13396-13399): who has no life left is knocked out, unless a NoKO spares it. A KO asks for the sound of its char, added to sounds.
func finishActions(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, live []int, cfg TickConfig, sounds *[match.MaxPlayers][]evaluator.SoundEvent) {
	var spared, silent bool
	for _, i := range live {
		spared = spared || GlobalAsserted(&runtimes[i], "globalnoko")
		silent = silent || GlobalAsserted(&runtimes[i], "nokosnd")
	}
	finish := func(ref evaluator.TargetRef, rt *FighterRuntime) {
		ctx := &rt.Context
		ctx.NoKO = spared || ctx.Asserted.Has("noko")
		if rt.HitPause <= 0 && !rt.heldByPause {
			before := ctx.KnockedOut
			knockOutLifeless(ctx)
			if ctx.KnockedOut && !before && !silent {
				sounds[ref.Slot] = append(sounds[ref.Slot], koSound(ctx, 100))
				if ctx.Consts.Lookup("data.ko.echo").Int() != 0 {
					rt.koEchoTimer = 1
				}
			}
		}
		if percent := rt.koEcho(silent, cfg.Frames); percent > 0 {
			sounds[ref.Slot] = append(sounds[ref.Slot], koSound(ctx, percent))
		}
		markOverKO(ctx)
	}
	forEachChar(runtimes, live, finish)
	for _, i := range live {
		state.Fighters[i] = runtimes[i].Context.FighterState
	}
}

// GlobalAsserted reports a global AssertSpecial flag asserted by the fighter or one of its helpers in the last tick, one
// gone in it included. Those a pause held do not count: the flags of the match start over at every tick, but for
// NoKOSlow and TimerFreeze (v1.0.0, system.go:2857-2864), which globalAsserted reads.
func GlobalAsserted(rt *FighterRuntime, flag string) bool {
	if rt.departedAsserted.Has(flag) || !rt.heldByPause && rt.Context.Asserted.Has(flag) {
		return true
	}
	for h := range rt.Helpers {
		if !rt.Helpers[h].heldByPause && rt.Helpers[h].Context.Asserted.Has(flag) {
			return true
		}
	}
	return false
}

// Revive puts a fighter back on its feet with a life, for a host that heals by hand one that may be knocked out:
// Health alone leaves it lying, for good. fs is its state in the match, rt its runtime. One that lies knocked out
// gets up (5120, as data/training.zss does); one about to fall, or without the state, stands with control; any other
// goes on from where it is.
func (p FighterProgram) Revive(rt *FighterRuntime, fs *match.FighterState, life int) {
	c := &rt.Context
	about := c.KnockedOut && c.StateEntryPending && c.StateNo == koFallState
	lying := c.StateNo == koState
	c.Health, c.KnockedOut, c.OverKO = life, false, false
	switch {
	case lying && p.hasState(gettingUpState):
		p.selfState(rt, gettingUpState)
	case about || lying:
		c.GetHit.Fall = false
		p.selfState(rt, 0)
		c.Ctrl = true
	}
	fs.Health, fs.KnockedOut, fs.StateNo = life, false, c.StateNo
}

const (
	// koFallState is where a fighter killed out of a hit starts to fall, gettingUpState where one that lies gets up.
	koFallState    = 5030
	gettingUpState = 5120
)

// knockOutLifeless sets the KO flag of a fighter that ends its action without life. A player that no hit holds nor
// sends into another state falls, from 5030 at its next action (v1.0.0, char.go:12218-12244; the match
// drill-round-end, tick 259).
func knockOutLifeless(ctx *evaluator.Context) {
	if ctx.KnockedOut || ctx.Health > 0 || ctx.NoKO {
		return
	}
	if ctx.GetHit.Guarded && ctx.Asserted.Has("noguardko") {
		return
	}
	ctx.KnockedOut, ctx.Ctrl = true, false
	if ctx.StateEntryPending || ctx.IsHelper || ctx.MoveType == 'H' {
		return
	}
	ctx.GetHit.Fall = true
	leaveCustomState(ctx)
	pendState(ctx, koFallState)
	ctx.Time = 1
}

// markOverKO sets and clears the over_ko flag as a fighter's update ends: set
// on reaching state 5150, cleared while the fighter is alive with some life and the
// round has not ended (v1.0.0, char.go:12246-12251).
func markOverKO(ctx *evaluator.Context) {
	if !ctx.KnockedOut && ctx.Health > 0 && !ctx.RoundEnded {
		ctx.OverKO = false
	}
	if ctx.StateNo == koState {
		ctx.OverKO = true
	}
}

// IntroAsserted reports a fighter, or one of its helpers, asserting intro
// (GSF_intro, a global flag), which holds the round clock in RoundState 1.
func IntroAsserted(rt *FighterRuntime) bool {
	return GlobalAsserted(rt, "intro")
}

// CallsSkipped reports a fighter, or one of its helpers, asserting skipRoundDisplay and skipFightDisplay, which the
// round clock reads (fightscreen.go:3534, 3630).
func CallsSkipped(rt *FighterRuntime) (skipRound, skipFight bool) {
	return GlobalAsserted(rt, "skiprounddisplay"), GlobalAsserted(rt, "skipfightdisplay")
}

// IntroSkipForbidden reports a fighter, or one of its helpers, asserting
// roundnotskip, which stops the skip of the intros (system.go:2755).
func IntroSkipForbidden(rt *FighterRuntime) bool {
	return GlobalAsserted(rt, "roundnotskip")
}

// globalAsserted is GlobalAsserted for NoKOSlow and TimerFreeze, which last through a pause (v1.0.0, system.go:2861-2863).
func globalAsserted(rt *FighterRuntime, flag string) bool {
	if rt.Context.Asserted.Has(flag) || rt.departedAsserted.Has(flag) {
		return true
	}
	for i := range rt.Helpers {
		if rt.Helpers[i].Context.Asserted.Has(flag) {
			return true
		}
	}
	return false
}

// selfState sends the fighter to its own state number, its control as it is: the number
// changes now, between two ticks, and the state is entered when the fighter next acts
// (selfState's stateChange1, char.go:6762-6772, 6561-6702). Until then it has the state type of the one
// it leaves: a fighter whose jump the start of the fight cuts does not crouch in its first
// tick. A state the character lacks is entered empty.
func (p FighterProgram) selfState(rt *FighterRuntime, number int) {
	c := &rt.Context
	warnIfMissing(c, p, number)
	leaveCustomState(c)
	ctrl := c.Ctrl
	pendState(c, number)
	c.Ctrl = ctrl
}
