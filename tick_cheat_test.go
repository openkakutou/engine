package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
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
	cheated := drawCheatCommand(st, &prog, rt)
	if cheated != "n2" || st.RandSeed != cheatSeedAfterTwo {
		t.Errorf("cheated %q, seed %d; want n2 (index 2 of 5), %d", cheated, st.RandSeed, cheatSeedAfterTwo)
	}
	rt, st, prog = cheatFixture(8, 2, cheatSeed, "n0", "n1", "n2")
	if cheated = drawCheatCommand(st, &prog, rt); cheated != "n1" {
		t.Errorf("cheated %q with 3 commands, want n1", cheated)
	}
}

func TestDrawCheatCommand_WhenTheFirstDrawIsBelow32_TakesOneDrawAndNone(t *testing.T) {
	rt, st, prog := cheatFixture(8, 2, 12345, "n0", "n1")
	cheated := drawCheatCommand(st, &prog, rt)
	if cheated != "" || st.RandSeed != 207482415 {
		t.Errorf("cheated %q, seed %d; want none and 207482415 (one draw)", cheated, st.RandSeed)
	}
}

func TestDrawCheatCommand_DrawsNothingForAHumanOrOutOfTheFight(t *testing.T) {
	for name, tc := range map[string]struct {
		level float64
		state int
	}{"human": {0, 2}, "intro": {8, 1}, "round over": {8, 3}} {
		rt, st, prog := cheatFixture(tc.level, tc.state, cheatSeed, "n0", "n1")
		cheated := drawCheatCommand(st, &prog, rt)
		if st.RandSeed != cheatSeed || cheated != "" {
			t.Errorf("%s: seed %d, cheated %q; want the seed untouched and none", name, st.RandSeed, cheated)
		}
	}
}

// noAICheatWhen is when a fighter asserts noaicheat in cheatMatch.
type noAICheatWhen int

const (
	noAICheatNever noAICheatWhen = iota
	// noAICheatTickBefore is a flag of the tick before, which the preparation of the tick clears.
	noAICheatTickBefore
	// noAICheatBeforeTheRead is a flag asserted in the same tick by a controller that runs before the one that reads.
	noAICheatBeforeTheRead
)

