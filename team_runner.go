package engine

import (
	"fmt"
	"slices"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// TeamMember is one fighter of a side at a round's start: its program, its
// starting state (Health is its character's life, from which the team options
// derive its life max) and whether its knockout alone loses the round for its
// side (TeamState.LoseOnKO).
type TeamMember struct {
	Program  FighterProgram
	Start    match.FighterState
	LoseOnKO bool
}

// TeamSetup is one side of a team round: its team and the members on the
// field at the start, in member order (see match.NewTeamState). A Turns side
// has one member on the field, the first of its team, and Queue holds the
// others in the order they come in: Team.Size is 1 plus the length of Queue.
// A side of any other mode has no Queue.
type TeamSetup struct {
	Team    match.Team
	Members []TeamMember
	Queue   []TeamMember
}

// TeamRunner is RoundRunner for a team match: it plays a round the same way,
// with the same clock, but over every present slot and decided by
// round.CheckTeamOutcome.
type TeamRunner struct {
	Match TeamMatch
	Clock *round.Clock
	// Decided is the round's result, from the first tick that decides it (see RoundRunner.Decided).
	Decided round.RoundResult
	// Over is set when the clock ends the round: Step then fails.
	Over bool
	// EndsMatch tells whether a decided round ends the match (the fighters
	// see it as RoundProgress.MatchOver); nil means it never does.
	EndsMatch func(round.RoundResult) bool
	// ConsecutiveWins are the matches each side has won in a row (see RoundRunner).
	ConsecutiveWins [2]int
	winCounted      bool
	// ClutchThreshold is the lifebar's clutch.threshold (see RoundRunner).
	ClutchThreshold int
	// Last is the last Step's tick result, kept until the next Step.
	Last TeamTickResult

	sides      [2]TeamSetup
	starts     [match.MaxPlayers]match.FighterState
	retired    [2]int
	joined     evaluator.JoinOrder // who came in after the start, in order (TeamState.Joined)
	options    match.TeamOptions
	roundTimer int
	// Fight is RoundRunner.Fight.
	Fight    FightTime
	timings  round.Timings
	dialogue dialogueRun
	perfect  bool
	record   roundRecord
	// tick is the match's, or in a Turns match the ticks since the last member came in; roundStart is tick as
	// the round started.
	tick, roundStart int
	// Before counts the rounds of the match before this one (see RoundRunner.Before).
	Before round.Progress
	// Frames is the number of frames the last Step takes (see RoundRunner.Frames).
	Frames int
	// FadeFrames is the number of frames since the round's fade out started, -1 before it (see RoundRunner).
	FadeFrames int
	pacer      round.Pacer
	extra      int
}

// NewTeamRunner starts round 1 of a team match: each member at its starting
// state (NewRoundRuntime) with its life max from the team options, a timer of
// roundTimer ticks and the match's random seed. It returns an error if a
// team, its members (the queue of a Turns side too), or a member's program is
// invalid.
func NewTeamRunner(sides [2]TeamSetup, options match.TeamOptions, roundTimer int, timings round.Timings, seed int32) (*TeamRunner, error) {
	for side := range sides {
		// The runner takes the members' slices over: it replaces the first
		// of a Turns side as the members come in.
		sides[side].Members = slices.Clone(sides[side].Members)
		if err := checkQueue(sides[side]); err != nil {
			return nil, fmt.Errorf("engine: NewTeamRunner: side %v: %w", match.Side(side), err)
		}
	}
	r := &TeamRunner{ClutchThreshold: DefaultClutchThreshold, Before: round.Progress{MaxDraws: round.DefaultMaxDraws}, FadeFrames: -1, sides: sides, options: options, roundTimer: roundTimer, timings: timings}
	if err := r.start(1, seed); err != nil {
		return nil, err
	}
	return r, nil
}

// checkQueue checks the queue of a side: only a Turns side has one, and its
// size counts it; each member of it must start a round.
func checkQueue(setup TeamSetup) error {
	if setup.Team.Mode != match.TeamTurns {
		if len(setup.Queue) != 0 {
			return fmt.Errorf("a queue of %d members on a team of mode %d, only Turns has one", len(setup.Queue), setup.Team.Mode)
		}
		return nil
	}
	if setup.Team.Size != 1+len(setup.Queue) {
		return fmt.Errorf("turns team of size %d, with a queue of %d members, want a size of 1 plus the queue", setup.Team.Size, len(setup.Queue))
	}
	for i, m := range setup.Queue {
		if _, err := m.Program.NewRoundRuntime(m.Start); err != nil {
			return fmt.Errorf("queue member %d: %w", i, err)
		}
	}
	return nil
}

// MembersLeft is the members of a side that can still fight: all of them but
// for a Turns side, whose count is the queue plus the member on the field
// unless it has lost the decided round (it leaves at NextRound). A Turns side
// at 0 has lost the match.
func (r *TeamRunner) MembersLeft(side match.Side) int {
	setup := r.sides[side]
	if setup.Team.Mode != match.TeamTurns {
		return setup.Team.Size
	}
	left := len(setup.Queue)
	if !r.turnsSideLost(side) {
		left++
	}
	return left
}

// MemberOnField is the place, from 0 in the side's order, of the member a
// Turns side has on the field; 0 for a side of another mode.
func (r *TeamRunner) MemberOnField(side match.Side) int {
	return r.retired[side]
}

// TurnsMatchWins is the round wins that win the match against a Turns side,
// the number of its members (external/script/main.lua:1131-1145); ok is false
// when the other side is not Turns, whose wins the caller gives from its
// options.
func (r *TeamRunner) TurnsMatchWins(side match.Side) (wins int, ok bool) {
	enemy := r.sides[side^1].Team
	return enemy.Size, enemy.Mode == match.TeamTurns
}

// turnsSideLost reports a Turns side that lost the decided round, by KO or on
// time: its member leaves for the next one of its queue, whether or not it is
// alive (effectiveLoss, system.go:3659-3670, 4480-4505). Both sides lose a
// drawn round the match no longer allows.
func (r *TeamRunner) turnsSideLost(side match.Side) bool {
	if r.sides[side].Team.Mode != match.TeamTurns {
		return false
	}
	return r.Decided.Winners(r.Before.Draws, r.Before.MaxDraws)[1-side]
}

// NextRound starts the next round: every member back at its starting state
// with its life at its max (system.go:4460-4479), a fresh clock, the random
// seed where the last round left it and each member's power as the last round
// left it: only round 1 starts the power from 0 (system.go:4425-4435). The
// standby of the members, their order and the leaders stay as the last round
// left them: Ikemen GO resets only the teamLeader, at the first round
// (script.go:3149), and keeps flags and memberNo (char.go:6460-6461).
//
// When a Turns side lost the decided round, its member leaves and the next of
// its queue comes in at its starting position with its life max and the power
// of the member that left, up to its power max (system.go:4417-4433,
// 6304-6320, 6450-6454), while the members of the other sides keep their life
// (system.go:4480-4505), or have it full again after a draw. It returns an
// error if such a side has no member left.
func (r *TeamRunner) NextRound() error {
	var power [match.MaxPlayers]int
	var health, redLife [match.MaxPlayers]int
	for slot := range power {
		power[slot] = r.Match.State.Fighters[slot].Power
		health[slot] = r.Match.State.Fighters[slot].Health
		redLife[slot] = r.Match.Runtimes[slot].Context.RedLife
	}
	last := r.Match.State
	var before [match.MaxPlayers]evaluator.Context
	for slot := range before {
		before[slot] = r.Match.Runtimes[slot].Context
	}
	var entering [2]bool
	changeover := false
	for side := range r.sides {
		if !r.turnsSideLost(match.Side(side)) {
			continue
		}
		if err := r.retireMember(match.Side(side)); err != nil {
			return err
		}
		entering[side], changeover = true, true
		r.joined[side] = uint8(r.retired[0] + r.retired[1])
	}
	drawn, tick, counted := r.Decided.IsDraw(), r.tick, r.Before.RecordRoundResult(r.Decided)
	if err := r.start(last.Round+1, last.RandSeed); err != nil {
		return err
	}
	r.Before, r.winCounted = counted, false
	r.Fight.nextRound()
	r.Match.State.Standby, r.Match.State.MemberNo, r.Match.State.Leader = last.Standby, last.MemberNo, last.Leader
	r.Match.State.TeamPower = last.TeamPower
	// The points of the round played go with those before it (system.go:4364).
	for side := range last.Score {
		r.Match.State.ScoreBefore[side] = last.ScoreBefore[side] + last.Score[side]
	}
	if !changeover {
		r.Match.State.HelpersMade, r.tick, r.roundStart = last.HelpersMade, tick, tick
	}
	for slot := range power {
		if !r.Match.State.IsPresent(slot) {
			continue
		}
		rt := &r.Match.Runtimes[slot]
		fighter := &r.Match.State.Fighters[slot]
		// Ikemen GO's max power mode is the match's, for the members that come in too (sys.maxPowerMode).
		rt.Context.MaxPowerMode = before[slot].MaxPowerMode
		if !entering[match.SideOfSlot(slot)] {
			keepBetweenRounds(&rt.Context, &before[slot])
		}
		r.keepLifeAndPowerMax(slot, &before[slot], changeover)
		fighter.Power = power[slot]
		if entering[match.SideOfSlot(slot)] {
			fighter.Power = min(power[slot], rt.Context.PowerMax())
		} else if changeover && !drawn {
			// Never starts knocked out: system.go:4490-4492 gives it 1 at least.
			fighter.Health = max(health[slot], 1)
			rt.Context.Health = fighter.Health
			// The red life of the member that stays goes on with it, and is not cut to its life max, which is
			// computed again: system.go:4324-4341 touches neither its life nor its red life.
			rt.Context.RedLife = max(redLife[slot], fighter.Health)
		}
		if r.Match.State.Options.PowerShare {
			side := fighter.Side
			if entering[side] {
				r.Match.State.TeamPower[side] = min(r.Match.State.TeamPower[side], rt.Context.PowerMax())
			}
			fighter.Power = r.Match.State.TeamPower[side]
		}
		rt.Context.Power = fighter.Power
	}
	return nil
}

// keepLifeAndPowerMax gives the member of slot, in its new round, the largest life it had: a round of the same match
// does not compute it again and fills the life up to it (v1.0.0, resetRound and runNextRound, system.go:2452-2560,
// 4357-4361). A Turns member coming in starts the match again for everyone on the field (runMatch, 4033), which
// computes the largest life of each again (SetupCharRoundStart, 4249-4300) and, for a team sharing its power, the
// power max (4231-4244).
func (r *TeamRunner) keepLifeAndPowerMax(slot int, before *evaluator.Context, changeover bool) {
	ctx := &r.Match.Runtimes[slot].Context
	if changeover {
		if r.Match.State.Options.PowerShare {
			ctx.PowerMaxModified = false
		}
		return
	}
	if before.LifeMax > 0 {
		startWithLifeMax(ctx, &r.Match.State.Fighters[slot], before.LifeMax)
	}
}

// Progress counts the rounds of the match, the one that is Over with those before it.
func (r *TeamRunner) Progress() round.Progress { return progressOf(r.Before, r.Decided, r.Over) }

// retireMember replaces the member of a Turns side on the field by the next
// of its queue, or returns an error when the queue is empty.
func (r *TeamRunner) retireMember(side match.Side) error {
	setup := &r.sides[side]
	if len(setup.Queue) == 0 {
		return fmt.Errorf("engine: NextRound: side %v has no member left", side)
	}
	setup.Members[0], setup.Queue = setup.Queue[0], setup.Queue[1:]
	r.retired[side]++
	return nil
}

func (r *TeamRunner) start(roundNo int, seed int32) error {
	var teams [2]match.Team
	var fighters []match.FighterState
	for side, setup := range r.sides {
		teams[side] = setup.Team
		for _, m := range setup.Members {
			f := m.Start
			f.Side = match.Side(side)
			fighters = append(fighters, f)
		}
	}
	state, err := match.NewTeamState(roundNo, r.roundTimer, teams, fighters...)
	if err != nil {
		return fmt.Errorf("engine: NewTeamRunner: %w", err)
	}
	// NewTeamState checked the members: each side has as many as its team
	// puts on the field, so the slots below exist.
	var base [match.MaxPlayers]int
	for side, setup := range r.sides {
		for member, m := range setup.Members {
			slot := member*2 + side
			r.starts[slot] = m.Start
			r.starts[slot].Side = match.Side(side)
			base[slot] = m.Start.Health
			if m.LoseOnKO {
				state.LoseOnKO |= 1 << slot
			}
		}
	}
	state.Options, state.RandSeed, state.Joined = r.options, seed, r.joined
	state.StartLife(base)
	m := TeamMatch{State: *state}
	for side, setup := range r.sides {
		for member, tm := range setup.Members {
			slot := member*2 + side
			rt, err := tm.Program.NewRoundRuntime(m.State.Fighters[slot])
			if err != nil {
				return fmt.Errorf("engine: NewTeamRunner: slot %d: %w", slot, err)
			}
			m.Programs[slot], m.Runtimes[slot] = tm.Program, rt
			m.State.Fighters[slot].StateNo = rt.Context.StateNo
		}
	}
	sharePowerMax(&m.State, &m.Runtimes)
	r.Match, r.Clock, r.Decided, r.record, r.Over, r.Last, r.tick, r.roundStart = m, round.NewClock(r.timings), round.RoundResult{}, roundRecord{}, false, TeamTickResult{}, 0, 0
	r.pacer.Stop()
	r.extra, r.Frames, r.FadeFrames = 0, 0, -1
	return nil
}

// Step plays one tick as RoundRunner.Step does, over every present slot: the
// clock first, then the fighters.
func (r *TeamRunner) Step(in [match.MaxPlayers]input.TickInput, cfg TickConfig) error {
	if r.Over {
		return fmt.Errorf("engine: the round is over")
	}
	r.tick++
	wasPlaying := r.dialogue.d.Active()
	r.dialogue.hold(r.Clock)
	pressed := false
	forbidden, notOver := false, false
	for slot := range match.MaxPlayers {
		if r.Match.State.IsPresent(slot) {
			pressed = pressed || anyButtonOf(in[slot])
			forbidden = forbidden || IntroSkipForbidden(&r.Match.Runtimes[slot])
			notOver = notOver || GlobalAsserted(&r.Match.Runtimes[slot], "roundnotover")
		}
	}
	r.tellCalls(r.Clock)
	r.Clock.SetPoseSkip(pressed, forbidden, notOver)
	r.Clock.CountFrames(r.extra)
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
	progress.MatchOver = progress.MatchOver || (r.Clock.Won() && r.turnsMatchLost())
	progress.Wins = progressOf(r.Before, r.Decided, r.Clock.Won()).Wins
	countConsecutiveWins(&r.ConsecutiveWins, &r.winCounted, r.Before.Wins, &progress)
	progress.TimerMax = r.roundTimer
	progress.TimeHeld = timeHeld || r.Fight.Round == counted
	timeOver := r.roundTimer > 0 && r.Match.State.RoundTimer <= 0
	progress.InputWait = timeOver || r.Clock.InputWait()
	progress.Start = r.roundStart
	cfg = roundTickConfig(cfg, r.tick, &progress)
	r.Fight.tell(&cfg.MatchInfo)
	cfg.Shown = r.pacer.Shown(r.timings.Slow)
	cfg.Frames = max(len(cfg.Shown), 1)
	res, err := TickTeams(&r.Match, &in, cfg)
	if err != nil {
		return err
	}
	r.Last = res
	latched := timeUp
	if timeUp {
		r.Last.Round = r.Decided
	}
	if res.Round.Outcome != round.OutcomeNone && r.Decided.Outcome == round.OutcomeNone {
		r.latch(res.Round)
		latched = true
	}
	intro, forbidden, pressed := false, false, false
	for slot := range match.MaxPlayers {
		if !r.Match.State.IsPresent(slot) {
			continue
		}
		intro = intro || IntroAsserted(&r.Match.Runtimes[slot])
		forbidden = forbidden || IntroSkipForbidden(&r.Match.Runtimes[slot])
		pressed = pressed || anyButtonOf(in[slot])
	}
	if r.Clock.SkipIntros(intro && !forbidden, pressed) {
		if err := r.skipIntros(); err != nil {
			return err
		}
		r.Last.IntrosSkipped = true
	}
	// The dialogue's tick comes after the round's action, the intro skip included
	// (runIntroSkip in action, system.go:2954; uiAction after it).
	r.dialogue.after(r.Clock, r.timings, r.Match.State.Round, in[:], r.dialoguePlayers(), &r.Match.State.RandSeed)
	playing := r.dialogue.d.Active()
	switch {
	case playing && !wasPlaying && latched:
		// Nothing is decided until a dialogue that has begun is over (see RoundRunner.Step).
		r.Decided, r.record, r.Last.Round = round.RoundResult{}, kept, round.RoundResult{}
	case wasPlaying && !playing && r.Decided.Outcome == round.OutcomeNone && r.Clock.State() == 2:
		state := withPresentLifeMax(r.Match.State, &r.Match.Runtimes)
		if decided := withoutTimeout(round.CheckTeamOutcome(&state), r.roundTimer <= 0); decided.Outcome != round.OutcomeNone {
			r.latch(decided)
			r.Last.Round = decided
			latched = true
		}
	}
	r.Frames, r.extra = r.pacer.Frames(r.timings.Slow, latched && koOutcome(r.Decided.Outcome), r.anyAsserted("nokoslow"))
	return nil
}

// DialogueHidesBars reports the lifebars hidden by a Dialogue controller's hidebars.
func (r *TeamRunner) DialogueHidesBars() bool {
	return r.dialogue.hidesBars(r.timings, r.dialoguePlayers())
}

// Dialogue is the character dialogue playing, nil when none.
func (r *TeamRunner) Dialogue() *round.Dialogue { return r.dialogue.d }

// DialoguePlayers are the slots the dialogue playing speaks of.
func (r *TeamRunner) DialoguePlayers() DialoguePlayers { return r.dialogue.players }

// DialogueTags are the tags the dialogue came to in the last Step, in the order they act: the host shows the
// portraits and the names they ask for and plays the sounds. The slice is the runner's, valid until the next Step.
func (r *TeamRunner) DialogueTags() []DialogueTag { return r.dialogue.tags }

func (r *TeamRunner) dialoguePlayers() []dialoguePlayer {
	players := make([]dialoguePlayer, match.MaxPlayers)
	for slot := range players {
		players[slot] = dialoguePlayer{
			present: r.Match.State.IsPresent(slot), standby: r.Match.State.IsStandby(slot),
			program: &r.Match.Programs[slot], runtime: &r.Match.Runtimes[slot], state: &r.Match.State.Fighters[slot],
		}
	}
	return players
}

// turnsMatchLost reports a Turns side that lost the decided round with no
// member left: the match is over (system.go:1715-1719 with the match wins of
// the enemy's number of members, main.lua:1131-1145).
func (r *TeamRunner) turnsMatchLost() bool {
	for side := range r.sides {
		if r.turnsSideLost(match.Side(side)) && r.MembersLeft(match.Side(side)) == 0 {
			return true
		}
	}
	return false
}

// tellCalls gives clock what the fighters assert of skipRoundDisplay and skipFightDisplay.
func (r *TeamRunner) tellCalls(clock *round.Clock) {
	skipRound, skipFight := false, false
	for slot := range match.MaxPlayers {
		if !r.Match.State.IsPresent(slot) {
			continue
		}
		roundCall, fightCall := CallsSkipped(&r.Match.Runtimes[slot])
		skipRound, skipFight = skipRound || roundCall, skipFight || fightCall
	}
	clock.SkipCalls(skipRound, skipFight)
}

// clockArguments is what the fighters tell the round clock before its step:
// whether one asserts intro, and whether every one on the field is at rest.
func (r *TeamRunner) clockArguments() (intro, settled bool) {
	m := &r.Match
	settled = true
	for slot := 0; slot < match.MaxPlayers; slot++ {
		if !m.State.IsPresent(slot) {
			continue
		}
		intro = intro || IntroAsserted(&m.Runtimes[slot])
		settled = settled && (!r.isActive(slot) || Settled(&m.Runtimes[slot]))
	}
	return intro, settled
}

// InFightAfterStep reports whether the coming Step leaves the clock in the
// fight (RoundState 2), as RoundRunner.InFightAfterStep does.
func (r *TeamRunner) InFightAfterStep() bool {
	next := *r.Clock
	r.tellCalls(&next)
	intro, settled := r.clockArguments()
	next.Step(intro, r.Decided.Outcome != round.OutcomeNone, settled)
	return next.State() == 2
}

// timeHeld is RoundRunner.timeHeld over every present slot.
func (r *TeamRunner) timeHeld() bool {
	return r.Last.paused || r.anyAsserted("timerfreeze")
}

// stepTimer is RoundRunner.stepTimer over every present slot.
func (r *TeamRunner) stepTimer() (timeUp bool) {
	state := &r.Match.State
	intro, settled := r.clockArguments()
	if !timeCounts(*r.Clock, intro, r.Decided.Outcome != round.OutcomeNone, settled) {
		return false
	}
	if !r.timeHeld() {
		r.Fight.Round++
		if state.RoundTimer > 0 {
			state.RoundTimer--
		}
	}
	if !timeIsUp(r.roundTimer, state.RoundTimer, r.Decided) {
		return false
	}
	decided := withPresentLifeMax(*state, &r.Match.Runtimes)
	r.latch(round.CheckTeamOutcome(&decided))
	return true
}

// decideAgain is RoundRunner.decideAgain over every present slot.
func (r *TeamRunner) decideAgain() (resumed bool) {
	if r.Decided.Outcome == round.OutcomeNone {
		return false
	}
	state := &r.Match.State
	present := withPresentLifeMax(*state, &r.Match.Runtimes)
	result, ok := r.Clock.CheckAgain(&present, r.roundTimer <= 0, r.Decided)
	if !ok {
		return false
	}
	if result.Outcome == round.OutcomeNone {
		r.pacer.Hold()
		r.record.seeKnockOuts(state)
	} else {
		r.record.decide(result, state, &r.Match.Runtimes, r.ClutchThreshold)
	}
	r.Decided = result
	if r.roundTimer > 0 && state.RoundTimer <= 0 {
		r.pacer.Cancel()
	}
	return result.Outcome == round.OutcomeNone
}

func (r *TeamRunner) stepClock() error {
	m := &r.Match
	intro, settled := r.clockArguments()
	event := r.Clock.Step(intro, r.Decided.Outcome != round.OutcomeNone, settled)
	if r.Clock.TakesControl() {
		for slot := range match.MaxPlayers {
			if m.State.IsPresent(slot) {
				m.Runtimes[slot].Context.Ctrl = false
			}
		}
	}
	switch event {
	case round.EventIntroEnd:
		r.resetPositions()
	case round.EventIntroEndAndFightStart:
		r.resetPositions()
		return r.startFighters()
	case round.EventFightStart:
		return r.startFighters()
	case round.EventPoses:
		return r.eachActive(func(slot int) error {
			return poseFighter(m.Programs[slot], &m.Runtimes[slot], &m.State.Fighters[slot], match.SideOfSlot(slot), r.Decided)
		})
	case round.EventRoundOver:
		r.Over = true
	}
	return nil
}

func (r *TeamRunner) startFighters() error {
	m := &r.Match
	return r.eachActive(func(slot int) error {
		return startFighter(m.Programs[slot], &m.Runtimes[slot], &m.State.Fighters[slot])
	})
}

// resetPositions puts every fighter that fights back at its starting place as
// the intros end (system.go:3345-3355).
func (r *TeamRunner) resetPositions() {
	m := &r.Match
	for slot := range match.MaxPlayers {
		if !r.isActive(slot) || m.Runtimes[slot].Context.Asserted.Has("nointroreset") {
			continue
		}
		placeAtStart(&m.Runtimes[slot].Context, r.starts[slot])
		m.State.Fighters[slot] = m.Runtimes[slot].Context.FighterState
	}
}

// skipIntros is the skip of the intros once the shutter has closed
// (runIntroSkip, system.go:2770-2788), for every present slot.
func (r *TeamRunner) skipIntros() error {
	m := &r.Match
	m.State.PauseTime, m.State.SuperTime, m.State.SuperDarken = 0, 0, false
	for slot := range match.MaxPlayers {
		if !m.State.IsPresent(slot) {
			continue
		}
		if err := skipFighterIntro(m.Programs[slot], &m.Runtimes[slot], &m.State.Fighters[slot], r.starts[slot]); err != nil {
			return err
		}
	}
	return nil
}

// isActive is Ikemen GO's activelyFighting (v1.0.0, char.go:5231-5236): a present fighter that is not on standby
// and belongs to a side.
func (r *TeamRunner) isActive(slot int) bool {
	state := &r.Match.State
	return state.IsPresent(slot) && !state.IsStandby(slot) && state.Fighters[slot].Side >= 0
}

// eachActive calls do for every active slot: control, win and lose poses and the wait for them are for those only
// (the match drill-neutral, tick 469).
func (r *TeamRunner) eachActive(do func(slot int) error) error {
	for slot := 0; slot < match.MaxPlayers; slot++ {
		if !r.isActive(slot) {
			continue
		}
		if err := do(slot); err != nil {
			return err
		}
	}
	return nil
}

// latch records the round's decision and the kind of the win.
func (r *TeamRunner) latch(result round.RoundResult) {
	r.Decided = result
	r.record.decide(result, &r.Match.State, &r.Match.Runtimes, r.ClutchThreshold)
}

// anyAsserted reports a fighter, or one of its helpers, asserting the global flag.
func (r *TeamRunner) anyAsserted(flag string) bool {
	for slot := range match.MaxPlayers {
		if r.Match.State.IsPresent(slot) && globalAsserted(&r.Match.Runtimes[slot], flag) {
			return true
		}
	}
	return false
}

// SlowTime is how many ticks of the slow motion of a KO are left.
func (r *TeamRunner) SlowTime() int { return r.pacer.SlowTime() }
