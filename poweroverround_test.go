package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/match"
)

// setPower changes nothing once the round is over: in Ikemen GO "power cannot
// be changed at all after the round ends" (char.go:9019-9024, sys.intro < 0,
// RoundState 3 and 4). A KO'd fighter hit again in the air keeps its power
// (Aino 2 against Kung Fu Man, tick 1290: 1107 against 1125).
func TestTick_HitPowerAfterTheRoundEnded_IsNotGiven(t *testing.T) {
	run := func(stateAfterTheHit int) (attacker, defender int) {
		s := newHitScenario(t, nil)
		for i := 1; i <= 3; i++ {
			state := 2
			if i > 1 {
				state = stateAfterTheHit
			}
			s.tick++
			res, err := Tick(s.state, s.programs, s.runtimes, s.in, TickConfig{Bounds: testBounds(), Tick: s.tick, ComboWindow: 60, Round: &RoundProgress{State: state}})
			if err != nil {
				t.Fatal(err)
			}
			s.state, s.runtimes = res.State, res.Fighters
		}
		return s.ctx(match.SideP1).Power, s.ctx(match.SideP2).Power
	}
	attacker, defender := run(2)
	if attacker != 16 || defender != 13 {
		t.Fatalf("during the fight the hit gives %d and %d, want 16 and 13 (damage 23 times the constants)", attacker, defender)
	}
	for _, state := range []int{3, 4} {
		attacker, defender = run(state)
		if attacker != 0 || defender != 0 {
			t.Errorf("in RoundState %d the hit gave %d and %d, want 0 and 0", state, attacker, defender)
		}
	}
}

// lifeSet changes nothing for a fighter still alive while the round's
// roundNoDamage holds (char.go:8960-8962, system.go:1887-1889): a hit lands and
// the fighter shakes, its life stays (Dark Phoenix against Kung Fu Man, tick
// 844: 830 against 812).
func TestTick_HitDuringTheRoundsNoDamageWindow_LeavesTheLifeOfTheFighterAlive(t *testing.T) {
	run := func(noDamage bool) int {
		s := newHitScenario(t, nil)
		for i := 1; i <= 3; i++ {
			progress := &RoundProgress{State: 2}
			if i > 1 {
				progress = &RoundProgress{State: 3, NoDamage: noDamage}
			}
			s.tick++
			res, err := Tick(s.state, s.programs, s.runtimes, s.in, TickConfig{Bounds: testBounds(), Tick: s.tick, ComboWindow: 60, Round: progress})
			if err != nil {
				t.Fatal(err)
			}
			s.state, s.runtimes = res.State, res.Fighters
		}
		return s.state.Fighter(match.SideP2).Health
	}
	if got := run(false); got != 977 {
		t.Fatalf("after the decision the hit takes %d life, want 23", 1000-got)
	}
	if got := run(true); got != 1000 {
		t.Errorf("life of the fighter hit in the no damage window = %d, want 1000", got)
	}
}

// lifeSet refuses at once for a fighter alive in the round's no damage window (char.go:8738-8741): what a trigger reads
// later in the same turn is the life it had, whichever controller tried to change it.
func TestTick_LifeChangedInTheNoDamageWindow_IsReadUnchangedLaterInTheTurn(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			ctrlWith("LifeAdd", "RoundState = 3", map[string]string{"value": "-100", "absolute": "1"}),
			recordVar("5", "Life"),
			ctrlWith("LifeSet", "RoundState = 3", map[string]string{"value": "500"}),
			recordVar("6", "Life"))
	})
	for _, progress := range []*RoundProgress{{State: 2}, {State: 3, NoDamage: true}} {
		s.tick++
		res, err := Tick(s.state, s.programs, s.runtimes, s.in, TickConfig{Bounds: testBounds(), Tick: s.tick, ComboWindow: 60, Round: progress})
		if err != nil {
			t.Fatal(err)
		}
		s.state, s.runtimes = res.State, res.Fighters
	}
	vars := s.runtimes[match.SideP1].Context.Vars
	if vars[5] != 1000 || vars[6] != 1000 {
		t.Errorf("life read after a LifeAdd and after a LifeSet = %d and %d, want 1000 and 1000", vars[5], vars[6])
	}
}
