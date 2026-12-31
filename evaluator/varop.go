package evaluator

// ApplyVarOp writes op to the fighter's variable: set, or added to its current value, an int variable adding the value
// truncated first.
func (c *Context) ApplyVarOp(op VarOp) error {
	val := op.Value
	if op.Add {
		cur, err := c.VarValue(op.Target, op.Index)
		if err != nil {
			return err
		}
		if cur.Kind == KindInt {
			val = IntValue(val.Int())
		}
		if val, err = Add(cur, val); err != nil {
			return err
		}
	}
	_, err := c.AssignVar(op.Target, op.Index, val)
	return err
}
