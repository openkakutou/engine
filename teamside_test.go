package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// hurtProgramWith is hurtProgram whose state 0 runs controllers with their
// own triggers (hurtProgram gives every controller trigger 1).
func hurtProgramWith(controllers ...cns.Controller) FighterProgram {
	prog := hurtProgram()
	def := prog.States[0]
	def.Controllers = controllers
	prog.States[0] = def
	return prog
}

// timedHitProgram is an attacker with a wide hit box whose HitDef (damage 30,
// attr S, NA, plus params) runs when trigger holds, and the extra controllers.
func timedHitProgram(trigger string, params map[string]string, extra ...cns.Controller) FighterProgram {
	p := map[string]string{"damage": "30", "attr": "S, NA"}
	for k, v := range params {
		p[k] = v
	}
	prog := wideHitProgram()
	def := prog.States[0]
	def.Controllers = append([]cns.Controller{{Type: "HitDef", Triggers: []string{trigger}, Parameters: p}}, extra...)
	prog.States[0] = def
	return prog
}

// friendlyFireMatch is a 2v2 with the attacker in slot 0 facing right, its
// partner (slot 2) behind it and both enemies ahead, all in reach of the hit
// box.
func friendlyFireMatch(t *testing.T, attacker FighterProgram) *TeamMatch {
	t.Helper()
	return newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {attacker, at(0, match.FacingRight)},
		1: {hurtProgram(), at(40, match.FacingLeft)},
		2: {hurtProgram(), at(-50, match.FacingRight)},
		3: {hurtProgram(), at(50, match.FacingLeft)},
	})
}

func healths(m *TeamMatch) [4]int {
	var out [4]int
	for slot := range out {
		out[slot] = m.State.Fighters[slot].Health
	}
	return out
}

var noInput = &[match.MaxPlayers]input.TickInput{}

// Every fighter's Context says where it stands in its team, for the team
// triggers (the slot is playerNo, bytecode.go:3902-3903; the mode and the size
// are sys.tmode and sys.numSimul, char.go:6423-6443).
func TestTickTeams_EveryFighterReadsItsPlaceInItsTeam(t *testing.T) {
	m := newTeamMatch(t, [2]match.Team{{Mode: match.TeamSimul, Size: 2}, {Mode: match.TeamTag, Size: 3}}, map[int]teamSlot{
		0: {bodyProgram(), at(-300, match.FacingRight)},
		1: {bodyProgram(), at(300, match.FacingLeft)},
		2: {bodyProgram(), at(-200, match.FacingRight)},
		3: {bodyProgram(), at(200, match.FacingLeft)},
		5: {bodyProgram(), at(250, match.FacingLeft)},
	})
	tickTeams(t, m, 1, noInput)
	// Options.Turns.Recovery.Bonus is Ikemen GO's default 27.5 (defaultConfig.ini:95).
	want := map[int]evaluator.TeamInfo{
		0: {Slot: 0, Mode: match.TeamSimul, Size: 2, TurnsRecoveryBonus: 27.5, PowerMax: 3000},
		1: {Slot: 1, Mode: match.TeamTag, Size: 3, TurnsRecoveryBonus: 27.5, PowerMax: 3000},
		2: {Slot: 2, Mode: match.TeamSimul, Size: 2, MemberNo: 1, TurnsRecoveryBonus: 27.5, PowerMax: 3000},
		3: {Slot: 3, Mode: match.TeamTag, Size: 3, MemberNo: 1, TurnsRecoveryBonus: 27.5, PowerMax: 3000},
		5: {Slot: 5, Mode: match.TeamTag, Size: 3, MemberNo: 2, TurnsRecoveryBonus: 27.5, PowerMax: 3000},
	}
	for slot, info := range want {
		if got := m.Runtimes[slot].Context.Team; got != info {
			t.Errorf("slot %d Team = %+v, want %+v", slot, got, info)
		}
	}
}

