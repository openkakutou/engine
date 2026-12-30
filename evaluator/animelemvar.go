package evaluator

import (
	"fmt"
	"strings"

	"github.com/openkakutou/character/air"
)

// compileAnimElemVar is AnimElemVar(name): a value of the element being shown, as its line of the .air file writes it
// (v1.0.0, bytecode.go:3245-3290), undefined with no animation. Its argument is a name, never evaluated.
func compileAnimElemVar(n callNode) code {
	if len(n.args) != 1 {
		return failing(fmt.Errorf("evaluator: AnimElemVar() expects 1 argument, got %d", len(n.args)))
	}
	id, ok := n.args[0].(identifierNode)
	if !ok {
		return failing(fmt.Errorf("evaluator: AnimElemVar() expects a name, e.g. AnimElemVar(NumClsn1)"))
	}
	read := frameVariable(id.name)
	if read == nil {
		return failing(fmt.Errorf("evaluator: AnimElemVar: unknown variable %q", id.name))
	}
	return reading(func(ctx *Context) Value {
		anim, ok := currentAnimation(ctx)
		if !ok {
			return undefined
		}
		elem, _ := ElementAt(anim, ctx.AnimElapsed)
		return read(anim.Frames[elem])
	})
}

// frameVariable reads the AnimElemVar called name, nil for an unknown one. An offset is the one of the mirrored
// sprite: negated on the axis the frame flips (ReadAnimFrame, v1.0.0, anim.go:73-86).
func frameVariable(name string) func(f air.Frame) Value {
	switch name {
	case "alphadest":
		return func(f air.Frame) Value {
			_, dst, _ := f.Alphas()
			return intValue(float64(dst))
		}
	case "alphasource":
		return func(f air.Frame) Value {
			src, _, _ := f.Alphas()
			return intValue(float64(src))
		}
	case "angle":
		return func(f air.Frame) Value { return writtenOr(f.Angle, 0) }
	case "group":
		return func(f air.Frame) Value { return intValue(float64(f.Group)) }
	case "hflip":
		return func(f air.Frame) Value { return boolValue(flips(f, air.FlipH)) }
	case "image":
		return func(f air.Frame) Value { return intValue(float64(f.Image)) }
	case "numclsn1":
		return func(f air.Frame) Value { return intValue(float64(len(f.Clsn1))) }
	case "numclsn2":
		return func(f air.Frame) Value { return intValue(float64(len(f.Clsn2))) }
	case "time":
		return func(f air.Frame) Value { return intValue(float64(f.Time)) }
	case "vflip":
		return func(f air.Frame) Value { return boolValue(flips(f, air.FlipV)) }
	case "xoffset":
		return func(f air.Frame) Value { return flippedOffset(f.X, flips(f, air.FlipH)) }
	case "xscale":
		return func(f air.Frame) Value { return writtenOr(f.XScale, 1) }
	case "yoffset":
		return func(f air.Frame) Value { return flippedOffset(f.Y, flips(f, air.FlipV)) }
	case "yscale":
		return func(f air.Frame) Value { return writtenOr(f.YScale, 1) }
	}
	return nil
}

func flips(f air.Frame, axis air.Flip) bool { return strings.Contains(string(f.Flip), string(axis)) }

func flippedOffset(offset int, flipped bool) Value {
	if flipped {
		offset = -offset
	}
	return intValue(float64(offset))
}

// writtenOr is an optional field of a frame, in Ikemen GO's single precision.
func writtenOr(field *float64, unwritten float64) Value {
	if field == nil {
		return floatValue(unwritten)
	}
	return floatValue(float64(float32(*field)))
}

// compileHitByAttr is HitByAttr(attr): whether the fighter's HitBy and NotHitBy slots let an attack of these attributes
// hit it now; none does while it is unhittable (hitByAttrTrigger, v1.0.0, char.go:10522-10533).
func compileHitByAttr(n callNode) code {
	words := make([]string, len(n.args))
	for i, arg := range n.args {
		id, ok := arg.(identifierNode)
		if !ok {
			return failing(fmt.Errorf("evaluator: HitByAttr() expects an attribute, e.g. HitByAttr(SCA, NA)"))
		}
		words[i] = id.name
	}
	attr, err := ParseAttr(strings.Join(words, ","), false)
	if err != nil {
		return failing(err)
	}
	return reading(func(ctx *Context) Value {
		return boolValue(ctx.UnhittableTime <= 0 && HittableBy(ctx.HitBy, attr))
	})
}
