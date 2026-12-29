package engine

import (
	"strconv"
	"strings"
	"testing"

	"github.com/openkakutou/character/zss"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// turnsMember is a Turns member of the given name, life and starting place.
func turnsMember(name string, health int, x float64, facing match.Facing) TeamMember {
	prog := bodyProgram()
	prog.Name = name
	start := at(x, facing)
	start.Health = health
	return TeamMember{Program: prog, Start: start}
}

// turnsRunner is P1, a single fighter, against a Turns side of three members:
// "first" (life 1000 at x=300), "second" (800 at 250) and "third" (600 at 200).
func turnsRunner(t *testing.T, timer int) *TeamRunner {
	t.Helper()
	sides := [2]TeamSetup{
		bodySetup(match.Team{Mode: match.TeamSingle, Size: 1}, -300),
		{
			Team:    match.Team{Mode: match.TeamTurns, Size: 3},
			Members: []TeamMember{turnsMember("first", 1000, 300, match.FacingLeft)},
			Queue: []TeamMember{
				turnsMember("second", 800, 250, match.FacingLeft),
				turnsMember("third", 600, 200, match.FacingLeft),
			},
		},
	}
	r, err := NewTeamRunner(sides, match.DefaultTeamOptions(), timer, fastTimings, 5)
	if err != nil {
		t.Fatalf("NewTeamRunner: %v", err)
	}
	return r
}

func (r *TeamRunner) setHealth(slot, health int) {
	r.Match.State.Fighters[slot].Health, r.Match.State.Fighters[slot].KnockedOut = health, health == 0
	r.Match.Runtimes[slot].Context.Health, r.Match.Runtimes[slot].Context.KnockedOut = health, health == 0
}

func (r *TeamRunner) setPower(slot, power int) {
	r.Match.State.Fighters[slot].Power = power
	r.Match.Runtimes[slot].Context.Power = power
	r.Match.State.TeamPower[match.SideOfSlot(slot)] = power
}

// A Turns side that loses a round sends its next member in at full life with
// the power of the one that left, at its starting position, while the winner
// keeps its life and power (system.go:4417-4433, 4480-4505, 6304-6320,
// 6450-6454).
func TestTeamRunner_TurnsMemberKnockedOut_NextMemberEntersWithTheCarriedPowerAndSurvivorKeepsItsLife(t *testing.T) {
	r := turnsRunner(t, 600)
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
	r.setHealth(0, 400)
	r.setPower(0, 250)
	r.setPower(1, 700)
	r.setHealth(1, 0)
	r.stepUntil(t, 300, func() bool { return r.Over })
	if left, onField := r.MembersLeft(match.SideP2), r.MemberOnField(match.SideP2); left != 2 || onField != 0 {
		t.Errorf("before NextRound: members left %d on field %d, want 2 and the first (0)", left, onField)
	}
	if err := r.NextRound(); err != nil {
		t.Fatal(err)
	}
	st := r.Match.State
	if st.Round != 2 {
		t.Errorf("round = %d, want 2", st.Round)
	}
	if got := r.Match.Programs[1].Name; got != "second" {
		t.Errorf("slot 1 plays %q, want the second member: the KO'd one is gone", got)
	}
	if st.Fighters[1].Health != 800 || st.LifeMax[1] != 800 || r.Match.Runtimes[1].Context.Health != 800 {
		t.Errorf("entering member health %d, life max %d, runtime health %d, want 800 (its own life)", st.Fighters[1].Health, st.LifeMax[1], r.Match.Runtimes[1].Context.Health)
	}
	if st.Fighters[1].Position.X != 250 || r.Match.Runtimes[1].Context.Position.X != 250 {
		t.Errorf("entering member at x=%v, want its starting position 250", st.Fighters[1].Position.X)
	}
	if st.Fighters[1].Power != 700 || r.Match.Runtimes[1].Context.Power != 700 {
		t.Errorf("entering member power %d, want the 700 of the member that left", st.Fighters[1].Power)
	}
	if st.Fighters[0].Health != 400 || r.Match.Runtimes[0].Context.Health != 400 {
		t.Errorf("survivor health %d, want the 400 it had (system.go:4483-4494)", st.Fighters[0].Health)
	}
	if st.Fighters[0].Power != 250 {
		t.Errorf("survivor power %d, want 250", st.Fighters[0].Power)
	}
	if left, onField := r.MembersLeft(match.SideP2), r.MemberOnField(match.SideP2); left != 2 || onField != 1 {
		t.Errorf("after NextRound: members left %d on field %d, want 2 (second and third) and the second (1)", left, onField)
	}
}

// The power the next member inherits is clamped to its own power max,
// data.power 3000 by default (system.go:4433).
func TestTeamRunner_TurnsMemberEnters_CarriedPowerIsClampedToItsPowerMax(t *testing.T) {
	r := turnsRunner(t, 600)
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
	r.setPower(1, 5000)
	r.setHealth(1, 0)
	r.stepUntil(t, 300, func() bool { return r.Over })
	if err := r.NextRound(); err != nil {
		t.Fatal(err)
	}
	if got := r.Match.State.Fighters[1].Power; got != 3000 {
		t.Errorf("entering member power = %d, want 3000", got)
	}
}

// Losing on time sends the member out whether or not it is alive
// (effectiveLoss, system.go:3659-3670).
func TestTeamRunner_TurnsSideLosesOnTime_ItsLivingMemberLeaves(t *testing.T) {
	r := turnsRunner(t, 30)
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
	r.setHealth(1, 500)
	r.stepUntil(t, 300, func() bool { return r.Over })
	if want := (round.RoundResult{Outcome: round.OutcomeTimeout, Winner: match.SideP1}); r.Decided != want {
		t.Fatalf("decided = %+v, want %+v", r.Decided, want)
	}
	if err := r.NextRound(); err != nil {
		t.Fatal(err)
	}
	if got := r.Match.Programs[1].Name; got != "second" {
		t.Errorf("slot 1 plays %q, want the second member", got)
	}
}

// A Turns side that wins keeps its member, who starts the round at full life
// like any member (system.go:4460-4479); the beaten single side stays too.
func TestTeamRunner_TurnsSideWinsTheRound_KeepsItsMember(t *testing.T) {
	r := turnsRunner(t, 600)
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
	r.setHealth(0, 0)
	r.setHealth(1, 300)
	r.stepUntil(t, 300, func() bool { return r.Over })
	if err := r.NextRound(); err != nil {
		t.Fatal(err)
	}
	if got, onField := r.Match.Programs[1].Name, r.MemberOnField(match.SideP2); got != "first" || onField != 0 {
		t.Errorf("slot 1 plays %q (member %d), want the first", got, onField)
	}
	if got := r.Match.State.Fighters[1].Health; got != 1000 {
		t.Errorf("health = %d, want 1000 (a round without a lost Turns side resets every life)", got)
	}
}

// Its last member knocked out, a Turns side is out of members: the match is
// over for it, the fighters see MatchOver and no member can come in.
func TestTeamRunner_TurnsLastMemberKnockedOut_MatchIsLost(t *testing.T) {
	r := turnsRunner(t, 600)
	for member := 0; member < 2; member++ {
		r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
		r.setHealth(1, 0)
		r.stepUntil(t, 300, func() bool { return r.Over })
		if err := r.NextRound(); err != nil {
			t.Fatal(err)
		}
	}
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
	r.setHealth(1, 0)
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 3 })
	r.stepUntil(t, 1, func() bool { return r.Match.Runtimes[0].Context.RoundState == 3 })
	r.stepUntil(t, 10, func() bool { return r.Clock.Intro() <= -10 })
	if left := r.MembersLeft(match.SideP2); left != 0 {
		t.Errorf("members left = %d, want 0", left)
	}
	if !r.Match.Runtimes[0].Context.RoundEnd.MatchOver {
		t.Errorf("the winner does not see the match over (matchOver, system.zss:54, v1.0.0)")
	}
	r.stepUntil(t, 300, func() bool { return r.Over })
	err := r.NextRound()
	if err == nil || !strings.Contains(err.Error(), "no member left") {
		t.Errorf("NextRound error = %v, want one saying the side has no member left", err)
	}
}

