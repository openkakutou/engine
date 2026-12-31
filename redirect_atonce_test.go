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

// A TargetScoreAdd gives its points for the side of its target (v1.0.0, char.go:8505-8514).
func TestTick_TargetScoreAdd_GivesItsPointsToTheSideOfTheTarget(t *testing.T) {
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

// The next tick reads what a write in another fighter left.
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

// A controller for another takes the parameters as they stand when it runs, before or after a write in the fighter it
// names.
func TestTick_AWriteAndALifeAddForAnother_KeepTheOrderOfTheController(t *testing.T) {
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

// What the turn wrote in the target it holds stays, whichever came first.
func TestTick_AVariableWrittenInATargetOfTheTurn_StaysWhateverCameFirst(t *testing.T) {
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

// probe-act, scenario 1 (v1.0.0 writes 10001): a helper's TargetAdd for its root counts the target at once.
func TestTick_ShadowTargetAddForTheRoot_TheRootCountsItAtOnce(t *testing.T) {
	s := shadowScenario(t,
		ctrlWith("TargetAdd", "1", map[string]string{"redirectid": "root, ID", "playerid": "enemynear, ID"}),
		recordVar("5", "root, NumTarget"))
	s.step()
	shadow := s.runtimes[0].Helpers[0].Context
	if shadow.Vars[5] != 1 {
		t.Errorf("root, NumTarget read %d in the same turn, want 1", shadow.Vars[5])
	}
	if len(shadow.Targets) != 0 {
		t.Errorf("the shadow has targets %v, want none: the root holds it", shadow.Targets)
	}
}

// probe-act, scenario 2 (v1.0.0 writes 20001): the state a helper gives the target of its root is the target's state
// for the controllers that follow.
func TestTick_ShadowTargetStateForTheRoot_TheTargetIsReadInTheNewState(t *testing.T) {
	s := shadowScenario(t,
		ctrlWith("TargetAdd", "1", map[string]string{"redirectid": "root, ID", "playerid": "enemynear, ID"}),
		ctrlWith("TargetState", "1", map[string]string{"redirectid": "root, ID", "value": "1500"}),
		recordVar("5", "enemynear, StateNo"))
	s.programs[0].States[1500] = standing(1500)
	s.step()
	if got := s.runtimes[0].Helpers[0].Context.Vars[5]; got != 1500 {
		t.Errorf("enemynear, StateNo read %d, want 1500", got)
	}
}

// probe-act, scenario 3 (v1.0.0 writes 30003): the life taken from the one named is read at once, and the fighter keeps
// its own.
func TestTick_LifeAddForAnother_IsReadAtOnce(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			recordVar("1", "enemynear, Life"),
			ctrlWith("LifeAdd", "1", map[string]string{"redirectid": "enemynear, ID", "value": "-3", "absolute": "1"}),
			recordVar("2", "enemynear, Life"))
		defender[0] = standing(0)
	})
	s.step()
	own := s.runtimes[0].Context
	if own.Vars[1] != 1000 || own.Vars[2] != 997 || own.Health != 1000 {
		t.Errorf("enemynear, Life read %d then %d and the fighter has %d, want 1000, 997 and 1000", own.Vars[1], own.Vars[2], own.Health)
	}
}

// probe-act, scenario 4 (v1.0.0 writes 40000): noscore given to the enemy counts for the next ScoreAdd of the same turn.
func TestTick_NoScoreGivenToAnother_StopsItsScoreAddOfTheSameTurn(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			ctrlWith("AssertSpecial", "1", map[string]string{"flag": "noscore", "redirectid": "enemynear, ID"}),
			ctrlWith("ScoreAdd", "1", map[string]string{"redirectid": "enemynear, ID", "value": "7"}),
			recordVar("1", "enemynear, IsAsserted(noscore)"))
		defender[0] = standing(0)
	})
	s.step()
	if got := s.state.Score; got[0]+got[1] != 0 {
		t.Errorf("points %v, want none: noscore stops them", got)
	}
	if got := s.runtimes[0].Context.Vars[1]; got != 1 {
		t.Errorf("enemynear, IsAsserted(noscore) read %d, want 1", got)
	}
}

// probe-act, scenario 7 (v1.0.0 writes 70100): a helper made in the turn is the one a LifeAdd names, and its life is
// read changed.
func TestTick_LifeAddForAHelperMadeInTheTurn_IsReadAtOnce(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			ctrlWith("Helper", "Time = 0", map[string]string{"id": "994", "stateno": "2994", "pos": "-200, 0"}),
			ctrlWith("LifeAdd", "Time = 0", map[string]string{"redirectid": "Helper(994), ID", "value": "-100", "absolute": "1"}),
			recordVar("1", "Helper(994), Life", "Time = 0"))
		attacker[2994] = standing(2994)
		defender[0] = standing(0)
	})
	s.step()
	own := s.runtimes[0].Context
	if own.Vars[1] != 900 || own.Health != 1000 {
		t.Errorf("Helper(994), Life read %d and the fighter has %d, want 900 and 1000", own.Vars[1], own.Health)
	}
}

// The random number a controller of the one named draws is the match's: the next draw of the runner follows it.
func TestTick_RedirectedTargetDrop_MovesTheSeedOfTheRunner(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = hitTarget(200,
			ctrlWith("TargetAdd", "Time = 0", map[string]string{"redirectid": "enemynear, ID", "playerid": "ID"}),
			ctrlWith("TargetDrop", "Time = 0", map[string]string{"redirectid": "enemynear, ID", "excludeid": "5", "keepone": "1"}))
		defender[0] = standing(0)
	})
	s.runtimes[0].Context.GetHit.HitID = 5
	s.state.RandSeed = 1234
	s.step()
	if got := s.runtimes[0].Context.RandSeed; got != s.state.RandSeed || got == 1234 {
		t.Errorf("seed of the runner %d, of the match %d, want the same, moved from 1234", got, s.state.RandSeed)
	}
}

