package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// shiftingProgram shifts the button a to b when the trigger says, and keeps in var(1) what Command reads for "pressed-b".
func shiftingProgram(trigger string) FighterProgram {
	states := map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{
		ctrlWith("ShiftInput", trigger, map[string]string{"input": "a", "output": "b", "ignorehitpause": "1"}),
		ctrlWith("VarSet", "1", map[string]string{"var(1)": `command = "pressed-b"`, "ignorehitpause": "1"}),
	}}}
	return NewFighterProgram(states, []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}}, commandsOf(cmd.Command{Name: "pressed-b", Input: "/b"}))
}

// readsWhilePressingA plays ticks of P1 holding a and lists what Command reads for the command of b after each.
func readsWhilePressingA(t *testing.T, prog FighterProgram, hitPause, ticks int) []int {
	t.Helper()
	state, progs, rts := projMatch(t, prog, 900)
	rts[0].HitPause = hitPause
	s := *state
	var read []int
	for tick := 1; tick <= ticks; tick++ {
		res, err := Tick(s, progs, rts, [2]input.TickInput{pressing("a"), {}}, TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		s, rts = res.State, res.Fighters
		read = append(read, int(rts[match.SideP1].Context.Vars[1]))
	}
	return read
}

// The pairs a ShiftInput writes move the keys at the next command step and are forgotten at the start of the tick after
// it, a tick out of a pause (char.go:11837-11838: the shift is read by the command update, which comes
// before actionPrepare): a shift written once moves the keys of one tick only.
func TestTick_ShiftInput_MovesTheKeysOfTheNextTickOnly(t *testing.T) {
	got := readsWhilePressingA(t, shiftingProgram("Time = 0"), 0, 4)
	want := []int{0, 1, 0, 0}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Command reads %v over four ticks, want %v", got, want)
		}
	}
}

// A shift asked for every tick moves every tick's keys but the first.
func TestTick_ShiftInput_AskedEveryTick_MovesEveryTickAfterTheFirst(t *testing.T) {
	got := readsWhilePressingA(t, shiftingProgram("1"), 0, 3)
	if want := []int{0, 1, 1}; got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("Command reads %v, want %v", got, want)
	}
}

// shiftAfterTicks plays ticks of P1 with a shift written at the first and lists whether its pairs are still there after each.
func shiftAfterTicks(t *testing.T, ticks int, hold func(state *match.MatchState, rts *[2]FighterRuntime)) []bool {
	t.Helper()
	state, progs, rts := projMatch(t, shiftingProgram("GameTime = 0"), 900)
	hold(state, &rts)
	s := *state
	var left []bool
	for tick := 1; tick <= ticks; tick++ {
		res, err := Tick(s, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		s, rts = res.State, res.Fighters
		left = append(left, len(rts[match.SideP1].Context.InputShift) > 0)
	}
	return left
}

// A hit pause forgets them as any tick does (the reset of actionPrepare is outside its test of the hit pause, v1.0.0,
// char.go:11837-11838): written at the first tick, they are used by the second and gone after it.
func TestTick_ShiftInput_IsForgottenInAHitPauseToo(t *testing.T) {
	got := shiftAfterTicks(t, 3, func(_ *match.MatchState, rts *[2]FighterRuntime) { rts[0].HitPause = 5 })
	if want := []bool{true, false, false}; got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("pairs left after each tick %v, want %v", got, want)
	}
}

// A pause the fighter is held by keeps them for as long as it lasts.
func TestTick_ShiftInput_IsKeptWhileAPauseHoldsTheFighter(t *testing.T) {
	got := shiftAfterTicks(t, 4, func(state *match.MatchState, _ *[2]FighterRuntime) {})
	if want := []bool{true, false, false, false}; got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("pairs left after each tick %v, want %v to start with", got, want)
	}
	state, progs, rts := projMatch(t, shiftingProgram("GameTime = 0"), 900)
	s := *state
	for tick := 1; tick <= 3; tick++ {
		if tick == 2 {
			s.SuperTime = 5 // P1 has no move time in the pause: it is held
		}
		res, err := Tick(s, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		s, rts = res.State, res.Fighters
	}
	if len(rts[match.SideP1].Context.InputShift) == 0 {
		t.Error("the pairs were forgotten in the pause that holds the fighter")
	}
}
