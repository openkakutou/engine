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
// before the timeout.
func CheckTeamOutcome(state *match.TeamState) RoundResult {
	ko := [2]bool{sideKnockedOut(state, match.SideP1), sideKnockedOut(state, match.SideP2)}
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

func sideKnockedOut(state *match.TeamState, side match.Side) bool {
	knockedOut := true
	for slot := int(side); slot < match.MaxPlayers; slot += 2 {
		if !state.IsPresent(slot) {
			continue
		}
		if state.Fighters[slot].Health > 0 {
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
		if !state.IsPresent(slot) {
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
