package engine

import (
	"slices"
	"strconv"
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

// drawnName is the name of the command a draw gave, "" for none.
func drawnName(prog *FighterProgram, drawn int) string {
	if drawn == 0 {
		return ""
	}
	return prog.cheatList()[drawn-1].Name
}

func TestDrawCheatCommand_TakesTwoDrawsAndNamesTheCommandOfThatIndex(t *testing.T) {
	rt, st, prog := cheatFixture(8, 2, cheatSeed, "n0", "n1", "n2", "n3", "n4")
	cheated := drawnName(&prog, drawCheatCommand(st, &prog, rt))
	if cheated != "n2" || st.RandSeed != cheatSeedAfterTwo {
		t.Errorf("cheated %q, seed %d; want n2 (index 2 of 5), %d", cheated, st.RandSeed, cheatSeedAfterTwo)
	}
	rt, st, prog = cheatFixture(8, 2, cheatSeed, "n0", "n1", "n2")
	if cheated = drawnName(&prog, drawCheatCommand(st, &prog, rt)); cheated != "n1" {
		t.Errorf("cheated %q with 3 commands, want n1", cheated)
	}
}

func TestDrawCheatCommand_WhenTheFirstDrawIsBelow32_TakesOneDrawAndNone(t *testing.T) {
	rt, st, prog := cheatFixture(8, 2, 12345, "n0", "n1")
	cheated := drawnName(&prog, drawCheatCommand(st, &prog, rt))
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
		cheated := drawnName(&prog, drawCheatCommand(st, &prog, rt))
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
	return cheatMatchWithCommon(t, level, names, nil, helper, noAICheat)
}

// cheatMatchWithCommon is cheatMatch for a character that also has the commands of data/common.cmd, after its own.
func cheatMatchWithCommon(t *testing.T, level float64, names, common []cmd.Command, helper bool, noAICheat noAICheatWhen) (player, helperVar int) {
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
	prog.CommonCommands = common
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
	h.Context.KeyCtrl[0], h.Context.AILevel, h.Context.IsHelper = true, 8, true
	h.Context.Cheats = prog.cheatList() // a helper has its player's names from the tick it is made (newRuntime)
	rt.Helpers = []Helper{h}
	state := &match.TeamState{PauseTime: 5}
	programs := &[match.MaxPlayers]FighterProgram{prog}
	stepHelperCommands(state, programs, 0, &rt, 2, input.TickInput{}, 1) // the index 1 of [other, cheated], plus 1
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
	prog.CommonCommands = []cmd.Command{{Name: "n1", Input: "a"}, {Name: "n2", Input: "a"}, {Name: "n3", Input: "a"}, {Name: "n4", Input: "a"}}
	if cheated := drawnName(&prog, drawCheatCommand(st, &prog, rt)); cheated != "n2" {
		t.Errorf("cheated %q with 2 own names and 3 more of common.cmd, want n2 (index 2 of 5)", cheated)
	}
}

// A one-on-one fighter keeps its own commands but knows the names of
// data/common.cmd, which Ikemen GO appends for every character.
func TestLoadFighterProgram_KnowsTheCommonCommandNames(t *testing.T) {
	prog := loadReferenceProgram(t, kfmCnsDef)
	common := prog.CommonCommands
	if len(common) == 0 || common[0].Name != "recovery" || common[1].Name != "TagShiftBack" {
		t.Errorf("common commands = %v, want those of common.cmd from recovery", common)
	}
	// Decision 055: Kung Fu Man has 40 names with those of common.cmd, 34 without.
	if got := len(prog.cheatList()); got != 40 {
		t.Errorf("the list of the commands the computer can be given has %d names, want 40", got)
	}
	for _, c := range prog.Commands.Commands {
		if c.Name == "TagShiftFwd" {
			t.Error("a one-on-one fighter's own commands got common.cmd's")
		}
	}
}

// cheatTick runs the first tick of a match where P1 is a computer of level 8 on seed 117415, which gives it a command
// (see cheatSeed), with progs as the programs, and returns the result.
func cheatTick(t *testing.T, state *match.MatchState, progs [2]FighterProgram, rts [2]FighterRuntime) TickResult {
	t.Helper()
	state.RandSeed = cheatSeed
	res, err := Tick(*state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// readsCommand is a state 0 whose controller puts what the Command trigger reads for name into var(0).
func readsCommand(name string) map[int]cns.StateDef {
	read := ctrlWith("VarSet", "1", map[string]string{"var(0)": `command = "` + name + `"`})
	return map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{read}}}
}

// Ikemen GO's command list of every character has the commands of data/common.cmd after its own (v1.0.0,
// compiler.go:8189-8203, 8621-8634), so the computer is given one of them whose steps or keys make it readable
// (Char.command, char.go:5360-5370): `recovery` of common.cmd is x+y. Seed 117415 draws index 1 of 3 names.
func TestTick_AComputerIsGivenACommandOfCommonCmdItsCharacterDoesNotHave(t *testing.T) {
	prog := FighterProgram{States: readsCommand("recovery"), Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}}}
	prog.Commands = cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1}, Commands: []cmd.Command{{Name: "own", Input: "b"}}}
	prog.CommonCommands = []cmd.Command{{Name: "recovery", Input: "x+y"}, {Name: "other", Input: "a"}}
	state, progs, rts := projMatch(t, prog, 900)
	rts[0].Context.AILevel = 8
	res := cheatTick(t, state, progs, rts)
	if got := res.Fighters[match.SideP1].Context.Vars[0]; got != 1 {
		t.Errorf("the computer reads `command = \"recovery\"` as %d, want 1: drawn at index 1 of own, recovery, other", got)
	}
}

