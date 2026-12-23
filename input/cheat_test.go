package input

import (
	"reflect"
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

// CommandList.Add groups the commands of a name at one index
// (input.go:3031-3045): the names in the order of first appearance.
func TestDistinctNames_AreInTheOrderOfFirstAppearanceWithoutRepeats(t *testing.T) {
	f := cmd.CommandFile{Commands: []cmd.Command{{Name: "b"}, {Name: "a"}, {Name: "b"}, {Name: "c"}, {Name: "a"}}}
	if got, want := DistinctNames(f), []string{"b", "a", "c"}; !reflect.DeepEqual(got, want) {
		t.Errorf("DistinctNames = %v, want %v", got, want)
	}
}
