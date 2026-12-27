package round

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

var simul2v2 = [2]match.Team{{Mode: match.TeamSimul, Size: 2}, {Mode: match.TeamSimul, Size: 2}}

// teamState is a 2v2 Simul match at the given timer whose four slots have the
// given health, each with a life max of 1000.
func teamState(t *testing.T, roundTimer int, health [4]int) *match.TeamState {
	t.Helper()
	var fighters []match.FighterState
	for slot := 0; slot < 4; slot++ {
		fighters = append(fighters, match.FighterState{Side: match.SideOfSlot(slot), Health: 1000})
	}
	ts, err := match.NewTeamState(1, roundTimer, simul2v2, fighters...)
	if err != nil {
		t.Fatalf("NewTeamState: %v", err)
	}
	for slot, h := range health {
		ts.Fighters[slot].Health, ts.Fighters[slot].KnockedOut = h, h == 0
		ts.LifeMax[slot] = 1000
	}
	return ts
}

func TestCheckTeamOutcome_OneMemberKnockedOutOfTwo_DoesNotEndTheRound(t *testing.T) {
	ts := teamState(t, 100, [4]int{1000, 0, 1000, 300})
	if got := CheckTeamOutcome(ts); got != (RoundResult{}) {
		t.Errorf("result = %+v, want the round to go on (Simul.LoseOnKO off here, system.go:3581-3592)", got)
	}
}

func TestCheckTeamOutcome_EveryMemberOfASideKnockedOut_IsAKOWonByTheOtherSide(t *testing.T) {
	ts := teamState(t, 100, [4]int{1000, 0, 200, 0})
	want := RoundResult{Outcome: OutcomeKO, Winner: match.SideP1}
	if got := CheckTeamOutcome(ts); got != want {
		t.Errorf("result = %+v, want %+v", got, want)
	}
	ts = teamState(t, 100, [4]int{0, 600, 0, 600})
	want = RoundResult{Outcome: OutcomeKO, Winner: match.SideP2}
	if got := CheckTeamOutcome(ts); got != want {
		t.Errorf("result = %+v, want %+v", got, want)
	}
}

func TestCheckTeamOutcome_BothSidesKnockedOut_IsADoubleKO(t *testing.T) {
	ts := teamState(t, 100, [4]int{0, 0, 0, 0})
	want := RoundResult{Outcome: OutcomeDoubleKO}
	if got := CheckTeamOutcome(ts); got != want {
		t.Errorf("result = %+v, want %+v", got, want)
	}
}

// Ikemen GO ends the round on one dead member when the slot is human-controlled
// in Simul with Simul.LoseOnKO, or in Tag with Tag.LoseOnKO (system.go:3586-3591);
// the flag is on the dead member's slot.
func TestCheckTeamOutcome_LoseOnKOMemberKnockedOut_EndsTheRoundForItsSide(t *testing.T) {
	ts := teamState(t, 100, [4]int{1000, 0, 1000, 300})
	ts.LoseOnKO = 1 << 1
	want := RoundResult{Outcome: OutcomeKO, Winner: match.SideP1}
	if got := CheckTeamOutcome(ts); got != want {
		t.Errorf("result = %+v, want %+v", got, want)
	}
}

func TestCheckTeamOutcome_LoseOnKOMemberAliveWhileAnotherIsKnockedOut_DoesNotEndTheRound(t *testing.T) {
	ts := teamState(t, 100, [4]int{1000, 0, 1000, 300})
	ts.LoseOnKO = 1 << 3
	if got := CheckTeamOutcome(ts); got != (RoundResult{}) {
		t.Errorf("result = %+v, want the round to go on: only the dead member's own flag counts", got)
	}
}

func TestCheckTeamOutcome_LoseOnKOOnBothSides_IsADoubleKO(t *testing.T) {
	ts := teamState(t, 100, [4]int{0, 1000, 1000, 0})
	ts.LoseOnKO = 1<<0 | 1<<3
	want := RoundResult{Outcome: OutcomeDoubleKO}
	if got := CheckTeamOutcome(ts); got != want {
		t.Errorf("result = %+v, want %+v", got, want)
	}
}

// The team score is the sum of life/lifeMax over the members divided by the
// team size (system.go:3607-3626).
func TestCheckTeamOutcome_TimeOver_TheHigherAverageRatioWins(t *testing.T) {
	// P1 side (slots 0 and 2): 1000/1000 and 100/1000, (1+0.1)/2 = 0.55;
	// P2 side (slots 1 and 3): 400/1000 twice, 0.4.
	ts := teamState(t, 0, [4]int{1000, 400, 100, 400})
	want := RoundResult{Outcome: OutcomeTimeout, Winner: match.SideP1}
	if got := CheckTeamOutcome(ts); got != want {
		t.Errorf("result = %+v, want %+v", got, want)
	}
}

func TestCheckTeamOutcome_TimeOver_TheSideWithMoreTotalLifeLosesOnRatio(t *testing.T) {
	ts := teamState(t, 0, [4]int{900, 700, 100, 700})
	ts.LifeMax = [match.MaxPlayers]int{2000, 1000, 100, 1000}
	// P1 side: (900/2000 + 100/100)/2 = 0.725 for 1000 life in all;
	// P2 side: (700/1000 + 700/1000)/2 = 0.7 for 1400.
	want := RoundResult{Outcome: OutcomeTimeout, Winner: match.SideP1}
	if got := CheckTeamOutcome(ts); got != want {
		t.Errorf("result = %+v, want %+v", got, want)
	}
}