// A one-on-one match is Single with a team of one, whatever the caller calls
// the team (setTeamMode makes a Simul of one Single, script.go:6894-6906).
func TestTick_OneOnOne_EveryFighterReadsASingleTeamOfOne(t *testing.T) {
	result := tickPair(t, [2]FighterProgram{{States: idleStates()}, {States: idleStates()}},
		[2]match.FighterState{{Position: match.Position{X: -100}, Health: 1000}, {Position: match.Position{X: 100}, Facing: match.FacingLeft, Health: 1000}}, 0)
	for side := range result.Fighters {
		want := evaluator.TeamInfo{Slot: side, Mode: match.TeamSingle, Size: 1}
		if got := result.Fighters[side].Context.Team; got != want {
			t.Errorf("side %d Team = %+v, want %+v", side, got, want)
		}
	}
	m := newTeamMatch(t, [2]match.Team{{Mode: match.TeamSimul, Size: 1}, {Mode: match.TeamSingle, Size: 1}}, map[int]teamSlot{
		0: {bodyProgram(), at(-100, match.FacingRight)},
		1: {bodyProgram(), at(100, match.FacingLeft)},
	})
	tickTeams(t, m, 1, noInput)
	if got := m.Runtimes[0].Context.Team; got.Mode != match.TeamSingle || got.Size != 1 {
		t.Errorf("a Simul side of one reads Team %+v, want single, size 1", got)
	}
}

// NumTarget and target, follow the enemy the fighter hit (the farther one
// here), not its P2 (char.go:6211-6224, 10387-10404).
func TestTickTeams_NumTargetAndTargetRedirection_FollowTheEnemyHitNotTheP2(t *testing.T) {
	attacker := wideHitProgram(
		ctrlWith("VarSet", "Time >= 1", map[string]string{"var(0)": "NumTarget"}),
		ctrlWith("VarSet", "Time >= 1", map[string]string{"var(1)": "target,PlayerNo"}),
		ctrlWith("VarSet", "Time >= 1", map[string]string{"var(2)": "p2,PlayerNo"}),
	)
	def := attacker.States[0]
	for i := 1; i < len(def.Controllers); i++ { // wideHitProgram gave them trigger 1
		def.Controllers[i].Triggers = []string{"Time >= 1"}
	}
	attacker.States[0] = def
	noBody := FighterProgram{States: idleStates()}
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {attacker, at(0, match.FacingRight)},
		1: {noBody, at(10, match.FacingLeft)},
		2: {bodyProgram(), at(-400, match.FacingRight)},
		3: {hurtProgram(), at(50, match.FacingLeft)},
	})
	tickTeams(t, m, 1, noInput)
	tickTeams(t, m, 2, noInput)
	vars := m.Runtimes[0].Context.Vars
	if vars[0] != 1 || vars[1] != 4 || vars[2] != 2 {
		t.Errorf("NumTarget, target,PlayerNo, p2,PlayerNo = %d, %d, %d, want 1, 4, 2", vars[0], vars[1], vars[2])
	}
}

// hitdefTargets (char.go:869, 11193-11195) keeps a HitDef from hitting the
// same enemy twice, not from hitting another one that reaches it later.
func TestTickTeams_HitDefReachingASecondEnemyOnALaterTick_HitsItOnce(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {timedHitProgram("Time = 0", nil), at(0, match.FacingRight)},
		1: {hurtProgram(), at(40, match.FacingLeft)},
		2: {bodyProgram(), at(-400, match.FacingRight)},
		3: {hurtProgramWith(ctrlWith("PosSet", "Time = 1", map[string]string{"x": "50"})), at(300, match.FacingLeft)},
	})
	for tick := 1; tick <= 4; tick++ {
		tickTeams(t, m, tick, noInput)
		if tick == 1 && m.State.Fighters[3].Health != 1000 {
			t.Fatalf("slot 3 was hit at tick 1, out of reach")
		}
	}
	if got, want := healths(m), [4]int{1000, 970, 1000, 970}; got != want {
		t.Errorf("health after 4 ticks = %v, want %v: each enemy hit once", got, want)
	}
}

