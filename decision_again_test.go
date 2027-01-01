package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// An untimed round never runs out of time: its round time is -1, never 0 (v1.0.0, system.go:3488-3491, 3625), so a decision
// that is taken back goes back whatever the timer of the host says.
func TestRoundRunner_AnUntimedRoundGoesBackToTheFight(t *testing.T) {
	r := timerRunner(t, 0)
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
	if r.Decided.Outcome != round.OutcomeKO {
		t.Fatalf("outcome with P2 neutral = %v, want a KO", r.Decided.Outcome)
	}
	r.State.Fighters[match.SideP2].Side = match.SideP2
	step()
	step()
	if r.Decided.Outcome != round.OutcomeNone || r.Clock.State() != 2 {
		t.Errorf("untimed, P2 back: outcome %v, round state %d, want none and 2", r.Decided.Outcome, r.Clock.State())
	}
}

func TestTeamRunner_AnUntimedRoundGoesBackToTheFight(t *testing.T) {
	r := simulRunner(t, 0)
	r.stepUntil(t, 600, func() bool { return r.Clock.State() == 2 })
	step := func() {
		t.Helper()
		if err := r.Step([match.MaxPlayers]input.TickInput{}, TickConfig{Bounds: testBounds()}); err != nil {
			t.Fatal(err)
		}
	}
	for _, slot := range []int{1, 3} {
		r.Match.State.Fighters[slot].Side = -1
	}
	step()
	step()
	if r.Decided.Outcome != round.OutcomeKO {
		t.Fatalf("outcome with a side neutral = %v, want a KO", r.Decided.Outcome)
	}
	for _, slot := range []int{1, 3} {
		r.Match.State.Fighters[slot].Side = match.SideP2
	}
	step()
	step()
	if r.Decided.Outcome != round.OutcomeNone || r.Clock.State() != 2 {
		t.Errorf("untimed, side back: outcome %v, round state %d, want none and 2", r.Decided.Outcome, r.Clock.State())
	}
}

// A player's KO puts the winType of the other side back to plain, whatever the finish type the round already had (lifeSet,
// v1.0.0, char.go:8747-8770): a perfect kind a decision left, taken back, does not survive the KO of a player of the same
// outcome (a simul side with LoseOnKO decided by the first KO, the second one dying within over.hittime).
func TestRoundRecord_ARealKOPutsTheOtherSidesKindBackToPlain(t *testing.T) {
	const full = 1000
	state := match.TeamState{Present: 0b11}
	var runtimes [match.MaxPlayers]FighterRuntime
	for slot := range runtimes {
		runtimes[slot].Context.LifeMax = full
		state.Fighters[slot].Side = match.Side(slot)
		state.Fighters[slot].Health = full / 2
	}
	state.Fighters[1].Health, state.Fighters[1].KnockedOut = 0, true
	result := round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP1}
	rec := roundRecord{result: result}
	rec.kinds[0].perfect = true
	rec.decide(result, &state, &runtimes, DefaultClutchThreshold)
	if got := rec.kindOf(result); got.perfect {
		t.Errorf("kind of P1's win = %+v, want the perfect one put back to plain by P2's KO (P1 is at half its life)", got)
	}
}

// A fighter in a get-hit move type that no hit has met has no striker (ghv.playerno is -2, char.go:1135) and first attack asks
// for one (char.go:12369): nobody is given it, and the side is not taken by it. Either of the two fighters may be the one.
func TestUpdateActionFlags_AFighterInAHitStateNoHitMetGivesNoFirstAttack(t *testing.T) {
	for _, victim := range []int{0, 1} {
		var runtimes [match.MaxPlayers]FighterRuntime
		runtimes[1].Context.Side = match.SideP2
		runtimes[victim].Context.MoveType = 'H'
		actors := []actor{{slot: 0}, {slot: 1}}
		updateActionFlags(&runtimes, []int{0, 1}, actors)
		if runtimes[0].Context.FirstAttack || runtimes[1].Context.FirstAttack {
			t.Fatalf("victim slot %d with no striker: a fighter was given the first attack", victim)
		}
		// A real hit on the other side then is still the first attack.
		other := 1 - victim
		runtimes[other].Context.MoveType = 'H'
		runtimes[other].Context.GetHit.HasStriker, runtimes[other].Context.GetHit.StrikerSlot = true, victim
		updateActionFlags(&runtimes, []int{0, 1}, actors)
		if !runtimes[victim].Context.FirstAttack {
			t.Errorf("victim slot %d: the first real hit was not given the first attack (its side was taken)", victim)
		}
	}
}

