package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// A hit adds its numhits to the hits the defender has received and to the
// attacker's side's combo (char.go:12083-12085, numhits 1 by default, char.go:820).
func TestHit_NumHitsAreTheHitsReceivedAndTheCombo(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "numhits", "3")
	})
	s.step()
	if got := s.ctx(match.SideP2).ReceivedHits; got != 3 {
		t.Errorf("ReceivedHits %d, want 3", got)
	}
	if got := s.ctx(match.SideP1).ComboCount; got != 3 {
		t.Errorf("ComboCount %d, want 3", got)
	}
}

// What the lifebar of a host reads has a hit the tick after it: Ikemen GO steps its lifebar before the hits of the tick
// are found (v1.0.0, system.go:2879-2889).
func TestHit_TheLifebarReadsItTheTickAfter(t *testing.T) {
	s := newHitScenario(t, nil)
	s.step()
	if got := s.ctx(match.SideP1).BeforeHits; got != (evaluator.BeforeHits{}) {
		t.Errorf("the attacker on the tick of the hit: %+v, want nothing", got)
	}
	if got := s.ctx(match.SideP2).BeforeHits; got != (evaluator.BeforeHits{}) {
		t.Errorf("the one hit on the tick of the hit: %+v, want nothing", got)
	}
	s.step()
	if got := s.ctx(match.SideP1).BeforeHits; got != (evaluator.BeforeHits{ComboCount: 1}) {
		t.Errorf("the attacker the tick after: %+v, want a combo of 1", got)
	}
	if got := s.ctx(match.SideP2).BeforeHits; got != (evaluator.BeforeHits{ReceivedHits: 1, InHitState: true}) {
		t.Errorf("the one hit the tick after: %+v, want 1 hit received in a hit state", got)
	}
}

// A hit a HitOverride catches counts for neither (getter.hoverIdx < 0,
// char.go:12083).
func TestHit_HitCaughtByAnOverrideIsNoReceivedHitNorComboHit(t *testing.T) {
	s := scenarioWithOverride(t, "SCA, AA", evaluator.HitOverride{StateNo: 777}, nil)
	s.step()
	if got := s.ctx(match.SideP2).ReceivedHits; got != 0 {
		t.Errorf("ReceivedHits %d, want 0", got)
	}
	if got := s.ctx(match.SideP1).ComboCount; got != 0 {
		t.Errorf("ComboCount %d, want 0", got)
	}
}

// receivedDmg also takes what LifeAdd and a fall's damage take, the least of
// the loss and the life left (lifeAdd, char.go:8954; hitFallDamage, 9572-9577):
// nothing as the hit lands, then LifeAdd's 5, the fall's 10 and the hit's 23 in the defender's next action.
func TestHit_ReceivedDamageCountsLifeAddAndFallDamage(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "fall", "1")
		setHitDefParam(a, "fall.damage", "10")
		def := d[5000]
		def.Controllers = append(def.Controllers,
			ctrlWith("LifeAdd", "1", map[string]string{"value": "-5"}),
			ctrlWith("HitFallDamage", "1", nil))
		d[5000] = def
	})
	s.step()
	if got := s.ctx(match.SideP2).ReceivedDamage; got != 0 {
		t.Fatalf("after the hit ReceivedDamage %d, want 0: the life is not taken yet", got)
	}
	s.step()
	d := s.ctx(match.SideP2)
	if d.ReceivedDamage != 38 || d.Health != 1000-38 {
		t.Errorf("ReceivedDamage %d life %d, want 38 and 962", d.ReceivedDamage, d.Health)
	}
}

// The damage and hits received are forgotten when the fighter guards or is
// no longer in a hit state, and kept while it is hit (char.go:12646-12649,
// 12676-12680).
func TestForgetHitsReceived_EndsThemWithTheHitOrAGuard(t *testing.T) {
	for _, tc := range []struct {
		name     string
		moveType byte
		guarded  bool
		want     int
	}{
		{"hit and not guarded", 'H', false, 4},
		{"hit and guarded", 'H', true, 0},
		{"idle", 'I', false, 0},
	} {
		var rt FighterRuntime
		ctx := &rt.Context
		ctx.MoveType, ctx.GetHit.Guarded = tc.moveType, tc.guarded
		ctx.ReceivedDamage, ctx.ReceivedHits = 40, 4
		forgetHitsReceived(&rt)
		if ctx.ReceivedHits != tc.want || ctx.ReceivedDamage != tc.want*10 {
			t.Errorf("%s: ReceivedHits %d ReceivedDamage %d, want %d and %d", tc.name, ctx.ReceivedHits, ctx.ReceivedDamage, tc.want, tc.want*10)
		}
	}
}

