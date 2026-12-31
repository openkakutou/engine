package evaluator

import "testing"

// stWgi, char.go:6893-6908: whose states a fighter runs is the owner of the custom state, not its P2: in a team match
// the one that threw it may be another enemy.
func TestRunsIkemenStates_InACustomState_ReadsItsOwnerNotTheP2(t *testing.T) {
	ctx := Context{InState: true, InOpponentStates: true, StateOwner: 3, StateOwnerCharacter: OwnerCharacter{IkemenChar: true}, P2: &Context{}}
	if !ctx.RunsIkemenStates() {
		t.Error("in the state of slot 3, an Ikemen GO character, with a MUGEN P2: false, want true")
	}
	ctx.StateOwner, ctx.StateOwnerCharacter.IkemenChar, ctx.P2.IkemenChar = 1, false, true
	if ctx.RunsIkemenStates() {
		t.Error("in the state of slot 1, a MUGEN character, with an Ikemen GO P2: true, want false")
	}
}
