package match

import (
	"strings"
	"testing"
)

// fighterOn is a fighter of the given side with a recognisable health, so a
// test can tell which slot it landed in.
func fighterOn(side Side, health int) FighterState {
	return FighterState{Side: side, Health: health, Power: 500}
}

func TestNewTeamState_Simul2v2_PlacesMembersBySideAndMemberOrder(t *testing.T) {
	teams := [2]Team{{Mode: TeamSimul, Size: 2}, {Mode: TeamSimul, Size: 2}}
	// Given in the order a caller lists a team: P1, P2, P3, P4.
	ts, err := NewTeamState(1, 99, teams, fighterOn(SideP1, 1000), fighterOn(SideP2, 2000), fighterOn(SideP1, 1001), fighterOn(SideP2, 2001))
	if err != nil {
		t.Fatalf("NewTeamState: %v", err)
	}
	// Ikemen GO: side = slot&1, member = slot>>1 (src/system.go:6233).
	wantHealth := map[int]int{0: 1000, 1: 2000, 2: 1001, 3: 2001}
	for slot, want := range wantHealth {
		if ts.Fighters[slot].Health != want {
			t.Errorf("slot %d health = %d, want %d", slot, ts.Fighters[slot].Health, want)
		}
		if ts.Fighters[slot].Side != SideOfSlot(slot) {
			t.Errorf("slot %d side = %v, want %v", slot, ts.Fighters[slot].Side, SideOfSlot(slot))
		}
		if ts.Fighters[slot].Power != 0 {
			t.Errorf("slot %d power = %d, want 0 (a match starts empty, decision 015)", slot, ts.Fighters[slot].Power)
		}
	}
	if ts.Present != 0b1111 {
		t.Errorf("Present = %08b, want 00001111", ts.Present)
	}
	if ts.Round != 1 || ts.RoundTimer != 99 {
		t.Errorf("Round, RoundTimer = %d, %d, want 1, 99", ts.Round, ts.RoundTimer)
	}
}

func TestNewTeamState_FourSimulAgainstSingle_FillsEverySlotOfOneSideAndOneOfTheOther(t *testing.T) {
	teams := [2]Team{{Mode: TeamSimul, Size: 4}, {Mode: TeamSingle, Size: 1}}
	ts, err := NewTeamState(1, 0, teams,
		fighterOn(SideP1, 10), fighterOn(SideP1, 11), fighterOn(SideP1, 12), fighterOn(SideP1, 13), fighterOn(SideP2, 20))
	if err != nil {
		t.Fatalf("NewTeamState: %v", err)
	}
	// P1 side owns slots 0, 2, 4, 6; the single is slot 1.
	if ts.Present != 0b01010101|0b10 {
		t.Errorf("Present = %08b, want 01010111", ts.Present)
	}
	for member, want := range []int{10, 11, 12, 13} {
		if got := ts.Fighters[member*2].Health; got != want {
			t.Errorf("slot %d health = %d, want %d", member*2, got, want)
		}
	}
	if ts.Fighters[1].Health != 20 {
		t.Errorf("slot 1 health = %d, want 20", ts.Fighters[1].Health)
	}
	if ts.IsPresent(3) {
		t.Error("slot 3 reads present, want absent")
	}
}

