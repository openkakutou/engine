package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// shadowScenario is a player whose helper 5 runs ctrls, the player's idle state doing nothing but making it. The enemy
// stands in front of it, hit, so that it may be a target.
func shadowScenario(t *testing.T, ctrls ...cns.Controller) *hitScenario {
	t.Helper()
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200, ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000", "pos": "-200, 0"}))
		attacker[1000] = standing(1000, ctrls...)
		beaten := standing(0)
		beaten.MoveType = "H"
		defender[0] = beaten
	})
	return s
}

// bytecode.go:14906-14927 and 9963-10003 of v1.0.0: what the shadow hits becomes the target of its owner, who throws it
// up; the owner counts the target from then on, and the target knows who holds it.
func TestTick_TargetAddForThePlayer_TheTargetIsItsOwn(t *testing.T) {
	s := shadowScenario(t,
		ctrlWith("TargetAdd", "Time = 1", map[string]string{"redirectid": "root, ID", "playerid": "enemynear, ID"}),
		ctrlWith("TargetVelSet", "Time = 1", map[string]string{"redirectid": "root, ID", "y": "0 - Time * 9"}),
		ctrlWith("HitAdd", "Time = 1", map[string]string{"redirectid": "root, ID", "value": "2"}))
	s.step()
	s.step()
	for range 2 {
		s.step()
	}
	owner, target := &s.runtimes[0].Context, &s.runtimes[1].Context
	if len(owner.Targets) != 1 || owner.Targets[0].Slot != 1 {
		t.Errorf("targets of the player %v, want the enemy", owner.Targets)
	}
	if len(target.TargetedBy) != 1 || target.TargetedBy[0].Slot != 0 || target.TargetedBy[0].Serial != 0 {
		t.Errorf("the enemy is held by %v, want the player alone", target.TargetedBy)
	}
	if got := s.state.Fighters[1].Velocity.Y; got != 9 {
		t.Errorf("speed of the target %v, want 9 up: Time is the shadow's", got)
	}
	if owner.HitCount != 2 || target.ReceivedHits != 2 {
		t.Errorf("hits %d given, %d received, want 2 and 2", owner.HitCount, target.ReceivedHits)
	}
	if shadow := s.runtimes[0].Helpers[0].Context; len(shadow.Targets) != 0 || shadow.HitCount != 0 {
		t.Errorf("the shadow has targets %v and %d hits, want none", shadow.Targets, shadow.HitCount)
	}
}

// A fighter reaches the target it adds in the same tick.
func TestTick_TargetAddThenActOnIt(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			ctrlWith("TargetAdd", "Time = 0", map[string]string{"playerid": "enemynear, ID"}),
			ctrlWith("TargetLifeAdd", "Time = 0 && NumTarget = 1", map[string]string{"value": "-30", "absolute": "1"}),
			ctrlWith("TargetAdd", "Time = 0", map[string]string{"playerid": "999"}))
		beaten := standing(0)
		beaten.MoveType = "H"
		defender[0] = beaten
	})
	res := s.step()
	if got := s.state.Fighters[1].Health; got != 970 {
		t.Errorf("life of the target %d, want 970", got)
	}
	if n := len(res.Warnings[0]); n != 1 {
		t.Errorf("%d warnings %v, want one for the id nobody has", n, res.Warnings)
	}
}

// bytecode.go:12475-12492: the red life of the one named changes, not that of the fighter.
func TestTick_LifeAddForAnother(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			ctrlWith("LifeAdd", "Time = 0", map[string]string{"redirectid": "enemynear, ID", "value": "-100", "absolute": "1"}),
			ctrlWith("RedLifeAdd", "Time = 0", map[string]string{"redirectid": "enemynear, ID", "value": "-40", "absolute": "1"}))
		defender[0] = standing(0)
	})
	s.step()
	if got := s.state.Fighters[1].Health; got != 900 {
		t.Errorf("life of the enemy %d, want 900", got)
	}
	if got := s.runtimes[1].Context.RedLife; got != 960 {
		t.Errorf("red life of the enemy %d, want 960", got)
	}
	if s.state.Fighters[0].Health != 1000 || s.runtimes[0].Context.RedLife != 1000 {
		t.Errorf("the fighter has %d life and %d red life, want 1000 and 1000", s.state.Fighters[0].Health, s.runtimes[0].Context.RedLife)
	}
}

