package input

import (
	"reflect"
	"slices"
	"testing"

	"github.com/openkakutou/character/cmd"
)

// char.go:5693-5703: a command of more than one step, or whose first step
// holds more than one key, can be cheated; a single key, a single direction and
// a single step of one direction and no button cannot.
func TestCheatable_IsAMultiStepOrMultiKeyCommand(t *testing.T) {
	for input, want := range map[string]bool{
		"a": false, "~D": false, "/$B": false, "DF": false,
		"a+b": true, "F, a": true, "~D, DF, F, a": true, "D+a": true, "x, x": true,
		"": false,
	} {
		if got := Cheatable(cmd.Command{Input: input}); got != want {
			t.Errorf("Cheatable(%q) = %v, want %v", input, got, want)
		}
	}
}

// CommandList.Add groups the commands of a name at one index (input.go:2923-2940): the names are in the order of first
// appearance, the commands of the file before those of common.cmd, and what a player can be given is read in the first
// command of the name.
func TestCheatList_IsInTheOrderOfFirstAppearanceOwnThenCommonWithoutRepeats(t *testing.T) {
	own := cmd.CommandFile{Commands: []cmd.Command{{Name: "b", Input: "a"}, {Name: "a", Input: "a+b"}, {Name: "b", Input: "F, a"}}}
	common := []cmd.Command{{Name: "a", Input: "x"}, {Name: "recovery", Input: "x+y"}}
	want := []Cheat{{"b", false, 1}, {"a", true, 1}, {"recovery", true, 1}}
	if got := CheatList(own, common); !reflect.DeepEqual(got, want) {
		t.Errorf("CheatList = %v, want %v", got, want)
	}
}

// The buffer time of a command of the list is its own, else the defaults', 1 at least (compiler.go:8299, 8315).
func TestCheatList_GivesTheBufferTimeOfTheFirstCommandOfAName(t *testing.T) {
	own := cmd.CommandFile{Defaults: cmd.CommandDefaults{BufferTime: 3}, Commands: []cmd.Command{
		{Name: "default", Input: "a"}, {Name: "own", Input: "b", BufferTime: 7}, {Name: "none", Input: "c", ZeroBufferTime: true}, {Name: "default", Input: "d", BufferTime: 9},
	}}
	var got []int
	for _, c := range CheatList(own, []cmd.Command{{Name: "common", Input: "e"}}) {
		got = append(got, c.BufferTime)
	}
	if want := []int{3, 7, 1, 3}; !slices.Equal(got, want) {
		t.Errorf("buffer times %v, want %v", got, want)
	}
}
