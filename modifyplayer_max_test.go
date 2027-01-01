package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// The largest life and power a ModifyPlayer gives last until a match starts again (v1.0.0): resetRound keeps
// lifeMax and powerMax (system.go:2452-2560), runNextRound fills the life up to the present lifeMax (system.go:4357-4361)
// and SetupCharRoundStart, which computes them from the character, runs only as a match (or a Turns member) starts
// (runMatch, system.go:4033).

func modifyPlayerAt(trigger string, params map[string]string) cns.Controller {
	return ctrlWith("ModifyPlayer", trigger, params)
}

func varSetAt(trigger, variable, value string) cns.Controller {
	return ctrlWith("VarSet", trigger, map[string]string{variable: value})
}

// lifeMaxProgram raises the largest life of the fighter it names, itself when redirect is empty, and reads it back.
func lifeMaxProgram(redirect string) FighterProgram {
	params := map[string]string{"lifemax": "1500"}
	if redirect != "" {
		params["redirectid"] = redirect
	}
	return wakeProgram(
		modifyPlayerAt("Time = 0", params),
		varSetAt("Time = 3", "var(0)", "LifeMax"),
		ctrlWith("LifeSet", "Time = 4", map[string]string{"value": "1400"}),
		varSetAt("Time = 5", "var(1)", "Life"),
	)
}

func TestTickTeams_ModifyPlayerLifeMax_LastsMoreThanOneTick(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {lifeMaxProgram(""), at(-300, match.FacingRight)},
		1: {bodyProgram(), at(300, match.FacingLeft)},
		2: {bodyProgram(), at(-200, match.FacingRight)},
		3: {bodyProgram(), at(200, match.FacingLeft)},
	})
	for tick := 1; tick <= 6; tick++ {
		tickTeams(t, m, tick, noInput)
	}
	ctx := m.Runtimes[0].Context
	if ctx.LifeMax != 1500 || ctx.Vars[0] != 1500 {
		t.Errorf("LifeMax %d, LifeMax trigger %d after 6 ticks, want 1500 and 1500", ctx.LifeMax, ctx.Vars[0])
	}
	if ctx.Vars[1] != 1400 || m.State.Fighters[0].Health != 1400 {
		t.Errorf("LifeSet 1400 above the old max of 1000 gave Life %d (state %d), want 1400", ctx.Vars[1], m.State.Fighters[0].Health)
	}
	if m.Runtimes[2].Context.LifeMax != 1000 {
		t.Errorf("the partner's LifeMax = %d, want its own 1000", m.Runtimes[2].Context.LifeMax)
	}
}

// redirectid names the player whose largest life changes.
func TestTickTeams_ModifyPlayerLifeMax_WithRedirectidChangesThePartnerForGood(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {lifeMaxProgram("partner, ID"), at(-300, match.FacingRight)},
		1: {bodyProgram(), at(300, match.FacingLeft)},
		2: {bodyProgram(), at(-200, match.FacingRight)},
		3: {bodyProgram(), at(200, match.FacingLeft)},
	})
	for tick := 1; tick <= 6; tick++ {
		tickTeams(t, m, tick, noInput)
	}
	if got := [2]int{m.Runtimes[0].Context.LifeMax, m.Runtimes[2].Context.LifeMax}; got != [2]int{1000, 1500} {
		t.Errorf("LifeMax of P1 and of its partner P3 = %v, want [1000 1500]", got)
	}
}

