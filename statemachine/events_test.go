package statemachine

import (
	"github.com/openkakutou/character/cns"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// Visual and feedback controllers are reported, with their parameters
// evaluated, for the game to draw (item 052); the engine draws nothing.
func TestApplyController_VisualControllersAreReportedAsEvents(t *testing.T) {
	var ctx evaluator.Context
	ctx.Vars[0] = 7
	if err := applyCtrl(t, &ctx, "PalFX", map[string]string{"time": "10", "add": "var(0)*10, 0, -5"}); err != nil {
		t.Fatal(err)
	}
	if err := applyCtrl(t, &ctx, "EnvShake", map[string]string{"time": "5", "ampl": "-4, 2"}); err != nil {
		t.Fatal(err)
	}
	if len(ctx.Events) != 2 {
		t.Fatalf("events = %+v, want 2", ctx.Events)
	}
	pal := ctx.Events[0]
	if pal.Type != "PalFX" || !sameValues(pal.Param("add").Values, []float64{70, 0, -5}) || !sameValues(pal.Param("time").Values, []float64{10}) {
		t.Errorf("PalFX event = %+v", pal)
	}
	ex := ctx.Events[1]
	if ex.Type != "EnvShake" || ex.Param("ampl").Raw != "-4, 2" || !sameValues(ex.Param("ampl").Values, []float64{-4, 2}) {
		t.Errorf("EnvShake event = %+v, want ampl kept raw and evaluated", ex)
	}
	if ex.Param("missing").Raw != "" {
		t.Error("an absent parameter reads empty")
	}
}

func TestApplyController_EveryVisualTypeIsSupported(t *testing.T) {
	for _, typ := range []string{"PalFX", "RemapPal", "MakeDust", "GameMakeAnim", "ForceFeedback", "Explod", "EnvShake", "Zoom", "SprPriority", "Width", "FallEnvShake", "AfterImage", "AfterImageTime", "StopSnd", "EnvColor", "BGPalFX", "AllPalFX", "VictoryQuote"} {
		if !IsSupportedController(typ) {
			t.Errorf("%s is not supported", typ)
		}
	}
}

// bytecode.go sprPriority.Run sets the draw priority; width.Run the edge
// widths for this tick (front, back).
func TestApplyController_SprPriorityAndWidth(t *testing.T) {
	var ctx evaluator.Context
	if err := applyCtrl(t, &ctx, "SprPriority", map[string]string{"value": "2"}); err != nil {
		t.Fatal(err)
	}
	if ctx.SprPriority != 2 {
		t.Errorf("SprPriority = %d, want 2", ctx.SprPriority)
	}
	if err := applyCtrl(t, &ctx, "Width", map[string]string{"edge": "20, 5"}); err != nil {
		t.Fatal(err)
	}
	if ctx.Body.Edge != [2]float64{20, 5} {
		t.Errorf("edge widths = %v, want 20 5", ctx.Body.Edge)
	}
}

// char.go fallEnvShake: the HitDef's fall.envshake is reported once, then
// spent.
func TestApplyController_FallEnvShakeReportsTheHitsShakeOnce(t *testing.T) {
	ctx := hitCtx()
	ctx.GetHit.FallEnvShake = evaluator.EnvShake{Time: 12, Freq: 60, Ampl: -4, Phase: 0}
	for range 2 {
		if err := applyCtrl(t, &ctx, "FallEnvShake", nil); err != nil {
			t.Fatal(err)
		}
	}
	if len(ctx.Events) != 1 || ctx.Events[0].Type != "EnvShake" || !sameValues(ctx.Events[0].Param("time").Values, []float64{12}) || !sameValues(ctx.Events[0].Param("ampl").Values, []float64{-4}) {
		t.Errorf("events = %+v, want one 12-tick EnvShake", ctx.Events)
	}
}

func sameValues(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// AfterImage and AfterImageTime reach the game as events, a word parameter
// (trans = add) as its text.
func TestAfterImage_IsReportedWithItsParameters(t *testing.T) {
	ctx := evaluator.Context{}
	if err := applyCtrl(t, &ctx, "AfterImage", map[string]string{"time": "20", "palbright": "30,30,30", "trans": "add"}); err != nil {
		t.Fatal(err)
	}
	if err := applyCtrl(t, &ctx, "AfterImageTime", map[string]string{"time": "0"}); err != nil {
		t.Fatal(err)
	}
	if len(ctx.Events) != 2 {
		t.Fatalf("events = %+v", ctx.Events)
	}
	ai := ctx.Events[0]
	if ai.Type != "AfterImage" || !sameValues(ai.Param("time").Values, []float64{20}) || ai.Param("trans").Raw != "add" || len(ai.Param("palbright").Values) != 3 {
		t.Errorf("AfterImage event = %+v", ai)
	}
	if ctx.Events[1].Type != "AfterImageTime" {
		t.Errorf("second event = %+v", ctx.Events[1])
	}
}

// screenBound.Run: value and movecamera are false unless given, as MUGEN.
// stagebound changes its flag only when written, value and movecamera whether they are or not (v1.0.0,
// compiler_functions.go:3281-3305, bytecode.go:10252-10257).
func TestScreenBound_StageBoundIsLeftAsItIsWhenNotWritten(t *testing.T) {
	for _, tc := range []struct {
		before bool
		params map[string]string
		want   bool
	}{
		{true, nil, true},
		{false, nil, false},
		{true, map[string]string{"stagebound": "0"}, false},
		{false, map[string]string{"stagebound": "1"}, true},
	} {
		ctx := evaluator.Context{StageBound: tc.before}
		if err := applyCtrl(t, &ctx, "ScreenBound", tc.params); err != nil {
			t.Fatal(err)
		}
		if ctx.StageBound != tc.want {
			t.Errorf("%v with %v: %v, want %v", tc.before, tc.params, ctx.StageBound, tc.want)
		}
	}
}

func TestScreenBound_DefaultsToFalse(t *testing.T) {
	ctx := evaluator.Context{ScreenBound: true, MoveCamera: [2]bool{true, true}}
	if err := applyCtrl(t, &ctx, "ScreenBound", nil); err != nil {
		t.Fatal(err)
	}
	if ctx.ScreenBound || ctx.MoveCamera != [2]bool{} {
		t.Errorf("bare ScreenBound: bound %v camera %v, want all false", ctx.ScreenBound, ctx.MoveCamera)
	}
	if err := applyCtrl(t, &ctx, "ScreenBound", map[string]string{"value": "1", "movecamera": "0,1"}); err != nil {
		t.Fatal(err)
	}
	if !ctx.ScreenBound || ctx.MoveCamera != [2]bool{false, true} {
		t.Errorf("value 1, movecamera 0,1: bound %v camera %v", ctx.ScreenBound, ctx.MoveCamera)
	}
}

// width.Run (bytecode.go:10256-10293) reads one or two floats, the second 0
// when absent; compiler_functions.go:2581-2615 compiles "edge =" as no edge
// at all and "edge = 32," as the one value 32 (argExpression drops the comma).
func TestApplyController_WidthEdgeReadsLikeIkemen(t *testing.T) {
	cases := []struct {
		name  string
		edge  string
		start [2]float64
		want  [2]float64
	}{
		{"trailing comma is the front edge alone", "32,", [2]float64{}, [2]float64{32, 0}},
		{"a single value resets the back edge to 0", "7", [2]float64{1, 9}, [2]float64{7, 0}},
		{"empty edge is ignored", "", [2]float64{4, 5}, [2]float64{4, 5}},
		{"two values", "20, 5", [2]float64{}, [2]float64{20, 5}},
	}
	for _, tc := range cases {
		ctx := evaluator.Context{Body: evaluator.Body{Edge: tc.start}}
		if err := applyCtrl(t, &ctx, "Width", map[string]string{"edge": tc.edge}); err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		if ctx.Body.Edge != tc.want {
			t.Errorf("%s: edge widths = %v, want %v", tc.name, ctx.Body.Edge, tc.want)
		}
	}
}

func TestApplyController_WidthEdgeIkemenRefusesStaysAnError(t *testing.T) {
	for _, edge := range []string{",5", "1,,2", "1 +"} {
		var ctx evaluator.Context
		if err := applyCtrl(t, &ctx, "Width", map[string]string{"edge": edge}); err == nil {
			t.Errorf("Width edge = %q applied, want an error", edge)
		}
	}
}

// width.Run's value sets the player width and the edge width (bytecode.go:
// 10281-10289); the compiler adds it only when neither edge nor player is
// written, even empty (compiler_functions.go:2581-2615).
func TestApplyController_WidthValueSetsTheEdgeWidth(t *testing.T) {
	cases := []struct {
		name   string
		params map[string]string
		start  [2]float64
		want   [2]float64
	}{
		{"two values", map[string]string{"value": "20, 5"}, [2]float64{}, [2]float64{20, 5}},
		{"one value resets the back edge", map[string]string{"value": "7"}, [2]float64{1, 9}, [2]float64{7, 0}},
		{"trailing comma", map[string]string{"value": "32,"}, [2]float64{}, [2]float64{32, 0}},
		{"edge written: value is not compiled", map[string]string{"edge": "3, 4", "value": "20, 5"}, [2]float64{}, [2]float64{3, 4}},
		{"empty edge written: value is not compiled", map[string]string{"edge": "", "value": "20, 5"}, [2]float64{1, 2}, [2]float64{1, 2}},
		{"player written: value is not compiled", map[string]string{"player": "6", "value": "20, 5"}, [2]float64{1, 2}, [2]float64{1, 2}},
		{"empty value is ignored", map[string]string{"value": " "}, [2]float64{1, 2}, [2]float64{1, 2}},
	}
	for _, tc := range cases {
		ctx := evaluator.Context{Body: evaluator.Body{Edge: tc.start}}
		if err := applyCtrl(t, &ctx, "Width", tc.params); err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		if ctx.Body.Edge != tc.want {
			t.Errorf("%s: edge widths = %v, want %v", tc.name, ctx.Body.Edge, tc.want)
		}
	}
}

// width.Run (v1.0.0, bytecode.go:9546-9585): player and value set the push width,
// edge and value the screen edge width; value sets both, and a Height's value
// sets the push height (14505-14526).
func TestApplyController_WidthPlayerAndHeightSetThePushBox(t *testing.T) {
	cases := []struct {
		name                           string
		typ                            string
		params                         map[string]string
		wantPlayer, wantEdge, wantHigh [2]float64
	}{
		{"player only", "Width", map[string]string{"player": "7, 3"}, [2]float64{7, 3}, [2]float64{}, [2]float64{}},
		{"edge only", "Width", map[string]string{"edge": "5, 6"}, [2]float64{}, [2]float64{5, 6}, [2]float64{}},
		{"value both", "Width", map[string]string{"value": "20"}, [2]float64{20, 0}, [2]float64{20, 0}, [2]float64{}},
		{"edge and player", "Width", map[string]string{"edge": "1, 2", "player": "3, 4"}, [2]float64{3, 4}, [2]float64{1, 2}, [2]float64{}},
		{"height", "Height", map[string]string{"value": "30, 10"}, [2]float64{}, [2]float64{}, [2]float64{30, 10}},
	}
	for _, tc := range cases {
		var ctx evaluator.Context
		if err := applyCtrl(t, &ctx, tc.typ, tc.params); err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		if ctx.Body.Width != tc.wantPlayer || ctx.Body.Edge != tc.wantEdge || ctx.Body.Height != tc.wantHigh {
			t.Errorf("%s: widths %v, edge widths %v, heights %v, want %v, %v, %v", tc.name, ctx.Body.Width, ctx.Body.Edge, ctx.Body.Height, tc.wantPlayer, tc.wantEdge, tc.wantHigh)
		}
	}
}

// A StopSnd stops what the fighter asked for on its channel earlier in the tick, and leaves what comes after it
// (stopSnd.Run, v1.0.0, bytecode.go:11302-11325; the match ice-ryu-vs-kfm, tick 727).
func TestStep_StopSnd_TakesOutTheSoundsOfItsChannelMadeBeforeIt(t *testing.T) {
	play := func(value, channel string) cns.Controller {
		return cns.Controller{Type: "PlaySnd", Parameters: map[string]string{"value": value, "channel": channel}}
	}
	stop := func(channel string) cns.Controller {
		return cns.Controller{Type: "StopSnd", Parameters: map[string]string{"channel": channel}}
	}
	for _, c := range []struct {
		name        string
		controllers []cns.Controller
		want        []evaluator.SoundEvent
	}{
		{"its channel", []cns.Controller{play("1,1", "0"), play("1,2", "1"), stop("0"), play("1,3", "0")},
			[]evaluator.SoundEvent{{Group: 1, Sample: 2, Channel: 1}, {Group: 1, Sample: 3}}},
		{"every channel", []cns.Controller{play("1,1", "0"), play("1,2", "-1"), stop("-1"), play("1,3", "2")},
			[]evaluator.SoundEvent{{Group: 1, Sample: 3, Channel: 2}}},
	} {
		states := map[int]cns.StateDef{0: {Controllers: c.controllers}}
		result, err := Step(evaluator.Context{}, states)
		if err != nil {
			t.Fatal(err)
		}
		if !soundEventsEqual(result.Sounds, c.want) {
			t.Errorf("%s: sounds %v, want %v", c.name, result.Sounds, c.want)
		}
	}
}
