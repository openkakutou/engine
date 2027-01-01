package engine

import (
	"slices"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/match"
)

// assertingProgram asserts the command "held" at its first tick, with the buffer time given, and keeps in var(1) what
// the trigger Command reads for it after that.
func assertingProgram(bufferTime string) FighterProgram {
	states := map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{
		ctrlWith("AssertCommand", "Time = 0", map[string]string{"name": `"held"`, "buffer.time": bufferTime, "ignorehitpause": "1"}),
		ctrlWith("VarSet", "1", map[string]string{"var(1)": `command = "held"`, "ignorehitpause": "1"}),
	}}}
	prog := NewFighterProgram(states, []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}}, commandsOf(cmd.Command{Name: "held", Input: "a"}))
	return prog
}

// A command asserted for 3 ticks reads true in the tick of the assertion and the next two, with no key pressed (commands
// step before the turns, the buffer time counts down in that step: input.go:2449-2451, 2863).
func TestTick_AssertCommand_KeepsTheCommandRecognizedForItsBufferTime(t *testing.T) {
	state, progs, rts := projMatch(t, assertingProgram("3"), 900)
	_, all := runProj(t, state, progs, rts, 5)
	var read []int
	for _, res := range all {
		read = append(read, int(res.Fighters[match.SideP1].Context.Vars[1]))
	}
	want := []int{1, 1, 1, 0, 0}
	for i := range want {
		if read[i] != want[i] {
			t.Fatalf("Command = \"held\" read %v over five ticks, want %v", read, want)
		}
	}
	if left := all[0].Fighters[match.SideP1].Context.CommandAsserts; len(left) != 1 {
		t.Errorf("asked for the next step: %v, want one", left)
	}
	if left := all[1].Fighters[match.SideP1].Context.CommandAsserts; len(left) != 0 {
		t.Errorf("still asked for after the step: %v, want none", left)
	}
}

// The default buffer time is 1: the tick of the assertion alone.
func TestTick_AssertCommand_WithoutABufferTime_LastsOneTick(t *testing.T) {
	prog := assertingProgram("")
	delete(prog.States[0].Controllers[0].Parameters, "buffer.time")
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 3)
	var read []int
	for _, res := range all {
		read = append(read, int(res.Fighters[match.SideP1].Context.Vars[1]))
	}
	if want := []int{1, 0, 0}; read[0] != want[0] || read[1] != want[1] || read[2] != want[2] {
		t.Errorf("Command = \"held\" read %v, want %v", read, want)
	}
}

// The buffer time does not count down in a hit pause (hpbuf, input.go:2449): the same assertion lasts as many ticks as
// the pause holds longer.
func TestTick_AssertCommand_DoesNotCountDownInAHitPause(t *testing.T) {
	ticksRecognized := func(hitPause int) int {
		state, progs, rts := projMatch(t, assertingProgram("3"), 900)
		rts[0].HitPause = hitPause
		_, all := runProj(t, state, progs, rts, 8)
		n := 0
		for _, res := range all {
			n += int(res.Fighters[match.SideP1].Context.Vars[1])
		}
		return n
	}
	if free, held := ticksRecognized(0), ticksRecognized(2); held <= free {
		t.Errorf("recognized for %d ticks in a hit pause of 2, %d without: want more", held, free)
	}
}

// A fighter in the states of another reads the commands of that other: the one it asserts there is recognized for its buffer
// time as in its own states, in the command list of the fighter whose states these are (c.cmd[playerNo], char.go:5386-5415).
func TestTick_AssertCommand_InTheStatesOfAnother_KeepsTheCommandRecognizedForItsBufferTime(t *testing.T) {
	owner := assertingProgram("3")
	owner.States[0] = cns.StateDef{Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{
		ctrlWith("TargetState", "Time = 0", map[string]string{"value": "500"}),
	}}
	owner.States[500] = cns.StateDef{Number: 500, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeIdle, Controllers: []cns.Controller{
		ctrlWith("AssertCommand", "Time = 0", map[string]string{"name": `"held"`, "buffer.time": "3", "ignorehitpause": "1"}),
		ctrlWith("VarSet", "1", map[string]string{"var(1)": `command = "held"`, "ignorehitpause": "1"}),
	}}
	state, progs, rts := targetPair(t, nil, nil)
	progs[0] = owner
	_, all := runProj(t, state, progs, rts, 7)
	var read []int
	for _, res := range all {
		read = append(read, int(res.Fighters[match.SideP2].Context.Vars[1]))
	}
	if !slices.Equal(read, []int{1, 1, 1, 0, 0, 0, 0}) {
		t.Errorf("P2 in the states of P1 read Command = \"held\" %v over seven ticks, want it true for the three ticks from the one P2 enters in (it acts after P1)", read)
	}
}
