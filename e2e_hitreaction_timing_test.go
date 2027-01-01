package engine

import (
	"github.com/openkakutou/character/air"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// Item 093, the timing of a hit's effects in Ikemen GO (char.go, commit
// 54d4148a). The hit lands in hit detection at the end of tick N (kfm's state
// 200 hits P2 on the first tick here); what it does to the defender happens
// as the defender acts in tick N+1:
//   - the damage and the power the hit gives are taken at the end of each
//     fighter's next action (12612-12617, 12720-12727), not at the hit;
//   - the get-hit state is only chosen at the hit (13131-13197) and entered,
//     its header and controllers run, at the start of the next tick
//     (stateChange2, 6704-6706);
//   - the defender's hit shake does not freeze it: its state runs and Time
//     advances (hitPause() is hitPauseTime only, 9510, set to 0 at the hit,
//     13141), the shake counting down in the same action (12644-12650);
//   - the hit time counts down from the tick the shake reaches 0 (12699), a
//     MUGEN attacker's hit lasting one tick more (11811-11813).
// newHitScenario's attacker hits for damage 23 with pausetime 8, 8 and
// ground.hittime 11; the defender runs a counter in var(1) in states 0 and
// 5000.

func TestHit_LifeIsTakenInTheDefendersNextAction(t *testing.T) {
	s := newHitScenario(t, nil)
	s.step()
	if got := s.ctx(match.SideP2).Health; got != 1000 {
		t.Errorf("tick 1 (the hit lands): defender life %d, want 1000", got)
	}
	s.step()
	if got := s.ctx(match.SideP2).Health; got != 977 {
		t.Errorf("tick 2 (the defender's next action): defender life %d, want 977", got)
	}
	if got := s.state.Fighter(match.SideP2).Health; got != 977 {
		t.Errorf("tick 2: match state life %d, want 977", got)
	}
}

// A KO is decided on the tick the life goes down: tick N+1, so that the
// round clock, which reads the decision at the start of the next tick as
// stepRoundState does (system.go:3385, 3554-3640), sees it on N+2.
func TestHit_KnockOutIsDecidedWhenTheLifeGoesDown(t *testing.T) {
	s := newHitScenario(t, nil)
	s.state.Fighters[match.SideP2].Health = 20
	s.runtimes[match.SideP2].Context.Health = 20
	res := s.step()
	if res.Round.Outcome != round.OutcomeNone {
		t.Errorf("tick 1 (the hit lands): outcome %v, want none", res.Round.Outcome)
	}
	res = s.step()
	if res.Round.Outcome != round.OutcomeKO || res.Round.Winner != match.SideP1 {
		t.Errorf("tick 2: outcome %v winner %v, want a KO won by P1", res.Round.Outcome, res.Round.Winner)
	}
	if got := s.ctx(match.SideP2).Health; got != 0 {
		t.Errorf("tick 2: defender life %d, want 0", got)
	}
}

// tradeScenario is newHitScenario with both fighters in state 200 landing a
// hit on the first tick: P1's pausetime is p1Pause, P2's p2Pause (attacker
// pause, defender shake).
func tradeScenario(t *testing.T, p1Pause, p2Pause string) *hitScenario {
	t.Helper()
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		for k, v := range parseStatesFiles(t, "common1_gethit.cns") {
			a[k] = v
		}
		setHitDefParam(a, "pausetime", p1Pause)
		def := a[200]
		def.Anim = 201 // has a hurtbox too, so the attacker can be hit back
		a[200] = def
		d[200] = def
		setHitDefParam(d, "pausetime", p2Pause)
		withoutPush(a)
		withoutPush(d)
	})
	s.state.Fighters[match.SideP2].StateNo = 200
	r2, err := s.programs[match.SideP2].NewRuntime(s.state.Fighter(match.SideP2))
	if err != nil {
		t.Fatal(err)
	}
	s.runtimes[match.SideP2] = r2
	return s
}

// In a trade each loses its life in its own next action.
func TestHit_TradeLosesLifeInEachFightersNextAction(t *testing.T) {
	s := tradeScenario(t, "3, 6", "7, 2")
	s.step()
	for side, name := range map[match.Side]string{match.SideP1: "P1", match.SideP2: "P2"} {
		if life := s.ctx(side).Health; life != 1000 {
			t.Errorf("%s life after the trade tick = %d, want 1000", name, life)
		}
	}
	s.step()
	for side, name := range map[match.Side]string{match.SideP1: "P1", match.SideP2: "P2"} {
		if life := s.ctx(side).Health; life != 977 {
			t.Errorf("%s life one tick after the trade = %d, want 977", name, life)
		}
	}
}

// Both knocked out by the trade: a double KO, decided on the tick the lives
// go down (system.go:3585-3591).
func TestHit_TradeThatKnocksBothOutIsADoubleKnockOutTheTickAfter(t *testing.T) {
	s := tradeScenario(t, "3, 6", "7, 2")
	for side := range s.state.Fighters {
		s.state.Fighters[side].Health = 20
		s.runtimes[side].Context.Health = 20
	}
	if res := s.step(); res.Round.Outcome != round.OutcomeNone {
		t.Errorf("tick 1: outcome %v, want none", res.Round.Outcome)
	}
	if res := s.step(); res.Round.Outcome != round.OutcomeDoubleKO {
		t.Errorf("tick 2: outcome %v, want a double KO", res.Round.Outcome)
	}
}

func TestHit_PowerIsGivenInTheNextAction(t *testing.T) {
	// 23 damage times default.attack.lifetopowermul 0.7 gives the attacker 16
	// (16.1), times default.gethit.lifetopowermul 0.6 gives the defender 13
	// (13.8), both in float32 and truncated (char.go:1013-1044).
	s := newHitScenario(t, nil)
	s.step()
	if a, d := s.ctx(match.SideP1).Power, s.ctx(match.SideP2).Power; a != 0 || d != 0 {
		t.Errorf("tick 1: power %d and %d, want 0 and 0 (taken in the next action)", a, d)
	}
	s.step()
	if a, d := s.ctx(match.SideP1).Power, s.ctx(match.SideP2).Power; a != 16 || d != 13 {
		t.Errorf("tick 2: power %d and %d, want 16 and 13", a, d)
	}
	if got := s.state.Fighter(match.SideP2).Power; got != 13 {
		t.Errorf("tick 2: match state power %d, want 13", got)
	}
}

// getpower and givepower replace the defaults (char.go:1013-1044 only fills
// what the HitDef leaves unset); the attacker's power is given although it is
// in its hit pause (char.go:12720-12727 runs in actionRun's tail).
func TestHit_GetPowerAndGivePowerOfTheHitDefReplaceTheDefaults(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "getpower", "30, 4")
		setHitDefParam(a, "givepower", "9")
	})
	s.step()
	s.step()
	if a, d := s.ctx(match.SideP1).Power, s.ctx(match.SideP2).Power; a != 30 || d != 9 {
		t.Errorf("power %d and %d, want 30 and 9", a, d)
	}
}

// A getpower or givepower with no usable first value leaves the default.
func TestHit_MalformedGetPowerAndGivePowerKeepTheDefaults(t *testing.T) {
	for _, bad := range []string{"abc", ", 4", ""} {
		s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
			setHitDefParam(a, "getpower", bad)
			setHitDefParam(a, "givepower", bad)
		})
		s.step()
		s.step()
		if a, d := s.ctx(match.SideP1).Power, s.ctx(match.SideP2).Power; a != 16 || d != 13 {
			t.Errorf("getpower and givepower %q: power %d and %d, want the defaults 16 and 13", bad, a, d)
		}
	}
}

// The hit's power is capped at the fighter's power max, and a negative one
// stops at 0 (powerAdd and setPower clamp to [0, powermax], char.go:9019-9039).
func TestHit_GivenPowerStaysBetweenZeroAndTheMax(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "getpower", "100")
		setHitDefParam(a, "givepower", "-50")
	})
	s.state.Fighters[match.SideP1].Power = 2950
	s.state.Fighters[match.SideP2].Power = 20
	s.step()
	s.step()
	if a, d := s.ctx(match.SideP1).Power, s.ctx(match.SideP2).Power; a != 3000 || d != 0 {
		t.Errorf("power %d and %d, want 3000 (the default max) and 0", a, d)
	}
}

