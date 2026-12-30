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

// Gravity is YAccel, a length of the character's own space, in the one the fighter is in: that of another in its states
// (Char.gravity, v1.0.0, char.go:9699-9701).
func (c *Context) Gravity() float64 {
	own, held := float64(c.Consts.RawLocalScl()), c.Scl()
	if own == held {
		return c.YAccel
	}
	return scaled(c.YAccel, float32(own)/float32(held))
}

// readerScl is the ratio of the fighter whose expression is being read: the
// fighter itself, or the one that redirected to this Context.
func (c *Context) readerScl() float64 {
	if c.ReaderScl != 0 {
		return c.ReaderScl
	}
	return c.Scl()
}

// readerIsIkemen is RunsIkemenStates of the fighter whose expression is being read (oc.stWgi, v1.0.0,
// char.go:9137-9145).
func (c *Context) readerIsIkemen() bool {
	if c.ReaderScl != 0 {
		return c.ReaderIsIkemen
	}
	return c.RunsIkemenStates()
}

// toReader converts v, a length or a speed in the fighter's space, to the space of the fighter
// whose expression is being read, when it redirected to this Context (c.localscl/oc.localscl,
// bytecode.go:2526-2745, 3485-3530).
func (c *Context) toReader(v float64) float64 {
	if c.ReaderScl == 0 || c.ReaderScl == c.Scl() {
		return v
	}
	return match.Rescale(v, c.Scl(), c.ReaderScl)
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
	return float64(c.customStateOwner().Consts.RawLocalScl())
}

// customStateOwner is the player whose states and animations a fighter runs
// when they are not its own: StateOwner in a team match, else its P2.
func (c *Context) customStateOwner() *Opponent {
	if c.StateOwner >= 0 && c.StateOwner < len(c.Players) {
		return &c.Players[c.StateOwner]
	}
	run := c.runner()
	if run == c {
		return &c.P2
	}
	// A redirection gives its fighter a P2 only when the expression reads it.
	if run.Side == c.Side {
		return &run.P2
	}
	player := playerOf(run, false)
	return &player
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
	c.Body.rescale(ratio)
	c.LocalScl = next
}

func rescalePosition(p match.Position, ratio float32) match.Position {
	return match.Position{X: scaled(p.X, ratio), Y: scaled(p.Y, ratio)}
}

// scaled is v * ratio, rounded to float32 as Ikemen GO's are.
func scaled(v float64, ratio float32) float64 {
	return float64(float32(v) * ratio)
}

// ClsnScale is what scales the fighter's Clsn1 and Clsn2 boxes: the ratio of the
// character whose animation it shows (Ikemen GO's animlocalscl) and that
// character's size.xscale and size.yscale (clsnScaleLocal, char.go:10595-10706).
// A fighter shows its own animations unless it plays its opponent's (ChangeAnim2).
// A helper's boxes follow its player's size (ClsnConsts), not its own, unless
// it writes ownclsnscale.
func (c *Context) ClsnScale() (anim, xscale, yscale float64) {
	consts := c.shownConsts()
	xscale, yscale = consts.Scales()
	if c.ClsnOfMaker && !c.AnimFromOpponent {
		xscale, yscale = c.ClsnConsts.Scales()
	}
	return float64(consts.RawLocalScl()), xscale, yscale
}

// shownConsts are the constants of the character whose animation the fighter shows.
func (c *Context) shownConsts() *Constants {
	if c.AnimFromOpponent {
		return c.customStateOwner().Consts
	}
	return c.Consts
}

// DrawScl is the ratio a consumer draws the fighter's sprites with: the
// character whose animation it shows (Ikemen GO's baselocalscl, char.go:13508,
// 13563), 1 for a 320-wide one. It is not Scl: a fighter in another character's
// state stands where Scl puts it and is drawn at its own character's size.
func (c *Context) DrawScl() float64 {
	anim, _, _ := c.ClsnScale()
	return anim
}

// DrawScale is DrawScl along x and y times the fighter's own size.xscale and
// size.yscale: what a helper made with its own size.* is drawn at.
func (c *Context) DrawScale() [2]float64 {
	consts := c.shownConsts()
	xscale, yscale := consts.Scales()
	anim := float64(consts.RawLocalScl())
	return [2]float64{anim * xscale, anim * yscale}
}
