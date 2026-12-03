package match

import (
	"strings"
	"testing"
)

// tagTeams is a Tag side of the given size against a Tag side of 2.
func tagState(t *testing.T, size int) *TeamState {
	t.Helper()
	teams := [2]Team{{Mode: TeamTag, Size: size}, {Mode: TeamTag, Size: 2}}
	var fighters []FighterState
	for member := 0; member < size; member++ {
		fighters = append(fighters, fighterOn(SideP1, 1000))
		if member < 2 {
			fighters = append(fighters, fighterOn(SideP2, 1000))
		}
	}
	ts, err := NewTeamState(1, 0, teams, fighters...)
	if err != nil {
		t.Fatalf("NewTeamState: %v", err)
	}
	return ts
}

func order(ts *TeamState, slots ...int) [4]int {
	var out [4]int
	for i, slot := range slots {
		out[i] = ts.MemberNo[slot]
	}
	return out
}

func TestNewTeamState_Tag_StartsWithTheSlotsMemberNumbersAndNobodyOnStandby(t *testing.T) {
	ts := tagState(t, 3)
	if got, want := order(ts, 0, 2, 4, 1), [4]int{0, 1, 2, 0}; got != want {
		t.Errorf("MemberNo of slots 0, 2, 4, 1 = %v, want %v", got, want)
	}
	if ts.Standby != 0 {
		t.Errorf("Standby = %08b, want none", ts.Standby)
	}
	if ts.Leader[SideP1] != 0 {
		t.Errorf("leader = %d, want member 0", ts.Leader[SideP1])
	}
}

func TestTeamState_SetStandby_SetsAndClearsOneSlot(t *testing.T) {
	ts := tagState(t, 2)
	ts.SetStandby(2, true)
	ts.SetStandby(3, true)
	ts.SetStandby(3, false)
	if !ts.IsStandby(2) || ts.IsStandby(3) || ts.IsStandby(0) || ts.Standby != 0b100 {
		t.Errorf("Standby = %08b, want only slot 2", ts.Standby)
	}
}

// changeTagOrder (char.go:6489-6514): a direct swap of the fighter's place
// with the place asked for; the leader is not changed.
func TestChangeTagOrder_SwapsPlacesAndKeepsTheLeader(t *testing.T) {
	ts := tagState(t, 3)
	if err := ts.ChangeTagOrder(0, 2); err != nil {
		t.Fatalf("ChangeTagOrder: %v", err)
	}
	if got, want := order(ts, 0, 2, 4), [4]int{2, 1, 0}; got != want {
		t.Errorf("MemberNo of slots 0, 2, 4 = %v, want %v", got, want)
	}
	if ts.Leader[SideP1] != 0 {
		t.Errorf("leader = member %d, want it unchanged (char.go:6460 comment: the order change does not change the team leader)", ts.Leader[SideP1])
	}
}

func TestChangeTagOrder_FromASlotNotFirst_SwapsItsOwnPlace(t *testing.T) {
	ts := tagState(t, 3)
	if err := ts.ChangeTagOrder(4, 1); err != nil {
		t.Fatalf("ChangeTagOrder: %v", err)
	}
	if got, want := order(ts, 0, 2, 4), [4]int{0, 2, 1}; got != want {
		t.Errorf("MemberNo of slots 0, 2, 4 = %v, want %v", got, want)
	}
}

func TestChangeTagOrder_InvalidMemberNumber_ReturnsIkemenWarningAndChangesNothing(t *testing.T) {
	for _, target := range []int{-1, 3, 99} {
		ts := tagState(t, 3)
		err := ts.ChangeTagOrder(0, target)
		if err == nil || !strings.Contains(err.Error(), "invalid member number for order swap") {
			t.Errorf("target %d: err = %v, want Ikemen GO's \"invalid member number for order swap\"", target, err)
		}
		if got, want := order(ts, 0, 2, 4), [4]int{0, 1, 2}; got != want {
			t.Errorf("target %d: MemberNo = %v, want %v unchanged", target, got, want)
		}
	}
}

func TestChangeTagOrder_NotATagTeam_DoesNothing(t *testing.T) {
	ts, err := NewTeamState(1, 0, [2]Team{{Mode: TeamSimul, Size: 2}, {Mode: TeamSimul, Size: 2}},
		fighterOn(SideP1, 1), fighterOn(SideP2, 1), fighterOn(SideP1, 1), fighterOn(SideP2, 1))
	if err != nil {
		t.Fatal(err)
	}
	if err := ts.ChangeTagOrder(0, 1); err != nil {
		t.Errorf("err = %v, want none: only Tag mode swaps (char.go:6491-6493)", err)
	}
	if got, want := order(ts, 0, 2), [4]int{0, 1}; got != want {
		t.Errorf("MemberNo = %v, want %v", got, want)
	}
}

