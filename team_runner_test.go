package engine

import (
	"strings"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

var fastTimings = round.Timings{StartWaitTime: 5, CtrlTime: 5, OverWaitTime: 5, OverWinTime: 5, OverTime: 5}

func bodySetup(team match.Team, xs ...float64) TeamSetup {
	setup := TeamSetup{Team: team}
	for _, x := range xs {
		facing := match.FacingRight
		if x > 0 {
			facing = match.FacingLeft
		}
		setup.Members = append(setup.Members, TeamMember{Program: bodyProgram(), Start: at(x, facing)})
	}
	return setup
}

func simulRunner(t *testing.T, timer int) *TeamRunner {
	t.Helper()
	sides := [2]TeamSetup{
		bodySetup(match.Team{Mode: match.TeamSimul, Size: 2}, -300, -200),
		bodySetup(match.Team{Mode: match.TeamSimul, Size: 2}, 300, 200),
	}
	r, err := NewTeamRunner(sides, match.DefaultTeamOptions(), timer, fastTimings, 5)
	if err != nil {
		t.Fatalf("NewTeamRunner: %v", err)
	}
	return r
}

// stepUntil steps the runner until done reports true, failing after limit ticks.
func (r *TeamRunner) stepUntil(t *testing.T, limit int, done func() bool) {
	t.Helper()
	for tick := 0; !done(); tick++ {
		if tick > limit {
			t.Fatalf("not reached after %d ticks (clock state %d)", limit, r.Clock.State())
		}
		if err := r.Step([match.MaxPlayers]input.TickInput{}, TickConfig{Bounds: testBounds()}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestNewTeamRunner_StartsEveryMemberAtItsLifeMaxAndTheSeed(t *testing.T) {
	sides := [2]TeamSetup{
		bodySetup(match.Team{Mode: match.TeamSingle, Size: 1}, -100),
		bodySetup(match.Team{Mode: match.TeamSimul, Size: 2}, 100, 200),
	}
	sides[1].Members[0].Start.Health = 600
	options := match.DefaultTeamOptions()
	options.SingleVsTeamLife = 150
	r, err := NewTeamRunner(sides, options, 99*60, fastTimings, 7)
	if err != nil {
		t.Fatal(err)
	}
	if r.Match.State.RandSeed != 7 || r.Match.State.Round != 1 || r.Match.State.RoundTimer != 99*60 {
		t.Errorf("state seed %d round %d timer %d, want 7, 1, %d", r.Match.State.RandSeed, r.Match.State.Round, r.Match.State.RoundTimer, 99*60)
	}
	// system.go:4352-4358: the Single side facing a team gets 150% of 1000.
	want := map[int]int{0: 1500, 1: 600, 3: 1000}
	for slot, life := range want {
		if got := r.Match.State.Fighters[slot].Health; got != life {
			t.Errorf("slot %d health = %d, want %d", slot, got, life)
		}
		if got := r.Match.Runtimes[slot].Context.Health; got != life {
			t.Errorf("slot %d runtime health = %d, want %d", slot, got, life)
		}
	}
}

func TestNewTeamRunner_InvalidSetup_ReturnsErrorNamingTheProblem(t *testing.T) {
	good := bodySetup(match.Team{Mode: match.TeamSingle, Size: 1}, 100)
	tests := []struct {
		name  string
		sides [2]TeamSetup
		want  string
	}{
		{"fewer members than the team size", [2]TeamSetup{good, bodySetup(match.Team{Mode: match.TeamSimul, Size: 2}, 100)}, "side 1"},
		{"invalid team", [2]TeamSetup{good, bodySetup(match.Team{Mode: match.TeamSimul, Size: 9}, 1, 2, 3, 4, 5, 6, 7, 8, 9)}, "side 1"},
		{"member without states", [2]TeamSetup{good, {Team: match.Team{Mode: match.TeamSingle, Size: 1}, Members: []TeamMember{{Start: at(100, match.FacingLeft)}}}}, "slot 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewTeamRunner(tt.sides, match.DefaultTeamOptions(), 100, fastTimings, 1)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want one containing %q", err, tt.want)
			}
		})
	}
}

func TestTeamRunner_ReachesTheFightWithEveryPresentMemberInControl(t *testing.T) {
	r := simulRunner(t, 600)
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
	for slot := 0; slot < 4; slot++ {
		if !r.Match.Runtimes[slot].Context.Ctrl {
			t.Errorf("slot %d has no control at the fight start", slot)
		}
	}
}

func TestTeamRunner_OneSideMemberKnockedOutOfTwo_TheRoundGoesOn(t *testing.T) {
	r := simulRunner(t, 600)
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
	r.Match.State.Fighters[1].Health, r.Match.State.Fighters[1].KnockedOut = 0, true
	r.Match.Runtimes[1].Context.Health, r.Match.Runtimes[1].Context.KnockedOut = 0, true
	r.stepUntil(t, 20, func() bool { return r.Match.State.RoundTimer < 580 })
	if r.Decided.Outcome != round.OutcomeNone {
		t.Errorf("decided = %+v after one of two members fell, want the round to go on", r.Decided)
	}
}

func TestTeamRunner_EveryMemberOfASideKnockedOut_EndsTheRoundThroughThePoses(t *testing.T) {
	r := simulRunner(t, 600)
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
	for _, slot := range []int{1, 3} {
		r.Match.State.Fighters[slot].Health, r.Match.State.Fighters[slot].KnockedOut = 0, true
		r.Match.Runtimes[slot].Context.Health, r.Match.Runtimes[slot].Context.KnockedOut = 0, true
	}
	r.stepUntil(t, 300, func() bool { return r.Over })
	want := round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP1}
	if r.Decided != want {
		t.Errorf("decided = %+v, want %+v", r.Decided, want)
	}
}

