package engine

import (
	"fmt"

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
// field at the start, in member order (see match.NewTeamState).
type TeamSetup struct {
	Team    match.Team
	Members []TeamMember
}

// TeamRunner is RoundRunner for a team match: it plays a round the same way,
// with the same clock, but over every present slot and decided by
// round.CheckTeamOutcome.
type TeamRunner struct {
	Match TeamMatch
	Clock *round.Clock
	// Decided is the round's result, latched the first tick TickTeams decides it.
	Decided round.RoundResult
	// Over is set when the clock ends the round: Step then fails.
	Over bool
	// EndsMatch tells whether a decided round ends the match (the fighters
	// see it as RoundProgress.MatchOver); nil means it never does.
	EndsMatch func(round.RoundResult) bool
	// Last is the last Step's tick result, kept until the next Step.
	Last TeamTickResult

	sides      [2]TeamSetup
	options    match.TeamOptions
	roundTimer int
	timings    round.Timings
	tick       int
}

// NewTeamRunner starts round 1 of a team match: each member at its starting
// state (NewRoundRuntime) with its life max from the team options, a timer of
// roundTimer ticks and the match's random seed. It returns an error if a
// team, its members, or a member's program is invalid.
func NewTeamRunner(sides [2]TeamSetup, options match.TeamOptions, roundTimer int, timings round.Timings, seed int32) (*TeamRunner, error) {
	r := &TeamRunner{sides: sides, options: options, roundTimer: roundTimer, timings: timings}
	if err := r.start(1, seed); err != nil {
		return nil, err
	}
	return r, nil
}

// NextRound starts the next round: every member back at its starting state
// with its life at its max (system.go:4460-4479), a fresh clock, the random
// seed where the last round left it and each member's power as the last round
// left it: only round 1 starts the power from 0 (system.go:4425-4435). The
// standby of the members, their order and the leaders stay as the last round
// left them: Ikemen GO resets only the teamLeader, at the first round
// (script.go:3149), and keeps flags and memberNo (char.go:6460-6461).
func (r *TeamRunner) NextRound() error {
	var power [match.MaxPlayers]int
	for slot := range power {
		power[slot] = r.Match.State.Fighters[slot].Power
	}
	last := r.Match.State
	if err := r.start(last.Round+1, last.RandSeed); err != nil {
		return err
	}
	r.Match.State.Standby, r.Match.State.MemberNo, r.Match.State.Leader = last.Standby, last.MemberNo, last.Leader
	for slot := range power {
		if r.Match.State.IsPresent(slot) {
			r.Match.State.Fighters[slot].Power = power[slot]
			r.Match.Runtimes[slot].Context.Power = power[slot]
		}
	}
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
			base[slot] = m.Start.Health
			if m.LoseOnKO {
				state.LoseOnKO |= 1 << slot
			}
		}
	}
	state.Options, state.RandSeed = r.options, seed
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
	r.Match, r.Clock, r.Decided, r.Over, r.Last, r.tick = m, round.NewClock(r.timings), round.RoundResult{}, false, TeamTickResult{}, 0
	return nil
}

// Step plays one tick as RoundRunner.Step does, over every present slot.
func (r *TeamRunner) Step(in [match.MaxPlayers]input.TickInput, cfg TickConfig) error {
	if r.Over {
		return fmt.Errorf("engine: the round is over")
	}
	r.tick++
	if r.Clock.InputWait() {
		in = [match.MaxPlayers]input.TickInput{}
	}
	progress := roundProgressOf(r.Clock, r.Decided, r.EndsMatch)
	cfg = roundTickConfig(cfg, r.tick, &progress)
	res, err := TickTeams(&r.Match, &in, cfg)
	if err != nil {
		return err
	}
	r.Last = res
	if res.Round.Outcome != round.OutcomeNone && r.Decided.Outcome == round.OutcomeNone {
		r.Decided = res.Round
	}
	return r.stepClock()
}

func (r *TeamRunner) stepClock() error {
	m := &r.Match
	intro, settled := false, true
	for slot := 0; slot < match.MaxPlayers; slot++ {
		if !m.State.IsPresent(slot) {
			continue
		}
		intro = intro || IntroAsserted(&m.Runtimes[slot])
		settled = settled && (m.State.IsStandby(slot) || Settled(&m.Runtimes[slot]))
	}
	switch r.Clock.Step(intro, r.Decided.Outcome != round.OutcomeNone, settled) {
	case round.EventFightStart:
		return r.eachActive(func(slot int) error {
			return startFighter(m.Programs[slot], &m.Runtimes[slot], &m.State.Fighters[slot])
		})
	case round.EventPoses:
		return r.eachActive(func(slot int) error {
			return poseFighter(m.Programs[slot], &m.Runtimes[slot], &m.State.Fighters[slot], match.SideOfSlot(slot), r.Decided)
		})
	case round.EventRoundOver:
		r.Over = true
	}
	return nil
}

// eachActive calls do for every present slot not on standby: Ikemen GO's
// activelyFighting (char.go:5559-5565) gives control, win and lose poses and
// the wait for them only to those.
func (r *TeamRunner) eachActive(do func(slot int) error) error {
	for slot := 0; slot < match.MaxPlayers; slot++ {
		if !r.Match.State.IsPresent(slot) || r.Match.State.IsStandby(slot) {
			continue
		}
		if err := do(slot); err != nil {
			return err
		}
	}
	return nil
}
