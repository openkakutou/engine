package round

import "testing"

// plainTimings are the code's own defaults without the announcements' hold
// (fightscreen.go:3301-3310).
var plainTimings = Timings{StartWaitTime: 30, CtrlTime: 30, OverWaitTime: 45, OverWinTime: 45, OverTime: 210}

// stepUntil steps c with intro and decided until it returns want, and
// reports the steps taken (-1 after limit).
func stepUntil(c *Clock, intro, decided bool, want Event, limit int) int {
	for i := 1; i <= limit; i++ {
		if c.Step(intro, decided, true) == want {
			return i
		}
	}
	return -1
}

// system.go:1908-1923, 2528, 3332-3352: RoundState 0 for start.waittime
// ticks, 1 for ctrl.time more, then the fight starts.
func TestClock_IntroThenFight(t *testing.T) {
	c := NewClock(plainTimings)
	if c.State() != 0 {
		t.Fatalf("start state = %d, want 0", c.State())
	}
	for i := 0; i < 29; i++ {
		c.Step(false, false, true)
	}
	if c.State() != 0 {
		t.Errorf("after 29 ticks state = %d, want 0", c.State())
	}
	c.Step(false, false, true)
	if c.State() != 1 {
		t.Errorf("after 30 ticks state = %d, want 1", c.State())
	}
	if n := stepUntil(c, false, false, EventFightStart, 100); n != 31 {
		t.Errorf("fight starts %d ticks into RoundState 1, want 31", n)
	}
	if c.State() != 2 {
		t.Errorf("state = %d, want 2", c.State())
	}
	if e := c.Step(false, false, true); e != EventNone || c.State() != 2 {
		t.Errorf("an undecided fight stays at 2, got %v %d", e, c.State())
	}
}

func TestClock_AnIntroAssertHoldsRoundState1(t *testing.T) {
	c := NewClock(plainTimings)
	for i := 0; i < 200; i++ {
		if c.Step(true, false, true) == EventFightStart {
			t.Fatal("the fight started while a fighter asserts intro")
		}
	}
	if c.State() != 1 {
		t.Errorf("state = %d, want 1", c.State())
	}
	if n := stepUntil(c, false, false, EventFightStart, 100); n != 31 {
		t.Errorf("fight starts %d ticks after the intro ends, want 31 (ctrl.time + 1)", n)
	}
}

// Decided: RoundState 3 for over.waittime, then 4; the poses come
// over.wintime into 4, and the round ends over.time after RoundState 4 began
// (roundOver is intro < -(over.waittime + over.time), system.go:1977-1979;
// the recorded two-round match of item 095: 301 ticks from the first tick of
// RoundState 4 to the first of the next round for an over.time of 300).
func TestClock_KOThenPosesThenRoundOver(t *testing.T) {
	c := NewClock(plainTimings)
	stepUntil(c, false, false, EventFightStart, 100)
	c.Step(false, true, true)
	if c.State() != 3 {
		t.Fatalf("decided state = %d, want 3", c.State())
	}
	// 45 ticks of RoundState 3, then over.wintime (45) counted from the first
	// tick of RoundState 4: the poses come 90 ticks after the decision, 89
	// after its first tick.
	n := stepUntil(c, false, true, EventPoses, 500)
	if n != 89 {
		t.Errorf("poses %d ticks after the first decided one, want 89", n)
	}
	if c.State() != 4 {
		t.Errorf("state at the poses = %d, want 4", c.State())
	}
	// intro goes below -(45 + 210) at the 256th decided tick, 166 after the poses,
	// which came on the 90th (the decision's step, then 89).
	if n := stepUntil(c, false, true, EventRoundOver, 1000); n != 166 {
		t.Errorf("round over %d ticks after the poses, want 166 (over.waittime + over.time after the decision)", n)
	}
}