func TestTeamRunner_TimerRunningOut_DecidesByAverageRatio(t *testing.T) {
	r := simulRunner(t, 30)
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
	// P1 side 1000/1000 and 300/1000: 0.65; P2 side 500/1000 twice: 0.5.
	r.Match.State.Fighters[2].Health, r.Match.Runtimes[2].Context.Health = 300, 300
	for _, slot := range []int{1, 3} {
		r.Match.State.Fighters[slot].Health, r.Match.Runtimes[slot].Context.Health = 500, 500
	}
	r.stepUntil(t, 100, func() bool { return r.Decided.Outcome != round.OutcomeNone })
	want := round.RoundResult{Outcome: round.OutcomeTimeout, Winner: match.SideP1}
	if r.Decided != want {
		t.Errorf("decided = %+v, want %+v", r.Decided, want)
	}
}

func TestTeamRunner_NextRound_ResetsEveryMemberToItsLifeMaxAndKeepsTheSeedStream(t *testing.T) {
	r := simulRunner(t, 600)
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
	for slot, health := range map[int]int{0: 10, 1: 0, 2: 400, 3: 0} {
		r.Match.State.Fighters[slot].Health, r.Match.State.Fighters[slot].KnockedOut = health, health == 0
		r.Match.Runtimes[slot].Context.Health, r.Match.Runtimes[slot].Context.KnockedOut = health, health == 0
	}
	r.stepUntil(t, 300, func() bool { return r.Over })
	seed := r.Match.State.RandSeed
	if err := r.NextRound(); err != nil {
		t.Fatal(err)
	}
	if r.Over || r.Decided.Outcome != round.OutcomeNone || r.Match.State.Round != 2 || r.Clock.State() != 0 {
		t.Errorf("after NextRound: over %v, decided %+v, round %d, clock state %d; want a fresh round 2", r.Over, r.Decided, r.Match.State.Round, r.Clock.State())
	}
	if r.Match.State.RandSeed != seed {
		t.Errorf("seed = %d, want %d carried on", r.Match.State.RandSeed, seed)
	}
	for slot := 0; slot < 4; slot++ {
		if got := r.Match.State.Fighters[slot].Health; got != 1000 {
			t.Errorf("slot %d health = %d, want 1000 (system.go:4460-4479)", slot, got)
		}
		if got := r.Match.Runtimes[slot].Context.Health; got != 1000 {
			t.Errorf("slot %d runtime health = %d, want 1000", slot, got)
		}
	}
}

func tagRunner(t *testing.T) *TeamRunner {
	t.Helper()
	tag := match.Team{Mode: match.TeamTag, Size: 2}
	sides := [2]TeamSetup{bodySetup(tag, -300, -200), bodySetup(tag, 300, 200)}
	for _, side := range sides {
		for i := range side.Members {
			// A round starts in 5900 without control (system.go:2580-2595).
			prog := bodyProgram()
			prog.States[5900] = cns.StateDef{Number: 5900, Type: cns.StateTypeStanding, Anim: 0}
			side.Members[i].Program = prog
		}
	}
	r, err := NewTeamRunner(sides, match.DefaultTeamOptions(), 99*60, fastTimings, 5)
	if err != nil {
		t.Fatalf("NewTeamRunner: %v", err)
	}
	return r
}

