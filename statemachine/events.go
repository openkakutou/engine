package statemachine

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// eventControllers are reported as events with their parameters, for the
// game to draw (backlog item 052); the full Explod and helper lifecycle is
// item 029.
var eventControllers = [...]string{"ForceFeedback", "AfterImage", "AfterImageTime",
	"EnvColor", "BGPalFX", "AllPalFX", "VictoryQuote"}

func init() {
	for _, t := range eventControllers {
		RegisterController(t, func(ctrl cns.Controller, ctx *evaluator.Context) error {
			event := controllerEvent(t, ctrl, ctx)
			ctx.Events = append(ctx.Events, event)
			if t == "BGPalFX" {
				noteBGPalFX(event, ctx)
			}
			return nil
		})
	}
	RegisterController("StopSnd", applyStopSnd)
	RegisterController("SndPan", applySndPan)
	RegisterController("ModifySnd", applyModifySnd)
	registerReadingRedirect("RemapPal", applyRemapPal)
	registerReadingRedirect("LifebarAction", applyLifebarAction)
	RegisterController("GameMakeAnim", applyGameMakeAnim)
	RegisterController("MakeDust", applyMakeDust)
	registerResolved("SprPriority", applySprPriority)
	registerResolved("Width", applyWidth)
	registerResolved("Height", applyHeight)
	RegisterController("EnvShake", applyEnvShake)
	RegisterController("Zoom", applyZoom)
	RegisterController("FallEnvShake", applyFallEnvShake)
	RegisterController("ScreenBound", applyScreenBound)
}

// noteBGPalFX keeps how long the BGPalFX lasts, for PalFXVar(bg.time). One for some elements of the stage alone does not
// count (v1.0.0, bytecode.go:6072-6108).
func noteBGPalFX(event evaluator.ControllerEvent, ctx *evaluator.Context) {
	for _, chosen := range [...]string{"id", "index"} {
		if v := event.Param(chosen).Values; len(v) > 0 && v[0] >= 0 {
			return
		}
	}
	ctx.BGPalFX.Time = 0
	if v := event.Param("time").Values; len(v) > 0 {
		ctx.BGPalFX.Time = int(v[0])
	}
}

// controllerEvent records ctrl's parameters, in the order of their names so
// that two that read Random draw in the same order in every run.
func controllerEvent(typ string, ctrl cns.Controller, ctx *evaluator.Context) evaluator.ControllerEvent {
	return eventOf(typ, ctrl, ctx, slices.Sorted(maps.Keys(ctrl.Parameters)))
}

