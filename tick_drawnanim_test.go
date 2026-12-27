package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// drawnAfterOneTick is what P1 is drawn with after one tick, drawn before it
// with animation 0 at time 6, when it runs a ChangeAnim to animation 210 (three
// elements of two ticks) that goes on in a hit pause of pause ticks.
func drawnAfterOneTick(t *testing.T, pause int, params map[string]string) evaluator.DrawnAnim {
	t.Helper()
	params["value"] = "210"
	params["ignorehitpause"] = "1"
	program := FighterProgram{
		States: state0(ctrlWith("ChangeAnim", "1", params)),
		Animations: []air.Animation{
			{Number: 0, Frames: []air.Frame{{Time: 50}}},
			{Number: 210, Frames: []air.Frame{{Time: 2}, {Time: 2}, {Time: 2}}},
		},
	}
	p1 := match.FighterState{Side: match.SideP1, Health: 1000}
	p2 := match.FighterState{Side: match.SideP2, Position: match.Position{X: 900}, Health: 1000}
	progs := [2]FighterProgram{program, {States: map[int]cns.StateDef(idleStates())}}
	var rts [2]FighterRuntime
	for side, fighter := range []match.FighterState{p1, p2} {
		rt, err := progs[side].NewRuntime(fighter)
		if err != nil {
			t.Fatal(err)
		}
		rts[side] = rt
	}
	rts[0].Context.AnimElapsed = 7
	rts[0].Context.Drawn = evaluator.DrawnAnim{No: 0, Time: 6}
	rts[0].HitPause = pause
	state, err := match.NewMatchState(1, 1000, p1, p2)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Tick(*state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	return res.Fighters[0].Context.Drawn
}

// An element a ChangeAnim gives is drawn at once (Animation.SetAnimElem calls
// UpdateSprite, v1.0.0, anim.go:587-618), in a hit pause as well: Kung Fu Man's
// strong punch (state 210) goes on to its element 6, the arm out, the tick after
// it hits, and is held on it.
func TestTick_AnElementGivenInAHitPauseIsDrawnAtOnce(t *testing.T) {
	got := drawnAfterOneTick(t, 3, map[string]string{"elem": "3"})
	if want := (evaluator.DrawnAnim{No: 210, Time: 4}); got != want {
		t.Errorf("drawn with %+v, want %+v", got, want)
	}
}

// An animation changed without an element has no sprite before its first step:
// the last one drawn stays (animBackup, v1.0.0, char.go:12962-12966).
func TestTick_AnAnimationChangedInAHitPauseWithoutAnElementIsNotDrawnYet(t *testing.T) {
	got := drawnAfterOneTick(t, 3, map[string]string{})
	if want := (evaluator.DrawnAnim{No: 0, Time: 6}); got != want {
		t.Errorf("drawn with %+v, want the animation before the change, %+v", got, want)
	}
}

// A fighter that acts is drawn at the element of before the step
// (Animation.Action, v1.0.0, anim.go:784-792).
func TestTick_AFighterThatActsIsDrawnAsBeforeItsStep(t *testing.T) {
	got := drawnAfterOneTick(t, 0, map[string]string{"elem": "2"})
	if want := (evaluator.DrawnAnim{No: 210, Time: 2}); got != want {
		t.Errorf("drawn with %+v, want %+v", got, want)
	}
}
