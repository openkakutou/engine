package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// winnerPerfect is checkPerfect (system.go:3555-3564, 3598-3599, 3633-3634):
// the winning side, every present member of it, on standby or not, at full
// life; only a KO or a timeout win can be perfect.
func TestWinnerPerfect_ByOutcomeSideAndMembers(t *testing.T) {
	const full = 1000
	cases := []struct {
		name    string
		outcome round.Outcome
		winner  match.Side
		present uint8
		standby uint8
		sides   [match.MaxPlayers]match.Side
		health  [match.MaxPlayers]int
		want    bool
	}{
		{"P1 side KO win, both members full", round.OutcomeKO, match.SideP1, 0b1111, 0, [8]match.Side{0, 1, 0, 1}, [8]int{full, 0, full, 0}, true},
		{"P2 side KO win, both members full", round.OutcomeKO, match.SideP2, 0b1111, 0, [8]match.Side{0, 1, 0, 1}, [8]int{0, full, 0, full}, true},
		{"P2 side KO win, the second member short", round.OutcomeKO, match.SideP2, 0b1111, 0, [8]match.Side{0, 1, 0, 1}, [8]int{0, full, 0, full - 1}, false},
		{"P2 side KO win, the losers' life does not count", round.OutcomeKO, match.SideP2, 0b1111, 0, [8]match.Side{0, 1, 0, 1}, [8]int{1, full, 1, full}, true},
		{"timeout win, both members full", round.OutcomeTimeout, match.SideP1, 0b1111, 0, [8]match.Side{0, 1, 0, 1}, [8]int{full, 10, full, 10}, true},
		{"timeout win, one member short", round.OutcomeTimeout, match.SideP1, 0b1111, 0, [8]match.Side{0, 1, 0, 1}, [8]int{full, 10, full - 1, 10}, false},
		{"a winning member absent from the field does not count", round.OutcomeKO, match.SideP1, 0b1011, 0, [8]match.Side{0, 1, 0, 1}, [8]int{full, 0, 0, 0}, true},
		{"a winning member on standby short of life counts", round.OutcomeKO, match.SideP1, 0b1111, 0b0100, [8]match.Side{0, 1, 0, 1}, [8]int{full, 0, 400, 0}, false},
		{"a winning member on standby at full life is perfect", round.OutcomeKO, match.SideP1, 0b1111, 0b0100, [8]match.Side{0, 1, 0, 1}, [8]int{full, 0, full, 0}, true},
		{"a neutral member short of life is left out", round.OutcomeKO, match.SideP1, 0b1111, 0, [8]match.Side{0, 1, -1, 1}, [8]int{full, 0, 5, 0}, true},
		{"double KO is never perfect", round.OutcomeDoubleKO, match.SideP1, 0b1111, 0, [8]match.Side{0, 1, 0, 1}, [8]int{full, full, full, full}, false},
		{"timeout draw is never perfect", round.OutcomeTimeoutDraw, match.SideP1, 0b1111, 0, [8]match.Side{0, 1, 0, 1}, [8]int{full, full, full, full}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			state := match.TeamState{Present: c.present, Standby: c.standby}
			var runtimes [match.MaxPlayers]FighterRuntime
			for slot := range runtimes {
				state.Fighters[slot].Side = c.sides[slot]
				state.Fighters[slot].Health = c.health[slot]
				runtimes[slot].Context.LifeMax = full
			}
			got := winnerPerfect(round.RoundResult{Outcome: c.outcome, Winner: c.winner}, &state, runtimes[:])
			if got != c.want {
				t.Errorf("winnerPerfect = %v, want %v", got, c.want)
			}
		})
	}
}
