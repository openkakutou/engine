package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// Seed 117415 gives the draws 1973393905 then 1093917067 (the generator of
// common.go:20-27 worked out apart from the engine). RandF32(0, 8/2+32) of the
// first is 34.0005 (above 32: a command is cheated); Rand(0, n-1) of the
// second is 0 for 1 name, 1 for 3 names, 2 for 5 names. The seed after both is
// 1093917067. Seed 12345 gives 207482415, RandF32 3.57: no command, one draw.
const cheatSeed, cheatSeedAfterTwo = 117415, 1093917067

func cheatFixture(level float64, roundState int, seed int32, names ...string) (*FighterRuntime, *match.TeamState, FighterProgram) {
	var f cmd.CommandFile
	for _, n := range names {
		f.Commands = append(f.Commands, cmd.Command{Name: n, Input: "a"})
	}
	prog := FighterProgram{Commands: f}
	rt := &FighterRuntime{}
	rt.Context.AILevel, rt.Context.RoundState = level, roundState
	return rt, &match.TeamState{RandSeed: seed}, prog
}

func TestDrawCheatCommand_TakesTwoDrawsAndNamesTheCommandOfThatIndex(t *testing.T) {
	rt, st, prog := cheatFixture(8, 2, cheatSeed, "n0", "n1", "n2", "n3", "n4")
	drawCheatCommand(st, &prog, rt)
	if rt.Context.CheatCommand != "n2" || st.RandSeed != cheatSeedAfterTwo {
		t.Errorf("cheated %q, seed %d; want n2 (index 2 of 5), %d", rt.Context.CheatCommand, st.RandSeed, cheatSeedAfterTwo)
	}
	rt, st, prog = cheatFixture(8, 2, cheatSeed, "n0", "n1", "n2")
	drawCheatCommand(st, &prog, rt)
	if rt.Context.CheatCommand != "n1" {
		t.Errorf("cheated %q with 3 commands, want n1", rt.Context.CheatCommand)
	}
}

func TestDrawCheatCommand_WhenTheFirstDrawIsBelow32_TakesOneDrawAndNone(t *testing.T) {
	rt, st, prog := cheatFixture(8, 2, 12345, "n0", "n1")
	rt.Context.CheatCommand = "n0"
	drawCheatCommand(st, &prog, rt)
	if rt.Context.CheatCommand != "" || st.RandSeed != 207482415 {
		t.Errorf("cheated %q, seed %d; want none and 207482415 (one draw)", rt.Context.CheatCommand, st.RandSeed)
	}
}

// A computer whose keys do nothing keeps the command it was given (v1.0.0, char.go:13280-13315).
func TestDrawCheatCommand_KeepsTheCommandWhileTheKeysDoNothing(t *testing.T) {
	for name, state := range map[string]int{"in the fight": 2, "time over": 3} {
		rt, st, prog := cheatFixture(8, state, cheatSeed, "n0", "n1", "n2")
		rt.Context.CheatCommand, rt.Context.InputWait = "n0", true
		drawCheatCommand(st, &prog, rt)
		if rt.Context.CheatCommand != "n0" {
			t.Errorf("%s: cheated %q, want n0 kept", name, rt.Context.CheatCommand)
		}
	}
}

func TestDrawCheatCommand_DrawsNothingForAHumanOrOutOfTheFight(t *testing.T) {
	for name, tc := range map[string]struct {
		level float64
		state int
	}{"human": {0, 2}, "intro": {8, 1}, "round over": {8, 3}} {
		rt, st, prog := cheatFixture(tc.level, tc.state, cheatSeed, "n0", "n1")
		drawCheatCommand(st, &prog, rt)
		if st.RandSeed != cheatSeed || rt.Context.CheatCommand != "" {
			t.Errorf("%s: seed %d, cheated %q; want the seed untouched and none", name, st.RandSeed, rt.Context.CheatCommand)
		}
	}
}

