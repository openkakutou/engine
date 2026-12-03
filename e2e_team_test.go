package engine

import (
	"testing"

	"github.com/openkakutou/character/zss"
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

// teamProbe is a state a fighter of a 2v2 Simul match enters first: it records
// what its team triggers and redirections read in its variables, then goes to
// state 7001 if all of them read as Ikemen GO's do (the checks hold for every
// fighter of the match, from either seat), else to 7002. The numbers come from
// Ikemen GO's source: NumPartner, NumEnemy, TeamSize, TeamMode, TeamSide,
// MemberNo, PlayerNo, NumPlayer, Standby, partner(n), enemy(n), PlayerNoExist,
// PlayerIndexExist, PlayerIDExist and playerid(id) (char.go:5384-5449, 6002-
// 6040, 6179-6184, 6423-6443; bytecode.go:2655-2735, 3883-3940; system.go:
// 1732-1813).
const teamProbe = `
[Statedef 7000]
type = S
movetype = I
physics = S
anim = 0
ctrl = 0

[State 7000, nearest enemy]
type = VarSet
trigger1 = Time = 0
v = 0
value = enemynear(0),PlayerNo

[State 7000, farther enemy]
type = VarSet
trigger1 = Time = 0
v = 1
value = enemynear(1),PlayerNo

[State 7000, partner]
type = VarSet
trigger1 = Time = 0
v = 2
value = partner,PlayerNo

[State 7000, p2]
type = VarSet
trigger1 = Time = 0
v = 3
value = p2,PlayerNo

[State 7000, check]
type = ChangeState
trigger1 = Time = 0
trigger1 = NumPartner = 1 && NumEnemy = 2 && TeamSize = 2 && NumPlayer = 4
trigger1 = TeamMode = Simul && TeamMode != Single && TeamMode != Tag && !Standby
trigger1 = TeamSide = (PlayerNo - 1) % 2 + 1
trigger1 = partner,PlayerNo = PlayerNo + 2 - 4 * (MemberNo - 1)
trigger1 = partner,partner,PlayerNo = PlayerNo
trigger1 = enemy,TeamSide != TeamSide && enemy(1),TeamSide != TeamSide && enemy(2),TeamSide = 0 && partner(1),PlayerNo = 0
trigger1 = PlayerNoExist(4) && !PlayerNoExist(5) && PlayerIndexExist(3) && !PlayerIndexExist(4)
trigger1 = PlayerIDExist(ID) && PlayerID(ID),PlayerNo = PlayerNo
value = 7001

[State 7000, fail]
type = ChangeState
trigger1 = Time = 0
value = 7002

[Statedef 7001]
type = S
movetype = I
physics = S
anim = 0
ctrl = 0

[Statedef 7002]
type = S
movetype = I
physics = S
anim = 0
ctrl = 0
`

// teamProbeStates is teamProbe without its state 7000, for a character whose
// state 7000 is written in .zss.
const teamProbeStates = `
[Statedef 7001]
type = S
movetype = I
physics = S
anim = 0
ctrl = 0

[Statedef 7002]
type = S
movetype = I
physics = S
anim = 0
ctrl = 0
`

// teamProbeZss is teamProbe's check written in .zss.
const teamProbeZss = `
[Statedef 7000; type: S; movetype: I; physics: S; anim: 0; ctrl: 0;]
if time = 0 {
	varSet{v: 0; value: enemynear(0),PlayerNo}
	varSet{v: 1; value: enemynear(1),PlayerNo}
	varSet{v: 2; value: partner,PlayerNo}
	varSet{v: 3; value: p2,PlayerNo}
	if numPartner = 1 && numEnemy = 2 && teamSize = 2 && numPlayer = 4 && teamMode = simul && !standby && teamSide = (playerNo - 1) % 2 + 1 && partner,playerNo = playerNo + 2 - 4 * (memberNo - 1) && playerNoExist(4) && !playerNoExist(5) && playerIDExist(id) && playerID(id),playerNo = playerNo {
		changeState{value: 7001}
	}
	changeState{value: 7002}
}
`

// A .cns and a .zss state read the team triggers in a 2v2 Simul match of the
// reference characters (kfm_zss at P1 and P4, kfm at P2 and P3, P2's own
// states written in .zss) and each takes the state change Ikemen GO's values
// lead to; the redirections to the nearest enemies, the partner and P2 read the
// players the positions say (distances along the facing, char.go:15015-15080).
func TestE2E_Simul2v2_TeamTriggersInCnsAndZssStatesDriveTheStateChange(t *testing.T) {
	kfmZss := programWith(t, loadReferenceProgram(t, kfmZssDef), teamProbe)
	kfm := programWith(t, loadReferenceProgram(t, kfmCnsDef), teamProbe)
	kfmZssProbe := programWith(t, loadReferenceProgram(t, kfmCnsDef), teamProbeStates).WithScripts([]zss.Script{mustScript(t, teamProbeZss)})
	at7000 := func(x float64, facing match.Facing) match.FighterState {
		f := at(x, facing)
		f.StateNo = 7000
		return f
	}
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {kfmZss, at7000(-100, match.FacingRight)},
		1: {kfmZssProbe, at7000(-60, match.FacingLeft)},
		2: {kfm, at7000(-110, match.FacingRight)},
		3: {kfmZss, at7000(400, match.FacingLeft)},
	})
	m.State.RandSeed = 1
	res := tickTeams(t, m, 1, noInput)
	for slot := 0; slot < 4; slot++ {
		if got := res.State.Fighters[slot].StateNo; got != 7001 {
			t.Errorf("slot %d is in state %d after its probe, want 7001 (every team trigger as Ikemen GO reads it)", slot, got)
		}
	}
	// Positions: P1 -100 right, P2 -60 left, P3 -110 right, P4 400 left.
	// enemynear(0), enemynear(1), partner, p2 by player number.
	want := map[int][4]int{
		0: {2, 4, 3, 2},
		1: {1, 3, 4, 1},
		2: {2, 4, 1, 2},
		3: {1, 3, 2, 1},
	}
	for slot, vars := range want {
		for i, w := range vars {
			if got := m.Runtimes[slot].Context.Vars[i]; got != w {
				t.Errorf("slot %d var(%d) = %d, want %d", slot, i, got, w)
			}
		}
	}
}
