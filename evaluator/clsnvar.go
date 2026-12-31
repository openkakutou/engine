package evaluator

import (
	"fmt"

	"github.com/openkakutou/character/air"
)

// boxEdges are the edges of a box as the .air file writes them, from the fighter, x the way it faces, y down.
type boxEdges struct{ back, top, front, bottom float64 }

// compileClsnVar is ClsnVar(box, index, edge): an edge of the index-th box of that kind of the frame the fighter shows,
// undefined without one (v1.0.0, bytecode.go:3769-3786). The kind and the edge are names.
func compileClsnVar(n callNode) code {
	if len(n.args) != 3 {
		return failing(fmt.Errorf("evaluator: ClsnVar() expects 3 arguments, got %d", len(n.args)))
	}
	kind, err := boxKindOf(n.args[0])
	if err != nil {
		return failing(err)
	}
	name, _ := n.args[2].(identifierNode)
	edge := edgeOf(name.name)
	if edge == nil {
		return failing(fmt.Errorf("evaluator: ClsnVar() expects Back, Top, Front or Bottom"))
	}
	return apply(compile(n.args[1]), func(ctx *Context, index Value) Value {
		boxes := ctx.boxesOf(kind)
		if index.Int() < 0 || index.Int() >= len(boxes) {
			return undefined
		}
		return floatValue(ctx.toReader(edge(boxes[index.Int()])))
	})
}

func edgeOf(name string) func(b boxEdges) float64 {
	switch name {
	case "back":
		return func(b boxEdges) float64 { return b.back }
	case "top":
		return func(b boxEdges) float64 { return b.top }
	case "front":
		return func(b boxEdges) float64 { return b.front }
	case "bottom":
		return func(b boxEdges) float64 { return b.bottom }
	}
	return nil
}

// boxesOf are the boxes of that kind of the frame the fighter shows, none without an animation; its size box needs none
// (getClsn, v1.0.0, char.go:10211-10239).
func (c *Context) boxesOf(kind boxKind) []boxEdges {
	if kind == boxSize {
		front, back := c.Body.Widths(c.Consts, c.Scl())
		above, below := c.Body.Heights(c.Consts, c.Scl())
		return []boxEdges{{back: min(-back, front), top: min(-above, below), front: max(-back, front), bottom: max(-above, below)}}
	}
	anim, ok := currentAnimation(c)
	if !ok {
		return nil
	}
	written := c.shownClsn(anim, kind)
	edges := make([]boxEdges, len(written))
	for i, box := range written {
		edges[i] = boxEdges{
			back: float64(min(box.Left, box.Right)), top: float64(min(box.Top, box.Bottom)),
			front: float64(max(box.Left, box.Right)), bottom: float64(max(box.Top, box.Bottom)),
		}
	}
	return edges
}

// shownClsn are the Clsn1 or the Clsn2 of the frame of anim the fighter shows.
func (c *Context) shownClsn(anim air.Animation, kind boxKind) []air.ClsnBox {
	elem, _ := ElementAt(anim, c.boxesTime())
	if kind == boxClsn1 {
		return anim.Frames[elem].Clsn1
	}
	return anim.Frames[elem].Clsn2
}