// The hit time counts down from the tick the shake reaches 0: shake 8 ends at
// the end of tick 9, which takes one off the hit time. A MUGEN attacker's
// ground.hittime 11 lasts one tick more than an Ikemen GO one's.
func TestHit_HitTimeCountsFromTheLastShakeTickAndMugenHitsLastOneMore(t *testing.T) {
	cases := []struct {
		name   string
		ikemen bool
		start  int
	}{
		{"MUGEN attacker", false, 12},
		{"Ikemen GO attacker", true, 11},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := newHitScenario(t, nil)
			s.runtimes[match.SideP1].Context.IkemenChar = c.ikemen
			s.step()
			if got := s.ctx(match.SideP2).GetHit.HitTime; got != c.start {
				t.Fatalf("tick 1: HitTime %d, want %d", got, c.start)
			}
			for tick := 2; tick <= 8; tick++ {
				s.step()
			}
			if shake, hit := s.ctx(match.SideP2).GetHit.HitShakeTime, s.ctx(match.SideP2).GetHit.HitTime; shake != 1 || hit != c.start {
				t.Errorf("tick 8: shake %d HitTime %d, want 1 and %d", shake, hit, c.start)
			}
			s.step()
			if shake, hit := s.ctx(match.SideP2).GetHit.HitShakeTime, s.ctx(match.SideP2).GetHit.HitTime; shake != 0 || hit != c.start-1 {
				t.Errorf("tick 9: shake %d HitTime %d, want 0 and %d", shake, hit, c.start-1)
			}
			s.step()
			if got := s.ctx(match.SideP2).GetHit.HitTime; got != c.start-2 {
				t.Errorf("tick 10: HitTime %d, want %d", got, c.start-2)
			}
		})
	}
}

// p2stateno sends the defender into the attacker's state, entered on the next
// tick like the get-hit state (stateChange1 at the hit, char.go:11597-11607).
func TestHit_P2StateNoIsEnteredOnTheNextTick(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "p2stateno", "8000")
		a[8000] = cns.StateDef{Number: 8000, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeHit, Controllers: []cns.Controller{countVarSet("3")}}
	})
	s.step()
	d := s.ctx(match.SideP2)
	if d.StateNo != 8000 || !d.InOpponentStates || d.Ctrl || d.Vars[3] != 0 {
		t.Errorf("tick 1: state %d in the opponent's states %v ctrl %v var(3) %d, want 8000, true, no control and 0 (not run yet)", d.StateNo, d.InOpponentStates, d.Ctrl, d.Vars[3])
	}
	s.step()
	if got := s.ctx(match.SideP2).Vars[3]; got != 1 {
		t.Errorf("tick 2: var(3) = %d, want 1 (the attacker's state 8000 ran on the defender)", got)
	}
}

// A hit in a SuperPause or a Pause gives the fighter hit the move time of its
// shake: pauseMovetime = max(current, hitshaketime) (char.go:11948-11953), so
// it acts at once and the damage is taken in its next action, where a fighter
// without move time stays frozen. P1 has move time of its own so that it hits.
func TestHit_InAPauseTheDefenderMovesForItsShakeTime(t *testing.T) {
	cases := []struct {
		name  string
		pause func(s *hitScenario)
		moveT func(rt *FighterRuntime) int
	}{
		{"SuperPause", func(s *hitScenario) {
			s.state.SuperTime = 10
			s.runtimes[match.SideP1].SuperMoveTime = 10
		}, func(rt *FighterRuntime) int { return rt.SuperMoveTime }},
		{"Pause", func(s *hitScenario) {
			s.state.PauseTime = 10
			s.runtimes[match.SideP1].PauseMoveTime = 10
		}, func(rt *FighterRuntime) int { return rt.PauseMoveTime }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := newHitScenario(t, nil)
			c.pause(s)
			s.step()
			if got := s.ctx(match.SideP2).GetHit.HitShakeTime; got != 8 {
				t.Fatalf("tick 1: the hit did not land (shake %d, want 8)", got)
			}
			s.step()
			d := s.ctx(match.SideP2)
			if d.Health != 977 || d.Vars[1] != 1 || d.StateNo != 5000 {
				t.Errorf("tick 2: defender life %d var(1) %d state %d, want 977, 1 and 5000 (it acted: state 5000 ran once)", d.Health, d.Vars[1], d.StateNo)
			}
			if left := c.moveT(&s.runtimes[match.SideP2]); left != 7 {
				t.Errorf("tick 2: defender move time left %d, want 7 (the shake time 8 less this tick)", left)
			}
		})
	}
}

// A guard state keeps the guard only while its fighter acts (char.go:12895-
// 12897 runs when acttmp > 0): in a pause it is computed from the keys alone
// (char.go:12535-12543, outside the paused part), so a fighter in state 150
// holding nothing does not guard a hit landing in the pause.
func TestHit_FighterInAGuardStateDoesNotGuardInAPauseHoldingNothing(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		d[150] = cns.StateDef{Number: 150, Type: cns.StateTypeStanding}
		setHitDefParam(a, "guardflag", "MA")
	})
	s.state.SuperTime = 10
	s.runtimes[match.SideP1].SuperMoveTime = 10
	defender := &s.runtimes[match.SideP2].Context
	defender.StateNo, defender.Guarding = 150, true
	s.state.Fighters[match.SideP2].StateNo = 150
	s.step()
	d := s.ctx(match.SideP2)
	if d.GetHit.Guarded || d.StateNo != 5000 {
		t.Errorf("hit in the pause: guarded %v state %d, want a plain hit into 5000", d.GetHit.Guarded, d.StateNo)
	}
}

// A HitOverride with keepstate keeps the fighter as it is, but one that was hit before its own attack lands in the
// tick gets no pause from it (CSF_gethit, v1.0.0, char.go:11327, 13620-13637; the match drill-reversal-rules,
// tick 777: MoveContact goes on counting).
func TestHit_TradeAttackerHitFirstUnderAKeepStateHitOverrideHasNoHitPause(t *testing.T) {
	s := tradeScenario(t, "3, 6", "7, 2")
	keep := cns.Controller{Type: "HitOverride", Triggers: []string{"1"}, Parameters: map[string]string{"attr": "SCA, AA, AP, AT", "keepstate": "1", "time": "-1"}}
	def := s.programs[match.SideP1].States[200]
	def.Controllers = append([]cns.Controller{keep}, def.Controllers...)
	s.programs[match.SideP1].States[200] = def
	s.step()
	if got := s.runtimes[match.SideP1].HitPause; got != 0 {
		t.Errorf("P1 HitPause = %d, want 0 (it was hit first)", got)
	}
	if got := s.runtimes[match.SideP2].HitPause; got != 0 {
		t.Errorf("P2 HitPause = %d, want 0 (it was hit)", got)
	}
	p1 := s.ctx(match.SideP1)
	if p1.StateNo != 200 || p1.MoveType != 'A' {
		t.Errorf("P1 state %d movetype %c, want 200 and A (kept)", p1.StateNo, p1.MoveType)
	}
	s.step()
	if life := s.ctx(match.SideP1).Health; life != 1000 {
		t.Errorf("P1 life after its next action = %d, want 1000 (a kept state is no hit state, char.go:12612-12617)", life)
	}
}

// A HitOverride with neither stateno nor keepstate catches nothing of the hit:
// the get-hit change is made (char.go:13134 needs only no keepstate, 13205
// changes the state only for a stateno >= 0).
func TestHit_HitOverrideWithoutStateNoOrKeepStateIsAPlainHit(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		def := d[0]
		def.Controllers = append([]cns.Controller{{Type: "HitOverride", Triggers: []string{"1"}, Parameters: map[string]string{"attr": "SCA, AA", "time": "-1"}}}, def.Controllers...)
		d[0] = def
	})
	s.step()
	if no := s.ctx(match.SideP2).StateNo; no != 5000 {
		t.Errorf("tick 1: defender state %d, want 5000", no)
	}
	s.step()
	if life := s.ctx(match.SideP2).Health; life != 977 {
		t.Errorf("tick 2: defender life %d, want 977", life)
	}
}