// A member on standby is not "actively fighting" (char.go:5559-5565): it gets
// no control when the fight starts.
func TestTeamRunner_StandbyMember_GetsNoControlAtTheFightStart(t *testing.T) {
	r := tagRunner(t)
	r.Match.State.SetStandby(2, true)
	r.stepUntil(t, 2000, func() bool { return r.Clock.State() == 2 })
	if !r.Match.Runtimes[0].Context.Ctrl || r.Match.Runtimes[2].Context.Ctrl {
		t.Errorf("ctrl of slots 0, 2 = %v, %v, want true, false", r.Match.Runtimes[0].Context.Ctrl, r.Match.Runtimes[2].Context.Ctrl)
	}
}

func TestTeamRunner_NextRound_KeepsStandbyOrderAndLeader(t *testing.T) {
	r := tagRunner(t)
	r.Match.State.SetStandby(2, true)
	r.Match.State.ChangeTagLeader(2, 2)
	if err := r.NextRound(); err != nil {
		t.Fatal(err)
	}
	st := r.Match.State
	if st.Round != 2 || !st.IsStandby(2) || st.Leader[0] != 1 || st.MemberNo[2] != 0 || st.MemberNo[0] != 1 {
		t.Errorf("round %d standby %08b leader %v MemberNo %v, want round 2, slot 2 on standby, leader member 1, slot 2 first", st.Round, st.Standby, st.Leader, st.MemberNo)
	}
}

// system.go:3555-3564, 3598-3599: the winning team is perfect when every
// non-neutral member of it is at full life, the partner too.
func TestTeamRunner_KOWin_IsPerfectOnlyWhenEveryMemberOfTheWinnersIsAtFullLife(t *testing.T) {
	cases := []struct {
		name        string
		partnerLife int
		partnerSide match.Side
		wantPerfect bool
	}{
		{"partner at full life", 1000, match.SideP1, true},
		{"partner short of full life", 999, match.SideP1, false},
		{"neutral partner short of full life", 500, -1, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := simulRunner(t, 600)
			r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
			r.Match.State.Fighters[2].Health, r.Match.Runtimes[2].Context.Health = c.partnerLife, c.partnerLife
			r.Match.State.Fighters[2].Side, r.Match.Runtimes[2].Context.Side = c.partnerSide, c.partnerSide
			for _, slot := range []int{1, 3} {
				r.Match.State.Fighters[slot].Health, r.Match.State.Fighters[slot].KnockedOut = 0, true
			}
			r.stepUntil(t, 20, func() bool { return r.Decided.Outcome != round.OutcomeNone })
			if err := r.Step([match.MaxPlayers]input.TickInput{}, TickConfig{Bounds: testBounds()}); err != nil {
				t.Fatal(err)
			}
			if got := r.Match.Runtimes[0].Context.RoundEnd.Perfect; got != c.wantPerfect {
				t.Errorf("RoundEnd.Perfect = %v, want %v", got, c.wantPerfect)
			}
		})
	}
}