// HitOnce (char.go:904-913 makes it default to 1 for a throw; 14363-14365 spends
// the HitDef on its first hit): only one enemy is hit, the first in slot order.
// shortcut under test: Ikemen GO picks the first of its distance-sorted
// candidates.
func TestTickTeams_HitDefWithHitOnce_HitsOneEnemyAndThrowsDefaultToIt(t *testing.T) {
	cases := []struct {
		name   string
		params map[string]string
		want   [4]int
	}{
		{"hitonce 1", map[string]string{"hitonce": "1"}, [4]int{1000, 970, 1000, 1000}},
		{"a throw", map[string]string{"attr": "S, NT"}, [4]int{1000, 970, 1000, 1000}},
		{"a throw with hitonce 0", map[string]string{"attr": "S, NT", "hitonce": "0"}, [4]int{1000, 970, 1000, 970}},
		{"hitonce 0", map[string]string{"hitonce": "0"}, [4]int{1000, 970, 1000, 970}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newTeamMatch(t, simul2v2, map[int]teamSlot{
				0: {timedHitProgram("Time = 0", tc.params), at(0, match.FacingRight)},
				1: {hurtProgram(), at(40, match.FacingLeft)},
				2: {bodyProgram(), at(-400, match.FacingRight)},
				3: {hurtProgram(), at(50, match.FacingLeft)},
			})
			tickTeams(t, m, 1, noInput)
			tickTeams(t, m, 2, noInput)
			if got := healths(m); got != tc.want {
				t.Errorf("health = %v, want %v", got, tc.want)
			}
		})
	}
}

// compiler_functions.go:1787-1810 (affectteam E/B/F = 1/0/-1, teamside),
// char.go:1114-1116 (affectsTeamside): E hits the getters of other teamsides
// than the HitDef's, F those of its own, B everyone; the HitDef's teamside is
// its fighter's unless given (1 or 2, internally 0 or 1; bytecode.go:
// 8262-8270 ignores a number past 2).
func TestTickTeams_HitDefAffectTeamAndTeamSide_PickTheFightersHit(t *testing.T) {
	cases := []struct {
		name   string
		params map[string]string
		want   [4]int // slot 0 is the attacker, 2 its partner, 1 and 3 the enemies
	}{
		{"default is the enemies", nil, [4]int{1000, 970, 1000, 970}},
		{"affectteam E", map[string]string{"affectteam": "E"}, [4]int{1000, 970, 1000, 970}},
		{"affectteam B is everyone", map[string]string{"affectteam": "B"}, [4]int{1000, 970, 970, 970}},
		{"affectteam F is the partner", map[string]string{"affectteam": "F"}, [4]int{1000, 1000, 970, 1000}},
		{"affectteam in lower case", map[string]string{"affectteam": "f"}, [4]int{1000, 1000, 970, 1000}},
		{"teamside 2 makes the own team the other one", map[string]string{"teamside": "2"}, [4]int{1000, 1000, 970, 1000}},
		{"teamside 1 is the fighter's own", map[string]string{"teamside": "1"}, [4]int{1000, 970, 1000, 970}},
		{"teamside 2 with affectteam F hits the enemies", map[string]string{"teamside": "2", "affectteam": "F"}, [4]int{1000, 970, 1000, 970}},
		{"teamside 0 is neutral: everyone is another team", map[string]string{"teamside": "0"}, [4]int{1000, 970, 970, 970}},
		{"teamside past 2 is ignored", map[string]string{"teamside": "3"}, [4]int{1000, 970, 1000, 970}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := friendlyFireMatch(t, timedHitProgram("Time = 0", tc.params))
			tickTeams(t, m, 1, noInput)
			tickTeams(t, m, 2, noInput) // the damage of the hit is taken on the next tick (char.go:12612-12617)
			if got := healths(m); got != tc.want {
				t.Errorf("health = %v, want %v", got, tc.want)
			}
		})
	}
}