// Two guarded hits of one tick that together reach the defender's life put it
// into the get-hit state, not the guard state: Ikemen GO enters 150, 152 or
// 154 only while ghv.damage < life (char.go:13163-13164). With guard.kill 0
// the damage stops at life - 1, and noguardko (char.go:11494-11498) keeps the
// guard. P1 and its partner hit the defender (life 20) for 15 and 10.
func TestHit_TwoGuardedHitsThatTogetherKillLeaveTheGuardState(t *testing.T) {
	cases := []struct {
		name      string
		extra     map[string]string
		noGuardKO bool
		wantState int
		wantTaken int
		wantLife  int
	}{
		{"guard.kill 1 kills", nil, false, 5000, 25, 0},
		{"guard.kill 0 leaves 1 life in the guard state", map[string]string{"guard.kill": "0"}, false, 150, 19, 1},
		{"noguardko keeps the guard", nil, true, 150, 25, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hit := func(guardDamage string) FighterProgram {
				params := map[string]string{"damage": "30," + guardDamage, "attr": "S, NA", "guardflag": "MA", "hitonce": "1"}
				for k, v := range c.extra {
					params[k] = v
				}
				return timedHitProgram("1", params)
			}
			defenderStates := hurtProgram().States
			for _, no := range []int{150, 5000} {
				defenderStates[no] = cns.StateDef{Number: no, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeHit}
			}
			if c.noGuardKO {
				// Holding back it walks first (state 20), so both states assert it.
				assert := ctrlWith("AssertSpecial", "1", map[string]string{"flag": "noguardko"})
				defenderStates[0] = standing(0, assert)
				defenderStates[20] = standing(20, assert)
			}
			defender := hurtProgram()
			defender.States = defenderStates
			m := newTeamMatch(t, simul2v2, map[int]teamSlot{
				0: {hit("15"), at(0, match.FacingRight)},
				1: {defender, match.FighterState{Position: match.Position{X: 40}, Facing: match.FacingLeft, Health: 20}},
				2: {hit("10"), at(-10, match.FacingRight)},
				3: {hurtProgram(), at(500, match.FacingLeft)},
			})
			back := &[match.MaxPlayers]input.TickInput{1: {Right: true}}
			tickTeams(t, m, 1, back)
			d := m.Runtimes[1].Context
			if !d.GetHit.Guarded || d.PendingHitDamage != c.wantTaken {
				t.Fatalf("tick 1: guarded %v, damage to take %d, want both hits guarded and %d", d.GetHit.Guarded, d.PendingHitDamage, c.wantTaken)
			}
			if d.StateNo != c.wantState {
				t.Errorf("tick 1: defender state %d, want %d", d.StateNo, c.wantState)
			}
			tickTeams(t, m, 2, back)
			if life := m.State.Fighters[1].Health; life != c.wantLife {
				t.Errorf("tick 2: defender life %d, want %d", life, c.wantLife)
			}
		})
	}
}

// p2stateno sends the defender into the state of the striker's own program,
// whoever the defender's nearest enemy is (ss.sb.playerNo, char.go:11597-
// 11607): the partner standing nearer, with a state 8000 of its own, does not
// lend it.
func TestHit_P2StateNoRunsTheStrikersStateNotTheNearestEnemys(t *testing.T) {
	sets := func(v string) cns.StateDef {
		return cns.StateDef{Number: 8000, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeHit, Controllers: []cns.Controller{ctrlWith("VarSet", "1", map[string]string{"var(3)": v})}}
	}
	striker := timedHitProgram("1", map[string]string{"p2stateno": "8000"})
	striker.States[8000] = sets("1")
	nearer := bodyProgram()
	nearer.States[8000] = sets("2")
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {nearer, at(20, match.FacingRight)},
		1: {hurtProgram(), at(40, match.FacingLeft)},
		2: {striker, at(-10, match.FacingRight)},
		3: {hurtProgram(), at(500, match.FacingLeft)},
	})
	tickTeams(t, m, 1, noInput)
	tickTeams(t, m, 2, noInput)
	if got := m.Runtimes[1].Context.Vars[3]; got != 1 {
		t.Errorf("var(3) of the defender = %d, want 1 (the striker's state 8000, not the partner's 2)", got)
	}
}

// The hit time is chosen in one place (char.go:11801-11813): ground.hittime
// on the ground, air.hittime in the air or when the ground hit lifts, never
// negative, and one more only for a MUGEN attacker's positive one.
func TestGetHitTime_PicksAirOrGroundNeverNegativeAndOneMoreForMugen(t *testing.T) {
	params := combat.HitDefParams{GroundHitTime: 11, AirHitTime: 15}
	cases := []struct {
		name   string
		params combat.HitDefParams
		stance byte
		yvel   float64
		mugen  bool
		want   int
	}{
		{"ground hit", params, 'S', 0, false, 11},
		{"ground hit lifting the fighter", params, 'S', -0.001, false, 15},
		{"fighter in the air", params, 'A', 0, false, 15},
		{"MUGEN attacker lasts one more", params, 'S', 0, true, 12},
		{"zero stays zero for a MUGEN attacker", combat.HitDefParams{}, 'S', 0, true, 0},
		{"negative becomes zero", combat.HitDefParams{GroundHitTime: -1}, 'S', 0, true, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := getHitTime(c.params, c.stance, c.yvel, c.mugen); got != c.want {
				t.Errorf("getHitTime = %d, want %d", got, c.want)
			}
		})
	}
}

// The move time a hit gives in a pause is cancelled once no pause runs, for a
// fighter in move type H (char.go:12945-12948): a second SuperPause then
// freezes it at once. P1 hits on the last tick of a SuperPause; P2 acts the
// tick after, with none running; a SuperPause started then holds P2, whose
// state 5000 counter in var(1) does not advance.
func TestHit_PauseMoveTimeGivenByAHitEndsWithThePause(t *testing.T) {
	s := newHitScenario(t, nil)
	s.state.SuperTime = 1
	s.runtimes[match.SideP1].SuperMoveTime = 1
	s.step()
	if got := s.runtimes[match.SideP2].SuperMoveTime; got != 8 {
		t.Fatalf("tick 1: defender super move time %d, want 8 (the shake time)", got)
	}
	s.step()
	if got := s.runtimes[match.SideP2].SuperMoveTime; got != 0 {
		t.Errorf("tick 2 (no pause runs): defender super move time %d, want 0", got)
	}
	counter := s.ctx(match.SideP2).Vars[1]
	s.state.SuperTime = 10
	s.step()
	if got := s.ctx(match.SideP2).Vars[1]; got != counter {
		t.Errorf("tick 3 (second SuperPause): var(1) went %d to %d, want the defender frozen", counter, got)
	}
}

// guardedOverrideScenario is the hit scenario with the defender guarding in
// state 150 (holding back) a hit of guardflag MA, with a HitOverride slot set
// as override (the attr written attr, for ever) and a state 777 to go to.
func guardedOverrideScenario(t *testing.T, attr string, override evaluator.HitOverride) *hitScenario {
	t.Helper()
	return guardedOverrideScenarioWith(t, attr, override, nil)
}

// guardedOverrideScenarioWith is that scenario with more of the attacker's HitDef
// set by hitDef.
func guardedOverrideScenarioWith(t *testing.T, attr string, override evaluator.HitOverride, hitDef map[string]string) *hitScenario {
	t.Helper()
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		for key, value := range hitDef {
			setHitDefParam(a, key, value)
		}
		setHitDefParam(a, "guardflag", "MA")
		d[150] = cns.StateDef{Number: 150, Type: cns.StateTypeStanding}
		d[777] = cns.StateDef{Number: 777, Type: cns.StateTypeStanding}
	})
	parsed, err := evaluator.ParseAttr(attr, false)
	if err != nil {
		t.Fatal(err)
	}
	override.Attr, override.Time = parsed, -1
	defender := &s.runtimes[match.SideP2].Context
	defender.StateNo, defender.Ctrl = 150, false
	defender.HitOverrides[0] = override
	s.state.Fighters[match.SideP2].StateNo = 150
	s.in[match.SideP2] = input.TickInput{Right: true}
	return s
}

// The HitOverride is matched whatever the guard decision (char.go:11526-
// 11568), and a match without forceguard makes the guard a plain hit
// (11582-11589: hitResult 2 becomes 1): the hit's damage and power, the hit
// counted, the get-hit variables of a hit. Its stateno then replaces the
// get-hit change (13205-13212). Power: 23 damage gives the attacker 16 and the
// defender 13 on a hit, half of it (8 and 6) on a guard (char.go:1013-1044).
func TestHit_GuardedHitCaughtByAHitOverrideWithoutForceGuardIsAHit(t *testing.T) {
	s := guardedOverrideScenario(t, "SCA, AA", evaluator.HitOverride{StateNo: 777})
	s.step()
	s.step()
	d, a := s.ctx(match.SideP2), s.ctx(match.SideP1)
	if d.GetHit.Guarded || d.StateNo != 777 {
		t.Errorf("defender guarded %v state %d, want a hit sent to state 777", d.GetHit.Guarded, d.StateNo)
	}
	if a.Power != 16 || d.Power != 13 {
		t.Errorf("power %d and %d, want the power of a hit, 16 and 13", a.Power, d.Power)
	}
	if a.HitCount != 1 || a.ContactGuarded {
		t.Errorf("attacker hit count %d guarded %v, want 1 hit and not guarded", a.HitCount, a.ContactGuarded)
	}
}

