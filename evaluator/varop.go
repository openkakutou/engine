package evaluator

// RedirectedVarOp is a VarOp on the variables of another fighter.
type RedirectedVarOp struct {
	To TargetRef
	VarOp
}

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

// WriteVarOf writes a variable of the fighter to names, itself or another. Ikemen GO writes it at once; the engine writes
// the other at the end of the turn (VarOps), so every view the fighter has of it takes the write now.
func (c *Context) WriteVarOf(to TargetRef, op VarOp) error {
	if to == (TargetRef{Slot: c.selfSlot(), Serial: c.HelperSerial}) {
		return c.ApplyVarOp(op)
	}
	c.VarOps = append(c.VarOps, RedirectedVarOp{To: to, VarOp: op})
	named := c.OfRef(to)
	if named == nil || !named.Valid {
		return nil
	}
	if err := named.applyVarOp(op); err != nil {
		return err
	}
	for _, view := range []*Opponent{&c.Root, &c.Parent, &c.P2} {
		c.copyVarsWithHelpers(view, to, named)
	}
	for slot := range c.Players {
		c.copyVarsWithHelpers(&c.Players[slot], to, named)
	}
	for i := range c.Helpers {
		c.copyVars(&c.Helpers[i], to, named)
	}
	return nil
}

// copyVars gives the variables of named to view when it is the fighter to names.
func (c *Context) copyVars(view *Opponent, to TargetRef, named *Opponent) {
	if view == named || !view.Valid || c.refOf(view) != to {
		return
	}
	view.Vars, view.FVars, view.SysVars, view.SysFVars, view.ExtraVars = named.Vars, named.FVars, named.SysVars, named.SysFVars, named.ExtraVars
}

// copyVarsWithHelpers does it for view and its helpers, but not for theirs: a helper's list is its player's.
func (c *Context) copyVarsWithHelpers(view *Opponent, to TargetRef, named *Opponent) {
	c.copyVars(view, to, named)
	for i := range view.Helpers {
		c.copyVars(&view.Helpers[i], to, named)
	}
}

// TakeVarsOf gives the view the variables of its fighter as they stand.
func (o *Opponent) TakeVarsOf(c *Context) {
	o.Vars, o.FVars, o.SysVars, o.SysFVars, o.ExtraVars = c.Vars, c.FVars, c.SysVars, c.SysFVars, c.ExtraVars
}

func (c *Context) refOf(view *Opponent) TargetRef {
	slot := int(view.Side)
	if len(c.Players) > 0 {
		slot = view.Team.Slot
	}
	return TargetRef{Slot: slot, Serial: view.HelperSerial}
}

func (o *Opponent) applyVarOp(op VarOp) error {
	vars := Context{Vars: o.Vars, FVars: o.FVars, SysVars: o.SysVars, SysFVars: o.SysFVars, ExtraVars: o.ExtraVars}
	if err := vars.ApplyVarOp(op); err != nil {
		return err
	}
	o.TakeVarsOf(&vars)
	return nil
}
