package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// flagReaders is a two against two where P1 asserts flags and P2 writes in its variable 0 what it reads of them, P1
// acting first.
func flagReaders(t *testing.T, flag, trigger string) *TeamMatch {
	t.Helper()
	m := lifeless(t, "")
	m.State.Fighters[1].Health, m.State.Fighters[3].Health = 1000, 1000
	m.Programs[0] = hurtProgramWith(ctrlWith("AssertSpecial", "GameTime = 0", map[string]string{"flag": flag}))
	m.Programs[1] = hurtProgramWith(ctrlWith("VarSet", "1", map[string]string{"v": "0", "value": trigger}))
	return m
}

// A flag of the match is read by whoever acts after, in the same tick, and is gone at the next (sys.specialFlag, v1.0.0,
// system.go:2857-2864).
func TestTick_AFlagOfTheMatchIsReadByTheOthersInItsTick(t *testing.T) {
	m := flagReaders(t, "nobg", "IsAsserted(nobg)")
	for tick, want := range []int{1, 0} {
		tickTeams(t, m, tick+1, noInput)
		if got := m.Runtimes[1].Context.Vars[0]; got != want {
			t.Errorf("tick %d: IsAsserted(nobg) = %d, want %d", tick+1, got, want)
		}
	}
}

// A fighter's own flag is its own, and its enemy reads it through a redirection.
func TestTick_AFlagOfAFighterIsItsOwn(t *testing.T) {
	for trigger, want := range map[string]int{"IsAsserted(nowalk)": 0, "enemynear, IsAsserted(nowalk)": 1} {
		m := flagReaders(t, "nowalk", trigger)
		tickTeams(t, m, 1, noInput)
		if got := m.Runtimes[1].Context.Vars[0]; got != want {
			t.Errorf("%s = %d, want %d", trigger, got, want)
		}
	}
}

// Under a pause the match keeps NoKOSlow and TimerFreeze alone.
func TestSpecialFlagsKept(t *testing.T) {
	state := match.TeamState{}
	state.SpecialFlags = evaluator.AssertFlagSet("nobg", "timerfreeze")
	if got := specialFlagsKept(&state); got != [2]uint64{} {
		t.Errorf("without a pause %v, want none", got)
	}
	state.SuperTime = 3
	if got := evaluator.AssertFlags(specialFlagsKept(&state)); got != evaluator.AssertFlagSet("timerfreeze") {
		t.Errorf("under a pause %v, want timerfreeze", got)
	}
}

func TestFightTime_CountsTheRoundsBefore(t *testing.T) {
	f := FightTime{Round: 100}
	f.nextRound()
	f.Round = 20
	info := evaluator.MatchInfo{TimeTotal: 1000}
	f.tell(&info)
	if info.TimePlayed != 20 || info.TimeTotal != 1120 {
		t.Errorf("played %d, total %d, want 20 and 1120", info.TimePlayed, info.TimeTotal)
	}
}

// The name of the host's mode, given in the tick's configuration, is what every fighter's GameMode trigger reads.
func TestTick_TheFightersReadTheNameOfTheHostsMode(t *testing.T) {
	for mode, want := range map[string]int{"training": 1, "versus": 0, "": 0} {
		m := flagReaders(t, "nobg", `GameMode = "training"`)
		_, err := TickTeams(m, noInput, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60, GameMode: mode})
		if err != nil {
			t.Fatal(err)
		}
		if got := m.Runtimes[1].Context.Vars[0]; got != want {
			t.Errorf("mode %q: GameMode = \"training\" reads %d, want %d", mode, got, want)
		}
	}
}
