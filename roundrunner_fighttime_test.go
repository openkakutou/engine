package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// playRoundToTheEnd steps a runner of kfm against kfm, P2 knocked out at its
// fight tick koAt (0 for never), until the round is over. It returns the number
// of steps that left the clock in the fight, counted from the clock itself, and
// the number of steps whose result says they counted as fight time.
func playRoundToTheEnd(t *testing.T, r *RoundRunner, koAt int) (fightSteps, fightTimeSteps int) {
	t.Helper()
	cfg := TickConfig{Bounds: testBounds()}
	for step := 0; !r.Over; step++ {
		if step > 5000 {
			t.Fatal("the round never ended")
		}
		if koAt > 0 && fightSteps == koAt-1 && r.Clock.State() == 2 {
			r.State.Fighters[match.SideP2].Health = 0
			r.Runtimes[1].Context.Health = 0
		}
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
		if r.Clock.State() == 2 {
			fightSteps++
		}
		if r.Last.FightTime {
			fightTimeSteps++
		}
	}
	return fightSteps, fightTimeSteps
}

func timerRunner(t *testing.T, timerTicks int) *RoundRunner {
	t.Helper()
	prog := loadReferenceProgram(t, kfmCnsDef)
	starts := [2]match.FighterState{
		{Side: match.SideP1, Position: match.Position{X: -70}, Facing: match.FacingRight, Health: 1000},
		{Side: match.SideP2, Position: match.Position{X: 70}, Facing: match.FacingLeft, Health: 1000},
	}
	timings := round.Timings{StartWaitTime: 5, CtrlTime: 5, OverWaitTime: 30, OverWinTime: 20, OverTime: 20}
	r, err := NewRoundRunner([2]FighterProgram{prog, prog}, starts, timerTicks, timings, 7)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// The step of a KO's decision is also fight time: stepRoundState adds to the
// round timer while intro is 0 (system.go:3377) and takes intro below 0 for the
// KO of the step before only afterwards (3385-3391), so the timer of a round a
// KO ends has run one step more than the steps the clock spent in the fight.
func TestRoundRunner_TheStepAfterAKOCountsOnTheRoundTimer(t *testing.T) {
	r := timerRunner(t, 6000)
	fightSteps, fightTimeSteps := playRoundToTheEnd(t, r, 40)
	if want := 6000 - fightSteps - 1; r.State.RoundTimer != want {
		t.Errorf("round timer %d after %d steps in the fight, want %d (one step more for the KO)", r.State.RoundTimer, fightSteps, want)
	}
	if fightTimeSteps != fightSteps+1 {
		t.Errorf("%d steps counted as fight time, want %d (the %d in the fight and the KO's)", fightTimeSteps, fightSteps+1, fightSteps)
	}
}

// A round decided by time reaches 0 and is decided in the same step
// (system.go:3377-3391 with the timer at 0 deciding at once): the step after
// adds nothing.
func TestRoundRunner_TheStepAfterATimeoutCountsNothing(t *testing.T) {
	r := timerRunner(t, 60)
	fightSteps, fightTimeSteps := playRoundToTheEnd(t, r, 0)
	if r.State.RoundTimer != 0 || fightSteps != 60 || fightTimeSteps != 60 {
		t.Errorf("round timer %d after %d steps in the fight, %d counted as fight time, want 0, 60 and 60", r.State.RoundTimer, fightSteps, fightTimeSteps)
	}
}

// InFightAfterStep tells before a step whether it leaves the clock in the
// fight, the state the step's fight inputs and AI are judged on.
func TestRoundRunner_InFightAfterStepIsWhatTheStepReaches(t *testing.T) {
	r := timerRunner(t, 6000)
	cfg := TickConfig{Bounds: testBounds()}
	sawFight, sawOutside := false, false
	for step := 0; !r.Over; step++ {
		if step == 80 {
			r.State.Fighters[match.SideP2].Health = 0
			r.Runtimes[1].Context.Health = 0
		}
		predicted := r.InFightAfterStep()
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
		reached := r.Clock.State() == 2
		if predicted != reached {
			t.Fatalf("step %d: predicted in the fight %v, the step reached %v", step, predicted, reached)
		}
		sawFight, sawOutside = sawFight || reached, sawOutside || !reached
	}
	if !sawFight || !sawOutside {
		t.Errorf("the round saw the fight %v and outside it %v, want both", sawFight, sawOutside)
	}
}

// Ikemen GO resets a fighter's power in round 1 only (system.go:4425-4435):
// the next round starts every fighter with the power it ended the round with,
// its life at the start's, in round 2 and in round 3.
func TestRoundRunner_NextRoundKeepsEachFightersPower(t *testing.T) {
	r := timerRunner(t, 6000)
	cfg := TickConfig{Bounds: testBounds()}
	for played, powers := range [][2]int{{1500, 20}, {2700, 0}} {
		if r.State.Round != played+1 {
			t.Fatalf("round %d: the runner is at round %d", played+1, r.State.Round)
		}
		if played == 0 && (r.State.Fighters[0].Power != 0 || r.State.Fighters[1].Power != 0) {
			t.Fatalf("round 1 starts with power %d and %d, want 0 and 0", r.State.Fighters[0].Power, r.State.Fighters[1].Power)
		}
		for step := 0; r.Clock.State() != 2; step++ {
			if step > 600 {
				t.Fatal("the fight never started")
			}
			if err := r.Step([2]input.TickInput{}, cfg); err != nil {
				t.Fatal(err)
			}
		}
		for i, power := range powers {
			r.State.Fighters[i].Power = power
			r.Runtimes[i].Context.Power = power
		}
		r.State.Fighters[match.SideP2].Health = 0
		r.Runtimes[1].Context.Health = 0
		for step := 0; !r.Over; step++ {
			if step > 2000 {
				t.Fatal("the round never ended")
			}
			if err := r.Step([2]input.TickInput{}, cfg); err != nil {
				t.Fatal(err)
			}
		}
		if err := r.NextRound(); err != nil {
			t.Fatalf("NextRound after round %d: %v", played+1, err)
		}
		if r.Over || r.Decided.Outcome != round.OutcomeNone || r.State.Round != played+2 {
			t.Fatalf("after NextRound: over %v, decided %+v, round %d, want a fresh round %d", r.Over, r.Decided, r.State.Round, played+2)
		}
		for i, power := range powers {
			if r.State.Fighters[i].Power != power || r.Runtimes[i].Context.Power != power {
				t.Errorf("round %d, side %d: power %d in the state and %d in the runtime, want %d", played+2, i, r.State.Fighters[i].Power, r.Runtimes[i].Context.Power, power)
			}
			if r.State.Fighters[i].Health != 1000 || r.Runtimes[i].Context.StateNo != 5900 || r.Clock.State() != 0 {
				t.Errorf("round %d, side %d: life %d state %d clock state %d, want 1000, 5900 and 0", played+2, i, r.State.Fighters[i].Health, r.Runtimes[i].Context.StateNo, r.Clock.State())
			}
		}
	}
}

// A KO in the tick that brings the timer to 0 is decided in that step (the timer
// reaching 0 decides, system.go:3377-3391), so the step after adds nothing; a
// round with no timer still counts it.
func TestRoundRunner_AKOInTheTickTheTimerReachesZeroAddsNoStep(t *testing.T) {
	r := timerRunner(t, 60)
	fightSteps, fightTimeSteps := playRoundToTheEnd(t, r, 60)
	if r.State.RoundTimer != 0 || fightSteps != 60 || fightTimeSteps != 60 {
		t.Errorf("timer %d, %d steps in the fight, %d counted, want 0, 60 and 60", r.State.RoundTimer, fightSteps, fightTimeSteps)
	}
	u := timerRunner(t, 0)
	steps, counted := playRoundToTheEnd(t, u, 40)
	if counted != steps+1 {
		t.Errorf("untimed round: %d counted for %d in the fight, want one more", counted, steps)
	}
}

// A fighter's PalFX is cleared at a new round and not made anew, its palette remaps
// kept (char.go:4056-4062): a PalFX running at the end of a round is gone from the
// next, the remaps stay.
func TestRoundRunner_NextRoundClearsThePalFXAndKeepsThePaletteRemaps(t *testing.T) {
	r := timerRunner(t, 6000)
	ctx := &r.Runtimes[0].Context
	ctx.PalFX.Time = 50
	ctx.PalFX.Add = [3]int{30, 0, 0}
	ctx.PalRemaps = ctx.PalRemaps.AfterRemapPal([2]int{1, 0}, [2]int{2, 0})
	if err := r.NextRound(); err != nil {
		t.Fatal(err)
	}
	next := &r.Runtimes[0].Context
	if next.PalFX.Time != 0 || next.PalFX.Add != [3]int{} {
		t.Errorf("PalFX after the new round = %+v, want it cleared", next.PalFX)
	}
	if len(next.PalRemaps) == 0 {
		t.Error("the palette remaps are gone, want them kept")
	}
}
