package engine

import (
	"strings"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

var tag2v2 = [2]match.Team{{Mode: match.TeamTag, Size: 2}, {Mode: match.TeamTag, Size: 2}}

// standbyMatch is friendlyFireMatch as a Tag match with the given slots on
// standby: attacker slot 0 facing right, partner 2 behind it, enemies 1 and 3
// ahead.
func standbyMatch(t *testing.T, attacker FighterProgram, standby ...int) *TeamMatch {
	t.Helper()
	m := newTeamMatch(t, tag2v2, map[int]teamSlot{
		0: {attacker, at(0, match.FacingRight)},
		1: {hurtProgram(), at(40, match.FacingLeft)},
		2: {hurtProgram(), at(-50, match.FacingRight)},
		3: {hurtProgram(), at(50, match.FacingLeft)},
	})
	for _, slot := range standby {
		m.State.SetStandby(slot, true)
	}
	return m
}

// A standby fighter is nobody's enemy, so it is not the P2 either
// (isEnemyOf, char.go:5516; enemyNear with the p2 list, char.go:15053).
func TestTickTeams_StandbyEnemy_IsNotTheP2(t *testing.T) {
	m := standbyMatch(t, bodyProgram(), 1)
	if got := p2Slot(&m.State, &m.Runtimes, 0); got != 3 {
		t.Errorf("P2 of slot 0 = slot %d, want 3: slot 1 is nearer but on standby", got)
	}
	tickTeams(t, m, 1, noInput)
	m.Link()
	if got, want := m.Runtimes[0].Context.P2.Position, m.State.Fighters[3].Position; got != want {
		t.Errorf("P2 position = %v, want slot 3's %v", got, want)
	}
}

// With every enemy on standby a fighter has no P2, and turns to the last one it had (enemyNear with the p2 list, v1.0.0,
// char.go:14286-14289; shouldFaceP2, 6534-6544).
func TestTickTeams_AllEnemiesOnStandby_LeaveNoP2AndTheLastOneIsKept(t *testing.T) {
	m := standbyMatch(t, bodyProgram(), 1)
	tickTeams(t, m, 1, noInput)
	m.State.SetStandby(3, true)
	res := tickTeams(t, m, 2, noInput)
	if got := p2Slot(&res.State, &m.Runtimes, 0); got != -1 {
		t.Errorf("P2 of slot 0 = slot %d, want -1: no enemy is off standby", got)
	}
	if last := m.Runtimes[0].lastP2; !last.known || last.slot != 3 {
		t.Errorf("last P2 of slot 0 = %+v, want slot 3, the one it had", last)
	}
}

func TestTickTeams_StandbyEnemy_IsNotCountedNorListedAsAnEnemy(t *testing.T) {
	m := standbyMatch(t, bodyProgram(), 1)
	tickTeams(t, m, 1, noInput)
	m.Link()
	ctx := m.Runtimes[0].Context
	for expr, want := range map[string]float64{"NumEnemy": 1, "enemy(0),PlayerNo": 4, "enemyNear(0),PlayerNo": 4, "NumPartner": 1} {
		v, err := evaluator.Evaluate(expr, ctx)
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		if v.Float() != want {
			t.Errorf("%s = %v, want %v (char.go:5428-5462, 6002-6012: standby is no enemy, partners count by team size)", expr, v.Float(), want)
		}
	}
}

func TestTickTeams_StandbyEnemy_CannotBeHitButAnEnemyBesideItCan(t *testing.T) {
	m := standbyMatch(t, timedHitProgram("Time = 0", nil), 1)
	tickTeams(t, m, 1, noInput)
	tickTeams(t, m, 2, noInput) // the damage of the hit is taken on the next tick (char.go:12612-12617)
	if got := healths(m); got != [4]int{1000, 1000, 1000, 970} {
		t.Errorf("health = %v, want only slot 3 hit (hitDetectionPlayer skips a standby getter, char.go:14146)", got)
	}
}

func TestTickTeams_StandbyAttacker_CannotHit(t *testing.T) {
	m := standbyMatch(t, timedHitProgram("Time = 0", nil), 0)
	tickTeams(t, m, 1, noInput)
	if got := healths(m); got != [4]int{1000, 1000, 1000, 1000} {
		t.Errorf("health = %v, want nobody hit (char.go:14124)", got)
	}
}

func TestTickTeams_StandbyEnemy_CannotBeHitByAProjectile(t *testing.T) {
	for _, standby := range []bool{false, true} {
		m := newTeamMatch(t, tag2v2, map[int]teamSlot{
			0: {casterProgram(nil), at(0, match.FacingRight)},
			1: {hurtProgram(), at(34, match.FacingLeft)},
			2: {hurtProgram(), at(-600, match.FacingRight)},
			3: {hurtProgram(), at(700, match.FacingLeft)},
		})
		m.State.SetStandby(1, standby)
		for tick := 1; tick <= 4; tick++ {
			tickTeams(t, m, tick, noInput)
		}
		hit := m.State.Fighters[1].Health < 1000
		if hit == standby {
			t.Errorf("standby %v: health %d, hit = %v, want hit only off standby (char.go:14380)", standby, m.State.Fighters[1].Health, hit)
		}
	}
}

func TestTickTeams_StandbyFighter_IsNotPushedAndPushesNobody(t *testing.T) {
	for _, standby := range []int{0, 1} {
		m := newTeamMatch(t, tag2v2, map[int]teamSlot{
			0: {bodyProgram(), at(0, match.FacingRight)},
			1: {bodyProgram(), at(20, match.FacingLeft)},
			2: {bodyProgram(), at(-400, match.FacingRight)},
			3: {bodyProgram(), at(450, match.FacingLeft)},
		})
		m.State.SetStandby(standby, true)
		res := tickTeams(t, m, 1, noInput)
		if x0, x1 := res.State.Fighters[0].Position.X, res.State.Fighters[1].Position.X; x0 != 0 || x1 != 20 {
			t.Errorf("standby slot %d: X = %v and %v, want 0 and 20 unpushed (char.go:14553, 14564)", standby, x0, x1)
		}
	}
}

func TestTickTeams_StandbyFighter_StillStepsReadsStandbyAndNoCtrl(t *testing.T) {
	read := hurtProgramWith(
		ctrlWith("VarSet", "1", map[string]string{"var(0)": "Ctrl"}),
		ctrlWith("VarSet", "1", map[string]string{"var(1)": "Standby"}),
	)
	m := standbyMatch(t, bodyProgram(), 2)
	m.Programs[2] = read
	rt, err := read.NewRuntime(m.State.Fighters[2])
	if err != nil {
		t.Fatal(err)
	}
	rt.Context.Ctrl = true
	m.Runtimes[2] = rt
	for tick := 1; tick <= 2; tick++ {
		tickTeams(t, m, tick, noInput)
	}
	ctx := m.Runtimes[2].Context
	if ctx.Time != 2 {
		t.Errorf("Time = %d, want 2: a standby fighter still steps (char.go:14066-14092)", ctx.Time)
	}
	if ctx.Vars[0] != 0 || ctx.Vars[1] != 1 {
		t.Errorf("ctrl, standby = %d, %d, want 0, 1 (char.go:5750-5753; bytecode.go:3936-3937)", ctx.Vars[0], ctx.Vars[1])
	}
}

func TestTickTeams_StandbyFighter_ContextMirrorsTheMatchStandby(t *testing.T) {
	m := standbyMatch(t, bodyProgram(), 2)
	tickTeams(t, m, 1, noInput)
	if !m.Runtimes[2].Context.Standby || m.Runtimes[0].Context.Standby {
		t.Errorf("Context.Standby of slots 2, 0 = %v, %v, want true, false", m.Runtimes[2].Context.Standby, m.Runtimes[0].Context.Standby)
	}
}

// tagSwitcher is a hurt-box fighter whose state 0 runs the controller of typ
// with params on its first tick, and which has the state 7000 (type A, no
// control) to be sent to.
func tagSwitcher(typ string, params map[string]string) FighterProgram {
	prog := hurtProgramWith(
		ctrlWith(typ, "Time = 0", params),
		ctrlWith("VarSet", "1", map[string]string{"var(0)": "TeamLeader"}),
		ctrlWith("VarSet", "1", map[string]string{"var(1)": "MemberNo"}),
	)
	return withState7000(prog)
}

// withState7000 gives prog the state 7000 (type A, no control).
func withState7000(prog FighterProgram) FighterProgram {
	prog.States[7000] = cns.StateDef{Number: 7000, Type: cns.StateTypeAir, Anim: 0}
	return prog
}

// tagMatch is a 2v2 Tag match: slots 0 and 2 (P1, P3) against 1 and 3, the
// given slot running prog and the others idle.
func tagMatch(t *testing.T, slot int, prog FighterProgram) *TeamMatch {
	t.Helper()
	slots := map[int]teamSlot{
		0: {withState7000(hurtProgramWith()), at(0, match.FacingRight)},
		1: {withState7000(hurtProgramWith()), at(300, match.FacingLeft)},
		2: {withState7000(hurtProgramWith()), at(-100, match.FacingRight)},
		3: {withState7000(hurtProgramWith()), at(400, match.FacingLeft)},
	}
	s := slots[slot]
	s.prog = prog
	slots[slot] = s
	return newTeamMatch(t, tag2v2, slots)
}

func TestTickTeams_TagOutOnSelf_PutsTheFighterOnStandby(t *testing.T) {
	m := tagMatch(t, 0, tagSwitcher("TagOut", nil))
	res := tickTeams(t, m, 1, noInput)
	if res.State.Standby != 0b1 {
		t.Errorf("Standby = %08b, want slot 0 only", res.State.Standby)
	}
	if !m.Runtimes[0].Context.Standby || m.Runtimes[2].Context.Standby {
		t.Errorf("Context.Standby of slots 0, 2 = %v, %v, want true, false", m.Runtimes[0].Context.Standby, m.Runtimes[2].Context.Standby)
	}
}

func TestTickTeams_TagInWithRedirectID_BringsThatFighterInAndSendsItToTheState(t *testing.T) {
	m := tagMatch(t, 0, tagSwitcher("TagIn", map[string]string{"stateno": "7000", "redirectid": "57"}))
	m.State.SetStandby(2, true)
	res := tickTeams(t, m, 1, noInput)
	if res.State.IsStandby(2) {
		t.Error("slot 2 is still on standby, want it brought in (bytecode.go:5334-5336)")
	}
	if got := res.State.Fighters[2].StateNo; got != 7000 {
		t.Errorf("slot 2 state = %d, want 7000 (bytecode.go:5289-5293 on the redirected fighter)", got)
	}
	if res.State.Fighters[0].StateNo != 0 {
		t.Errorf("slot 0 state = %d, want 0: the state is the redirected fighter's", res.State.Fighters[0].StateNo)
	}
	if m.Runtimes[2].Context.Ctrl {
		t.Error("slot 2 has control, want the entered state's ctrl 0")
	}
}

// The state a Tag controller sends a fighter that already ran this tick to is
// entered at that fighter's next tick: changeStateEx runs stateChange2 at once only when the
// fighter is at its own phase (c.minus == 0), else the entry is left pending
// (changeStateEx, char.go:6746, stateChange2, 6704-6725). Ikemen GO's trace shows the new state number with
// the old state type and animation on that tick.
func TestTickTeams_TagInState_IsEnteredOnTheTargetsNextTick(t *testing.T) {
	m := tagMatch(t, 2, tagSwitcher("TagIn", map[string]string{"partner": "0", "partnerstateno": "7000"}))
	m.State.SetStandby(0, true)
	tickTeams(t, m, 1, noInput)
	ctx := m.Runtimes[0].Context
	if ctx.StateNo != 7000 || ctx.StateType != 'S' {
		t.Errorf("tick of the controller: state %d type %q, want 7000 with the old type S", ctx.StateNo, ctx.StateType)
	}
	tickTeams(t, m, 2, noInput)
	if got := m.Runtimes[0].Context.StateType; got != 'A' {
		t.Errorf("next tick: state type %q, want A of state 7000", got)
	}
}

func TestTickTeams_TagOutPartner_PutsThePartnerOnStandbyInTheStateAsked(t *testing.T) {
	m := tagMatch(t, 0, tagSwitcher("TagOut", map[string]string{"partner": "0", "partnerstateno": "7000"}))
	res := tickTeams(t, m, 1, noInput)
	if res.State.Standby != 0b100 {
		t.Errorf("Standby = %08b, want only the partner (slot 2): partner given, so self does not default (bytecode.go:5961-5973)", res.State.Standby)
	}
	if got := res.State.Fighters[2].StateNo; got != 7000 {
		t.Errorf("partner state = %d, want 7000", got)
	}
}

func TestTickTeams_TagInPartnerCtrl_SetsThePartnersControl(t *testing.T) {
	m := tagMatch(t, 0, tagSwitcher("TagIn", map[string]string{"partner": "0", "partnerctrl": "1"}))
	m.State.SetStandby(2, true)
	m.Runtimes[2].Context.Ctrl = false
	tickTeams(t, m, 1, noInput)
	if !m.Runtimes[2].Context.Ctrl || m.State.IsStandby(2) {
		t.Errorf("partner ctrl %v, standby %v, want true, false (bytecode.go:5345-5350)", m.Runtimes[2].Context.Ctrl, m.State.IsStandby(2))
	}
}

func TestTickTeams_TagInMemberNo_SwapsPlacesAndTheMemberNoTriggerFollows(t *testing.T) {
	m := tagMatch(t, 0, tagSwitcher("TagIn", map[string]string{"memberno": "2"}))
	tickTeams(t, m, 1, noInput)
	tickTeams(t, m, 2, noInput)
	if m.State.MemberNo[0] != 1 || m.State.MemberNo[2] != 0 {
		t.Errorf("MemberNo of slots 0, 2 = %d, %d, want 1, 0", m.State.MemberNo[0], m.State.MemberNo[2])
	}
	if m.State.Leader[0] != 0 {
		t.Errorf("leader = member %d, want it unchanged by an order swap", m.State.Leader[0])
	}
	if got := m.Runtimes[0].Context.Vars[1]; got != 2 {
		t.Errorf("slot 0 MemberNo trigger = %d, want 2 (bytecode.go:3883-3884)", got)
	}
}

func TestTickTeams_TagInLeader_MovesTheLeaderAndTeamLeaderFollows(t *testing.T) {
	m := tagMatch(t, 2, tagSwitcher("TagIn", map[string]string{"leader": "3"}))
	tickTeams(t, m, 1, noInput)
	tickTeams(t, m, 2, noInput)
	if m.State.Leader[0] != 1 || m.State.MemberNo[2] != 0 || m.State.MemberNo[0] != 1 {
		t.Errorf("leader member %d, MemberNo of slots 0, 2 = %d, %d, want 1, 1, 0", m.State.Leader[0], m.State.MemberNo[0], m.State.MemberNo[2])
	}
	if got := m.Runtimes[2].Context.Vars[0]; got != 3 {
		t.Errorf("TeamLeader of slot 2 = %d, want 3 (sys.teamLeader, char.go:6423-6428)", got)
	}
}

func TestTickTeams_TagInLeaderOfTheOtherSide_IsIgnored(t *testing.T) {
	m := tagMatch(t, 0, tagSwitcher("TagIn", map[string]string{"leader": "2"}))
	res := tickTeams(t, m, 1, noInput)
	if m.State.Leader != [2]int{} || m.State.MemberNo[0] != 0 || m.State.MemberNo[1] != 0 {
		t.Errorf("leaders %v, MemberNo %v, want nothing changed (char.go:6525-6527)", m.State.Leader, m.State.MemberNo)
	}
	if len(res.Warnings[0]) != 0 {
		t.Errorf("warnings = %v, want none: Ikemen GO returns silently", res.Warnings[0])
	}
}

func TestTickTeams_TagInInvalidMemberNo_WarnsAsIkemenGoDoes(t *testing.T) {
	m := tagMatch(t, 0, tagSwitcher("TagIn", map[string]string{"memberno": "5"}))
	res := tickTeams(t, m, 1, noInput)
	if len(res.Warnings[0]) != 1 || !strings.Contains(res.Warnings[0][0], "invalid member number for order swap: 5") {
		t.Errorf("warnings = %v, want \"invalid member number for order swap: 5\" (char.go:6505-6508)", res.Warnings[0])
	}
	if m.State.MemberNo[0] != 0 || m.State.MemberNo[2] != 1 {
		t.Errorf("MemberNo = %d, %d, want 0, 1 unchanged", m.State.MemberNo[0], m.State.MemberNo[2])
	}
}

// A TagIn whose redirectid is a helper's id sends that helper into the state, its player staying in its own and in the fight.
func TestTick_TagInForAHelper_LeavesItsPlayerAlone(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000"}),
			ctrlWith("TagIn", "Time = 1", map[string]string{"stateno": "300", "redirectid": "helper(5), ID"}))
		attacker[1000] = standing(1000)
		attacker[300] = standing(300)
	})
	s.step()
	s.step()
	helper, player := s.runtimes[match.SideP1].Helpers[0].Context, s.ctx(match.SideP1)
	if helper.StateNo != 300 || player.StateNo != 200 || player.Standby {
		t.Errorf("helper in %d, player in %d (standby %v), want 300, 200, no standby", helper.StateNo, player.StateNo, player.Standby)
	}
}

