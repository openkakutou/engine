package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/match"
)

// hitTarget is the state of a fighter that targets may be: in a hit state, so that no one drops it.
func hitTarget(number int, ctrls ...cns.Controller) cns.StateDef {
	def := standing(number, ctrls...)
	def.MoveType = "H"
	return def
}

func recordFVar(slot, value string, trigger string) cns.Controller {
	return ctrlWith("VarSet", trigger, map[string]string{"fv": slot, "value": value})
}

// advanceSeed is one draw of v1.0.0's Random: sys.randseed moves by the Lehmer step of Rand (a seed of the match, one for
// every fighter).
func advanceSeed(seed int32) int32 {
	const modulus = 2147483647
	w := seed / 127773
	seed = (seed-w*127773)*16807 - w*2836
	if seed <= 0 {
		seed += modulus
	}
	return seed
}

// probe-act, scenario 5 (v1.0.0 writes 50020): the target a TargetBind follows a TargetAdd of the same turn is placed
// when the binder's action ends (updateBinding, char.go:12182-12186), in that tick.
func TestTick_TargetAddThenTargetBind_PlacesTheTargetInThatTick(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			ctrlWith("VelSet", "Time = 0", map[string]string{"x": "0"}),
			ctrlWith("TargetAdd", "Time = 0", map[string]string{"playerid": "enemynear, ID"}),
			ctrlWith("TargetBind", "Time = 0", map[string]string{"pos": "100, 0", "time": "5"}))
		defender[0] = hitTarget(0)
	})
	s.step()
	binder, target := s.runtimes[0].Context.Position.X, s.runtimes[1].Context.Position.X
	if target != binder+100 {
		t.Errorf("the target stands at %v, want 100 in front of the binder at %v", target, binder)
	}
}

// probe-act, scenario 6 (v1.0.0 writes 60003): the life of the target is read as TargetLifeAdd left it.
func TestTick_TargetAddThenTargetLifeAdd_TheTargetIsReadChanged(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			ctrlWith("TargetAdd", "Time = 0", map[string]string{"playerid": "enemynear, ID"}),
			ctrlWith("TargetLifeAdd", "Time = 0", map[string]string{"value": "-30", "absolute": "1"}),
			recordVar("5", "target, Life", "Time = 0"))
		defender[0] = hitTarget(0)
	})
	s.step()
	if got := s.runtimes[0].Context.Vars[5]; got != 970 {
		t.Errorf("target, Life read %d, want 970", got)
	}
}

// probe-act, scenario 8 (v1.0.0 writes 82797, one draw further): TargetDrop keepone draws from the match's sequence
// even for the fighter a redirectid names (char.go:8622).
func TestTick_RedirectedTargetDrop_DrawsInTheMatchSequence(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = hitTarget(200,
			ctrlWith("TargetAdd", "Time = 0", map[string]string{"redirectid": "enemynear, ID", "playerid": "ID"}),
			ctrlWith("TargetDrop", "Time = 0", map[string]string{"redirectid": "enemynear, ID", "excludeid": "5", "keepone": "1"}))
		defender[0] = standing(0)
	})
	s.runtimes[0].Context.GetHit.HitID = 5
	s.state.RandSeed = 1234
	before := s.state.RandSeed
	s.step()
	if want := advanceSeed(before); s.state.RandSeed != want {
		t.Errorf("the seed of the match is %d, want %d (one draw from %d)", s.state.RandSeed, want, before)
	}
}

// probe-act, scenario 9 (v1.0.0 writes 90003): a helper destroyed earlier in the tick is no target any more
// (playerID, sys.go:1658), so index = 0 takes the next one.
func TestTick_TargetLifeAddIndex0_SkipsATargetDestroyedEarlierInTheTick(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			ctrlWith("Helper", "Time = 0", map[string]string{"id": "994", "stateno": "2994", "pos": "-200, 0"}),
			ctrlWith("Helper", "Time = 0", map[string]string{"id": "995", "stateno": "2995", "pos": "-200, 0"}),
			ctrlWith("TargetAdd", "Time = 1", map[string]string{"playerid": "Helper(994), ID"}),
			ctrlWith("TargetAdd", "Time = 1", map[string]string{"playerid": "Helper(995), ID"}),
			ctrlWith("TargetLifeAdd", "Time = 3", map[string]string{"index": "0", "value": "-3", "absolute": "1"}))
		attacker[2994] = hitTarget(2994,
			ctrlWith("AssertSpecial", "1", map[string]string{"flag": "runfirst"}),
			ctrlWith("DestroySelf", "Root, Time = 3", nil))
		attacker[2995] = hitTarget(2995)
		defender[0] = standing(0)
	})
	for range 4 {
		s.step()
	}
	var left []int
	for _, h := range s.runtimes[0].Helpers {
		left = append(left, h.Context.Health)
	}
	if len(left) != 1 || left[0] != 997 {
		t.Errorf("life of the helpers left %v, want [997]", left)
	}
}

// probe-act, scenario 14 (v1.0.0 writes 140030): a fighter its own target moves to itself plus pos, and the bind it
// makes is undone (setBindToId, char.go:9923-9937).
func TestTick_AFighterItsOwnTarget_BindToTargetMovesIt(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			recordFVar("3", "Pos X", "Time = 0"),
			ctrlWith("TargetAdd", "Time = 0", map[string]string{"playerid": "ID"}),
			ctrlWith("BindToTarget", "Time = 0", map[string]string{"pos": "30, 0", "time": "1"}),
			recordFVar("4", "Pos X", "Time = 0"))
		defender[0] = standing(0)
	})
	s.step()
	own := &s.runtimes[0].Context
	if got := own.FVars[4] - own.FVars[3]; got != float32(30*facingSign(match.FacingRight)) {
		t.Errorf("moved by %v, want 30 toward its facing", got)
	}
	if own.GetHit.Bind.Held {
		t.Errorf("it is bound to itself: %+v", own.GetHit.Bind)
	}
}

// A helper made in the turn is a target the same turn, and knows who holds it (char.go:9893-9907).
func TestTick_TargetAddOfAHelperMadeInTheTurn_ActsOnItAndNotesTheHolder(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			ctrlWith("Helper", "Time = 0", map[string]string{"id": "994", "stateno": "2994", "pos": "-200, 0"}),
			ctrlWith("TargetAdd", "Time = 0", map[string]string{"playerid": "Helper(994), ID"}),
			ctrlWith("TargetLifeAdd", "Time = 0", map[string]string{"value": "-3", "absolute": "1"}))
		attacker[2994] = hitTarget(2994)
		defender[0] = standing(0)
	})
	s.step()
	helpers := s.runtimes[0].Helpers
	if len(helpers) != 1 || helpers[0].Context.Health != 997 {
		t.Fatalf("helpers %d, want one with 997 life", len(helpers))
	}
	if held := helpers[0].Context.TargetedBy; len(held) != 1 || held[0].Slot != 0 || held[0].Serial != 0 {
		t.Errorf("the helper is held by %v, want the player", held)
	}
}
