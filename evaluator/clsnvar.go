package evaluator

import (
	"fmt"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/hitdetect"
)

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

func edgeOf(name string) func(b hitdetect.Edges) float64 {
	switch name {
	case "back":
		return func(b hitdetect.Edges) float64 { return b.Left }
	case "top":
		return func(b hitdetect.Edges) float64 { return b.Top }
	case "front":
		return func(b hitdetect.Edges) float64 { return b.Right }
	case "bottom":
		return func(b hitdetect.Edges) float64 { return b.Bottom }
	}
	return nil
}

// boxesOf are the boxes of that kind of the frame the fighter shows, none without an animation, with what an OverrideClsn
// made of them; its size box needs none (getClsn, v1.0.0, char.go:10211-10290). The edges are as the .air file writes them,
// from the fighter, x the way it faces, y down.
func (c *Context) boxesOf(kind boxKind) []hitdetect.Edges {
	if kind == boxSize {
		return c.sizeEdges()
	}
	anim, ok := currentAnimation(c)
	if !ok {
		return c.ClsnEdges(nil, int(kind))
	}
	return c.ClsnEdges(c.shownClsn(anim, kind), int(kind))
}

// shownClsn are the Clsn1 or the Clsn2 of the frame of anim the fighter shows.
func (c *Context) shownClsn(anim air.Animation, kind boxKind) []air.ClsnBox {
	elem, _ := ElementAt(anim, c.boxesTime())
	if kind == boxClsn1 {
		return anim.Frames[elem].Clsn1
	}
	return anim.Frames[elem].Clsn2
}
