package engine

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/engine/v2/zssexec"
)

// loadTurnsReferenceProgram is loadReferenceProgram for a fighter of a match
// with a Turns side: the program also holds Ikemen GO's data/system.zss and
// data/common.const (testdata/reference stands for data/).
func loadTurnsReferenceProgram(t *testing.T, defPath string) FighterProgram {
	t.Helper()
	path := filepath.Join(referenceDir, defPath)
	prog, missing, err := LoadTurnsFighterProgram(loadChar(t, path), path, referenceDir)
	if err != nil {
		t.Fatalf("LoadTurnsFighterProgram(%s): %v", defPath, err)
	}
	if len(missing) != 0 {
		t.Fatalf("LoadTurnsFighterProgram(%s): files not found: %v", defPath, missing)
	}
	return prog
}

const (
	turnsTimerFrames = 600
	// kfm's standing light punch (kfm.cns state 200) does 23 damage.
	kfmLightPunchDamage = 23
	// turnsFirstMemberPower is the power the first member holds when P1 punches.
	turnsFirstMemberPower = 700
)

// punchTurnsRunner is P1 (kfm, a .cns character) against a Turns side of two:
// kfm_zss with only the life of one punch, then kfm_zss with secondLife. All
// of them carry system.zss.
func punchTurnsRunner(t *testing.T, secondLife int) *TeamRunner {
	t.Helper()
	kfm := loadTurnsReferenceProgram(t, kfmCnsDef)
	zss := loadTurnsReferenceProgram(t, kfmZssDef)
	member := func(prog FighterProgram, x float64, facing match.Facing, life int) TeamMember {
		return TeamMember{Program: prog, Start: match.FighterState{Position: match.Position{X: x}, Facing: facing, Health: life}}
	}
	sides := [2]TeamSetup{
		{Team: match.Team{Mode: match.TeamSingle, Size: 1}, Members: []TeamMember{member(kfm, -100, match.FacingRight, 1000)}},
		{
			Team:    match.Team{Mode: match.TeamTurns, Size: 2},
			Members: []TeamMember{member(zss, -60, match.FacingLeft, kfmLightPunchDamage)},
			Queue:   []TeamMember{member(zss, -60, match.FacingLeft, secondLife)},
		},
	}
	r, err := NewTeamRunner(sides, match.DefaultTeamOptions(), turnsTimerFrames, round.DefaultTimings, 1)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// playPunchRound plays a round of punchTurnsRunner to its end: at the fight's
// start P1's life is set to hurt, the timer to timeLeft and the power of the
// first Turns member to turnsFirstMemberPower, then P1 punches.
func playPunchRound(t *testing.T, r *TeamRunner, hurt, timeLeft int) {
	t.Helper()
	cfg := TickConfig{Bounds: testBounds(), ComboWindow: 60}
	punched := false
	for tick := 0; tick < 3000 && !r.Over; tick++ {
		var in [match.MaxPlayers]input.TickInput
		if r.Clock.State() == 2 && !punched {
			r.Match.State.Fighters[0].Health, r.Match.Runtimes[0].Context.Health = hurt, hurt
			r.Match.State.RoundTimer = timeLeft
			r.Match.State.Fighters[1].Power, r.Match.Runtimes[1].Context.Power = turnsFirstMemberPower, turnsFirstMemberPower
			r.Match.State.TeamPower[match.SideP2] = turnsFirstMemberPower
			in[0] = input.TickInput{Buttons: map[string]bool{"x": true}}
			punched = true
		}
		if err := r.Step(in, cfg); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
	}
	if !r.Over {
		t.Fatal("the round never ended")
	}
}

// P1's punch knocks the first member out (23 damage against 23 life). Ikemen
// GO sends the second in at its full life with the power the first had, at
// the starting position, while P1 recovers life during the win in RoundState 4
// (data/system.zss:49-75, v1.0.0): with a life max of 1000, Recovery.Base 0 and
// .Bonus 27.5 (defaultConfig.ini:93-95) it recovers
// round(1000*0/100 + 1000*27.5/100 * timeRemaining/(timeRemaining+timeElapsed)).
// The timer is 600 ticks, set to 150 left when P1 punches; the punch lands
// that tick and the life goes down in the defender's next action
// (char.go:12612-12617), so the round ends 5 ticks later, the KO's own tick
// counting as fight time (system.go:3377), with 144 left and 456 elapsed:
// 1000*27.5/100 = 275, 275 * 144/(144+456) = 66.0, 66.
func TestE2E_TurnsTeamRunner_KnockedOutMemberIsReplacedAndTheSurvivorRecoversPerSystemZss(t *testing.T) {
	r := punchTurnsRunner(t, 1000)
	playPunchRound(t, r, 400, 150)
	if want := (round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP1}); r.Decided != want {
		t.Fatalf("decided = %+v, want %+v", r.Decided, want)
	}
	if remaining := r.Match.State.RoundTimer; remaining != 144 {
		t.Fatalf("time remaining when the round ended = %d, want 144 (the hand calculation above)", remaining)
	}
	if got := r.Match.State.Fighters[0].Health; got != 400+66 {
		t.Errorf("P1 life at the end of the round = %d, want 400 + 66 recovered", got)
	}
	carried := r.Match.State.Fighters[1].Power
	if carried < turnsFirstMemberPower {
		t.Fatalf("the knocked out member has power %d, want at least the %d it held", carried, turnsFirstMemberPower)
	}
	life := r.Match.State.Fighters[0].Health
	power := r.Match.State.Fighters[0].Power
	r.Match.Runtimes[0].Context.RedLife = life + 100
	if err := r.NextRound(); err != nil {
		t.Fatal(err)
	}
	st := r.Match.State
	if st.Fighters[1].Health != 1000 || st.LifeMax[1] != 1000 {
		t.Errorf("second member life %d (max %d), want 1000", st.Fighters[1].Health, st.LifeMax[1])
	}
	if st.Fighters[1].Power != carried {
		t.Errorf("second member power %d, want the %d of the first", st.Fighters[1].Power, carried)
	}
	if st.Fighters[1].Position.X != -60 {
		t.Errorf("second member at x=%v, want -60", st.Fighters[1].Position.X)
	}
	if st.Fighters[0].Health != life || st.Fighters[0].Power != power {
		t.Errorf("P1 life, power = %d, %d, want the %d, %d it ended the round with", st.Fighters[0].Health, st.Fighters[0].Power, life, power)
	}
	if got := r.Match.Runtimes[0].Context.RedLife; got != life+100 {
		t.Errorf("P1 red life %d, want the %d it ended the round with (system.go:4480-4505 does not touch it)", got, life+100)
	}
	if r.MemberOnField(match.SideP2) != 1 || r.MembersLeft(match.SideP2) != 1 {
		t.Errorf("member on field %d, members left %d, want 1 and 1", r.MemberOnField(match.SideP2), r.MembersLeft(match.SideP2))
	}
}

