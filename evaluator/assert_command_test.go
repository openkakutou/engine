package evaluator

import (
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

func assertPair() (*Context, *Context) {
	enemy := &Context{FighterState: match.FighterState{Side: match.SideP2}, Cheats: []input.Cheat{{Name: "b"}, {Name: "shared"}}}
	self := &Context{Cheats: []input.Cheat{{Name: "a"}, {Name: "shared"}}, P2: enemy, P2Slot: 1}
	return self, enemy
}

// assertCommand asserts in every list the fighter holds that has the name, and reads back at once (char.go:5386-5415).
func TestContext_AssertCommand_IsReadAtOnceInEveryListThatHasTheName(t *testing.T) {
	self, _ := assertPair()
	if !self.AssertCommand("shared", 2) {
		t.Fatal("a name both lists have: reported as invalid")
	}
	if !self.ActiveCommands["shared"] || !self.OtherCommands[match.SideP2][("shared")] {
		t.Errorf("own list %v, the list of the other player %v, want the name in both", self.ActiveCommands, self.OtherCommands[match.SideP2])
	}
	if !self.AssertCommand("b", 1) || self.ActiveCommands["b"] || !self.OtherCommands[match.SideP2]["b"] {
		t.Errorf("a name of the other list only: own %v, other %v", self.ActiveCommands, self.OtherCommands[match.SideP2])
	}
	if len(self.CommandAsserts) != 2 || self.CommandAsserts[0] != (CommandAssertion{Name: "shared", Time: 2}) {
		t.Errorf("asked for the next command step: %v", self.CommandAsserts)
	}
}

func TestContext_AssertCommand_UnknownNameReportsItAndDoesNothing(t *testing.T) {
	self, _ := assertPair()
	if self.AssertCommand("nobody", 2) || self.ActiveCommands != nil || len(self.CommandAsserts) != 0 {
		t.Errorf("an unknown name: active %v, asked %v", self.ActiveCommands, self.CommandAsserts)
	}
}

// A time of 0 ends the command of that name (curbuftime = 0), and the sets the fighter was given are not written in place:
// a state kept by a caller reads the same again.
func TestContext_AssertCommand_DoesNotWriteTheSetsItWasGiven(t *testing.T) {
	self, _ := assertPair()
	given := map[string]bool{"a": true}
	self.ActiveCommands = given
	self.AssertCommand("a", 0)
	if !given["a"] || self.ActiveCommands["a"] {
		t.Errorf("the set given %v, the set now %v, want the first untouched and the second without a", given, self.ActiveCommands)
	}
}

// A negative buffer time ends the command as 0 does (curbuftime = time is not above 0), and is still asked for the next step.
func TestContext_AssertCommand_ANegativeTimeEndsTheCommand(t *testing.T) {
	self, _ := assertPair()
	self.ActiveCommands = map[string]bool{"a": true}
	if !self.AssertCommand("a", -2) || self.ActiveCommands["a"] {
		t.Errorf("a time of -2: recognized %v, want a ended", self.ActiveCommands)
	}
	if len(self.CommandAsserts) != 1 || self.CommandAsserts[0].Time != -2 {
		t.Errorf("asked %v, want the time -2 kept for the next step", self.CommandAsserts)
	}
}
