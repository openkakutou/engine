package engine

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

func kfmRunner(t *testing.T, timings round.Timings) *RoundRunner {
	t.Helper()
	return kfmRunnerOf(t, kfmCnsDef, timings)
}

// kfmRunnerOf is kfmRunner for the character of the given .def.
func kfmRunnerOf(t *testing.T, def string, timings round.Timings) *RoundRunner {
	t.Helper()
	prog := loadReferenceProgram(t, def)
	starts := [2]match.FighterState{
		{Side: match.SideP1, Position: match.Position{X: -70}, Facing: match.FacingRight, Health: 1000},
		{Side: match.SideP2, Position: match.Position{X: 70}, Facing: match.FacingLeft, Health: 1000},
	}
	r, err := NewRoundRunner([2]FighterProgram{prog, prog}, starts, 99*60, timings, 7)
	if err != nil {
		t.Fatalf("NewRoundRunner: %v", err)
	}
	return r
}

func TestRoundRunner_StartsInState5900AndReachesTheFight(t *testing.T) {
	r := kfmRunner(t, round.DefaultTimings)
	if s := r.Runtimes[0].Context.StateNo; s != 5900 || r.Runtimes[0].Context.Ctrl {
		t.Fatalf("round start: state %d ctrl %v, want 5900 without control", s, r.Runtimes[0].Context.Ctrl)
	}
	if r.State.RandSeed != 7 {
		t.Errorf("seed = %d, want 7", r.State.RandSeed)
	}
	cfg := TickConfig{Bounds: testBounds()}
	for tick := 0; r.Clock.State() != 2; tick++ {
		if tick > 600 {
			t.Fatal("the fight never started")
		}
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
	}
	for i, rt := range r.Runtimes {
		if !rt.Context.Ctrl || rt.Context.StateNo != 0 {
			t.Errorf("side %d at the fight start: state %d ctrl %v, want 0 with control", i, rt.Context.StateNo, rt.Context.Ctrl)
		}
	}
}

// After a KO, the players' inputs wait from over.waittime on: a held walk
// must stop acting then, and not before.
func TestRoundRunner_IgnoresInputsDuringInputWait(t *testing.T) {
	timings := round.Timings{StartWaitTime: 5, CtrlTime: 5, OverWaitTime: 30, OverWinTime: 200, OverTime: 200}
	r := kfmRunner(t, timings)
	cfg := TickConfig{Bounds: testBounds()}
	walk := [2]input.TickInput{{Right: true}}
	koDone := false
	walkedBeforeWait, stoppedInWait := false, false
	for tick := 0; tick < 600 && !stoppedInWait; tick++ {
		if r.Clock.State() == 2 && !koDone && tick > 150 {
			r.State.Fighters[match.SideP2].Health = 0
			r.Runtimes[1].Context.Health = 0
			koDone = true
		}
		waiting := r.Clock.InputWait()
		if err := r.Step(walk, cfg); err != nil {
			t.Fatal(err)
		}
		state := r.Runtimes[0].Context.StateNo
		switch {
		case !waiting && state == 20:
			walkedBeforeWait = true
		case waiting && walkedBeforeWait && state == 0:
			stoppedInWait = true
		}
	}
	if !walkedBeforeWait {
		t.Fatal("P1 never walked before the input wait: the test proves nothing")
	}
	if !stoppedInWait {
		t.Error("P1 kept walking during the input wait: its inputs were not ignored")
	}
}

func TestRoundRunner_RoundOverStopsTheRunner(t *testing.T) {
	timings := round.Timings{StartWaitTime: 5, CtrlTime: 5, OverWaitTime: 5, OverWinTime: 5, OverTime: 5}
	r := kfmRunner(t, timings)
	r.EndsMatch = func(round.RoundResult) bool { return true }
	cfg := TickConfig{Bounds: testBounds()}
	koDone := false
	for tick := 0; tick < 1000 && !r.Over; tick++ {
		if r.Clock.State() == 2 && !koDone && tick > 150 {
			r.State.Fighters[match.SideP2].Health = 0
			r.Runtimes[1].Context.Health = 0
			// Set to 0 by hand, the fighter never reaches state 5150: it is
			// over_ko as if it had (system.go:3455).
			r.Runtimes[1].Context.OverKO = true
			koDone = true
		}
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
	}
	if !r.Over {
		t.Fatal("the round never ended")
	}
	if r.Decided.Outcome != round.OutcomeKO || r.Decided.Winner != match.SideP1 {
		t.Errorf("decided = %+v, want a KO won by P1", r.Decided)
	}
	if err := r.Step([2]input.TickInput{}, cfg); err == nil || !strings.Contains(err.Error(), "over") {
		t.Errorf("Step after the end = %v, want an error saying the round is over", err)
	}
}

