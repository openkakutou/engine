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

// eventControllers are the events of the controllers that act on the fighter their redirectid names, reported with their
// parameters, for the game to draw (backlog item 052): kept on the player of that fighter, whose events the game reads.
var eventControllers = [...]string{"ForceFeedback", "VictoryQuote"}

// namedEventControllers are the events of the controllers that act on the fighter their redirectid names, kept on that
// fighter itself, not on its player: the trail is its.
var namedEventControllers = [...]string{"AfterImage", "AfterImageTime"}

// matchEventControllers are the events of the controllers that take no redirectid.
var matchEventControllers = [...]string{"EnvColor", "BGPalFX", "AllPalFX"}

func init() {
	for _, t := range eventControllers {
		registerActing(t, func(ctrl cns.Controller, runner, on *evaluator.Context) error {
			giveEvent(runner, on, controllerEvent(t, ctrl, runner))
			return nil
		})
	}
	for _, t := range namedEventControllers {
		registerActing(t, func(ctrl cns.Controller, runner, on *evaluator.Context) error {
			on.Events = append(on.Events, controllerEvent(t, ctrl, runner))
			return nil
		})
	}
	for _, t := range matchEventControllers {
		registerForMatch(t, func(ctrl cns.Controller, ctx *evaluator.Context) error {
			event := controllerEvent(t, ctrl, ctx)
			ctx.Events = append(ctx.Events, event)
			if t == "BGPalFX" {
				noteBGPalFX(event, ctx)
			}
			return nil
		})
	}
	registerActing("StopSnd", applyStopSnd)
	registerActing("SndPan", applySndPan)
	registerActing("ModifySnd", applyModifySnd)
	registerActing("RemapPal", applyRemapPal)
	registerActing("LifebarAction", applyLifebarAction)
	registerActing("GameMakeAnim", applyGameMakeAnim)
	registerActing("MakeDust", applyMakeDust)
	registerResolvedActing("SprPriority", applySprPriority)
	registerResolvedActing("Width", applyWidth)
	registerResolvedActing("Height", applyHeight)
	registerForMatch("EnvShake", applyEnvShake)
	registerForMatch("Zoom", applyZoom)
	registerActing("FallEnvShake", applyFallEnvShake)
	registerActing("ScreenBound", applyScreenBound)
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
	names := slices.DeleteFunc(slices.Sorted(maps.Keys(ctrl.Parameters)), func(name string) bool { return name == "redirectid" })
	return eventOf(typ, ctrl, ctx, names)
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
// -1, all those of on under -1. One the fighter asked for earlier in the tick is stopped before anyone hears it: it is
// taken out, so a host stops first, then plays the sounds of the tick.
func applyStopSnd(ctrl cns.Controller, runner, on *evaluator.Context) error {
	event := controllerEvent("StopSnd", ctrl, runner)
	event.From = on.HelperSerial
	giveEvent(runner, on, event)
	channel := -1
	if v := event.Param("channel").Values; len(v) > 0 {
		channel = int(v[0])
	}
	if channel == -1 {
		stopEverySound(runner)
		return nil
	}
	stopped := func(s evaluator.SoundEvent) bool { return isSoundOf(&s, on, channel) }
	for _, list := range soundListsOf(on) {
		*list = slices.DeleteFunc(*list, stopped)
	}
	return nil
}

// stopEverySound is a StopSnd of channel -1: the sounds of every player stop, whoever asked for them and whenever
// (stopAllCharSounds, v1.0.0, bytecode.go:11309-11312, system.go:2274-2279). What is asked for after it is heard.
func stopEverySound(runner *evaluator.Context) {
	everyone := []*evaluator.Context{runner, runner.Player(), runner.P2}
	everyone = append(everyone, runner.Players...)
	for _, c := range everyone {
		if c == nil {
			continue
		}
		for _, list := range soundListsOf(c) {
			*list = nil
		}
	}
}

// applySprPriority is sprPriority.Run: value (0) is the draw priority, layerno
// (0) the layer.
func applySprPriority(c *ResolvedController, runner, on *evaluator.Context) error {
	v, _, err := c.evalParam(sprPriorityValue, runner)
	if err != nil {
		return err
	}
	on.SprPriority = int(v)
	// layerno is 0 when not written, whatever the layer was (bytecode.go:10309-10321).
	layer, _, err := c.evalParam(sprPriorityLayerNo, runner)
	if err != nil {
		return err
	}
	on.LayerNo = int(layer)
	return nil
}

// applyWidth is width.Run's edge and player widths: the front and back widths of on against the screen edges (edge) and
// of its push box (player), for this tick. value sets both, and the compiler keeps it only when neither edge nor player
// is written (compiler_functions.go:2581-2615, bytecode.go:9548-9590).
func applyWidth(c *ResolvedController, runner, on *evaluator.Context) error {
	edge := c.param(widthEdge)
	player := c.param(widthPlayer)
	value := c.param(widthValue)
	if value.present {
		edge, player = value, value
	}
	if edge.present {
		widths, err := widthPair(c, edge, runner, on)
		if err != nil {
			return err
		}
		on.Body.SetEdge(widths)
	}
	if player.present {
		widths, err := widthPair(c, player, runner, on)
		if err != nil {
			return err
		}
		on.Body.SetWidth(on.StateType, widths)
	}
	return nil
}

// applyHeight is height.Run: value is the top and bottom of the push box of on for this tick (bytecode.go:14505-14530).
func applyHeight(c *ResolvedController, runner, on *evaluator.Context) error {
	p := c.param(heightValue)
	if !p.present {
		return nil
	}
	heights, err := widthPair(c, p, runner, on)
	if err != nil {
		return err
	}
	on.Body.SetHeight(heights)
	return nil
}

// widthPair is one or two floats of the runner, the second 0 when only one is given, in the space of on: times the ratio
// of the two characters' own scales, not of the spaces they are in (bytecode.go:9554).
func widthPair(c *ResolvedController, p *resolvedParam, runner, on *evaluator.Context) ([2]float64, error) {
	var pair [2]float64
	ratio := float64(runner.Consts.RawLocalScl() / on.Consts.RawLocalScl())
	for i := range p.parts {
		v, err := c.evalPart(p, i, runner)
		if err != nil {
			return pair, err
		}
		pair[i] = match.ToCommon(v.Float(), ratio)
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

// applyFallEnvShake is fallEnvShake.Run (bytecode.go:11107-11135): the fall.envshake of the hit on has taken, when it has a
// time, is reported as an EnvShake event of the match, its amplitude in the space of runner, its phase by default from
// the frequency it has now (setDefaultPhase, system.go:6700-6708), then spent so it does not shake again. The variable
// itself keeps no default: the phase is not written back (bytecode.go:11115-11134).
// shortcut: the mul, dir, diradd and decay of a fall.envshake are not kept from the HitDef.
func applyFallEnvShake(_ cns.Controller, runner, on *evaluator.Context) error {
	s := on.GetHit.FallEnvShake
	if s.Time <= 0 {
		return nil
	}
	event := evaluator.ControllerEvent{Type: "EnvShake", Params: []evaluator.EventParam{
		{Name: "time", Values: []float64{float64(s.Time)}},
		{Name: "freq", Values: []float64{s.Freq}},
		{Name: "ampl", Values: []float64{match.ToCommon(s.Ampl, runner.Scl())}},
		{Name: "phase", Values: []float64{s.ShakePhase()}},
	}}
	if runner.MatchInfo.Shake != nil {
		runner.MatchInfo.Shake.Begin(&event)
	}
	runner.Events = append(runner.Events, event)
	on.GetHit.FallEnvShake.Time = 0
	return nil
}

// applyScreenBound is screenBound.Run (bytecode.go): value and movecamera
// (x, y), each false when not given, as MUGEN does, and stagebound, left as it is when not
// given, hold for this tick.
func applyScreenBound(ctrl cns.Controller, runner, on *evaluator.Context) error {
	v, _, err := evalOptional(ctrl, "value", runner)
	if err != nil {
		return err
	}
	on.ScreenBound = v != 0
	on.MoveCamera = [2]bool{}
	if raw, ok := ctrl.Parameters["movecamera"]; ok {
		for i, part := range evaluator.SplitList(raw) {
			if i > 1 || part == "" {
				break
			}
			m, err := evalPart(ctrl, "movecamera", part, runner)
			if err != nil {
				return err
			}
			on.MoveCamera[i] = m.Bool()
		}
	}
	stageBound, written, err := evalOptional(ctrl, "stagebound", runner)
	if err != nil {
		return err
	}
	if written {
		on.StageBound = stageBound != 0
	}
	return nil
}

// applyLifebarAction is lifebarAction.Run (bytecode.go:12994-13070): a message
// for the lifebar, reported with its parameters as written (spr, anim, snd, text,
// time, timemul, top, refreshtype...; refreshtype is 2 when not written, the
// message's time the lifebar's own when not written) and a "side" parameter, the
// side of the fighter on, 1 or 2 as the TeamSide trigger numbers it
// (lifebarAction.Run, bytecode.go:12200-12207).
func applyLifebarAction(ctrl cns.Controller, runner, on *evaluator.Context) error {
	event := controllerEvent("LifebarAction", ctrl, runner)
	event.Params = append(event.Params, evaluator.EventParam{Name: "side", Values: []float64{float64(on.Side) + 1}})
	runner.Events = append(runner.Events, event)
	return nil
}
