package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/round"
)

// A match won without losing a round adds one to its winner's matches in a row, a round lost ends the loser's
// (stepRoundState, v1.0.0, system.go:3331-3349).
func TestRoundRunner_ConsecutiveWins(t *testing.T) {
	for _, tt := range []struct {
		name    string
		winners []int // of each round, the last of which ends the match
		after   [][2]int
	}{
		{"every round won", []int{0, 0}, [][2]int{{2, 0}, {3, 0}}},
		{"a round lost on the way", []int{1, 0, 0}, [][2]int{{0, 1}, {0, 0}, {0, 0}}},
		{"the match lost", []int{1, 1}, [][2]int{{0, 1}, {0, 2}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := timerRunner(t, 60)
			r.EndsMatch = func(round.RoundResult) bool { return r.State.Round == len(tt.winners) }
			r.ConsecutiveWins = [2]int{2, 1}
			if tt.winners[0] == 0 {
				r.ConsecutiveWins[1] = 5 // ended by the first round
			}
			for i, winner := range tt.winners {
				before, loser := r.ConsecutiveWins, 1-winner
				r.State.Fighters[loser].Health, r.Runtimes[loser].Context.Health = 500, 500
				for !r.Over {
					if err := r.Step([2]input.TickInput{}, TickConfig{Bounds: testBounds()}); err != nil {
						t.Fatal(err)
					}
					want := before
					if r.Clock.Won() {
						want = tt.after[i]
					}
					if got := r.Runtimes[0].Context.RoundEnd.ConsecutiveWins; got != want || r.ConsecutiveWins != want {
						t.Fatalf("round %d, intro %d: the fighters read %v, the runner has %v, want %v", i+1, r.Clock.Intro(), got, r.ConsecutiveWins, want)
					}
				}
				if i+1 < len(tt.winners) {
					if err := r.NextRound(); err != nil {
						t.Fatal(err)
					}
				}
			}
		})
	}
}

// Two draws: the first changes nothing, the second is won by both sides, which ends the match and both streaks.
func TestRoundRunner_ConsecutiveWins_ADrawBothSidesWinEndsBoth(t *testing.T) {
	r := timerRunner(t, 60)
	r.EndsMatch = func(round.RoundResult) bool { return r.State.Round == 2 }
	r.ConsecutiveWins = [2]int{2, 1}
	for i, want := range [][2]int{{2, 1}, {0, 0}} {
		if i > 0 {
			if err := r.NextRound(); err != nil {
				t.Fatal(err)
			}
		}
		for !r.Over {
			if err := r.Step([2]input.TickInput{}, TickConfig{Bounds: testBounds()}); err != nil {
				t.Fatal(err)
			}
		}
		if r.ConsecutiveWins != want {
			t.Errorf("after draw %d: %v, want %v", i+1, r.ConsecutiveWins, want)
		}
	}
	if got := r.Runtimes[0].Context.RoundEnd.Wins; got != [2]int{1, 1} {
		t.Errorf("wins %v, want one each", got)
	}
}