// A projectile takes affectteam and teamside like a HitDef (bytecode.go:
// 9554-9565), its teamside the thrower's when not given.
func TestTickTeams_ProjectileAffectTeamAndTeamSide_PickTheFightersHit(t *testing.T) {
	cases := []struct {
		name   string
		params map[string]string
		hitsP3 bool
	}{
		{"default does not hit the partner", nil, false},
		{"affectteam B hits the partner", map[string]string{"affectteam": "B"}, true},
		{"affectteam F hits the partner", map[string]string{"affectteam": "F"}, true},
		{"teamside 2 hits the partner", map[string]string{"teamside": "2"}, true},
		{"teamside 1 is the thrower's own", map[string]string{"teamside": "1"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newTeamMatch(t, simul2v2, map[int]teamSlot{
				0: {casterProgram(tc.params), at(0, match.FacingRight)},
				1: {hurtProgram(), at(600, match.FacingLeft)},
				2: {hurtProgram(), at(34, match.FacingRight)},
				3: {hurtProgram(), at(700, match.FacingLeft)},
			})
			for tick := 1; tick <= 4; tick++ {
				tickTeams(t, m, tick, noInput)
			}
			hit := m.State.Fighters[2].Health < 1000
			if hit != tc.hitsP3 {
				t.Errorf("partner health = %d, hit = %v, want %v", m.State.Fighters[2].Health, hit, tc.hitsP3)
			}
		})
	}
}

// pushAffectTeam (char.go:14570-14580): partners push each other unless both
// push only enemies; enemies are skipped if either pushes only its own team.
// PlayerPush sets it (compiler_functions.go:3565-3581, bytecode.go:11322-11323).
func TestTickTeams_PlayerPushAffectTeam_PushesPartnersAndSkipsEnemiesAsAsked(t *testing.T) {
	cases := []struct {
		name     string
		affect   string
		partners [2]float64 // slots 0 and 2, 10 apart and overlapping
		enemies  [2]float64 // slots 0 and 1, 20 apart and overlapping
	}{
		{"E pushes enemies only", "E", [2]float64{0, 10}, [2]float64{-6, 26}},
		{"B pushes partners and enemies", "B", [2]float64{-11, 21}, [2]float64{-6, 26}},
		{"F pushes partners only", "F", [2]float64{-11, 21}, [2]float64{0, 20}},
	}
	for _, tc := range cases {
		prog := func() FighterProgram {
			p := bodyProgram()
			def := p.States[0]
			def.Controllers = []cns.Controller{ctrlWith("PlayerPush", "1", map[string]string{"affectteam": tc.affect})}
			p.States[0] = def
			return p
		}
		t.Run(tc.name+" partners", func(t *testing.T) {
			m := newTeamMatch(t, simul2v2, map[int]teamSlot{
				0: {prog(), at(0, match.FacingRight)}, 1: {bodyProgram(), at(400, match.FacingLeft)},
				2: {bodyProgram(), at(10, match.FacingRight)}, 3: {bodyProgram(), at(450, match.FacingLeft)},
			})
			res := tickTeams(t, m, 1, noInput)
			if x0, x2 := res.State.Fighters[0].Position.X, res.State.Fighters[2].Position.X; x0 != tc.partners[0] || x2 != tc.partners[1] {
				t.Errorf("partners at %v, %v, want %v, %v", x0, x2, tc.partners[0], tc.partners[1])
			}
		})
		t.Run(tc.name+" enemies", func(t *testing.T) {
			m := newTeamMatch(t, simul2v2, map[int]teamSlot{
				0: {prog(), at(0, match.FacingRight)}, 1: {bodyProgram(), at(20, match.FacingLeft)},
				2: {bodyProgram(), at(-400, match.FacingRight)}, 3: {bodyProgram(), at(450, match.FacingLeft)},
			})
			res := tickTeams(t, m, 1, noInput)
			if x0, x1 := res.State.Fighters[0].Position.X, res.State.Fighters[1].Position.X; x0 != tc.enemies[0] || x1 != tc.enemies[1] {
				t.Errorf("enemies at %v, %v, want %v, %v", x0, x1, tc.enemies[0], tc.enemies[1])
			}
		})
	}
}

