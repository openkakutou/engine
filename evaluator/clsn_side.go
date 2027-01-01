package evaluator

import (
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/hitdetect"
	"github.com/openkakutou/engine/v2/match"
)

// ClsnSide is one side of a box test: the boxes of a group of a fighter, or of a projectile, with the place, the facing and
// the space they are tested in.
type ClsnSide struct {
	Position match.Position
	Facing   match.Facing
	Space    hitdetect.Space
	// Boxes are the boxes of the frame, as they are written.
	Boxes []air.ClsnBox
	// Edges are the boxes once an OverrideClsn changed them, or the size box: they stand for Boxes when Changed is set.
	Edges   []hitdetect.Edges
	Changed bool
}

// ClsnSideOf is the boxes of a group of the fighter, as its frame gives them (1 Clsn1, 2 Clsn2), with what an OverrideClsn
// made of them (getClsn, v1.0.0, char.go:10211-10290).
func (c *Context) ClsnSideOf(boxes []air.ClsnBox, group int) ClsnSide {
	side := ClsnSide{Position: c.DrawnAt(c.Position), Facing: c.Facing, Space: c.ClsnSpace(), Boxes: boxes}
	if c.HasClsnOverrides() {
		side.Edges, side.Changed = c.ClsnEdges(boxes, group), true
	}
	return side
}

// sizeSide is the size box of the fighter: never scaled nor turned (char.go:10486-10504), none when an OverrideClsn took it
// away.
func (c *Context) sizeSide() ClsnSide {
	scl := c.Scl()
	return ClsnSide{
		Position: c.DrawnAt(c.Position), Facing: c.Facing, Space: hitdetect.Space{Pos: scl, Anim: scl, XScale: 1, YScale: 1},
		Edges: c.sizeEdges(), Changed: true,
	}
}

func (s ClsnSide) edges() []hitdetect.Edges {
	if s.Changed {
		return s.Edges
	}
	edges := make([]hitdetect.Edges, len(s.Boxes))
	for i, box := range s.Boxes {
		edges[i] = hitdetect.Edges{Left: float64(box.Left), Top: float64(box.Top), Right: float64(box.Right), Bottom: float64(box.Bottom)}
	}
	return edges
}

// BoxesTouch reports that a box of one side touches a box of the other (clsnOverlap, v1.0.0, system.go:2092-2160): with the
// scale and the angle a TransformClsn gave, and the boxes an OverrideClsn changed. Sides none of which has a box changed go
// through the test on the boxes as the frames give them, which allocates nothing.
func BoxesTouch(a, b ClsnSide) bool {
	if !a.Changed && !b.Changed {
		return hitdetect.BoxesOverlapIn(a.Position, a.Facing, a.Boxes, a.Space, b.Position, b.Facing, b.Boxes, b.Space)
	}
	return hitdetect.EdgesOverlapIn(a.Position, a.Facing, a.edges(), a.Space, b.Position, b.Facing, b.edges(), b.Space)
}

// boxSide is the boxes of that kind of the frame the fighter is to show; false without an animation.
func (c *Context) boxSide(kind boxKind) (ClsnSide, bool) {
	anim, ok := currentAnimation(c)
	if !ok {
		return ClsnSide{}, false
	}
	if kind == boxSize {
		return c.sizeSide(), true
	}
	return c.ClsnSideOf(c.shownClsn(anim, kind), int(kind)), true
}