func TestNewRoundRunner_AFighterWithoutStatesIsAnError(t *testing.T) {
	starts := [2]match.FighterState{{Side: match.SideP1, Health: 1000}, {Side: match.SideP2, Health: 1000}}
	_, err := NewRoundRunner([2]FighterProgram{}, starts, 99*60, round.DefaultTimings, 1)
	if err == nil || !strings.Contains(err.Error(), "side 0") {
		t.Errorf("error = %v, want one naming side 0", err)
	}
}

// stepTo steps the runner with no input until it has played n ticks.
func stepTo(t *testing.T, r *RoundRunner, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		if err := r.Step([2]input.TickInput{}, TickConfig{Bounds: testBounds()}); err != nil {
			t.Fatalf("Step %d: %v", i, err)
		}
	}
}

func TestRoundRunner_LastIsTheZeroValueBeforeTheFirstStep(t *testing.T) {
	r := kfmRunner(t, round.DefaultTimings)
	if !reflect.DeepEqual(r.Last, TickResult{}) {
		t.Errorf("Last before any Step = %+v, want the zero value", r.Last)
	}
}

func TestRoundRunner_LastCarriesTheSoundsOfTheTickThenIsReplaced(t *testing.T) {
	r := kfmRunner(t, round.DefaultTimings)
	// Kung Fu Man's round start plays common sound 5,2 on its 77th tick: its
	// intro animation restarts until the clock reaches RoundState 1 at tick 30
	// (kfm.cns:176-179) and its element 7 (kfm.air, action 190) starts 48
	// ticks after tick 29.
	stepTo(t, r, 77)
	want := []evaluator.SoundEvent{{Group: 5, Sample: 2, Common: true, Channel: -1}}
	if !reflect.DeepEqual(r.Last.Sounds[match.SideP1], want) {
		t.Fatalf("Last.Sounds[P1] = %+v, want %+v", r.Last.Sounds[match.SideP1], want)
	}
	stepTo(t, r, 1)
	if len(r.Last.Sounds[match.SideP1]) != 0 {
		t.Errorf("Last.Sounds[P1] after a silent tick = %+v, want none (replaced, not accumulated)", r.Last.Sounds[match.SideP1])
	}
}

func TestRoundRunner_LastIsKeptWhenStepFailsAfterTheRoundIsOver(t *testing.T) {
	r := kfmRunner(t, round.DefaultTimings)
	stepTo(t, r, 77)
	r.Over = true
	before := r.Last
	if err := r.Step([2]input.TickInput{}, TickConfig{Bounds: testBounds()}); err == nil {
		t.Fatal("Step after the end succeeded")
	}
	if !reflect.DeepEqual(r.Last, before) {
		t.Errorf("Last changed by a failing Step: %+v, want %+v", r.Last, before)
	}
}

func TestNewRoundRunner_TheErrorNamesTheFailingSideTyped(t *testing.T) {
	prog := loadReferenceProgram(t, kfmCnsDef)
	starts := [2]match.FighterState{{Side: match.SideP1, Health: 1000}, {Side: match.SideP2, Health: 1000}}
	_, err := NewRoundRunner([2]FighterProgram{prog, {}}, starts, 99*60, round.DefaultTimings, 1)
	var sideErr *SideError
	if !errors.As(err, &sideErr) {
		t.Fatalf("error = %v, want a *SideError", err)
	}
	if sideErr.Side != match.SideP2 {
		t.Errorf("Side = %v, want P2", sideErr.Side)
	}
	if !strings.HasPrefix(err.Error(), "side 1: ") {
		t.Errorf("text = %q, want it to start with \"side 1: \"", err.Error())
	}
	if !errors.Is(err, sideErr.Err) || sideErr.Err == nil {
		t.Errorf("the underlying error is not reachable: %v", sideErr.Err)
	}
}

