package input

import (
	"slices"
	"testing"

	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/engine/v2/match"
)

func assertFile() cmd.CommandFile {
	return cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1}, Commands: []cmd.Command{
		{Name: "QCF_a", Input: "~D, DF, F, a"},
		{Name: "other", Input: "~D, DF, F, b"},
		{Name: "QCF_a", Input: "~D, DF, F, c"},
	}}
}

// Assert sets the buffer time left of every command of the name, the alternatives of it included, to the time given
// (CommandList.Assert, v1.0.0, input.go:2854-2869): the next steps count it down as they do a command that completed.
func TestState_Asserted_KeepsTheCommandRecognizedForItsTime(t *testing.T) {
	file := assertFile()
	state, _ := Step(State{}, 1, match.FacingRight, TickInput{}, file)
	state = state.Asserted("QCF_a", 3, file)
	var recognized []bool
	for tick := 2; tick <= 5; tick++ {
		var active map[string]bool
		state, active = Step(state, tick, match.FacingRight, TickInput{}, file)
		recognized = append(recognized, active["QCF_a"])
	}
	want := []bool{true, true, false, false}
	for i := range want {
		if recognized[i] != want[i] {
			t.Fatalf("recognized in the ticks after the assertion: %v, want %v (3 ticks counting the one of the assertion)", recognized, want)
		}
	}
}

// A name no command of the file has changes nothing, and a time of 0 or less ends what the command had (curbuftime = time).
func TestState_Asserted_UnknownNameAndZeroTime(t *testing.T) {
	file := assertFile()
	state, _ := Step(State{}, 1, match.FacingRight, TickInput{}, file)
	state = state.Asserted("nobody", 5, file)
	if _, active := Step(state, 2, match.FacingRight, TickInput{}, file); len(active) != 0 {
		t.Errorf("an unknown name: %v recognized, want none", active)
	}
	state = state.Asserted("QCF_a", 5, file).Asserted("QCF_a", 0, file)
	if _, active := Step(state, 2, match.FacingRight, TickInput{}, file); active["QCF_a"] {
		t.Errorf("a time of 0 after 5: still recognized")
	}
}

// The state handed in is not changed: a state kept by a caller plays the same again.
func TestState_Asserted_LeavesTheStateItWasGivenAsItWas(t *testing.T) {
	file := assertFile()
	state, _ := Step(State{}, 1, match.FacingRight, TickInput{}, file)
	_ = state.Asserted("QCF_a", 5, file)
	if _, active := Step(state, 2, match.FacingRight, TickInput{}, file); active["QCF_a"] {
		t.Error("the state given to Asserted is recognizing the command")
	}
}

// A command without keys counts its buffer time down before its steps are skipped (Command.Step, v1.0.0,
// input.go:2449-2456): asserted for 3 it reads as one with keys does, the blank commands of data/common.cmd included.
func TestState_Asserted_CountsDownACommandWithoutKeys(t *testing.T) {
	file := cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1}, Commands: []cmd.Command{{Name: "blank", Input: ""}}}
	state, _ := Step(State{}, 1, match.FacingRight, TickInput{}, file)
	state = state.Asserted("blank", 3, file)
	var recognized []bool
	for tick := 2; tick <= 5; tick++ {
		var active map[string]bool
		state, active = Step(state, tick, match.FacingRight, TickInput{}, file)
		recognized = append(recognized, active["blank"])
	}
	want := []bool{true, true, false, false}
	for i := range want {
		if recognized[i] != want[i] {
			t.Fatalf("recognized in the ticks after the assertion: %v, want %v", recognized, want)
		}
	}
}

// A blank command that is not in the file stepped is kept by AssertedBlank and counts down as one with keys does; a time of 0 ends it.
func TestState_AssertedBlank_KeepsTheCommandForItsTime(t *testing.T) {
	file := assertFile()
	state, _ := Step(State{}, 1, match.FacingRight, TickInput{}, file)
	state = state.AssertedBlank("blank", 3)
	var recognized []bool
	for tick := 2; tick <= 5; tick++ {
		var active map[string]bool
		state, active = Step(state, tick, match.FacingRight, TickInput{}, file)
		recognized = append(recognized, active["blank"])
	}
	if want := []bool{true, true, false, false}; !slices.Equal(recognized, want) {
		t.Errorf("recognized %v, want %v", recognized, want)
	}
	state = state.AssertedBlank("blank", 5).AssertedBlank("blank", 0)
	if _, active := Step(state, 6, match.FacingRight, TickInput{}, file); active["blank"] {
		t.Error("a time of 0 after 5: still recognized")
	}
}

// A negative buffer time ends what the command had as 0 does, for a command with keys and for one without (curbuftime = time,
// read as 0 below 0, input.go:2854-2869).
func TestState_Asserted_ANegativeTimeEndsTheCommand(t *testing.T) {
	file := assertFile()
	state, _ := Step(State{}, 1, match.FacingRight, TickInput{}, file)
	keyed := state.Asserted("QCF_a", 5, file).Asserted("QCF_a", -3, file)
	if _, active := Step(keyed, 2, match.FacingRight, TickInput{}, file); active["QCF_a"] {
		t.Error("a command with keys is still recognized after a time of -3")
	}
	blank := state.AssertedBlank("blank", 5).AssertedBlank("blank", -3)
	if _, active := Step(blank, 2, match.FacingRight, TickInput{}, file); active["blank"] {
		t.Error("a command without keys is still recognized after a time of -3")
	}
	alone := state.Asserted("QCF_a", -3, file)
	if _, active := Step(alone, 2, match.FacingRight, TickInput{}, file); active["QCF_a"] {
		t.Error("a time of -3 recognized a command")
	}
}