// A computer player is given a multi-step command for one tick; a single-key
// one is not cheated for the player but is for its keyctrl helper; noaicheat
// and a human (AILevel 0) get none. The commands are listed so that the draw
// above picks the second name of two: index 1.
func cheatMatch(t *testing.T, level float64, names []cmd.Command, helper, noAICheat bool) (player, helperVar int) {
	t.Helper()
	read := ctrlWith("VarSet", "1", map[string]string{"var(0)": `command = "cheated"`})
	prog := spawnerProgram(map[string]string{"keyctrl": "1"})
	if !helper {
		prog = FighterProgram{States: map[int]cns.StateDef{}}
	}
	zero := cns.StateDef{Number: 0, Type: cns.StateTypeStanding, Ctrl: true}
	if helper {
		zero = prog.States[0]
	}
	zero.Controllers = append(zero.Controllers, read)
	prog.States[0] = zero
	if helper {
		h := prog.States[1000]
		h.Controllers = append(h.Controllers, ctrlWith("VarSet", "1", map[string]string{"var(1)": `command = "cheated"`}))
		prog.States[1000] = h
	}
	prog.Animations = []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}, {Number: 100, Frames: []air.Frame{{Time: -1}}}}
	prog.Commands = cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1}, Commands: names}
	state, progs, rts := projMatch(t, prog, 900)
	rts[0].Context.AILevel = level
	first := 1
	if helper {
		// A helper has no commands in the tick it is made.
		made, _ := runProj(t, state, progs, rts, first)
		*state, rts = made.State, made.Fighters
		first++
	}
	state.RandSeed = cheatSeed
	if noAICheat {
		// The flag of the tick before, which the engine reads (shortcut).
		if err := rts[0].Context.Asserted.Set("noaicheat", true); err != nil {
			t.Fatal(err)
		}
	}
	res, err := Tick(*state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: first, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	player = res.Fighters[match.SideP1].Context.Vars[0]
	if helper {
		helperVar = res.Helpers[match.SideP1][0].Context.Vars[1]
	}
	return player, helperVar
}

func TestTick_AComputersMultiStepCommandReadsTrueForOneTick(t *testing.T) {
	names := []cmd.Command{{Name: "other", Input: "b"}, {Name: "cheated", Input: "F, a"}}
	if p, _ := cheatMatch(t, 8, names, false, false); p != 1 {
		t.Errorf("a multi-step command cheated for a computer reads %d, want 1", p)
	}
	if p, _ := cheatMatch(t, 0, names, false, false); p != 0 {
		t.Errorf("the same for a human reads %d, want 0 (nothing is drawn)", p)
	}
	if p, _ := cheatMatch(t, 8, names, false, true); p != 0 {
		t.Errorf("under noaicheat the command reads %d, want 0", p)
	}
}

func TestTick_AComputersSingleKeyCommandIsCheatedForItsKeyctrlHelperNotForIt(t *testing.T) {
	names := []cmd.Command{{Name: "other", Input: "b"}, {Name: "cheated", Input: "a"}}
	p, h := cheatMatch(t, 8, names, true, false)
	if p != 0 || h != 1 {
		t.Errorf("single-key cheated command: player reads %d, helper %d; want 0 and 1", p, h)
	}
}

// Ikemen GO draws the cheated command among every command list name of the
// character, those of data/common.cmd (appended to its .cmd text, a config's
// Common.Cmd, compiler.go:8621-8634) after its own, a name already there
// counted once. Seed 117415 gives index 2 of 5, 0 of 2 (Aino 2 against
// Kung Fu Man, tick 208 of a two computers match: FF_a, not QCF_b).
func TestDrawCheatCommand_CountsTheCommonCommandNamesAfterTheCharacters(t *testing.T) {
	rt, st, prog := cheatFixture(8, 2, cheatSeed, "n0", "n1")
	prog.CommonCommandNames = []string{"n1", "n2", "n3", "n4"}
	drawCheatCommand(st, &prog, rt)
	if rt.Context.CheatCommand != "n2" {
		t.Errorf("cheated %q with 2 own names and 3 more of common.cmd, want n2 (index 2 of 5)", rt.Context.CheatCommand)
	}
}

// A one-on-one fighter keeps its own commands but knows the names of
// data/common.cmd, which Ikemen GO appends for every character.
func TestLoadFighterProgram_KnowsTheCommonCommandNames(t *testing.T) {
	prog := loadReferenceProgram(t, kfmCnsDef)
	names := prog.CommonCommandNames
	if len(names) != 18 || names[0] != "recovery" || names[1] != "TagShiftBack" || names[17] != "menu" {
		t.Errorf("common command names = %v, want the 18 of common.cmd from recovery to menu", names)
	}
	for _, c := range prog.Commands.Commands {
		if c.Name == "TagShiftFwd" {
			t.Error("a one-on-one fighter's own commands got common.cmd's")
		}
	}
}