// At the end of the time, a team's score is its life over its largest life now (system.go:3559).
func TestTeamRunner_TimeOver_TheScoreReadsTheLargestLifeNow(t *testing.T) {
	raise := func() FighterProgram {
		return wakeProgram(modifyPlayerAt("Time = 0", map[string]string{"lifemax": "2000"}))
	}
	sides := [2]TeamSetup{
		bodySetup(match.Team{Mode: match.TeamSimul, Size: 2}, -300, -200),
		bodySetup(match.Team{Mode: match.TeamSimul, Size: 2}, 300, 200),
	}
	for member := range sides[0].Members {
		sides[0].Members[member].Program = raise()
	}
	r, err := NewTeamRunner(sides, match.DefaultTeamOptions(), 20, fastTimings, 5)
	if err != nil {
		t.Fatal(err)
	}
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
	for _, slot := range []int{1, 3} {
		r.Match.State.Fighters[slot].Health, r.Match.Runtimes[slot].Context.Health = 900, 900
	}
	r.stepUntil(t, 300, func() bool { return r.Decided.Outcome != round.OutcomeNone })
	// Side 1 holds 1000 of 2000 (0.5), side 2 900 of 1000 (0.9).
	if want := (round.RoundResult{Outcome: round.OutcomeTimeout, Winner: match.SideP2}); r.Decided != want {
		t.Errorf("decided %+v, want %+v", r.Decided, want)
	}
}

func raisedRunner(t *testing.T) *TeamRunner {
	t.Helper()
	raise := func() FighterProgram {
		return wakeProgram(modifyPlayerAt("Time = 0", map[string]string{"lifemax": "1500", "powermax": "2000"}))
	}
	sides := [2]TeamSetup{
		bodySetup(match.Team{Mode: match.TeamSimul, Size: 2}, -300, -200),
		bodySetup(match.Team{Mode: match.TeamSimul, Size: 2}, 300, 200),
	}
	sides[0].Members[1].Program = raise()
	sides[1].Members[1].Program = raise()
	r, err := NewTeamRunner(sides, match.DefaultTeamOptions(), 99*60, fastTimings, 5)
	if err != nil {
		t.Fatal(err)
	}
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
	return r
}

// The next round of the same match starts with the largest life the round before ended with, and all the life it
// allows, the winners' and the losers' (v1.0.0, system.go:4357-4361).
func TestTeamRunner_NextRound_KeepsTheLargestLifeAndPowerAModifyPlayerGave(t *testing.T) {
	r := raisedRunner(t)
	for _, slot := range []int{1, 3} {
		r.Match.State.Fighters[slot].Health, r.Match.State.Fighters[slot].KnockedOut = 0, true
		r.Match.Runtimes[slot].Context.Health, r.Match.Runtimes[slot].Context.KnockedOut = 0, true
	}
	r.stepUntil(t, 300, func() bool { return r.Over })
	if err := r.NextRound(); err != nil {
		t.Fatal(err)
	}
	r.stepUntil(t, 1, func() bool { return r.tick > 0 && r.Match.Runtimes[0].Context.LifeMax > 0 })
	for slot, want := range map[int]int{0: 1000, 1: 1000, 2: 1500, 3: 1500} {
		ctx := r.Match.Runtimes[slot].Context
		if ctx.LifeMax != want || ctx.Health != want || ctx.RedLife != want || r.Match.State.Fighters[slot].Health != want {
			t.Errorf("slot %d in round 2: LifeMax %d, life %d (state %d), red life %d, want %d for all", slot, ctx.LifeMax, ctx.Health, r.Match.State.Fighters[slot].Health, ctx.RedLife, want)
		}
	}
	if got := r.Match.Runtimes[2].Context.PowerMax(); got != 2000 {
		t.Errorf("PowerMax of the member in round 2 = %d, want 2000", got)
	}
}