func TestTeamRunner_TurnsMatchWins_IsTheNumberOfTheEnemyMembers(t *testing.T) {
	r := turnsRunner(t, 600)
	if wins, ok := r.TurnsMatchWins(match.SideP1); wins != 3 || !ok {
		t.Errorf("TurnsMatchWins(P1) = %d, %v, want 3, true (main.lua:1131-1145)", wins, ok)
	}
	if _, ok := r.TurnsMatchWins(match.SideP2); ok {
		t.Errorf("TurnsMatchWins(P2) ok, want false: its enemy is a single fighter")
	}
}

func TestNewTeamRunner_TurnsSetupInvalid_ReturnsErrorNamingTheProblem(t *testing.T) {
	good := bodySetup(match.Team{Mode: match.TeamSingle, Size: 1}, -100)
	turns := func(size int, members, queue []TeamMember) TeamSetup {
		return TeamSetup{Team: match.Team{Mode: match.TeamTurns, Size: size}, Members: members, Queue: queue}
	}
	first := turnsMember("first", 1000, 100, match.FacingLeft)
	second := turnsMember("second", 1000, 100, match.FacingLeft)
	broken := TeamMember{Start: at(100, match.FacingLeft)}
	tests := []struct {
		name string
		side TeamSetup
		want string
	}{
		{"no member on the field", turns(2, nil, []TeamMember{second}), "side 1"},
		{"size without the queue", turns(3, []TeamMember{first}, []TeamMember{second}), "size of 1 plus the queue"},
		{"queue member without states", turns(2, []TeamMember{first}, []TeamMember{broken}), "queue member 0"},
		{"queue on a Simul side", TeamSetup{Team: match.Team{Mode: match.TeamSimul, Size: 2}, Members: []TeamMember{first, second}, Queue: []TeamMember{second}}, "only Turns has one"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewTeamRunner([2]TeamSetup{good, tt.side}, match.DefaultTeamOptions(), 100, fastTimings, 1)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want one containing %q", err, tt.want)
			}
		})
	}
}

