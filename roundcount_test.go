package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// The two runners keep one count: a drawn round, then one won, then a drawn one both sides win. The round that is over
// is in Progress at once, in Before from the next one on, and the fighters read the same wins.
func TestRunners_CountTheRoundsOfTheMatch(t *testing.T) {
	for _, tt := range []struct {
		name string
		play func(t *testing.T, winner int) (progress, before round.Progress, read [2]int)
	}{
		{"one on one", countSolo(timerRunner(t, 60))},
		{"team", countTeam(simulRunner(t, 60))},
	} {
		t.Run(tt.name, func(t *testing.T) {
			last := round.Progress{MaxDraws: round.DefaultMaxDraws}
			for i, step := range []struct {
				winner int // -1 for a draw
				want   round.Progress
			}{
				{-1, round.Progress{RoundsPlayed: 1, Draws: 1, MaxDraws: 1}},
				{0, round.Progress{Wins: [2]int{1, 0}, RoundsPlayed: 2, Draws: 1, MaxDraws: 1}},
				{-1, round.Progress{Wins: [2]int{2, 1}, RoundsPlayed: 3, Draws: 1, MaxDraws: 1}},
			} {
				progress, before, read := tt.play(t, step.winner)
				if progress != step.want || before != last || read != step.want.Wins {
					t.Errorf("round %d: %+v after %+v, the fighters read %v, want %+v after %+v", i+1, progress, before, read, step.want, last)
				}
				last = step.want
			}
		})
	}
}

func countSolo(r *RoundRunner) func(*testing.T, int) (round.Progress, round.Progress, [2]int) {
	return func(t *testing.T, winner int) (round.Progress, round.Progress, [2]int) {
		t.Helper()
		if r.Over {
			if err := r.NextRound(); err != nil {
				t.Fatal(err)
			}
		}
		if winner >= 0 {
			r.State.Fighters[1-winner].Health, r.Runtimes[1-winner].Context.Health = 500, 500
		}
		for !r.Over {
			if err := r.Step([2]input.TickInput{}, TickConfig{Bounds: testBounds()}); err != nil {
				t.Fatal(err)
			}
		}
		return r.Progress(), r.Before, r.Runtimes[0].Context.RoundEnd.Wins
	}
}

func countTeam(r *TeamRunner) func(*testing.T, int) (round.Progress, round.Progress, [2]int) {
	return func(t *testing.T, winner int) (round.Progress, round.Progress, [2]int) {
		t.Helper()
		if r.Over {
			if err := r.NextRound(); err != nil {
				t.Fatal(err)
			}
		}
		if winner >= 0 {
			for slot := 1 - winner; slot < match.MaxPlayers; slot += 2 {
				if r.Match.State.IsPresent(slot) {
					r.Match.State.Fighters[slot].Health, r.Match.Runtimes[slot].Context.Health = 500, 500
				}
			}
		}
		r.stepUntil(t, 5000, func() bool { return r.Over })
		return r.Progress(), r.Before, r.Match.Runtimes[0].Context.RoundEnd.Wins
	}
}
