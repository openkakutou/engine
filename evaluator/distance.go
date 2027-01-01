package evaluator

import (
	"fmt"
	"math"

	"github.com/openkakutou/engine/v2/match"
)

// facingSign is the multiplier of a facing-relative X: 1 facing right, -1 left.
func facingSign(f match.Facing) float64 {
	if f == match.FacingRight {
		return 1
	}
	return -1
}

// distSnap is Ikemen GO's snap of a tiny X distance to 0 (char.go:9217).
const distSnap = 0.0001

// distX is Char.distX (char.go:9200-9221): the opponent's X minus the
// fighter's, snapped to 0 when negligible.
func distX(ctx *Context) float64 {
	p2 := ctx.p2()
	if p2 == nil {
		return distXAt(ctx, 0, 1)
	}
	return distXTo(ctx, p2)
}

// TurnTarget is the fighter that this one turns to: its P2, else the last P2 it had (shouldFaceP2, v1.0.0,
// char.go:6534-6545); nil for none.
func (c *Context) TurnTarget() *Context {
	if c.P2 != nil {
		return c.P2
	}
	return c.P2Backup
}

// TurnDistX is the distance on X to the fighter ctx turns to (TurnTarget, which must not be nil), in the
// fighter's space, not turned to its facing: Ikemen GO's rdDistX as shouldFaceP2 reads it (char.go:6538-6541).
func TurnDistX(ctx *Context) float64 {
	return legacyWholeDistance(ctx, distXTo(ctx, ctx.TurnTarget()))
}

// distXTo is distX to another fighter: both positions in the common space,
// the difference in the reader's (char.go:9200-9221).
func distXTo(ctx *Context, other *Context) float64 {
	return distXAt(ctx, other.Position.X, other.Scl())
}

// TurnDistXAtTickStart is TurnDistX with the fighter where the tick began, as the turn
// toward it reads it (Ikemen GO's commandUpdate runs before any fighter acts).
func TurnDistXAtTickStart(ctx *Context) float64 {
	target := ctx.TurnTarget()
	if target.HasTickStart {
		return legacyWholeDistance(ctx, distXAt(ctx, target.TickStart.X, target.Scl()))
	}
	return TurnDistX(ctx)
}

func distXAt(ctx *Context, otherX, otherScl float64) float64 {
	d := match.ToCommon(otherX, otherScl) - DistancePlace(ctx, binderSeen(ctx)).X
	d = match.FromCommon(d, ctx.Scl())
	if math.Abs(d) < distSnap {
		return 0
	}
	return d
}

// DistancePlace is where the distances of a fighter are counted from, in the common space, y up: its place or, for
// one of a MUGEN character's states that a bind holds, the place its binder will give it (distX and distY, v1.0.0,
// char.go:8977-9012; the match riesz-maab-moves-1, tick 790).
func DistancePlace(ctx *Context, binder Placement) match.Position {
	place := match.Position{X: match.ToCommon(ctx.Position.X, ctx.Scl()), Y: match.ToCommon(ctx.Position.Y, ctx.Scl())}
	if !binder.Valid || ctx.RunsIkemenStates() {
		return place
	}
	var offset match.Position
	switch {
	case ctx.GetHit.Bind.Held:
		offset = match.Position{X: ctx.GetHit.Bind.X, Y: ctx.GetHit.Bind.Y}
	case ctx.Bind.Time != 0:
		offset = match.Position{X: match.ToCommon(ctx.Bind.Pos[0], ctx.Scl()), Y: -match.ToCommon(ctx.Bind.Pos[1], ctx.Scl())}
	default:
		return place
	}
	// What a PosSet or a PosAdd gave the bind for the tick counts too (bindPosAdd, char.go:8989, 9007).
	offset.X += match.ToCommon(ctx.BindPosAdd[0], ctx.Scl())
	offset.Y -= match.ToCommon(ctx.BindPosAdd[1], ctx.Scl())
	return match.Position{
		X: match.ToCommon(binder.Position.X, binder.Scl) + facingSign(binder.Facing)*offset.X,
		Y: match.ToCommon(binder.Position.Y, binder.Scl) + offset.Y,
	}
}

// binderSeen is what a fighter, or one read through a redirection, reads of the one that binds it.
func binderSeen(ctx *Context) Placement {
	bind := &ctx.GetHit.Bind
	var binder *Context
	switch {
	case bind.Held:
		binder = ctx.charOf(TargetRef{Slot: bind.Slot, Serial: bind.Serial})
	case ctx.Bind.Time == 0:
		return Placement{}
	case ctx.Bind.Root:
		binder = ctx.Root
	default:
		binder = ctx.liveParent()
	}
	if binder == nil {
		return Placement{}
	}
	return placementOf(binder)
}

// distY is Char.distY (char.go:9223-9235): the content's Y points down and the
// engine's up, so each Position.Y is negated.
func distY(ctx *Context) float64 {
	p2 := ctx.p2()
	if p2 == nil {
		return distYAt(ctx, 0, 1)
	}
	return distYTo(ctx, p2)
}

func distYTo(ctx *Context, other *Context) float64 {
	return distYAt(ctx, other.Position.Y, other.Scl())
}

func distYAt(ctx *Context, otherY, otherScl float64) float64 {
	d := DistancePlace(ctx, binderSeen(ctx)).Y - match.ToCommon(otherY, otherScl)
	return match.FromCommon(d, ctx.Scl())
}

