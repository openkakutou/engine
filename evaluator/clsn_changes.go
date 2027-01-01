package evaluator

import (
	"slices"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/hitdetect"
)

// ClsnOverride is a box an OverrideClsn asks for in a group of boxes (1 Clsn1, 2 Clsn2, 3 the size box), its edges as
// a .air file writes them (left, top, right, bottom), in the space of the fighter it is asked of (ClsnOverride, v1.0.0,
// char.go:254-258). An Index of -1 is every box of the group and a Rect of zeros takes them away.
type ClsnOverride struct {
	Group, Index int
	Rect         [4]float64
}

// ClsnChanges is what TransformClsn and OverrideClsn made of the boxes of a fighter for the tick; the tick after starts
// over (char.go:11864-11867). What the scale leaves to the boxes outlives the tick: see ClsnScaleKept.
type ClsnChanges struct {
	// ScaleMul is the product of the scales the tick's TransformClsn gave, once Scaled is set: the zero value is no change,
	// which is 1 times 1 (c.clsnScaleMul).
	ScaleMul [2]float64
	Scaled   bool
	// Angle turns the boxes, in degrees.
	Angle     float64
	Overrides []ClsnOverride
}

// ClsnScaleKept is the factor the scale of the boxes was last multiplied by: c.clsnScale, which the box tests read, is
// refreshed only when the animation changes (changeAnimEx, v1.0.0, char.go:4685) and when a TransformClsn writes a scale
// (bytecode.go:14947), so what it held lasts until then. The zero value is no factor, which is 1 times 1.
type ClsnScaleKept struct {
	Mul [2]float64
	Set bool
}

// RefreshClsnScale is updateClsnScale (v1.0.0, char.go:7827-7849): the scale of the boxes takes the product of the tick's
// TransformClsn scales, which is none but for a tick that wrote one.
func (c *Context) RefreshClsnScale() {
	c.ClsnScaleKept = ClsnScaleKept{Mul: c.ClsnChanges.ScaleMul, Set: c.ClsnChanges.Scaled}
}

// HasClsnOverrides reports that the boxes of the fighter are not the ones of its frame: a box test must go through
// ClsnEdges for them.
func (c *Context) HasClsnOverrides() bool { return len(c.ClsnChanges.Overrides) > 0 }

// clsnScaleMul is the scale a TransformClsn multiplies the boxes by, 1 without one (clsnScaleMul, v1.0.0, char.go:3501).
func (c *Context) clsnScaleMul() (x, y float64) {
	return c.ClsnScaleKept.Mul[0], c.ClsnScaleKept.Mul[1]
}

// ClsnEdges are the boxes of a group of the frame the fighter shows, boxes, with what an OverrideClsn made of them
// (getClsn, v1.0.0, char.go:10211-10290): copies, as the frame's own are never changed.
func (c *Context) ClsnEdges(boxes []air.ClsnBox, group int) []hitdetect.Edges {
	edges := make([]hitdetect.Edges, len(boxes))
	for i, box := range boxes {
		edges[i] = hitdetect.Edges{
			Left: float64(min(box.Left, box.Right)), Top: float64(min(box.Top, box.Bottom)),
			Right: float64(max(box.Left, box.Right)), Bottom: float64(max(box.Top, box.Bottom)),
		}
	}
	return applyOverrides(edges, group, c.ClsnChanges.Overrides)
}

// applyOverrides is getClsn's loop over the modifiers of a group (char.go:10241-10282).
func applyOverrides(edges []hitdetect.Edges, group int, overrides []ClsnOverride) []hitdetect.Edges {
	for _, mod := range overrides {
		if mod.Group != group {
			continue
		}
		rect := hitdetect.Edges{Left: mod.Rect[0], Top: mod.Rect[1], Right: mod.Rect[2], Bottom: mod.Rect[3]}
		switch {
		case mod.Rect == [4]float64{}:
			edges = withoutBoxes(edges, mod.Index)
		case mod.Index == -1:
			for i := range edges {
				edges[i] = rect
			}
		case mod.Index >= len(edges):
			edges = append(edges, rect)
		case mod.Index >= 0:
			edges[mod.Index] = rect
		}
	}
	return edges
}

// withoutBoxes is the boxes less the one at index, every one for -1; an index out of them takes none.
func withoutBoxes(edges []hitdetect.Edges, index int) []hitdetect.Edges {
	if index == -1 {
		return edges[:0]
	}
	if index >= 0 && index < len(edges) {
		return slices.Delete(edges, index, index+1)
	}
	return edges
}

// sizeEdges is the size box of the fighter, in its own space, with what an OverrideClsn made of it: none when one took it
// away (sizeToBox, getClsn, v1.0.0, char.go:10185-10198).
func (c *Context) sizeEdges() []hitdetect.Edges {
	front, back := c.Body.Widths(c.Consts, c.Scl())
	above, below := c.Body.Heights(c.Consts, c.Scl())
	box := hitdetect.Edges{Left: min(-back, front), Top: min(-above, below), Right: max(-back, front), Bottom: max(-above, below)}
	return applyOverrides([]hitdetect.Edges{box}, 3, c.ClsnChanges.Overrides)
}

// SizeBox is the first size box of the fighter in its own space, none when an OverrideClsn took it away
// (getAnySizeBox, v1.0.0, char.go:10200-10207).
func (c *Context) SizeBox() (hitdetect.Edges, bool) {
	edges := c.sizeEdges()
	if len(edges) == 0 {
		return hitdetect.Edges{}, false
	}
	return edges[0], true
}