func TestNewTeamRunner_TurnsSide_DoesNotChangeTheCallersMembers(t *testing.T) {
	r := turnsRunner(t, 600)
	setup := r.sides[1]
	if setup.Members[0].Program.Name != "first" {
		t.Fatalf("setup member = %q", setup.Members[0].Program.Name)
	}
	first := setup.Members[:1:1]
	sides := [2]TeamSetup{bodySetup(match.Team{Mode: match.TeamSingle, Size: 1}, -300), {Team: setup.Team, Members: first, Queue: setup.Queue}}
	run, err := NewTeamRunner(sides, match.DefaultTeamOptions(), 600, fastTimings, 5)
	if err != nil {
		t.Fatal(err)
	}
	run.stepUntil(t, 100, func() bool { return run.Clock.State() == 2 })
	run.setHealth(1, 0)
	run.stepUntil(t, 300, func() bool { return run.Over })
	if err := run.NextRound(); err != nil {
		t.Fatal(err)
	}
	if first[0].Program.Name != "first" {
		t.Errorf("the caller's member is now %q, want it untouched", first[0].Program.Name)
	}
}

// A fighter asserting roundNotOver keeps the round from ending
// (system.zss:67, v1.0.0 for the life it recovers, system.go:3545-3547).
func TestTeamRunner_FighterAssertsRoundNotOver_TheRoundEndsLater(t *testing.T) {
	endTick := func(source string) int {
		prog := bodyProgram()
		if source != "" {
			prog = prog.WithScripts([]zss.Script{mustScript(t, source)})
		}
		single := match.Team{Mode: match.TeamSingle, Size: 1}
		sides := [2]TeamSetup{
			{Team: single, Members: []TeamMember{{Program: prog, Start: at(-300, match.FacingRight)}}},
			bodySetup(single, 300),
		}
		timings := fastTimings
		timings.FadeOut = 4
		r, err := NewTeamRunner(sides, match.DefaultTeamOptions(), 600, timings, 5)
		if err != nil {
			t.Fatal(err)
		}
		r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
		r.setHealth(1, 0)
		r.stepUntil(t, 1000, func() bool { return r.Over })
		return r.tick
	}
	free := endTick("")
	held := endTick("[Statedef -2]\nif roundState = 4 && gameTime < " + strconv.Itoa(free+24) + " {\nassertSpecial{flag: roundNotOver}\n}")
	// The clock steps before the fighters (system.go:2862, 2935): it reads the
	// flag of the tick before, so the fade out starts one tick after the first tick
	// without the assertion (tick free+25), and the round ends three ticks later with
	// a fade out of 4 (fadeoutStart, system.go:3388; roundOver, 1977).
	if held != free+29 {
		t.Errorf("the round ended at tick %d with roundNotOver asserted until tick %d, want %d (the free round ended at %d)", held, free+24, free+29, free)
	}
}

