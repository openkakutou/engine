package engine

import (
	"fmt"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// TeamMatch is a match with several fighters per side, played tick by tick
// through TickTeams: the match state and, for each slot of it, the fighter's
// program and runtime (slot i is player number i+1, see match.TeamState).
type TeamMatch struct {
	State    match.TeamState
	Programs [match.MaxPlayers]FighterProgram
	Runtimes [match.MaxPlayers]FighterRuntime
}

// TeamTickResult is the outcome of one TickTeams call, indexed by slot like
// the match: the match state and each fighter's sounds and warnings of the
// tick. The runtimes are updated in place (their events, projectiles,
// helpers and explods are on them).
type TeamTickResult struct {
	State match.TeamState
	// Round is the round's result when this tick decides it: CheckTeamOutcome
	// in the fight (RoundState 2), none in a tick of an untimed round that
	// would end on time.
	Round round.RoundResult
	// FightTime is whether this tick counted as fight time, as TickResult.FightTime.
	FightTime bool
	// IntrosSkipped is whether a TeamRunner skipped the intros at the end of this tick, as TickResult.IntrosSkipped.
	IntrosSkipped bool
	// paused is whether a pause or a super pause ran in this tick.
	paused   bool
	Sounds   [match.MaxPlayers][]evaluator.SoundEvent
	Warnings [match.MaxPlayers][]string
}

// TickTeams advances a team match one tick: every fighter on the field steps,
// in Ikemen GO's run order (attacking fighters first, then the idle ones, a tie
// going to the lower player number), then the fighters push, hit and are hit as Tick does for two, each
// fighter against every enemy and no teammate. m.State and m.Runtimes are
// updated in place.
//
// shortcut: the helpers run after the players, in player-number order, not in
// the run order they share with the players (char.go:14012-14063).
//
// It returns an error if a side has no fighter on the field or a fighter's
// tick fails.
func TickTeams(m *TeamMatch, inputs *[match.MaxPlayers]input.TickInput, cfg TickConfig) (TeamTickResult, error) {
	var onField [2]bool
	for slot := 0; slot < match.MaxPlayers; slot++ {
		if m.State.IsPresent(slot) {
			onField[match.SideOfSlot(slot)] = true
		}
	}
	for side, ok := range onField {
		if !ok {
			return TeamTickResult{}, fmt.Errorf("engine: TickTeams: side %v has no fighter on the field", match.Side(side))
		}
	}
	out, err := tickSlots(m.State, &m.Programs, &m.Runtimes, inputs, cfg)
	if err != nil {
		return TeamTickResult{}, err
	}
	m.State = out.State
	result := TeamTickResult{State: out.State, FightTime: out.FightTime, paused: out.Paused, Sounds: out.Sounds, Warnings: out.Warnings}
	if out.Fighting {
		present := withPresentLifeMax(out.State, &m.Runtimes)
		result.Round = withoutTimeout(round.CheckTeamOutcome(&present), out.Untimed)
	}
	return result, nil
}

// teamStateOf is a one-on-one match as the two first slots of a TeamState.
func teamStateOf(ms match.MatchState) match.TeamState {
	ts := match.TeamState{
		Round:       ms.Round,
		RoundTimer:  ms.RoundTimer,
		Teams:       [2]match.Team{{Mode: match.TeamSingle, Size: 1}, {Mode: match.TeamSingle, Size: 1}},
		Present:     0b11,
		RandSeed:    ms.RandSeed,
		PauseTime:   ms.PauseTime,
		SuperTime:   ms.SuperTime,
		SuperDarken: ms.SuperDarken,

		SuperBrightness:    ms.SuperBrightness,
		PauseEndCmdBufTime: ms.PauseEndCmdBufTime,
		SuperEndCmdBufTime: ms.SuperEndCmdBufTime,
		HelpersMade:        ms.HelpersMade,
		Score:              ms.Score,
		ScoreBefore:        ms.ScoreBefore,
		BGPalFX:            ms.BGPalFX,
		SpecialFlags:       ms.SpecialFlags,
	}
	ts.Fighters[match.SideP1], ts.Fighters[match.SideP2] = ms.Fighters[match.SideP1], ms.Fighters[match.SideP2]
	return ts
}

// teamStateWithLives is teamStateOf with the most life of each fighter, which the end of a round compares.
func teamStateWithLives(ms match.MatchState, runtimes []FighterRuntime) match.TeamState {
	ts := teamStateOf(ms)
	for slot := range 2 {
		ts.LifeMax[slot] = runtimes[slot].Context.MaxLife()
	}
	return ts
}

// matchStateOf is the one-on-one match in the two first slots of ts.
func matchStateOf(ts match.TeamState) match.MatchState {
	return match.MatchState{
		Round:       ts.Round,
		RoundTimer:  ts.RoundTimer,
		Fighters:    [2]match.FighterState{ts.Fighters[match.SideP1], ts.Fighters[match.SideP2]},
		RandSeed:    ts.RandSeed,
		PauseTime:   ts.PauseTime,
		SuperTime:   ts.SuperTime,
		SuperDarken: ts.SuperDarken,

		SuperBrightness:    ts.SuperBrightness,
		PauseEndCmdBufTime: ts.PauseEndCmdBufTime,
		SuperEndCmdBufTime: ts.SuperEndCmdBufTime,
		HelpersMade:        ts.HelpersMade,
		Score:              ts.Score,
		ScoreBefore:        ts.ScoreBefore,
		BGPalFX:            ts.BGPalFX,
		SpecialFlags:       ts.SpecialFlags,
	}
}

// withPresentLifeMax is state with the life max each present fighter has now (Context.LifeMax), which the score at the
// end of the time divides by (v1.0.0, system.go:3559): state.LifeMax is the one the round started with.
func withPresentLifeMax(state match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime) match.TeamState {
	for slot := range match.MaxPlayers {
		if state.IsPresent(slot) && runtimes[slot].Context.LifeMax > 0 {
			state.LifeMax[slot] = runtimes[slot].Context.LifeMax
		}
	}
	return state
}
