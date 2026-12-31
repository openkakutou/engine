package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/match"
)

func namingTheEnemy(typ string, params map[string]string) cns.Controller {
	return changeStateOf(typ, "Time = 0", params)
}

// v1.0.0 clears the special flags of every char before any of them acts (actionPrepare, char.go:11787-11788): what
// the first to act gives the second is there when the second acts.
func TestTick_PosFreezeForAnother_HoldsTheOneNamedThatActsAfter(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200, namingTheEnemy("PosFreeze", map[string]string{}))
		defender[0] = standing(0)
	})
	s.step()
	if !s.ctx(match.SideP2).PosFreeze {
		t.Error("the position of the one named is not frozen: its own turn cleared the flag")
	}
}

// The widths a Width controller gives another last the tick (char.go:11997-12015), whichever acts first.
func TestTick_WidthForAnother_StaysWhenTheOneNamedActsAfter(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200, namingTheEnemy("Width", map[string]string{"player": "7, 9"}))
		defender[0] = standing(0)
	})
	s.step()
	if got := s.ctx(match.SideP2).Body.Width; got != [2]float64{7, 9} {
		t.Errorf("the one named has widths %v, want [7 9]", got)
	}
}

// A helper made in the tick is prepared as it is made (helperInit ends with actionPrepare, char.go:6948), and a char starts
// with the push of an enemy (clear, char.go:3567).
func TestTick_HelperMadeInTheTick_PushesTheEnemySide(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200, ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "0"}))
		defender[0] = standing(0)
	})
	s.step()
	helpers := s.runtimes[match.SideP1].Helpers
	if len(helpers) != 1 || helpers[0].Context.PushAffectTeam != 1 {
		t.Errorf("%d helpers, want one whose push affects the enemy side", len(helpers))
	}
}

// A PosSet on one that has acted puts it where the camera follows it at once (setPosX with all, char.go:7467-7483):
// its place was settled at the end of its own turn.
func TestTick_PosSetOnOneThatHasActed_MovesWhereItIsFollowed(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200)
		defender[0] = standing(0, changeStateOf("PosSet", "Time = 0", map[string]string{"x": "40"}))
	})
	s.step()
	named := s.ctx(match.SideP1)
	if named.InterPos.X != named.Position.X || named.HeldPos.X != named.Position.X {
		t.Errorf("the one named is at %v, followed at %v and held at %v, want the three the same", named.Position.X, named.InterPos.X, named.HeldPos.X)
	}
}

// A HitDef a state -3 runs is the fighter's, as one of its own state (hitDef.Run, bytecode.go:7966-8010, does not look at
// the state number).
func TestTick_HitDefOfAStateMinusThree_Hits(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		def := attacker[200]
		var hitDef cns.Controller
		var others []cns.Controller
		for _, ctrl := range def.Controllers {
			if ctrl.Type == "HitDef" {
				hitDef = ctrl
				continue
			}
			others = append(others, ctrl)
		}
		def.Controllers = others
		attacker[200] = def
		attacker[-3] = cns.StateDef{Number: -3, Controllers: []cns.Controller{hitDef}}
	})
	s.step()
	s.step()
	if got := s.ctx(match.SideP2).Health; got >= 1000 {
		t.Errorf("the defender has %d life, want a hit taken", got)
	}
}

// A ChangeAnim by the one that acts after gives the one named the boxes of its new animation for the hits of the tick
// (bytecode.go:5480-5527): the frame taken at the end of its own turn was the old one.
func TestTick_ChangeAnimForAnother_GivesItsBoxesToTheHitsOfTheTick(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		def := attacker[200]
		def.Anim = 5000
		attacker[200] = def
		defender[0] = standing(0, changeStateOf("ChangeAnim", "Time = 0", map[string]string{"value": "200"}))
	})
	s.step()
	s.step()
	if got := s.ctx(match.SideP2).Health; got >= 1000 {
		t.Errorf("the defender has %d life, want a hit taken with the boxes of animation 200", got)
	}
}

// The trail is the one named's: its event stays with it, whether it acts after the runner or has acted (bytecode.go:7385-7420).
func TestTick_AfterImageForAnother_LeavesTheEventWithTheOneNamed(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200, changeStateOf("AfterImage", "Time = 0", map[string]string{"time": "9"}))
		defender[0] = standing(0, changeStateOf("AfterImage", "Time = 0", map[string]string{"time": "8"}))
	})
	s.step()
	for side, want := range map[match.Side]float64{match.SideP1: 8, match.SideP2: 9} {
		events := s.ctx(side).Events
		if len(events) != 1 || events[0].Type != "AfterImage" || events[0].Number("time", -1) != want {
			t.Errorf("side %v has the events %v, want one AfterImage of time %v", side, events, want)
		}
	}
}
