package engine

import (
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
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

// Ikemen GO counts the round's time at the start of a tick, before the pauses step (action, v1.0.0, system.go:2806,
// 2837-2851, 3318): the first tick of a pause still takes one off, the one after its last does not. Recorded on
// v1.0.0 with a SuperPause of 44 ticks in two copies of one character: 5302 in the tick that asks for it, 5301 in
// the 45 after it, then 5300.
// The fight time counts in the same ticks as the timer.
func TestRunners_ThePausesHoldTheTimeATickLate(t *testing.T) {
	cfg := TickConfig{Bounds: testBounds()}
	type played struct {
		state, timer int
		fightTime    bool
	}
	runners := map[string]func(t *testing.T) (step func() played, pause func(super, pause int)){
		"one on one": func(t *testing.T) (func() played, func(int, int)) {
			r := timerRunner(t, 6000)
			return func() played {
				if err := r.Step([2]input.TickInput{}, cfg); err != nil {
					t.Fatal(err)
				}
				return played{r.Clock.State(), r.State.RoundTimer, r.Last.FightTime}
			}, func(super, pause int) { r.State.SuperTime, r.State.PauseTime = super, pause }
		},
		"team": func(t *testing.T) (func() played, func(int, int)) {
			r := simulRunner(t, 6000)
			return func() played {
				if err := r.Step([match.MaxPlayers]input.TickInput{}, cfg); err != nil {
					t.Fatal(err)
				}
				return played{r.Clock.State(), r.Match.State.RoundTimer, r.Last.FightTime}
			}, func(super, pause int) { r.Match.State.SuperTime, r.Match.State.PauseTime = super, pause }
		},
	}
	pauses := map[string][2]int{"super pause": {3, 0}, "pause": {0, 3}}
	for runner, start := range runners {
		for name, length := range pauses {
			t.Run(runner+" "+name, func(t *testing.T) {
				step, pause := start(t)
				last := step()
				for last.state != 2 {
					last = step()
				}
				asked := last.timer
				pause(length[0], length[1])
				var taken [5]int
				var counted [5]bool
				for i := range taken {
					last = step()
					taken[i], counted[i] = asked-last.timer, last.fightTime
				}
				if want := [5]int{1, 1, 1, 1, 2}; taken != want {
					t.Errorf("time taken off since the tick that asked for the pause: %v, want %v", taken, want)
				}
				if want := [5]bool{true, false, false, false, true}; counted != want {
					t.Errorf("ticks of fight time: %v, want %v", counted, want)
				}
			})
		}
	}
}

// The step that brings the timer to 0 decides the round before the clock steps, and so leaves the fight at once
// (stepRoundState, v1.0.0, system.go:3316-3330; the matches drill-timeover and drill-timeover-draw): the 60th tick
// of the time is out of the fight and still counts.
func TestRoundRunner_TheStepTheTimeRunsOutInLeavesTheFight(t *testing.T) {
	r := timerRunner(t, 60)
	fightSteps, fightTimeSteps := playRoundToTheEnd(t, r, 0)
	if r.State.RoundTimer != 0 || fightSteps != 59 || fightTimeSteps != 60 {
		t.Errorf("round timer %d after %d steps in the fight, %d counted as fight time, want 0, 59 and 60", r.State.RoundTimer, fightSteps, fightTimeSteps)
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

// A KO in the last tick of the fight is decided with the timer that reaches 0 in the next step, whose time counts
// as after any KO, and is won on time in the end (CheckAgain); a round with no timer counts that step too.
func TestRoundRunner_AKOInTheLastTickOfTheTime(t *testing.T) {
	r := timerRunner(t, 60)
	fightSteps, fightTimeSteps := playRoundToTheEnd(t, r, 59)
	if r.State.RoundTimer != 0 || fightSteps != 59 || fightTimeSteps != 60 || r.Decided.Outcome != round.OutcomeTimeout {
		t.Errorf("timer %d, %d steps in the fight, %d counted, outcome %v, want 0, 59, 60 and a win on time", r.State.RoundTimer, fightSteps, fightTimeSteps, r.Decided.Outcome)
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
func TestRoundRunner_NextRoundClearsThePalFXAndKeepsTheRemaps(t *testing.T) {
	r := timerRunner(t, 6000)
	ctx := &r.Runtimes[0].Context
	ctx.PalFX.Time = 50
	ctx.PalFX.Add = [3]int{30, 0, 0}
	ctx.PalRemaps = ctx.PalRemaps.AfterRemapPal([2]int{1, 0}, [2]int{2, 0})
	ctx.SpriteRemaps = ctx.SpriteRemaps.With([2]int{0, 0}, [2]int{5000, 20})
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
	// remapSpr is made anew in round 1 and for a new Turns member alone (v1.0.0, system.go:4317-4343).
	if group, _ := next.SpriteRemaps.Shown(0, 0); group != 5000 {
		t.Errorf("sprite 0,0 is shown by group %d, want the 5000 of the round before", group)
	}
}

// AssertSpecial timerfreeze stops the round's time (GSF_timerfreeze, v1.0.0, system.go:3318).
func TestRoundRunner_TimerFreezeStopsTheTime(t *testing.T) {
	r := timerRunner(t, 60)
	cfg := TickConfig{Bounds: testBounds()}
	for r.Clock.State() != 2 {
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
	}
	before := r.State.RoundTimer
	if err := r.Runtimes[1].Context.Asserted.Set("timerfreeze", true); err != nil {
		t.Fatal(err)
	}
	if err := r.Step([2]input.TickInput{}, cfg); err != nil {
		t.Fatal(err)
	}
	if r.State.RoundTimer != before {
		t.Errorf("the timer went from %d to %d in a frozen tick", before, r.State.RoundTimer)
	}
	if err := r.Step([2]input.TickInput{}, cfg); err != nil {
		t.Fatal(err)
	}
	if r.State.RoundTimer != before-1 {
		t.Errorf("the timer is %d after the freeze, want %d", r.State.RoundTimer, before-1)
	}
}

// The variables from intpersistindex and floatpersistindex on go on to the next round, those before start again at 0,
// as all do without the two; the named ones go on (resetRoundState, v1.0.0, system.go:2516-2526; the match
// ash-xiii-moves-ko, tick 1491, whose gauge is in var(20)).
func TestRoundRunner_NextRoundKeepsTheVariablesItsDataSays(t *testing.T) {
	for _, tc := range []struct {
		data                 string
		kept, cleared, fkept float64
	}{
		{"[Data]\nIntPersistIndex = 20\nFloatPersistIndex = 5\n", 7, 0, 1.5},
		{"[Data]\nlife = 1000\n", 0, 0, 0},
	} {
		r := kfmRunner(t, round.DefaultTimings)
		consts, err := evaluator.ParseConstantFiles(strings.NewReader(tc.data))
		if err != nil {
			t.Fatal(err)
		}
		last := &r.Runtimes[match.SideP1].Context
		last.Consts = consts
		last.Vars[20], last.Vars[19], last.FVars[5] = 7, 7, 1.5
		last.Maps = map[string]evaluator.Value{"gauge": evaluator.IntValue(3)}
		if err := r.NextRound(); err != nil {
			t.Fatal(err)
		}
		next := r.Runtimes[match.SideP1].Context
		if float64(next.Vars[20]) != tc.kept || float64(next.Vars[19]) != tc.cleared || float64(next.FVars[5]) != tc.fkept {
			t.Errorf("%q: var(20) %v, var(19) %v, fvar(5) %v, want %v, %v, %v", tc.data, next.Vars[20], next.Vars[19], next.FVars[5], tc.kept, tc.cleared, tc.fkept)
		}
		if next.Maps["gauge"].Int() != 3 {
			t.Errorf("map(gauge) = %v, want 3", next.Maps["gauge"])
		}
	}
}

// GameTime goes on from a round to the next (matchTime, v1.0.0, system.go:1806; the match
// nakoruru-cvs-moves-ko, tick 2221).
func TestRoundRunner_GameTimeGoesOnInTheNextRound(t *testing.T) {
	r := kfmRunner(t, round.DefaultTimings)
	gameTime := func() int {
		t.Helper()
		if err := r.Step([2]input.TickInput{}, TickConfig{Bounds: testBounds()}); err != nil {
			t.Fatal(err)
		}
		return r.Runtimes[match.SideP1].Context.GameTime
	}
	for range 9 {
		gameTime()
	}
	if err := r.NextRound(); err != nil {
		t.Fatal(err)
	}
	if got := gameTime(); got != 10 {
		t.Errorf("GameTime = %d in the tick after nine and a new round, want 10", got)
	}
}

// RoundTime counts the ticks of the round, 0 in its first (tickCount, which resetRound puts back to 0, v1.0.0,
// system.go:2457, 2646).
func TestRunners_RoundTimeStartsAgainInTheNextRound(t *testing.T) {
	roundTime := func(c evaluator.Context) int {
		t.Helper()
		v, err := evaluator.Evaluate("RoundTime", c)
		if err != nil {
			t.Fatal(err)
		}
		return v.Int()
	}
	duel := kfmRunner(t, round.DefaultTimings)
	team := simulRunner(t, 99*60)
	for range 9 {
		stepBoth(t, duel, team)
	}
	if err := duel.NextRound(); err != nil {
		t.Fatal(err)
	}
	if err := team.NextRound(); err != nil {
		t.Fatal(err)
	}
	for want := range 2 {
		stepBoth(t, duel, team)
		if got := roundTime(duel.Runtimes[match.SideP1].Context); got != want {
			t.Errorf("duel: RoundTime = %d, want %d", got, want)
		}
		if got := roundTime(team.Match.Runtimes[0].Context); got != want {
			t.Errorf("team: RoundTime = %d, want %d", got, want)
		}
	}
}

func stepBoth(t *testing.T, duel *RoundRunner, team *TeamRunner) {
	t.Helper()
	if err := duel.Step([2]input.TickInput{}, TickConfig{Bounds: testBounds()}); err != nil {
		t.Fatal(err)
	}
	if err := team.Step([match.MaxPlayers]input.TickInput{}, TickConfig{Bounds: testBounds()}); err != nil {
		t.Fatal(err)
	}
}

// Once the time is over the keys do nothing until the next round (inputWait, v1.0.0, char.go:9297-9304; the match
// turns-ash-lee-nakoruru-kfm, tick 982), but for a fighter asserting postroundinput; noinput stops them at any
// time (13280).
func TestRunners_TheKeysDoNothingOnceTheTimeIsOver(t *testing.T) {
	const crouching = 10
	for _, tt := range []struct {
		name       string
		assert     string
		timeIsOver bool
		crouches   bool
	}{
		{name: "in the fight", crouches: true},
		{name: "in the fight with noinput", assert: "noinput"},
		{name: "time over", timeIsOver: true},
		{name: "time over with postroundinput", assert: "postroundinput", timeIsOver: true, crouches: true},
	} {
		r := timerRunner(t, 600)
		step := func(keys input.TickInput) {
			t.Helper()
			c := &r.Runtimes[0].Context
			if tt.assert != "" {
				if err := c.Asserted.Set(tt.assert, true); err != nil {
					t.Fatal(err)
				}
			}
			if err := r.Step([2]input.TickInput{keys}, TickConfig{Bounds: testBounds()}); err != nil {
				t.Fatal(err)
			}
		}
		for r.Clock.State() < 2 || !r.Runtimes[0].Context.Ctrl {
			step(input.TickInput{})
		}
		if tt.timeIsOver {
			r.State.RoundTimer = 1
		}
		step(input.TickInput{})
		step(input.TickInput{Down: true})
		step(input.TickInput{Down: true})
		if state := r.Runtimes[0].Context.StateNo; (state == crouching) != tt.crouches {
			t.Errorf("%s: state %d with down held, crouches should be %v", tt.name, state, tt.crouches)
		}
	}
}

// A fighter on the ground does not jump between the decision and over.waittime (v1.0.0, char.go:11746-11747).
func TestRoundRunner_NobodyJumpsInRoundState3(t *testing.T) {
	const jumping = 40
	for _, tt := range []struct {
		name, assert string
		decided      bool
		jumps        bool
	}{
		{name: "in the fight", jumps: true},
		{name: "decided", decided: true},
		{name: "decided, with postroundinput", assert: "postroundinput", decided: true, jumps: true},
	} {
		r := timerRunner(t, 600)
		for r.Clock.State() < 2 || !r.Runtimes[0].Context.Ctrl {
			if err := r.Step([2]input.TickInput{}, TickConfig{Bounds: testBounds()}); err != nil {
				t.Fatal(err)
			}
		}
		if tt.decided {
			r.State.Fighters[1].Health, r.Runtimes[1].Context.Health = 0, 0
		}
		jumped := false
		for range 5 {
			c := &r.Runtimes[0].Context
			if tt.assert != "" {
				if err := c.Asserted.Set(tt.assert, true); err != nil {
					t.Fatal(err)
				}
			}
			keys := input.TickInput{Up: r.Clock.State() == 3 || !tt.decided}
			if err := r.Step([2]input.TickInput{keys}, TickConfig{Bounds: testBounds()}); err != nil {
				t.Fatal(err)
			}
			jumped = jumped || r.Runtimes[0].Context.StateNo == jumping
		}
		if jumped != tt.jumps {
			t.Errorf("%s: jumped %v, want %v", tt.name, jumped, tt.jumps)
		}
	}
}

// The max power mode and the most life a host gave last the whole match, each round starting with that life
// (v1.0.0, system.go:4249-4303, 4376-4385).
func TestRunners_WhatTheHostGaveLastsTheMatch(t *testing.T) {
	duel := kfmRunner(t, round.DefaultTimings)
	first := &duel.Runtimes[0].Context
	first.MaxPowerMode, first.LifeMax = true, 20000
	if err := duel.NextRound(); err != nil {
		t.Fatal(err)
	}
	if c := duel.Runtimes[0].Context; !c.MaxPowerMode || c.LifeMax != 20000 || c.Health != 20000 || duel.State.Fighters[0].Health != 20000 {
		t.Errorf("duel: max power mode %v, life %d of %d (state %d), want true and 20000", c.MaxPowerMode, c.Health, c.LifeMax, duel.State.Fighters[0].Health)
	}
	team := simulRunner(t, 99*60)
	team.Match.Runtimes[2].Context.MaxPowerMode = true
	if err := team.NextRound(); err != nil {
		t.Fatal(err)
	}
	if !team.Match.Runtimes[2].Context.MaxPowerMode {
		t.Error("team: the max power mode is lost")
	}
}