// v1.0.0, char.go:9895-9907: a TargetAdd of a fighter that is a target already still notes the holder, last, with the
// juggle points it had.
func TestTick_TargetAddOfATarget_NotesTheHolderLastWithItsJugglePoints(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200, ctrlWith("TargetAdd", "Time = 0", map[string]string{"playerid": "enemynear, ID"}))
		defender[0] = hitTarget(0)
	})
	holder := evaluator.TargetRef{Slot: 0}
	other := evaluator.TargetRef{Slot: 1, Serial: 9}
	s.runtimes[0].Context.Targets = []evaluator.TargetRef{{Slot: 1}}
	s.runtimes[1].Context.TargetedBy = []evaluator.TargetedBy{{TargetRef: holder, Juggle: 7}, {TargetRef: other, Juggle: 2}}
	s.step()
	got := s.runtimes[1].Context.TargetedBy
	want := []evaluator.TargetedBy{{TargetRef: other, Juggle: 2}, {TargetRef: holder, Juggle: 7}}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("the enemy is held by %v, want %v", got, want)
	}
}

// An AssertSpecial for the helper made in the turn is there, and the fighter that gave it has no flag of its own.
func TestTick_AssertSpecialForAnother_LeavesTheGiverAlone(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			ctrlWith("AssertSpecial", "1", map[string]string{"flag": "nowalk", "redirectid": "enemynear, ID"}))
		defender[0] = standing(0)
	})
	s.step()
	if s.runtimes[0].Context.Asserted.Has("nowalk") || !s.runtimes[1].Context.Asserted.Has("nowalk") {
		t.Errorf("flag of the giver %v, of the enemy %v, want the enemy's only", s.runtimes[0].Context.Asserted.Has("nowalk"), s.runtimes[1].Context.Asserted.Has("nowalk"))
	}
}

// probe-act, scenario 10 (v1.0.0, powerOwner, char.go:5486-5495): a helper's PowerAdd and PowerSet change the power of
// its player, which the player reads at once.
func TestTick_ShadowPowerChanges_TheRootReadsThemAtOnce(t *testing.T) {
	s := shadowScenario(t,
		recordVar("1", "root, Power"),
		ctrlWith("PowerAdd", "1", map[string]string{"value": "50"}),
		recordVar("2", "root, Power"),
		ctrlWith("PowerSet", "1", map[string]string{"value": "77"}),
		recordVar("3", "root, Power"),
		recordVar("4", "Power"))
	s.step()
	shadow := s.runtimes[0].Helpers[0].Context
	if shadow.Vars[1] != 0 || shadow.Vars[2] != 50 || shadow.Vars[3] != 77 || shadow.Vars[4] != 77 {
		t.Errorf("root, Power read %d, %d, %d and Power %d, want 0, 50, 77 and 77", shadow.Vars[1], shadow.Vars[2], shadow.Vars[3], shadow.Vars[4])
	}
	if got := s.runtimes[0].Context.Power; got != 77 {
		t.Errorf("power of the player %d, want 77", got)
	}
}

// A power the player adds is the power of its helper, made in the same turn or not.
func TestTick_PowerAddOfThePlayer_IsReadByItsHelperAtOnce(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000", "pos": "-200, 0"}),
			ctrlWith("PowerAdd", "Time = 0", map[string]string{"value": "40"}),
			recordVar("1", "Helper(5), Power", "Time = 0"))
		attacker[1000] = standing(1000)
		defender[0] = standing(0)
	})
	s.step()
	if got := s.runtimes[0].Context.Vars[1]; got != 40 {
		t.Errorf("Helper(5), Power read %d, want 40", got)
	}
}

// probe-act, scenario 11 (v1.0.0, char.go:7521-7553, fightscreen.go:6059-6063): the hits a helper adds are counted for
// the side at once, so its player reads them.
func TestTick_ShadowHitAdd_TheRootReadsTheComboAtOnce(t *testing.T) {
	s := shadowScenario(t,
		recordVar("1", "root, ComboCount"),
		ctrlWith("HitAdd", "1", map[string]string{"value": "2"}),
		recordVar("2", "root, ComboCount"),
		recordVar("3", "ComboCount"))
	s.step()
	shadow := s.runtimes[0].Helpers[0].Context
	if shadow.Vars[1] != 0 || shadow.Vars[2] != 2 || shadow.Vars[3] != 2 {
		t.Errorf("root, ComboCount read %d then %d and ComboCount %d, want 0, 2 and 2", shadow.Vars[1], shadow.Vars[2], shadow.Vars[3])
	}
	if got := s.runtimes[0].Context.ComboCount; got != 2 {
		t.Errorf("combo of the player %d, want 2", got)
	}
}

// char.go:6162-6177 reads sys.chars, which newHelper appended to: a helper made by a helper counts at once for the
// player and the helpers beside its maker.
func TestTick_AHelperMadeByAHelper_IsCountedAtOnceByTheRoot(t *testing.T) {
	s := shadowScenario(t,
		ctrlWith("Helper", "Time = 0", map[string]string{"id": "6", "stateno": "1001"}),
		recordVar("1", "root, NumHelper"),
		recordVar("2", "root, NumHelper(6)"))
	s.programs[0].States[1001] = standing(1001)
	s.step()
	shadow := s.runtimes[0].Helpers[0].Context
	if shadow.Vars[1] != 2 || shadow.Vars[2] != 1 {
		t.Errorf("root, NumHelper read %d and root, NumHelper(6) %d, want 2 and 1", shadow.Vars[1], shadow.Vars[2])
	}
}
