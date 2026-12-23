package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/input"
)

// drawsOf is how many Random steps take seed a to seed b.
func drawsOf(a, b int32) int {
	const imax = int32(^uint32(0) >> 1)
	n := 0
	for a != b && n < 500 {
		w := a / 127773
		a = (a-w*127773)*16807 - w*2836
		if a <= 0 {
			a += imax
		}
		n++
	}
	return n
}

// A computer whose runtime asks for Ikemen GO's button jamming draws its keys
// from the match's seed in the fight, after its cheated command (commandUpdate,
// char.go:13935-14003, input.go:2787-2790): at AI level 8 at least ten more draws
// in a tick (the direction, eight buttons and start, each when its counter ran
// out), and none outside the fight.
func TestTick_JamAI_DrawsTheButtonsOfTheComputerFromTheMatchSeed(t *testing.T) {
	prog := loadReferenceProgram(t, kfmCnsDef)
	tickOnce := func(jam bool, roundState int) int {
		m := newE2EMatch(t, prog)
		m.runtimes[0].Context.AILevel = 8
		m.runtimes[0].JamAI = jam
		start := m.state.RandSeed
		res, err := Tick(m.state, m.programs, m.runtimes, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60, Round: &RoundProgress{State: roundState}})
		if err != nil {
			t.Fatal(err)
		}
		return drawsOf(start, res.State.RandSeed)
	}
	plain, jammed := tickOnce(false, 2), tickOnce(true, 2)
	if jammed-plain < 10 {
		t.Errorf("the jam drew %d more numbers than without, want at least 10", jammed-plain)
	}
	if outside := tickOnce(true, 3) - tickOnce(false, 3); outside != 0 {
		t.Errorf("the jam drew %d numbers outside the fight, want 0", outside)
	}
}