// With forceguard the guard stays (11582-11589); keepstate then makes no
// get-hit change (13134): the fighter stays in its state, not in move type H,
// takes no life (12612-12617), and has the get-hit variables of a guard
// and the power of a guard.
func TestHit_ForcedGuardCaughtByAKeepStateHitOverrideChangesNoState(t *testing.T) {
	s := guardedOverrideScenario(t, "SCA, AA", evaluator.HitOverride{StateNo: -1, KeepState: true, ForceGuard: true})
	s.step()
	d := s.ctx(match.SideP2)
	if !d.GetHit.Guarded || d.StateNo != 150 || d.MoveType == 'H' || d.StateEntryPending {
		t.Errorf("tick 1: defender guarded %v state %d movetype %c entry pending %v, want a guard with no get-hit change (state 150, not H)", d.GetHit.Guarded, d.StateNo, d.MoveType, d.StateEntryPending)
	}
	s.step()
	a, d := s.ctx(match.SideP1), s.ctx(match.SideP2)
	if d.Health != 1000 {
		t.Errorf("tick 2: defender life %d, want 1000 (not in a hit state)", d.Health)
	}
	if a.Power != 8 || d.Power != 6 {
		t.Errorf("tick 2: power %d and %d, want the power of a guard, 8 and 6", a.Power, d.Power)
	}
}

// With forceguard and a stateno the state replaces the guard state 150
// (13205-13212), the guard variables kept.
func TestHit_ForcedGuardCaughtByAHitOverrideStateNoReplacesTheGuardState(t *testing.T) {
	s := guardedOverrideScenario(t, "SCA, AA", evaluator.HitOverride{StateNo: 777, ForceGuard: true})
	s.step()
	d := s.ctx(match.SideP2)
	if !d.GetHit.Guarded || d.StateNo != 777 {
		t.Errorf("defender guarded %v state %d, want a guard sent to state 777", d.GetHit.Guarded, d.StateNo)
	}
}

// A HitOverride of another attack class catches nothing: the hit stays a
// guard into 150 (here 150 to 150, the guard state again).
func TestHit_GuardedHitNotCaughtByAHitOverrideStaysAGuard(t *testing.T) {
	s := guardedOverrideScenario(t, "SCA, AP", evaluator.HitOverride{StateNo: 777})
	s.step()
	d := s.ctx(match.SideP2)
	if !d.GetHit.Guarded || d.StateNo != 150 {
		t.Errorf("defender guarded %v state %d, want a guard in state 150", d.GetHit.Guarded, d.StateNo)
	}
}

// A fighter in a custom state (the opponent's state it was sent to) that an
// ordinary hit lands on, or guards, goes back to its own states: the get-hit
// change is changeStateEx(5000, c.playerNo) and the guard one selfState
// (char.go:13143-13197, 6880), the state of its own character, not of the
// custom state's owner. P1's program has a decoy state (5000 or 150) setting
// var(2); P2's own one counts in var(1); P2 starts in P1's state 8000 with
// the owner's animation.
func TestHit_FighterInACustomStateGoesBackToItsOwnStatesWhenHit(t *testing.T) {
	cases := []struct {
		name  string
		state int
		guard bool
	}{
		{"hit into 5000", 5000, false},
		{"guard into 150", 150, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
				setHitDefParam(a, "guardflag", "MA")
				a[8000] = cns.StateDef{Number: 8000, Type: cns.StateTypeStanding}
				a[c.state] = cns.StateDef{Number: c.state, Type: cns.StateTypeStanding, Controllers: []cns.Controller{ctrlWith("VarSet", "1", map[string]string{"var(2)": "99"})}}
				// Its anim is the fighter's own: the header is what moves the animation back (char.go:5490).
				d[c.state] = withCounter(cns.StateDef{Number: c.state, Type: cns.StateTypeStanding, Anim: c.state}, "1")
			})
			defender := &s.runtimes[match.SideP2].Context
			defender.StateNo, defender.Ctrl = 8000, false
			defender.InOpponentStates, defender.StateOwner, defender.AnimSource = true, int(match.SideP1), evaluator.AnimSource{Anim: int(match.SideP1) + 1}
			own := map[int]air.Animation{c.state: {Frames: []air.Frame{{Time: -1}}}}
			for n, anim := range defender.Anims {
				own[n] = anim
			}
			defender.Anims = own
			s.state.Fighters[match.SideP2].StateNo = 8000
			if c.guard {
				// Holding back in the owner's guard state 151, empty, it guards
				// (char.go:12895-12897); the decoy is its state 150.
				s.programs[match.SideP1].States[151] = cns.StateDef{Number: 151, Type: cns.StateTypeStanding}
				defender.StateNo = 151
				s.state.Fighters[match.SideP2].StateNo = 151
				s.in[match.SideP2] = input.TickInput{Right: true}
			}
			s.step()
			s.step()
			d := s.ctx(match.SideP2)
			if d.GetHit.Guarded != c.guard {
				t.Fatalf("guarded %v, want %v", d.GetHit.Guarded, c.guard)
			}
			if d.StateNo != c.state || d.InOpponentStates || !d.AnimIsOwn() {
				t.Errorf("state %d in custom state %v animation of the owner %v, want state %d, back in its own states", d.StateNo, d.InOpponentStates, !d.AnimIsOwn(), c.state)
			}
			if d.Vars[1] != 1 || d.Vars[2] != 0 {
				t.Errorf("var(1) %d var(2) %d, want 1 and 0 (its own state ran, not the owner's)", d.Vars[1], d.Vars[2])
			}
		})
	}
}

// The same for a projectile's hit (the get-hit change is the one of any hit).
func TestHit_FighterInACustomStateGoesBackToItsOwnStatesWhenAProjectileHitsIt(t *testing.T) {
	caster := casterProgram(nil)
	caster.States[8000] = cns.StateDef{Number: 8000, Type: cns.StateTypeStanding}
	caster.States[5000] = cns.StateDef{Number: 5000, Type: cns.StateTypeStanding, Controllers: []cns.Controller{ctrlWith("VarSet", "1", map[string]string{"var(2)": "99"})}}
	state, progs, rts := projMatch(t, caster, 40)
	progs[match.SideP2].States[5000] = withCounter(cns.StateDef{Number: 5000, Type: cns.StateTypeStanding}, "1")
	rts[match.SideP2].Context.StateNo, rts[match.SideP2].Context.Ctrl = 8000, false
	rts[match.SideP2].Context.InOpponentStates, rts[match.SideP2].Context.StateOwner = true, int(match.SideP1)
	state.Fighters[match.SideP2].StateNo = 8000
	var last TickResult
	for tick := 1; tick <= 12; tick++ {
		res, err := Tick(*state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		*state, rts, last = res.State, res.Fighters, res
		if rts[match.SideP2].Context.GetHit.Active {
			break
		}
	}
	if !last.Fighters[match.SideP2].Context.GetHit.Active {
		t.Fatal("the projectile did not hit")
	}
	res, err := Tick(*state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 13, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	d := res.Fighters[match.SideP2].Context
	if d.StateNo != 5000 || d.InOpponentStates {
		t.Errorf("state %d in custom state %v, want 5000 in its own states", d.StateNo, d.InOpponentStates)
	}
	if d.Vars[1] != 1 || d.Vars[2] != 0 {
		t.Errorf("var(1) %d var(2) %d, want 1 and 0 (its own state ran, not the owner's)", d.Vars[1], d.Vars[2])
	}
}

// A HitOverride of time 1 written by the defender's controller catches the hit
// of the tick it is written in: Ikemen GO counts the slots down at the start of
// the fighter's next action (actionPrepare, char.go:12375-12381), after the
// tick's hit detection, where the engine counted them down at the end of the
// fighter's own turn, before it. Blanka's HitOverride (Time = 1, in her State
// -2) caught Kung Fu Man's kick at tick 791 of the random inputs.
func TestHit_HitOverrideOfTimeOneWrittenThisTickCatchesTheHitOfThisTick(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		d[777] = cns.StateDef{Number: 777, Type: cns.StateTypeStanding}
		def := d[0]
		def.Controllers = append([]cns.Controller{{Type: "HitOverride", Triggers: []string{"1"}, Parameters: map[string]string{"attr": "SCA, AA", "stateno": "777", "time": "1"}}}, def.Controllers...)
		d[0] = def
	})
	s.step()
	if no := s.ctx(match.SideP2).StateNo; no != 777 {
		t.Errorf("defender state %d after the hit, want 777 (the HitOverride written this tick)", no)
	}
}

