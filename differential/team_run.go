package differential

import (
	"fmt"
	"maps"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/stage"
)

// teamSize is the members of a side in a team match: P1 and P3, P2 and P4.
const teamSize = 2

// runTeamEngine is RunEngine for a team match: the four players go through
// engine.TeamRunner, slot i being player i+1.
func runTeamEngine(m Match, referenceDir string) ([]Frame, error) {
	sides, sounds, err := teamSetups(m, referenceDir)
	if err != nil {
		return nil, err
	}
	runner, err := engine.NewTeamRunner(sides, match.DefaultTeamOptions(), roundTimer(m), m.Timings.round(), m.Seed)
	if err != nil {
		return nil, err
	}
	// A Turns side plays on with its next member (the runner knows when none is left).
	turns := m.TMode1 == tmodeTurns || m.TMode2 == tmodeTurns
	runner.EndsMatch = func(round.RoundResult) bool { return !turns }
	bounds := stage.StageBoundaries{Left: m.LeftBound, Right: m.RightBound}

	camera := matchCamera{stage: m.Camera}
	drawForMusic(m, &runner.Match.State.RandSeed)
	frames := make([]Frame, 0, len(m.Script))
	matchOver := false
	line := 0
	syncs := m.Syncs
	members := membersLeft(runner)
	for tick := 1; line < len(m.Script) && !matchOver; tick++ {
		if runner.Over {
			matchOver = !turns || runner.MembersLeft(match.SideP1) == 0 || runner.MembersLeft(match.SideP2) == 0
			runner.Over = false
			left := membersLeft(runner)
			changes := left < members
			members = left
			if !matchOver {
				if err := runner.NextRound(); err != nil {
					return nil, fmt.Errorf("tick %d: %w", tick, err)
				}
				camera = camera.nextRound()
				if changes && len(syncs) > 0 {
					// The next member is loaded: a new sequence of random numbers, the frames
					// after the sync line, and the ticks counted from 1 again.
					line, syncs, tick = syncs[0], syncs[1:], 1
					runner.Match.State.RandSeed = m.Seed
				}
			}
		}
		var inputs [match.MaxPlayers]input.TickInput
		waitsForSync := len(syncs) > 0 && line >= syncs[0]
		if !waitsForSync {
			copy(inputs[:], m.Script[line][:])
		}
		if err := runner.Step(inputs, engine.TickConfig{Ikemen100Bugs: m.onV100(), Bounds: &bounds, HomeSide: 1, ViewLimits: camera.limits(), Screen: camera.screen(), Camera: camera.view(), FollowCamera: func(targets [match.MaxPlayers]engine.CameraTarget) [2]float64 {
			camera.follow(targets)
			return camera.screen()
		}}); err != nil {
			return nil, fmt.Errorf("tick %d: %w", tick, err)
		}
		if !waitsForSync {
			line += runner.Frames
		}
		if line > len(m.Script) {
			break // the replay ends inside this tick, which the recording lacks
		}
		frames = append(frames, teamFrame(tick, runner, sounds, matchOver))
	}
	return frames, nil
}

// membersLeft counts the members of both sides that can still fight.
func membersLeft(runner *engine.TeamRunner) int {
	return runner.MembersLeft(match.SideP1) + runner.MembersLeft(match.SideP2)
}

// teamModes are the engine's modes of match.json's names.
var teamModes = map[string]match.TeamMode{tmodeSimul: match.TeamSimul, tmodeTag: match.TeamTag, tmodeTurns: match.TeamTurns}

// teamSetups builds the two sides: member i of a side is player 2i+1+side.
// Ikemen GO loads tag.zss and common.cmd for every character of a Tag match
// (their code acts only in the Tag mode); here a match with a Tag side loads
// them for the four. With them come the sounds each player's character holds, in a
// Turns side those of its two members.
func teamSetups(m Match, referenceDir string) ([2]engine.TeamSetup, [match.MaxPlayers]map[soundID]bool, error) {
	var sides [2]engine.TeamSetup
	var sounds [match.MaxPlayers]map[soundID]bool
	for player := range sounds {
		sounds[player] = map[soundID]bool{}
	}
	modes := m.TModes()
	load := programLoader(engine.LoadFighterProgram)
	if modes[0] == tmodeTag || modes[1] == tmodeTag {
		load = engine.LoadTagFighterProgram
	}
	defs, xs := m.Characters(), m.StartXs()
	for side := range sides {
		mode := teamModes[modes[side]]
		sides[side].Team = match.Team{Mode: mode, Size: teamSize}
		for member := 0; member < teamSize; member++ {
			player := member*2 + side
			loaded, err := loadPlayer(m, defs[player], referenceDir, load)
			if err != nil {
				return sides, sounds, err
			}
			prog := loaded.program
			slot := player
			if mode == match.TeamTurns {
				slot = side
			}
			maps.Copy(sounds[slot], loaded.sounds)
			x := xs[player]
			if mode == match.TeamTurns {
				x = xs[side]
			}
			start := startingFighter(prog, match.Side(side), x)
			// Ikemen GO's Simul.LoseOnKO (default on) ends the round on the
			// knockout of one human-controlled member (system.go:3586-3591).
			fighter := engine.TeamMember{Program: prog, Start: start, LoseOnKO: mode == match.TeamSimul}
			if mode == match.TeamTurns && member > 0 {
				sides[side].Queue = append(sides[side].Queue, fighter)
				continue
			}
			sides[side].Members = append(sides[side].Members, fighter)
		}
	}
	return sides, sounds, nil
}

// teamFrame is the frame after a tick: every present slot, in player order. The one after the match's
// end has no Detail (duel.frame).
func teamFrame(tick int, runner *engine.TeamRunner, sounds [match.MaxPlayers]map[soundID]bool, matchOver bool) Frame {
	frame := Frame{Tick: tick, RoundState: runner.Clock.State()}
	if !matchOver {
		frame.Detail = &Detail{}
	}
	for slot := 0; slot < match.MaxPlayers; slot++ {
		if runner.Match.State.IsPresent(slot) {
			runtime := &runner.Match.Runtimes[slot]
			frame.P = append(frame.P, FighterOf(runtime.Context))
			if matchOver {
				continue
			}
			playerDetail{player: len(frame.P), runtime: runtime, sounds: runner.Last.Sounds[slot], held: sounds[slot]}.addTo(frame.Detail)
		}
	}
	return frame
}
