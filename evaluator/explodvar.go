package evaluator

import (
	"fmt"

	"github.com/openkakutou/engine/v2/match"
)

// ExplodState is an explod as ExplodVar reads it: as the controllers of the turn have left it, before the update of the
// tick (Explod, v1.0.0, char.go:1590-1680). Lengths are in the content's units, y down.
type ExplodState struct {
	ID, Anim int
	// AnimElapsed is how long its animation has played.
	AnimElapsed int
	// Common is an animation of a common file, which lasts CommonLength ticks, 0 for one the host did not tell.
	Common       bool
	CommonLength int
	Time         int
	// Slot is the player it belongs to.
	Slot int
	// Pos is its place in its space, the camera not taken off.
	Pos, Vel, Accel, Scale [2]float64
	Angle                  float64
	Facing                 match.Facing
	BindTime, RemoveTime   int
	PauseMoveTime          int
	SprPriority, LayerNo   int
	HoldsInHitPause        bool
	// Bound is the fighter it is bound to, when IsBound.
	Bound   TargetRef
	IsBound bool
	// BindID is the bindid the explod was given (HasBindID), whoever it names.
	BindID    int
	HasBindID bool
	// Remaps are the palette remaps it is drawn with.
	Remaps PalRemaps
}

// explodReader reads one variable of an explod for ctx, its owner.
type explodReader func(ctx *Context, e *ExplodState) Value

// compileExplodVar is ExplodVar(id, index, name): the explod of the fighter with that id, any for a negative one, index
// counting from 0 those that match in the order they were made. Without such an explod it reads 0
// (Char.explodVar, v1.0.0, char.go:5727-5815, bytecode.go:3803-3913).
func compileExplodVar(n callNode) code {
	if len(n.args) != 3 {
		return failing(fmt.Errorf("evaluator: ExplodVar() expects 3 arguments, got %d", len(n.args)))
	}
	name, ok := n.args[2].(identifierNode)
	if !ok {
		return failing(fmt.Errorf("evaluator: ExplodVar() expects a variable name"))
	}
	if length := explodLength(name.name); length != nil {
		isPosX := name.name == "pos x"
		// The camera is taken off xshear too, a slip of v1.0.0 (bytecode.go:3875-3883).
		// shortcut: the engine reads no xshear, so that is all there is to read.
		isXShear := name.name == "xshear"
		return apply2To(n.args[0], n.args[1], func(ctx *Context, id, index Value) Value {
			v := 0.0
			e, found := ctx.explodSeen(id, index)
			if found {
				v = length(&e)
			}
			v = ctx.toReader(v)
			if isPosX || isXShear {
				v = float64(float32(v) - float32(match.FromCommon(viewCamera(ctx).Pos[0], ctx.Scl())))
			}
			return floatValue(v)
		})
	}
	read := explodVariable(name.name)
	if read == nil {
		return failing(fmt.Errorf("evaluator: ExplodVar: unknown variable %q", name.name))
	}
	return apply2To(n.args[0], n.args[1], func(ctx *Context, id, index Value) Value {
		if id.Kind == KindUndefined {
			return undefined
		}
		e, found := ctx.explodSeen(id, index)
		if !found {
			return intValue(0)
		}
		return read(ctx, &e)
	})
}

// explodSeen is the explod ExplodVar names, found false for none: a negative index is no explod.
func (c *Context) explodSeen(id, index Value) (e ExplodState, found bool) {
	run := c.runner()
	if id.Kind == KindUndefined || index.Int() < 0 || run.SeeExplod == nil {
		return ExplodState{}, false
	}
	return run.SeeExplod(run, c, id.Int(), index.Int())
}

// explodLength reads the variables that are lengths, given in the space of the reader; nil for another.
func explodLength(name string) func(e *ExplodState) float64 {
	switch name {
	case "accel x":
		return func(e *ExplodState) float64 { return e.Accel[0] }
	case "accel y":
		return func(e *ExplodState) float64 { return e.Accel[1] }
	case "vel x":
		return func(e *ExplodState) float64 { return e.Vel[0] }
	case "vel y":
		return func(e *ExplodState) float64 { return e.Vel[1] }
	case "pos x":
		return func(e *ExplodState) float64 { return e.Pos[0] }
	case "pos y":
		return func(e *ExplodState) float64 { return e.Pos[1] }
	case "accel z", "vel z", "pos z", "xshear":
		return func(*ExplodState) float64 { return 0 }
	}
	return nil
}