// TagIn and TagOut act at once, parameter by parameter (tagIn.Run, v1.0.0, bytecode.go:5274-5355): a ChangeState that follows
// has the last word on the fighter named, and what a controller after reads of it is what the TagIn made it.
func TestTick_TagInForAnother_ActsAtOnce(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			namingTheEnemy("TagIn", map[string]string{"stateno": "1000", "ctrl": "0"}),
			recordVar("3", "enemynear, StateNo"),
			recordVar("4", "enemynear, Ctrl"),
			namingTheEnemy("ChangeState", map[string]string{"value": "2000"}))
		defender[0] = standing(0)
		defender[1000] = standing(1000)
		defender[2000] = standing(2000)
	})
	s.step()
	if got := s.ctx(match.SideP2).StateNo; got != 2000 {
		t.Errorf("the enemy is in state %d, want 2000: the ChangeState after the TagIn has the last word", got)
	}
	runner := s.ctx(match.SideP1)
	if runner.Vars[3] != 1000 || runner.Vars[4] != 0 {
		t.Errorf("read right after the TagIn: StateNo %v and Ctrl %v, want 1000 and 0", runner.Vars[3], runner.Vars[4])
	}
}

// A TagIn without ctrl changes the state of the fighter named as a ChangeState does (crun.changeState(sn, -1, -1, ""),
// bytecode.go:5288-5293): the control it has is left as it is until the state is entered.
func TestTick_TagInStateNoForAnother_LeavesItsControl(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			namingTheEnemy("TagIn", map[string]string{"stateno": "1000"}),
			recordVar("4", "enemynear, Ctrl"))
		defender[0] = standing(0)
		defender[1000] = standing(1000)
	})
	s.step()
	if got := s.ctx(match.SideP1).Vars[4]; got != 1 {
		t.Errorf("Ctrl of the enemy read after the TagIn = %v, want 1: it had control and no ctrl was given", got)
	}
}

// The partner is sent into partnerstateno the same way (bytecode.go:5339-5345): its control stays as it is without partnerctrl.
func TestTickTeams_TagInPartnerStateNo_LeavesThePartnersControl(t *testing.T) {
	m := tagMatch(t, 2, tagSwitcher("TagIn", map[string]string{"partner": "0", "partnerstateno": "7000"}))
	m.State.SetStandby(0, true)
	m.Runtimes[0].Context.Ctrl = true
	tickTeams(t, m, 1, noInput)
	if !m.Runtimes[0].Context.Ctrl || m.Runtimes[0].Context.StateNo != 7000 {
		t.Errorf("partner: control %v, state %d, want control kept and state 7000", m.Runtimes[0].Context.Ctrl, m.Runtimes[0].Context.StateNo)
	}
}