// A redirected or late TargetScoreAdd gives its points as one that runs at once does (v1.0.0, char.go:8505-8514).
func TestTick_TargetScoreAddAtTheEndOfTheTurn(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			ctrlWith("TargetAdd", "Time = 0", map[string]string{"playerid": "enemynear, ID"}),
			ctrlWith("TargetScoreAdd", "Time = 0", map[string]string{"value": "7"}))
		beaten := standing(0)
		beaten.MoveType = "H"
		defender[0] = beaten
	})
	s.step()
	if got := s.state.Score; got[0]+got[1] != 7 {
		t.Errorf("points %v, want 7 for one side", got)
	}
}

// A fighter may be its own target: its turn goes on as it was, with what the controller changed.
func TestTick_AFighterItsOwnTarget(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		hurt := standing(200,
			ctrlWith("VarAdd", "1", map[string]string{"v": "1", "value": "1"}),
			ctrlWith("TargetAdd", "Time = 0", map[string]string{"playerid": "ID"}),
			ctrlWith("TargetLifeAdd", "Time > 0", map[string]string{"value": "-10", "absolute": "1"}))
		hurt.MoveType = "H"
		attacker[200] = hurt
		defender[0] = standing(0)
	})
	for range 4 {
		s.step()
	}
	own := &s.runtimes[0].Context
	if own.Vars[1] != 4 || own.Health != 970 {
		t.Errorf("after 4 ticks var(1) = %v and life %d, want 4 and 970", own.Vars[1], own.Health)
	}
}

func TestTick_AnInfiniteValueForAnother(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			ctrlWith("LifeAdd", "Time = 0", map[string]string{"redirectid": "enemynear, ID", "value": "-Exp(1000)", "absolute": "1"}))
		defender[0] = standing(0)
	})
	s.step()
	if got := s.state.Fighters[1].Health; got != 0 {
		t.Errorf("life %d, want 0", got)
	}
}

// A variable written in another fighter is the fighter's own for its turn, whether it has acted yet or not, and whoever
// wrote it reads it at once (bytecode.go:2402-2405, v1.0.0).
func TestTick_AVariableWrittenInAnotherFighter_IsReadByItBeforeAndAfterItsTurn(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			recordVar("10", "enemynear, var(11) := 7"),
			recordVar("12", "enemynear, var(11)"))
		defender[0] = standing(0,
			recordVar("10", "var(11)"),
			recordVar("12", "enemynear, var(14) := 9"),
			recordVar("13", "enemynear, var(14)"))
	})
	s.step()
	p1, p2 := &s.runtimes[0].Context, &s.runtimes[1].Context
	if p2.Vars[11] != 7 || p2.Vars[10] != 7 {
		t.Errorf("var(11) of the enemy %d, read by it before its turn %d, want 7 and 7", p2.Vars[11], p2.Vars[10])
	}
	if p1.Vars[12] != 7 {
		t.Errorf("the writer read var(11) of the enemy as %d, want 7", p1.Vars[12])
	}
	if p1.Vars[14] != 9 || p2.Vars[13] != 9 {
		t.Errorf("var(14) of the fighter that had acted %d, read by the writer %d, want 9 and 9", p1.Vars[14], p2.Vars[13])
	}
}

// The next tick shows what a write left, in the copy every fighter holds of the other.
func TestTick_AVariableWrittenInAnotherFighter_IsReadByTheOthersTheNextTick(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200, recordVar("10", "enemynear, var(11) := 7"), recordVar("12", "enemynear, var(14)"))
		defender[0] = standing(0, recordVar("12", "enemynear, var(10)"), recordVar("14", "9"))
	})
	s.step()
	s.step()
	if got := s.runtimes[0].Context.Vars[12]; got != 9 {
		t.Errorf("the first fighter read var(14) of the second as %d, want the 9 it had written", got)
	}
	if got := s.runtimes[1].Context.Vars[12]; got != 7 {
		t.Errorf("the second fighter read var(10) of the first as %d, want 7", got)
	}
}

// An operation that waits for the end of the turn takes the parameters it was given as it was written, before or after a
// write made at once; the write is in the fighter by the time it runs.
func TestTick_AWriteAtOnceAndAnOperationThatWaits_KeepTheOrderOfTheController(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		take := map[string]string{"value": "0 - enemynear, var(12)", "absolute": "1", "redirectid": "enemynear, ID"}
		attacker[200] = standing(200,
			ctrlWith("LifeAdd", "1", take),
			recordVar("21", "enemynear, var(12) := 5"),
			ctrlWith("LifeAdd", "1", take))
		defender[0] = standing(0)
	})
	s.step()
	if got := s.state.Fighters[1].Health; got != 995 {
		t.Errorf("life of the enemy %d, want 995: nothing taken before the write, 5 after", got)
	}
}