// system.go:3441-3466: RoundState 4 waits for every fighter at rest.
func TestClock_RoundState4WaitsForSettledFighters(t *testing.T) {
	c := NewClock(plainTimings)
	stepUntil(c, false, false, EventFightStart, 100)
	for i := 0; i < 300; i++ {
		c.Step(false, true, false)
	}
	if c.State() != 3 {
		t.Fatalf("state = %d, want 3 while a fighter is not settled", c.State())
	}
	c.Step(false, true, true)
	if c.State() != 4 {
		t.Errorf("state = %d, want 4 once settled", c.State())
	}
}

// char.go:9526-9540: the inputs wait from over.waittime after the decision
// until the poses, so a fighter still attacking settles.
func TestClock_InputWaitFromOverWaitTimeToThePoses(t *testing.T) {
	c := NewClock(plainTimings)
	stepUntil(c, false, false, EventFightStart, 100)
	if c.InputWait() {
		t.Fatal("inputs wait during the fight")
	}
	for i := 0; i < 44; i++ {
		c.Step(false, true, false)
	}
	if c.InputWait() {
		t.Errorf("inputs wait %d ticks into RoundState 3, want not before over.waittime", 44)
	}
	c.Step(false, true, false)
	if !c.InputWait() {
		t.Error("inputs do not wait at over.waittime")
	}
	stepUntil(c, false, true, EventPoses, 500)
	// winposetime is 0 on the tick of the poses and inputWait holds while it is
	// not below 0 (char.go:9536): the winner enters its pose with its inputs still
	// ignored, and reads them again from the next tick.
	if !c.InputWait() {
		t.Error("inputs read on the tick of the poses, want them still ignored")
	}
	c.Step(false, true, true)
	if c.InputWait() {
		t.Error("inputs still wait the tick after the poses")
	}
}

func TestClock_IntroCountsDownToTheFightThenBelowZero(t *testing.T) {
	c := NewClock(Timings{StartWaitTime: 2, CtrlTime: 3, OverWaitTime: 5, OverWinTime: 5, OverTime: 5})
	if c.Intro() != 6 {
		t.Fatalf("start intro = %d, want start.waittime+ctrl.time+1 = 6", c.Intro())
	}
	for range 6 {
		c.Step(false, false, true)
	}
	if c.Intro() != 0 {
		t.Fatalf("fight intro = %d, want 0", c.Intro())
	}
	c.Step(false, true, true)
	if c.Intro() != -1 {
		t.Errorf("decided intro = %d, want -1", c.Intro())
	}
}

// Hold turns the last tick back: a round that would end this tick ends the
// tick after, however many times it is held (system.go:3545-3547).
func TestClock_HoldAtTheRoundEnd_DelaysTheEndByOneTickEachTime(t *testing.T) {
	c := NewClock(plainTimings)
	stepUntil(c, false, false, EventFightStart, 100)
	end := stepUntil(c, false, true, EventRoundOver, 1000)
	if end < 0 {
		t.Fatal("the round never ended")
	}
	c = NewClock(plainTimings)
	stepUntil(c, false, false, EventFightStart, 100)
	ticks := 0
	held := 0
	for ticks < 1000 {
		ticks++
		if c.Step(false, true, true) != EventRoundOver {
			continue
		}
		if held == 3 {
			break
		}
		c.Hold()
		held++
	}
	if ticks != end+3 {
		t.Errorf("the round ended after %d ticks held 3 times, want %d (%d unheld plus 3)", ticks, end+3, end)
	}
}

// The nightly's data/fight.def, lines 2961-3087.
func TestDefaultTimings_AreTheNightlyFightDef(t *testing.T) {
	want := Timings{StartWaitTime: 30, CtrlTime: 50, OverWaitTime: 45, OverWinTime: 45, OverTime: 300, CallTime: 60}
	if DefaultTimings != want {
		t.Errorf("DefaultTimings = %+v, want %+v", DefaultTimings, want)
	}
}

