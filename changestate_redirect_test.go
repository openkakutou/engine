package engine

import (
	"strings"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/match"
)

func changeStateOf(typ, trigger string, params map[string]string) cns.Controller {
	params["redirectid"] = "enemynear, ID"
	return ctrlWith(typ, trigger, params)
}

// v1.0.0, bytecode.go:5196-5222: the one named changes state, and the controller that names it does not stop the
// state of the runner, whose next controllers run; its control is its own (char.go:6727-6760: ctrl only when written).
func TestTick_ChangeStateForAnother_ChangesTheOneNamedAndNotTheRunner(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			changeStateOf("ChangeState", "Time = 0", map[string]string{"value": "300"}),
			recordVar("3", "1", "Time = 0"),
			recordVar("4", "enemynear, StateNo", "Time = 0"))
		defender[0] = standing(0)
		defender[300] = standing(300, recordVar("5", "StateNo"))
	})
	s.step()
	runner, named := s.ctx(match.SideP1), s.ctx(match.SideP2)
	if runner.StateNo != 200 {
		t.Errorf("the runner is in state %d, want 200", runner.StateNo)
	}
	if named.StateNo != 300 || named.PrevStateNo != 0 {
		t.Errorf("the one named is in state %d from %d, want 300 from 0", named.StateNo, named.PrevStateNo)
	}
	if runner.Vars[3] != 1 {
		t.Errorf("the next controller of the runner did not run: var(3) = %v", runner.Vars[3])
	}
	if runner.Vars[4] != 300 {
		t.Errorf("the runner reads state %v of the one named right after, want 300", runner.Vars[4])
	}
	if named.Vars[5] != 300 {
		t.Errorf("the one named ran state 300 of its own file: var(5) = %v, want 300", named.Vars[5])
	}
	if !named.Ctrl {
		t.Error("the control of the one named went with the state: ctrl is only changed when written")
	}
}

// bytecode.go:5231-5233 and 5206-5207: a ctrl written goes to the one named, an anim is its own.
func TestTick_ChangeStateForAnother_CtrlWrittenIsTheOneNameds(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200, changeStateOf("ChangeState", "Time = 0", map[string]string{"value": "300", "ctrl": "0"}))
		defender[0] = standing(0)
		defender[300] = cns.StateDef{Number: 300, Type: cns.StateTypeStanding}
	})
	s.step()
	if got := s.ctx(match.SideP2); got.Ctrl {
		t.Error("the control of the one named is kept, want ctrl = 0 written for it")
	}
	if !s.ctx(match.SideP1).Ctrl {
		t.Error("the control of the runner changed")
	}
}

// bytecode.go:5200-5203, 5217-5218: continue replaces the stop, so continue = 0 ends the run of the runner even
// for another.
func TestTick_ChangeStateForAnother_ContinueZeroStopsTheRunner(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			changeStateOf("ChangeState", "Time = 0", map[string]string{"value": "300", "continue": "0"}),
			recordVar("3", "1", "Time = 0"))
		defender[0] = standing(0)
		defender[300] = standing(300)
	})
	s.step()
	if got := s.ctx(match.SideP2).StateNo; got != 300 {
		t.Errorf("the one named is in state %d, want 300", got)
	}
	if got := s.ctx(match.SideP1).Vars[3]; got != 0 {
		t.Errorf("the controller after continue = 0 ran: var(3) = %v", got)
	}
}

// bytecode.go:5200, 5217-5218: oneself, the run goes on only with continue = 1.
func TestTick_ChangeStateOnOneself_ContinueOneGoesOn(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			ctrlWith("ChangeState", "Time = 0", map[string]string{"value": "300", "continue": "1"}),
			recordVar("3", "1", "Time = 0"))
		attacker[300] = standing(300)
		defender[0] = standing(0)
	})
	s.step()
	runner := s.ctx(match.SideP1)
	if runner.StateNo != 300 || runner.Vars[3] != 1 {
		t.Errorf("state %d and var(3) = %v, want 300 and 1: the controllers after continue = 1 run", runner.StateNo, runner.Vars[3])
	}
}

