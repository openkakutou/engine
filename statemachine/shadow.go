package statemachine

import (
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

func init() {
	registerActing("ModifyShadow", func(ctrl cns.Controller, runner, on *evaluator.Context) error {
		return applyModifyShadow(ctrl, runner, on, &on.Shadow)
	})
	registerActing("ModifyReflection", func(ctrl cns.Controller, runner, on *evaluator.Context) error {
		return applyModifyShadow(ctrl, runner, on, &on.Reflection)
	})
}

// applyModifyShadow is ModifyShadow or ModifyReflection (bytecode.go:15193-15290, 15293 and what follows): each
// parameter written sets its field of the modifiers m of on for the tick, the others staying as they were. The offset
// and the window are in the space of on, and the animation and its sprites are those of the runner's player unless
// the parameters name another (getShadowReflectionSprite, char.go:7306-7322).
// shortcut: the shader parameters are not read.
func applyModifyShadow(ctrl cns.Controller, runner, on *evaluator.Context, m *evaluator.ShadowModifiers) error {
	floats := []struct {
		key string
		dst *float64
	}{{"xscale", &m.XScale}, {"yscale", &m.YScale}, {"xshear", &m.XShear}, {"angle", &m.Angle}, {"xangle", &m.XAngle}, {"yangle", &m.YAngle}, {"focallength", &m.FocalLength}}
	for _, p := range floats {
		v, ok, err := evalOptional(ctrl, p.key, runner)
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
		v, ok, err := evalOptional(ctrl, p.key, runner)
		if err != nil {
			return err
		}
		if ok {
			*p.dst = int(v)
		}
	}
	if v, ok, err := evalOptional(ctrl, "intensity", runner); err != nil {
		return err
	} else if ok {
		m.HasIntensity, m.Intensity = true, min(max(int(v), 0), 255)
	}
	if v, ok, err := evalOptional(ctrl, "keeptransform", runner); err != nil {
		return err
	} else if ok {
		m.DropTransform = v == 0
	}
	if v, ok, err := evalOptional(ctrl, "projection", runner); err != nil {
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
			v, err := evalPart(ctrl, "color", part, runner)
			if err != nil {
				return err
			}
			color[i] = min(max(v.Int(), 0), 255)
		}
		m.HasColor, m.Color = true, color
	}
	scale := spaceScale(runner, on)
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
			v, err := evalPart(ctrl, p.key, part, runner)
			if err != nil {
				return err
			}
			p.dst[i] = match.ToCommon(v.Float(), scale)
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
			v, err := evaluator.EvaluateMut(rest, runner)
			if err != nil {
				return err
			}
			m.HasAnim, m.AnimNo = true, v.Int()
			giveOwnersAnimation(runner, on, m)
		}
	}
	return nil
}

// giveOwnersAnimation makes the animation and the sprites of a shadow the runner's own, when it shows on another
// fighter and the controller names no player for them.
func giveOwnersAnimation(runner, on *evaluator.Context, m *evaluator.ShadowModifiers) {
	if on == runner {
		return
	}
	player := runner.SelfSlot() + 1
	if m.AnimPlayerNo == 0 {
		m.AnimPlayerNo = player
	}
	if m.SpritePlayerNo == 0 {
		m.SpritePlayerNo = player
	}
}