// A KO is decided on the tick the life is gone (Tick's result, the ADR 039
// point 6) and the round state turns 3 on the tick after: Ikemen GO decides
// in roundEndDecision at the start of a tick, from the alive flags the
// previous tick's actionFinish left (system.go:3554-3640, char.go:12775-12793).
func TestTeamRunner_KnockOutTurnsTheRoundStateOnTheTickAfterTheLifeIsGone(t *testing.T) {
	sides := [2]TeamSetup{
		bodySetup(match.Team{Mode: match.TeamSingle, Size: 1}, -100),
		bodySetup(match.Team{Mode: match.TeamSingle, Size: 1}, 100),
	}
	r, err := NewTeamRunner(sides, match.DefaultTeamOptions(), 600, fastTimings, 5)
	if err != nil {
		t.Fatal(err)
	}
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
	r.Match.State.Fighters[1].Health, r.Match.State.Fighters[1].KnockedOut = 0, true
	cfg := TickConfig{Bounds: testBounds()}
	step := func() {
		t.Helper()
		if err := r.Step([match.MaxPlayers]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
	}
	step() // the tick the life is gone
	if r.Decided.Outcome != round.OutcomeKO || r.Match.Runtimes[0].Context.RoundState != 2 {
		t.Errorf("tick of the KO: decided %+v round state %d, want a KO decided and round state 2", r.Decided, r.Match.Runtimes[0].Context.RoundState)
	}
	step()
	if got := r.Match.Runtimes[0].Context.RoundState; got != 3 {
		t.Errorf("tick after the KO: round state %d, want 3", got)
	}
}

// system.go:3470-3477: every player's first char, a winner in control and
// one on standby alike, loses control on the first tick of RoundState 4.
func TestTeamRunner_RoundState4TakesControlFromEveryPresentMember(t *testing.T) {
	r := tagRunner(t)
	r.stepUntil(t, 200, func() bool { return r.Clock.State() == 2 })
	for _, slot := range []int{1, 3} {
		r.Match.State.Fighters[slot].Health, r.Match.State.Fighters[slot].KnockedOut = 0, true
		r.Match.Runtimes[slot].Context.Health, r.Match.Runtimes[slot].Context.KnockedOut = 0, true
	}
	r.stepUntil(t, 300, func() bool { return r.Clock.State() == 4 })
	for slot := 0; slot < match.MaxPlayers; slot++ {
		if r.Match.State.IsPresent(slot) && r.Match.Runtimes[slot].Context.Ctrl {
			t.Errorf("slot %d keeps its control in RoundState 4", slot)
		}
	}
}

// system.go:3345-3355: as the intros end every fighter goes back to its
// starting place, in a team match as in a duel.
func TestTeamRunner_TheMembersAreBackAtTheirStartPlaceWhenTheIntrosEnd(t *testing.T) {
	r := simulRunner(t, 600)
	for slot := 0; slot < 4; slot++ {
		r.Match.Runtimes[slot].Context.Position.X += 40
		r.Match.State.Fighters[slot].Position.X += 40
	}
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
	for slot, want := range []float64{-300, 300, -200, 200} {
		if got := r.Match.Runtimes[slot].Context.Position.X; got != want {
			t.Errorf("slot %d at x %v at the fight start, want its start place %v", slot, got, want)
		}
	}
}

// A team round's KO is fight time for the step after it as well
// (system.go:3377-3391), and InFightAfterStep tells before each step whether it
// leaves the clock in the fight.
func TestTeamRunner_TheStepAfterAKOCountsOnTheRoundTimerAndInFightAfterStepFollowsTheClock(t *testing.T) {
	r := simulRunner(t, 6000)
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
	fightSteps := 1 // the step that reached the fight is one of them
	for _, slot := range []int{1, 3} {
		r.Match.State.Fighters[slot].Health, r.Match.State.Fighters[slot].KnockedOut = 0, true
		r.Match.Runtimes[slot].Context.Health, r.Match.Runtimes[slot].Context.KnockedOut = 0, true
	}
	for !r.Over {
		predicted := r.InFightAfterStep()
		if err := r.Step([match.MaxPlayers]input.TickInput{}, TickConfig{Bounds: testBounds()}); err != nil {
			t.Fatal(err)
		}
		reached := r.Clock.State() == 2
		if predicted != reached {
			t.Fatalf("predicted in the fight %v, the step reached %v", predicted, reached)
		}
		if reached {
			fightSteps++
		}
	}
	if want := 6000 - fightSteps - 1; r.Match.State.RoundTimer != want {
		t.Errorf("round timer %d after %d steps in the fight, want %d (one step more for the KO)", r.Match.State.RoundTimer, fightSteps, want)
	}
}

// The team runner's clock counts ticks during the KO slow motion, as RoundRunner's does
// (fightscreen.go:3604-3606): the round takes the same ticks with it, the first ones after the KO being 4 frames.
func TestTeamRunner_TheClockCountsTicksDuringTheKOSlowMotion(t *testing.T) {
	ticksToOver := func(slow round.Slow) (frames []int, ticks int) {
		r := simulRunner(t, 600)
		r.timings.Slow = slow
		r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
		for _, slot := range []int{1, 3} {
			r.Match.State.Fighters[slot].Health, r.Match.State.Fighters[slot].KnockedOut = 0, true
			r.Match.Runtimes[slot].Context.Health, r.Match.Runtimes[slot].Context.KnockedOut = 0, true
		}
		for !r.Over {
			if ticks++; ticks > 600 {
				t.Fatal("the round never ended")
			}
			if err := r.Step([match.MaxPlayers]input.TickInput{}, TickConfig{Bounds: testBounds()}); err != nil {
				t.Fatal(err)
			}
			frames = append(frames, r.Frames)
		}
		return frames, ticks
	}
	_, plain := ticksToOver(round.Slow{})
	frames, slowed := ticksToOver(round.Slow{Time: 60, FadeTime: 45, Speed: 0.25})
	if slowed != plain {
		t.Errorf("the round took %d ticks with the slow motion, want %d as without it", slowed, plain)
	}
	four := 0
	for _, n := range frames {
		if n == 4 {
			four++
		}
	}
	if four < 4 {
		t.Errorf("frames per tick %v: want slowed ticks of 4 frames", frames[:min(len(frames), 12)])
	}
}
