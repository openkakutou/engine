package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// A flag of the match asserted by a fighter counts for the tick it acts in; one that a pause holds has it no more,
// though it keeps it as its own (v1.0.0, system.go:2857-2864).
func TestGlobalAsserted_StopsWhileAPauseHoldsTheFighter(t *testing.T) {
	m := lifeless(t, "nobardisplay")
	m.State.Fighters[1].Health, m.State.Fighters[3].Health = 1000, 1000
	tickTeams(t, m, 1, noInput)
	if !GlobalAsserted(&m.Runtimes[1], "nobardisplay") || GlobalAsserted(&m.Runtimes[0], "nobardisplay") {
		t.Fatal("want the flag of player 2, not of player 1")
	}
	m.State.PauseTime = 5
	tickTeams(t, m, 2, noInput)
	held := &m.Runtimes[1]
	if GlobalAsserted(held, "nobardisplay") || !held.Context.Asserted.Has("nobardisplay") {
		t.Errorf("in a pause: asserted %v, its own flag %v, want it kept as its own only", GlobalAsserted(held, "nobardisplay"), held.Context.Asserted.Has("nobardisplay"))
	}
}

func TestGlobalAsserted_CountsTheHelpers(t *testing.T) {
	flag := evaluator.AssertFlagSet("nobg")
	helper := Helper{}
	helper.Context.Asserted = flag
	held := helper
	held.heldByPause = true
	gone := helper
	gone.Context.Destroyed = true
	for name, c := range map[string]struct {
		helper Helper
		want   bool
	}{"one that acts": {helper, true}, "one a pause holds": {held, false}, "one that ends in the tick": {gone, true}} {
		rt := FighterRuntime{Helpers: []Helper{c.helper}}
		dropDestroyedHelpers(&rt, 0, nil)
		if got := GlobalAsserted(&rt, "nobg"); got != c.want {
			t.Errorf("%s: asserted %v, want %v", name, got, c.want)
		}
	}
}

// The flag given to another is there for its turn, before or after that of the one who gives it, and gone at its next
// (the match drill-asserts, ticks 224 to 286 and 315 to 377).
func TestTick_AssertSpecialGivesItsFlagToTheOneItNames(t *testing.T) {
	for giver, other := range map[int]int{0: 1, 1: 0} {
		m := lifeless(t, "")
		m.State.Fighters[1].Health, m.State.Fighters[3].Health = 1000, 1000
		m.Programs[giver] = hurtProgramWith(ctrlWith("AssertSpecial", "Time = 0", map[string]string{"flag": "nowalk", "redirectid": "EnemyNear, ID"}))
		tickTeams(t, m, 1, noInput)
		if !m.Runtimes[other].Context.Asserted.Has("nowalk") || m.Runtimes[giver].Context.Asserted.Has("nowalk") {
			t.Errorf("player %d gives it: it has it %v, the enemy %v, want the enemy only", giver+1, m.Runtimes[giver].Context.Asserted.Has("nowalk"), m.Runtimes[other].Context.Asserted.Has("nowalk"))
		}
		tickTeams(t, m, 2, noInput)
		if m.Runtimes[other].Context.Asserted.Has("nowalk") {
			t.Errorf("player %d gave it a tick ago: the enemy still has it", giver+1)
		}
	}
}

// A flag of the match taken away is taken from whoever asserted it (unsetGSF, v1.0.0, bytecode.go:5053-5059; the match
// drill-asserts, tick 634).
func TestTick_AFlagOfTheMatchIsTakenAwayFromAll(t *testing.T) {
	m := lifeless(t, "")
	m.State.Fighters[1].Health, m.State.Fighters[3].Health = 1000, 1000
	m.Programs[0] = hurtProgramWith(ctrlWith("AssertSpecial", "1", map[string]string{"flag": "nobg", "flag2": "nowalk"}))
	m.Programs[1] = hurtProgramWith(ctrlWith("AssertSpecial", "1", map[string]string{"flag": "nobg", "flag2": "nowalk", "enabled": "0"}))
	tickTeams(t, m, 1, noInput)
	first := &m.Runtimes[0]
	if GlobalAsserted(first, "nobg") || !first.Context.Asserted.Has("nowalk") {
		t.Errorf("nobg %v, nowalk %v, want the flag of its own alone", GlobalAsserted(first, "nobg"), first.Context.Asserted.Has("nowalk"))
	}
}

// Taken away then asserted again in one turn, it holds: the last controller wins (setGSF and unsetGSF act at once).
func TestTick_AFlagOfTheMatchAssertedAgainInTheSameTurnHolds(t *testing.T) {
	m := lifeless(t, "")
	m.State.Fighters[1].Health, m.State.Fighters[3].Health = 1000, 1000
	m.Programs[0] = hurtProgramWith(
		ctrlWith("AssertSpecial", "1", map[string]string{"flag": "nobg", "enabled": "0"}),
		ctrlWith("AssertSpecial", "1", map[string]string{"flag": "nobg"}))
	tickTeams(t, m, 1, noInput)
	if !GlobalAsserted(&m.Runtimes[0], "nobg") {
		t.Error("nobg is not asserted, want it to hold")
	}
}

func TestGiveFlag_WaitsForTheTurnOfTheFighter(t *testing.T) {
	var rt FighterRuntime
	rt.Context.Asserted = evaluator.AssertFlagSet("nowalk")
	rt.giveFlag("nojump", true)
	rt.giveFlag("nowalk", false)
	if !rt.Context.Asserted.Has("nowalk") || rt.Context.Asserted.Has("nojump") {
		t.Error("before its turn the flags changed, want those of the tick before")
	}
	settleInPause(&rt)
	if rt.Context.Asserted.Has("nowalk") || !rt.Context.Asserted.Has("nojump") {
		t.Error("after its turn, held by a pause, want what was given on what it had")
	}
	rt.giveFlag("nojump", false)
	if rt.Context.Asserted.Has("nojump") {
		t.Error("once its turn is taken, want the flag cleared at once")
	}
}

// A helper takes its place as soon as it is made: a flag given to it in that turn is there for its first
// (CharList.add, v1.0.0, char.go:13169-13181).
func TestTick_AFlagIsGivenToAHelperMadeInTheSameTurn(t *testing.T) {
	m := lifeless(t, "")
	m.State.Fighters[1].Health, m.State.Fighters[3].Health = 1000, 1000
	m.Programs[0] = hurtProgramWith(
		ctrlWith("Helper", "!IsHelper", map[string]string{"id": "5", "stateno": "0"}),
		ctrlWith("AssertSpecial", "!IsHelper", map[string]string{"flag": "invisible", "redirectid": "helper(5), ID"}))
	tickTeams(t, m, 1, noInput)
	helpers := m.Runtimes[0].Helpers
	if len(helpers) != 1 || !helpers[0].Context.Asserted.Has("invisible") {
		t.Errorf("%d helpers, want one, invisible from its first tick", len(helpers))
	}
}