// A slot left by an earlier tick with a time of 1 is counted down to 0 and
// cleared when the fighter acts, before the hit detection (char.go:12375-12381):
// it catches nothing, where one of time 2 still does.
func TestHit_HitOverrideLeftByAnEarlierTickCatchesOnlyIfItHasTimeLeft(t *testing.T) {
	for _, tc := range []struct {
		time   int
		wantNo int
	}{{1, 5000}, {2, 777}} {
		s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
			d[777] = cns.StateDef{Number: 777, Type: cns.StateTypeStanding}
		})
		parsed, err := evaluator.ParseAttr("SCA, AA", false)
		if err != nil {
			t.Fatal(err)
		}
		s.runtimes[match.SideP2].Context.HitOverrides[0] = evaluator.HitOverride{Attr: parsed, StateNo: 777, Time: tc.time}
		s.step()
		if no := s.ctx(match.SideP2).StateNo; no != tc.wantNo {
			t.Errorf("slot of time %d: defender state %d, want %d", tc.time, no, tc.wantNo)
		}
	}
}

// The state a HitOverride sends the fighter to is changed at the hit
// (stateChange1, char.go:13208-13211) and entered, its header run and its
// animation started, when the fighter next acts (stateChange2): at the tick of
// the hit it holds the number and still shows the animation it had (Blanka's
// state 4000 at tick 791 of the random inputs, animation 20 until the next).
func TestHit_HitOverrideStateIsEnteredAtTheFightersNextAction(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		d[777] = cns.StateDef{Number: 777, Type: cns.StateTypeStanding}
	})
	parsed, err := evaluator.ParseAttr("SCA, AA", false)
	if err != nil {
		t.Fatal(err)
	}
	s.runtimes[match.SideP2].Context.HitOverrides[0] = evaluator.HitOverride{Attr: parsed, StateNo: 777, Time: -1}
	before := s.ctx(match.SideP2).Anim
	s.step()
	d := s.ctx(match.SideP2)
	if d.StateNo != 777 || d.Anim != before || !d.StateEntryPending {
		t.Errorf("after the hit: state %d anim %d (was %d) entry pending %v, want 777, the same anim, entry pending", d.StateNo, d.Anim, before, d.StateEntryPending)
	}
}

// The get-hit change is made before the HitOverride's (char.go:13134-13197 then
// 13205-13211): the state the override sends the fighter to reads the get-hit
// state, 5000 for a standing fighter, as its previous state. Demitri's state
// 4120 (LifeAdd of ifelse(prevstateno = 5020, ...)) gave 10 life where Ikemen
// GO gave 2 at tick 1000 of the random inputs.
func TestHit_HitOverrideStateReadsTheGetHitStateAsItsPreviousState(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		d[777] = cns.StateDef{Number: 777, Type: cns.StateTypeStanding}
	})
	parsed, err := evaluator.ParseAttr("SCA, AA", false)
	if err != nil {
		t.Fatal(err)
	}
	s.runtimes[match.SideP2].Context.HitOverrides[0] = evaluator.HitOverride{Attr: parsed, StateNo: 777, Time: -1}
	s.step()
	d := s.ctx(match.SideP2)
	if d.StateNo != 777 || d.PrevStateNo != 5000 {
		t.Errorf("state %d previous %d, want 777 coming from 5000", d.StateNo, d.PrevStateNo)
	}
}

// A hit with forcestand (by default when ground.velocity has a y component)
// makes a crouching defender a standing one before the get-hit change, so it
// enters 5000 where it would enter 5010 (char.go:13180-13184, 972): the hit of
// Sasuke on Kung Fu Man in state 11 at tick 818 of the random inputs.
func TestHit_ForceStandSendsACrouchingDefenderToTheStandingGetHitState(t *testing.T) {
	for _, tc := range []struct {
		name   string
		param  string
		wantNo int
	}{{"by a y velocity", "", 5000}, {"written 0", "0", 5010}} {
		s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
			setHitDefParam(a, "ground.velocity", "-2, -3")
			if tc.param != "" {
				setHitDefParam(a, "forcestand", tc.param)
			}
			d[5010] = cns.StateDef{Number: 5010, Type: cns.StateTypeCrouching}
		})
		defender := &s.runtimes[match.SideP2].Context
		defender.StateType = 'C'
		s.step()
		if no := s.ctx(match.SideP2).StateNo; no != tc.wantNo {
			t.Errorf("%s: defender state %d, want %d", tc.name, no, tc.wantNo)
		}
	}
}

// scenarioWithOverride is newHitScenario whose defender holds a HitOverride
// slot (attr, stateno, keepstate) for ever, with the states tweak adds.
func scenarioWithOverride(t *testing.T, attr string, override evaluator.HitOverride, tweak func(a, d map[int]cns.StateDef)) *hitScenario {
	t.Helper()
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		d[777] = cns.StateDef{Number: 777, Type: cns.StateTypeStanding}
		if tweak != nil {
			tweak(a, d)
		}
	})
	parsed, err := evaluator.ParseAttr(attr, false)
	if err != nil {
		t.Fatal(err)
	}
	override.Attr, override.Time = parsed, -1
	s.runtimes[match.SideP2].Context.HitOverrides[0] = override
	return s
}

// forcestand and forcecrouch act only on the way to 5000, 5010 or 5020
// (char.go:13134, 13180-13184): not on a fighter whose HitOverride keeps its state.
func TestHit_ForceStandLeavesAFighterWhoseHitOverrideKeepsItsState(t *testing.T) {
	s := scenarioWithOverride(t, "SCA, AA", evaluator.HitOverride{StateNo: -1, KeepState: true}, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "ground.velocity", "-2, -3")
	})
	s.runtimes[match.SideP2].Context.StateType = 'C'
	s.step()
	if got := s.ctx(match.SideP2).StateType; got != 'C' {
		t.Errorf("state type %c, want C kept", got)
	}
}

// The S, C and A of a HitOverride are compared with the attacker's state type
// (char.go:11545-11549), here S against a crouching defender.
func TestHit_HitOverrideStateTypeIsTheAttackersNotTheDefenders(t *testing.T) {
	s := scenarioWithOverride(t, "S, AA", evaluator.HitOverride{StateNo: 777}, nil)
	s.runtimes[match.SideP2].Context.StateType = 'C'
	s.step()
	if no := s.ctx(match.SideP2).StateNo; no != 777 {
		t.Errorf("defender state %d, want 777 (override S matches the standing attacker)", no)
	}
	s = scenarioWithOverride(t, "C, AA", evaluator.HitOverride{StateNo: 777}, nil)
	s.step()
	if no := s.ctx(match.SideP2).StateNo; no != 5000 {
		t.Errorf("defender state %d, want 5000 (override C does not match the standing attacker)", no)
	}
}

// A hit that a HitOverride catches with keepstate takes no life, so no damage is received (v1.0.0,
// char.go:12056-12061: hoverIdx is the override's).
func TestHit_AHitThatAnOverrideKeepsIsNoReceivedDamage(t *testing.T) {
	s := scenarioWithOverride(t, "SCA, AA", evaluator.HitOverride{StateNo: -1, KeepState: true}, nil)
	s.step()
	s.step()
	if d := s.ctx(match.SideP2); d.ReceivedDamage != 0 || d.Health != 1000 {
		t.Errorf("ReceivedDamage %d life %d, want 0 and 1000", d.ReceivedDamage, d.Health)
	}
}

// A crouching fighter the hit knocks out goes to 5000 unless noko (char.go:13188-13195).
func TestHit_CrouchingFighterKnockedOutEntersTheStandingGetHitState(t *testing.T) {
	for _, tc := range []struct {
		noko   bool
		wantNo int
	}{{false, 5000}, {true, 5010}} {
		s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
			if tc.noko {
				d[0] = standing(0, ctrlWith("AssertSpecial", "1", map[string]string{"flag": "noko"}))
			}
		})
		d := &s.runtimes[match.SideP2].Context
		d.StateType, d.Health = 'C', 10
		s.in[match.SideP2] = input.TickInput{Down: true}
		s.state.Fighters[match.SideP2].Health = 10
		s.step()
		if no := s.ctx(match.SideP2).StateNo; no != tc.wantNo {
			t.Errorf("noko %v: state %d, want %d", tc.noko, no, tc.wantNo)
		}
	}
}