// The computer draws among the command list of root.cmd[root.ss.sb.playerNo], the owner of the states its player runs
// (v1.0.0, char.go:13249): in its opponent's states, the opponent's list. P1's list has 3 names, P2's one: index 1 is
// `cheated` of P1; the list of P2 would give its only name. Two draws, as in its own states.
func TestTick_AComputerInItsOpponentsStatesIsGivenACommandOfTheOpponentsList(t *testing.T) {
	owner := FighterProgram{States: map[int]cns.StateDef{
		0:   {Number: 0, Type: cns.StateTypeStanding, Ctrl: true},
		900: {Number: 900, Type: cns.StateTypeStanding, Controllers: []cns.Controller{ctrlWith("VarSet", "1", map[string]string{"var(1)": `command = "cheated"`})}},
	}}
	owner.Animations = []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}}
	owner.Commands = cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1}, Commands: []cmd.Command{{Name: "other", Input: "b"}, {Name: "cheated", Input: "F, a"}, {Name: "third", Input: "c"}}}
	thrown := hurtProgram()
	thrown.Commands = cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1}, Commands: []cmd.Command{{Name: "solo", Input: "F, a"}}}
	state, progs, rts := projMatch(t, owner, 900)
	progs[match.SideP2] = thrown
	p2 := match.FighterState{Side: match.SideP2, Position: match.Position{X: 900}, Facing: match.FacingLeft, Health: 1000}
	r2, err := thrown.NewRuntime(p2)
	if err != nil {
		t.Fatal(err)
	}
	r2.Context.InOpponentStates, r2.Context.StateNo, r2.Context.AILevel = true, 900, 8
	state.Fighters[match.SideP2].StateNo = 900
	rts[match.SideP2] = r2
	res := cheatTick(t, state, progs, rts)
	if got := res.Fighters[match.SideP2].Context.Vars[1]; got != 1 {
		t.Errorf("P2 in P1's states reads `command = \"cheated\"` as %d, want 1", got)
	}
	if res.State.RandSeed != cheatSeedAfterTwo {
		t.Errorf("the seed after the tick is %d, want %d: two draws", res.State.RandSeed, cheatSeedAfterTwo)
	}
}

// The names are listed with the program, not at each draw.
func TestDrawCheatCommand_AllocatesNothingForAProgramBuiltWithItsList(t *testing.T) {
	commands := cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1}, Commands: []cmd.Command{{Name: "n0", Input: "a"}, {Name: "n1", Input: "b"}, {Name: "n2", Input: "F, a"}}}
	prog := NewFighterProgram(map[int]cns.StateDef{}, nil, commands)
	rt, st, _ := cheatFixture(8, 2, cheatSeed, "n0")
	allocs := testing.AllocsPerRun(20, func() {
		st.RandSeed = cheatSeed
		drawCheatCommand(st, &prog, rt)
	})
	if allocs != 0 {
		t.Errorf("a draw allocates %v times, want 0", allocs)
	}
}