// eventOf records the named parameters of ctrl, in that order: each
// comma-separated part is evaluated; one that does not evaluate (an F-prefixed
// animation, a word) leaves only the text.
func eventOf(typ string, ctrl cns.Controller, ctx *evaluator.Context, names []string) evaluator.ControllerEvent {
	e := evaluator.ControllerEvent{Type: typ}
	for _, name := range names {
		raw, written := ctrl.Parameters[name]
		if !written {
			continue
		}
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

// applyStopSnd is stopSnd.Run (v1.0.0, bytecode.go:11302-11325): the sounds of the channel stop, those of every player for
// -1, all the caller's under -1. One the fighter asked for earlier in the tick is stopped before anyone hears it: it is taken out, so a host
// stops first, then plays the sounds of the tick.
// shortcut: a channel of -1 leaves the sounds the other players asked for in the same tick.
func applyStopSnd(ctrl cns.Controller, ctx *evaluator.Context) error {
	event := controllerEvent("StopSnd", ctrl, ctx)
	event.From = ctx.HelperSerial
	ctx.Events = append(ctx.Events, event)
	channel := -1
	if v := event.Param("channel").Values; len(v) > 0 {
		channel = int(v[0])
	}
	stopped := func(s evaluator.SoundEvent) bool { return channel < 0 || s.Channel == channel }
	ctx.TurnSounds = slices.DeleteFunc(ctx.TurnSounds, stopped)
	ctx.Sounds = slices.DeleteFunc(ctx.Sounds, stopped)
	return nil
}

// applySprPriority is sprPriority.Run: value (0) is the draw priority, layerno
// (0) the layer.
func applySprPriority(c *ResolvedController, ctx *evaluator.Context) error {
	v, _, err := c.evalParam(sprPriorityValue, ctx)
	if err != nil {
		return err
	}
	ctx.SprPriority = int(v)
	// layerno is 0 when not written, whatever the layer was (bytecode.go:10309-10321).
	layer, _, err := c.evalParam(sprPriorityLayerNo, ctx)
	if err != nil {
		return err
	}
	ctx.LayerNo = int(layer)
	return nil
}

// applyWidth is width.Run's edge and player widths: the front and back widths
// against the screen edges (edge) and of the push box (player), for this tick.
// value sets both, and the compiler keeps it only when neither edge nor player
// is written (compiler_functions.go:2618-2652, bytecode.go:10256-10293).
// shortcut: redirectid is not read, so the controller acts on its own fighter,
// where redirscale (the ratio of the two base local scales) is 1. Upgrade with
// redirectid.
func applyWidth(c *ResolvedController, ctx *evaluator.Context) error {
	// The compiler reads value only when neither edge nor player is written
	// (the table's ReadUnless).
	edge := c.param(widthEdge)
	player := c.param(widthPlayer)
	value := c.param(widthValue)
	if value.present {
		edge, player = value, value
	}
	if edge.present {
		widths, err := widthPair(c, edge, ctx)
		if err != nil {
			return err
		}
		ctx.Body.SetEdge(widths)
	}
	if player.present {
		widths, err := widthPair(c, player, ctx)
		if err != nil {
			return err
		}
		ctx.Body.SetWidth(ctx.StateType, widths)
	}
	return nil
}

// applyHeight is height.Run: value is the top and bottom of the push box for
// this tick (bytecode.go:15735-15757); the same shortcut for redirectid.
func applyHeight(c *ResolvedController, ctx *evaluator.Context) error {
	p := c.param(heightValue)
	if !p.present {
		return nil
	}
	heights, err := widthPair(c, p, ctx)
	if err != nil {
		return err
	}
	ctx.Body.SetHeight(heights)
	return nil
}

// widthPair is one or two floats, the second 0 when only one is given.
func widthPair(c *ResolvedController, p *resolvedParam, ctx *evaluator.Context) ([2]float64, error) {
	var pair [2]float64
	for i := range p.parts {
		v, err := c.evalPart(p, i, ctx)
		if err != nil {
			return pair, err
		}
		pair[i] = v.Float()
	}
	return pair, nil
}

// applyEnvShake is envShake.Run (v1.0.0, bytecode.go:10302-10333): the event of the parameters
// written, ampl a whole number brought to the common space and cut to a whole one again, freq never
// below 0 and phase between -180 and 180. An ampl not written is -4 whatever the space.
func applyEnvShake(ctrl cns.Controller, ctx *evaluator.Context) error {
	event := controllerEvent("EnvShake", ctrl, ctx)
	for i := range event.Params {
		p := &event.Params[i]
		if len(p.Values) == 0 {
			continue
		}
		v := &p.Values[0]
		switch p.Name {
		case "ampl":
			*v = math.Trunc(match.ToCommon(math.Trunc(*v), ctx.Scl()))
		case "freq":
			*v = max(*v, 0)
		case "phase":
			*v = min(max(*v, -180), 180)
		}
	}
	if ctx.MatchInfo.Shake != nil {
		// What EnvShakeVar reads at once: the host starts the shake after the tick.
		ctx.MatchInfo.Shake.Begin(&event)
	}
	ctx.Events = append(ctx.Events, event)
	return nil
}

// applyZoom is zoom.Run (v1.0.0, bytecode.go:11687-11746): the event of the parameters written, pos
// brought to the common space. A scale that is not above 0 and a lag or an endlag out of 0 to 1 are left
// out, with a warning.
func applyZoom(ctrl cns.Controller, ctx *evaluator.Context) error {
	event := controllerEvent("Zoom", ctrl, ctx)
	event.Params = slices.DeleteFunc(event.Params, func(p evaluator.EventParam) bool {
		if len(p.Values) == 0 {
			return false
		}
		value, valid := p.Values[0], true
		switch p.Name {
		case "scale":
			valid = value > 0
		case "lag", "endlag":
			valid = value >= 0 && value <= 1
		}
		if !valid {
			ctx.Warnings = append(ctx.Warnings, fmt.Sprintf("invalid Zoom %s value: %v", p.Name, value))
		}
		return !valid
	})
	if ctx.MatchInfo.Zoom != nil {
		// What ZoomVar reads at once: the rest moves as the host runs the effect.
		ctx.MatchInfo.Zoom.Lag, ctx.MatchInfo.Zoom.Time = event.Number("lag", 0), int(event.Number("time", 1))
	}
	for _, p := range event.Params {
		if p.Name != "pos" {
			continue
		}
		for i := range p.Values {
			p.Values[i] = match.ToCommon(p.Values[i], ctx.Scl())
		}
	}
	ctx.Events = append(ctx.Events, event)
	return nil
}

// applyFallEnvShake is fallEnvShake.Run (bytecode.go): the HitDef's
// fall.envshake, when it has a time, is reported as an EnvShake event, then
// spent so it does not shake again.
// shortcut: the mul, dir, diradd and decay of a fall.envshake are not kept from the HitDef.
func applyFallEnvShake(_ cns.Controller, ctx *evaluator.Context) error {
	s := ctx.GetHit.FallEnvShake
	if s.Time <= 0 {
		return nil
	}
	event := evaluator.ControllerEvent{Type: "EnvShake", Params: []evaluator.EventParam{
		{Name: "time", Values: []float64{float64(s.Time)}},
		{Name: "freq", Values: []float64{s.Freq}},
		{Name: "ampl", Values: []float64{match.ToCommon(s.Ampl, ctx.Scl())}},
		{Name: "phase", Values: []float64{s.Phase}},
	}}
	if ctx.MatchInfo.Shake != nil {
		ctx.MatchInfo.Shake.Begin(&event)
	}
	ctx.Events = append(ctx.Events, event)
	ctx.GetHit.FallEnvShake.Time = 0
	return nil
}

// applyScreenBound is screenBound.Run (bytecode.go): value and movecamera
// (x, y), each false when not given, as MUGEN does, and stagebound, left as it is when not
// given, hold for this tick.
func applyScreenBound(ctrl cns.Controller, ctx *evaluator.Context) error {
	v, _, err := evalOptional(ctrl, "value", ctx)
	if err != nil {
		return err
	}
	ctx.ScreenBound = v != 0
	ctx.MoveCamera = [2]bool{}
	if raw, ok := ctrl.Parameters["movecamera"]; ok {
		for i, part := range evaluator.SplitList(raw) {
			if i > 1 || part == "" {
				break
			}
			m, err := evalPart(ctrl, "movecamera", part, ctx)
			if err != nil {
				return err
			}
			ctx.MoveCamera[i] = m.Bool()
		}
	}
	stageBound, written, err := evalOptional(ctrl, "stagebound", ctx)
	if err != nil {
		return err
	}
	if written {
		ctx.StageBound = stageBound != 0
	}
	return nil
}

// applyLifebarAction is lifebarAction.Run (bytecode.go:12994-13070): a message
// for the lifebar, reported with its parameters as written (spr, anim, snd, text,
// time, timemul, top, refreshtype...; refreshtype is 2 when not written, the
// message's time the lifebar's own when not written) and a "side" parameter, the
// side of the player it is for, 1 or 2 as the TeamSide trigger numbers it. That
// player is the one redirectid names, a player id (getRedirectedChar,
// bytecode.go:5416-5432: an id nobody has warns and reports nothing).
func applyLifebarAction(ctrl cns.Controller, ctx *evaluator.Context) error {
	side := ctx.Side
	if raw, redirected := ctrl.Parameters["redirectid"]; redirected {
		id, err := evaluator.EvaluateMut(strings.TrimSpace(raw), ctx)
		if err != nil {
			return fmt.Errorf("LifebarAction redirectid %q does not evaluate: %w", raw, err)
		}
		ref, found := ctx.RefOfID(int(id.Float()))
		if !found {
			ctx.Warnings = append(ctx.Warnings, fmt.Sprintf("invalid RedirectID for LifebarAction: %d", int(id.Float())))
			return nil
		}
		side = match.SideOfSlot(ref.Slot)
	}
	var names []string
	for _, name := range slices.Sorted(maps.Keys(ctrl.Parameters)) {
		if name != "redirectid" {
			names = append(names, name)
		}
	}
	event := eventOf("LifebarAction", ctrl, ctx, names)
	event.Params = append(event.Params, evaluator.EventParam{Name: "side", Values: []float64{float64(side) + 1}})
	ctx.Events = append(ctx.Events, event)
	return nil
}
