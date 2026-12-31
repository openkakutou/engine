package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// A fighter reads the version of the character whose states it runs only while it runs them: v1.0.0's stWgi is the
// owner of the states at minus 0 and the fighter's own anywhere else (char.go:3679-3685). minus is 1 after actionRun,
// 2 after actionFinish and 3 after update (char.go:12191, 12254, 12472), where the commands, the hit checks, the
// pushes and what another controller does to the fighter happen, so the fighter's own version counts there.

// versionsScenario has the fighter of side target a MUGEN 1.0 character that runs the states of its opponent, an
// Ikemen GO one, as a throw sends it, and that opponent run the controller in its state, which acts on the target.
// The target has acted before it in the tick or not, according to its side.
func versionsScenario(t *testing.T, target match.Side, runs cns.Controller) *hitScenario {
	t.Helper()
	owner := match.SideP2
	if target == match.SideP2 {
		owner = match.SideP1
	}
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		states := [2]map[int]cns.StateDef{match.SideP1: attacker, match.SideP2: defender}[owner]
		states[0], states[200], states[1] = standing(0), standing(200), standing(1)
		if owner == match.SideP1 {
			states[200] = standing(200, runs)
		} else {
			states[0] = standing(0, runs)
		}
	})
	s.programs[owner].IkemenVersion = [3]uint16{1, 0, 0}
	s.runtimes[owner].Context.IkemenChar = true
	s.runtimes[owner].Context.MugenVersion = [2]int{1, 1}
	takeStatesOf(&s.runtimes[target].Context, s.programs[owner], int(owner))
	return s
}

// LifeAdd without kill leaves one life, to a fighter that has none only in a MUGEN character's version (lifeAdd,
// char.go:8721-8727): the one it is added to, in its own version, not in its owner's states'.
func TestTick_LifeAddOnAnotherReadsItsOwnVersionNotTheOneOfTheStatesItRuns(t *testing.T) {
	for _, target := range []match.Side{match.SideP1, match.SideP2} {
		lifeAdd := ctrlWith("LifeAdd", "Time = 0", map[string]string{"value": "-5", "kill": "0", "redirectid": "enemynear, ID"})
		s := versionsScenario(t, target, lifeAdd)
		s.state.Fighters[target].Health = 0
		s.step()
		if got := s.ctx(target).Health; got != 1 {
			t.Errorf("side %v: a MUGEN fighter with no life in an Ikemen GO character's states has %d life after a LifeAdd without kill, want 1", target, got)
		}
	}
}

// A state another gives a fighter in a hit pause keeps its counters in a MUGEN character's version (stateChange1,
// char.go:6654-6662): the fighter's own, not that of the states it runs.
func TestTick_AStateGivenByAnotherKeepsTheCountersByTheVersionOfTheFighterItself(t *testing.T) {
	for _, target := range []match.Side{match.SideP1, match.SideP2} {
		s := versionsScenario(t, target, changeStateOf("ChangeState", "Time = 0", map[string]string{"value": "1"}))
		before := s.ctx(target).StateNo
		s.runtimes[target].HitPause, s.runtimes[target].Context.HitPauseTime = 5, 5
		s.runtimes[target].Context.Persistent[0] = 3
		s.step()
		got := s.ctx(target)
		if got.PrevStateNo != before || got.StateNo != 1 {
			t.Fatalf("side %v: the fighter went from state %d to %d, want %d to 1: the test shows nothing", target, got.PrevStateNo, got.StateNo, before)
		}
		if got.Persistent[0] != 3 {
			t.Errorf("side %v: a MUGEN fighter in a hit pause in an Ikemen GO character's states has a persistent counter of %d after a state another gave it, want 3 (carried)", target, got.Persistent[0])
		}
	}
}

// What v1.0.0 reads in the turn of the fighter, minus 0, the engine reads after it: the owner of the states counts there
// (checkCornerPush in posUpdate, char.go:9746, 12029; the guard times in the HitDef controller, char.go:880, bytecode.go:7997).
func TestCheckCornerPush_AFighterInIkemenGOStatesWaitsForTheShakeWhateverItsOwnVersion(t *testing.T) {
	getter := &evaluator.Context{ScreenBound: true}
	getter.MoveType, getter.GetHit.HitShakeTime = 'H', 3
	getter.Position.X = 1000
	push := func(c *evaluator.Context) float64 {
		dist, _ := checkCornerPush(c, []*evaluator.Context{getter}, [2]float64{-100, 100}, false)
		return dist
	}
	own := &evaluator.Context{CornerVelOff: 5, CornerVelMul: 0.7}
	if got := push(own); got != 5 {
		t.Fatalf("a MUGEN fighter is pushed by %v while the one it hit shakes, want 5: the test shows nothing", got)
	}
	thrown := &evaluator.Context{CornerVelOff: 5, CornerVelMul: 0.7, InOpponentStates: true,
		StateOwnerCharacter: evaluator.OwnerCharacter{IkemenChar: true}}
	if got := push(thrown); got != 0 {
		t.Errorf("a MUGEN fighter in the states of an Ikemen GO character is pushed by %v while the one it hit shakes, want 0", got)
	}
}

func TestSetGuardTimes_AFighterInIkemenGOStatesGetsTheGuardTimesOfAnIkemenGOCharacter(t *testing.T) {
	params := combat.HitDefParams{GuardHitTime: -1, GuardSlideTime: -1, GroundSlideTime: 7, GroundHitTime: 12}
	thrown := evaluator.Context{InOpponentStates: true, StateOwnerCharacter: evaluator.OwnerCharacter{IkemenChar: true}}
	setGuardTimes(&params, &thrown)
	if params.GuardHitTime != 12 || params.GuardSlideTime != -1 {
		t.Errorf("guard.hittime %d, guard.slidetime %d; want 12 and -1 (an Ikemen GO character's)", params.GuardHitTime, params.GuardSlideTime)
	}
}
