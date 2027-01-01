package engine

import (
	"strings"
	"testing"

	"github.com/openkakutou/character/zss"

	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

func varSetState(number, index int, value string) cns.StateDef {
	return cns.StateDef{Number: number, Written: map[string]string{}, Controllers: []cns.Controller{{
		Type:          "VarSet",
		Triggers:      []string{"1"},
		TriggerGroups: [][]string{{"1"}},
		Parameters:    map[string]string{"var(" + string(rune('0'+index)) + ")": value},
	}}}
}

func stepVars(t *testing.T, prog FighterProgram) [3]int {
	t.Helper()
	ctx := evaluator.Context{FighterState: match.FighterState{StateNo: 0}}
	if _, err := prog.stepIn(&ctx, 0, false); err != nil {
		t.Fatal(err)
	}
	return [3]int{ctx.Vars[0], ctx.Vars[1], ctx.Vars[2]}
}

func TestFighterProgram_StatesReplacedByHand_RunsTheNewStates(t *testing.T) {
	prog := NewFighterProgram(map[int]cns.StateDef{0: varSetState(0, 1, "5")}, nil, cmd.CommandFile{})
	prog.States = map[int]cns.StateDef{0: varSetState(0, 2, "9")}

	got := stepVars(t, prog)

	if got != [3]int{0, 0, 9} {
		t.Errorf("var(0..2) = %v, want [0 0 9]: the states resolved at construction ran instead", got)
	}
}

func TestFighterProgram_WithStates_RunsTheNewStates(t *testing.T) {
	prog := NewFighterProgram(map[int]cns.StateDef{0: varSetState(0, 1, "5")}, nil, cmd.CommandFile{})

	got := stepVars(t, prog.WithStates(map[int]cns.StateDef{0: varSetState(0, 2, "9")}))

	if got != [3]int{0, 0, 9} {
		t.Errorf("var(0..2) = %v, want [0 0 9]", got)
	}
}

func TestFighterProgram_BuiltByHandWithoutConstructor_RunsItsStates(t *testing.T) {
	prog := FighterProgram{States: map[int]cns.StateDef{0: varSetState(0, 1, "5")}}

	got := stepVars(t, prog)

	if got != [3]int{0, 5, 0} {
		t.Errorf("var(0..2) = %v, want [0 5 0]", got)
	}
}

// negativeFiles are a negative state written in a .cns file, a .zss file and a .cns file again, each giving var(0) its
// number after the others' (a controller reading var(0) sees the earlier ones).
func negativeFiles(appends bool, sources ...string) []StateFile {
	var files []StateFile
	for _, source := range sources {
		if source == "zss" {
			script, err := zss.Parse(strings.NewReader("[Statedef -3; type: S;]\nvar(0) := var(0) * 10 + 2;"))
			if err != nil {
				panic(err)
			}
			files = append(files, StateFile{Script: &script})
			continue
		}
		files = append(files, StateFile{States: []cns.StateDef{varSetState(-3, 0, "var(0) * 10 + "+source)}, appendNegatives: appends})
	}
	return files
}

// A negative state of a character flagged ikemenversion runs the parts of its files in the order of the files, a .cns
// after a .zss included (compiler.go:6843-6845, 7111, 8034-8049): 1, then 2, then 3. The match probe-target, tick 180.
func TestNewFighterProgramFromFiles_ANegativeStateRunsItsCnsAndZssPartsInFileOrder(t *testing.T) {
	prog := NewFighterProgramFromFiles(negativeFiles(true, "1", "zss", "3"), nil, cmd.CommandFile{})
	if got := stepVarsIn(t, prog, -3); got[0] != 123 {
		t.Errorf("var(0) = %d, want 123", got[0])
	}
}

// A MUGEN character drops the .cns state that a file defines after another's, a .zss one after it, and keeps the
// .zss one after a .cns (compiler.go:7111, 8048): 1 then 2.
func TestNewFighterProgramFromFiles_ForAMugenCharacterALaterCnsNegativeStateIsDropped(t *testing.T) {
	prog := NewFighterProgramFromFiles(negativeFiles(false, "1", "zss", "3"), nil, cmd.CommandFile{})
	if got := stepVarsIn(t, prog, -3); got[0] != 12 {
		t.Errorf("var(0) = %d, want 12", got[0])
	}
}

// A ChangeState of an earlier part stops the later ones: the parts are one block in Ikemen GO.
func TestNewFighterProgramFromFiles_AChangeStateInAnEarlyPartStopsTheLaterOnes(t *testing.T) {
	first := cns.StateDef{Number: -3, Written: map[string]string{}, Controllers: []cns.Controller{{Type: "ChangeState", Triggers: []string{"1"}, TriggerGroups: [][]string{{"1"}}, Parameters: map[string]string{"value": "0"}}}}
	files := append([]StateFile{{States: []cns.StateDef{first}, appendNegatives: true}}, negativeFiles(true, "zss", "3")...)
	prog := NewFighterProgramFromFiles(files, nil, cmd.CommandFile{})
	if got := stepVarsIn(t, prog, -3); got[0] != 0 {
		t.Errorf("var(0) = %d, want 0: the later parts do not run", got[0])
	}
}

func stepVarsIn(t *testing.T, prog FighterProgram, number int) [3]int {
	t.Helper()
	ctx := evaluator.Context{FighterState: match.FighterState{StateNo: 0}}
	if _, err := prog.stepIn(&ctx, number, false); err != nil {
		t.Fatal(err)
	}
	return [3]int{ctx.Vars[0], ctx.Vars[1], ctx.Vars[2]}
}

// A ChangeState with continue = 1 does not end the run: the parts that follow, of later files, run all the same
// (changeState.Run returns stop = !continue, bytecode.go:5202-5221). The match probe-target, tick 740.
func TestNewFighterProgramFromFiles_AChangeStateWithContinueLeavesTheLaterPartsRunning(t *testing.T) {
	first := cns.StateDef{Number: -3, Written: map[string]string{}, Controllers: []cns.Controller{{Type: "ChangeState", Triggers: []string{"1"}, TriggerGroups: [][]string{{"1"}}, Parameters: map[string]string{"value": "0", "continue": "1"}}}}
	files := append([]StateFile{{States: []cns.StateDef{first}, appendNegatives: true}}, negativeFiles(true, "zss", "3")...)
	prog := NewFighterProgramFromFiles(files, nil, cmd.CommandFile{})
	ctx := evaluator.Context{FighterState: match.FighterState{StateNo: 7}}
	if _, err := prog.stepIn(&ctx, -3, false); err != nil {
		t.Fatal(err)
	}
	if ctx.Vars[0] != 23 || ctx.StateNo != 0 {
		t.Errorf("var(0) = %d, state %d, want 23 and 0: the zss and the second cns part run after the change", ctx.Vars[0], ctx.StateNo)
	}
}
