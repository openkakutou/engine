package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// A 2v2 Simul match of the real reference characters (kfm.def and
// kfm_zss.def) as Ikemen GO plays it: all four fighters step every tick
// (charList runs every member, char.go:14066-14092); P1's standing light
// kick (kfm_zss, kfm.zss:343-359: 26 damage at anim element 3) hits the
// nearest enemy, the P2 of p2list (char.go:15015-15080), not the far one, and
// never its teammates.
func TestE2E_Simul2v2_EveryFighterStepsAndTheKickHitsTheNearestEnemy(t *testing.T) {
	zss := loadReferenceProgram(t, kfmZssDef)
	kfm := loadReferenceProgram(t, kfmCnsDef)
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {zss, at(-100, match.FacingRight)},
		1: {kfm, at(-60, match.FacingLeft)},
		2: {kfm, at(-110, match.FacingRight)},
		3: {zss, at(400, match.FacingLeft)},
	})
	m.State.RandSeed = 1

	var timeAfter [3][match.MaxPlayers]int
	for tick := 1; tick <= 3; tick++ {
		tickTeams(t, m, tick, &[match.MaxPlayers]input.TickInput{})
		for slot := 0; slot < 4; slot++ {
			timeAfter[tick-1][slot] = m.Runtimes[slot].Context.Time
		}
	}
	for slot := 0; slot < 4; slot++ {
		if timeAfter[2][slot]-timeAfter[1][slot] != 1 || timeAfter[1][slot]-timeAfter[0][slot] != 1 {
			t.Errorf("slot %d Time after ticks 1..3 = %v, want it to grow by 1 a tick", slot, []int{timeAfter[0][slot], timeAfter[1][slot], timeAfter[2][slot]})
		}
	}
	if x := m.State.Fighters[0].Position.X; x != -100 {
		t.Errorf("P1 X = %v, want -100: its teammate, standing 10 behind, does not push it", x)
	}
	if x := m.State.Fighters[2].Position.X; x != -110 {
		t.Errorf("P3 X = %v, want -110: teammates do not push", x)
	}
	if got, want := m.Runtimes[0].Context.P2.Position, m.State.Fighters[1].Position; got != want {
		t.Errorf("P1's P2 at %v, want the nearest enemy (slot 1) at %v", got, want)
	}
	if got, want := m.Runtimes[3].Context.P2.Position, m.State.Fighters[0].Position; got != want {
		t.Errorf("P4's P2 at %v, want its nearest enemy (P1) at %v", got, want)
	}

	// P1 kicks: the light kick is button a.
	for tick := 4; tick <= 40; tick++ {
		in := &[match.MaxPlayers]input.TickInput{}
		if tick == 4 {
			in[0] = input.TickInput{Buttons: map[string]bool{"a": true}}
		}
		tickTeams(t, m, tick, in)
	}
	want := []int{1000, 974, 1000, 1000}
	for slot, health := range want {
		if got := m.State.Fighters[slot].Health; got != health {
			t.Errorf("slot %d health = %d, want %d", slot, got, health)
		}
	}
}

// kickTeamRunner is a 2v2 Simul round of the reference characters: P1
// (kfm_zss) and P3 (kfm) against P2 (kfm, 26 life) and P4 (kfm_zss) far away.
// P1's standing light kick does 26 damage (kfm.zss:343-359), so it knocks P2
// out in one hit; P2's life max is its starting health (system.go:4342-4398).
func kickTeamRunner(t *testing.T, roundTimer int) *TeamRunner {
	t.Helper()
	zss := loadReferenceProgram(t, kfmZssDef)
	kfm := loadReferenceProgram(t, kfmCnsDef)
	member := func(prog FighterProgram, x float64, facing match.Facing, life int) TeamMember {
		return TeamMember{Program: prog, Start: match.FighterState{Position: match.Position{X: x}, Facing: facing, Health: life}}
	}
	sides := [2]TeamSetup{
		{Team: match.Team{Mode: match.TeamSimul, Size: 2}, Members: []TeamMember{
			member(zss, -100, match.FacingRight, 1000), member(kfm, -110, match.FacingRight, 1000)}},
		{Team: match.Team{Mode: match.TeamSimul, Size: 2}, Members: []TeamMember{
			member(kfm, -60, match.FacingLeft, 26), member(zss, 400, match.FacingLeft, 1000)}},
	}
	r, err := NewTeamRunner(sides, match.DefaultTeamOptions(), roundTimer, round.DefaultTimings, 1)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// A 2v2 Simul round of the reference characters: P1's kick knocks P2 out; with
// P4 still standing the round goes on (a side is knocked out when all its
// members are, system.go:3581-3592); the timer then decides it on the average
// ratio: P1's side 1.0 against (0/26 + 1000/1000)/2 = 0.5 for P2's
// (system.go:3607-3644), so P1's side wins on time.
func TestE2E_TeamRunnerSimul_OneMemberKnockedOutThenTimeoutDecidedByRatio(t *testing.T) {
	r := kickTeamRunner(t, 400)
	cfg := TickConfig{Bounds: testBounds(), ComboWindow: 60}
	var in [match.MaxPlayers]input.TickInput
	kicked := false
	for tick := 0; tick < 3000 && !r.Over; tick++ {
		in = [match.MaxPlayers]input.TickInput{}
		if r.Clock.State() == 2 && !kicked {
			in[0] = input.TickInput{Buttons: map[string]bool{"a": true}}
			kicked = true
		}
		if err := r.Step(in, cfg); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		if r.Match.State.Fighters[1].Health == 0 && r.Match.State.RoundTimer > 100 && r.Decided.Outcome != round.OutcomeNone {
			t.Fatalf("round decided as %+v with P4 standing and %d ticks left", r.Decided, r.Match.State.RoundTimer)
		}
	}
	if !r.Over {
		t.Fatal("the round never ended")
	}
	if got := r.Match.State.Fighters[1].Health; got != 0 {
		t.Errorf("P2 health = %d, want 0: the kick (26) knocks out its 26 life", got)
	}
	if got := r.Match.State.Fighters[3].Health; got != 1000 {
		t.Errorf("P4 health = %d, want 1000", got)
	}
	want := round.RoundResult{Outcome: round.OutcomeTimeout, Winner: match.SideP1}
	if r.Decided != want {
		t.Errorf("decided = %+v, want %+v (ratio 1.0 against 0.5)", r.Decided, want)
	}
}
