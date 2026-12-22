package statemachine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// runStateStates is a state 0 of five controllers: two apply (var(2) = 7 and
// PowerAdd 40), three do not (their triggers are false).
func runStateStates() map[int]cns.StateDef {
	return map[int]cns.StateDef{
		0: {Number: 0, Controllers: []cns.Controller{
			varSetController("1", 2, 7),
			varSetController("0", 3, 9),
			powerAddController("1", 40),
			changeStateController("0", 5),
			varSetController("0", 4, 9),
		}},
		5: {Number: 5},
	}
}

func TestRunStateWith_AppliedControllers_UpdateTheContextItself(t *testing.T) {
	ctx := evaluator.Context{FighterState: match.FighterState{StateNo: 0}}

	effects, err := RunStateWith(&ctx, 0, runStateStates(), func(int) bool { return true })

	if err != nil {
		t.Fatal(err)
	}
	if ctx.Vars[2] != 7 || ctx.Vars[3] != 0 || ctx.Vars[4] != 0 || ctx.Power != 40 || ctx.StateNo != 0 {
		t.Errorf("var(2..4), power, state = %d %d %d, %d, %d, want 7 0 0, 40, 0", ctx.Vars[2], ctx.Vars[3], ctx.Vars[4], ctx.Power, ctx.StateNo)
	}
	if !intSlicesEqual(effects.Applied, []int{0, 2}) {
		t.Errorf("Applied = %v, want [0 2]", effects.Applied)
	}
}

func TestRunStateWith_ChangeState_SetsTheStateOfTheContextItself(t *testing.T) {
	states := runStateStates()
	states[0].Controllers[3].Triggers = []string{"1"}
	ctx := evaluator.Context{FighterState: match.FighterState{StateNo: 0}}

	if _, err := RunStateWith(&ctx, 0, states, func(int) bool { return true }); err != nil {
		t.Fatal(err)
	}

	if ctx.StateNo != 5 || !ctx.StateChanged {
		t.Errorf("StateNo, StateChanged = %d, %v, want 5, true", ctx.StateNo, ctx.StateChanged)
	}
	if ctx.Power != 40 || ctx.Vars[4] != 0 {
		t.Errorf("power, var(4) = %d, %d, want 40, 0 (the controller after the ChangeState does not run)", ctx.Power, ctx.Vars[4])
	}
}

func TestRunStateWith_FailingController_LeavesTheContextAsItWas(t *testing.T) {
	states := runStateStates()
	states[0].Controllers[4] = changeStateController("1", 5)
	states[0].Controllers[4].Parameters["value"] = "NoSuchTrigger"
	ctx := evaluator.Context{FighterState: match.FighterState{StateNo: 0}}

	_, err := RunStateWith(&ctx, 0, states, func(int) bool { return true })

	if err == nil {
		t.Fatal("expected the error of the unevaluable ChangeState, got nil")
	}
	if ctx.Vars[2] != 0 || ctx.Power != 0 {
		t.Errorf("var(2), power = %d, %d, want 0, 0 (the controllers that applied before the failure are not kept)", ctx.Vars[2], ctx.Power)
	}
}

func TestRunStateWith_UnknownState_ReturnsAnErrorAndLeavesTheContext(t *testing.T) {
	ctx := evaluator.Context{FighterState: match.FighterState{StateNo: 0}}
	ctx.Vars[2] = 3

	if _, err := RunStateWith(&ctx, 99, runStateStates(), func(int) bool { return true }); err == nil {
		t.Fatal("expected an error for a state the character does not have, got nil")
	}
	if ctx.Vars[2] != 3 {
		t.Errorf("var(2) = %d, want 3", ctx.Vars[2])
	}
}

func TestRunStateDuringHitPauseWith_RunsOnlyTheControllersThatIgnoreTheHitPause(t *testing.T) {
	states := runStateStates()
	states[0].Controllers[0].Parameters["ignorehitpause"] = "1"
	ctx := evaluator.Context{FighterState: match.FighterState{StateNo: 0}}

	if _, err := RunStateDuringHitPauseWith(&ctx, 0, states, func(int) bool { return true }); err != nil {
		t.Fatal(err)
	}

	if ctx.Vars[2] != 7 || ctx.Power != 0 {
		t.Errorf("var(2), power = %d, %d, want 7, 0 (PowerAdd does not ignore the hit pause)", ctx.Vars[2], ctx.Power)
	}
}

// Step and StepState keep their by-value contract: the Context passed in is
// not touched and the Applied list handed back is not the buffer the next
// run reuses.
func TestStepState_AppliedList_IsNotOverwrittenByTheNextRun(t *testing.T) {
	ctx := evaluator.Context{FighterState: match.FighterState{StateNo: 0}}
	states := runStateStates()

	first, err := StepState(ctx, 0, states)
	if err != nil {
		t.Fatal(err)
	}
	other := map[int]cns.StateDef{0: {Number: 0, Controllers: []cns.Controller{
		varSetController("1", 5, 1), varSetController("1", 6, 1), varSetController("1", 7, 1), varSetController("1", 8, 1),
	}}}
	if _, err := StepState(ctx, 0, other); err != nil {
		t.Fatal(err)
	}

	if !intSlicesEqual(first.Applied, []int{0, 2}) {
		t.Errorf("Applied of the first call = %v after a second call, want [0 2]", first.Applied)
	}
	if ctx.Vars[2] != 0 || ctx.Power != 0 {
		t.Errorf("the Context passed in has var(2), power = %d, %d, want 0, 0", ctx.Vars[2], ctx.Power)
	}
}