// An id nobody has: the controller does nothing and does not stop the run (bytecode.go:5197-5200 and 4858-4874).
func TestTick_ChangeStateForNobody_DoesNothing(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			ctrlWith("ChangeState", "Time = 0", map[string]string{"redirectid": "9999", "value": "300"}),
			ctrlWith("SelfState", "Time = 0", map[string]string{"redirectid": "9999", "value": "300"}),
			recordVar("3", "1", "Time = 0"))
		attacker[300] = standing(300)
		defender[0] = standing(0)
		defender[300] = standing(300)
	})
	res := s.step()
	if s.ctx(match.SideP1).StateNo != 200 || s.ctx(match.SideP2).StateNo != 0 {
		t.Errorf("states %d and %d, want 200 and 0", s.ctx(match.SideP1).StateNo, s.ctx(match.SideP2).StateNo)
	}
	if s.ctx(match.SideP1).Vars[3] != 1 {
		t.Error("the controller after the one naming nobody did not run")
	}
	if len(res.Warnings[0]) != 2 {
		t.Errorf("warnings %v, want one for each id nobody has", res.Warnings[0])
	}
}

// The one named acted before the runner in the tick: its state changes now and is entered at its next turn.
func TestTick_ChangeStateForAnother_TheOneNamedActedBefore(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200)
		attacker[300] = standing(300, recordVar("5", "StateNo"))
		defender[0] = standing(0,
			changeStateOf("ChangeState", "Time = 0", map[string]string{"value": "300"}),
			recordVar("3", "1", "Time = 0"))
	})
	s.step()
	named := s.ctx(match.SideP1)
	if named.StateNo != 300 || named.Vars[5] != 0 {
		t.Errorf("the one named is in state %d having run it %v, want 300, not run yet", named.StateNo, named.Vars[5])
	}
	if s.ctx(match.SideP2).StateNo != 0 || s.ctx(match.SideP2).Vars[3] != 1 {
		t.Error("the runner changed state, or did not run its next controller")
	}
	s.step()
	if got := s.ctx(match.SideP1).Vars[5]; got != 300 {
		t.Errorf("state 300 ran at the next turn of the one named: var(5) = %v, want 300", got)
	}
}

// bytecode.go:5240-5254, char.go:6759-6760, 6762-6771: ChangeState looks the number up in the file of the owner of
// the states the one named runs, SelfState in its own file or in the one of readplayerid.
func TestTick_StateOfAnother_IsLookedUpInTheFileOfItsOwner(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			changeStateOf("SelfState", "Time = 0", map[string]string{"value": "400", "readplayerid": "ID"}),
			changeStateOf("ChangeState", "Time = 1", map[string]string{"value": "401"}),
			changeStateOf("SelfState", "Time = 2", map[string]string{"value": "500"}))
		attacker[400] = standing(400, recordVar("5", "1"))
		attacker[401] = standing(401, recordVar("6", "1"))
		defender[0] = standing(0)
		defender[500] = standing(500, recordVar("7", "1"))
	})
	s.step()
	named := s.ctx(match.SideP2)
	if named.StateNo != 400 || !named.InOpponentStates || named.Vars[5] != 1 {
		t.Errorf("readplayerid: state %d, in the states of another %v, var(5) = %v, want 400, true, 1", named.StateNo, named.InOpponentStates, named.Vars[5])
	}
	res := s.step()
	named = s.ctx(match.SideP2)
	if named.StateNo != 401 || !named.InOpponentStates || named.Vars[6] != 1 {
		t.Errorf("ChangeState in the file of the owner: state %d, in the states of another %v, var(6) = %v, want 401, true, 1", named.StateNo, named.InOpponentStates, named.Vars[6])
	}
	if warnedInvalidState(res.Warnings[0]) {
		t.Errorf("warnings %v: state 401 is in the file of the owner", res.Warnings[0])
	}
	res = s.step()
	named = s.ctx(match.SideP2)
	if named.StateNo != 500 || named.InOpponentStates || named.Vars[7] != 1 {
		t.Errorf("SelfState: state %d, in the states of another %v, var(7) = %v, want 500, false, 1", named.StateNo, named.InOpponentStates, named.Vars[7])
	}
	if warnedInvalidState(res.Warnings[0]) {
		t.Errorf("warnings %v: state 500 is in its own file", res.Warnings[0])
	}
}

func warnedInvalidState(warnings []string) bool {
	for _, w := range warnings {
		if strings.Contains(w, "invalid state") {
			return true
		}
	}
	return false
}

// helperScenario is a helper of player 2 (id 5), in state 1000 of player 2's file, made on the first tick. Player 1's file
// has the states 1001 and 2000, player 2's the states 1001, 1002 and 2001, so that the file a state is read in shows in
// which variable it writes.
func helperScenario(t *testing.T, helperStates map[int]cns.StateDef, attackerExtra ...cns.Controller) *hitScenario {
	t.Helper()
	return helperScenarioAt(t, "0, 0", helperStates, attackerExtra...)
}