func TestNewTeamState_InvalidInput_ReturnsDescriptiveError(t *testing.T) {
	two := func(side Side) []FighterState { return []FighterState{fighterOn(side, 1), fighterOn(side, 1)} }
	one := func(side Side) []FighterState { return []FighterState{fighterOn(side, 1)} }
	tests := []struct {
		name     string
		teams    [2]Team
		fighters []FighterState
		wantErr  string
	}{
		{"five members", [2]Team{{TeamSimul, 5}, {TeamSingle, 1}}, append(append(two(SideP1), two(SideP1)...), append(one(SideP1), one(SideP2)...)...), "size 5"},
		{"single with two members", [2]Team{{TeamSingle, 2}, {TeamSingle, 1}}, append(two(SideP1), one(SideP2)...), "single"},
		{"unknown mode", [2]Team{{TeamMode(9), 1}, {TeamSingle, 1}}, append(one(SideP1), one(SideP2)...), "mode"},
		{"zero members", [2]Team{{TeamSimul, 0}, {TeamSingle, 1}}, one(SideP2), "size 0"},
		{"fighters not matching the sizes", [2]Team{{TeamSimul, 2}, {TeamSingle, 1}}, append(one(SideP1), one(SideP2)...), "puts 2"},
		{"fighter on an unknown side", [2]Team{{TeamSingle, 1}, {TeamSingle, 1}}, []FighterState{fighterOn(SideP1, 1), {Side: 5}}, "side"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ts, err := NewTeamState(1, 0, tt.teams, tt.fighters...)
			if err == nil {
				t.Fatalf("NewTeamState = %+v, nil error, want an error", ts)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %q, want it to mention %q", err, tt.wantErr)
			}
		})
	}
}

func TestNewTeamState_Defaults_AreIkemenGOs(t *testing.T) {
	ts, err := NewTeamState(1, 100, [2]Team{{Mode: TeamSingle, Size: 1}, {Mode: TeamSingle, Size: 1}},
		fighterOn(SideP1, 800), fighterOn(SideP2, 700))
	if err != nil {
		t.Fatal(err)
	}
	// Team.LifeShare 0, Team.PowerShare 1, Team.SingleVsTeamLife 100
	// (defaultConfig.ini:64-68), Turns.Recovery.Base 0 and .Bonus 27.5
	// (defaultConfig.ini:93-95).
	want := TeamOptions{LifeShare: false, PowerShare: true, SingleVsTeamLife: 100, TurnsRecoveryBase: 0, TurnsRecoveryBonus: 27.5}
	if ts.Options != want {
		t.Errorf("Options = %+v, want %+v", ts.Options, want)
	}
	if ts.LifeMax[0] != 800 || ts.LifeMax[1] != 700 {
		t.Errorf("LifeMax = %v, want the starting health of each fighter", ts.LifeMax[:2])
	}
}

func startLifeState(t *testing.T, teams [2]Team, opts TeamOptions, fighters ...FighterState) *TeamState {
	t.Helper()
	ts, err := NewTeamState(1, 100, teams, fighters...)
	if err != nil {
		t.Fatal(err)
	}
	ts.Options = opts
	return ts
}

// system.go:4361-4379: with LifeShare a Simul or Tag member's life max is the
// average life max of its team.
func TestTeamState_StartLife_LifeShareOnSimul_GivesEveryMemberTheTeamAverage(t *testing.T) {
	ts := startLifeState(t, [2]Team{{Mode: TeamSimul, Size: 2}, {Mode: TeamSimul, Size: 2}}, TeamOptions{LifeShare: true, PowerShare: true, SingleVsTeamLife: 100},
		fighterOn(SideP1, 1000), fighterOn(SideP2, 1000), fighterOn(SideP1, 500), fighterOn(SideP2, 1000))
	ts.StartLife([MaxPlayers]int{1000, 1000, 500, 1000})
	wantMax := [4]int{750, 1000, 750, 1000}
	for slot, want := range wantMax {
		if ts.LifeMax[slot] != want || ts.Fighters[slot].Health != want {
			t.Errorf("slot %d: life max %d, health %d, want both %d", slot, ts.LifeMax[slot], ts.Fighters[slot].Health, want)
		}
	}
}

func TestTeamState_StartLife_WithoutLifeShare_KeepsEveryMembersOwnLife(t *testing.T) {
	ts := startLifeState(t, [2]Team{{Mode: TeamSimul, Size: 2}, {Mode: TeamSimul, Size: 2}}, DefaultTeamOptions(),
		fighterOn(SideP1, 1000), fighterOn(SideP2, 1000), fighterOn(SideP1, 500), fighterOn(SideP2, 1000))
	ts.StartLife([MaxPlayers]int{1000, 1000, 500, 1000})
	if ts.LifeMax[0] != 1000 || ts.LifeMax[2] != 500 {
		t.Errorf("LifeMax = %v, want 1000 and 500 for P1 and P3", ts.LifeMax[:4])
	}
}

