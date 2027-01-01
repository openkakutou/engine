package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/match"
)

func continueTo(state string, triggers ...string) cns.Controller {
	return cns.Controller{Type: "ChangeState", Triggers: triggers, Parameters: map[string]string{"value": state, "continue": "1"}}
}

func runContinueStates(t *testing.T, states map[int]cns.StateDef, ticks int) *FighterRuntime {
	t.Helper()
	prog := reentryProgram(states)
	rt, err := prog.NewRuntime(match.FighterState{Side: match.SideP1, Health: 1000})
	if err != nil {
		t.Fatal(err)
	}
	rt = stepP1(t, prog, rt, ticks)
	return &rt
}

// v1.0.0, char.go:6746-6755: a ChangeState of the state being run enters the new state and runs it at once, before the
// controllers that follow it in the old state; with continue = 1 they run after it and read what it did.
func TestTick_ChangeStateContinue_RunsTheNewStateBeforeTheRestOfTheOldOne(t *testing.T) {
	rt := runContinueStates(t, map[int]cns.StateDef{
		0: standing(0,
			continueTo("200", "Time = 0"),
			recordVar("3", "var(0) * 10 + 5", "Time = 0")),
		200: {Number: 200, Type: cns.StateTypeCrouching, Controllers: []cns.Controller{recordVar("0", "1")}},
	}, 1)
	if got := rt.Context.Vars[3]; got != 15 {
		t.Errorf("var(3) = %v, want 15 (state 200 set var(0) = 1 before the rest of state 0 read it)", got)
	}
}

// char.go:15527-15556: the new state's types are in force when the rest of the old state runs.
func TestTick_ChangeStateContinue_RestOfTheOldStateReadsTheTypesOfTheNewOne(t *testing.T) {
	rt := runContinueStates(t, map[int]cns.StateDef{
		0: standing(0,
			continueTo("200", "Time = 0"),
			recordVar("3", "StateType = C", "Time = 0")),
		200: {Number: 200, Type: cns.StateTypeCrouching},
	}, 1)
	if got := rt.Context.Vars[3]; got != 1 {
		t.Errorf("var(3) = %v, want 1 (StateType is C once state 200 is entered)", got)
	}
}

// bytecode.go:4604-4611, 4728-4730 and char.go:6675-6677: the rest of the old state goes on with the counters of the
// old state: a persistent = 0 controller that ran in an earlier tick does not run again.
func TestTick_ChangeStateContinue_RestOfTheOldStateKeepsItsCounters(t *testing.T) {
	once := recordVar("5", "var(5) + 1", "1")
	once.Parameters["persistent"] = "0"
	rt := runContinueStates(t, map[int]cns.StateDef{
		0:   standing(0, continueTo("200", "Time = 3"), once),
		200: {Number: 200, Type: cns.StateTypeStanding},
	}, 5)
	if got := rt.Context.Vars[5]; got != 1 {
		t.Errorf("var(5) = %v, want 1 (the persistent = 0 controller ran in the first tick only)", got)
	}
}

// The same rule for a .zss state (changeStateEx does not know the dialect).
func TestTick_ChangeStateContinueInZss_RunsTheNewStateBeforeTheRestOfTheOldOne(t *testing.T) {
	prog := zssProgram(t, "[Statedef 0; type: S; physics: S;]\nchangeState{value: 200; continue: 1}\nvarSet{v: 3; value: var(0) * 10 + 5}\n[Statedef 200; type: C;]\nvarSet{v: 0; value: 1}\n")
	result, err := tickP1Only(t, prog, newP1Runtime(t, prog))
	if err != nil {
		t.Fatal(err)
	}
	if got := result.Fighters[match.SideP1].Context.Vars[3]; got != 15 {
		t.Errorf("var(3) = %v, want 15 (state 200 set var(0) = 1 before the rest of state 0 read it)", got)
	}
}

// v1.0.0, char.go:6746: a ChangeState of a state run at once (changeStateNest > 0) only sets the change; the state it
// runs in goes on with the new number and the new state is entered after the current state (char.go:11993), in the same tick.
func TestTick_ChangeStateContinueInAStateRunAtOnce_IsLeftPending(t *testing.T) {
	rt := runContinueStates(t, map[int]cns.StateDef{
		0: standing(0,
			continueTo("200", "Time = 0"),
			recordVar("4", "var(2)", "Time = 0")),
		200: standing(200,
			continueTo("300"),
			recordVar("1", "StateNo")),
		300: standing(300, recordVar("2", "1")),
	}, 1)
	ctx := rt.Context
	if ctx.Vars[4] != 0 {
		t.Errorf("var(4) = %v, want 0: state 300 is not run while the states that changed to it go on", ctx.Vars[4])
	}
	if ctx.Vars[1] != 300 || ctx.Vars[2] != 1 || ctx.StateNo != 300 {
		t.Errorf("var(1), var(2), StateNo = %v, %v, %d, want 300, 1, 300 (state 300 is entered and run in the same tick)", ctx.Vars[1], ctx.Vars[2], ctx.StateNo)
	}
}

func hitThenContinueInto(t *testing.T, next string) int {
	t.Helper()
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		def := attacker[200]
		if next != "" {
			def.Controllers = append(def.Controllers, continueTo(next, "Time = 0"))
		}
		attacker[200] = def
		attacker[201] = cns.StateDef{Number: 201, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeAttack, Anim: 200}
	})
	s.step()
	s.step() // the life is taken in the defender's next action
	return s.state.Fighters[match.SideP2].Health
}

func TestTick_HitDefWithoutContinue_Hits(t *testing.T) {
	if got := hitThenContinueInto(t, ""); got == 1000 {
		t.Errorf("defender life = %d, want it hit", got)
	}
}

// char.go:6704-6725, bytecode.go:5456-5468: entering a state clears the HitDef, so a HitDef that ran before a continue is
// not the one the new state hits with.
func TestTick_HitDefBeforeAChangeStateContinue_IsClearedByTheNewState(t *testing.T) {
	if got := hitThenContinueInto(t, "201"); got != 1000 {
		t.Errorf("defender life = %d, want 1000: state 201 has no HitDef and kept none", got)
	}
}
