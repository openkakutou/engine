package round

import (
	"slices"
	"testing"
)

// introState and outroState, v1.0.0, system.go:1839-1893: each step of the round, in order, with the intro it starts at.
func TestClock_NamesTheStepsBeforeAndAfterTheFight(t *testing.T) {
	c := NewClock(Timings{StartWaitTime: 3, CtrlTime: 4, OverWaitTime: 15, OverWinTime: 6, OverTime: 20, CallTime: 2})
	type step struct{ intro, introState, outroState int }
	var steps []step
	note := func() {
		now := step{c.Intro(), c.IntroState(), c.OutroState()}
		if len(steps) == 0 || steps[len(steps)-1].introState != now.introState || steps[len(steps)-1].outroState != now.outroState {
			steps = append(steps, now)
		}
	}
	note()
	for range 100 {
		c.Step(false, c.Intro() <= 0, true)
		note()
	}
	want := []step{
		{8, IntroBefore, OutroNone}, {5, IntroOfPlayers, OutroNone}, {4, IntroRoundCall, OutroNone}, {3, IntroFightCall, OutroNone},
		{0, IntroNone, OutroNone}, {-1, IntroNone, OutroDoubleKO}, {-11, IntroNone, OutroDecided}, {-15, IntroNone, OutroNoControl},
		{-21, IntroNone, OutroPoses}, {-36, IntroNone, OutroOver},
	}
	if !slices.Equal(steps, want) {
		t.Errorf("steps\n%v, want\n%v", steps, want)
	}
}

func TestClock_ADialogueIsStillTheIntroOfThePlayers(t *testing.T) {
	c := NewClock(Timings{CtrlTime: 2})
	for c.Intro() > 2 {
		c.Step(false, false, true)
	}
	c.HoldForDialogue(true)
	if got := c.IntroState(); got != IntroOfPlayers {
		t.Errorf("IntroState during a dialogue = %d, want %d", got, IntroOfPlayers)
	}
}