// system.go:3598-3599 in a one-on-one match: the winner is perfect at full life.
func TestRoundRunner_KOWin_IsPerfectOnlyWhenTheWinnerIsAtFullLife(t *testing.T) {
	for _, c := range []struct {
		life int
		want bool
	}{{1000, true}, {999, false}} {
		r := kfmRunner(t, round.Timings{StartWaitTime: 5, CtrlTime: 5, OverWaitTime: 5, OverWinTime: 5, OverTime: 5})
		cfg := TickConfig{Bounds: testBounds()}
		for tick := 0; r.Clock.State() != 2; tick++ {
			if tick > 600 {
				t.Fatal("the fight never started")
			}
			if err := r.Step([2]input.TickInput{}, cfg); err != nil {
				t.Fatal(err)
			}
		}
		r.State.Fighters[0].Health, r.Runtimes[0].Context.Health = c.life, c.life
		r.State.Fighters[1].Health, r.Runtimes[1].Context.Health = 0, 0
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
		if got := r.Runtimes[0].Context.RoundEnd.Perfect; got != c.want {
			t.Errorf("winner at %d life: RoundEnd.Perfect = %v, want %v", c.life, got, c.want)
		}
	}
}

// system.go:3470-3477: the winner, still in control and at rest in RoundState
// 3, has its control taken on the first tick of RoundState 4.
func TestRoundRunner_TheWinnerLosesItsControlOnTheFirstTickOfRoundState4(t *testing.T) {
	// With an over.wintime of 1 the poses come on that same tick.
	for _, overWinTime := range []int{20, 1} {
		t.Run(fmt.Sprintf("over.wintime %d", overWinTime), func(t *testing.T) {
			testWinnerLosesItsControl(t, overWinTime)
		})
	}
}

func testWinnerLosesItsControl(t *testing.T, overWinTime int) {
	t.Helper()
	r := kfmRunner(t, round.Timings{StartWaitTime: 5, CtrlTime: 5, OverWaitTime: 5, OverWinTime: overWinTime, OverTime: 5})
	// Without a win pose, whose header would take the control too.
	delete(r.Programs[0].States, 180)
	cfg := TickConfig{Bounds: testBounds()}
	step := func() {
		t.Helper()
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
	}
	for tick := 0; r.Clock.State() != 2; tick++ {
		if tick > 600 {
			t.Fatal("the fight never started")
		}
		step()
	}
	r.State.Fighters[1].Health, r.Runtimes[1].Context.Health = 0, 0
	for r.Clock.State() != 3 {
		step()
	}
	if !r.Runtimes[0].Context.Ctrl {
		t.Fatal("the winner has no control in RoundState 3")
	}
	for r.Clock.State() != 4 {
		step()
	}
	if r.Runtimes[0].Context.Ctrl {
		t.Error("the winner keeps its control in RoundState 4")
	}
}

// fightStart is the tick the clock reaches the fight, the runner given its tick's
// inputs by inputs (none past its end).
func fightStart(t *testing.T, r *RoundRunner, inputs map[int][2]input.TickInput) int {
	t.Helper()
	cfg := TickConfig{Bounds: testBounds()}
	for tick := 1; tick <= 900; tick++ {
		if err := r.Step(inputs[tick], cfg); err != nil {
			t.Fatal(err)
		}
		if r.Clock.State() == 2 {
			return tick
		}
	}
	t.Fatal("the fight never started")
	return 0
}

