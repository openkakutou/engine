package statemachine

import (
	"strings"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

func compiledTestContext() *evaluator.Context {
	return &evaluator.Context{FighterState: match.FighterState{StateNo: 0}}
}

func anyState(int) bool { return true }

func TestRunCompiled_TriggerEditedAfterCompile_StillRunsTheCompiledTrigger(t *testing.T) {
	grouped := varSetController("1", 2, 7)
	grouped.TriggerAll = []string{"1"}
	grouped.TriggerGroups = [][]string{{"1"}}
	handBuilt := varSetController("1", 3, 8)
	def := cns.StateDef{Number: 0, Controllers: []cns.Controller{grouped, handBuilt}}
	compiled := Compile(0, def)
	def.Controllers[0].TriggerAll[0] = "0"
	def.Controllers[0].TriggerGroups[0][0] = "0"
	def.Controllers[1].Triggers[0] = "0"
	ctx := compiledTestContext()

	effects, err := RunCompiled(ctx, compiled, anyState, false)

	if err != nil {
		t.Fatal(err)
	}
	if ctx.Vars[2] != 7 || ctx.Vars[3] != 8 || !intSlicesEqual(effects.Applied, []int{0, 1}) {
		t.Errorf("var(2), var(3), Applied = %d, %d, %v, want 7, 8, [0 1]: a trigger text was read again", ctx.Vars[2], ctx.Vars[3], effects.Applied)
	}
}

func TestRunCompiled_IgnoreHitPauseEditedAfterCompile_StillSkipsWhileFrozen(t *testing.T) {
	def := cns.StateDef{Number: 0, Controllers: []cns.Controller{
		varSetController("1", 2, 7),
	}}
	compiled := Compile(0, def)
	def.Controllers[0].Parameters["ignorehitpause"] = "1"
	ctx := compiledTestContext()

	effects, err := RunCompiled(ctx, compiled, anyState, true)

	if err != nil {
		t.Fatal(err)
	}
	if ctx.Vars[2] != 0 || len(effects.Applied) != 0 {
		t.Errorf("var(2), Applied = %d, %v, want 0, none: ignorehitpause was read again", ctx.Vars[2], effects.Applied)
	}
}

func TestRunCompiled_PersistentEditedAfterCompile_StillRunsEveryTick(t *testing.T) {
	def := cns.StateDef{Number: 0, Controllers: []cns.Controller{
		powerAddController("1", 10),
	}}
	compiled := Compile(0, def)
	def.Controllers[0].Parameters["persistent"] = "0"
	ctx := compiledTestContext()

	for tick := 0; tick < 3; tick++ {
		if _, err := RunCompiled(ctx, compiled, anyState, false); err != nil {
			t.Fatal(err)
		}
	}

	if ctx.Power != 30 {
		t.Errorf("power = %d, want 30 (persistent was read again: it would run once)", ctx.Power)
	}
}

func TestRunCompiled_UnparsableTrigger_FailsWhenReachedWithTheTextPathMessage(t *testing.T) {
	states := map[int]cns.StateDef{
		0: {Number: 0, Controllers: []cns.Controller{
			varSetController("1", 2, 7),
			varSetController("1 +", 3, 9),
			varSetController("1", 4, 5),
		}},
	}
	_, textErr := RunStateWith(compiledTestContext(), 0, states, anyState)
	if textErr == nil {
		t.Fatal("the text path accepted an unparsable trigger")
	}

	compiled := Compile(0, states[0])
	ctx := compiledTestContext()
	_, err := RunCompiled(ctx, compiled, anyState, false)

	if err == nil || err.Error() != textErr.Error() {
		t.Errorf("error = %v, want %v", err, textErr)
	}
	if !strings.Contains(err.Error(), "controller 1") {
		t.Errorf("error = %v, want it to name controller 1", err)
	}
	if ctx.Vars[2] != 0 {
		t.Errorf("var(2) = %d, want the failed run to leave the Context as it was", ctx.Vars[2])
	}
}

func TestRunCompiled_UnparsableTriggerAfterAFalseOne_IsNeverReached(t *testing.T) {
	def := cns.StateDef{Number: 0, Controllers: []cns.Controller{
		varSetController("0", 2, 7),
	}}
	def.Controllers[0].Triggers = []string{"0", "1 +"}
	def.Controllers[0].TriggerGroups = [][]string{{"0", "1 +"}}
	def.Controllers[0].TriggerAll = []string{"1"}

	if _, err := RunCompiled(compiledTestContext(), Compile(0, def), anyState, false); err != nil {
		t.Errorf("error = %v, want none: the line after a false one is not evaluated", err)
	}
}

func TestCompiledState_Matches_OnlyTheControllersItWasBuiltFrom(t *testing.T) {
	def := cns.StateDef{Number: 0, Controllers: []cns.Controller{varSetController("1", 2, 7)}}
	compiled := Compile(0, def)
	other := cns.StateDef{Number: 0, Controllers: []cns.Controller{varSetController("1", 2, 7)}}

	if !compiled.Matches(def) {
		t.Error("Matches(its own state) = false, want true")
	}
	if compiled.Matches(other) {
		t.Error("Matches(a state with other controllers) = true, want false")
	}
}