// system.go:4381-4386: with LifeShare a Turns member's life max is divided by
// the number of members.
func TestTeamState_StartLife_LifeShareOnTurns_DividesLifeByTheMembersRoundedDown(t *testing.T) {
	ts := startLifeState(t, [2]Team{{Mode: TeamTurns, Size: 3}, {Mode: TeamSingle, Size: 1}}, TeamOptions{LifeShare: true, PowerShare: true, SingleVsTeamLife: 100},
		fighterOn(SideP1, 1000), fighterOn(SideP2, 1000))
	ts.StartLife([MaxPlayers]int{1000, 1000})
	if ts.LifeMax[0] != 333 || ts.Fighters[0].Health != 333 {
		t.Errorf("Turns member: life max %d, health %d, want 333", ts.LifeMax[0], ts.Fighters[0].Health)
	}
	if ts.LifeMax[1] != 1000 {
		t.Errorf("the Single side's life max = %d, want 1000", ts.LifeMax[1])
	}
}

// system.go:4352-4358: a Single side facing a team gets SingleVsTeamLife percent.
func TestTeamState_StartLife_SingleFacingATeam_GetsSingleVsTeamLifePercent(t *testing.T) {
	opts := TeamOptions{PowerShare: true, SingleVsTeamLife: 150}
	ts := startLifeState(t, [2]Team{{Mode: TeamSingle, Size: 1}, {Mode: TeamSimul, Size: 2}}, opts,
		fighterOn(SideP1, 1000), fighterOn(SideP2, 1000), fighterOn(SideP2, 1000))
	ts.StartLife([MaxPlayers]int{1000, 1000, 0, 1000})
	if ts.LifeMax[0] != 1500 {
		t.Errorf("Single side's life max = %d, want 1500", ts.LifeMax[0])
	}
	if ts.LifeMax[1] != 1000 || ts.LifeMax[3] != 1000 {
		t.Errorf("team side's life max = %d and %d, want 1000", ts.LifeMax[1], ts.LifeMax[3])
	}
}

func TestTeamState_StartLife_SingleFacingSingle_IgnoresSingleVsTeamLife(t *testing.T) {
	opts := TeamOptions{PowerShare: true, SingleVsTeamLife: 150}
	ts := startLifeState(t, [2]Team{{Mode: TeamSingle, Size: 1}, {Mode: TeamSingle, Size: 1}}, opts,
		fighterOn(SideP1, 1000), fighterOn(SideP2, 1000))
	ts.StartLife([MaxPlayers]int{1000, 1000})
	if ts.LifeMax[0] != 1000 || ts.LifeMax[1] != 1000 {
		t.Errorf("LifeMax = %v, want 1000 and 1000", ts.LifeMax[:2])
	}
}

// setTeamMode (script.go:6894-6906): a Simul or Tag side of one fighter is
// stored as Single, the other modes as given.
func TestTeam_Effective_SimulOrTagOfOneIsSingle(t *testing.T) {
	cases := []struct {
		team Team
		want TeamMode
	}{
		{Team{Mode: TeamSingle, Size: 1}, TeamSingle},
		{Team{Mode: TeamSimul, Size: 1}, TeamSingle},
		{Team{Mode: TeamTag, Size: 1}, TeamSingle},
		{Team{Mode: TeamSimul, Size: 2}, TeamSimul},
		{Team{Mode: TeamTag, Size: 3}, TeamTag},
		{Team{Mode: TeamTurns, Size: 1}, TeamTurns},
		{Team{Mode: TeamTurns, Size: 4}, TeamTurns},
	}
	for _, tc := range cases {
		if got := tc.team.Effective(); got != tc.want {
			t.Errorf("%+v.Effective() = %v, want %v", tc.team, got, tc.want)
		}
	}
}