// FightScreenRound.act (fightscreen.go:3563-3640) freezes the intro for
// callfight.time ticks once it reaches ctrl.time: with the nightly's values the
// kfm mirror's recorded trace has RoundState 1 from tick 30 and the fight at
// tick 208 (the intro asserted until tick 97, then 60 ticks held).
func TestClock_CallTimeHoldsTheIntroAtCtrlTime(t *testing.T) {
	c := NewClock(DefaultTimings)
	tick := 0
	for c.State() != 2 {
		tick++
		if tick > 500 {
			t.Fatal("the fight never started")
		}
		c.Step(tick <= 97, false, true)
	}
	if tick != 208 {
		t.Errorf("fight starts at tick %d, want 208", tick)
	}
	if c.State() != 2 {
		t.Errorf("state = %d, want 2", c.State())
	}
}

func TestClock_NoCallTimeNoHold(t *testing.T) {
	c := NewClock(plainTimings)
	if n := stepUntil(c, false, false, EventFightStart, 200); n != 61 {
		t.Errorf("fight starts after %d ticks, want 61 (start.waittime + ctrl.time + 1)", n)
	}
}

// system.go:3444, 3541-3543: past over.forcewintime (900, "Hardcoded in
// Mugen") a fighter that never comes to rest no longer holds the round.
func TestClock_AFighterNeverSettled_IsForcedToThePosesAfter900Ticks(t *testing.T) {
	c := NewClock(DefaultTimings)
	for c.State() != 2 {
		c.Step(false, false, false)
	}
	ticks := 0
	for c.Step(false, true, false) != EventPoses {
		if ticks++; ticks > 2000 {
			t.Fatal("no poses 2000 ticks after the decision")
		}
	}
	if ticks != 900+DefaultTimings.OverWinTime-1 {
		t.Errorf("poses after %d more ticks, want %d", ticks, 900+DefaultTimings.OverWinTime-1)
	}
}

// system.go:3470-3477: the first tick of RoundState 4, and only it, takes
// control from the fighters, once the wait for them at rest is over.
func TestClock_TakesControlOnTheFirstTickOfRoundState4Only(t *testing.T) {
	c := NewClock(plainTimings)
	stepUntil(c, false, false, EventFightStart, 100)
	for i := range 300 {
		c.Step(false, true, false)
		if c.TakesControl() {
			t.Fatalf("control taken after %d decided ticks while a fighter is not settled", i+1)
		}
	}
	c.Step(false, true, true)
	if !c.TakesControl() || c.State() != 4 {
		t.Fatalf("first settled tick: takes control %v, state %d, want true and 4", c.TakesControl(), c.State())
	}
	for i := range 100 {
		c.Step(false, true, true)
		if c.TakesControl() {
			t.Fatalf("control taken again %d ticks later", i+1)
		}
	}
}

// system.go:3346-3371: with ctrl.time 1 the intros end and the fight starts on
// the same tick; the clock says both.
func TestClock_WithCtrlTime1TheIntroEndsAndTheFightStartsOnTheSameTick(t *testing.T) {
	c := NewClock(Timings{StartWaitTime: 5, CtrlTime: 1, OverWaitTime: 45, OverWinTime: 45, OverTime: 210})
	if n := stepUntil(c, false, false, EventIntroEndAndFightStart, 100); n != 7 {
		t.Errorf("both events come on tick %d, want 7 (start.waittime 5 + ctrl.time 1 + 1)", n)
	}
}

// system.go:1887-1889: once the round is decided the fighters alive cannot lose
// life from over.hittime ticks after the decision (10 when the fight.def gives
// none) to over.waittime: sys.intro from -10 to -45.
func TestClock_NoDamage_FromOverHitTimeToOverWaitTime(t *testing.T) {
	c := NewClock(plainTimings)
	stepUntil(c, false, false, EventFightStart, 100)
	if c.NoDamage() {
		t.Fatal("the fight itself is no time without damage")
	}
	var window []int
	for i := 1; i <= 60; i++ {
		c.Step(false, true, true)
		if c.NoDamage() {
			window = append(window, -c.Intro())
		}
	}
	if len(window) != 36 || window[0] != 10 || window[len(window)-1] != 45 {
		t.Errorf("no damage while sys.intro is %v, want -10 to -45", window)
	}
}