// A hit adds its numhits to the attacker's hit count and 1 to its unique count
// (char.go:13125-13128, 14353); a guard adds its numhits to the guard count
// (13129-13130).
func TestHit_HitCountsAddNumHitsAndGuardCountsGuards(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "numhits", "3")
	})
	s.step()
	a := s.ctx(match.SideP1)
	if a.HitCount != 3 || a.UniqHitCount != 1 || a.GuardCount != 0 {
		t.Errorf("hit: HitCount %d UniqHitCount %d GuardCount %d, want 3, 1 and 0", a.HitCount, a.UniqHitCount, a.GuardCount)
	}
	g := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "numhits", "3")
		setHitDefParam(a, "guardflag", "MA")
		d[150] = cns.StateDef{Number: 150, Type: cns.StateTypeStanding}
	})
	guard := &g.runtimes[match.SideP2].Context
	guard.StateNo, guard.Guarding = 150, true
	g.state.Fighters[match.SideP2].StateNo = 150
	g.step()
	a = g.ctx(match.SideP1)
	if a.HitCount != 0 || a.GuardCount != 3 {
		t.Errorf("guard: HitCount %d GuardCount %d, want 0 and 3", a.HitCount, a.GuardCount)
	}
}

// The lifebar counts the hits received by the fighters that are alive, or that
// are dead but not yet in state 5150 (over_ko); once the beaten fighter is there
// the combo of the side falls back to 0 (fightscreen.go:5590-5601, 2628-2631).
func TestUpdateActionFlags_TheComboEndsWhenTheKnockedOutFighterReachesOverKO(t *testing.T) {
	for _, tc := range []struct {
		name   string
		health int
		overKO bool
		want   int
	}{
		{"alive", 100, false, 3},
		{"dead, not over_ko yet", 0, false, 3},
		{"dead, over_ko", 0, true, 0},
	} {
		var runtimes [match.MaxPlayers]FighterRuntime
		attacker := &runtimes[match.SideP1].Context
		defender := &runtimes[match.SideP2].Context
		defender.Side = match.SideP2
		attacker.ComboCount = 3
		defender.MoveType, defender.ReceivedHits, defender.ReceivedDamage = 'H', 3, 30
		defender.Health, defender.KnockedOut, defender.OverKO = tc.health, tc.health == 0, tc.overKO
		live := []int{int(match.SideP1), int(match.SideP2)}
		updateActionFlags(&runtimes, live, []actor{{slot: 0}, {slot: 1}})
		if attacker.ComboCount != tc.want {
			t.Errorf("%s: ComboCount %d, want %d", tc.name, attacker.ComboCount, tc.want)
		}
	}
}

// A side's combo goes on while a helper of the other side is being hit, whatever happens to its player, and a hit on
// a helper is the first attack of the round as one on a player is (FightScreen.step, v1.0.0, fightscreen.go:5466-5488;
// Char.update, char.go:12366-12372).
func TestUpdateActionFlags_AHelperBeingHitKeepsTheCombo(t *testing.T) {
	for hits, combo := range map[int]int{2: 2, 0: 0} {
		var runtimes [match.MaxPlayers]FighterRuntime
		attacker, defender := &runtimes[match.SideP1].Context, &runtimes[match.SideP2]
		attacker.ComboCount = 2
		defender.Context.MoveType = 'I'
		helper := Helper{Serial: 1}
		helper.Context.Side, helper.Context.MoveType, helper.Context.ReceivedHits = match.SideP2, 'H', hits
		helper.Context.GetHit.HasStriker = true
		defender.Helpers = []Helper{helper}
		live := []int{int(match.SideP1), int(match.SideP2)}
		updateActionFlags(&runtimes, live, []actor{{slot: 0}, {slot: 1}, {slot: 1, serial: 1}})
		if attacker.ComboCount != combo || !attacker.FirstAttack {
			t.Errorf("%d hits: combo %d, first attack %v, want %d and true", hits, attacker.ComboCount, attacker.FirstAttack, combo)
		}
	}
}
