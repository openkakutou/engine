package differential

import (
	"fmt"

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
	sides, err := teamSetups(m, referenceDir)
	if err != nil {
		return nil, err
	}
	runner, err := engine.NewTeamRunner(sides, match.DefaultTeamOptions(), roundTimer(m), m.Timings.round(), m.Seed)
	if err != nil {
		return nil, err
	}
	runner.EndsMatch = func(round.RoundResult) bool { return true }
	bounds := stage.StageBoundaries{Left: m.LeftBound, Right: m.RightBound}

	camera := xCamera{stage: m.Camera}
	drawForMusic(m, &runner.Match.State.RandSeed)
	frames := make([]Frame, 0, len(m.Script))
	matchOver := false
	line := 0
	for tick := 1; line < len(m.Script) && !matchOver; tick++ {
		matchOver = runner.Over
		runner.Over = false
		var inputs [match.MaxPlayers]input.TickInput
		copy(inputs[:], m.Script[line][:])
		if err := runner.Step(inputs, engine.TickConfig{Bounds: &bounds, HomeSide: 1, Screen: camera.screen(), Camera: camera.view(), FollowCamera: func(targets [match.MaxPlayers]engine.CameraTarget) [2]float64 {
			camera.follow(targets)
			return camera.screen()
		}}); err != nil {
			return nil, fmt.Errorf("tick %d: %w", tick, err)
		}
		line += runner.Frames
		if line > len(m.Script) {
			break // the replay ends inside this tick, which the recording lacks
		}
		frames = append(frames, teamSnapshot(tick, runner))
	}
	return frames, nil
}

// teamSetups builds the two sides: member i of a side is player 2i+1+side.
// Ikemen GO loads tag.zss and common.cmd for every character of a Tag match
// (their code acts only in the Tag mode); here a match with a Tag side loads
// them for the four.
func teamSetups(m Match, referenceDir string) ([2]engine.TeamSetup, error) {
	var sides [2]engine.TeamSetup
	modes := m.TModes()
	load := programLoader(engine.LoadFighterProgram)
	if modes[0] == tmodeTag || modes[1] == tmodeTag {
		load = engine.LoadTagFighterProgram
	}
	defs, xs := m.Characters(), m.StartXs()
	for side := range sides {
		mode := match.TeamSimul
		if modes[side] == tmodeTag {
			mode = match.TeamTag
		}
		sides[side].Team = match.Team{Mode: mode, Size: teamSize}
		for member := 0; member < teamSize; member++ {
			player := member*2 + side
			prog, err := loadProgram(m, defs[player], referenceDir, load)
			if err != nil {
				return sides, err
			}
			start := startingFighter(prog, match.Side(side), xs[player])
			// Ikemen GO's Simul.LoseOnKO (default on) ends the round on the
			// knockout of one human-controlled member (system.go:3586-3591).
			fighter := engine.TeamMember{Program: prog, Start: start, LoseOnKO: mode == match.TeamSimul}
			sides[side].Members = append(sides[side].Members, fighter)
		}
	}
	return sides, nil
}

// teamSnapshot is the frame after a tick: every present slot, in player order.
func teamSnapshot(tick int, runner *engine.TeamRunner) Frame {
	frame := Frame{Tick: tick, RoundState: runner.Clock.State()}
	for slot := 0; slot < match.MaxPlayers; slot++ {
		if runner.Match.State.IsPresent(slot) {
			frame.P = append(frame.P, FighterOf(runner.Match.Runtimes[slot].Context))
		}
	}
	return frame
}
