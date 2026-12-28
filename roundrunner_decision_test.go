package engine

import (
	"fmt"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// The decision of a round is taken again at every step until over.hittime has passed (roundEndDecision, v1.0.0,
// system.go:1796-1798, 3326, 3495-3609; the matches drill-round-end and drill-round-end-life, a round each).
func TestRoundRunner_TheDecisionFollowsWhatHappensJustAfterIt(t *testing.T) {
	const timer = 60
	// loses makes a player lose life after the step that leaves so many ticks of time, or that many steps after the
	// fight.
	type loses struct{ player, timeLeft, after, life int }
	win := func(outcome round.Outcome, side match.Side) round.RoundResult {
		return round.RoundResult{Outcome: outcome, Winner: side}
	}
	for _, tt := range []struct {
		name    string
		losses  []loses
		lifeMax [2]int
		want    round.RoundResult
		perfect bool
	}{
		{"a KO in the last tick of the fight is won on time", []loses{{0, 50, 0, 500}, {1, 1, 0, 1000}}, [2]int{1000, 1000}, win(round.OutcomeTimeout, match.SideP1), false},
		{"a KO two ticks after the time is won on time", []loses{{0, 50, 0, 500}, {1, 0, 2, 1000}}, [2]int{1000, 1000}, win(round.OutcomeTimeout, match.SideP1), false},
		{"a life lost after the time changes the winner", []loses{{0, 50, 0, 500}, {1, 0, 5, 600}}, [2]int{1000, 1000}, win(round.OutcomeTimeout, match.SideP1), false},
		{"but not after over.hittime", []loses{{0, 50, 0, 500}, {1, 0, 15, 600}}, [2]int{1000, 1000}, win(round.OutcomeTimeout, match.SideP2), true},
		{"a perfect win on time is one no longer", []loses{{1, 50, 0, 300}, {0, 0, 3, 1}}, [2]int{1000, 1000}, win(round.OutcomeTimeout, match.SideP1), false},
		{"a KO in the tick after another is a double KO", []loses{{0, 50, 0, 1000}, {1, 0, 1, 1000}}, [2]int{1000, 1000}, win(round.OutcomeDoubleKO, 0), false},
		{"a KO two ticks after another is none", []loses{{0, 50, 0, 1000}, {1, 0, 2, 1000}}, [2]int{1000, 1000}, win(round.OutcomeKO, match.SideP2), true},
		{"the lives are compared in parts of the most", []loses{{0, 50, 0, 100}, {1, 50, 0, 200}}, [2]int{800, 1000}, win(round.OutcomeTimeout, match.SideP1), false},
		{"to a thousandth", []loses{{0, 50, 0, 100}, {1, 50, 0, 125}}, [2]int{800, 1000}, win(round.OutcomeTimeoutDraw, 0), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := timerRunner(t, timer)
			for i, most := range tt.lifeMax {
				if most == 1000 {
					continue
				}
				consts, err := evaluator.ParseConstants(strings.NewReader(fmt.Sprintf("[Data]\nlife = %d\n", most)))
				if err != nil {
					t.Fatal(err)
				}
				r.State.Fighters[i].Health, r.Runtimes[i].Context.Health, r.Runtimes[i].Context.Consts = most, most, consts
			}
			after := 0
			for !r.Over {
				if err := r.Step([2]input.TickInput{}, TickConfig{Bounds: testBounds()}); err != nil {
					t.Fatal(err)
				}
				if r.Clock.State() > 2 {
					after++
				}
				for _, l := range tt.losses {
					now := l.after == after && l.after > 0
					if after == 0 && l.after == 0 && r.Clock.State() == 2 {
						now = r.State.RoundTimer == l.timeLeft
					}
					if !now {
						continue
					}
					life := r.State.Fighters[l.player].Health - l.life
					r.State.Fighters[l.player].Health, r.Runtimes[l.player].Context.Health = life, life
					// The tick itself knocks out and decides: this KO happens between two.
					r.State.Fighters[l.player].KnockedOut = life <= 0
					if r.Decided.Outcome == round.OutcomeNone && life <= 0 {
						r.latch(round.RoundResult{Outcome: round.OutcomeKO, Winner: match.Side(1 - l.player)})
					}
				}
			}
			if r.Decided != tt.want || r.win.perfect != tt.perfect {
				t.Errorf("decided %+v, perfect %v, want %+v, %v", r.Decided, r.win.perfect, tt.want, tt.perfect)
			}
		})
	}
}

// The round is won over.hittime after it is decided: RoundsWon counts it and MatchOver holds from that tick on,
// where Win holds at once (stepRoundState, v1.0.0, system.go:3331-3349; matchOver, 1629; roundsWon,
// char.go:6109).
func TestRoundRunner_ARoundIsWonOverHitTimeAfterItsDecision(t *testing.T) {
	r := timerRunner(t, 60)
	r.EndsMatch = func(round.RoundResult) bool { return r.State.Round == 2 }
	for roundNo := 1; roundNo <= 2; roundNo++ {
		r.State.Fighters[1].Health, r.Runtimes[1].Context.Health = 500, 500
		for !r.Over {
			if err := r.Step([2]input.TickInput{}, TickConfig{Bounds: testBounds()}); err != nil {
				t.Fatal(err)
			}
			end := r.Runtimes[0].Context.RoundEnd
			won := r.Clock.Intro() <= -10
			wins := [2]int{roundNo - 1, 0}
			if won {
				wins[0]++
			}
			if end.Wins != wins || end.MatchOver != (won && roundNo == 2) {
				t.Fatalf("round %d, intro %d: wins %v, match over %v, want %v and %v", roundNo, r.Clock.Intro(), end.Wins, end.MatchOver, wins, won && roundNo == 2)
			}
		}
		if roundNo == 1 {
			if err := r.NextRound(); err != nil {
				t.Fatal(err)
			}
		}
	}
}
