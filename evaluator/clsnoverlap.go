package evaluator

import (
	"fmt"

	"github.com/openkakutou/engine/v2/hitdetect"
	"github.com/openkakutou/engine/v2/match"
)

// boxKind is a kind of collision box ClsnOverlap names.
type boxKind int

const (
	boxClsn1 boxKind = iota + 1
	boxClsn2
	boxSize
)

var boxKinds = map[string]boxKind{"clsn1": boxClsn1, "clsn2": boxClsn2, "size": boxSize}

// compileClsnOverlap is ClsnOverlap(box, id, box): whether a box of the fighter touches one of the player or helper with
// that id (clsnOverlapTrigger, v1.0.0, char.go:3571-3595, compiler.go clsnoverlap). The boxes are names.
func compileClsnOverlap(n callNode) code {
	if len(n.args) != 3 {
		return failing(fmt.Errorf("evaluator: ClsnOverlap() expects 3 arguments, got %d", len(n.args)))
	}
	own, err := boxKindOf(n.args[0])
	if err != nil {
		return failing(err)
	}
	others, err := boxKindOf(n.args[2])
	if err != nil {
		return failing(err)
	}
	return apply(compile(n.args[1]), func(ctx *Context, id Value) Value {
		return boolValue(ctx.clsnOverlaps(own, id.Int(), others))
	})
}

func boxKindOf(n node) (boxKind, error) {
	name, isName := n.(identifierNode)
	kind := boxKinds[name.name]
	if !isName || kind == 0 {
		return 0, fmt.Errorf("evaluator: a box is Clsn1, Clsn2 or Size")
	}
	return kind, nil
}

// clsnOverlaps is Char.clsnCheck for the trigger (v1.0.0, char.go:10457-10520).
// shortcut: the p2clsnrequire of the HitDef, which it looks at too, is not read.
func (c *Context) clsnOverlaps(own boxKind, id int, others boxKind) bool {
	other := c.runner().OfID(id)
	if other == nil || c.Standby || other.Standby || c.Destroyed || other.Destroyed {
		return false
	}
	if c.Asserted.Has("projtypecollision") && other.Asserted.Has("projtypecollision") {
		own, others = boxClsn2, boxClsn2
	}
	mine, ok := c.boxSide(own)
	if !ok {
		return false
	}
	return withRedirect(other, c, noP2, func(read *Context) bool {
		theirs, ok := read.boxSide(others)
		return ok && BoxesTouch(mine, theirs)
	})
}

// boxesTime is the time in its animation of the frame whose boxes are read: the one it is at, but for a fighter that
// has not acted yet in the tick the one it was last drawn with (getClsn, v1.0.0, char.go:10211-10218; curFrame is set
// before the animation steps, 12480-12490).
func (c *Context) boxesTime() int {
	run := c.runner()
	hasActed := c.RunOrder <= run.RunOrder
	isDrawnAnim := c.Drawn.No == c.Anim && c.Drawn.FromOpponent == c.AnimFromOpponent
	if hasActed || !isDrawnAnim {
		return c.AnimElapsed
	}
	return c.Drawn.Time
}

// ClsnSpace is what brings the fighter's place and boxes to the common space: what scales them, times what a TransformClsn
// multiplied them by, and the angle it turned them by.
func (c *Context) ClsnSpace() hitdetect.Space {
	anim, xscale, yscale := c.ClsnScale()
	if c.ClsnScaleKept.Set {
		mulX, mulY := c.clsnScaleMul()
		xscale, yscale = float64(float32(xscale)*float32(mulX)), float64(float32(yscale)*float32(mulY))
	}
	return hitdetect.Space{Pos: c.Scl(), Anim: anim, XScale: xscale, YScale: yscale, Angle: c.ClsnChanges.Angle}
}

// SizeBoxAt is the fighter's size box in the common space, y up, were it at place (sizeToBox, v1.0.0,
// char.go:10185-10198); false when an OverrideClsn took it away.
func (c *Context) SizeBoxAt(place match.Position) (hitdetect.Rect, bool) {
	scl := c.Scl()
	if c.HasClsnOverrides() {
		box, ok := c.SizeBox()
		if !ok {
			return hitdetect.Rect{}, false
		}
		minX, minY, maxX, maxY := hitdetect.WorldEdgesIn(place, c.Facing, box, hitdetect.Space{Pos: scl, Anim: scl, XScale: 1, YScale: 1})
		return hitdetect.Rect{MinX: minX, MinY: minY, MaxX: maxX, MaxY: maxY}, true
	}
	front, back := c.Body.Widths(c.Consts, scl)
	above, below := c.Body.Heights(c.Consts, scl)
	left, right := -back, front
	if c.Facing == match.FacingLeft {
		left, right = -right, -left
	}
	x, y := match.ToCommon(place.X, scl), match.ToCommon(place.Y, scl)
	// Each edge is a float32, as its sum is stored.
	return hitdetect.Rect{
		MinX: match.Float32(x + match.ToCommon(left, scl)), MaxX: match.Float32(x + match.ToCommon(right, scl)),
		MinY: match.Float32(y - match.ToCommon(below, scl)), MaxY: match.Float32(y + match.ToCommon(above, scl)),
	}, true
}