// A one-on-one round does the same.
func TestRoundRunner_NextRound_KeepsTheLargestLifeAndPowerAModifyPlayerGave(t *testing.T) {
	raise := wakeProgram(modifyPlayerAt("Time = 0", map[string]string{"lifemax": "1500", "powermax": "2000"}))
	starts := [2]match.FighterState{at(-100, match.FacingRight), at(100, match.FacingLeft)}
	starts[match.SideP1].Side, starts[match.SideP2].Side = match.SideP1, match.SideP2
	duel, err := NewRoundRunner([2]FighterProgram{raise, bodyProgram()}, starts, 99*60, fastTimings, 7)
	if err != nil {
		t.Fatal(err)
	}
	for duel.Clock.State() != 2 {
		if err := duel.Step([2]input.TickInput{}, TickConfig{Bounds: testBounds()}); err != nil {
			t.Fatal(err)
		}
	}
	duel.State.Fighters[0].Power, duel.Runtimes[0].Context.Power = 1800, 1800
	duel.State.Fighters[0].Health, duel.Runtimes[0].Context.Health = 300, 300
	if err := duel.NextRound(); err != nil {
		t.Fatal(err)
	}
	ctx := duel.Runtimes[0].Context
	if ctx.LifeMax != 1500 || ctx.Health != 1500 || ctx.RedLife != 1500 || duel.State.Fighters[0].Health != 1500 || ctx.PowerMax() != 2000 || duel.State.Fighters[0].Power != 1800 {
		t.Errorf("round 2: LifeMax %d, life %d (state %d, red life %d), PowerMax %d, power %d (state %d), want 1500, 1500, 1500, 2000, 1800, 1800",
			ctx.LifeMax, ctx.Health, duel.State.Fighters[0].Health, ctx.RedLife, ctx.PowerMax(), ctx.Power, duel.State.Fighters[0].Power)
	}
	if other := duel.Runtimes[1].Context; other.PowerMax() != 3000 {
		t.Errorf("the other fighter's PowerMax = %d, want its 3000", other.PowerMax())
	}
}

// A Turns member comes in as a match starts again for its side (runMatch): SetupCharRoundStart computes the largest
// life of every fighter on the field again, the winner that stays included, which keeps the life it had (system.go:4249-4300, 4324-4340).
func TestTeamRunner_NextRound_ATurnsChangeComputesTheLargestLifeAgain(t *testing.T) {
	winner := bodySetup(match.Team{Mode: match.TeamSingle, Size: 1}, -300)
	winner.Members[0].Program = wakeProgram(modifyPlayerAt("Time = 0", map[string]string{"lifemax": "1500"}))
	sides := [2]TeamSetup{winner, {
		Team:    match.Team{Mode: match.TeamTurns, Size: 2},
		Members: []TeamMember{turnsMember("first", 1000, 300, match.FacingLeft)},
		Queue:   []TeamMember{turnsMember("second", 800, 250, match.FacingLeft)},
	}}
	r, err := NewTeamRunner(sides, match.DefaultTeamOptions(), 600, fastTimings, 5)
	if err != nil {
		t.Fatal(err)
	}
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
	r.setHealth(0, 400)
	r.setHealth(1, 0)
	r.stepUntil(t, 300, func() bool { return r.Over })
	if got := r.Match.Runtimes[0].Context.LifeMax; got != 1500 {
		t.Fatalf("LifeMax at the end of round 1 = %d, want 1500", got)
	}
	if err := r.NextRound(); err != nil {
		t.Fatal(err)
	}
	r.stepUntil(t, 1, func() bool { return r.Match.Runtimes[0].Context.LifeMax > 0 })
	ctx := r.Match.Runtimes[0].Context
	// Single against Turns of 2 with the default options: 1000 x SingleVsTeamLife / 100, which the state computed.
	if want := r.Match.State.LifeMax[0]; ctx.LifeMax != want {
		t.Errorf("the staying winner's LifeMax = %d, want the computed %d", ctx.LifeMax, want)
	}
	if ctx.Health != 400 {
		t.Errorf("the staying winner's life = %d, want the 400 it had", ctx.Health)
	}
}

func powerProgramWith(controllers ...cns.Controller) FighterProgram {
	return wakeProgram(controllers...)
}

// ModifyPlayer powermax acts on the power at once, the PowerMax trigger reads it and a later PowerAdd stops there.
func TestTickTeams_ModifyPlayerPowerMax_ClampsTheTriggerAndLaterPowerAdds(t *testing.T) {
	m := newTeamMatch(t, [2]match.Team{{Mode: match.TeamSingle, Size: 1}, {Mode: match.TeamSingle, Size: 1}}, map[int]teamSlot{
		0: {powerProgramWith(
			modifyPlayerAt("Time = 0", map[string]string{"powermax": "500"}),
			varSetAt("Time = 1", "var(0)", "PowerMax"),
			powerAddAt("Time = 2", "1000"),
		), at(-100, match.FacingRight)},
		1: {bodyProgram(), at(100, match.FacingLeft)},
	})
	m.State.Options.PowerShare = false
	withPower(m, 0, 800)
	res := tickTeams(t, m, 1, noInput)
	if got := res.State.Fighters[0].Power; got != 500 {
		t.Errorf("power after powermax 500 over 800 = %d, want 500", got)
	}
	tickTeams(t, m, 2, noInput)
	res = tickTeams(t, m, 3, noInput)
	ctx := m.Runtimes[0].Context
	if ctx.Vars[0] != 500 || res.State.Fighters[0].Power != 500 {
		t.Errorf("PowerMax trigger %d, power after PowerAdd 1000 %d, want 500 and 500", ctx.Vars[0], res.State.Fighters[0].Power)
	}
}

