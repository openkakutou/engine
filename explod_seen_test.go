package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/match"
)

func varFrom(number, trigger, value string) cns.Controller {
	return ctrlWith("VarSet", trigger, map[string]string{"v": number, "value": value})
}

// An explod is read as the controllers before have left it, in the very tick they run (match probe-explods).
func TestTick_ExplodVarReadsWhatTheControllersBeforeHaveDone(t *testing.T) {
	flying := ctrlWith("Explod", "Time = 0", map[string]string{"anim": "101", "removetime": "-1", "id": "7", "vel": "3, 0", "accel": "1, 0"})
	prog := orderProgram(nil,
		varFrom("0", "Time = 0", "ExplodVar(7, 0, Anim)"),
		flying,
		varFrom("1", "Time = 0", "ExplodVar(7, 0, Anim)"),
		varFrom("2", "Time = 0", "ExplodVar(7, 0, Vel X)"),
		varFrom("3", "Time = 1", "ExplodVar(7, 0, Vel X)"),
		ctrlWith("ModifyExplod", "Time = 1", map[string]string{"id": "7", "postype": "p1", "vel": "20, 0"}),
		varFrom("4", "Time = 1", "ExplodVar(7, 0, Vel X)"),
		varFrom("5", "Time = 1", "ExplodVar(7, 0, Time)"),
		ctrlWith("RemoveExplod", "Time = 1", map[string]string{"id": "7"}),
		varFrom("6", "Time = 1", "ExplodVar(7, 0, Anim)"))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 2)
	got := all[1].Fighters[match.SideP1].Context.Vars
	want := [7]int{0, 101, 3, 4, 20, 1, 0}
	for i, value := range want {
		if got[i] != value {
			t.Errorf("var(%d) = %d, want %d", i, got[i], value)
		}
	}
}

// runOrderTrigger, v1.0.0, char.go:5475-5482: a helper has its place as soon as it is made.
func TestTick_AHelperJustMadeHasItsRunOrder(t *testing.T) {
	prog := orderProgram(nil,
		ctrlWith("Helper", "!IsHelper && Time = 0", map[string]string{"id": "5", "stateno": "0"}),
		ctrlWith("Helper", "!IsHelper && Time = 0", map[string]string{"id": "6", "stateno": "0"}),
		varFrom("0", "Time = 0", "ifelse(NumHelper(5), helper(5), RunOrder, 0)"),
		varFrom("1", "Time = 0", "ifelse(NumHelper(6), helper(6), RunOrder, 0)"))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 1)
	got := all[0].Fighters[match.SideP1].Context.Vars
	if got[0] != 3 || got[1] != 4 {
		t.Errorf("RunOrder of the two helpers = %d and %d, want 3 and 4", got[0], got[1])
	}
}

// Kula of The King of Fighters XIII scales her damage so from a projectile's helper (varSet, v1.0.0, bytecode.go:2402-2405).
func TestTick_AHelperWritesTheVariableOfItsRootInAnExpression(t *testing.T) {
	prog := orderProgram(nil,
		ctrlWith("Helper", "!IsHelper && Time = 0", map[string]string{"id": "5", "stateno": "0"}),
		varFrom("6", "IsHelper && Time = 0", "root, Cond(1, Var(4) := Var(4) + 3, 1)"),
		varFrom("5", "IsHelper && Time = 0", "root, Var(4)"))
	state, progs, rts := projMatch(t, prog, 900)
	rts[match.SideP1].Context.Vars[4] = 10
	_, all := runProj(t, state, progs, rts, 2)
	fighter := all[1].Fighters[match.SideP1]
	if got := fighter.Context.Vars[4]; got != 13 {
		t.Errorf("the root's var(4) = %d, want 13", got)
	}
	if got := fighter.Helpers[0].Context.Vars[5]; got != 13 {
		t.Errorf("what the helper read of it = %d, want 13", got)
	}
}

// The one that acts next reads a write to a helper, though helpers were made in the turn.
func TestTick_AWriteToAHelperIsReadByTheNextToAct(t *testing.T) {
	prog := orderProgram(nil,
		ctrlWith("Helper", "!IsHelper && Time = 0", map[string]string{"id": "5", "stateno": "0"}),
		ctrlWith("Helper", "!IsHelper && Time = 0", map[string]string{"id": "6", "stateno": "0"}),
		varFrom("6", "!IsHelper && Time = 0", "helper(6), Var(1) := 3"),
		varFrom("7", "IsHelper(5) && Time = 0", "root, helper(6), Var(1)"))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 2)
	if got := all[1].Fighters[match.SideP1].Helpers[0].Context.Vars[7]; got != 3 {
		t.Errorf("read by the other helper = %d, want 3", got)
	}
}