// bodyDistX is Char.p2BodyDistX over bodyDistX (v1.0.0, char.go:9021-9052, 9125-9135),
// in the fighter's facing: the gap between the two size boxes. The fighter's
// reference edge is always its front, the opponent's is its front or back
// depending on which side of the fighter it stands and which way it faces.
func bodyDistX(ctx *Context) float64 {
	p2 := ctx.p2()
	dist := distX(ctx)
	facing, oppFacing := facingSign(ctx.Facing), facingSign(p2.Facing)
	front, _ := ctx.Body.Widths(ctx.Consts, ctx.Scl())
	oppFront, oppBack := p2.Body.Widths(p2.Consts, p2.Scl())
	if ctx.HasClsnOverrides() || p2.HasClsnOverrides() {
		// A fighter with no size box left, which only an OverrideClsn can do, has no distance (bodyDistX, v1.0.0, char.go:9034-9038).
		box, ok := ctx.SizeBox()
		oppBox, oppOk := p2.SizeBox()
		if !ok || !oppOk {
			return math.NaN()
		}
		front, oppFront, oppBack = box.Right, oppBox.Right, -oppBox.Left
	}
	var oppEdge float64
	if (dist*facing >= 0) == (facing != oppFacing) {
		oppEdge = oppFront * oppFacing
	} else {
		oppEdge = -oppBack * oppFacing
	}
	// The opponent's box is in its space: char.go:9041-9048.
	oppEdge = match.FromCommon(match.ToCommon(oppEdge, p2.Scl()), ctx.Scl())
	return facing * (dist - front*facing + oppEdge)
}

// bodyDistY is the gap between the two size boxes up and down, 0 when they face each other, positive when the
// opponent is below, in the space of the fighter that reads it (v1.0.0, char.go:9052-9072).
func bodyDistY(ctx *Context) float64 {
	p2 := ctx.p2()
	above, below := ctx.Body.Heights(ctx.Consts, ctx.Scl())
	oppAbove, oppBelow := p2.Body.Heights(p2.Consts, p2.Scl())
	if ctx.HasClsnOverrides() || p2.HasClsnOverrides() {
		box, ok := ctx.SizeBox()
		oppBox, oppOk := p2.SizeBox()
		if !ok || !oppOk {
			return math.NaN()
		}
		above, below, oppAbove, oppBelow = -box.Top, box.Bottom, -oppBox.Top, oppBox.Bottom
	}
	top, bottom := match.ToCommon(ctx.Position.Y+above, ctx.Scl()), match.ToCommon(ctx.Position.Y-below, ctx.Scl())
	oppTop, oppBottom := match.ToCommon(p2.Position.Y+oppAbove, p2.Scl()), match.ToCommon(p2.Position.Y-oppBelow, p2.Scl())
	switch {
	case bottom > oppTop:
		return match.FromCommon(bottom-oppTop, ctx.Scl())
	case top < oppBottom:
		return match.FromCommon(top-oppBottom, ctx.Scl())
	}
	return 0
}

// compileP2Distance is "P2Dist X/Y" and "P2BodyDist X/Y". P2BodyDist Y is
// P2Dist Y in the states of a MUGEN character, the gap between the size boxes in those
// of an Ikemen GO one (v1.0.0, char.go:9137-9145).
// shortcut: Ikemen GO truncates P2Dist X/Y and P2BodyDist X to an integer
// for a WinMUGEN character (mugenversion major != 1, char.go:9324-9361);
// character does not expose mugenversion yet. Upgrade when it does.
func compileP2Distance(n componentNode) code {
	if n.axis == 'z' {
		return failing(fmt.Errorf("evaluator: %s Z is not supported: fighters have no depth", n.name))
	}
	distance := func(ctx *Context) float64 {
		return legacyWholeDistance(ctx, ctx.toReader(facingSign(ctx.Facing)*distX(ctx)))
	}
	switch {
	case n.axis == 'y':
		distance = func(ctx *Context) float64 {
			if n.name == "p2bodydist" && ctx.readerIsIkemen() {
				return ctx.toReader(bodyDistY(ctx))
			}
			return legacyWholeDistance(ctx, ctx.toReader(distY(ctx)))
		}
	case n.name == "p2bodydist":
		distance = func(ctx *Context) float64 { return cutBeforeMugen1(ctx, ctx.toReader(bodyDistX(ctx))) }
	}
	return reading(func(ctx *Context) Value {
		if !ctx.hasP2() {
			return undefined
		}
		return floatValue(distance(ctx))
	})
}

// legacyWholeDistance is rdDistX and rdDistY's rounding (char.go:9318-9343):
// before Mugen 1.0 the distance is cut to a whole number toward zero, unless
// the character is an Ikemen GO one. The version is that of the states' owner.
func legacyWholeDistance(ctx *Context, dist float64) float64 {
	if ctx.RunsIkemenStates() {
		return dist
	}
	return cutBeforeMugen1(ctx, dist)
}

// cutBeforeMugen1 cuts dist to a whole number toward zero for a character
// whose mugenversion is not 1.x (p2BodyDistX, char.go:9354-9366, which does it
// to an Ikemen GO character without one as well).
func cutBeforeMugen1(ctx *Context, dist float64) float64 {
	if ctx.StatesMugenVersion()[0] == 1 {
		return dist
	}
	// Ikemen GO's distance is a float32: one the engine's float64 leaves a
	// hair under a whole number is that number there.
	return math.Trunc(float64(float32(dist)))
}
