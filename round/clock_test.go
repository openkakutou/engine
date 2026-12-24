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