// A partner that hits its own teammate first takes the side away, and is not given the first attack: v1.0.0 keeps
// firstAttack[1 - the teamside of the fighter hit] = striker, and the trigger reads firstAttack[own teamside] == playerNo
// (char.go:12368-12371; bytecode.go:3321).
func TestUpdateActionFlags_APartnerThatHitsItsTeammateTakesTheFirstAttackWithoutHavingIt(t *testing.T) {
	var runtimes [match.MaxPlayers]FighterRuntime
	for slot := range runtimes {
		runtimes[slot].Context.Side = match.SideOfSlot(slot)
	}
	victim := &runtimes[0].Context
	victim.MoveType = 'H'
	victim.GetHit.HasStriker, victim.GetHit.StrikerSlot = true, 2
	live := []int{0, 1, 2, 3}
	actors := []actor{{slot: 0}, {slot: 1}, {slot: 2}, {slot: 3}}
	updateActionFlags(&runtimes, live, actors)
	if runtimes[2].Context.FirstAttack {
		t.Error("the partner that hit its teammate reads the first attack, want false: it is taken for the other side")
	}
	// The other side's first hit on a later tick is not the first attack any more: the round's is gone.
	runtimes[1].Context.MoveType = 'H'
	runtimes[1].Context.GetHit.HasStriker, runtimes[1].Context.GetHit.StrikerSlot = true, 0
	updateActionFlags(&runtimes, live, actors)
	if runtimes[0].Context.FirstAttack {
		t.Error("a hit of a later tick was given the first attack, want it gone with the tick that had one")
	}
}

// A side's combo is by teamside for the reads and for the hits added alike, and a neutral fighter's is 0 (comboCount, v1.0.0,
// char.go:5336-5341; addComboHits, fightscreen.go:6059-6063).
func TestAddComboHits_GoesToTheFightersOfTheTeamside(t *testing.T) {
	state := match.TeamState{Present: 0b1111}
	var runtimes [match.MaxPlayers]FighterRuntime
	for slot, side := range [4]match.Side{0, 1, 1, -1} {
		runtimes[slot].Context.Side = side
	}
	addComboHits(&state, &runtimes, 1, 2)
	var got [4]int
	for slot := range got {
		got[slot] = runtimes[slot].Context.ComboCount
	}
	if want := [4]int{0, 2, 2, 0}; got != want {
		t.Errorf("combos after 2 hits for teamside 1 = %v, want %v (slot 2 is of teamside 1 whatever its slot)", got, want)
	}
}

func TestEvaluate_TheComboOfANeutralFighterIsZero(t *testing.T) {
	ctx := evaluator.Context{ComboCount: 5}
	ctx.Side = -1
	if v, err := evaluator.Evaluate("ComboCount", ctx); err != nil || v.Int() != 0 {
		t.Errorf("ComboCount of a neutral fighter = %v, %v, want 0", v, err)
	}
}

// A player that stands again and is knocked out once more puts the other side's kind back to plain once more (lifeSet, at each
// KO of a player that is alive, v1.0.0, char.go:8747-8770).
func TestRoundRecord_ASecondKOOfTheSamePlayerPutsTheKindBackToPlainAgain(t *testing.T) {
	const full = 1000
	state := match.TeamState{Present: 0b11}
	var runtimes [match.MaxPlayers]FighterRuntime
	for slot := range runtimes {
		runtimes[slot].Context.LifeMax = full
		state.Fighters[slot].Side = match.Side(slot)
		state.Fighters[slot].Health = full / 2
	}
	result := round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP1}
	var rec roundRecord
	state.Fighters[1].KnockedOut = true
	rec.decide(result, &state, &runtimes, DefaultClutchThreshold)
	rec.kinds[0].perfect = true
	state.Fighters[1].KnockedOut = false
	rec.seeKnockOuts(&state)
	state.Fighters[1].KnockedOut = true
	rec.decide(result, &state, &runtimes, DefaultClutchThreshold)
	if rec.kinds[0].perfect {
		t.Error("the perfect kind survived the second KO of the same player, want it back to plain")
	}
}