// ModifyPlayer teamside (compiler_functions.go:6469, bytecode.go:15905-15915):
// 0, 1 or 2 is neutral or a team, others are ignored; the enemies are
// evaluated again, so the next HitDef and P2 see the new teams.
func TestTickTeams_ModifyPlayerTeamSide_ChangesTheFightersTeamAndItsEnemies(t *testing.T) {
	cases := []struct {
		name     string
		teamside string
		side     match.Side
		trigger  int // the TeamSide trigger it then reads
	}{
		{"2 is the other team", "2", match.SideP2, 2},
		{"1 is the own team", "1", match.SideP1, 1},
		{"0 is neutral", "0", -1, 0},
		{"3 is ignored", "3", match.SideP1, 1},
		{"-1 is ignored", "-1", match.SideP1, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			attacker := timedHitProgram("Time = 1", nil,
				ctrlWith("ModifyPlayer", "Time = 0", map[string]string{"teamside": tc.teamside}),
				ctrlWith("VarSet", "Time = 1", map[string]string{"var(0)": "TeamSide"}))
			m := friendlyFireMatch(t, attacker)
			tickTeams(t, m, 1, noInput)
			if got := m.State.Fighters[0].Side; got != tc.side {
				t.Errorf("slot 0 side after ModifyPlayer = %v, want %v", got, tc.side)
			}
			tickTeams(t, m, 2, noInput)
			if got := m.Runtimes[0].Context.Vars[0]; got != tc.trigger {
				t.Errorf("TeamSide = %d, want %d", got, tc.trigger)
			}
		})
	}
}

func TestTickTeams_ModifyPlayerToTheOtherTeam_TurnsItsPartnersIntoEnemiesAndTheEnemiesIntoTeammates(t *testing.T) {
	attacker := timedHitProgram("Time = 1", nil, ctrlWith("ModifyPlayer", "Time = 0", map[string]string{"teamside": "2"}))
	m := friendlyFireMatch(t, attacker)
	tickTeams(t, m, 1, noInput)
	tickTeams(t, m, 2, noInput)
	tickTeams(t, m, 3, noInput) // the damage of the tick-2 hit is taken on tick 3 (char.go:12612-12617)
	// Now on the side of slots 1 and 3, its HitDef of tick 2 hits slot 2, the
	// one left on the other side, and neither of them.
	if got, want := healths(m), [4]int{1000, 1000, 970, 1000}; got != want {
		t.Errorf("health = %v, want %v", got, want)
	}
	m.Link()
	if got := m.Runtimes[0].Context.P2.Position.X; got != -50 {
		t.Errorf("slot 0's P2 at x = %v, want -50 (slot 2, its only enemy now)", got)
	}
	if got := m.Runtimes[1].Context.P2.Position.X; got != -50 {
		t.Errorf("slot 1's P2 at x = %v, want -50: slot 0 is its teammate now", got)
	}
}

// GetHitVar(teamside) is ghv.teamside + 1 (bytecode.go:3652-3653), the HitDef's
// teamside as set by the hit (char.go:11627, 11695) and -1 before any
// (char.go:1224); GetHitVarSet teamside sets it (compiler_functions.go:6728,
// bytecode.go:16120-16121).
func TestTickTeams_GetHitVarTeamSide_IsTheHitDefsTeamSideAndGetHitVarSetChangesIt(t *testing.T) {
	set := ctrlWith("GetHitVarSet", "Time = 0", map[string]string{"teamside": "2"})
	m := friendlyFireMatch(t, timedHitProgram("Time = 0", nil))
	m.Programs[3], m.Runtimes[3] = readerOf(t, m, 3, set)
	tickTeams(t, m, 1, noInput)
	// Slots 1 and 3 were hit by slot 0, whose teamside is 0 (read 1); slot 3
	// had set 2 on that tick, before the hit replaced it; slot 2 was not hit.
	for slot, want := range map[int]float64{1: 1, 3: 1, 2: -1} {
		got, err := evaluator.Evaluate("GetHitVar(teamside)", m.Runtimes[slot].Context)
		if err != nil {
			t.Fatal(err)
		}
		if got.Float() != want {
			t.Errorf("slot %d reads GetHitVar(teamside) = %v, want %v", slot, got.Float(), want)
		}
	}
}