// A team that shares its power is clamped on the power max of its first member (powerAdd asks powerOwner, char.go:9032-9039).
func TestTickTeams_ModifyPlayerPowerMax_TheSharedPowerIsClampedOnTheFirstMembers(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {powerProgramWith(modifyPlayerAt("Time = 0", map[string]string{"powermax": "500"})), at(-300, match.FacingRight)},
		1: {bodyProgram(), at(300, match.FacingLeft)},
		2: {powerProgramWith(powerAddAt("Time = 1", "1000")), at(-200, match.FacingRight)},
		3: {bodyProgram(), at(200, match.FacingLeft)},
	})
	tickTeams(t, m, 1, noInput)
	res := tickTeams(t, m, 2, noInput)
	if got, want := powers(m, res), [4]int{500, 0, 500, 0}; got != want {
		t.Errorf("powers = %v, want %v (the first member's 500 caps the team)", got, want)
	}
}

// v1.0.0 clamps the power ModifyPlayer powermax finds directly (bytecode.go:14623-14624), without the guard of setPower
// that keeps the power as it is once the round has ended (char.go:9019-9024).
func TestTickTeams_ModifyPlayerPowerMax_ClampsThePowerOnceTheRoundHasEnded(t *testing.T) {
	lower := func() FighterProgram {
		return powerProgramWith(modifyPlayerAt("Time = 0", map[string]string{"powermax": "500"}))
	}
	single := [2]match.Team{{Mode: match.TeamSingle, Size: 1}, {Mode: match.TeamSingle, Size: 1}}
	for _, tt := range []struct {
		name  string
		teams [2]match.Team
		share bool
		slots map[int]teamSlot
		want  [4]int
	}{
		{"one on one", single, false, map[int]teamSlot{0: {lower(), at(-100, match.FacingRight)}, 1: {bodyProgram(), at(100, match.FacingLeft)}}, [4]int{500, 0, 0, 0}},
		{"shared power", simul2v2, true, map[int]teamSlot{
			0: {lower(), at(-300, match.FacingRight)}, 1: {bodyProgram(), at(300, match.FacingLeft)},
			2: {bodyProgram(), at(-200, match.FacingRight)}, 3: {bodyProgram(), at(200, match.FacingLeft)},
		}, [4]int{500, 0, 500, 0}},
	} {
		m := newTeamMatch(t, tt.teams, tt.slots)
		m.State.Options.PowerShare = tt.share
		withPower(m, 0, 800)
		res, err := TickTeams(m, noInput, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60, Round: &RoundProgress{State: 3}})
		if err != nil {
			t.Fatal(err)
		}
		if got := powers(m, res); got != tt.want {
			t.Errorf("%s: powers %v, want %v", tt.name, got, tt.want)
		}
	}
}

