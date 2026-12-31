package evaluator

import "testing"

func madeHelper(slot, serial int) *Context {
	h := &Context{IsHelper: true, HelperSerial: serial, Maps: map[string]Value{}}
	h.Team.Slot = slot
	return h
}

// In a one-on-one match the helpers of another player are those of P2.
func TestContext_OfRef_FindsAHelperOfP2InAOneOnOneMatch(t *testing.T) {
	c := Context{P2: &Context{Helpers: []*Context{madeHelper(1, 7)}}}
	if got := c.OfRef(TargetRef{Slot: 1, Serial: 7}); got == nil || got.HelperSerial != 7 {
		t.Errorf("OfRef = %v, want the helper of serial 7", got)
	}
}

// In a team match they are those of the players, P2 being one of them.
func TestContext_OfRef_FindsAHelperOfAPlayerOnlyOfItsSlot(t *testing.T) {
	enemy := &Context{Helpers: []*Context{madeHelper(1, 7)}}
	c := Context{P2: enemy, Players: make([]*Context, 4)}
	c.Players[1] = enemy
	if got := c.OfRef(TargetRef{Slot: 1, Serial: 7}); got == nil || got.HelperSerial != 7 {
		t.Errorf("OfRef = %v, want the helper of serial 7", got)
	}
	if got := c.OfRef(TargetRef{Slot: 0, Serial: 7}); got != nil {
		t.Errorf("OfRef of another player's serial 7 = %v, want none", got)
	}
}
