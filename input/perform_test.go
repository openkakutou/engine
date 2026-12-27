package input

import (
	"testing"

	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/engine/v2/match"
)

// Each command as real .cmd files write them: what Perform holds must have the matcher
// recognize it, whichever way the fighter faces.
func TestPerform_IsRecognizedByTheMatcher(t *testing.T) {
	inputs := []string{
		"a", "a+b", "F, F", "B, B", "~D, DF, F, a", "~D, DF, F, D, DF, F, x+y", "~F, D, DF, z", "D, D, c",
		"~30$B, F, x", "~60D, $U, b", "/$D, a", "/F, x", "~B, DB, D, DF, F, y", "x, x, F, a, c", "~a", "~20x",
		"$D, $F, $D, $F, a+b", "~F, DF, D, DB, B, F, DF, D, DB, B, z",
	}
	for _, commandInput := range inputs {
		for _, facing := range []match.Facing{match.FacingRight, match.FacingLeft} {
			if !recognized(commandInput, facing) {
				t.Errorf("%q facing %v: what Perform holds is not recognized: %+v", commandInput, facing, Perform(commandInput))
			}
		}
	}
}

func TestPerform_IsNothingForAnEmptyCommand(t *testing.T) {
	if held := Perform(" , "); held != nil {
		t.Errorf("Perform = %+v, want nil", held)
	}
}

func recognized(commandInput string, facing match.Facing) bool {
	commands := cmd.CommandFile{Commands: []cmd.Command{{Name: "asked", Input: commandInput, Time: 60}}}
	var state State
	seen := false
	ticks := append([]Held{{}, {}}, Perform(commandInput)...)
	for tick, held := range append(ticks, Held{}, Held{}, Held{}) {
		var active map[string]bool
		state, active = Step(state, tick, facing, held.TickInput(facing), commands)
		seen = seen || active["asked"]
	}
	return seen
}