func TestClock_NoDamage_FollowsAWrittenOverHitTime(t *testing.T) {
	timings := plainTimings
	timings.OverHitTime = 20
	c := NewClock(timings)
	stepUntil(c, false, false, EventFightStart, 100)
	for range 19 {
		c.Step(false, true, true)
	}
	if c.NoDamage() {
		t.Error("at sys.intro -19 the fighters can still be hurt with over.hittime 20")
	}
	c.Step(false, true, true)
	if !c.NoDamage() {
		t.Error("at sys.intro -20 the fighters can no longer be hurt with over.hittime 20")
	}
}

// over.forcewintime is the lifebar's own value (fightscreen.go:3445-3448,
// system.go:2526): a fighter that never comes to rest holds the round for that
// long, not for 900 ticks.
func TestClock_AFighterNeverSettled_IsForcedToThePosesAfterTheWrittenForceWinTime(t *testing.T) {
	for _, forceWinTime := range []int{1, 100, 1200} {
		timings := DefaultTimings
		timings.OverForceWinTime = forceWinTime
		c := NewClock(timings)
		for c.State() != 2 {
			c.Step(false, false, false)
		}
		ticks := 0
		for c.Step(false, true, false) != EventPoses {
			if ticks++; ticks > 3000 {
				t.Fatalf("over.forcewintime %d: no poses 3000 ticks after the decision", forceWinTime)
			}
		}
		// The wait for the fighters starts over.waittime ticks after the decision,
		// so a force time under it forces nothing: the poses come on their own time.
		if want := max(forceWinTime, timings.OverWaitTime) + timings.OverWinTime - 1; ticks != want {
			t.Errorf("over.forcewintime %d: poses after %d more ticks, want %d", forceWinTime, ticks, want)
		}
	}
}

// A dialogue that holds the clock where RoundState 4 begins takes the control once
// (the tick the clock reaches it), not on every tick it holds: stepRoundState
// does not run while it is active (fightscreen.go:3615).
func TestClock_TakesControlOnceWhateverTheDialogueHolds(t *testing.T) {
	c := NewClock(DefaultTimings)
	c.intro = -DefaultTimings.OverWaitTime - 1
	if !c.TakesControl() {
		t.Fatal("the first tick of RoundState 4 does not take the control")
	}
	c.HoldForDialogue(true)
	c.Step(false, true, true)
	if c.TakesControl() {
		t.Error("a held tick takes the control again")
	}
}

// fadeTimings: over.waittime 10, over.wintime 5, over.time 100, a fade out of 30 ticks.
var fadeTimings = Timings{StartWaitTime: 2, CtrlTime: 3, OverWaitTime: 10, OverWinTime: 5, OverTime: 100, FadeOut: 30}

// toDecided steps a clock to the fight and decides it, returning the clock.
func toDecided(t *testing.T, tm Timings) *Clock {
	t.Helper()
	c := NewClock(tm)
	for i := 0; i < 200 && c.State() != 2; i++ {
		c.Step(false, false, true)
	}
	if c.State() != 2 {
		t.Fatal("the fight never started")
	}
	return c
}

