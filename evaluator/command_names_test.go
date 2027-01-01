package evaluator

import (
	"testing"

	"github.com/openkakutou/engine/v2/input"
)

// A fighter reads the command names of the player in a slot in that player's list (Char.command, v1.0.0, char.go:5343-5349
// reads c.cmd[pn]), not in its own, when the slot is neither its own nor that of the states it runs.
func TestCommandNames_OfAThirdPlayer_AreThatPlayersList(t *testing.T) {
	far := &Context{Team: TeamInfo{Slot: 0, Size: 2}, Cheats: []input.Cheat{{Name: "far"}}}
	c := Context{Team: TeamInfo{Slot: 1, Size: 2}, Cheats: []input.Cheat{{Name: "own"}}, Players: []*Context{far, nil}}
	if got := c.commandNames(0); len(got) != 1 || got[0].Name != "far" {
		t.Errorf("names of slot 0 = %v, want the list of that player", got)
	}
	if got := c.commandNames(1); len(got) != 1 || got[0].Name != "own" {
		t.Errorf("names of its own slot = %v, want its own", got)
	}
}
