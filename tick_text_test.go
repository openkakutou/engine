package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// The texts are kept by the player, not by the helper: they stay until their time is over (charTextsUpdate, v1.0.0,
// system.go:3139-3163).
func TestTick_AHelpersTextOutlivesItsDestroySelfUnlessRemoved(t *testing.T) {
	for remove, want := range map[string]int{"0": 3, "1": 0} {
		if got := ticksOfTheTextLeft(t, remove); got != want {
			t.Errorf("removetexts %s: the text showed for %d ticks, want %d", remove, got, want)
		}
	}
}

// ticksOfTheTextLeft is how long shows the text of a helper that destroys itself as it makes it.
func ticksOfTheTextLeft(t *testing.T, remove string) int {
	t.Helper()
	prog := spawnerProgram(nil)
	h := prog.States[1000]
	h.Controllers = []cns.Controller{
		ctrlWith("Text", "Time = 0", map[string]string{"text": "bye", "removetime": "3"}),
		ctrlWith("DestroySelf", "Time = 0", map[string]string{"removetexts": remove}),
	}
	prog.States[1000] = h
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 8)
	shown := 0
	for _, tick := range all {
		tick.Fighters[match.SideP1].EachText(func(text *evaluator.Text) {
			if text.Text == "bye" {
				shown++
			}
		})
	}
	return shown
}

// The character library leaves the quotes of a text in a script.
func TestTick_ATextOfAScriptIsTheOneWritten(t *testing.T) {
	prog := zssProgram(t, "[StateDef 0]\ntext{\n\ttext: \"HIT %d\";\n\tparams: 4;\n\tremovetime: 1;\n}\n")
	result, err := tickP1Only(t, prog, newP1Runtime(t, prog))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	result.Fighters[match.SideP1].EachText(func(text *evaluator.Text) { got = append(got, text.Text) })
	if len(got) != 1 || got[0] != "HIT 4" {
		t.Errorf("texts %q, want one, HIT 4", got)
	}
}
