package engine

import (
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/match"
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

// A helper with keyctrl has a command list of its own, so it asks the
// computer's keys again after its player (commandUpdate, char.go:13960-13969,
// where a helper whose list is not its root's calls InputUpdate with its
// player's controller, input.go:2786-2790): ten more draws from the match's
// seed in the tick, from the tick after it was made (a new helper has no
// command update yet). Recorded in Konoha against Kung Fu Man, whose helper
// "AI" (keyctrl 1) draws ten more numbers each tick from tick 293.
func TestTick_JamAI_AKeyctrlHelperDrawsItsOwnKeys(t *testing.T) {
	drawsInSecondTick := func(helper map[string]string) int {
		state, progs, rts := projMatch(t, spawnerProgram(helper), 900)
		rts[0].Context.AILevel = 8
		rts[0].JamAI = true
		cfg := TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60, Round: &RoundProgress{State: 2}}
		first, err := Tick(*state, progs, rts, [2]input.TickInput{}, cfg)
		if err != nil {
			t.Fatal(err)
		}
		cfg.Tick = 2
		second, err := Tick(first.State, progs, first.Fighters, [2]input.TickInput{}, cfg)
		if err != nil {
			t.Fatal(err)
		}
		return drawsOf(first.State.RandSeed, second.State.RandSeed)
	}
	without, with := drawsInSecondTick(nil), drawsInSecondTick(map[string]string{"keyctrl": "1"})
	// Ten draws when every counter ran out, nine when the direction's is
	// still running.
	if extra := with - without; extra < 9 {
		t.Errorf("a keyctrl helper drew %d more numbers than one without keyctrl, want at least 9", extra)
	}
}

// A keyctrl helper played by the computer guards with the keys its commands were updated with, the ShiftInput pairs applied
// (helper.go reads the keys once, char.go:11738-11839): with left, its back, moved to up, it does not guard on a tick the
// computer held left. Over several ticks, for the first ticks that hold left.
func TestTick_JamAI_AKeyctrlHelperGuardsWithTheShiftedKeys(t *testing.T) {
	prog := spawnerProgram(map[string]string{"keyctrl": "1"})
	st := prog.States[1000]
	st.Ctrl = true
	st.Controllers = []cns.Controller{ctrlWith("ShiftInput", "1", map[string]string{"input": "L", "output": "U"})}
	prog.States[1000] = st
	state, progs, rts := projMatch(t, prog, 900)
	rts[0].Context.AILevel = 8
	rts[0].JamAI = true
	s := *state
	heldLeft := 0
	for tick := 1; tick <= 400; tick++ {
		res, err := Tick(s, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60, Round: &RoundProgress{State: 2}})
		if err != nil {
			t.Fatal(err)
		}
		s, rts = res.State, res.Fighters
		if len(res.Helpers[match.SideP1]) == 0 || tick < 3 {
			continue
		}
		h := &res.Helpers[match.SideP1][0]
		if !h.keys.Left || h.Context.Facing != match.FacingRight {
			continue
		}
		heldLeft++
		if h.Context.Guarding {
			t.Fatalf("tick %d: the helper guards, its back shifted to up, on a tick the computer held left", tick)
		}
	}
	if heldLeft == 0 {
		t.Fatal("the computer never held left in 400 ticks: the test proves nothing")
	}
}