// helperScenarioAt is helperScenario with the helper made at pos from player 2.
func helperScenarioAt(t *testing.T, pos string, helperStates map[int]cns.StateDef, attackerExtra ...cns.Controller) *hitScenario {
	t.Helper()
	return newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200, attackerExtra...)
		attacker[1001] = standing(1001, recordVar("6", "1"))
		attacker[2000] = standing(2000, recordVar("7", "1"), ctrlWith("SelfState", "Time = 1", map[string]string{"value": "1002"}))
		defender[0] = standing(0, ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000", "pos": pos}))
		defender[1001] = standing(1001, recordVar("8", "1"))
		defender[1002] = standing(1002, recordVar("9", "1"))
		for number, def := range helperStates {
			defender[number] = def
		}
	})
}

// v1.0.0, char.go:6762-6771: a SelfState without readplayerid goes to the file of the player of the fighter, whose own
// file a helper runs: it is not in the states of another.
func TestTick_SelfStateOfAHelper_StaysInTheFileOfItsPlayer(t *testing.T) {
	s := helperScenario(t, map[int]cns.StateDef{
		1000: standing(1000, ctrlWith("SelfState", "Time = 1", map[string]string{"value": "1001"})),
	})
	for range 4 {
		s.step()
	}
	helper := s.runtimes[1].Helpers[0].Context
	if helper.StateNo != 1001 || helper.InOpponentStates || helper.Vars[8] != 1 || helper.Vars[6] != 0 {
		t.Errorf("state %d, in the states of another %v, var(8) = %v, var(6) = %v, want 1001, false, 1, 0 (file of player 2)", helper.StateNo, helper.InOpponentStates, helper.Vars[8], helper.Vars[6])
	}
}

// A SelfState brings a helper back from the states of player 1 to its own file.
func TestTick_SelfStateOfAHelper_BringsItBackFromTheStatesOfAnotherPlayer(t *testing.T) {
	s := helperScenario(t, map[int]cns.StateDef{
		1000: standing(1000, ctrlWith("SelfState", "Time = 1", map[string]string{"value": "2000", "readplayerid": "enemynear, ID"})),
	})
	for range 6 {
		s.step()
	}
	helper := s.runtimes[1].Helpers[0].Context
	if helper.Vars[7] != 1 {
		t.Fatalf("the helper did not run state 2000 of player 1: var(7) = %v", helper.Vars[7])
	}
	if helper.StateNo != 1002 || helper.InOpponentStates || helper.Vars[9] != 1 {
		t.Errorf("state %d, in the states of another %v, var(9) = %v, want 1002, false, 1", helper.StateNo, helper.InOpponentStates, helper.Vars[9])
	}
}

// A player names the helper of the enemy: the helper goes to the file of its own player.
func TestTick_SelfStateForAnotherPlayersHelper_GoesToTheFileOfItsPlayer(t *testing.T) {
	s := helperScenario(t, map[int]cns.StateDef{1000: standing(1000)},
		ctrlWith("SelfState", "Time = 2", map[string]string{"value": "1001", "redirectid": "enemy, helper(5), ID"}))
	for range 4 {
		s.step()
	}
	helper := s.runtimes[1].Helpers[0].Context
	if helper.StateNo != 1001 || helper.InOpponentStates || helper.Vars[8] != 1 || helper.Vars[6] != 0 {
		t.Errorf("state %d, in the states of another %v, var(8) = %v, var(6) = %v, want 1001, false, 1, 0", helper.StateNo, helper.InOpponentStates, helper.Vars[8], helper.Vars[6])
	}
}

// readplayerid names the player of the helper itself: its own file.
func TestTick_SelfStateOfAHelper_ReadPlayerIDOfItsOwnPlayer(t *testing.T) {
	s := helperScenario(t, map[int]cns.StateDef{
		1000: standing(1000, ctrlWith("SelfState", "Time = 1", map[string]string{"value": "1001", "readplayerid": "root, ID"})),
	})
	for range 4 {
		s.step()
	}
	helper := s.runtimes[1].Helpers[0].Context
	if helper.StateNo != 1001 || helper.InOpponentStates || helper.Vars[8] != 1 {
		t.Errorf("state %d, in the states of another %v, var(8) = %v, want 1001, false, 1", helper.StateNo, helper.InOpponentStates, helper.Vars[8])
	}
}