// A name of common.cmd is drawn like the others, and a keyctrl helper is given any command: `cheated` is the second of
// the three names (seed 117415) and a single key, which the player is not given.
func TestTick_AKeyctrlHelperIsGivenACommandOfCommonCmdItsCharacterDoesNotHave(t *testing.T) {
	own := []cmd.Command{{Name: "own", Input: "b"}}
	common := []cmd.Command{{Name: "cheated", Input: "a"}, {Name: "other", Input: "a"}}
	if p, h := cheatMatchWithCommon(t, 8, own, common, true, noAICheatNever); p != 0 || h != 1 {
		t.Errorf("a single-key command of common.cmd: player reads %d, helper %d; want 0 and 1", p, h)
	}
}

// readsCommands is state 900, the one an opponent's fighter runs, whose controllers put what the Command trigger reads for
// each name into var(0), var(1)...
func readsCommands(names ...string) cns.StateDef {
	def := cns.StateDef{Number: 900, Type: cns.StateTypeStanding}
	for i, name := range names {
		def.Controllers = append(def.Controllers, ctrlWith("VarSet", "1", map[string]string{"var(" + strconv.Itoa(i) + ")": `command = "` + name + `"`}))
	}
	return def
}

// commandsNamed is a command list of the names given, each of one key but those that are multi-step "F, a" ones listed in steps.
func commandsNamed(steps map[string]string, names ...string) cmd.CommandFile {
	f := cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1}}
	for _, name := range names {
		input := "a"
		if s, ok := steps[name]; ok {
			input = s
		}
		f.Commands = append(f.Commands, cmd.Command{Name: name, Input: input})
	}
	return f
}

// opponentStatesVars is the computer P2, with the commands of thrown, in the state 900 of P1, whose program has the
// commands of owner and reads names there: the variables it reads after a tick that draws, with seed 117415, the
// index 1 of 3 names, 2 of 5.
func opponentStatesVars(t *testing.T, ownerIkemen bool, ownerCommands, thrownCommands cmd.CommandFile, names ...string) []int {
	t.Helper()
	owner := FighterProgram{States: map[int]cns.StateDef{0: standing(0), 900: readsCommands(names...)}, Commands: ownerCommands}
	owner.Animations = []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}}
	if ownerIkemen {
		owner.IkemenVersion = [3]uint16{1, 0, 0}
	}
	thrown := hurtProgram()
	thrown.Commands = thrownCommands
	state, progs, rts := projMatch(t, owner, 900)
	progs[match.SideP2] = thrown
	r2, err := thrown.NewRuntime(match.FighterState{Side: match.SideP2, Position: match.Position{X: 900}, Facing: match.FacingLeft, Health: 1000})
	if err != nil {
		t.Fatal(err)
	}
	rts[match.SideP1] = mustRuntime(t, owner, state.Fighters[match.SideP1])
	takeStatesOf(&r2.Context, owner, int(match.SideP1))
	r2.Context.StateNo, r2.Context.AILevel = 900, 8
	state.Fighters[match.SideP2].StateNo = 900
	rts[match.SideP2] = r2
	res := cheatTick(t, state, progs, rts)
	vars := res.Fighters[match.SideP2].Context.Vars
	return vars[:len(names)]
}

func mustRuntime(t *testing.T, prog FighterProgram, fighter match.FighterState) FighterRuntime {
	t.Helper()
	rt, err := prog.NewRuntime(fighter)
	if err != nil {
		t.Fatal(err)
	}
	return rt
}

