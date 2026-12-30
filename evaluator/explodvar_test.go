package evaluator

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/match"
)

func explodContext() Context {
	e := ExplodState{ID: 900, Anim: 200, AnimElapsed: 4, Time: 7, Pos: [2]float64{40, -20}, Vel: [2]float64{1.5, -2}, Accel: [2]float64{0.25, 0.5},
		Scale: [2]float64{0.5, 2}, Angle: 30, Facing: match.FacingLeft, BindTime: -1, RemoveTime: 36, PauseMoveTime: 5, SprPriority: 3, LayerNo: 1}
	return Context{
		Anims:  map[int]air.Animation{200: {Frames: []air.Frame{{Time: 3}, {Time: 4}}}},
		Camera: Camera{Pos: [2]float64{10, 0}, Zoom: 1},
		SeeExplod: func(_, _ *Context, id, index int) (ExplodState, bool) {
			return e, id == 900 && index == 1
		},
	}
}

func TestExplodVar_ReadsTheExplodOfThatIDAndIndex(t *testing.T) {
	ctx := explodContext()
	for name, want := range map[string]float64{
		"Anim": 200, "AnimElem": 2, "AnimElemTime": 1, "AnimTime": -3, "AnimPlayerNo": 1, "SpritePlayerNo": 1,
		"Pos X": 30, "Pos Y": -20, "Pos Z": 0, "Vel X": 1.5, "Vel Y": -2, "Accel X": 0.25, "Accel Y": 0.5,
		"Scale X": 0.5, "Scale Y": 2, "Angle": 30, "Angle X": 0, "Friction Y": 1, "Facing": -1,
		"BindID": -2, "BindTime": -1, "RemoveTime": 36, "PauseMoveTime": 5, "SprPriority": 3, "LayerNo": 1,
		"ID": 900, "Time": 7, "IgnoreHitPause": 1,
	} {
		if got := evalFloat(t, "ExplodVar(900, 1, "+name+")", ctx); got != want {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
}

// The camera is taken off even with no explod (v1.0.0, bytecode.go:3878-3897; the match probe-explods).
func TestExplodVar_OfNoExplodIsZeroLessTheCamera(t *testing.T) {
	ctx := explodContext()
	for text, want := range map[string]float64{
		"ExplodVar(900, 0, Time)": 0, "ExplodVar(900, -1, Time)": 0, "ExplodVar(900, 0, Vel X)": 0, "ExplodVar(900, 0, Pos X)": -10,
	} {
		if got := evalFloat(t, text, ctx); got != want {
			t.Errorf("%s = %v, want %v", text, got, want)
		}
	}
}

func TestExplodVar_RefusesWhatIsNoVariable(t *testing.T) {
	for _, text := range []string{"ExplodVar(900, 0, Speed)", "ExplodVar(900, 0, Vel)", "ExplodVar(900, 0)", "ExplodVar(900, Time)", "ExplodVar(900, 0, 3)"} {
		if _, err := Evaluate(text, explodContext()); err == nil {
			t.Errorf("%s: no error", text)
		}
	}
}

// setBind, v1.0.0, char.go:1759-1764: the number is kept whoever it names.
func TestExplodVar_BindIDIsTheNumberWritten(t *testing.T) {
	ctx := explodContext()
	ctx.SeeExplod = func(_, _ *Context, _, _ int) (ExplodState, bool) {
		return ExplodState{BindID: 4242, HasBindID: true}, true
	}
	if got := evalFloat(t, "ExplodVar(900, 0, BindID)", ctx); got != 4242 {
		t.Errorf("BindID = %v, want 4242", got)
	}
}