// A character's dialogue holds round 1 where the intro has reached ctrl.time until
// it is over (fightscreen.go:3615, motif.go:3333-3340): the fight starts as many
// ticks later as the dialogue is active, which a cancel key of any player ends at
// once. Recorded in the kfm_zss mirror (testdata/differential/kfm_zss-mirror), which
// the cancel key of P2 at tick 273 ends and which starts its fight at tick 383.
func TestRoundRunner_ADialogueHoldsTheFirstRoundsIntro(t *testing.T) {
	info := round.DialogueInfo{StartTime: 5, EndTime: 3, SwitchTime: 4, SkipTime: 1000, TextDelay: [2]int{2, 2}}
	timings := round.DefaultTimings
	timings.Dialogue = &info
	base := fightStart(t, kfmRunner(t, timings), nil)

	r := kfmRunner(t, timings)
	r.Runtimes[0].Context.Dialogue = []string{"<p1>abc"}
	held := fightStart(t, r, nil)
	// 5-1 start ticks, typing a, b, c (ticks 5, 7, 9 of its count), 4 switch ticks
	// from the last, one for the end count to be set and 3 to count down:
	// round.Dialogue's own length, counted by hand in its test.
	want := 0
	for d := round.NewDialogue(info, []string{"<p1>abc"}, nil); d.Active(); want++ {
		d.Step(false, false)
	}
	if held-base != want {
		t.Errorf("the fight starts %d ticks later with a dialogue, want its %d active ticks", held-base, want)
	}

	// A cancel key of P2 pressed once the dialogue is playing ends it at once, the
	// tick after the press (the dialogue is stepped after the round's own tick).
	c := kfmRunner(t, timings)
	c.Runtimes[0].Context.Dialogue = []string{"<p1>abc"}
	cfg := TickConfig{Bounds: testBounds()}
	tick := 0
	for c.Dialogue() == nil {
		tick++
		if tick > 900 {
			t.Fatal("the dialogue never started")
		}
		if err := c.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
	}
	for n := 0; c.Dialogue() != nil; n++ {
		if n > 3 {
			t.Fatal("the dialogue goes on after a cancel key")
		}
		hold := [2]input.TickInput{{}, {Buttons: map[string]bool{"x": true}}}
		if err := c.Step(hold, cfg); err != nil {
			t.Fatal(err)
		}
	}
}

// A caller may hand Step the same map every tick, changing it between them (the
// game does): a key pressed this tick is one that was not down the tick before,
// whatever the caller did to its map since.
func TestRoundRunner_TheDialogueSeesAKeyPressedOnAMapTheCallerReuses(t *testing.T) {
	info := round.DialogueInfo{StartTime: 5, EndTime: 3, SwitchTime: 1000, SkipTime: 1000, TextDelay: [2]int{2, 2}}
	timings := round.DefaultTimings
	timings.Dialogue = &info
	r := kfmRunner(t, timings)
	r.Runtimes[0].Context.Dialogue = []string{"<p1>abc"}
	cfg := TickConfig{Bounds: testBounds()}
	shared := map[string]bool{}
	step := func(x bool) {
		t.Helper()
		shared["x"] = x
		if err := r.Step([2]input.TickInput{{}, {Buttons: shared}}, cfg); err != nil {
			t.Fatal(err)
		}
	}
	for tick := 0; r.Dialogue() == nil; tick++ {
		if tick > 900 {
			t.Fatal("the dialogue never started")
		}
		step(false)
	}
	step(false)
	step(true) // pressed now, on the map the runner was given at the tick before
	if r.Dialogue() != nil {
		t.Error("the dialogue goes on after a cancel key pressed on a reused map")
	}
}

// The dialogue is played after the intro skip of the same tick (runIntroSkip is
// in action, system.go:2954, and uiAction follows): a skipped intro puts the clock
// at ctrl.time, where the dialogue starts, even when there is no round call to
// hold the clock there (callfight.time 0), and the same tick.
func TestRoundRunner_ADialogueStartsOnTheTickAnIntroSkipReachesCtrlTime(t *testing.T) {
	timings := round.DefaultTimings
	timings.CallTime = 0
	r := kfmRunnerOf(t, kfmZssDef, timings)
	cfg := TickConfig{Bounds: testBounds()}
	skipTick, startTick := 0, 0
	for tick := 1; tick <= 400 && startTick == 0; tick++ {
		in := [2]input.TickInput{}
		if tick == 40 {
			in[0] = input.TickInput{Buttons: map[string]bool{"a": true}}
		}
		before := r.Runtimes[0].Context.StateNo
		if err := r.Step(in, cfg); err != nil {
			t.Fatal(err)
		}
		if before == 191 && r.Runtimes[0].Context.StateNo == 0 {
			skipTick = tick
		}
		if r.Dialogue() != nil {
			startTick = tick
		}
	}
	if skipTick == 0 || startTick != skipTick {
		t.Errorf("the intro was skipped on tick %d and the dialogue started on tick %d, want the same", skipTick, startTick)
	}
}

