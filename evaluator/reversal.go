package evaluator

// DisarmReversal takes the fighter's ReversalDef and the list of the attackers it has
// reversed away, as every new ReversalDef, HitDef and state change without hitdefpersist
// does (hitdef.reset, char.go:867-871; bytecode.go:5460-5463, 8682).
func (c *Context) DisarmReversal() {
	c.ReversalAttr, c.Reversal, c.ReversedSlots, c.ReversedHelpers = 0, nil, 0, nil
}
