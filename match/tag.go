package match

import "fmt"

// maxPartnerTag is the last n of partnerTag(n): Ikemen GO's table holds
// twelve players, six per side less the two of the team's first slots
// (char.go:5414-5416).
const maxPartnerTag = 4

// PartnerTag is the slot of partnerTag(n) for the fighter of slot (Ikemen GO
// char.go:5413-5426): the member n+1 places after it in the table, past the
// last member wrapping back to the first (so it can be the fighter itself).
// A negative n reads as 0. ok is false past the table or for an empty slot.
func (t *TeamState) PartnerTag(slot, n int) (partner int, ok bool) {
	n = max(n, 0)
	if n > maxPartnerTag {
		return 0, false
	}
	partner = slot + n<<1 + 2
	numPartner := t.numPartner(slot)
	if partner>>1 > numPartner {
		partner -= numPartner*2 + 2
	}
	if partner < 0 || partner >= MaxPlayers || !t.IsPresent(partner) {
		return 0, false
	}
	return partner, true
}

// numPartner is char.go:6179-6184: the other members of a Simul or Tag side.
func (t *TeamState) numPartner(slot int) int {
	team := t.Teams[SideOfSlot(slot)]
	mode := team.Effective()
	if mode != TeamSimul && mode != TeamTag {
		return 0
	}
	return team.Size - 1
}

// isTag reports that the side of slot fights in Tag mode.
func (t *TeamState) isTag(slot int) bool {
	return t.Teams[SideOfSlot(slot)].Effective() == TeamTag
}

// teamOrder lists the present slots of the side of slot by member number
// (getTeamOrder, char.go:6446-6469), and how many there are.
func (t *TeamState) teamOrder(slot int) (order [MaxTeamSize]int, count int) {
	side := int(SideOfSlot(slot))
	for member := 0; member < t.Teams[side].Size && member < MaxTeamSize; member++ {
		if member*2+side < MaxPlayers && t.IsPresent(member*2+side) {
			order[count] = member*2 + side
			count++
		}
	}
	for i := 1; i < count; i++ {
		for j := i; j > 0 && t.MemberNo[order[j]] < t.MemberNo[order[j-1]]; j-- {
			order[j], order[j-1] = order[j-1], order[j]
		}
	}
	return order, count
}

// setOrder gives the members of order their place in it (updateTeamOrder,
// char.go:6473-6487); the leader does not change.
func (t *TeamState) setOrder(order *[MaxTeamSize]int, count int) {
	for place := 0; place < count; place++ {
		t.MemberNo[order[place]] = place
	}
}

// ChangeTagOrder swaps the place of the fighter of slot in its team with the
// place target, 0 for the first (changeTagOrder, char.go:6489-6514). Only a
// Tag side changes, and its leader stays; a place the team does not have is
// an error carrying Ikemen GO's warning, with nothing changed.
func (t *TeamState) ChangeTagOrder(slot, target int) error {
	if !t.isTag(slot) {
		return nil
	}
	order, count := t.teamOrder(slot)
	current := t.MemberNo[slot]
	if current < 0 || current >= count {
		current = count - 1
	}
	if target < 0 || target >= count {
		return fmt.Errorf("invalid member number for order swap: %d", target+1)
	}
	order[current], order[target] = order[target], order[current]
	t.setOrder(&order, count)
	return nil
}

// moveMember moves the entry at from to place to, shifting the ones between
// (sliceMove, common.go:919-929).
func moveMember(order *[MaxTeamSize]int, from, to int) {
	value := order[from]
	for from < to {
		order[from] = order[from+1]
		from++
	}
	for from > to {
		order[from] = order[from-1]
		from--
	}
	order[to] = value
}

// ChangeTagLeader makes the fighter of slot next the leader of the team of
// slot (changeTagLeader, char.go:6517-6582): it comes to the front, the old
// leader going to the last living place unless next was the last living one,
// and the dead sink to the end. Only a Tag side changes, and only to a member
// of its own side that exists.
func (t *TeamState) ChangeTagLeader(slot, next int) {
	if !t.isTag(slot) || next&1 != slot&1 || next < 0 || next >= MaxPlayers || !t.IsPresent(next) {
		return
	}
	order, count := t.teamOrder(slot)
	nextPlace := t.MemberNo[next]
	if nextPlace > 0 && nextPlace < count {
		lastAlive := 0
		for place := count - 1; place >= 0; place-- {
			if t.Fighters[order[place]].Health > 0 {
				lastAlive = place
				break
			}
		}
		moveMember(&order, nextPlace, 0)
		if nextPlace < lastAlive && lastAlive > 1 {
			moveMember(&order, 1, lastAlive)
		}
	}
	// The dead sink to the end instead of rotating (char.go:6564-6575).
	processed := 0
	for place := 1; place < count && processed < count; place++ {
		processed++
		if t.Fighters[order[place]].Health <= 0 {
			moveMember(&order, place, count-1)
			place--
		}
	}
	t.Leader[SideOfSlot(slot)] = order[0] >> 1
	t.setOrder(&order, count)
}