// A forcing player's Dialogue (force = 1) plays its own lines, whichever round and
// moment, with no draw among the players who have lines (dialogueForce,
// motif.go:3271-3276, 3337-3339, 4357-4372), and holds the round clock, the timer
// included, while it plays (fightscreen.go:3615, system.go:3333-3336).
func TestRoundRunner_AForcedDialoguePlaysTheForcersLinesInTheFightAndHoldsTheTimer(t *testing.T) {
	info := round.DialogueInfo{StartTime: 2, EndTime: 2, SwitchTime: 3, SkipTime: 1000, TextDelay: [2]int{1, 1}}
	timings := round.DefaultTimings
	timings.Dialogue = &info
	r := kfmRunner(t, timings)
	cfg := TickConfig{Bounds: testBounds()}
	fightStart(t, r, nil)
	for i := 0; i < 3; i++ {
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
	}
	// P2 has a long line, P1 forces a short one.
	r.Runtimes[1].Context.Dialogue = []string{"<p2>a line that is much longer than the forcing one"}
	r.Runtimes[0].Context.Dialogue = []string{"<p1>ab"}
	r.Runtimes[0].Context.DialogueForce = true
	seed := r.State.RandSeed
	want := 0
	for d := round.NewDialogue(info, []string{"<p1>ab"}, nil); d.Active(); want++ {
		d.Step(false, false)
	}
	if err := r.Step([2]input.TickInput{}, cfg); err != nil {
		t.Fatal(err)
	}
	if r.Dialogue() == nil {
		t.Fatal("the forced dialogue did not start in the fight")
	}
	timer := r.State.RoundTimer
	active := 0
	for r.Dialogue() != nil {
		active++
		if active > 500 {
			t.Fatal("the dialogue never ends")
		}
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
		if r.Dialogue() != nil && r.State.RoundTimer != timer {
			t.Fatalf("the round timer went from %d to %d while the dialogue held the round", timer, r.State.RoundTimer)
		}
	}
	if active != want {
		t.Errorf("the forcer's line played %d ticks after it started, want %d (its own, not the long line of the other)", active, want)
	}
	if r.State.RandSeed != seed {
		t.Errorf("the seed moved from %d to %d: a forced dialogue draws no player", seed, r.State.RandSeed)
	}
}

// hidebars is one flag for the match, set by any player's controller, and the
// lifebars stay hidden until the dialogue has been cleared (bytecode.go:12814,
// motif.go:4432); a motif whose dialogue is disabled hides nothing.
func TestRoundRunner_HidebarsFromAnyPlayersDialogueHidesTheBarsUntilItIsOver(t *testing.T) {
	info := round.DialogueInfo{StartTime: 2, EndTime: 2, SwitchTime: 3, SkipTime: 1000, TextDelay: [2]int{1, 1}}
	timings := round.DefaultTimings
	timings.Dialogue = &info
	r := kfmRunner(t, timings)
	r.Runtimes[0].Context.Dialogue = []string{"<p1>ab"}
	r.Runtimes[1].Context.DialogueHideBars = true // the other player's controller wrote it
	if !r.DialogueHidesBars() {
		t.Error("the bars are shown with a hidebars written by the other player")
	}
	cfg := TickConfig{Bounds: testBounds()}
	for tick := 0; r.Dialogue() == nil; tick++ {
		if tick > 900 {
			t.Fatal("the dialogue never started")
		}
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
	}
	for r.Dialogue() != nil {
		if !r.DialogueHidesBars() {
			t.Fatal("the bars show while the dialogue plays")
		}
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
	}
	if r.DialogueHidesBars() {
		t.Error("the bars are still hidden after the dialogue was cleared")
	}
	off := round.DefaultTimings
	off.Dialogue = &round.DialogueInfo{Disabled: true}
	q := kfmRunner(t, off)
	q.Runtimes[1].Context.DialogueHideBars = true
	if q.DialogueHidesBars() {
		t.Error("a disabled dialogue hides the bars")
	}
}