// With its last member knocked out the Turns side has lost the match: the
// winner's recovery needs "not matchOver" (system.zss:54, v1.0.0), so P1 keeps the life
// it has.
func TestE2E_TurnsTeamRunner_LastMemberKnockedOut_SurvivorDoesNotRecover(t *testing.T) {
	r := punchTurnsRunner(t, kfmLightPunchDamage)
	playPunchRound(t, r, 400, 150)
	if err := r.NextRound(); err != nil {
		t.Fatal(err)
	}
	playPunchRound(t, r, 400, 150)
	if left := r.MembersLeft(match.SideP2); left != 0 {
		t.Fatalf("members left = %d, want 0", left)
	}
	if got := r.Match.State.Fighters[0].Health; got != 400 {
		t.Errorf("P1 life at the end of the match = %d, want the 400 it had: no recovery once the match is over", got)
	}
	if err := r.NextRound(); err == nil {
		t.Errorf("NextRound after the last member fell returned no error")
	}
}

func TestLoadTurnsFighterProgram_AddsSystemStatesAndConstants(t *testing.T) {
	turns := loadTurnsReferenceProgram(t, kfmCnsDef)
	plain := loadReferenceProgram(t, kfmCnsDef)
	if !turns.hasState(-4) || !turns.hasState(zssexec.RelativeState) || plain.hasState(zssexec.RelativeState) {
		t.Errorf("Turns program has -4 and +1: %v %v, plain program has +1: %v, want true, true, false", turns.hasState(-4), turns.hasState(zssexec.RelativeState), plain.hasState(zssexec.RelativeState))
	}
	if got := turns.Constants.Lookup("taginvelx").Float(); got != 12.5 {
		t.Errorf("TagInVelX = %v, want 12.5: common.const is loaded (system.zss reads StateDownedGetHit_gettingUp)", got)
	}
	if slices.Contains(commandNames(turns), "TagShiftFwd") {
		t.Errorf("a Turns program has the Tag commands: %v", commandNames(turns))
	}
}

func TestLoadTurnsFighterProgram_CommonFilesNotFound_AreReportedMissing(t *testing.T) {
	path := filepath.Join(referenceDir, kfmCnsDef)
	_, missing, err := LoadTurnsFighterProgram(loadChar(t, path), path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"system.zss", "common.const"} {
		if !slices.Contains(missing, want) {
			t.Errorf("missing = %v, want it to list %s", missing, want)
		}
	}
}
