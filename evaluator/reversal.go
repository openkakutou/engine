package evaluator

// ForgetHitDefContacts forgets whom the fighter's HitDef has hit, whom its ReversalDef has reversed and the contact of the tick,
// as every new ReversalDef, HitDef and state change without hitdefpersist does (hitdef.reset, char.go:867-871; bytecode.go:
// 5460-5463, 8682). It leaves the HitDef itself.
func (c *Context) ForgetHitDefContacts() {
	c.ReversedSlots, c.ReversedHelpers = 0, nil
	c.HitDefContact = false
	c.LyingTouch = false
	c.HitDefHits, c.HitDefHelpers = 0, nil
	c.MoveHit.Targets = 0
}

// StatesSlot is the slot whose states the fighter runs.
func (c *Context) StatesSlot() int {
	if c.InOpponentStates {
		return c.StateOwner
	}
	return c.selfSlot()
}
