package engine

import (
	"maps"
	"slices"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/round"
)

// clockRunner is timerRunner with a controller that P1 runs once, on the first tick of the fight, in its state 0.
func clockRunner(t *testing.T, timerTicks int, controller string, value string) *RoundRunner {
	t.Helper()
	r := timerRunner(t, timerTicks)
	once := ctrlWith(controller, "RoundState = 2 && TeamSide = 1 && var(55) = 0", map[string]string{"value": value})
	done := ctrlWith("VarSet", "RoundState = 2", map[string]string{"var(55)": "1"})
	for i := range r.Programs {
		states := maps.Clone(r.Programs[i].States)
		zero := states[0]
		zero.Controllers = append(slices.Clone(zero.Controllers), once, done)
		states[0] = zero
		r.Programs[i].States = states
	}
	return r
}

// stepsToTheEnd steps the runner until the round is over and returns the timer after each step in the fight.
func stepsInTheFight(t *testing.T, r *RoundRunner, steps int) []int {
	t.Helper()
	cfg := TickConfig{Bounds: testBounds()}
	var timers []int
	for len(timers) < steps && !r.Over {
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
		if r.Clock.State() == 2 {
			timers = append(timers, r.State.RoundTimer)
		}
	}
	return timers
}

// RoundTimeSet puts the time left at once, and the clock goes on from there (roundTimeSet.Run, v1.0.0, bytecode.go:12596).
func TestRoundRunner_RoundTimeSet_PutsTheTimeLeft(t *testing.T) {
	timers := stepsInTheFight(t, clockRunner(t, 6000, "RoundTimeSet", "100"), 8)
	want := []int{100, 99, 98, 97, 96, 95, 94, 93}
	if !slices.Equal(timers, want) {
		t.Errorf("timer over the fight %v, want %v: the 100 put at once, then one less each step", timers, want)
	}
}

// RoundTimeAdd changes it by the value, and is kept at the round's time.
func TestRoundRunner_RoundTimeAdd_TakesTimeOffAndStopsAtTheRoundsTime(t *testing.T) {
	plain := stepsInTheFight(t, timerRunner(t, 6000), 8)
	took := stepsInTheFight(t, clockRunner(t, 6000, "RoundTimeAdd", "-500"), 8)
	if plain[7]-took[7] != 500 {
		t.Errorf("timers %v against %v without the controller: want 500 less at the end", took, plain)
	}
	gave := stepsInTheFight(t, clockRunner(t, 6000, "RoundTimeAdd", "500"), 8)
	if gave[0] != 6000 || gave[7] != 5993 {
		t.Errorf("timers %v: a time added over the round's time is kept at it (6000, then one less each step), want it to start at 6000 and end at 5993", gave)
	}
}

// A time taken down to 0 by a controller ends the round on time at the next step, as the clock reaching 0 does
// (stepRoundState decides it when curRoundTime is 0, v1.0.0, system.go:3316-3330, 3549).
func TestRoundRunner_ATimeSetToZero_EndsTheRoundOnTime(t *testing.T) {
	r := clockRunner(t, 6000, "RoundTimeSet", "0")
	cfg := TickConfig{Bounds: testBounds()}
	stepsAfterZero := -1
	for step := 0; step < 1500 && r.Decided.Outcome == round.OutcomeNone; step++ {
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
		if r.State.RoundTimer == 0 && stepsAfterZero < 0 {
			stepsAfterZero = 0
		} else if stepsAfterZero >= 0 {
			stepsAfterZero++
		}
	}
	if o := r.Decided.Outcome; o != round.OutcomeTimeout && o != round.OutcomeTimeoutDraw {
		t.Fatalf("outcome %v, want a timeout", o)
	}
	if stepsAfterZero != 1 {
		t.Errorf("decided %d steps after the timer read 0, want the next one (1)", stepsAfterZero)
	}
}