// A trigger that writes in another is run once a tick, with the comparison of the readings built too.
func TestTick_AWriteInATrigger_IsMadeOnceATick(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200, recordVar("20", "enemynear, var(11) := enemynear, var(11) + 1"))
		defender[0] = standing(0)
	})
	for range 3 {
		s.step()
	}
	if got := s.runtimes[1].Context.Vars[11]; got != 3 {
		t.Errorf("var(11) of the enemy after three ticks %d, want 3", got)
	}
}

// What the turn wrote in the target it holds is neither lost nor taken back when the target is given back, whichever
// came first.
func TestTick_AVariableWrittenInATargetOfTheTurn_SurvivesItsGivingBack(t *testing.T) {
	for _, tt := range []struct {
		name  string
		order []string
	}{{"write then act", []string{"write", "act"}}, {"act then write", []string{"act", "write"}}, {"write only", []string{"write"}}} {
		t.Run(tt.name, func(t *testing.T) {
			ctrls := []cns.Controller{ctrlWith("TargetAdd", "Time = 0", map[string]string{"playerid": "enemynear, ID"})}
			for _, step := range tt.order {
				if step == "write" {
					ctrls = append(ctrls, recordVar("20", "enemynear, var(11) := 7"))
				} else {
					ctrls = append(ctrls, ctrlWith("TargetLifeAdd", "Time = 0", map[string]string{"value": "-30", "absolute": "1"}))
				}
			}
			s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
				attacker[200] = standing(200, ctrls...)
				beaten := standing(0)
				beaten.MoveType = "H"
				defender[0] = beaten
			})
			s.step()
			if got := s.runtimes[1].Context.Vars[11]; got != 7 {
				t.Errorf("var(11) of the target %d, want 7", got)
			}
			if got, want := s.state.Fighters[1].Health, 1000-30*(len(tt.order)-1); got != want {
				t.Errorf("life of the target %d, want %d", got, want)
			}
		})
	}
}

// The match handed to Tick stays as it was: a write in another fighter is in the match that comes out.
func TestTick_AWriteInAnotherFighter_LeavesTheMatchHandedInAsItWas(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			recordVar("20", "enemynear, var(11) := 7"), recordVar("21", "enemynear, var(100) := 4"), recordVar("22", "enemynear, fvar(2) := 1.5"))
		defender[0] = standing(0)
	})
	handedIn := s.runtimes
	first := s.step()
	again, err := Tick(s.state, s.programs, handedIn, s.in, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	if handedIn[1].Context.Vars[11] != 0 || handedIn[1].Context.FVars[2] != 0 || len(handedIn[1].Context.ExtraVars) != 0 {
		t.Errorf("the enemy handed in has var(11) %d, fvar(2) %v, %d extra variables, want none written", handedIn[1].Context.Vars[11], handedIn[1].Context.FVars[2], len(handedIn[1].Context.ExtraVars))
	}
	for _, res := range []TickResult{first, again} {
		got := res.Fighters[1].Context
		if got.Vars[11] != 7 || got.FVars[2] != 1.5 || extraVar(&got, 100) != 4 {
			t.Errorf("the enemy has var(11) %d, fvar(2) %v, var(100) %d, want 7, 1.5 and 4", got.Vars[11], got.FVars[2], extraVar(&got, 100))
		}
	}
}

// extraVar is var(idx) past the slots a fighter has.
func extraVar(ctx *evaluator.Context, idx int) int {
	v, err := ctx.VarValue("var", idx)
	if err != nil {
		return -1
	}
	return v.Int()
}

// A fighter that writes in itself through a redirection writes where it stands. A player has no root: it writes nothing there.
func TestTick_AFighterWritingInItselfThroughARedirection_WritesInItsOwnTurn(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			recordVar("20", "root, var(31) := 3"),
			recordVar("21", "playerid(ID), var(32) := 4"),
			recordVar("22", "var(31) + var(32)"))
		defender[0] = standing(0)
	})
	s.step()
	if got := s.runtimes[0].Context.Vars; got[31] != 0 || got[32] != 4 || got[22] != 4 {
		t.Errorf("var(31) = %d, var(32) = %d, var(22) = %d, want 0, 4 and 4", got[31], got[32], got[22])
	}
}