// A state the character lacks is entered empty (stateChange1, char.go:6639-6647).
func TestHit_HitOverrideToAStateTheCharacterLacksStillChangesTheState(t *testing.T) {
	s := scenarioWithOverride(t, "SCA, AA", evaluator.HitOverride{StateNo: 778}, nil)
	s.step()
	if no := s.ctx(match.SideP2).StateNo; no != 778 {
		t.Errorf("state %d, want 778", no)
	}
}

// A hit into a custom state reads the get-hit state of its stance as the
// previous state (char.go:13147-13162).
func TestHit_P2StateNoHitReadsTheGetHitStateAsPreviousState(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "p2stateno", "200")
	})
	s.step()
	d := s.ctx(match.SideP2)
	if d.StateNo != 200 || d.PrevStateNo != 5000 {
		t.Errorf("state %d previous %d, want 200 from 5000", d.StateNo, d.PrevStateNo)
	}
}

// The combo count of the attacker's side is counted at the hit and read the
// tick after (addComboHits, char.go:12084; fightscreen.go:6185-6190).
func TestHit_ComboCountIsReadTheTickAfterTheHit(t *testing.T) {
	s := newHitScenario(t, nil)
	s.step()
	if got := s.ctx(match.SideP1).ComboCount; got != 1 {
		t.Errorf("ComboCount %d, want 1 right after the hit", got)
	}
}

// The counter hit reads the defender's move type as the hit finds it, once both have acted
// (counterHit = getter.ss.moveType == MT_A, v1.0.0, char.go:11444-11446): an attack begun in this tick is
// countered, one ended in it is not.
func TestHit_CounterHitReadsTheDefendersMoveTypeOnceItHasActed(t *testing.T) {
	for _, c := range []struct {
		name          string
		began         byte
		enters        cns.MoveType
		p2stateno     string
		wantCountered bool
	}{
		{"an attack begun in this tick", 'I', cns.MoveTypeAttack, "", true},
		{"an attack ended in this tick", 'A', cns.MoveTypeIdle, "", false},
		// changeMoveType(MT_H) comes before the counter hit (char.go:10979).
		{"an attack a throw ends", 'I', cns.MoveTypeAttack, "200", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := countered(t, c.began, c.enters, c.p2stateno); got != c.wantCountered {
				t.Errorf("CounterHit %v, want %v", got, c.wantCountered)
			}
		})
	}
}

// countered is CounterHit of the fighter whose hit, with that p2stateno when given, lands on one that
// began the tick with that move type and enters a state of the other in its turn.
func countered(t *testing.T, began byte, enters cns.MoveType, p2stateno string) bool {
	t.Helper()
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		if p2stateno != "" {
			setHitDefParam(a, "p2stateno", p2stateno)
		}
		d[778] = cns.StateDef{Number: 778, Type: cns.StateTypeStanding, MoveType: enters}
		def := d[0]
		def.Controllers = append([]cns.Controller{{Type: "ChangeState", Triggers: []string{"1"}, Parameters: map[string]string{"value": "778"}}}, def.Controllers...)
		d[0] = def
	})
	s.runtimes[match.SideP2].Context.MoveType = began
	s.step()
	return s.ctx(match.SideP1).CounterHit
}

// The HitBy timers count down only outside the hit pause, as the HitOverride
// ones do (char.go:12349-12372).
func TestHit_HitByTimerHoldsThroughTheHitPause(t *testing.T) {
	s := newHitScenario(t, nil)
	s.runtimes[match.SideP2].HitPause = 3
	s.runtimes[match.SideP2].Context.HitBy[0] = evaluator.HitBySlot{Attr: 1, Time: 5}
	s.step()
	if got := s.ctx(match.SideP2).HitBy[0].Time; got != 5 {
		t.Errorf("HitBy time %d, want 5 held", got)
	}
}

// A later hit of the tick that no slot catches still goes to the slot an
// earlier one was caught by: hoverIdx stays until the update (char.go:11566,
// 12985), the get-hit change comes first and the override's state over it.
func TestHit_LaterUncaughtHitOfTheTickKeepsTheEarlierOverride(t *testing.T) {
	s := scenarioWithOverride(t, "SCA, NA", evaluator.HitOverride{StateNo: 777}, nil)
	s.step()
	if no := s.ctx(match.SideP2).StateNo; no != 777 {
		t.Fatalf("first hit: state %d, want 777", no)
	}
	attr, err := evaluator.ParseAttr("S, NT", true)
	if err != nil {
		t.Fatal(err)
	}
	second := combat.HitDefParams{Attr: attr}
	team := teamStateOf(s.state)
	var programs [match.MaxPlayers]FighterProgram
	var runtimes [match.MaxPlayers]FighterRuntime
	copy(programs[:], s.programs[:])
	copy(runtimes[:], s.runtimes[:])
	by := striker{slot: 0, rt: &runtimes[0]}
	if err := applyHitReaction(&team, &programs, &runtimes, by, hitGetter{ref: evaluator.TargetRef{Slot: 1}, rt: &runtimes[1]}, second, combat.HitResult{Hit: true}, false); err != nil {
		t.Fatal(err)
	}
	if no := runtimes[1].Context.StateNo; no != 777 {
		t.Errorf("after the second hit: state %d, want 777 kept", no)
	}
}

// forceguard makes a guard of a hit the defender could not guard (hitResult
// is 2 whatever it was, char.go:11582-11589): the defender, idle and holding
// nothing, takes the guard damage (the second damage value) and the guard hit
// state 150.
func TestHit_ForceGuardGuardsAHitTheDefenderCouldNotGuard(t *testing.T) {
	s := scenarioWithOverride(t, "SCA, AA", evaluator.HitOverride{StateNo: -1, ForceGuard: true}, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "damage", "23, 4")
		setHitDefParam(a, "guardflag", "MA")
		d[150] = cns.StateDef{Number: 150, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeHit}
	})
	s.step()
	s.step()
	d := s.ctx(match.SideP2)
	if !d.GetHit.Guarded || d.StateNo != 150 || d.Health != 996 {
		t.Errorf("guarded %v state %d life %d, want a guard into 150 with 996 life", d.GetHit.Guarded, d.StateNo, d.Health)
	}
}

// A HitOverride with guardflag catches only a hit sharing one of its flags,
// and one with guardflag.not only a hit sharing none (char.go:11551-11558).
func TestHit_HitOverrideGuardFlagsChooseTheHitsItCatches(t *testing.T) {
	for _, tc := range []struct {
		name     string
		override evaluator.HitOverride
		wantNo   int
	}{
		{"guardflag shared", evaluator.HitOverride{StateNo: 777, HasGuardFlag: true, GuardFlag: combat.GuardLow}, 777},
		{"guardflag not shared", evaluator.HitOverride{StateNo: 777, HasGuardFlag: true, GuardFlag: combat.GuardHigh}, 5000},
		{"guardflag.not shared", evaluator.HitOverride{StateNo: 777, HasGuardFlagNot: true, GuardFlagNot: combat.GuardLow}, 5000},
		{"guardflag.not not shared", evaluator.HitOverride{StateNo: 777, HasGuardFlagNot: true, GuardFlagNot: combat.GuardHigh}, 777},
	} {
		s := scenarioWithOverride(t, "SCA, AA", tc.override, func(a, d map[int]cns.StateDef) {
			setHitDefParam(a, "guardflag", "L")
		})
		s.step()
		if no := s.ctx(match.SideP2).StateNo; no != tc.wantNo {
			t.Errorf("%s: defender state %d, want %d", tc.name, no, tc.wantNo)
		}
	}
}