func TestTickTeams_GetHitVarSetTeamSide_IsReadBackWithoutAHit(t *testing.T) {
	set := ctrlWith("GetHitVarSet", "Time = 0", map[string]string{"teamside": "2"})
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {bodyProgram(), at(-300, match.FacingRight)}, 1: {bodyProgram(), at(300, match.FacingLeft)},
		2: {bodyProgram(), at(-200, match.FacingRight)}, 3: {bodyProgram(), at(200, match.FacingLeft)},
	})
	m.Programs[0], m.Runtimes[0] = readerOf(t, m, 0, set)
	tickTeams(t, m, 1, noInput)
	got, err := evaluator.Evaluate("GetHitVar(teamside)", m.Runtimes[0].Context)
	if err != nil {
		t.Fatal(err)
	}
	if got.Float() != 2 {
		t.Errorf("GetHitVar(teamside) after GetHitVarSet teamside = 2 reads %v, want 2", got.Float())
	}
}

// readerOf is the program of slot with controllers in its state 0, its body
// and hurt box kept, and its runtime.
func readerOf(t *testing.T, m *TeamMatch, slot int, controllers ...cns.Controller) (FighterProgram, FighterRuntime) {
	t.Helper()
	prog := hurtProgramWith(controllers...)
	rt, err := prog.NewRuntime(m.State.Fighters[slot])
	if err != nil {
		t.Fatal(err)
	}
	return prog, rt
}

// A member's life max is the team's, not its character's (system.go:4342-4398):
// LifeMax reads it, and LifeAdd and LifeSet stop there.
func TestTickTeams_LifeMax_IsTheMembersLifeMaxOfTheMatchNotItsCharactersLife(t *testing.T) {
	probe := func() FighterProgram {
		return hurtProgramWith(
			ctrlWith("VarSet", "Time = 0", map[string]string{"var(0)": "LifeMax"}),
			ctrlWith("LifeSet", "Time = 1", map[string]string{"value": "5000"}),
			ctrlWith("VarSet", "Time = 2", map[string]string{"var(1)": "Life"}),
		)
	}
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {probe(), at(-300, match.FacingRight)}, 1: {probe(), at(300, match.FacingLeft)},
		2: {probe(), at(-200, match.FacingRight)}, 3: {probe(), at(200, match.FacingLeft)},
	})
	m.State.LifeMax = [match.MaxPlayers]int{750, 1000, 1500, 400}
	for slot := range m.State.LifeMax[:4] {
		m.State.Fighters[slot].Health = 300
	}
	for tick := 1; tick <= 3; tick++ {
		tickTeams(t, m, tick, noInput)
	}
	wantMax := [4]int{750, 1000, 1500, 400}
	for slot, want := range wantMax {
		ctx := m.Runtimes[slot].Context
		if ctx.Vars[0] != want || ctx.Vars[1] != want || m.State.Fighters[slot].Health != want {
			t.Errorf("slot %d: LifeMax %d, Life after LifeSet 5000 %d, health %d, want %d for all", slot, ctx.Vars[0], ctx.Vars[1], m.State.Fighters[slot].Health, want)
		}
	}
}

// A one-on-one fighter keeps reading its character's [Data] life: the match
// state's life max is not set by Tick.
func TestTick_OneOnOne_LifeMaxIsTheCharactersDataLife(t *testing.T) {
	probe := FighterProgram{States: stateWith(ctrl("VarSet", "var(0)", "LifeMax"))}
	probe.States[0] = withTriggers(probe.States[0], "Time = 0")
	result := tickPair(t, [2]FighterProgram{probe, {States: idleStates()}},
		[2]match.FighterState{{Position: match.Position{X: -100}, Health: 600}, {Position: match.Position{X: 100}, Facing: match.FacingLeft, Health: 1000}}, 0)
	if got := result.Fighters[0].Context.Vars[0]; got != 1000 {
		t.Errorf("LifeMax = %d, want 1000 (Ikemen GO's default [Data] life)", got)
	}
}