func TestCheckTeamOutcome_TimeOver_EqualRatiosAreADraw(t *testing.T) {
	ts := teamState(t, 0, [4]int{500, 500, 500, 500})
	want := RoundResult{Outcome: OutcomeTimeoutDraw}
	if got := CheckTeamOutcome(ts); got != want {
		t.Errorf("result = %+v, want %+v", got, want)
	}
}

// The ratios are compared after round(x*1000), to absorb float error
// (system.go:3628-3629): 0.5004 and 0.5001 are the same 500.
func TestCheckTeamOutcome_TimeOver_RatiosEqualAfterRoundingAreADraw(t *testing.T) {
	ts := teamState(t, 0, [4]int{5004, 5001, 5004, 5001})
	ts.LifeMax = [match.MaxPlayers]int{10000, 10000, 10000, 10000}
	want := RoundResult{Outcome: OutcomeTimeoutDraw}
	if got := CheckTeamOutcome(ts); got != want {
		t.Errorf("result = %+v, want %+v", got, want)
	}
}

func TestCheckTeamOutcome_KOOnTheTimerTick_BeatsTheTimeout(t *testing.T) {
	ts := teamState(t, 0, [4]int{500, 0, 500, 0})
	want := RoundResult{Outcome: OutcomeKO, Winner: match.SideP1}
	if got := CheckTeamOutcome(ts); got != want {
		t.Errorf("result = %+v, want %+v", got, want)
	}
}

// With one fighter per side the team outcome is the one-on-one outcome, for
// the cases CheckOutcome's own tests cover.
func TestCheckTeamOutcome_OneFighterPerSide_MatchesCheckOutcome(t *testing.T) {
	tests := []struct {
		timer, p1, p2 int
		want          RoundResult
	}{
		{100, 0, 500, RoundResult{Outcome: OutcomeKO, Winner: match.SideP2}},
		{100, 500, 0, RoundResult{Outcome: OutcomeKO, Winner: match.SideP1}},
		{100, 0, 0, RoundResult{Outcome: OutcomeDoubleKO}},
		{0, 300, 200, RoundResult{Outcome: OutcomeTimeout, Winner: match.SideP1}},
		{0, 200, 300, RoundResult{Outcome: OutcomeTimeout, Winner: match.SideP2}},
		{0, 250, 250, RoundResult{Outcome: OutcomeTimeoutDraw}},
		{0, 0, 500, RoundResult{Outcome: OutcomeKO, Winner: match.SideP2}},
		{100, 500, 500, RoundResult{}},
	}
	single := [2]match.Team{{Mode: match.TeamSingle, Size: 1}, {Mode: match.TeamSingle, Size: 1}}
	for _, tt := range tests {
		ts, err := match.NewTeamState(1, tt.timer, single,
			match.FighterState{Side: match.SideP1, Health: 1000}, match.FighterState{Side: match.SideP2, Health: 1000})
		if err != nil {
			t.Fatal(err)
		}
		ts.Fighters[0].Health, ts.Fighters[1].Health = tt.p1, tt.p2
		ts.Fighters[0].KnockedOut, ts.Fighters[1].KnockedOut = tt.p1 == 0, tt.p2 == 0
		got := CheckTeamOutcome(ts)
		if got != tt.want {
			t.Errorf("timer %d, health %d vs %d: CheckTeamOutcome = %+v, want %+v", tt.timer, tt.p1, tt.p2, got, tt.want)
		}
		if old := CheckOutcome(newState(t, 1, tt.timer, tt.p1, tt.p2)); old != got {
			t.Errorf("timer %d, health %d vs %d: CheckOutcome = %+v, CheckTeamOutcome = %+v", tt.timer, tt.p1, tt.p2, old, got)
		}
	}
}

// A full-life team still beats a team just short of it when both round to the
// same thousandth (system.go:3629-3630).
func TestCheckTeamOutcome_TimeOver_PerfectTeamBeatsOneJustShortOfIt(t *testing.T) {
	ts := teamState(t, 0, [4]int{10000, 10000, 10000, 9999})
	ts.LifeMax = [match.MaxPlayers]int{10000, 10000, 10000, 10000}
	want := RoundResult{Outcome: OutcomeTimeout, Winner: match.SideP1}
	if got := CheckTeamOutcome(ts); got != want {
		t.Errorf("result = %+v, want %+v", got, want)
	}
}

// A fighter without life that nothing has knocked out keeps its side in the round, and a member that belongs to no
// side counts neither for the KO nor for the score on time (v1.0.0, system.go:3525-3536, 3560-3573; the matches
// drill-alive and drill-neutral).
func TestCheckTeamOutcome_AliveWithoutLifeAndNeutralMembers(t *testing.T) {
	ts := teamState(t, 100, [4]int{0, 500, 0, 500})
	ts.Fighters[0].KnockedOut = false
	if got := CheckTeamOutcome(ts); got != (RoundResult{}) {
		t.Errorf("one alive without life: %+v, want the round to go on", got)
	}
	ts = teamState(t, 100, [4]int{0, 500, 1000, 500})
	ts.Fighters[2].Side = -1
	if got, want := CheckTeamOutcome(ts), (RoundResult{Outcome: OutcomeKO, Winner: match.SideP2}); got != want {
		t.Errorf("the other member is nobody's: %+v, want %+v", got, want)
	}
	ts = teamState(t, 0, [4]int{400, 500, 1000, 500})
	ts.Fighters[2].Side = -1
	if got, want := CheckTeamOutcome(ts), (RoundResult{Outcome: OutcomeTimeout, Winner: match.SideP2}); got != want {
		t.Errorf("on time: %+v, want %+v", got, want)
	}
}