// The fade out starts when intro == -over.waittime - 2 - overTime + fadeOut, overTime being the larger of
// over.time and the fade (system.go:3385-3438, fightscreen.go:3558-3560): 10 + 2 + 100 - 30 = 82
// ticks after the decision, the round over 29 ticks later; FadeFrames counts the frames since it started.
func TestClock_TheFadeOutStartsBeforeTheRoundEnds(t *testing.T) {
	c := toDecided(t, fadeTimings)
	if c.FadeFrames() != -1 {
		t.Fatalf("FadeFrames before the decision = %d, want -1", c.FadeFrames())
	}
	started, over := 0, 0
	for step := 1; step <= 300 && over == 0; step++ {
		ev := c.Step(false, true, true)
		if started == 0 && c.FadeFrames() == 0 {
			started = step
			if c.Intro() != -82 {
				t.Errorf("the fade starts at intro %d, want -82", c.Intro())
			}
		}
		if ev == EventRoundOver {
			over = step
		}
	}
	if started == 0 || over == 0 {
		t.Fatalf("fade started at %d, round over at %d", started, over)
	}
	if got := c.FadeFrames(); got != over-started {
		t.Errorf("FadeFrames at the end = %d, want %d", got, over-started)
	}
	if over-started != 29 {
		t.Errorf("the round ends %d ticks after the fade starts, want 29", over-started)
	}
}

// roundnotover holds the clock at the fade's start until it is let go (system.go:3441-3446, 3544-3547).
func TestClock_RoundNotOverHoldsTheFadeOut(t *testing.T) {
	c := toDecided(t, fadeTimings)
	c.SetPoseSkip(false, false, true)
	for step := 1; step <= 300; step++ {
		if ev := c.Step(false, true, true); ev == EventRoundOver {
			t.Fatal("the round ended while roundnotover was asserted")
		}
	}
	if c.FadeFrames() != -1 || c.Intro() != -81 {
		t.Errorf("held: FadeFrames %d intro %d, want -1 and -81 (held a tick back from the fade start -82)", c.FadeFrames(), c.Intro())
	}
	c.SetPoseSkip(false, false, false)
	for step := 1; step <= 100; step++ {
		if c.Step(false, true, true) == EventRoundOver {
			return
		}
	}
	t.Error("the round never ended once roundnotover was let go")
}

// A button pressed after the win poses began skips the rest of them: the clock jumps to the fade's start
// at once, and roundnotskip forbids it (system.go:3412-3425).
func TestClock_AButtonAfterThePosesSkipsToTheFadeOut(t *testing.T) {
	for _, notSkip := range []bool{false, true} {
		c := toDecided(t, fadeTimings)
		c.SetPoseSkip(true, notSkip, false)
		poses, skippedAt := 0, 0
		for step := 1; step <= 60; step++ {
			if c.Step(false, true, true) == EventPoses {
				poses = step
			}
			if poses > 0 && skippedAt == 0 && c.Intro() <= -82 {
				skippedAt = step
			}
		}
		if poses == 0 {
			t.Fatal("no poses")
		}
		if notSkip {
			if skippedAt == 0 && c.FadeFrames() >= 0 && c.Intro() > -82 {
				continue
			}
			if skippedAt != 0 && skippedAt <= poses+3 {
				t.Errorf("roundnotskip: the clock still jumped (step %d, poses at %d)", skippedAt, poses)
			}
			continue
		}
		// The step after the poses takes winposetime to -1, the next one reads it below 0 (system.go:3411,
		// 3481): the real program, a button held, has its poses at tick 375 and sys.intro at the fade's start
		// at tick 377.
		if skippedAt != poses+2 {
			t.Errorf("a button after the poses: the clock reached the fade at step %d, poses at %d, want %d", skippedAt, poses, poses+2)
		}
	}
}

// stepsToRoundOver decides a round and gives the steps until it is over, with a button pressed on the
// steps from pressFrom on (0 for none).
func stepsToRoundOver(t *testing.T, tm Timings, pressFrom int, roundNotOver bool) int {
	t.Helper()
	c := toDecided(t, tm)
	for step := 1; step <= 500; step++ {
		c.SetPoseSkip(pressFrom > 0 && step >= pressFrom, false, roundNotOver)
		if c.Step(false, true, true) == EventRoundOver {
			if c.FadeFrames() != -1 {
				t.Errorf("FadeFrames %d with no fade out, want -1", c.FadeFrames())
			}
			return step
		}
	}
	t.Fatal("the round never ended")
	return 0
}

