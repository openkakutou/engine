package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/round"
)

// A button pressed during the characters' intros skips them: the press starts
// the shutter (shutter.time 15, twice as long as a whole animation), and when
// it is about to be fully closed, shutter.time ticks after the press, every
// fighter goes back to state 0 and the clock to ctrl.time (runIntroSkip,
// system.go:2753-2790; fightscreen.go:3579-3588). The recorded match of Aino
// (chars of the collection, intro state 191 asserting intro) presses b at tick
// 211 and has state 0 at tick 226.
func TestRoundRunner_AButtonDuringTheIntroSendsTheFightersToState0AfterTheShutter(t *testing.T) {
	r := kfmRunner(t, round.DefaultTimings)
	cfg := TickConfig{Bounds: testBounds()}
	press := [2]input.TickInput{{Buttons: map[string]bool{"a": true}}}
	for tick := 1; tick <= 55; tick++ {
		in := [2]input.TickInput{}
		if tick == 40 {
			in = press
		}
		if err := r.Step(in, cfg); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		state := r.Runtimes[0].Context.StateNo
		if tick == 54 && state != 191 {
			t.Errorf("tick 54: state %d, the shutter is still closing, want the intro 191", state)
		}
		if skipped := r.Last.IntrosSkipped; skipped != (tick == 55) {
			t.Errorf("tick %d: IntrosSkipped %v, want it on tick 55 only", tick, skipped)
		}
		if tick == 55 && state != 0 {
			t.Errorf("tick 55: state %d, want 0 once the shutter has closed", state)
		}
	}
	if got := r.Clock.Intro(); got != round.DefaultTimings.CtrlTime {
		t.Errorf("clock after the skip = %d, want ctrl.time %d", got, round.DefaultTimings.CtrlTime)
	}
	if r.Runtimes[0].Context.Ctrl {
		t.Error("the skip gave control: it is the fight's start that does")
	}
}

// When the intros are over and the round call has played (sys.intro is still
// ctrl.time), every fighter that is fighting and does not assert nointroreset
// goes back to its start position (stepRoundState, system.go:3345-3355): a
// character that walks during its intro (C18's state 51100) is placed again,
// ctrl.time ticks before the fight.
func TestRoundRunner_TheFightersAreBackAtTheirStartPlaceWhenTheIntroCountdownBegins(t *testing.T) {
	r := kfmRunner(t, round.DefaultTimings)
	cfg := TickConfig{Bounds: testBounds()}
	var resetTick, controlTick int
	for tick := 1; tick <= 220 && controlTick == 0; tick++ {
		if tick == 100 {
			r.Runtimes[0].Context.Position.X = -30
			r.State.Fighters[0].Position.X = -30
		}
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		if tick > 100 && resetTick == 0 && r.Runtimes[0].Context.Position.X == -70 {
			resetTick = tick
		}
		if r.Runtimes[0].Context.Ctrl {
			controlTick = tick
		}
	}
	if resetTick == 0 || controlTick == 0 {
		t.Fatalf("reset at tick %d, control at tick %d: want both", resetTick, controlTick)
	}
	if got, want := controlTick-resetTick, round.DefaultTimings.CtrlTime-1; got != want {
		t.Errorf("control came %d ticks after the reset (tick %d), want %d: ctrl.time ticks count down from the reset's", got, resetTick, want)
	}
}

// runIntroSkip returns at once when any fighter or helper asserts roundnotskip
// (system.go:2755).
func TestIntroSkipForbidden_AFighterOrItsHelperAssertingRoundNotSkip(t *testing.T) {
	var plain, byHelper, byFighter FighterRuntime
	if IntroSkipForbidden(&plain) {
		t.Error("a fighter asserting nothing forbids the skip")
	}
	if err := byFighter.Context.Asserted.Set("roundnotskip", true); err != nil {
		t.Fatal(err)
	}
	if !IntroSkipForbidden(&byFighter) {
		t.Error("a fighter asserting roundnotskip does not forbid the skip")
	}
	var helper Helper
	if err := helper.Context.Asserted.Set("roundnotskip", true); err != nil {
		t.Fatal(err)
	}
	byHelper.Helpers = append(byHelper.Helpers, helper)
	if !IntroSkipForbidden(&byHelper) {
		t.Error("a helper asserting roundnotskip does not forbid the skip")
	}
}