// The end of the time is still decided on the largest life now when the round is decided again, and by a timer that
// runs out inside TickTeams.
func TestTeamRunner_TimeOver_StaysDecidedOnTheLargestLifeNowUntilTheRoundIsOver(t *testing.T) {
	raise := wakeProgram(modifyPlayerAt("Time = 0", map[string]string{"lifemax": "2000"}))
	sides := [2]TeamSetup{
		bodySetup(match.Team{Mode: match.TeamSimul, Size: 2}, -300, -200),
		bodySetup(match.Team{Mode: match.TeamSimul, Size: 2}, 300, 200),
	}
	sides[0].Members[0].Program, sides[0].Members[1].Program = raise, raise
	r, err := NewTeamRunner(sides, match.DefaultTeamOptions(), 20, fastTimings, 5)
	if err != nil {
		t.Fatal(err)
	}
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
	for _, slot := range []int{1, 3} {
		r.Match.State.Fighters[slot].Health, r.Match.Runtimes[slot].Context.Health = 900, 900
	}
	r.stepUntil(t, 300, func() bool { return r.Over })
	if want := (round.RoundResult{Outcome: round.OutcomeTimeout, Winner: match.SideP2}); r.Decided != want {
		t.Errorf("decided %+v at the end of the round, want %+v", r.Decided, want)
	}
}

func TestTickTeams_TimeOver_TheScoreReadsTheLargestLifeNow(t *testing.T) {
	raise := wakeProgram(modifyPlayerAt("Time = 0", map[string]string{"lifemax": "2000"}))
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {raise, at(-300, match.FacingRight)}, 1: {bodyProgram(), at(300, match.FacingLeft)},
		2: {raise, at(-200, match.FacingRight)}, 3: {bodyProgram(), at(200, match.FacingLeft)},
	})
	for _, slot := range []int{1, 3} {
		m.State.Fighters[slot].Health, m.Runtimes[slot].Context.Health = 900, 900
	}
	m.State.RoundTimer = 2
	tickTeams(t, m, 1, noInput)
	res := tickTeams(t, m, 2, noInput)
	if want := (round.RoundResult{Outcome: round.OutcomeTimeout, Winner: match.SideP2}); res.Round != want {
		t.Errorf("TickTeams decided %+v as the timer runs out, want %+v (1000 of 2000 against 900 of 1000)", res.Round, want)
	}
}

// At a Turns change the staying winner keeps its largest power, unless its team shares its power: then it is the
// team's again (SetupCharRoundStart, v1.0.0, system.go:4231-4244).
func TestTeamRunner_NextRound_ATurnsChangeKeepsThePowerMaxUnlessThePowerIsShared(t *testing.T) {
	for _, share := range []bool{false, true} {
		winner := bodySetup(match.Team{Mode: match.TeamSingle, Size: 1}, -300)
		winner.Members[0].Program = wakeProgram(modifyPlayerAt("Time = 0", map[string]string{"powermax": "2000"}))
		sides := [2]TeamSetup{winner, {
			Team:    match.Team{Mode: match.TeamTurns, Size: 2},
			Members: []TeamMember{turnsMember("first", 1000, 300, match.FacingLeft)},
			Queue:   []TeamMember{turnsMember("second", 800, 250, match.FacingLeft)},
		}}
		options := match.DefaultTeamOptions()
		options.PowerShare = share
		r, err := NewTeamRunner(sides, options, 600, fastTimings, 5)
		if err != nil {
			t.Fatal(err)
		}
		r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
		r.setHealth(1, 0)
		r.stepUntil(t, 300, func() bool { return r.Over })
		if err := r.NextRound(); err != nil {
			t.Fatal(err)
		}
		want := 2000
		if share {
			want = 3000
		}
		if got := r.Match.Runtimes[0].Context.PowerMax(); got != want {
			t.Errorf("PowerShare %v: the staying winner's PowerMax after the change = %d, want %d", share, got, want)
		}
	}
}

// A Turns change touches neither the life nor the red life of the winner that stays (system.go:4324-4341).
func TestTeamRunner_NextRound_ATurnsChangeKeepsTheRedLifeOfTheStayingWinner(t *testing.T) {
	r := turnsRunner(t, 600)
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
	r.Match.Runtimes[0].Context.LifeMax = 1500
	r.setHealth(0, 400)
	r.Match.Runtimes[0].Context.RedLife = 1450
	r.setHealth(1, 0)
	r.stepUntil(t, 300, func() bool { return r.Over })
	if err := r.NextRound(); err != nil {
		t.Fatal(err)
	}
	if got := r.Match.Runtimes[0].Context.RedLife; got != 1450 {
		t.Errorf("the staying winner's red life = %d, want the 1450 it had", got)
	}
}