// A forced dialogue that starts on the tick that knocks a fighter out holds the
// decision: Ikemen GO decides at the start of the next tick, in stepRoundState,
// which does nothing while the dialogue is active (system.go:3335, 3385;
// fightscreen.go:3615). Nothing is decided until it ends, on the state of that
// moment.
func TestRoundRunner_AForcedDialogueStartingOnAKOHoldsTheDecisionUntilItEnds(t *testing.T) {
	info := round.DialogueInfo{StartTime: 2, EndTime: 2, SwitchTime: 3, SkipTime: 1000, TextDelay: [2]int{1, 1}}
	timings := round.DefaultTimings
	timings.Dialogue = &info
	r := kfmRunner(t, timings)
	cfg := TickConfig{Bounds: testBounds()}
	fightStart(t, r, nil)
	r.State.Fighters[1].Health, r.Runtimes[1].Context.Health = 0, 0
	r.Runtimes[0].Context.Dialogue = []string{"<p1>ab"}
	r.Runtimes[0].Context.DialogueForce = true
	if err := r.Step([2]input.TickInput{}, cfg); err != nil {
		t.Fatal(err)
	}
	if r.Dialogue() == nil {
		t.Fatal("the forced dialogue did not start")
	}
	if r.Decided.Outcome != round.OutcomeNone || r.Last.Round.Outcome != round.OutcomeNone {
		t.Fatalf("the round was decided (%v) on the tick the dialogue started, want nothing until it ends", r.Decided)
	}
	for r.Dialogue() != nil {
		if r.Decided.Outcome != round.OutcomeNone {
			t.Fatal("decided while the dialogue plays")
		}
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
	}
	if r.Decided.Outcome != round.OutcomeKO || r.Decided.Winner != match.SideP1 {
		t.Errorf("decided %+v when the dialogue ended, want P1's KO", r.Decided)
	}
}

// ticksFromKOToInputWait plays a Kung Fu Man mirror, knocks P2 out once the fight has run
// 150 ticks and gives the ticks from the tick that decides the round to the first one whose
// inputs wait (Clock.InputWait, char.go:9526-9539).
func ticksFromKOToInputWait(t *testing.T, timings round.Timings) (frames []int, wait int) {
	t.Helper()
	r := kfmRunner(t, timings)
	cfg := TickConfig{Bounds: testBounds()}
	decidedAt := 0
	for tick := 1; tick <= 900 && !r.Over; tick++ {
		if r.Clock.State() == 2 && decidedAt == 0 && tick > 150 {
			r.State.Fighters[match.SideP2].Health = 0
			r.Runtimes[1].Context.Health = 0
		}
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
		if decidedAt == 0 && r.Decided.Outcome != round.OutcomeNone {
			decidedAt = tick
		}
		if decidedAt != 0 {
			frames = append(frames, r.Frames)
			if wait == 0 && r.Clock.InputWait() {
				wait = tick - decidedAt
			}
		}
	}
	return frames, wait
}

// During the KO's slow motion the round's clock counts ticks, not the several frames of each: once the round
// is decided FightScreenRound.act lets it step on the first frame of a tick only (fightscreen.go:3604-3606).
// The real program, with a KO at tick 260 and the nightly's slow motion, has sys.intro at -(tick - 260) on every
// frame of it, down to over.waittime (45) at tick 305.
func TestRoundRunner_TheClockCountsTicksDuringTheKOSlowMotion(t *testing.T) {
	base := round.Timings{StartWaitTime: 5, CtrlTime: 5, OverWaitTime: 45, OverWinTime: 200, OverTime: 400}
	_, plain := ticksFromKOToInputWait(t, base)
	if plain != 45 {
		t.Fatalf("without a slow motion the inputs wait %d ticks after the KO, want 45", plain)
	}
	base.Slow = round.Slow{Time: 60, FadeTime: 45, Speed: 0.25}
	frames, slowed := ticksFromKOToInputWait(t, base)
	if slowed != 45 {
		t.Errorf("with the nightly's slow motion the inputs wait %d ticks after the KO, want 45 as without it", slowed)
	}
	if len(frames) < 4 || frames[0] != 1 || frames[1] != 1 || frames[2] != 4 || frames[3] != 4 {
		t.Errorf("frames of the ticks from the KO: %v, want 1, 1 then 4, 4", frames[:min(len(frames), 6)])
	}
}