// The skip ends a pause and a super pause with their darkening
// (resetGblEffect, system.go:2329-2338).
func TestSkipIntros_EndsThePausesAndTheDarkening(t *testing.T) {
	r := kfmRunner(t, round.DefaultTimings)
	r.State.PauseTime, r.State.SuperTime, r.State.SuperDarken = 9, 8, true
	if err := SkipIntros(r.Programs, &r.State, &r.Runtimes, r.starts); err != nil {
		t.Fatal(err)
	}
	if r.State.PauseTime != 0 || r.State.SuperTime != 0 || r.State.SuperDarken {
		t.Errorf("pause %d super %d darken %v, want all off", r.State.PauseTime, r.State.SuperTime, r.State.SuperDarken)
	}
}

// A fighter put back at its start has its interpolated and held positions
// there too (setPosX with all, char.go:7773-7775), and one with no life is
// placed again as well (activelyFighting, char.go:5559-5564).
func TestResetPositions_PlacesEveryFighterIncludingTheCameraPositionAndTheOneWithNoLife(t *testing.T) {
	r := kfmRunner(t, round.DefaultTimings)
	for i := range r.Runtimes {
		c := &r.Runtimes[i].Context
		c.Position.X, c.InterPos.X, c.HeldPos.X = 50, 50, 50
	}
	r.Runtimes[1].Context.Health = 0
	ResetPositions(&r.State, &r.Runtimes, r.starts)
	for i, want := range []float64{-70, 70} {
		c := &r.Runtimes[i].Context
		if c.Position.X != want || c.InterPos.X != want || c.HeldPos.X != want {
			t.Errorf("fighter %d at %v, interpolated %v, held %v, want %v for all", i, c.Position.X, c.InterPos.X, c.HeldPos.X, want)
		}
	}
}

// The skip changes the state number at once and enters the state on the
// fighter's next tick (recorded: Hiryu, whose intro state is of type A, is in
// state 0 with type A and the intro's animation on the tick of the skip).
func TestSkipIntros_TheFightersEnterState0OnTheirNextTick(t *testing.T) {
	r := kfmRunner(t, round.DefaultTimings)
	if err := SkipIntros(r.Programs, &r.State, &r.Runtimes, r.starts); err != nil {
		t.Fatal(err)
	}
	for i := range r.Runtimes {
		c := &r.Runtimes[i].Context
		if c.StateNo != 0 || !c.StateEntryPending || c.Ctrl {
			t.Errorf("fighter %d: state %d, entry pending %v, control %v, want state 0 pending and no control", i, c.StateNo, c.StateEntryPending, c.Ctrl)
		}
	}
}

// The skip takes the explods away, and NumExplod counts none of them in the tick that follows: a character that
// makes one when it has none makes it again (runIntroSkip, v1.0.0, system.go:2698-2736; Kirby HD in the match
// tag-riesz-kirby-kfm-chaka, tick 117).
func TestSkipIntros_LeavesNoExplodToNumExplod(t *testing.T) {
	r := kfmRunner(t, round.DefaultTimings)
	c := &r.Runtimes[0].Context
	c.ExplodIDs, c.ExplodOwnPal = []int{9876}, []bool{true}
	if err := SkipIntros(r.Programs, &r.State, &r.Runtimes, r.starts); err != nil {
		t.Fatal(err)
	}
	if len(c.ExplodIDs) != 0 || len(c.ExplodOwnPal) != 0 {
		t.Errorf("explods %v with palettes %v, want none", c.ExplodIDs, c.ExplodOwnPal)
	}
}