// roundnotover turns the clock back only at the fade out's start and only when the poses were not
// skipped (system.go:3545-3547): a button pressed in the poses ends the round whatever the flag.
func TestTeamRunner_APosesSkipEndsTheRoundWhateverRoundNotOver(t *testing.T) {
	timings := fastTimings
	timings.OverTime = 300
	for _, fadeOut := range []int{0, 4} {
		timings.FadeOut = fadeOut
		if over := posesSkipEndTick(t, timings); over > 200 {
			t.Errorf("fade out %d: the round ended %d ticks after the KO with a button in the poses, want well before over.time (300)", fadeOut, over)
		}
	}
}

// posesSkipEndTick plays a KO with roundnotover asserted and a button held in the poses, and gives the ticks
// from the KO to the round's end.
func posesSkipEndTick(t *testing.T, timings round.Timings) int {
	t.Helper()
	prog := bodyProgram().WithScripts([]zss.Script{mustScript(t, "[Statedef -2]\nif roundState = 4 {\nassertSpecial{flag: roundNotOver}\n}")})
	single := match.Team{Mode: match.TeamSingle, Size: 1}
	sides := [2]TeamSetup{
		{Team: single, Members: []TeamMember{{Program: prog, Start: at(-300, match.FacingRight)}}},
		bodySetup(single, 300),
	}
	r, err := NewTeamRunner(sides, match.DefaultTeamOptions(), 600, timings, 5)
	if err != nil {
		t.Fatal(err)
	}
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
	r.setHealth(1, 0)
	var pressed [match.MaxPlayers]input.TickInput
	pressed[0].Buttons = map[string]bool{"a": true}
	tick := 0
	for ; !r.Over; tick++ {
		if tick > 1000 {
			t.Fatal("the round never ended after a button in the poses")
		}
		in := [match.MaxPlayers]input.TickInput{}
		if r.Clock.State() == 4 {
			in = pressed
		}
		if err := r.Step(in, TickConfig{Bounds: testBounds()}); err != nil {
			t.Fatal(err)
		}
	}
	return tick
}

// A single fighter against a Turns side, two draws: the same two fight again after the first, each with its life full;
// the second takes the Turns member away, and the single fighter has its life full again (v1.0.0, system.go:4388-4403).
func TestTeamRunner_NextRound_AfterDraws(t *testing.T) {
	r := turnsRunner(t, 60)
	for i, want := range []struct {
		left   int
		health [2]int
	}{{3, [2]int{1000, 1000}}, {2, [2]int{1000, 800}}} {
		r.setHealth(0, 500)
		r.setHealth(1, 500)
		for !r.Over {
			if err := r.Step([match.MaxPlayers]input.TickInput{}, TickConfig{Bounds: testBounds()}); err != nil {
				t.Fatal(err)
			}
		}
		if r.Decided.Outcome != round.OutcomeTimeoutDraw {
			t.Fatalf("round %d ended by %v, want a draw", i+1, r.Decided.Outcome)
		}
		if err := r.NextRound(); err != nil {
			t.Fatal(err)
		}
		health := [2]int{r.Match.State.Fighters[0].Health, r.Match.State.Fighters[1].Health}
		if left := r.MembersLeft(match.SideP2); left != want.left || health != want.health {
			t.Errorf("after draw %d: %d members left, lives %v, want %d, %v", i+1, left, health, want.left, want.health)
		}
	}
}
