package evaluator

import "github.com/openkakutou/engine/v2/match"

// A fighter writes its positions and speeds in the space of the state it runs:
// localscl, the ratio of that space to the common 320-wide one (Ikemen GO
// char.go:3700-3701). It is the ratio of the fighter's own character, except
// in a custom state, where it is the state owner's (decision 045).

// Scl is the fighter's localscl: the ratio of the space its position, velocity
// and get-hit speeds are written in to the common 320-wide space. 1 for a
// 320-wide fighter and for a Context with no constants.
func (c *Context) Scl() float64 {
	if c.LocalScl != 0 {
		return c.LocalScl
	}
	return float64(c.Consts.RawLocalScl())
}

// Scl is the opponent's localscl, as Context.Scl.
func (o *Opponent) Scl() float64 {
	if o.LocalScl != 0 {
		return o.LocalScl
	}
	return float64(o.Consts.RawLocalScl())
}

// ownerScl is the ratio of the character whose states the fighter runs now:
// its own, or the one of StateOwner in a custom state.
func (c *Context) ownerScl() float64 {
	if !c.InOpponentStates {
		return float64(c.Consts.RawLocalScl())
	}
	owner := &c.P2
	if c.StateOwner >= 0 && c.StateOwner < len(c.Players) {
		owner = &c.Players[c.StateOwner]
	}
	return float64(owner.Consts.RawLocalScl())
}

// FollowStateOwner is stateChange1's rescale (char.go:6814-6852): when the state
// the fighter enters belongs to a character of another localcoord, what it holds
// in its space is multiplied by the old localscl over the new one, in float32,
// and its localscl becomes the owner's. A fighter that stays in the same space
// is not touched.
func (c *Context) FollowStateOwner() {
	next := c.ownerScl()
	previous := c.Scl()
	if previous == next {
		return
	}
	ratio := float32(previous) / float32(next)
	c.Position = rescalePosition(c.Position, ratio)
	c.InterPos = rescalePosition(c.InterPos, ratio)
	c.HeldPos = rescalePosition(c.HeldPos, ratio)
	c.Velocity = match.Velocity{X: scaled(c.Velocity.X, ratio), Y: scaled(c.Velocity.Y, ratio)}
	c.GetHit.Xvel = scaled(c.GetHit.Xvel, ratio)
	c.GetHit.Yvel = scaled(c.GetHit.Yvel, ratio)
	c.GetHit.Yaccel = scaled(c.GetHit.Yaccel, ratio)
	c.GetHit.FallXvel = scaled(c.GetHit.FallXvel, ratio)
	c.GetHit.FallYvel = scaled(c.GetHit.FallYvel, ratio)
	c.WidthEdge = [2]float64{scaled(c.WidthEdge[0], ratio), scaled(c.WidthEdge[1], ratio)}
	c.LocalScl = next
}

func rescalePosition(p match.Position, ratio float32) match.Position {
	return match.Position{X: scaled(p.X, ratio), Y: scaled(p.Y, ratio)}
}

// scaled is v * ratio, rounded to float32 as Ikemen GO's are.
func scaled(v float64, ratio float32) float64 {
	return float64(float32(v) * ratio)
}