// v1.0.0 keeps the index drawn (cpucmd, char.go:13250, 13315) and Char.command reads it in the list of the one that reads
// (char.go:5343-5370, bytecode.go:2194-2212): a fighter in the states of an Ikemen GO character reads its own list.
// P1 (Ikemen GO) has [x, y, z], P2 [a, b, c] with b of two steps: the index 1 drawn is `b` for P2, not `y`.
func TestTick_AComputerInAnIkemenGOCharactersStatesReadsTheIndexDrawnInItsOwnList(t *testing.T) {
	steps := map[string]string{"b": "F, a"}
	got := opponentStatesVars(t, true, commandsNamed(map[string]string{"y": "F, a"}, "x", "y", "z"), commandsNamed(steps, "a", "b", "c"), "b", "y")
	if got[0] != 1 || got[1] != 0 {
		t.Errorf("command = \"b\" reads %d, command = \"y\" reads %d; want 1 and 0", got[0], got[1])
	}
}

// recovery is always looked up in the fighter's own list, whoever's states it runs (bytecode.go:2205-2209).
func TestTick_RecoveryIsReadInTheOwnListInAMugenCharactersStates(t *testing.T) {
	steps := map[string]string{"recovery": "x+y"}
	got := opponentStatesVars(t, false, commandsNamed(nil, "p0", "p1", "p2"), commandsNamed(steps, "a", "recovery", "c"), "recovery", "p1")
	if got[0] != 1 || got[1] != 0 {
		t.Errorf("command = \"recovery\" reads %d, command = \"p1\" reads %d; want 1 and 0", got[0], got[1])
	}
}

// An index beyond the end of the reader's shorter list reads nothing. The index 2 drawn among the 5 names of the owner is
// `a` in its list, which P2 also has, as its first.
func TestTick_AnIndexBeyondTheEndOfTheReadersListReadsFalse(t *testing.T) {
	twoSteps := map[string]string{"a": "F, a"}
	got := opponentStatesVars(t, true, commandsNamed(twoSteps, "o0", "o1", "a", "o3", "o4"), commandsNamed(twoSteps, "a"), "a")
	if got[0] != 0 {
		t.Errorf("command = \"a\" reads %d with the index 2 in a list of one, want 0", got[0])
	}
}

// The keyctrl helpers of the computer get the index too, read in the list of their own player, not in the one of the
// owner of the states the player runs: P1 has [own0, cheated, own2] and runs the states of P2, [p0, p1, p2]; the index 1.
func TestTick_AHelperReadsTheIndexTheComputerDrewInItsOwnPlayersList(t *testing.T) {
	prog := spawnerProgram(map[string]string{"keyctrl": "1"})
	h := prog.States[1000]
	h.Controllers = append(h.Controllers, ctrlWith("VarSet", "1", map[string]string{"var(1)": `command = "cheated"`}))
	prog.States[1000] = h
	prog.Animations = []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}, {Number: 100, Frames: []air.Frame{{Time: -1}}}}
	prog.Commands = commandsNamed(nil, "own0", "cheated", "own2")
	other := hurtProgram()
	other.Commands = commandsNamed(nil, "p0", "p1", "p2")
	state, progs, rts := projMatch(t, prog, 900)
	progs[match.SideP2] = other
	rts[0].Context.AILevel = 8
	made, _ := runProj(t, state, progs, rts, 1)
	rts = made.Fighters
	takeStatesOf(&rts[0].Context, other, int(match.SideP2))
	made.State.RandSeed = cheatSeed
	res, err := Tick(made.State, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 2, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Helpers[match.SideP1][0].Context.Vars[1]; got != 1 {
		t.Errorf("the helper reads command = \"cheated\" as %d, want 1", got)
	}
}

// The commands of common.cmd a request gives (cmd/wasm) are part of the list the computer draws among, as the loaders'.
func TestWithCommonCommands_AddsTheirNamesToTheListTheComputerDrawsAmong(t *testing.T) {
	own := commandsNamed(nil, "own0", "shared")
	prog := NewFighterProgram(map[int]cns.StateDef{}, nil, own).WithCommonCommands([]cmd.Command{{Name: "shared", Input: "a"}, {Name: "recovery", Input: "x+y"}})
	var names []string
	for _, entry := range prog.cheatList() {
		names = append(names, entry.Name)
	}
	if !slices.Equal(names, []string{"own0", "shared", "recovery"}) {
		t.Errorf("the list is %v, want own0, shared, recovery", names)
	}
}
