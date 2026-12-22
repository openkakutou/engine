package engine

import (
	"testing"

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
