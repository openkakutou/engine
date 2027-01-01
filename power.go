package engine

import (
	"github.com/openkakutou/engine/v2/match"
)

// powerGiven is what a fighter was last given as its power: the side it
// counted for and the value, so that settlePower sees what it changed since.
type powerGiven struct {
	side  match.Side
	power int
}

// pooled reports whether a fighter of teamside side reads and feeds a team
// power: with PowerShare, any fighter but a neutral one, which owns its own
// (powerOwner, char.go:5486-5495).
func pooled(state *match.TeamState, side match.Side) bool {
	return state.Options.PowerShare && side >= 0
}

// pullPower gives the fighter the power of its current teamside at the start
// of its turn, Ikemen GO's single value on sys.chars[teamside][0]
// (powerOwner, char.go:5486-5495).
func pullPower(state *match.TeamState, rt *FighterRuntime, given *powerGiven) {
	side := rt.Context.Side
	if pooled(state, side) {
		rt.Context.Power = state.TeamPower[side]
	}
	*given = powerGiven{side: side, power: rt.Context.Power}
}

// roundEndedState is the RoundState from which the round is over (Ikemen GO's
// sys.intro below 0): the fighters' power no longer changes.
const roundEndedState = 3

// settlePower folds what the fighters did to their power since they were
// given it into the pools: each side's members' changes are added to its
// TeamPower, clamped once on the team's powerMax (powerAdd, setPower,
// char.go:9022-9044), and the pool is written to every member of the side. A
// side is written whenever a member changed its power, even when the changes
// cancel. A fighter that changed teamside since it was given its power takes
// the pool of its new side, without a change of its own.
// shortcut: a fighter moved to another teamside loses a power change it
// made in the same tick (Ikemen GO adds it to the new pool); upgrade when
// content changes teams and power in one tick.
func settlePower(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, given *[match.MaxPlayers]powerGiven, live []int) {
	var delta [2]int
	var changed [2]bool
	for _, i := range live {
		ctx := &runtimes[i].Context
		if ctx.RoundState >= roundEndedState && ctx.Side == given[i].side && ctx.Power != given[i].power {
			// setPower does nothing once the round has ended (char.go:9019-9024), but a ModifyPlayer powermax clamps the
			// power itself (bytecode.go:14623-14624).
			ctx.Power = min(given[i].power, ctx.PowerMax())
		}
		if !pooled(state, ctx.Side) {
			continue
		}
		if ctx.Side != given[i].side {
			pullPower(state, &runtimes[i], &given[i])
			continue
		}
		if ctx.Power != given[i].power {
			delta[ctx.Side] += ctx.Power - given[i].power
			changed[ctx.Side] = true
		}
	}
	for side := range changed {
		if !changed[side] {
			continue
		}
		owner := powerOwner(state, runtimes, live, match.Side(side))
		state.TeamPower[side] = runtimes[owner].Context.ClampPower(state.TeamPower[side] + delta[side])
		for _, i := range live {
			if runtimes[i].Context.Side == match.Side(side) {
				pullPower(state, &runtimes[i], &given[i])
			}
		}
	}
}

// sharePowerMax gives the members of each side that shares its power one power cap: the higher of its first
// member's and its last one's (SetupCharRoundStart, v1.0.0, system.go:4231-4244, where each member after the first
// writes over what the one before it wrote).
func sharePowerMax(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime) {
	if !state.Options.PowerShare {
		return
	}
	var most [2]int
	for slot := range match.MaxPlayers {
		if state.IsPresent(slot) && runtimes[slot].Context.Side >= 0 {
			first := &runtimes[slot&1].Context
			most[slot&1] = max(first.OwnPowerMax(), runtimes[slot].Context.OwnPowerMax())
		}
	}
	for slot := range match.MaxPlayers {
		if state.IsPresent(slot) {
			runtimes[slot].Context.Team.PowerMax = most[slot&1]
		}
	}
}

// powerOwner is the slot that owns the power of the team of teamside side: its
// first fighter on the field (sys.chars[teamside][0], char.go:5486-5495).
func powerOwner(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, live []int, side match.Side) int {
	for _, i := range live {
		if runtimes[i].Context.Side == side {
			return i
		}
	}
	return int(side)
}