// explodVariable reads the other variables, nil for an unknown one.
// shortcut: the xangle, yangle and friction of an explod are not read by the engine: they are always those of an explod
// that writes none.
func explodVariable(name string) explodReader {
	switch name {
	case "angle":
		return func(_ *Context, e *ExplodState) Value { return floatValue(match.Float32(e.Angle)) }
	case "angle x", "angle y":
		return func(*Context, *ExplodState) Value { return floatValue(0) }
	case "friction x", "friction y", "friction z":
		return func(*Context, *ExplodState) Value { return floatValue(1) }
	case "scale x":
		return func(_ *Context, e *ExplodState) Value { return floatValue(match.Float32(e.Scale[0])) }
	case "scale y":
		return func(_ *Context, e *ExplodState) Value { return floatValue(match.Float32(e.Scale[1])) }
	case "ignorehitpause":
		return func(_ *Context, e *ExplodState) Value { return boolValue(!e.HoldsInHitPause) }
	case "animelem":
		return func(ctx *Context, e *ExplodState) Value { return explodElement(ctx, e, true) }
	case "animelemtime":
		return func(ctx *Context, e *ExplodState) Value { return explodElement(ctx, e, false) }
	}
	read := explodNumber(name)
	if read == nil {
		return nil
	}
	return func(ctx *Context, e *ExplodState) Value { return intValue(float64(read(ctx, e))) }
}

// explodNumber reads the variables that are whole numbers, nil for another.
func explodNumber(name string) func(ctx *Context, e *ExplodState) int {
	switch name {
	case "anim":
		return func(_ *Context, e *ExplodState) int { return e.Anim }
	case "animplayerno", "spriteplayerno":
		return func(_ *Context, e *ExplodState) int { return e.animPlayerNo() }
	case "animtime":
		return explodAnimTime
	case "bindid":
		return explodBindID
	case "bindtime":
		return func(_ *Context, e *ExplodState) int { return e.BindTime }
	case "drawpal.group":
		return func(ctx *Context, e *ExplodState) int { return ctx.effectDrawPal(e.Remaps, 0) }
	case "drawpal.index":
		return func(ctx *Context, e *ExplodState) int { return ctx.effectDrawPal(e.Remaps, 1) }
	case "facing":
		return func(_ *Context, e *ExplodState) int { return int(facingSign(e.Facing)) }
	case "id":
		return func(_ *Context, e *ExplodState) int { return e.ID }
	case "layerno":
		return func(_ *Context, e *ExplodState) int { return e.LayerNo }
	case "pausemovetime":
		return func(_ *Context, e *ExplodState) int { return e.PauseMoveTime }
	case "removetime":
		return func(_ *Context, e *ExplodState) int { return e.RemoveTime }
	case "sprpriority":
		return func(_ *Context, e *ExplodState) int { return e.SprPriority }
	case "time":
		return func(_ *Context, e *ExplodState) int { return e.Time }
	}
	return nil
}

// animPlayerNo is 0 for an animation of a common file (Explod.setAnim, v1.0.0, char.go:1886-1890).
func (e *ExplodState) animPlayerNo() int {
	if e.Common {
		return 0
	}
	return e.Slot + 1
}

// noBindID is the bindid of an explod bound to nobody (v1.0.0, char.go:1720).
const noBindID = -2

func explodBindID(ctx *Context, e *ExplodState) int {
	if e.HasBindID && e.BindID != -1 { // -1 is the fighter that is Bound
		return e.BindID
	}
	if !e.IsBound {
		return noBindID
	}
	return ctx.runner().idOfRef(e.Bound)
}

func explodAnimTime(ctx *Context, e *ExplodState) int {
	if e.Common {
		return e.AnimElapsed - e.CommonLength
	}
	anim := ctx.Anims[e.Anim]
	if len(anim.Frames) == 0 {
		return 0
	}
	return curTime(anim, e.AnimElapsed) - totalTime(anim)
}

// explodElement is the element shown, from 1, or how long it has been.
// shortcut: undefined for an animation of a common file, whose elements the engine is not told.
func explodElement(ctx *Context, e *ExplodState, number bool) Value {
	anim := ctx.Anims[e.Anim]
	if e.Common || len(anim.Frames) == 0 {
		return undefined
	}
	elem, elapsed := ElementAt(anim, e.AnimElapsed)
	if number {
		return intValue(float64(elem + 1))
	}
	return intValue(float64(elapsed))
}
