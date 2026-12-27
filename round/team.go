package round

import (
	"math"

	"github.com/openkakutou/engine/v2/match"
)

// CheckTeamOutcome is CheckOutcome for a match with several fighters per side
// (Ikemen GO system.go:3581-3655, commit 54d4148a). A side is knocked out when
// all its present members are; one dead member is enough when its slot is in
// state.LoseOnKO. Both sides knocked out is a double KO. With the timer at 0
// and no KO, the team with the higher score wins: a team's score is the sum of
// its members' life over life max, divided by the team size in Simul and Tag,
// compared after round(score*1000); equal scores are a draw. A KO is checked
// before the timeout. The KO is the fighters' flag, not their life, and a member that belongs to no side counts for
// neither (v1.0.0, system.go:3525-3536, 3560-3573).
func CheckTeamOutcome(state *match.TeamState) RoundResult {
	return outcomeOf(state, true)
}

// CheckAgain is the result of a round already decided, now, at the clock's step about to be made: Ikemen GO asks
// again at every step until over.hittime has passed (roundEnded, v1.0.0, system.go:1796-1798, 3326). A KO counts
// in the step after the decision too, and then only the time, when it has run out (3586-3595). It is that of the
// round when nothing says otherwise, and ok is false once it can change no more.
func (c *Clock) CheckAgain(state *match.TeamState, untimed bool, decided RoundResult) (result RoundResult, ok bool) {
	if c.dialogue || c.intro > 0 || c.Ended() {
		return decided, false
	}
	now := outcomeOf(state, c.intro >= -1)
	timeout := now.Outcome == OutcomeTimeout || now.Outcome == OutcomeTimeoutDraw
	if now.Outcome == OutcomeNone || timeout && untimed {
		return decided, true
	}
	return now, true
}

// outcomeOf is CheckTeamOutcome, with the KOs left out unless koCounts.
func outcomeOf(state *match.TeamState, koCounts bool) RoundResult {
	ko := [2]bool{koCounts && KnockedOut(state, match.SideP1), koCounts && KnockedOut(state, match.SideP2)}
	switch {
	case ko[match.SideP1] && ko[match.SideP2]:
		return RoundResult{Outcome: OutcomeDoubleKO}
	case ko[match.SideP1]:
		return RoundResult{Outcome: OutcomeKO, Winner: match.SideP2}
	case ko[match.SideP2]:
		return RoundResult{Outcome: OutcomeKO, Winner: match.SideP1}
	}
	if state.RoundTimer > 0 {
		return RoundResult{}
	}
	p1, p2 := teamScore(state, match.SideP1), teamScore(state, match.SideP2)
	// A full-life team still beats one just short of it, though both round to
	// the same thousandth (system.go:3629-3630).
	if math.Round(float64(p1*1000)) == math.Round(float64(p2*1000)) && (p1 >= 1) == (p2 >= 1) {
		return RoundResult{Outcome: OutcomeTimeoutDraw}
	}
	if p1 < p2 {
		return RoundResult{Outcome: OutcomeTimeout, Winner: match.SideP2}
	}
	return RoundResult{Outcome: OutcomeTimeout, Winner: match.SideP1}
}

// KnockedOut reports a side whose present members are all knocked out, or one whose KO is enough (LoseOnKO).
func KnockedOut(state *match.TeamState, side match.Side) bool {
	knockedOut := true
	for slot := int(side); slot < match.MaxPlayers; slot += 2 {
		if !state.IsPresent(slot) || state.Fighters[slot].Side < 0 {
			continue
		}
		if !state.Fighters[slot].KnockedOut {
			knockedOut = false
		} else if state.LoseOnKO&(1<<slot) != 0 {
			return true
		}
	}
	return knockedOut
}

func teamScore(state *match.TeamState, side match.Side) float32 {
	team := state.Teams[side]
	var score float32
	for slot := int(side); slot < match.MaxPlayers; slot += 2 {
		if !state.IsPresent(slot) || state.Fighters[slot].Side < 0 {
			continue
		}
		life := float32(state.Fighters[slot].Health)
		if team.Mode == match.TeamSimul || team.Mode == match.TeamTag {
			life /= float32(team.Size)
		}
		score += life / float32(state.LifeMax[slot])
	}
	return score
}