func withTriggers(def cns.StateDef, trigger string) cns.StateDef {
	for i := range def.Controllers {
		def.Controllers[i].Triggers = []string{trigger}
	}
	return def
}

// system.go:4425-4435: only round 1 starts a fighter's power from 0 (the
// 1 vs 1 runner starts it again, decision 015); life goes back to its max
// (system.go:4460-4479).
func TestTeamRunner_NextRound_KeepsPowerAndRefillsLife(t *testing.T) {
	r := kickTeamRunner(t, 400)
	for slot := 0; slot < 4; slot++ {
		if got := r.Match.State.Fighters[slot].Power; got != 0 {
			t.Fatalf("round 1 slot %d power = %d, want 0", slot, got)
		}
	}
	powers := [4]int{700, 2999, 700, 2999} // one power per team: PowerShare pools it
	for slot, power := range powers {
		r.Match.State.Fighters[slot].Power = power
		r.Match.Runtimes[slot].Context.Power = power
		r.Match.State.TeamPower[match.SideOfSlot(slot)] = power
		r.Match.State.Fighters[slot].Health = 5
	}
	if err := r.NextRound(); err != nil {
		t.Fatal(err)
	}
	if r.Match.State.Round != 2 {
		t.Fatalf("round = %d, want 2", r.Match.State.Round)
	}
	for slot, power := range powers {
		if got := r.Match.State.Fighters[slot].Power; got != power {
			t.Errorf("round 2 slot %d power = %d, want %d", slot, got, power)
		}
		if got := r.Match.Runtimes[slot].Context.Power; got != power {
			t.Errorf("round 2 slot %d Power trigger = %d, want %d", slot, got, power)
		}
		if got, max := r.Match.State.Fighters[slot].Health, r.Match.State.LifeMax[slot]; got != max {
			t.Errorf("round 2 slot %d health = %d, want its life max %d", slot, got, max)
		}
	}
}

// A helper's HitDef takes affectteam like the player's own (bytecode.go:
// 9554-9565): enemies only by default (E), partners only (F) or both (B).
func TestTickTeams_HelperHitDefAffectTeam_PicksTheFightersHit(t *testing.T) {
	cases := []struct {
		affect                string
		hitsEnemy, hitsFriend bool
	}{
		{"E", true, false},
		{"B", true, true},
		{"F", false, true},
	}
	for _, tc := range cases {
		for _, target := range []string{"enemy", "teammate"} {
			t.Run("affectteam "+tc.affect+" on a "+target, func(t *testing.T) {
				prog := spawnerProgram(nil)
				def := prog.States[1000]
				def.MoveType = cns.MoveTypeAttack
				def.Controllers = append(def.Controllers, ctrlWith("HitDef", "1", map[string]string{"attr": "S, SA", "damage": "25", "affectteam": tc.affect}))
				prog.States[1000] = def
				slots := map[int]teamSlot{
					0: {prog, at(0, match.FacingRight)},
					1: {hurtProgram(), at(600, match.FacingLeft)},
					2: {hurtProgram(), at(-600, match.FacingRight)},
					3: {hurtProgram(), at(700, match.FacingLeft)},
				}
				slot, want := 1, tc.hitsEnemy
				if target == "teammate" {
					slot, want = 2, tc.hitsFriend
				}
				slots[slot] = teamSlot{hurtProgram(), at(34, slots[slot].fighter.Facing)}
				m := newTeamMatch(t, simul2v2, slots)
				for tick := 1; tick <= 4; tick++ {
					tickTeams(t, m, tick, noInput)
				}
				if hit := m.State.Fighters[slot].Health < 1000; hit != want {
					t.Errorf("%s health = %d, hit = %v, want %v", target, m.State.Fighters[slot].Health, hit, want)
				}
			})
		}
	}
}