// A HitOverride that catches a hit makes it miss (Ikemen GO v1.0.0, char.go:10930-10935) with missonoverride
// 1, and without missonoverride, or with -1, when the HitDef puts either fighter in a state of its own
// (p1stateno, p2stateno): no life lost, no get-hit state, the attacker left as it was.
func TestHit_AHitOverrideMakesTheHitOfAStateOfItsOwnMiss(t *testing.T) {
	for _, tc := range []struct {
		name   string
		params map[string]string
		misses bool
	}{
		{"no state of its own", nil, false},
		{"missonoverride 1", map[string]string{"missonoverride": "1"}, true},
		{"p1stateno", map[string]string{"p1stateno": "777"}, true},
		{"p2stateno", map[string]string{"p2stateno": "777"}, true},
		{"p2stateno, missonoverride -1", map[string]string{"p2stateno": "777", "missonoverride": "-1"}, true},
		{"p2stateno, missonoverride 0", map[string]string{"p2stateno": "777", "missonoverride": "0"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := scenarioWithOverride(t, "SCA, AA", evaluator.HitOverride{StateNo: 777}, func(a, d map[int]cns.StateDef) {
				a[777] = cns.StateDef{Number: 777, Type: cns.StateTypeStanding}
				for key, value := range tc.params {
					setHitDefParam(a, key, value)
				}
			})
			s.step()
			attacker, defender := s.ctx(match.SideP1), s.ctx(match.SideP2)
			missed := attacker.StateNo == 200 && attacker.MoveContactTime == 0 && defender.StateNo == 0 && defender.PendingHitDamage == 0 && !defender.GetHit.Active
			if missed != tc.misses {
				t.Errorf("missed %v, want %v (attacker in %d, contact %d; defender in %d, hit %v)", missed, tc.misses, attacker.StateNo, attacker.MoveContactTime, defender.StateNo, defender.GetHit.Active)
			}
		})
	}
}

// forceair puts a fighter the hit lands on into the air before its get-hit
// state is chosen (changeStateType, char.go:11574-11581): 5020, not 5000.
func TestHit_ForceAirSendsTheDefenderToTheAirGetHitState(t *testing.T) {
	s := scenarioWithOverride(t, "SCA, AA", evaluator.HitOverride{StateNo: -1, ForceAir: true}, func(a, d map[int]cns.StateDef) {
		d[5020] = cns.StateDef{Number: 5020, Type: cns.StateTypeAir}
	})
	s.step()
	d := s.ctx(match.SideP2)
	if d.StateNo != 5020 || d.StateType != 'A' {
		t.Errorf("state %d type %c, want 5020 and A", d.StateNo, d.StateType)
	}
}

// A tripping hit sends a fighter on its feet to the trip state 5070, and any
// hit on a fighter lying on the ground to 5080 (char.go:13174-13178).
func TestHit_TripGoesToTheTripStateAndAHitOnALyingFighterToTheLyingHitState(t *testing.T) {
	for _, tc := range []struct {
		name      string
		hitType   string
		stateType byte
		y         float64
		wantNo    int
	}{
		{"trip on a standing fighter", "Trip", 'S', 0, 5070},
		{"trip on a crouching fighter", "Trip", 'C', 0, 5070},
		{"hit on a fighter lying on the ground", "High", 'L', 0, 5080},
		{"trip on a fighter lying on the ground", "Trip", 'L', 0, 5080},
		{"high hit on a standing fighter", "High", 'S', 0, 5000},
	} {
		s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
			setHitDefParam(a, "ground.type", tc.hitType)
			setHitDefParam(a, "hitflag", "MAFD")
			d[5070] = cns.StateDef{Number: 5070, Type: cns.StateTypeAir}
			d[5080] = cns.StateDef{Number: 5080, Type: cns.StateTypeLiedown}
		})
		d := &s.runtimes[match.SideP2].Context
		d.StateType = tc.stateType
		d.Position.Y = tc.y
		s.step()
		if no := s.ctx(match.SideP2).StateNo; no != tc.wantNo {
			t.Errorf("%s: defender state %d, want %d", tc.name, no, tc.wantNo)
		}
	}
}

// The facings a hit asks for are worked out from the attacker's facing after its
// own p1facing = -1 flipped it (byf, char.go:11644-11656), and the defender takes
// them at the end of its next action: p1facing -1 with p2facing 1 turns the attacker
// away and the defender to the way the attacker now looks, away from it.
func TestHit_P2FacingReadsTheAttackersFacingAfterItsOwnP1Facing(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "p1facing", "-1")
		setHitDefParam(a, "p2facing", "1")
	})
	s.step()
	if p := s.ctx(match.SideP1).PendingFacing; p != -1 {
		t.Errorf("the attacker's pending facing = %d, want -1 (left)", p)
	}
	if p := s.ctx(match.SideP2).PendingFacing; p != 1 {
		t.Errorf("the defender's pending facing = %d, want 1 (right, the opposite of the flipped attacker)", p)
	}
}

// A hit a HitOverride caught turns nobody and gives no p1stateno (char.go:12187-12190,
// before 12194-12209); every hit that sets the get-hit variables, a guard included,
// first forgets the turn an earlier one asked (getter.p1facing = 0, char.go:12168).
func TestHit_CaughtHitTurnsNobodyAndAnyHitForgetsAnOlderTurn(t *testing.T) {
	s := scenarioWithOverride(t, "SCA, AA", evaluator.HitOverride{StateNo: -1, KeepState: true}, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "p2facing", "1")
		setHitDefParam(a, "p1facing", "-1")
		setHitDefParam(a, "p1stateno", "200")
	})
	s.runtimes[match.SideP2].Context.PendingFacing = 1
	s.step()
	if p := s.ctx(match.SideP2).PendingFacing; p != 0 {
		t.Errorf("the defender's pending facing after a caught hit = %d, want 0 (cleared, none given)", p)
	}
	if p := s.ctx(match.SideP1).PendingFacing; p != 0 {
		t.Errorf("the attacker's pending facing after a caught hit = %d, want 0", p)
	}
	g := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "guardflag", "MA")
		d[150] = cns.StateDef{Number: 150, Type: cns.StateTypeStanding}
	})
	guard := &g.runtimes[match.SideP2].Context
	guard.StateNo, guard.Guarding, guard.PendingFacing = 150, true, 1
	g.state.Fighters[match.SideP2].StateNo = 150
	g.step()
	if p := g.ctx(match.SideP2).PendingFacing; p != 0 {
		t.Errorf("the defender's pending facing after a guard = %d, want 0", p)
	}
}

// A hit of type none for the defender's stance has the hit result -1
// (char.go:11506-11516): no damage, no get-hit state, no shake, no hit pause for the
// attacker (char.go:14346-14347), no combo; its MoveHit still reads (mvc,
// char.go:14261), and the attacker's p1stateno and p2stateno apply
// (char.go:11597-11607, 12193-12209).
func TestHit_TypeNoneTakesNothingButStillContactsAndMovesThroughP2StateNo(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "ground.type", "None")
	})
	s.step()
	s.step()
	d, a := s.ctx(match.SideP2), s.ctx(match.SideP1)
	if d.Health != 1000 || d.StateNo != 0 || d.GetHit.Active || d.GetHit.HitShakeTime != 0 {
		t.Errorf("defender life %d state %d hit %v shake %d, want 1000, 0, no hit, no shake", d.Health, d.StateNo, d.GetHit.Active, d.GetHit.HitShakeTime)
	}
	if s.runtimes[match.SideP1].HitPause != 0 || a.ComboCount != 0 {
		t.Errorf("attacker hit pause %d combo %d, want 0 and 0", s.runtimes[match.SideP1].HitPause, a.ComboCount)
	}
	if a.MoveContactTime == 0 {
		t.Error("the attacker's MoveContact is 0, want the hit counted as contact")
	}
	// Only the variables set by default are written (char.go:11621-11641).
	if d.GetHit.HitCount != 0 || d.GetHit.Damage != 0 || d.GetHit.Attr != 0 {
		t.Errorf("get-hit hit count %d damage %d attr %d, want 0, 0, 0", d.GetHit.HitCount, d.GetHit.Damage, d.GetHit.Attr)
	}
	g := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "ground.type", "None")
		setHitDefParam(a, "p2stateno", "200")
	})
	g.step()
	if d := g.ctx(match.SideP2); d.StateNo != 200 || !d.InOpponentStates || d.Health != 1000 {
		t.Errorf("defender state %d in the attacker's states %v life %d, want 200, true, 1000", d.StateNo, d.InOpponentStates, d.Health)
	}
}

