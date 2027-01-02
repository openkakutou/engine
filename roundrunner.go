package engine

import (
	"fmt"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// DefaultComboWindow is the combo window, in ticks, a match gives Tick.
const DefaultComboWindow = 20

// RoundRunner plays one round the way Ikemen GO runs it: the fighters start
// in state 5900 without control, the round clock counts the intros down, the
// fight starts with control, the round is decided once, and the clock ends it
// through the poses. What a caller adds around it (camera, screen edges,
// training, slow motion, scores) stays its own.
type RoundRunner struct {
	Programs [2]FighterProgram
	State    match.MatchState
	Runtimes [2]FighterRuntime
	Clock    *round.Clock
	// Decided is the round's result, from the first tick that decides it; it can still change until
	// over.hittime has passed (decideAgain): Progress counts it once the round is Over.
	Decided round.RoundResult
	// Over is set when the clock ends the round: Step then fails.
	Over bool
	// EndsMatch tells whether a decided round ends the match (the fighters
	// see it as RoundProgress.MatchOver); nil means it never does.
	EndsMatch func(round.RoundResult) bool
	// ConsecutiveWins are the matches each side has won in a row, all their rounds won, this one from the moment
	// it is won. A host sets it before the first Step to those won before this match.
	ConsecutiveWins [2]int
	// winCounted says that ConsecutiveWins holds what the running round changes in it.
	winCounted bool
	// Last is the last Step's tick result: its sounds, events and round
	// result, kept until the next Step.
	Last TickResult

	// ClutchThreshold is the lifebar's clutch.threshold, in percent: DefaultClutchThreshold
	// unless the host changes it.
	ClutchThreshold int
	// record is what the decisions of the round leave (roundRecord).
	record roundRecord
	// tick is the match's, which GameTime reads: it goes on from a round to the next (matchTime, v1.0.0,
	// system.go:1806, 3989; the match nakoruru-cvs-moves-ko, tick 2221).
	tick int
	// start is tick as the round started.
	start int
	// Fight counts the round's ticks of fight and those of the rounds before, which a host that starts a round again
	// gives to the new runner, as Before.
	Fight FightTime
	// Before counts the rounds of the match before this one, the only count the runner keeps (Progress has this one
	// too). A host sets its MaxDraws, round.DefaultMaxDraws otherwise, and its BestOf, 0 otherwise, which only
	// round.Progress.MatchOutcome reads; one that starts a round again with a new runner gives it the count of the last.
	Before round.Progress
	// starts are the fighters' round-start states, where an intro skip
	// puts them back.
	starts [2]match.FighterState
	// dialogue is the character dialogue of round 1's start.
	dialogue dialogueRun
	// Frames is the number of frames the last Step takes: 1, and with the KO slow motion
	// (Timings.Slow) the frames of its tick, which the host draws; 0 before the first Step.
	Frames int
	// FadeFrames is the number of frames since the round's fade out started, as the last Step left it: 0 on the
	// frame it starts, -1 before it (Timings.FadeOut; the host draws the fade from it).
	FadeFrames int
	// pacer is the frame loop of the slow motion; extra the frames of the last tick after
	// its first.
	pacer round.Pacer
	extra int
	// roundTimer and timings are the round's, for the rounds after it.
	roundTimer int
	timings    round.Timings
}

// SideError tells which side's fighter failed to start a round.
type SideError struct {
	Side match.Side
	Err  error
}

func (e *SideError) Error() string { return fmt.Sprintf("side %d: %v", e.Side, e.Err) }

func (e *SideError) Unwrap() error { return e.Err }

// NewRoundRunner starts round 1 of a match: each fighter at its starting
// state (NewRoundRuntime), a timer of roundTimer ticks and the match's random
// seed.
func NewRoundRunner(programs [2]FighterProgram, starts [2]match.FighterState, roundTimer int, timings round.Timings, seed int32) (*RoundRunner, error) {
	state, err := round.ResetRound(1, roundTimer, starts[0], starts[1])
	if err != nil {
		return nil, err
	}
	state.RandSeed = seed
	r := &RoundRunner{ClutchThreshold: DefaultClutchThreshold, Before: round.Progress{MaxDraws: round.DefaultMaxDraws}, Programs: programs, State: *state, FadeFrames: -1, Clock: round.NewClock(timings), starts: starts, roundTimer: roundTimer, timings: timings}
	for i := range r.Runtimes {
		r.Runtimes[i], err = programs[i].NewRoundRuntime(starts[i])
		if err != nil {
			return nil, &SideError{Side: match.Side(i), Err: err}
		}
		r.State.Fighters[i].StateNo = r.Runtimes[i].Context.StateNo
	}
	return r, nil
}

// NextRound starts the next round of the match: the fighters back at their
// starts with their life and, as in Ikemen GO, the power they ended the round
// with (reset in round 1 only, system.go:4425-4435), up to their power max;
// the clock starts over, the round's result is forgotten and the random seed
// goes on. The fighters keep what keepBetweenRounds says and the most life a host gave them, that they start with
// (v1.0.0, system.go:4249-4303, 4376-4385). A computer's level (AILevel, JamAI) is the host's to give again.
func (r *RoundRunner) NextRound() error {
	last, counted := r.State, r.Before.RecordRoundResult(r.Decided)
	starts := r.starts
	for i := range starts {
		starts[i].Power = min(last.Fighters[i].Power, r.Runtimes[i].Context.PowerMax())
	}
	state, err := round.ResetRound(last.Round+1, r.roundTimer, starts[0], starts[1])
	if err != nil {
		return err
	}
	state.RandSeed, state.HelpersMade = last.RandSeed, last.HelpersMade
	// The points of the round played go with those before it (system.go:4364).
	for side := range last.Score {
		state.ScoreBefore[side] = last.ScoreBefore[side] + last.Score[side]
	}
	var runtimes [2]FighterRuntime
	for i := range runtimes {
		runtimes[i], err = r.Programs[i].NewRoundRuntime(starts[i])
		if err != nil {
			return &SideError{Side: match.Side(i), Err: err}
		}
		keepBetweenRounds(&runtimes[i].Context, &r.Runtimes[i].Context)
		runtimes[i].Context.MaxPowerMode = r.Runtimes[i].Context.MaxPowerMode
		// The largest life lasts the match: resetRound does not compute it again (v1.0.0, system.go:2452-2560),
		// runNextRound fills the life up to it (4357-4361).
		if lifeMax := r.Runtimes[i].Context.LifeMax; lifeMax > 0 {
			startWithLifeMax(&runtimes[i].Context, &state.Fighters[i], lifeMax)
		}
		state.Fighters[i].StateNo = runtimes[i].Context.StateNo
	}
	r.State, r.Runtimes = *state, runtimes
	r.Clock, r.Decided, r.Over, r.record, r.Last = round.NewClock(r.timings), round.RoundResult{}, false, roundRecord{}, TickResult{}
	r.start, r.Before, r.winCounted = r.tick, counted, false
	r.Fight.nextRound()
	r.pacer.Stop()
	r.extra, r.Frames, r.FadeFrames = 0, 0, -1
	return nil
}

// startWithLifeMax gives a fighter, as a round starts, lifeMax as its largest life and all of it as its life and its red
// life, in its context and in the match state (runNextRound, v1.0.0, system.go:4357-4361, 4380).
func startWithLifeMax(ctx *evaluator.Context, fighter *match.FighterState, lifeMax int) {
	ctx.LifeMax = lifeMax
	ctx.Health, ctx.RedLife = lifeMax, lifeMax
	fighter.Health = lifeMax
}

// PlaceStart moves the place a side's fighter starts from, for the rounds that follow and an intro skipped.
func (r *RoundRunner) PlaceStart(side match.Side, position match.Position, facing match.Facing) {
	r.starts[side].Position, r.starts[side].Facing = position, facing
}

// Progress counts the rounds of the match, the one that is Over with those before it.
func (r *RoundRunner) Progress() round.Progress { return progressOf(r.Before, r.Decided, r.Over) }

// progressOf is before, with the round decided once it counts.
func progressOf(before round.Progress, decided round.RoundResult, counts bool) round.Progress {
	if !counts {
		return before
	}
	return before.RecordRoundResult(decided)
}

// keepBetweenRounds gives a fighter what it keeps of the round before: its palette and
// sprite remaps, its named variables, the most dizzy and guard points and the most power it has, and its variables from intpersistindex and floatpersistindex on, which its [Data] gives,
// none without them (resetRoundState, v1.0.0, system.go:2516-2526; prepareNextRound, char.go:3619-3660).
func keepBetweenRounds(next, last *evaluator.Context) {
	next.PalRemaps, next.SpriteRemaps, next.Maps = last.PalRemaps, last.SpriteRemaps, last.Maps
	next.TakeStunMaxes(last)
	next.TakePowerMax(last)
	next.PrevAnim = last.Anim // selfState(5900) shows the first animation (v1.0.0, system.go:2552)
	firstVar := max(last.Consts.Lookup("data.intpersistindex").Int(), 0)
	for i := firstVar; i < len(last.Vars); i++ {
		next.Vars[i] = last.Vars[i]
	}
	firstFVar := max(last.Consts.Lookup("data.floatpersistindex").Int(), 0)
	for i := firstFVar; i < len(last.FVars); i++ {
		next.FVars[i] = last.FVars[i]
	}
}

// Step plays one tick in Ikemen GO's order (stepRoundState before charUpdate,
// system.go:2862 and 2935): the clock starts the fight, takes control from
// the fighters in RoundState 4, sends them to
// their poses or ends the round, then the inputs wait while the clock says so
// and Tick runs with the round's progress. The tick that ends the round is
// still played. cfg's Tick and Round are set here, its
// ComboWindow when 0.
func (r *RoundRunner) Step(in [2]input.TickInput, cfg TickConfig) error {
	if r.Over {
		return fmt.Errorf("engine: the round is over")
	}
	r.tick++
	wasPlaying := r.dialogue.d.Active()
	r.dialogue.hold(r.Clock)
	r.Clock.CountFrames(r.extra)
	r.tellCalls(r.Clock)
	r.Clock.SetPoseSkip(anyButton(in), IntroSkipForbidden(&r.Runtimes[0]) || IntroSkipForbidden(&r.Runtimes[1]),
		GlobalAsserted(&r.Runtimes[0], "roundnotover") || GlobalAsserted(&r.Runtimes[1], "roundnotover"))
	timeHeld, counted, kept := r.timeHeld(), r.Fight.Round, r.record
	timeUp := r.stepTimer()
	if !timeUp && r.decideAgain() && stepsAgainInTick(r.pacer, r.timings.Slow) {
		timeUp = r.stepTimer()
	}
	if err := r.stepClock(); err != nil {
		return err
	}
	r.FadeFrames = r.Clock.FadeFrames()
	progress := roundProgressOf(r.Clock, r.Decided, &r.record, r.EndsMatch)
	progress.Wins = progressOf(r.Before, r.Decided, r.Clock.Won()).Wins
	countConsecutiveWins(&r.ConsecutiveWins, &r.winCounted, r.Before.Wins, &progress)
	progress.TimerMax = r.roundTimer
	progress.TimeHeld = timeHeld || r.Fight.Round == counted
	timeOver := r.roundTimer > 0 && r.State.RoundTimer <= 0
	progress.InputWait = timeOver || r.Clock.InputWait()
	progress.Start = r.start
	cfg = roundTickConfig(cfg, r.tick, &progress)
	r.Fight.tell(&cfg.MatchInfo)
	cfg.Shown = r.pacer.Shown(r.timings.Slow)
	cfg.Frames = max(len(cfg.Shown), 1)
	res, err := Tick(r.State, r.Programs, r.Runtimes, in, cfg)
	if err != nil {
		return err
	}
	r.Last = res
	r.State, r.Runtimes = res.State, res.Fighters
	latched := timeUp
	if timeUp {
		r.Last.Round = r.Decided
	}
	if res.Round.Outcome != round.OutcomeNone && r.Decided.Outcome == round.OutcomeNone {
		r.latch(res.Round)
		latched = true
	}
	intro := IntroAsserted(&r.Runtimes[0]) || IntroAsserted(&r.Runtimes[1])
	skippable := intro && !IntroSkipForbidden(&r.Runtimes[0]) && !IntroSkipForbidden(&r.Runtimes[1])
	if r.Clock.SkipIntros(skippable, anyButton(in)) {
		if err := SkipIntros(r.Programs, &r.State, &r.Runtimes, r.starts); err != nil {
			return err
		}
		r.Last.IntrosSkipped = true
	}
	// The dialogue's tick comes after the round's action, the intro skip included
	// (runIntroSkip in action, system.go:2954; uiAction after it).
	r.dialogue.after(r.Clock, r.timings, r.State.Round, in[:], r.dialoguePlayers(), &r.State.RandSeed)
	playing := r.dialogue.d.Active()
	switch {
	case playing && !wasPlaying && latched:
		// The round is decided at the start of the next tick, which a dialogue that
		// has begun holds (system.go:3335, 3385; fightscreen.go:3615): nothing is
		// decided until it is over, on the state of that moment.
		r.Decided, r.record, r.Last.Round = round.RoundResult{}, kept, round.RoundResult{}
	case wasPlaying && !playing && r.Decided.Outcome == round.OutcomeNone && r.Clock.State() == 2:
		teams := teamStateWithLives(r.State, r.Runtimes[:])
		if decided := withoutTimeout(round.CheckTeamOutcome(&teams), r.roundTimer <= 0); decided.Outcome != round.OutcomeNone {
			r.latch(decided)
			r.Last.Round = decided
			latched = true
		}
	}
	r.Frames, r.extra = r.pacer.Frames(r.timings.Slow, latched && koOutcome(r.Decided.Outcome), globalAsserted(&r.Runtimes[0], "nokoslow") || globalAsserted(&r.Runtimes[1], "nokoslow"))
	return nil
}

// Dialogue is the character dialogue playing, nil when none: the game draws its
// portraits and text.
func (r *RoundRunner) Dialogue() *round.Dialogue { return r.dialogue.d }

// DialoguePlayers are the slots the dialogue playing speaks of.
func (r *RoundRunner) DialoguePlayers() DialoguePlayers { return r.dialogue.players }

// DialogueTags are the tags the dialogue came to in the last Step, in the order they act: the host shows the
// portraits and the names they ask for and plays the sounds. The slice is the runner's, valid until the next Step.
func (r *RoundRunner) DialogueTags() []DialogueTag { return r.dialogue.tags }

func (r *RoundRunner) dialoguePlayers() []dialoguePlayer {
	players := make([]dialoguePlayer, len(r.Runtimes))
	for i := range players {
		players[i] = dialoguePlayer{present: true, program: &r.Programs[i], runtime: &r.Runtimes[i], state: &r.State.Fighters[i]}
	}
	return players
}

// DialogueHidesBars reports the lifebars hidden by a Dialogue controller's hidebars,
// from the tick the controller ran until the dialogue is over.
func (r *RoundRunner) DialogueHidesBars() bool {
	return r.dialogue.hidesBars(r.timings, r.dialoguePlayers())
}

// tellCalls gives clock what the fighters assert of skipRoundDisplay and skipFightDisplay.
func (r *RoundRunner) tellCalls(clock *round.Clock) {
	skipRound, skipFight := false, false
	for i := range r.Runtimes {
		roundCall, fightCall := CallsSkipped(&r.Runtimes[i])
		skipRound, skipFight = skipRound || roundCall, skipFight || fightCall
	}
	clock.SkipCalls(skipRound, skipFight)
}

// InFightAfterStep reports whether the coming Step leaves the clock in the
// fight (RoundState 2), the state its inputs and an AI's choices are judged on:
// the clock's step on a copy, with what the fighters assert now.
func (r *RoundRunner) InFightAfterStep() bool {
	next := *r.Clock
	r.tellCalls(&next)
	intro := IntroAsserted(&r.Runtimes[0]) || IntroAsserted(&r.Runtimes[1])
	settled := Settled(&r.Runtimes[0]) && Settled(&r.Runtimes[1])
	next.Step(intro, r.Decided.Outcome != round.OutcomeNone, settled)
	return next.State() == 2
}

// stepTimer takes a tick off the round's time before the clock steps, and decides the round when none is
// left: the clock then leaves the fight in this very tick (stepRoundState, v1.0.0, system.go:3316-3330). Counting the tick
// and deciding at 0 are two questions: a round whose time was set to 0 is decided in every step of the fight, a
// TimerFreeze or a pause that holds the count included (system.go:3318-3326, 3549).
func (r *RoundRunner) stepTimer() (timeUp bool) {
	intro := IntroAsserted(&r.Runtimes[0]) || IntroAsserted(&r.Runtimes[1])
	settled := Settled(&r.Runtimes[0]) && Settled(&r.Runtimes[1])
	if !timeCounts(*r.Clock, intro, r.Decided.Outcome != round.OutcomeNone, settled) {
		return false
	}
	if !r.timeHeld() {
		r.Fight.Round++
		if r.State.RoundTimer > 0 {
			r.State.RoundTimer--
		}
	}
	if !timeIsUp(r.roundTimer, r.State.RoundTimer, r.Decided) {
		return false
	}
	teams := teamStateWithLives(r.State, r.Runtimes[:])
	r.latch(round.CheckTeamOutcome(&teams))
	return true
}

// timeIsUp tells that a timed round whose time left is 0 has no decision yet: v1.0.0 decides the time over whenever curRoundTime
// is 0 in the fight (system.go:3549), which the count of the clock is not the only way to reach (a RoundTimeSet, a RoundTimeAdd).
func timeIsUp(roundTimer, left int, decided round.RoundResult) bool {
	return roundTimer > 0 && left <= 0 && decided.Outcome == round.OutcomeNone
}

// timeHeld is whether the round's time stands still, asked before the tick is played: Ikemen GO counts it before the
// pauses step (action, v1.0.0, system.go:2806, 2837-2851), so a pause asked for in the last tick has not started, and
// one the last tick was played under still holds it.
func (r *RoundRunner) timeHeld() bool {
	return r.Last.paused || globalAsserted(&r.Runtimes[0], "timerfreeze") || globalAsserted(&r.Runtimes[1], "timerfreeze")
}

// decideAgain is the round's decision taken again before the clock steps, as Ikemen GO does until over.hittime has
// passed (round.Clock.CheckAgain): a KO of the step after replaces the end of the time, and a life lost since then
// changes the winner on time.
func (r *RoundRunner) decideAgain() (resumed bool) {
	if r.Decided.Outcome == round.OutcomeNone {
		return false
	}
	teams := teamStateWithLives(r.State, r.Runtimes[:])
	result, ok := r.Clock.CheckAgain(&teams, r.roundTimer <= 0, r.Decided)
	if !ok {
		return false
	}
	if result.Outcome == round.OutcomeNone {
		r.pacer.Hold()
		r.record.seeKnockOuts(&teams)
	} else {
		runtimes := [match.MaxPlayers]FighterRuntime{r.Runtimes[0], r.Runtimes[1]}
		r.record.decide(result, &teams, &runtimes, r.ClutchThreshold)
	}
	r.Decided = result
	if r.roundTimer > 0 && r.State.RoundTimer <= 0 {
		r.pacer.Cancel()
	}
	return result.Outcome == round.OutcomeNone
}

// timeCounts reports that the step the clock is about to make is one of the fight: the one that starts it, those
// in it, and the one that leaves it once a KO decided the round.
func timeCounts(clock round.Clock, intro, decided, settled bool) bool {
	if clock.DialogueHeld() {
		return false
	}
	clock.Step(intro, decided, settled)
	return clock.State() == 2 || clock.LeftFight()
}

func (r *RoundRunner) stepClock() error {
	intro := IntroAsserted(&r.Runtimes[0]) || IntroAsserted(&r.Runtimes[1])
	settled := Settled(&r.Runtimes[0]) && Settled(&r.Runtimes[1])
	event := r.Clock.Step(intro, r.Decided.Outcome != round.OutcomeNone, settled)
	if r.Clock.TakesControl() {
		for i := range r.Runtimes {
			r.Runtimes[i].Context.Ctrl = false
		}
	}
	switch event {
	case round.EventIntroEnd:
		ResetPositions(&r.State, &r.Runtimes, r.starts)
	case round.EventFightStart:
		return StartFight(r.Programs, &r.State, &r.Runtimes)
	case round.EventIntroEndAndFightStart:
		ResetPositions(&r.State, &r.Runtimes, r.starts)
		return StartFight(r.Programs, &r.State, &r.Runtimes)
	case round.EventPoses:
		return EnterPoses(r.Programs, &r.State, &r.Runtimes, r.Decided)
	case round.EventRoundOver:
		r.Over = true
	}
	return nil
}

// roundProgressOf is the round's progress a tick gives its fighters: the
// clock's RoundState, the result so far, and whether it ends the match.
func roundProgressOf(clock *round.Clock, decided round.RoundResult, record *roundRecord, endsMatch func(round.RoundResult) bool) RoundProgress {
	// The fighters read the last decision of the round, which stays when it no longer holds.
	win := record.kindOf(record.result)
	progress := RoundProgress{State: clock.State(), Result: record.result, Perfect: win.perfect, Clutch: win.clutch, Special: win.special, Hyper: win.hyper, NoDamage: clock.NoDamage(), Ended: clock.Ended()}
	// The step that leaves the fight still counts as fight time (v1.0.0, system.go:3316-3323).
	progress.CountsTime = clock.LeftFight()
	progress.DialogueHeld = clock.DialogueHeld()
	if endsMatch != nil && clock.Won() {
		progress.MatchOver = decided.Outcome != round.OutcomeNone && endsMatch(decided)
	}
	return progress
}

// countConsecutiveWins counts in streak the round that progress has just added to the wins before it, once: the round
// lost ends the loser's, the match won without losing a round adds one to the winner's (stepRoundState, v1.0.0,
// system.go:3331-3349); a draw both sides win ends both. It gives progress the result.
func countConsecutiveWins(streak *[2]int, counted *bool, before [2]int, progress *RoundProgress) {
	if !*counted && progress.Wins != before {
		*counted = true
		for side := range streak {
			if progress.Wins[1-side] > before[1-side] {
				streak[side] = 0
			} else if progress.MatchOver && progress.Wins[1-side] == 0 {
				streak[side]++
			}
		}
	}
	progress.ConsecutiveWins = *streak
}

// roundTickConfig is cfg for tick number tick of a round in the given
// progress, with the default combo window when cfg has none.
func roundTickConfig(cfg TickConfig, tick int, progress *RoundProgress) TickConfig {
	cfg.Tick, cfg.Round = tick, progress
	if cfg.ComboWindow == 0 {
		cfg.ComboWindow = DefaultComboWindow
	}
	return cfg
}

// FightTime counts the ticks of fight, pauses left out: those of the round (curPlayTime, v1.0.0, system.go:3316-3323) and
// of the rounds before it (timerRounds).
type FightTime struct{ Round, Before int }

// tell adds the times to what the fighters read of the match.
func (f FightTime) tell(info *evaluator.MatchInfo) {
	info.TimePlayed = f.Round
	info.TimeTotal += f.Before + f.Round
}

func (f *FightTime) nextRound() { f.Round, f.Before = 0, f.Before+f.Round }

// latch records the round's decision and the kind of the win.
func (r *RoundRunner) latch(result round.RoundResult) {
	r.Decided = result
	teams := teamStateWithLives(r.State, r.Runtimes[:])
	runtimes := [match.MaxPlayers]FighterRuntime{r.Runtimes[0], r.Runtimes[1]}
	r.record.decide(result, &teams, &runtimes, r.ClutchThreshold)
}

// koOutcome is a round decided by a KO, the only one the slow motion follows (system.go:3253).
func koOutcome(o round.Outcome) bool {
	return o == round.OutcomeKO || o == round.OutcomeDoubleKO
}

// SlowTime is how many ticks of the slow motion of a KO are left.
func (r *RoundRunner) SlowTime() int { return r.pacer.SlowTime() }