// A fade out that starts during the slow motion steps on every frame, where the clock counts ticks
// (fadeOut.step, fightscreen.go:3573-3576, comes before act's test of the tick).
func TestRoundRunner_FadeFramesCountsTheFramesOfTheSlowMotion(t *testing.T) {
	r := kfmRunner(t, round.Timings{StartWaitTime: 5, CtrlTime: 5, OverWaitTime: 2, OverWinTime: 1, OverTime: 12, FadeOut: 6,
		Slow: round.Slow{Time: 60, FadeTime: 45, Speed: 0.25}})
	fightStart(t, r, nil)
	r.State.Fighters[1].Health, r.Runtimes[1].Context.Health = 0, 0
	want := -1
	for tick := 0; !r.Over; tick++ {
		if tick > 300 {
			t.Fatal("the round never ended")
		}
		framesBefore := r.Frames
		if err := r.Step([2]input.TickInput{}, TickConfig{Bounds: testBounds()}); err != nil {
			t.Fatal(err)
		}
		if want >= 0 {
			want += framesBefore
		} else if r.FadeFrames >= 0 {
			want = 0
		}
		if r.FadeFrames != want {
			t.Fatalf("tick %d after the KO: FadeFrames %d, want %d", tick, r.FadeFrames, want)
		}
	}
	if want <= 5 {
		t.Errorf("FadeFrames at the end %d, want more than the 5 ticks of the fade: the slow motion was over", want)
	}
}

// The winner's inputs are read until over.waittime ticks after the decision and wait from there to the poses
// (inputWait, char.go:9526-9539), the slow motion changing nothing to it: the real program's Kung Fu Man takes
// a press 20 ticks after the KO and none 50 ticks after it.
func TestRoundRunner_TheWinnersPressesWaitFromOverWaitTimeWhateverTheSlowMotion(t *testing.T) {
	for _, slow := range []round.Slow{{}, {Time: 60, FadeTime: 45, Speed: 0.25}} {
		for _, c := range []struct {
			pressAt int
			punches bool
		}{{25, true}, {40, true}, {50, false}} {
			timings := round.Timings{StartWaitTime: 5, CtrlTime: 5, OverWaitTime: 45, OverWinTime: 200, OverTime: 400, Slow: slow}
			if punched := winnerPunches(t, timings, c.pressAt); punched != c.punches {
				t.Errorf("slow.time %d, x pressed %d ticks after the KO: punched %v, want %v", slow.Time, c.pressAt, punched, c.punches)
			}
		}
	}
}

// winnerPunches knocks P2 out, presses P1's x on one tick, pressAt ticks after the decision, and tells
// whether P1 punches (state 200).
func winnerPunches(t *testing.T, timings round.Timings, pressAt int) bool {
	t.Helper()
	r := kfmRunner(t, timings)
	fightStart(t, r, nil)
	r.State.Fighters[1].Health, r.Runtimes[1].Context.Health = 0, 0
	sinceKO := -1
	for sinceKO < pressAt+5 {
		if r.Decided.Outcome != round.OutcomeNone {
			sinceKO++
		}
		in := [2]input.TickInput{}
		if sinceKO == pressAt {
			in[0].Buttons = map[string]bool{"x": true}
		}
		if err := r.Step(in, TickConfig{Bounds: testBounds()}); err != nil {
			t.Fatal(err)
		}
		if r.Runtimes[0].Context.StateNo == 200 {
			return true
		}
	}
	return false
}

