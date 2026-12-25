package samematch

import (
	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/stage"
)

const (
	computerLevel = 8
	computerSeed  = 1234
)

// ComputerMatch is a character against itself, both sides driven by the
// engine's computer (JamAI), round after round. It is what the cost of a tick
// is measured on and what two versions of the engine are compared on, so it
// plays any character of a collection without a script (docs/tick-cost.md).
type ComputerMatch struct {
	runner *engine.RoundRunner
	bounds stage.StageBoundaries
}

// NewComputerMatch loads the character at def, a path, with the common states
// of referenceDir.
func NewComputerMatch(def, referenceDir string) (*ComputerMatch, error) {
	prog, err := loadProgramFile(def, referenceDir, false)
	if err != nil {
		return nil, err
	}
	programs := [2]engine.FighterProgram{prog, prog}
	var starts [2]match.FighterState
	for i := range starts {
		starts[i] = startingFighter(prog, match.Side(i), startXs[i])
	}
	runner, err := engine.NewRoundRunner(programs, starts, roundTimer, round.DefaultTimings, computerSeed)
	if err != nil {
		return nil, err
	}
	m := &ComputerMatch{runner: runner, bounds: stage.StageBoundaries{Left: leftBound, Right: rightBound}}
	m.giveToComputer()
	return m, nil
}

func (m *ComputerMatch) giveToComputer() {
	for i := range m.runner.Runtimes {
		m.runner.Runtimes[i].Context.AILevel = computerLevel
		m.runner.Runtimes[i].JamAI = true
	}
}

// Step plays one tick, the first of the next round when the last is over.
func (m *ComputerMatch) Step() error {
	if m.runner.Over {
		if err := m.runner.NextRound(); err != nil {
			return err
		}
		m.giveToComputer()
	}
	return m.runner.Step([2]input.TickInput{}, engine.TickConfig{Bounds: &m.bounds})
}

// Digest is the digest of the whole state as the last Step left it.
func (m *ComputerMatch) Digest() uint32 { return Digest(m.runner) }
