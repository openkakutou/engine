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

// Before its turn a fighter has none of the flags of the tick before, but under a pause (actionPrepare, v1.0.0,
// char.go:11848-11861).
func TestShownFlags_BeforeTheTurn(t *testing.T) {
	flags := evaluator.AssertFlagSet("nowalk")
	for _, tt := range []struct {
		name  string
		state match.TeamState
		want  bool
	}{{"free", match.TeamState{}, false}, {"paused", match.TeamState{PauseTime: 5}, true}} {
		var rt FighterRuntime
		rt.Context.Asserted, rt.turnTaken = flags, true
		rt.awaitTurn(&tt.state)
		if got := rt.shownFlags().Has("nowalk"); got != tt.want {
			t.Errorf("%s: nowalk %v, want %v", tt.name, got, tt.want)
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

// The target of a controller has, before its turn, the flags given to it in the tick and none of the tick before
// (actionPrepare, v1.0.0, char.go:11859-11860, 8499).
func TestTargetRedLifeAdd_ReadsTheFlagsShown(t *testing.T) {
	stale := evaluator.AssertFlagSet("noredlifedamage")
	for _, tt := range []struct {
		name  string
		given givenFlags
		want  int
	}{{"of the tick before", givenFlags{}, 400}, {"given in the tick", givenFlags{set: stale}, 500}} {
		target := FighterRuntime{given: tt.given}
		target.Context.Asserted, target.Context.LifeMax = stale, 1000
		target.Context.Health, target.Context.RedLife = 300, 500
		targetRedLifeAdd(&target.Context, target.shownFlags(), evaluator.TargetOp{Value: -100, Absolute: true})
		if got := target.Context.RedLife; got != tt.want {
			t.Errorf("noredlifedamage %s: red life %d, want %d", tt.name, got, tt.want)
		}
	}
}

// What a team reads of a fighter that has not acted stays so after another has acted on it.
func TestRefreshSnapshot_KeepsWhatIsReadyBeforeTheTurn(t *testing.T) {
	m := lifeless(t, "")
	players := make([]evaluator.Opponent, match.MaxPlayers)
	rt := &m.Runtimes[1]
	rt.Context.Players, rt.Context.Asserted = players, evaluator.AssertFlagSet("noscore")
	rt.prepared = &preparedChange{stateNo: 40}
	refreshSnapshot(&m.State, &m.Runtimes, 1)
	if players[1].Asserted.Has("noscore") || players[1].StateNo != 40 {
		t.Errorf("noscore %v, state %d, want none and 40", players[1].Asserted.Has("noscore"), players[1].StateNo)
	}
}