// A KO held by a dialogue gets its slow motion when the dialogue ends and the round is
// decided (item 097).
func TestRoundRunner_AKOHeldByADialogueStillGetsItsSlowMotion(t *testing.T) {
	info := round.DialogueInfo{StartTime: 2, EndTime: 2, SwitchTime: 3, SkipTime: 1000, TextDelay: [2]int{1, 1}}
	timings := round.DefaultTimings
	timings.Dialogue = &info
	timings.Slow = round.Slow{Time: 60, FadeTime: 45, Speed: 0.25}
	r := kfmRunner(t, timings)
	cfg := TickConfig{Bounds: testBounds()}
	fightStart(t, r, nil)
	r.State.Fighters[1].Health, r.Runtimes[1].Context.Health = 0, 0
	r.Runtimes[0].Context.Dialogue = []string{"<p1>ab"}
	r.Runtimes[0].Context.DialogueForce = true
	slowed := false
	for tick := 0; tick < 400 && !slowed && !r.Over; tick++ {
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
		slowed = r.Frames > 1
	}
	if !slowed {
		t.Error("the KO held by the dialogue never had its slow motion")
	}
}

// A round with a fade out of 30 ticks: the runners tell, each tick, the frames since it started, -1
// before; it starts 29 ticks before the round is over (system.go:3385-3438).
func TestRoundRunner_FadeFramesCountsTheFadeOutOfTheRound(t *testing.T) {
	timings := round.Timings{StartWaitTime: 5, CtrlTime: 5, OverWaitTime: 10, OverWinTime: 5, OverTime: 100, FadeOut: 30}
	r := kfmRunner(t, timings)
	cfg := TickConfig{Bounds: testBounds()}
	var first, last int
	started := false
	ko := false
	for tick := 1; tick <= 600 && !r.Over; tick++ {
		if r.Clock.State() == 2 && !ko && tick > 100 {
			r.State.Fighters[match.SideP2].Health, r.Runtimes[1].Context.Health = 0, 0
			ko = true
		}
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
		if !started && r.FadeFrames == 0 {
			started = true
			first = tick
		}
		if !started && r.FadeFrames != -1 {
			t.Fatalf("tick %d: FadeFrames %d before the fade started, want -1", tick, r.FadeFrames)
		}
		last = tick
	}
	if !started {
		t.Fatal("the fade out never started")
	}
	if last-first != 29 {
		t.Errorf("the round ended %d ticks after the fade began, want 29", last-first)
	}
	if r.FadeFrames != 29 {
		t.Errorf("FadeFrames at the end %d, want 29", r.FadeFrames)
	}
}

// A round starts everyone in state 5900, a character that lacks it too: it stays there, empty and
// without control, until the fight starts (v1.0.0, system.go:2536-2554; invisible-vs-link of the
// collection).
func TestRoundRunner_ACharacterWithoutState5900WaitsInIt(t *testing.T) {
	prog := FighterProgram{States: map[int]cns.StateDef{0: standing(0)}}
	starts := [2]match.FighterState{
		{Side: match.SideP1, Health: 1000, Facing: match.FacingRight},
		{Side: match.SideP2, Health: 1000, Facing: match.FacingLeft, Position: match.Position{X: 70}},
	}
	r, err := NewRoundRunner([2]FighterProgram{prog, prog}, starts, 99*60, round.DefaultTimings, 1)
	if err != nil {
		t.Fatal(err)
	}
	cfg := TickConfig{Bounds: testBounds(), HomeSide: 1}
	for tick := 0; tick < 1000 && r.Clock.State() < 2; tick++ {
		ctx := &r.Runtimes[0].Context
		if ctx.StateNo != 5900 || ctx.Ctrl || ctx.StateType != 'S' {
			t.Fatalf("tick %d: state %d, control %v, type %c, want 5900, none, S", tick, ctx.StateNo, ctx.Ctrl, ctx.StateType)
		}
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
	}
	if ctx := &r.Runtimes[0].Context; ctx.StateNo != 0 || !ctx.Ctrl {
		t.Errorf("at the fight: state %d, control %v, want 0 with control", ctx.StateNo, ctx.Ctrl)
	}
}
