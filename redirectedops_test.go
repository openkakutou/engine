package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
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
