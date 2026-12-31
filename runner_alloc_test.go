package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// stepAllocs is what one Step of a runner asks of the allocator once its first ticks
// have gone by. The TickConfig a runner builds points to its round progress and a camera
// function: a tick that keeps one of them in memory outliving the tick puts them on the heap.
func stepAllocs(t *testing.T, step func() error) float64 {
	t.Helper()
	for i := 0; i < 200; i++ {
		if err := step(); err != nil {
			t.Fatalf("warm-up tick %d: %v", i, err)
		}
	}
	return testing.AllocsPerRun(100, func() {
		if err := step(); err != nil {
			t.Fatal(err)
		}
	})
}

// roundStepAllocsLimit and teamStepAllocsLimit are what a Step asked for before a tick kept
// its TickConfig in memory that outlives it (commit 6bc465c).
const (
	roundStepAllocsLimit = 3
	teamStepAllocsLimit  = 8
)

func TestRoundRunnerStep_WarmTick_AllocatesNoMoreThanItDidBeforeTheTickKeptItsConfig(t *testing.T) {
	prog := loadReferenceProgram(t, kfmCnsDef)
	starts := [2]match.FighterState{
		{Side: match.SideP1, Position: match.Position{X: -20}, Facing: match.FacingRight, Health: 1000},
		{Side: match.SideP2, Position: match.Position{X: 20}, Facing: match.FacingLeft, Health: 1000},
	}
	r, err := NewRoundRunner([2]FighterProgram{prog, prog}, starts, 99*60, round.DefaultTimings, 7)
	if err != nil {
		t.Fatal(err)
	}
	// A host follows the fighters with a camera of its own, a function that keeps what it reads (differential/run.go).
	var seen [match.MaxPlayers]CameraTarget
	cfg := TickConfig{Bounds: testBounds(), ComboWindow: 60, FollowCamera: func(targets [match.MaxPlayers]CameraTarget) [2]float64 {
		seen = targets
		return [2]float64{-160, 160}
	}}
	allocs := stepAllocs(t, func() error { return r.Step([2]input.TickInput{}, cfg) })
	_ = seen
	if allocs > roundStepAllocsLimit {
		t.Errorf("RoundRunner.Step allocated %v times per call, want at most %d", allocs, roundStepAllocsLimit)
	}
}

func TestTeamRunnerStep_WarmTick_AllocatesNoMoreThanItDidBeforeTheTickKeptItsConfig(t *testing.T) {
	r := kickTeamRunner(t, 99*60)
	cfg := TickConfig{Bounds: testBounds(), ComboWindow: 60}
	allocs := stepAllocs(t, func() error { return r.Step([match.MaxPlayers]input.TickInput{}, cfg) })
	if allocs > teamStepAllocsLimit {
		t.Errorf("TeamRunner.Step allocated %v times per call, want at most %d", allocs, teamStepAllocsLimit)
	}
}