// With a fade out of 0 roundnotover has no effect: the round is over (system.go:1977, 4444) one tick before
// fadeoutStart, the only place where the clock turns back (3388, 3545).
func TestClock_RoundNotOverDoesNotHoldARoundWithoutAFadeOut(t *testing.T) {
	timings := fadeTimings
	timings.FadeOut = 0
	free := stepsToRoundOver(t, timings, 0, false)
	if held := stepsToRoundOver(t, timings, 0, true); held != free {
		t.Errorf("with roundnotover the round ends %d ticks after the decision, want %d as without it", held, free)
	}
}

// The poses' skip does not depend on the fade out (system.go:3421-3424): with none, a button in the poses
// ends the round at once.
func TestClock_AButtonInThePosesEndsARoundWithoutAFadeOut(t *testing.T) {
	timings := fadeTimings
	timings.FadeOut = 0
	if over := stepsToRoundOver(t, timings, 40, false); over != 40 {
		t.Errorf("a button at tick 40 after the decision ends the round at tick %d, want 40", over)
	}
}

// The clock turns back on the step of the poses too, when the fade out would start on it (system.go:3545 comes
// after the poses, 3518).
func TestClock_RoundNotOverHoldsAFadeOutDueOnTheStepOfThePoses(t *testing.T) {
	c := toDecided(t, Timings{StartWaitTime: 2, CtrlTime: 3, OverWaitTime: 5, OverWinTime: 3, OverTime: 5, FadeOut: 4})
	c.SetPoseSkip(false, false, true)
	for step := 1; step <= 100; step++ {
		if c.Step(false, true, true) == EventRoundOver {
			t.Fatalf("the round ended at step %d while roundnotover was asserted", step)
		}
	}
}

// fightscreen.go:3534-3536, 3630-3635: a fighter asserting skipRoundDisplay has no round call to wait for, and one
// asserting skipFightDisplay, once the round call is over, cuts the ticks left of ctrl.time: the fight starts at the next
// tick. With start.waittime 30, ctrl.time 50 and a call of 60, the clock reaches ctrl.time at the 31st step.
func TestClock_SkippedCallsStartTheFightSooner(t *testing.T) {
	timings := Timings{StartWaitTime: 30, CtrlTime: 50, CallTime: 60, OverWaitTime: 45, OverWinTime: 45, OverTime: 210}
	for _, c := range []struct {
		name                 string
		skipRound, skipFight bool
		want                 int
	}{
		{"no call skipped", false, false, 141},
		{"the round call alone", true, false, 141},
		{"the fight call alone", false, true, 92},
		{"both", true, true, 32},
	} {
		clock := NewClock(timings)
		clock.SkipCalls(c.skipRound, c.skipFight)
		if n := stepUntil(clock, false, false, EventFightStart, 200); n != c.want {
			t.Errorf("%s: the fight starts at step %d, want %d", c.name, n, c.want)
		}
	}
}

// The skip comes once the intro has reached ctrl.time: an intro that a fighter holds goes on.
func TestClock_SkippedCallsWaitForTheIntrosOfTheFighters(t *testing.T) {
	clock := NewClock(Timings{StartWaitTime: 30, CtrlTime: 50, CallTime: 60, OverWaitTime: 45, OverWinTime: 45, OverTime: 210})
	clock.SkipCalls(true, true)
	for range 100 {
		if clock.Step(true, false, true) == EventFightStart {
			t.Fatal("the fight started while a fighter asserts intro")
		}
	}
	if n := stepUntil(clock, false, false, EventFightStart, 5); n != 2 {
		t.Errorf("the fight starts %d steps after the intros, want 2: one to reach ctrl.time, one to skip", n)
	}
}