// A guarded hit of type none has hit result -2 (char.go:11506-11516): no guard
// damage, power, guard state, MoveContact or guard count (11660, 14261, 14353);
// the attacker still takes its guard pause (14359-14361), and the get-hit variables are those set by default only
// (11621-11641), not the hit count, attr or damage.
func TestHit_GuardedTypeNoneIsAHitResultOfMinusTwo(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "guardflag", "MA")
		setHitDefParam(a, "ground.type", "None")
		setHitDefParam(a, "guard.pausetime", "7, 7")
		d[150] = cns.StateDef{Number: 150, Type: cns.StateTypeStanding}
	})
	defender := &s.runtimes[match.SideP2].Context
	defender.StateNo, defender.Ctrl = 150, false
	s.state.Fighters[match.SideP2].StateNo = 150
	s.in[match.SideP2] = input.TickInput{Right: true}
	s.step()
	s.step()
	d, a := s.ctx(match.SideP2), s.ctx(match.SideP1)
	if d.Health != 1000 || d.StateNo != 150 || d.MoveType == 'H' || d.GetHit.Guarded {
		t.Errorf("defender life %d state %d move type %c guarded %v, want 1000, 150, not hit, not guarded", d.Health, d.StateNo, d.MoveType, d.GetHit.Guarded)
	}
	if a.Power != 0 || d.Power != 0 || a.GuardCount != 0 || a.HitCount != 0 || a.MoveContactTime != 0 {
		t.Errorf("attacker power %d guard count %d hit count %d contact %d, defender power %d; want all 0", a.Power, a.GuardCount, a.HitCount, a.MoveContactTime, d.Power)
	}
	if d.GetHit.HitCount != 0 || d.GetHit.Damage != 0 || d.GetHit.Attr != 0 {
		t.Errorf("get-hit hit count %d damage %d attr %d, want the default variables only", d.GetHit.HitCount, d.GetHit.Damage, d.GetHit.Attr)
	}
}

// A HitOverride's forceguard acts only on a positive hit result (char.go:11583-11589):
// a hit of type none it catches is not turned into a guard.
func TestHit_ForceGuardDoesNotGuardAHitOfTypeNone(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "guardflag", "MA")
		setHitDefParam(a, "ground.type", "None")
		d[777] = cns.StateDef{Number: 777, Type: cns.StateTypeStanding}
	})
	parsed, err := evaluator.ParseAttr("SCA, AA", false)
	if err != nil {
		t.Fatal(err)
	}
	s.runtimes[match.SideP2].Context.HitOverrides[0] = evaluator.HitOverride{StateNo: 777, ForceGuard: true, Attr: parsed, Time: -1}
	s.step()
	s.step()
	a := s.ctx(match.SideP1)
	if a.GuardCount != 0 || a.ContactGuarded || s.ctx(match.SideP2).GetHit.Guarded {
		t.Errorf("guard count %d contact guarded %v defender guarded %v, want no guard", a.GuardCount, a.ContactGuarded, s.ctx(match.SideP2).GetHit.Guarded)
	}
}

// A HitOverride catching a hit of type none still changes the defender's state
// ("this doesn't actually require getting hit", char.go:13218-13223), and
// leaves its control alone, as no get-hit change runs (recorded against the real
// program: the control stays for the tick of the hit).
func TestHit_HitOverrideStateNoReplacesTheStateOnAHitOfTypeNone(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "ground.type", "None")
		d[777] = cns.StateDef{Number: 777, Type: cns.StateTypeStanding}
	})
	parsed, err := evaluator.ParseAttr("SCA, AA", false)
	if err != nil {
		t.Fatal(err)
	}
	s.runtimes[match.SideP2].Context.HitOverrides[0] = evaluator.HitOverride{StateNo: 777, Attr: parsed, Time: -1}
	ctrl := s.ctx(match.SideP2).Ctrl
	for i := 0; i < 3 && s.ctx(match.SideP2).StateNo != 777; i++ {
		s.step()
	}
	d := s.ctx(match.SideP2)
	if d.StateNo != 777 || d.Ctrl != ctrl || d.Health != 1000 {
		t.Errorf("defender state %d ctrl %v life %d, want 777, %v, 1000", d.StateNo, d.Ctrl, d.Health, ctrl)
	}
}

// A HitOverride's stateno is entered whatever the sign of the hit result
// (char.go:11526-11568, 13218-13223): a guarded hit of type none it catches, with
// no forceguard, takes the defender there too.
func TestHit_HitOverrideStateNoReplacesTheStateOnAGuardedHitOfTypeNone(t *testing.T) {
	s := guardedOverrideScenarioWith(t, "SCA, AA", evaluator.HitOverride{StateNo: 777}, map[string]string{"ground.type": "None"})
	for i := 0; i < 3 && s.ctx(match.SideP2).StateNo != 777; i++ {
		s.step()
	}
	if d := s.ctx(match.SideP2); d.StateNo != 777 || d.Health != 1000 {
		t.Errorf("defender state %d life %d, want 777, 1000", d.StateNo, d.Health)
	}
}

// The hit result keeps its sign by the stance after forceair (char.go:11570-11580):
// a guarded hit of ground type none and air type high that a HitOverride with
// forceair catches turns positive, and without forceguard is a plain hit that
// stops its attacker, not a hit of type none.
func TestHit_ForceAirTurnsAGuardedGroundNoneHitIntoAPlainHit(t *testing.T) {
	s := guardedOverrideScenarioWith(t, "SCA, AA", evaluator.HitOverride{StateNo: -1, KeepState: true, ForceAir: true}, map[string]string{"ground.type": "None", "air.type": "High"})
	s.step()
	s.step()
	// A hit stops its attacker (char.go:14346-14347), a hit of type none does not.
	if a := s.ctx(match.SideP1); a.HitCount != 1 || a.ContactGuarded || s.runtimes[match.SideP1].HitPause == 0 {
		t.Errorf("hit count %d contact guarded %v hit pause %d, want a hit that stops its attacker", a.HitCount, a.ContactGuarded, s.runtimes[match.SideP1].HitPause)
	}
}

// A hit of type none still sets the default get-hit variables (char.go:11621-11641):
// hitid, ground and air type.
func TestHit_TypeNoneSetsHitIDAndTypes(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "ground.type", "None")
		setHitDefParam(a, "air.type", "Low")
		setHitDefParam(a, "id", "7")
	})
	s.step()
	if g := s.ctx(match.SideP2).GetHit; g.HitID != 7 || g.GroundType != 0 || g.AirType != 2 {
		t.Errorf("hitid %d groundtype %d airtype %d, want 7, 0, 2", g.HitID, g.GroundType, g.AirType)
	}
}

// Two hits of type none caught by one HitOverride in a tick enter its state once
// (the change is made by the update, char.go:13218-13223): the state it left stays
// the previous one.
func TestEnterNoneOverrideState_TwoCaughtHitsEnterItOnce(t *testing.T) {
	var runtimes [match.MaxPlayers]FighterRuntime
	ctx := &runtimes[1].Context
	ctx.StateNo = 150
	prog := FighterProgram{States: map[int]cns.StateDef{777: {Number: 777}}}
	override := evaluator.HitOverride{StateNo: 777}
	enterNoneOverrideState(hitGetter{ref: evaluator.TargetRef{Slot: 1}, rt: &runtimes[1]}, prog, override)
	enterNoneOverrideState(hitGetter{ref: evaluator.TargetRef{Slot: 1}, rt: &runtimes[1]}, prog, override)
	if ctx.StateNo != 777 || ctx.PrevStateNo != 150 {
		t.Errorf("state %d previous %d, want 777 and 150", ctx.StateNo, ctx.PrevStateNo)
	}
}

// A thrown fighter keeps playing the thrower's animation into its get-hit state when that
// state's anim is not one it has: animPN changes only with a valid animation (char.go:5013-5031;
// scan of round 14, p14).
func TestHit_AGetHitStateWithoutItsAnimLeavesTheOpponentsAnimation(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		a[8000] = cns.StateDef{Number: 8000, Type: cns.StateTypeStanding}
		d[5000] = cns.StateDef{Number: 5000, Type: cns.StateTypeStanding, Anim: 5000}
	})
	defender := &s.runtimes[match.SideP2].Context
	defender.StateNo, defender.Ctrl = 8000, false
	defender.InOpponentStates, defender.StateOwner, defender.AnimSource = true, int(match.SideP1), evaluator.AnimSource{Anim: int(match.SideP1) + 1}
	defender.Anims = map[int]air.Animation{0: {Frames: []air.Frame{{Time: -1}}}}
	s.state.Fighters[match.SideP2].StateNo = 8000
	s.step()
	s.step()
	d := s.ctx(match.SideP2)
	if d.StateNo != 5000 || d.AnimIsOwn() {
		t.Errorf("state %d, animation from the opponent %v, want 5000 and true (anim 5000 is not in the defender's air)", d.StateNo, !d.AnimIsOwn())
	}
}
