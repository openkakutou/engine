package evaluator

import "testing"

// A helper made in this very tick by another helper is among those of P2, not yet among those of Players.
func TestContext_OfRef_FindsAHelperOnlyP2Shows(t *testing.T) {
	made := Opponent{Valid: true, IsHelper: true, HelperSerial: 7, Maps: map[string]Value{}}
	made.Team.Slot = 1
	c := Context{P2: Opponent{Valid: true, Helpers: []Opponent{made}}, Players: make([]Opponent, 4)}
	if got := c.OfRef(TargetRef{Slot: 1, Serial: 7}); got == nil || got.HelperSerial != 7 {
		t.Errorf("OfRef = %v, want the helper of serial 7", got)
	}
	if got := c.OfRef(TargetRef{Slot: 0, Serial: 7}); got != nil {
		t.Errorf("OfRef of another player's serial 7 = %v, want none", got)
	}
}