// A team match takes the time the same way: set to 0 by a fighter, it ends the round on time at the next step.
func TestTeamRunner_ATimeSetToZero_EndsTheRoundOnTime(t *testing.T) {
	r := simulRunner(t, 6000)
	states := idleStates()
	zero := states[0]
	zero.Controllers = []cns.Controller{ctrlWith("RoundTimeSet", "RoundState = 2", map[string]string{"value": "0"})}
	states[0] = zero
	r.Match.Programs[0].States = states
	r.stepUntil(t, 600, func() bool { return r.Decided.Outcome != round.OutcomeNone })
	if o := r.Decided.Outcome; o != round.OutcomeTimeout && o != round.OutcomeTimeoutDraw {
		t.Errorf("outcome %v, want a timeout", o)
	}
	if r.Match.State.RoundTimer != 0 {
		t.Errorf("timer %d, want 0", r.Match.State.RoundTimer)
	}
}

// A time set to 0 while the count is held, by a TimerFreeze or by a pause, ends the round all the same: v1.0.0 decides the
// time over whenever the time left is 0 in the fight, whether or not a tick was taken off (system.go:3318-3326, 3549).
func TestRoundRunner_ATimeSetToZeroWhileTheCountIsHeld_EndsTheRound(t *testing.T) {
	for name, holder := range map[string]cns.Controller{
		"timerfreeze": ctrlWith("AssertSpecial", "RoundState = 2", map[string]string{"flag": "timerfreeze"}),
		"pause":       ctrlWith("Pause", "RoundState = 2 && var(55) = 0", map[string]string{"time": "400", "movetime": "400"}),
	} {
		r := clockRunner(t, 6000, "RoundTimeSet", "0")
		for i := range r.Programs {
			states := maps.Clone(r.Programs[i].States)
			zero := states[0]
			zero.Controllers = append(slices.Clone(zero.Controllers), holder)
			states[0] = zero
			r.Programs[i].States = states
		}
		cfg := TickConfig{Bounds: testBounds()}
		for step := 0; step < 300 && r.Decided.Outcome == round.OutcomeNone; step++ {
			if err := r.Step([2]input.TickInput{}, cfg); err != nil {
				t.Fatal(err)
			}
		}
		if o := r.Decided.Outcome; o != round.OutcomeTimeout && o != round.OutcomeTimeoutDraw {
			t.Errorf("%s: outcome %v after 300 steps, want a timeout", name, o)
		}
	}
}

// The same for a team match.
func TestTeamRunner_ATimeSetToZeroWhileTheCountIsHeld_EndsTheRound(t *testing.T) {
	r := simulRunner(t, 6000)
	states := idleStates()
	zero := states[0]
	zero.Controllers = []cns.Controller{
		ctrlWith("RoundTimeSet", "RoundState = 2", map[string]string{"value": "0"}),
		ctrlWith("AssertSpecial", "RoundState = 2", map[string]string{"flag": "timerfreeze"}),
	}
	states[0] = zero
	r.Match.Programs[0].States = states
	r.stepUntil(t, 600, func() bool { return r.Decided.Outcome != round.OutcomeNone })
	if o := r.Decided.Outcome; o != round.OutcomeTimeout && o != round.OutcomeTimeoutDraw {
		t.Errorf("outcome %v, want a timeout", o)
	}
}

// A time set to 0 during the intro ends the round in the very step the fight would start: the decision is taken when intro is
// 0 and it is taken below 0 at once, so the clock is never seen in the fight (stepRoundState, v1.0.0, system.go:3296-3329).
func TestRoundRunner_ATimeSetToZeroInTheIntro_LeavesNoStepInTheFight(t *testing.T) {
	r := timerRunner(t, 6000)
	once := ctrlWith("RoundTimeSet", "RoundState = 1 && var(55) = 0", map[string]string{"value": "0"})
	done := ctrlWith("VarSet", "RoundState = 1", map[string]string{"var(55)": "1"})
	for i := range r.Programs {
		states := maps.Clone(r.Programs[i].States)
		zero := states[0]
		zero.Controllers = append(slices.Clone(zero.Controllers), once, done)
		states[0] = zero
		r.Programs[i].States = states
	}
	cfg := TickConfig{Bounds: testBounds()}
	inFight := 0
	for step := 0; step < 200 && r.Decided.Outcome == round.OutcomeNone; step++ {
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
		if r.Clock.State() == 2 {
			inFight++
		}
	}
	if o := r.Decided.Outcome; o != round.OutcomeTimeout && o != round.OutcomeTimeoutDraw {
		t.Fatalf("outcome %v, want a timeout (the set may not have run in the intro)", o)
	}
	if inFight != 0 {
		t.Errorf("the clock was in the fight for %d steps, want none", inFight)
	}
}
