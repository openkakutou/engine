package evaluator

import "fmt"

// MoveHit is what MoveHitVar reads of the fighter's last hit, one of its own and not of a projectile (MoveHitVar,
// v1.0.0, char.go:1273-1281).
type MoveHit struct {
	// Frame is a contact made in the last tick; PlayerID and Slot are who it was with.
	Frame          bool
	PlayerID, Slot int
	// Overridden is the last hit having met a HitOverride, one of a projectile too.
	Overridden bool
	// Power is the power the hits of the last tick gave, until it is added at the end of the action.
	Power int
	// Spark is where the last spark was put, from the fighter: x the way it faces, y down.
	Spark [2]float64
	// Targets is how many the HitDef has hit.
	Targets int
}

// NoteMoveHit is a contact of the fighter's HitDef or ReversalDef with another, a fighter whose HitDef is reversed
// included (v1.0.0, char.go:13563-13565, 13645-13647).
func (c *Context) NoteMoveHit(with *Context) {
	c.MoveHit.Frame, c.MoveHit.PlayerID, c.MoveHit.Slot = true, with.playerID(), with.selfSlot()
	c.MoveHit.Targets++
}

// compileMoveHitVar reads MoveHitVar(name), its argument a name, never evaluated (v1.0.0, bytecode.go:3421-3438).
func compileMoveHitVar(n callNode) code {
	if len(n.args) != 1 {
		return failing(fmt.Errorf("evaluator: MoveHitVar() expects 1 argument, got %d", len(n.args)))
	}
	id, ok := n.args[0].(identifierNode)
	if !ok {
		return failing(fmt.Errorf("evaluator: MoveHitVar() expects a variable name"))
	}
	read := moveHitVariable(id.name)
	if read == nil {
		return failing(fmt.Errorf("evaluator: MoveHitVar: unknown variable %q", id.name))
	}
	return reading(read)
}

func moveHitVariable(name string) readFunc {
	switch name {
	case "cornerpush.veloff":
		// In the space of the fighter that hit, even read by another.
		return func(ctx *Context) Value { return floatValue(ctx.CornerVelOff) }
	case "frame":
		return func(ctx *Context) Value { return boolValue(ctx.MoveHit.Frame) }
	case "overridden":
		return func(ctx *Context) Value { return boolValue(ctx.MoveHit.Overridden) }
	case "playerid", "id":
		return func(ctx *Context) Value { return intValue(float64(ctx.MoveHit.PlayerID)) }
	case "playerno":
		return func(ctx *Context) Value { return intValue(float64(ctx.MoveHit.Slot + 1)) }
	case "power":
		return func(ctx *Context) Value { return intValue(float64(ctx.MoveHit.Power)) }
	case "sparkx":
		return func(ctx *Context) Value { return floatValue(ctx.toReader(ctx.MoveHit.Spark[0])) }
	case "sparky":
		return func(ctx *Context) Value { return floatValue(ctx.toReader(ctx.MoveHit.Spark[1])) }
	case "uniqhit":
		return func(ctx *Context) Value { return intValue(float64(ctx.MoveHit.Targets)) }
	}
	return nil
}
