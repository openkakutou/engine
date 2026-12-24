package statemachine

import (
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	RegisterController("ModifyShadow", func(ctrl cns.Controller, ctx *evaluator.Context) error {
		return applyModifyShadow(ctrl, ctx, "ModifyShadow", &ctx.Shadow)
	})
	RegisterController("ModifyReflection", func(ctrl cns.Controller, ctx *evaluator.Context) error {
		return applyModifyShadow(ctrl, ctx, "ModifyReflection", &ctx.Reflection)
	})
}

// applyModifyShadow is ModifyShadow or ModifyReflection (bytecode.go:16570-16700 and
// what follows): each parameter written sets its field of the fighter's modifiers
// for the tick, the others staying as they were.
// shortcut: redirectid is not read, so the offset and window are not scaled by the
// ratio of two local scales; the shader parameters are not read.
func applyModifyShadow(ctrl cns.Controller, ctx *evaluator.Context, name string, m *evaluator.ShadowModifiers) error {
	floats := []struct {
		key string
		dst *float64
	}{{"xscale", &m.XScale}, {"yscale", &m.YScale}, {"xshear", &m.XShear}, {"angle", &m.Angle}, {"xangle", &m.XAngle}, {"yangle", &m.YAngle}, {"focallength", &m.FocalLength}}
	for _, p := range floats {
		v, ok, err := evalOptional(ctrl, p.key, ctx)
		if err != nil {
			return err
		}
		if ok {
			*p.dst = v
		}
	}
	for _, p := range []struct {
		key string
		dst *int
	}{{"animplayerno", &m.AnimPlayerNo}, {"spriteplayerno", &m.SpritePlayerNo}, {"animelem", &m.AnimElem}} {
		v, ok, err := evalOptional(ctrl, p.key, ctx)
		if err != nil {
			return err
		}
		if ok {
			*p.dst = int(v)
		}
	}
	if v, ok, err := evalOptional(ctrl, "intensity", ctx); err != nil {
		return err
	} else if ok {
		m.HasIntensity, m.Intensity = true, min(max(int(v), 0), 255)
	}
	if v, ok, err := evalOptional(ctrl, "keeptransform", ctx); err != nil {
		return err
	} else if ok {
		m.DropTransform = v == 0
	}
	if v, ok, err := evalOptional(ctrl, "projection", ctx); err != nil {
		return err
	} else if ok {
		m.HasProjection, m.Projection = true, int(v)
	}
	if raw, ok := ctrl.Parameters["color"]; ok {
		var color [3]int
		for i, part := range evaluator.SplitList(raw) {
			if i > 2 || part == "" {
				break
			}
			v, err := evalPart(ctrl, "color", part, ctx)
			if err != nil {
				return err
			}
			color[i] = min(max(v.Int(), 0), 255)
		}
		m.HasColor, m.Color = true, color
	}
	for _, p := range []struct {
		key string
		dst []float64
	}{{"offset", m.Offset[:]}, {"window", m.Window[:]}} {
		raw, ok := ctrl.Parameters[p.key]
		if !ok {
			continue
		}
		parts := evaluator.SplitList(raw)
		if p.key == "window" && len(parts) < 4 {
			continue // Ikemen GO warns of an invalid window
		}
		for i, part := range parts {
			if i >= len(p.dst) || part == "" {
				break
			}
			v, err := evalPart(ctrl, p.key, part, ctx)
			if err != nil {
				return err
			}
			p.dst[i] = v.Float()
		}
	}
	if raw, ok := ctrl.Parameters["anim"]; ok {
		parts := evaluator.SplitList(raw)
		if len(parts) > 0 {
			first := strings.TrimSpace(parts[0])
			prefix, rest := playSndPrefix(first)
			m.AnimFFX = ""
			if prefix != 0 {
				m.AnimFFX = string(prefix)
			}
			v, err := evaluator.EvaluateMut(rest, ctx)
			if err != nil {
				return err
			}
			m.HasAnim, m.AnimNo = true, v.Int()
		}
	}
	return nil
}
