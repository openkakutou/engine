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
			if r.Decided != tt.want || r.record.kindOf(r.Decided).perfect != tt.perfect {
				t.Errorf("decided %+v, perfect %v, want %+v, %v", r.Decided, r.record.kindOf(r.Decided).perfect, tt.want, tt.perfect)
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

// A round decided only because a side has none but neutral fighters goes on once a fighter is back on it, while
// over.hittime has not passed: the decision is taken again at each step, and with neither a KO nor the time left the
// round is in the fight again (stepRoundState, v1.0.0, system.go:3326, 3488-3491, 3495-3625).
func TestRoundRunner_ADecisionThatNoLongerHoldsLetsTheRoundGoOn(t *testing.T) {
	r := timerRunner(t, 6000)
	cfg := TickConfig{Bounds: testBounds()}
	step := func() {
		t.Helper()
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
	}
	for r.Clock.State() != 2 {
		step()
	}
	r.State.Fighters[match.SideP2].Side = -1
	step()
	step()
	if r.Decided.Outcome != round.OutcomeKO || r.Clock.State() != 3 {
		t.Fatalf("with P2 neutral: outcome %v, round state %d, want a KO and 3", r.Decided.Outcome, r.Clock.State())
	}
	r.State.Fighters[match.SideP2].Side = match.SideP2
	step()
	step()
	if r.Decided.Outcome != round.OutcomeNone || r.Clock.State() != 2 {
		t.Errorf("with P2 back: outcome %v, round state %d, want none and 2", r.Decided.Outcome, r.Clock.State())
	}
	// What the fighters read of the decision stays (winTeam, finishType): P1 has won in RoundState 2.
	if end := r.Runtimes[0].Context.RoundEnd; !end.Decided || end.Winner != match.SideP1 || !end.KO {
		t.Errorf("P1 reads the decision %+v in the fight again, want the KO P1 won", end)
	}
}

// A round decided steps once in a tick, on its first frame, a round in the fight on the last one: a tick of several frames (the KO
// slow motion) that takes the round back to the fight steps it again with the fight on, and the time goes down once more
// (stepRoundState, v1.0.0, system.go:3316-3323; fightscreen.go:3475-3477, 3485-3487). The recording probe-side has it in
// ticks 161-171 and not in 411-421, where the slow motion is over.
func TestRoundRunner_ATickOfSeveralFramesThatGoesBackToTheFightStepsTheTimeAgain(t *testing.T) {
	for name, slow := range map[string]round.Slow{"slow motion": {Time: 60, Speed: 0.25}, "no slow motion": {}} {
		t.Run(name, func(t *testing.T) {
			r := timerRunner(t, 6000)
			r.timings.Slow = slow
			cfg := TickConfig{Bounds: testBounds()}
			step := func() int {
				t.Helper()
				if err := r.Step([2]input.TickInput{}, cfg); err != nil {
					t.Fatal(err)
				}
				return r.State.RoundTimer
			}
			for r.Clock.State() != 2 {
				step()
			}
			r.State.Fighters[match.SideP2].Side = -1
			step()
			decided := step()
			between := step()
			r.State.Fighters[match.SideP2].Side = match.SideP2
			back := step()
			if between != decided {
				t.Fatalf("time went from %d to %d while decided, want it held", decided, between)
			}
			want := between
			if slow.Time > 0 {
				want--
			}
			if back != want {
				t.Errorf("time went from %d to %d in the step that went back, want %d", between, back, want)
			}
			if counted := r.Last.FightTime; counted != (slow.Time > 0) {
				t.Errorf("the step that went back counts as fight time = %v, want %v: it did when the time went down", counted, slow.Time > 0)
			}
		})
	}
}

// The decision a round takes back stays for the triggers that read it, as v1.0.0 keeps finishType, winTeam and winType
// until the next round (system.go:2476-2479, 3488-3491): Win and WinPerfect keep what the last decision said in RoundState
// 2, and a side that was given the perfect kind by a decision nobody won keeps it for the next (recording probe-side, ticks
// 221-282: the 15000 of the perfect bonus).
func TestRoundRecord_ThePerfectKindOfATwoNeutralSidesDecisionIsKeptForTheNextOne(t *testing.T) {
	const full = 1000
	state := match.TeamState{Present: 0b11}
	var runtimes [match.MaxPlayers]FighterRuntime
	for slot := range runtimes {
		runtimes[slot].Context.LifeMax = full
		state.Fighters[slot].Side = match.Side(slot)
		state.Fighters[slot].Health = full
	}
	var rec roundRecord
	// Both sides neutral: each one is knocked out and none has a fighter, so both are perfect.
	state.Fighters[0].Side, state.Fighters[1].Side = -1, -1
	rec.decide(round.RoundResult{Outcome: round.OutcomeDoubleKO}, &state, &runtimes, DefaultClutchThreshold)
	if rec.kinds[0].perfect != true || rec.kinds[1].perfect != true {
		t.Fatalf("kinds after the decision of two neutral sides = %+v, want both perfect", rec.kinds)
	}
	// P1 is back and wins with a life short of the top: the perfect kind it had stays.
	state.Fighters[0].Side, state.Fighters[0].Health = match.SideP1, full/2
	rec.decide(round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP1}, &state, &runtimes, DefaultClutchThreshold)
	if got := rec.kindOf(round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP1}); !got.perfect {
		t.Errorf("kind of P1's win = %+v, want the perfect one it kept", got)
	}
}

// A fighter's combo is that of its teamside: what a neutral fighter is hit by counts for nobody, so a combo on one ends at once
// (the lifebar finds no fighter of teamside 0 or 1 hit, v1.0.0, fightscreen.go:5473, 2505-2508).
func TestUpdateActionFlags_TheHitsOfANeutralFighterCountForNoCombo(t *testing.T) {
	var runtimes [match.MaxPlayers]FighterRuntime
	attacker, defender := &runtimes[match.SideP1].Context, &runtimes[match.SideP2].Context
	attacker.ComboCount = 1
	defender.Side = -1
	defender.MoveType, defender.ReceivedHits = 'H', 1
	updateActionFlags(&runtimes, []int{0, 1}, []actor{{slot: 0}, {slot: 1}})
	if attacker.ComboCount != 0 {
		t.Errorf("combo of a fighter that hit a neutral one = %d, want 0", attacker.ComboCount)
	}
	if attacker.FirstAttack {
		t.Error("the first attack of the round went to the fighter that hit a neutral one: only a fighter of teamside 0 or 1 hit gives it (char.go:12368)")
	}
}
