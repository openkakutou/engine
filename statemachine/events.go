package statemachine

import (
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// eventControllers are reported as events with their parameters, for the
// game to draw (backlog item 052); the full Explod and helper lifecycle is
// item 029.
var eventControllers = [...]string{"PalFX", "RemapPal", "MakeDust", "GameMakeAnim", "ForceFeedback", "EnvShake", "AfterImage", "AfterImageTime",
	"StopSnd", "EnvColor", "BGPalFX", "AllPalFX", "VictoryQuote"}

func init() {
	for _, t := range eventControllers {
		RegisterController(t, func(ctrl cns.Controller, ctx evaluator.Context) (evaluator.Context, error) {
			ctx.Events = append(ctx.Events, controllerEvent(t, ctrl, &ctx))
			return ctx, nil
		})
	}
	RegisterController("SprPriority", applySprPriority)
	RegisterController("Width", applyWidth)
	RegisterController("FallEnvShake", applyFallEnvShake)
	RegisterController("ScreenBound", applyScreenBound)
}

// controllerEvent records ctrl's parameters: each comma-separated part is
// evaluated; one that does not evaluate (an F-prefixed animation, a word)
// leaves only the text.
func controllerEvent(typ string, ctrl cns.Controller, ctx *evaluator.Context) evaluator.ControllerEvent {
	e := evaluator.ControllerEvent{Type: typ}
	for name, raw := range ctrl.Parameters {
		p := evaluator.EventParam{Name: name, Raw: strings.TrimSpace(raw)}
		for _, part := range evaluator.SplitList(raw) {
			v, err := evaluator.EvaluateMut(strings.TrimSpace(part), ctx)
			if err != nil {
				p.Values = nil
				break
			}
			p.Values = append(p.Values, v.Float())
		}
		e.Params = append(e.Params, p)
	}
	return e
}

// applySprPriority is sprPriority.Run: value (0) is the draw priority.
func applySprPriority(ctrl cns.Controller, ctx evaluator.Context) (evaluator.Context, error) {
	v, _, err := evalOptional(ctrl, "value", &ctx)
	if err != nil {
		return ctx, err
	}
	ctx.SprPriority = int(v)
	return ctx, nil
}

// applyWidth is width.Run's edge: the front and back widths against the
// screen edges, for this tick. The edge parameter sets them, and so does
// value, which the compiler keeps only when neither edge nor player is
// written (compiler_functions.go:2618-2652, bytecode.go:10281-10289).
// shortcut: only the push box is not applied, the player width (player, and
// the player half of value); redirectid is not read, so the controller acts
// on its own fighter, where redirscale (the ratio of the two base local
// scales) is 1. Upgrade with the push and with redirectid.
func applyWidth(ctrl cns.Controller, ctx evaluator.Context) (evaluator.Context, error) {
	key := "edge"
	_, hasEdge := ctrl.Parameters["edge"]
	_, hasPlayer := ctrl.Parameters["player"]
	if !hasEdge && !hasPlayer {
		key = "value"
	}
	raw, ok := ctrl.Parameters[key]
	if !ok || strings.TrimSpace(raw) == "" {
		return ctx, nil
	}
	// width.Run: the second value is 0 when only one is given.
	var edge [2]float64
	for i, part := range evaluator.SplitList(raw) {
		if i > 1 {
			break
		}
		v, err := evalPart(ctrl, key, part, &ctx)
		if err != nil {
			return ctx, err
		}
		edge[i] = v.Float()
	}
	ctx.WidthEdge = edge
	return ctx, nil
}

// applyFallEnvShake is fallEnvShake.Run (bytecode.go): the HitDef's
// fall.envshake, when it has a time, is reported as an EnvShake event, then
// spent so it does not shake again.
func applyFallEnvShake(_ cns.Controller, ctx evaluator.Context) (evaluator.Context, error) {
	s := ctx.GetHit.FallEnvShake
	if s.Time <= 0 {
		return ctx, nil
	}
	ctx.Events = append(ctx.Events, evaluator.ControllerEvent{Type: "EnvShake", Params: []evaluator.EventParam{
		{Name: "time", Values: []float64{float64(s.Time)}},
		{Name: "freq", Values: []float64{s.Freq}},
		{Name: "ampl", Values: []float64{s.Ampl}},
		{Name: "phase", Values: []float64{s.Phase}},
	}})
	ctx.GetHit.FallEnvShake.Time = 0
	return ctx, nil
}

// applyScreenBound is screenBound.Run (bytecode.go): value and movecamera
// (x, y), each false when not given, as MUGEN does, hold for this tick.
func applyScreenBound(ctrl cns.Controller, ctx evaluator.Context) (evaluator.Context, error) {
	v, _, err := evalOptional(ctrl, "value", &ctx)
	if err != nil {
		return ctx, err
	}
	ctx.ScreenBound = v != 0
	ctx.MoveCamera = [2]bool{}
	if raw, ok := ctrl.Parameters["movecamera"]; ok {
		for i, part := range evaluator.SplitList(raw) {
			if i > 1 || part == "" {
				break
			}
			m, err := evalPart(ctrl, "movecamera", part, &ctx)
			if err != nil {
				return ctx, err
			}
			ctx.MoveCamera[i] = m.Bool()
		}
	}
	return ctx, nil
}