// A computer player is given a multi-step command for one tick; a single-key
// one is not cheated for the player but is for its keyctrl helper; noaicheat
// and a human (AILevel 0) get none. The commands are listed so that the draw
// above picks the second name of two: index 1.
func cheatMatch(t *testing.T, level float64, names []cmd.Command, helper bool, noAICheat noAICheatWhen) (player, helperVar int) {
	t.Helper()
	read := ctrlWith("VarSet", "1", map[string]string{"var(0)": `command = "cheated"`})
	assert := ctrlWith("AssertSpecial", "1", map[string]string{"flag": "noaicheat"})
	prog := spawnerProgram(map[string]string{"keyctrl": "1"})
	if !helper {
		prog = FighterProgram{States: map[int]cns.StateDef{}}
	}
	zero := cns.StateDef{Number: 0, Type: cns.StateTypeStanding, Ctrl: true}
	if helper {
		zero = prog.States[0]
	}
	if noAICheat == noAICheatBeforeTheRead {
		zero.Controllers = append(zero.Controllers, assert)
	}
	zero.Controllers = append(zero.Controllers, read)
	prog.States[0] = zero
	if helper {
		h := prog.States[1000]
		if noAICheat == noAICheatBeforeTheRead {
			h.Controllers = append(h.Controllers, assert)
		}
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
	if noAICheat == noAICheatTickBefore {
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
	if p, _ := cheatMatch(t, 8, names, false, noAICheatNever); p != 1 {
		t.Errorf("a multi-step command cheated for a computer reads %d, want 1", p)
	}
	if p, _ := cheatMatch(t, 0, names, false, noAICheatNever); p != 0 {
		t.Errorf("the same for a human reads %d, want 0 (nothing is drawn)", p)
	}
}

// noaicheat counts when the command trigger is read (Char.command, v1.0.0, char.go:5360), after actionPrepare has
// cleared the flags (char.go:11856-11861): asserted by a controller before the read it stops the command, asserted in the
// tick before alone it does not.
func TestTick_NoAICheatStopsTheCommandOnlyWhenAssertedBeforeTheReadInTheSameTick(t *testing.T) {
	names := []cmd.Command{{Name: "other", Input: "b"}, {Name: "cheated", Input: "F, a"}}
	if got, _ := cheatMatch(t, 8, names, false, noAICheatBeforeTheRead); got != 0 {
		t.Errorf("asserted before the read in the same tick, the command reads %d, want 0", got)
	}
	if got, _ := cheatMatch(t, 8, names, false, noAICheatTickBefore); got != 1 {
		t.Errorf("asserted in the tick before alone, the command reads %d, want 1", got)
	}
}

// A computer whose keys do nothing keeps the command it was given, whose draw it still makes (commandUpdate, v1.0.0,
// char.go:13280-13315: the `continue` comes before cpucmd is set, which nothing else clears).
func TestTick_AComputerWhoseKeysDoNothingKeepsTheCommandItWasGiven(t *testing.T) {
	read := ctrlWith("VarSet", "1", map[string]string{"var(0)": `command = "cheated"`})
	prog := FighterProgram{States: map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{read}}}}
	prog.Animations = []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}}
	prog.Commands = cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1}, Commands: []cmd.Command{{Name: "other", Input: "b"}, {Name: "cheated", Input: "F, a"}}}
	state, progs, rts := projMatch(t, prog, 900)
	rts[0].Context.AILevel = 8
	state.RandSeed = cheatSeed
	res, err := Tick(*state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Fighters[match.SideP1].Context.Vars[0]; got != 1 {
		t.Fatalf("the command is read %d in the tick it is given, want 1: the test shows nothing", got)
	}
	// Seed 12345 draws no command (above), and the round makes the computer's keys do nothing.
	res.State.RandSeed = 12345
	waiting := &RoundProgress{State: 2, InputWait: true}
	res, err = Tick(res.State, progs, res.Fighters, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 2, ComboWindow: 60, Round: waiting})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Fighters[match.SideP1].Context.Vars[0]; got != 1 {
		t.Errorf("the command is read %d in the tick its keys do nothing, want 1 (kept)", got)
	}
}

// The command the computer gives a helper is kept on the helper whatever holds it: a pause that holds it still has its
// commands updated (commandUpdate, v1.0.0, char.go:13245-13250, 13315), so the fighters that read it see it.
func TestStepHelperCommands_GivesTheComputersCommandToAHelperHeldByAPause(t *testing.T) {
	names := []cmd.Command{{Name: "other", Input: "b"}, {Name: "cheated", Input: "a"}}
	prog := FighterProgram{Commands: cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1}, Commands: names}}
	rt := FighterRuntime{}
	rt.Context.AILevel = 8
	h := Helper{}
	h.Context.KeyCtrl[0], h.Context.AILevel = true, 8
	rt.Helpers = []Helper{h}
	state := &match.TeamState{PauseTime: 5}
	stepHelperCommands(state, &prog, &rt, "cheated", input.TickInput{}, 1)
	held := &rt.Helpers[0]
	if !pausedFor(state, held.SuperMoveTime, held.PauseMoveTime) {
		t.Fatal("the pause does not hold the helper: the test shows nothing")
	}
	got, err := evaluator.Evaluate(`command = "cheated"`, held.Context)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Bool() {
		t.Error("a helper held by a pause reads the command the computer gave it as false, want true")
	}
}

func TestTick_AComputersSingleKeyCommandIsCheatedForItsKeyctrlHelperNotForIt(t *testing.T) {
	names := []cmd.Command{{Name: "other", Input: "b"}, {Name: "cheated", Input: "a"}}
	p, h := cheatMatch(t, 8, names, true, noAICheatNever)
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
	if cheated := drawCheatCommand(st, &prog, rt); cheated != "n2" {
		t.Errorf("cheated %q with 2 own names and 3 more of common.cmd, want n2 (index 2 of 5)", cheated)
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
