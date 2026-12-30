package evaluator

// Stun is a fighter's dizziness and broken guard, with the points that lead to them (v1.0.0, SCF_dizzy, SCF_guardbreak,
// dizzyPoints and guardPoints of Char). The engine keeps the count; the states that act on it are a character's or a
// common file's (data/dizzy.zss, data/guardbreak.zss).
type Stun struct {
	// Dizzy and GuardBreak are set by DizzySet and GuardBreakSet alone. Either takes the control away without
	// touching Ctrl (HasControl).
	Dizzy, GuardBreak bool
	// DizzyPoints and GuardPoints are what is left before each, from their max to 0.
	DizzyPoints, GuardPoints int
	// DizzyPointsMax and GuardPointsMax are data.dizzypoints and data.guardpoints, until ModifyPlayer changes them.
	DizzyPointsMax, GuardPointsMax int
	// CountsDizzyPoints and CountsGuardPoints let the points change (TickConfig.DizzyPoints and GuardPoints).
	CountsDizzyPoints, CountsGuardPoints bool
	// PendingDizzyPoints and PendingGuardPoints are the points the hits of the last tick take, taken with their
	// damage at the end of the next action (ghv.dizzypoints and ghv.guardpoints).
	PendingDizzyPoints, PendingGuardPoints int
	// HitLastTick is GetHitVar(frame): a hit or a guard landed in the last tick.
	HitLastTick bool
}

// FillStunPoints gives a fighter that is loaded all its points (v1.0.0, char.go:3741-3742).
func (c *Context) FillStunPoints() {
	c.DizzyPointsMax = c.Consts.Lookup("data.dizzypoints").Int()
	c.GuardPointsMax = c.Consts.Lookup("data.guardpoints").Int()
	c.DizzyPoints, c.GuardPoints = c.DizzyPointsMax, c.GuardPointsMax
}

// TakeStunMaxes gives the fighter the most points of from, and all of them: a new round keeps those a ModifyPlayer gave,
// and a helper has its maker's (v1.0.0, system.go:4304-4317, char.go:6902-6903).
func (c *Context) TakeStunMaxes(from *Context) {
	c.DizzyPointsMax, c.GuardPointsMax = from.DizzyPointsMax, from.GuardPointsMax
	c.DizzyPoints, c.GuardPoints = c.DizzyPointsMax, c.GuardPointsMax
}

// HasControl is the Ctrl trigger: Ctrl, unless the fighter is on standby, dizzy or its guard broken (Char.ctrl,
// v1.0.0, char.go:5422-5425).
func (c *Context) HasControl() bool {
	return c.Ctrl && !c.Standby && !c.Dizzy && !c.GuardBreak
}

// stunTrigger is how a trigger of a Stun is read, nil for another name.
func stunTrigger(name string) readFunc {
	switch name {
	case "dizzy":
		return func(ctx *Context) Value { return boolValue(ctx.Dizzy) }
	case "guardbreak":
		return func(ctx *Context) Value { return boolValue(ctx.GuardBreak) }
	case "dizzypoints":
		return func(ctx *Context) Value { return intValue(float64(ctx.DizzyPoints)) }
	case "dizzypointsmax":
		return func(ctx *Context) Value { return intValue(float64(ctx.DizzyPointsMax)) }
	case "guardpoints":
		return func(ctx *Context) Value { return intValue(float64(ctx.GuardPoints)) }
	case "guardpointsmax":
		return func(ctx *Context) Value { return intValue(float64(ctx.GuardPointsMax)) }
	}
	return nil
}