// changeTagLeader (char.go:6517-6582), worked by hand for a side of slots
// 0, 2, 4 in that order.
func TestChangeTagLeader(t *testing.T) {
	tests := []struct {
		name       string
		dead       []int
		next       int
		wantOrder  [3]int // MemberNo of slots 0, 2, 4
		wantLeader int    // member (slot>>1)
	}{
		// The last member comes to the front, the others follow (reverse rotation).
		{"last member, all alive", nil, 4, [3]int{1, 2, 0}, 2},
		// A middle member comes to the front and the old leader goes to the last living place.
		{"middle member, all alive", nil, 2, [3]int{2, 0, 1}, 1},
		// With the last one dead the middle is the last living: plain move to the front.
		{"last living member, last one dead", []int{4}, 2, [3]int{1, 0, 2}, 1},
		// The leader stays leader; the dead member sinks to the end.
		{"same leader, a dead member sinks", []int{2}, 0, [3]int{0, 2, 1}, 0},
		// The old leader is dead: after the rotation it sinks behind the living.
		{"last member, old leader dead sinks", []int{0}, 4, [3]int{2, 1, 0}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ts := tagState(t, 3)
			for _, slot := range tt.dead {
				ts.Fighters[slot].Health = 0
			}
			ts.ChangeTagLeader(0, tt.next)
			if got := order(ts, 0, 2, 4); got != [4]int{tt.wantOrder[0], tt.wantOrder[1], tt.wantOrder[2]} {
				t.Errorf("MemberNo of slots 0, 2, 4 = %v, want %v", got[:3], tt.wantOrder)
			}
			if got := ts.Leader[SideP1]; got != tt.wantLeader {
				t.Errorf("leader = member %d, want %d", got, tt.wantLeader)
			}
		})
	}
}

func TestChangeTagLeader_IgnoredWhenNotTagOtherSideOrAbsent(t *testing.T) {
	ts := tagState(t, 3)
	ts.ChangeTagLeader(0, 1) // the other side's slot: char.go:6525-6527
	ts.ChangeTagLeader(0, 6) // no such member: char.go:6530-6532
	if got, want := order(ts, 0, 2, 4), [4]int{0, 1, 2}; got != want || ts.Leader[SideP1] != 0 {
		t.Errorf("MemberNo = %v, leader %d, want nothing changed", got, ts.Leader[SideP1])
	}
	simul, err := NewTeamState(1, 0, [2]Team{{Mode: TeamSimul, Size: 2}, {Mode: TeamSimul, Size: 2}},
		fighterOn(SideP1, 1), fighterOn(SideP2, 1), fighterOn(SideP1, 1), fighterOn(SideP2, 1))
	if err != nil {
		t.Fatal(err)
	}
	simul.ChangeTagLeader(0, 2)
	if simul.Leader[SideP1] != 0 || simul.MemberNo[2] != 1 {
		t.Errorf("a Simul side changed its leader: %d, MemberNo %d (char.go:6519-6521: Tag only)", simul.Leader[SideP1], simul.MemberNo[2])
	}
}

// partnerTag (char.go:5413-5426): slot = own + 2n + 2, wrapping past the
// numPartner-th member back to the start.
func TestPartnerTag(t *testing.T) {
	tests := []struct {
		name       string
		size       int
		slot, n    int
		want       int
		wantExists bool
	}{
		{"2 members, first partner", 2, 0, 0, 2, true},
		{"2 members, wraps to itself", 2, 0, 1, 0, true},
		{"2 members, second one's first partner wraps to the first", 2, 2, 0, 0, true},
		{"4 members, third partner", 4, 0, 2, 6, true},
		{"4 members, past the last wraps to itself", 4, 0, 3, 0, true},
		{"4 members, n 4 wraps to the next", 4, 0, 4, 2, true},
		{"n past the table", 4, 0, 5, 0, false},
		{"negative n reads 0", 2, 0, -3, 2, true},
		{"3 members, second partner", 3, 0, 1, 4, true},
		{"3 members, n 2 wraps to itself", 3, 0, 2, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ts := tagState(t, tt.size)
			got, ok := ts.PartnerTag(tt.slot, tt.n)
			if ok != tt.wantExists || (ok && got != tt.want) {
				t.Errorf("PartnerTag(%d, %d) = %d, %v, want %d, %v", tt.slot, tt.n, got, ok, tt.want, tt.wantExists)
			}
		})
	}
}

func TestPartnerTag_SlotOfNoFighter_IsNone(t *testing.T) {
	ts := tagState(t, 2)
	// Slot 2 + 2*1 + 2 = 6 wraps: for 2 members numPartner is 1, so n=2: p = 0+4+2 = 6, 3 > 1, p = 6-4 = 2.
	if got, ok := ts.PartnerTag(0, 2); !ok || got != 2 {
		t.Errorf("PartnerTag(0, 2) = %d, %v, want 2, true", got, ok)
	}
	ts.Present &^= 1 << 2
	if got, ok := ts.PartnerTag(0, 0); ok {
		t.Errorf("PartnerTag(0, 0) = %d, true, want none for an empty slot (char.go:5421-5424)", got)
	}
}
