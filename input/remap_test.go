package input

import (
	"testing"

	"github.com/openkakutou/character/cmd"
)

// Eko's own section (bonus-kun-kofa-vs-eko of the collection, tick 391), a value with no ";"
// before its comment included: v1.0.0 leaves such a button as it is (compiler.go:8229-8252).
func TestRemapped_TheCommandsAreMadeWithTheButtonsOfTheSection(t *testing.T) {
	file := cmd.CommandFile{
		Remap: map[string]string{"x": "x", "z": "b", "a": "z", "b": "C", "c": "a, a comment"},
		Commands: []cmd.Command{
			{Name: "a", Input: "a"},
			{Name: "236_ab", Input: "~D, DF, F, a+b"},
			{Name: "hold", Input: "/$D, x+c"},
		},
	}
	got := Remapped(file)
	for i, want := range []string{"z", "~D, DF, F, z+c", "/$D, x+c"} {
		if got.Commands[i].Input != want {
			t.Errorf("%s = %q, want %q", got.Commands[i].Name, got.Commands[i].Input, want)
		}
	}
	if again := Remapped(got); again.Commands[0].Input != "z" {
		t.Errorf("applied twice = %q, want z still", again.Commands[0].Input)
	}
	if file.Commands[0].Input != "a" {
		t.Errorf("the file given was changed: %q", file.Commands[0].Input)
	}
}
