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

// CheckAgain is the decision of a round already decided, taken again at the step about to be made, until over.hittime has
// passed (roundEnded, v1.0.0, system.go:1796-1798, 3326). With neither a KO nor the time holding, the round was not decided:
// the clock goes back to the fight (3488-3491). A KO counts whatever the intro, though only one at -1 or later gives the
// finish (3586-3595). An untimed round has no time to run out (its time is -1). ok is false once it can change no more.
func (c *Clock) CheckAgain(state *match.TeamState, untimed bool, decided RoundResult) (result RoundResult, ok bool) {
	if c.dialogue || c.intro > 0 || c.Ended() {
		return decided, false
	}
	if held := c.withTime(outcomeOf(state, true), untimed); held.Outcome == OutcomeNone {
		c.intro = max(c.intro, 0)
		return RoundResult{}, true
	}
	now := c.withTime(outcomeOf(state, c.intro >= -1), untimed)
	if now.Outcome == OutcomeNone {
		return decided, true
	}
	return now, true
}

// withTime is an outcome without the time over when the round has no time to run out.
func (c *Clock) withTime(o RoundResult, untimed bool) RoundResult {
	if untimed && (o.Outcome == OutcomeTimeout || o.Outcome == OutcomeTimeoutDraw) {
		return RoundResult{}
	}
	return o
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
