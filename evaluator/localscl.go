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

// toReader converts v, a length or a speed in the fighter's space, to the space of the fighter
// whose expression is being read, when it redirected to this Context (c.localscl/oc.localscl,
// bytecode.go:2526-2745, 3485-3530).
func (c *Context) toReader(v float64) float64 {
	if current.at != c || current.scl == c.Scl() {
		return v
	}
	return match.Rescale(v, c.Scl(), current.scl)
}

// ownerScl is the ratio of the character whose states the fighter runs now:
// its own, or the one of StateOwner in a custom state.
func (c *Context) ownerScl() float64 {
	if !c.InOpponentStates {
		return float64(c.Consts.RawLocalScl())
	}
	return float64(c.StateOwnerCharacter.Consts.RawLocalScl())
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
// A fighter shows its own animations unless ChangeAnim or ChangeAnim2 gave it another's.
// A helper's boxes follow its player's size (ClsnConsts), not its own, unless
// it writes ownclsnscale.
func (c *Context) ClsnScale() (anim, xscale, yscale float64) {
	consts := c.shownConsts()
	xscale, yscale = consts.Scales()
	if c.ClsnOfMaker && c.AnimIsOwn() {
		xscale, yscale = c.ClsnConsts.Scales()
	}
	return float64(consts.RawLocalScl()), xscale, yscale
}

// shownConsts are the constants of the character whose animation the fighter shows.
func (c *Context) shownConsts() *Constants {
	if c.AnimIsOwn() {
		return c.Consts
	}
	return c.AnimCharacter.Consts
}

// spritesConsts are the constants of the character whose sprites the fighter shows.
func (c *Context) spritesConsts() *Constants {
	if c.SpritesAreOwn() {
		return c.Consts
	}
	return c.AnimCharacter.SpriteConsts
}

// drawnSpritesConsts are the constants of the character whose sprites the fighter is drawn with: those of the picture it
// last drew, which is not the animation it plays while a hit pause keeps the old one. Before anything was drawn, those
// of the sprites it shows.
func (c *Context) drawnSpritesConsts() *Constants {
	if c.Drawn.SpriteConsts == nil {
		return c.spritesConsts()
	}
	return c.Drawn.SpriteConsts
}

// DrawScl is the ratio a consumer draws the fighter's sprites with: the one of
// the character whose sprites it is drawn with (Drawn.Source, not the animation
// played: a ChangeAnim in a hit pause keeps the old picture, char.go:12962-12966), 320 / localcoord of its own over the
// sprites' owner's (basescale, char.go:12888-12898, and animSpriteSetup's
// start_scale, char.go:7438-7444), 1 for a 320-wide one. It is not Scl: a
// fighter in another character's state stands where Scl puts it and is drawn at
// the size of its sprites' owner. The offsets of a frame do not follow it: see
// OffsetScale.
func (c *Context) DrawScl() float64 {
	return float64(c.drawnSpritesConsts().RawLocalScl())
}

// DrawScale is DrawScl along x and y times the fighter's own size.xscale and
// size.yscale (drawscale, char.go:12897-12898): what a helper made with its own
// size.* is drawn at.
func (c *Context) DrawScale() [2]float64 {
	xscale, yscale := c.Consts.Scales()
	scl := c.DrawScl()
	return [2]float64{scl * xscale, scl * yscale}
}

// ShadowOffsetScale is the size the AIR offsets of the frame shown are drawn at
// in a shadow, along x and y (ShadowDraw, anim.go:1066-1068, where start_scale
// cancels out of scale_x). The fighter's own animation is offset at its own ratio
// and size.*. Another character's is offset at the ratio and size.* of that
// character, whoever's the sprites are (airOffsetFix, char.go:12941-12953): the
// owner's size times the fighter's over its root's, the root being a helper's
// player (RootConsts). A size of 0 on the root gives 0 on that axis: nothing is
// drawn there. Only the boxes use ClsnScale.
func (c *Context) ShadowOffsetScale() [2]float64 {
	xscale, yscale := c.Consts.Scales()
	if c.AnimIsOwn() {
		scl := float64(c.Consts.RawLocalScl())
		return [2]float64{scl * xscale, scl * yscale}
	}
	rootX, rootY := xscale, yscale
	if c.RootConsts != nil {
		rootX, rootY = c.RootConsts.Scales()
	}
	owner := c.AnimCharacter.Consts
	ownerX, ownerY := owner.Scales()
	scl := float64(owner.RawLocalScl())
	return [2]float64{dividedOrZero(scl*ownerX*xscale, rootX), dividedOrZero(scl*ownerY*yscale, rootY)}
}

func dividedOrZero(v, by float64) float64 {
	if by == 0 {
		return 0
	}
	return v / by
}

// OffsetScale is the size the AIR offsets of the frame shown are drawn at in the
// body and in its reflection, both drawn by Draw (anim.go:932-952, the reflection
// with isReflection, anim.go:2001-2010). Unlike in a shadow, Draw leaves one
// start_scale in the offset, the fighter's localcoord over its sprites' owner's
// (char.go:7438-7444): ShadowOffsetScale times DrawScl over the fighter's own
// ratio. It is the same when the sprites are the fighter's own.
func (c *Context) OffsetScale() [2]float64 {
	shadow := c.ShadowOffsetScale()
	start := c.DrawScl() / float64(c.Consts.RawLocalScl())
	return [2]float64{shadow[0] * start, shadow[1] * start}
}
