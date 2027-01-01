package engine

import (
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// withHurtBox gives the animation 0 of an attacker its hit box for a hurt box too.
func withHurtBox(prog FighterProgram) FighterProgram {
	prog.Animations[0].Frames[0].Clsn2 = prog.Animations[0].Frames[0].Clsn1
	return prog
}

// recovering ran a HitDef then went to movetype I, the HitDef still armed.
func recovering(params map[string]string) FighterProgram {
	return withHurtBox(timedHitProgram("Time = 0", params, ctrlWith("StateTypeSet", "1", map[string]string{"movetype": "I"})))
}

// char.go:12984, 11169: whether a char attacks is read before the hits of the tick, not after the first of them made
// its movetype H: the HitDef of a fighter in recovery beats no attack of the second one that hits it.
func TestTickTeams_AHitDoesNotWakeTheHitDefOfAFighterInRecovery(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {withHurtBox(timedHitProgram("Time = 0", map[string]string{"damage": "10"})), at(0, match.FacingRight)},
		1: {recovering(map[string]string{"priority": "7"}), at(20, match.FacingLeft)},
		2: {withHurtBox(timedHitProgram("Time = 0", map[string]string{"damage": "100", "priority": "3"})), at(-10, match.FacingRight)},
		3: {hurtProgram(), at(900, match.FacingLeft)},
	})
	tickTeams(t, m, 1, noInput)
	tickTeams(t, m, 2, noInput)
	if got := healths(m); got != [4]int{1000, 890, 1000, 1000} {
		t.Errorf("health %v, want slot 1 hit for 10 and 100", got)
	}
}

// char.go:14485: nor does it cancel a projectile. P1's helper hits first, then P1's projectile.
func TestTick_AHitDoesNotWakeTheHitFlagPOfAFighterInRecovery(t *testing.T) {
	caster := casterProgram(map[string]string{"offset": "40, 0", "velocity": "0, 0", "damage": "100"})
	caster.States[0] = standing(0, append(caster.States[0].Controllers,
		ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000", "pos": "40, 0"}))...)
	caster.States[1000] = cns.StateDef{Number: 1000, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeAttack, Anim: 100, Controllers: []cns.Controller{
		ctrlWith("HitDef", "Time = 0", map[string]string{"attr": "S, NA", "damage": "20"}),
	}}
	caster.Animations[1].Frames[0].Clsn2 = projBox
	state, progs, rts := projMatch(t, caster, 40)
	progs[1] = recovering(map[string]string{"hitflag": "MAFP"})
	rt, err := progs[1].NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt
	res, _ := runProj(t, state, progs, rts, 2)
	if got := res.State.Fighters[1].Health; got != 880 {
		t.Errorf("P2's life is %d, want 880: the helper's 20 and the projectile's 100", got)
	}
}

// char.go:14124, 14146, 14553: standby is each char's own. TagOut puts the player on it, not its helpers, which hit,
// are hit and push.
func TestTickTeams_TheHelperOfAFighterOnStandbyStillFights(t *testing.T) {
	for _, c := range []struct {
		name string
		ctrl cns.Controller
		done func(m *TeamMatch) bool
	}{
		{"hits", ctrlWith("HitDef", "Time = 1", map[string]string{"attr": "S, NA", "damage": "50"}),
			func(m *TeamMatch) bool { return m.State.Fighters[1].Health == 950 }},
		{"is hit", ctrlWith("Null", "1", nil),
			func(m *TeamMatch) bool { return m.Runtimes[0].Helpers[0].Context.GetHit.Active }},
		{"pushes", ctrlWith("PlayerPush", "1", map[string]string{"value": "1"}),
			func(m *TeamMatch) bool { return m.State.Fighters[1].Position.X > 40 }},
	} {
		prog := FighterProgram{States: map[int]cns.StateDef{
			0:    standing(0, ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000", "pos": "30, 0"})),
			1000: {Number: 1000, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeAttack, Controllers: []cns.Controller{c.ctrl}},
		}, Animations: withHurtBox(wideHitProgram()).Animations}
		enemy := hurtProgram()
		if c.name == "is hit" {
			enemy = timedHitProgram("Time = 1", nil)
		}
		m := standbyMatch(t, prog, 0)
		m.Programs[1] = enemy
		rt, err := enemy.NewRuntime(m.State.Fighters[1])
		if err != nil {
			t.Fatal(err)
		}
		m.Runtimes[1] = rt
		teamTicks(t, m, 3)
		if !c.done(m) {
			t.Errorf("the helper of the standby fighter never %s", c.name)
		}
	}
}

// inStateOf gives a program a state 700 that writes mark in var(5).
func inStateOf(prog FighterProgram, mark string) FighterProgram {
	prog.States[700] = standing(700, ctrlWith("VarSet", "1", map[string]string{"var(5)": mark}))
	return prog
}

// char.go:11597-11607, 8739-8752: a helper thrown by a p2stateno or sent by a TargetState runs the state of the one
// that throws it, not its own player's of that number.
func TestTick_AThrownHelperRunsTheThrowersState(t *testing.T) {
	for _, c := range []struct {
		name  string
		hit   map[string]string
		extra []cns.Controller
	}{
		{"p2stateno", map[string]string{"p2stateno": "700"}, nil},
		{"TargetState", nil, []cns.Controller{ctrlWith("TargetState", "NumTarget && Time = 2", map[string]string{"value": "700"})}},
	} {
		spawner := inStateOf(FighterProgram{States: map[int]cns.StateDef{
			0:    standing(0, ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000", "pos": "40, 0"})),
			1000: standing(1000),
		}, Animations: hurtProgram().Animations}, "222")
		c.hit = mergeParams(map[string]string{"pausetime": "0, 0"}, c.hit)
		thrower := inStateOf(timedHitProgram("Time = 1", c.hit, c.extra...), "111")
		state, progs, rts := projMatch(t, spawner, 80)
		progs[1] = thrower
		rt, err := thrower.NewRuntime(state.Fighters[1])
		if err != nil {
			t.Fatal(err)
		}
		rts[1] = rt
		res, _ := runProj(t, state, progs, rts, 5)
		h := res.Helpers[0][0].Context
		if h.StateNo != 700 || !h.InOpponentStates || h.Vars[5] != 111 {
			t.Errorf("%s: helper in state %d (its opponent's: %v), var(5) = %v, want 700, true and 111", c.name, h.StateNo, h.InOpponentStates, h.Vars[5])
		}
	}
}

func mergeParams(base, over map[string]string) map[string]string {
	for k, v := range over {
		base[k] = v
	}
	return base
}

// char.go:7079-7098: a helper that destroys itself leaves the targets of who hit it, and the chars it hit forget it
// was the last to hold them.
func TestTick_ADestroyedHelperIsNobodysTargetAndHoldsNobody(t *testing.T) {
	spawner := FighterProgram{States: map[int]cns.StateDef{
		0: standing(0, ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000", "pos": "40, 0"})),
		1000: {Number: 1000, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeAttack, Controllers: []cns.Controller{
			ctrlWith("HitDef", "Time = 1", map[string]string{"attr": "S, NA", "hitflag": "MAF"}),
		}},
		5000: {Number: 5000, Type: cns.StateTypeStanding, MoveType: "H", Controllers: []cns.Controller{ctrlWith("DestroySelf", "Time = 1 && IsHelper", nil)}},
	}, Animations: withHurtBox(wideHitProgram()).Animations}
	enemy := withHurtBox(timedHitProgram("Time = 1", map[string]string{"pausetime": "0, 9"}))
	enemy.States[5000] = cns.StateDef{Number: 5000, Type: cns.StateTypeStanding, MoveType: "H"}
	state, progs, rts := projMatch(t, spawner, 80)
	progs[1] = enemy
	rt, err := enemy.NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt
	res, all := runProj(t, state, progs, rts, 6)
	helper := evaluator.TargetRef{Slot: 0, Serial: 1}
	if p2 := all[1].Fighters[1].Context; !slices.Contains(p2.Targets, helper) || len(p2.TargetedBy) == 0 {
		t.Fatalf("P2's targets %v and holders %v, want the helper in both", p2.Targets, p2.TargetedBy)
	}
	p2 := res.Fighters[1].Context
	if len(res.Helpers[0]) != 0 || slices.Contains(p2.Targets, helper) {
		t.Errorf("%d helpers left, P2's targets %v, want none and not the helper", len(res.Helpers[0]), p2.Targets)
	}
	for _, by := range p2.TargetedBy {
		if by.TargetRef == helper {
			t.Errorf("P2 is still a target of the destroyed helper: %v", p2.TargetedBy)
		}
	}
}

// throwing gives a fighter a throw that lands whatever hits it.
func throwing(params map[string]string) map[string]string {
	return mergeParams(map[string]string{"attr": "S, NT"}, params)
}

// collisionDetection (v1.0.0, char.go:14158-14207): an attack goes first to those that attack too, then by id,
// wherever they stand: a throw, spent on its first hit, takes slot 1 and leaves slot 3, which is nearer.
func TestTickTeams_AThrowTakesTheFirstByIDOfThoseItReaches(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {timedHitProgram("Time = 0", throwing(nil)), at(0, match.FacingRight)},
		1: {hurtProgram(), at(50, match.FacingLeft)},
		2: {hurtProgram(), at(-900, match.FacingRight)},
		3: {hurtProgram(), at(-30, match.FacingRight)},
	})
	tickTeams(t, m, 1, noInput)
	if far, near := m.Runtimes[1].Context.GetHit.Active, m.Runtimes[3].Context.GetHit.Active; !far || near {
		t.Errorf("the one at 50 hit: %v, the one at 30: %v, want the first alone", far, near)
	}
}

// char.go:11250-11259: of two throws that reach each other one is drawn, never both nor neither.
func TestTick_OneOfTwoThrowsAtTheSameTimeIsDrawn(t *testing.T) {
	wins := [2]int{}
	for seed := int32(1); seed <= 40; seed++ {
		thrower := withHurtBox(timedHitProgram("Time = 0", throwing(nil)))
		state, progs, rts := projMatch(t, thrower, 20)
		rt, err := thrower.NewRuntime(state.Fighters[1])
		if err != nil {
			t.Fatal(err)
		}
		progs[1], rts[1] = thrower, rt
		state.RandSeed = seed * 50000017
		res, _ := runProj(t, state, progs, rts, 1)
		p1Hit, p2Hit := res.Fighters[0].Context.GetHit.Active, res.Fighters[1].Context.GetHit.Active
		if p1Hit == p2Hit {
			t.Fatalf("seed %d: P1 thrown %v and P2 %v, want one of them", seed, p1Hit, p2Hit)
		}
		if p2Hit {
			wins[0]++
			continue
		}
		wins[1]++
	}
	if wins[0] < 5 || wins[1] < 5 {
		t.Errorf("P1 won %d throws and P2 %d of 40, want a draw", wins[0], wins[1])
	}
}

// hitResultCheck, char.go:11437-11461: a fighter thrown in the tick takes no other hit of it, though nothing makes it
// unhittable; one that was hit does not land its attack with a p1stateno.
func TestTickTeams_AHitOfTheTickRefusesOthers(t *testing.T) {
	free := map[string]string{"unhittabletime": "0, 0"}
	thrown := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {timedHitProgram("Time = 0", throwing(free)), at(0, match.FacingRight)},
		1: {hurtProgram(), at(20, match.FacingLeft)},
		2: {timedHitProgram("Time = 0", map[string]string{"damage": "100"}), at(-10, match.FacingRight)},
		3: {hurtProgram(), at(900, match.FacingLeft)},
	})
	tickTeams(t, thrown, 1, noInput)
	tickTeams(t, thrown, 2, noInput)
	if got := thrown.State.Fighters[1].Health; got != 970 {
		t.Errorf("the thrown fighter's life is %d, want 970: the throw's 30 alone", got)
	}
	jumper := hurtProgram()
	def := jumper.States[0]
	def.Type = cns.StateTypeAir
	jumper.States[0] = def
	for _, c := range []struct {
		p1stateno string
		hits      bool
	}{{"-1", true}, {"0", false}} {
		// Slot 1's attack takes only slot 2, in the air, and slot 0 hits slot 1 first.
		m := newTeamMatch(t, simul2v2, map[int]teamSlot{
			0: {timedHitProgram("Time = 0", nil), at(0, match.FacingRight)},
			1: {withHurtBox(timedHitProgram("Time = 0", map[string]string{"hitflag": "A", "p1stateno": c.p1stateno})), at(20, match.FacingLeft)},
			2: {jumper, at(-10, match.FacingRight)},
			3: {hurtProgram(), at(900, match.FacingLeft)},
		})
		tickTeams(t, m, 1, noInput)
		if !m.Runtimes[1].Context.GetHit.Active {
			t.Fatal("slot 1 is not hit")
		}
		if got := m.Runtimes[2].Context.GetHit.Active; got != c.hits {
			t.Errorf("p1stateno %s: the hit fighter's attack lands: %v, want %v", c.p1stateno, got, c.hits)
		}
	}
}

// char.go:14481-14495: an attack of hitflag P cancels the projectile its boxes touch, which hits nobody.
func TestTick_AnAttackOfHitFlagPCancelsAProjectile(t *testing.T) {
	for _, c := range []struct {
		hitflag string
		life    int
	}{{"MAF", 900}, {"MAFP", 1000}} {
		caster := casterProgram(map[string]string{"offset": "40, 0", "velocity": "0, 0", "damage": "100", "projhits": "3"})
		caster.Animations[1].Frames[0].Clsn2 = projBox
		state, progs, rts := projMatch(t, caster, 40)
		progs[1] = withHurtBox(timedHitProgram("Time = 0", map[string]string{"hitflag": c.hitflag}))
		rt, err := progs[1].NewRuntime(state.Fighters[1])
		if err != nil {
			t.Fatal(err)
		}
		rts[1] = rt
		res, all := runProj(t, state, progs, rts, 2)
		kind := all[0].Fighters[0].Context.ProjContact.Kind
		if got := res.State.Fighters[1].Health; got != c.life || (kind == evaluator.ProjContactCancel) != (c.life == 1000) {
			t.Errorf("hitflag %s: life %d, contact %v, want %d and a cancel only with P", c.hitflag, got, kind, c.life)
		}
	}
}

// hitDetectionPlayer (v1.0.0, char.go:13445): the attacks on a fighter land in the order their fighters ran:
// slot 2, that asserts runfirst, lands before slot 0.
func TestTickTeams_AttacksLandInTheOrderTheyRan(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {timedHitProgram("Time = 1", nil), at(0, match.FacingRight)},
		1: {hurtProgram(), at(20, match.FacingLeft)},
		2: {timedHitProgram("Time = 1", nil, ctrlWith("AssertSpecial", "1", map[string]string{"flag": "runfirst"})), at(-10, match.FacingRight)},
		3: {hurtProgram(), at(900, match.FacingLeft)},
	})
	tickTeams(t, m, 1, noInput)
	if first := runPriority(&m.Runtimes[2].Context); first != 100 {
		t.Fatalf("slot 2 runs with priority %d, want 100", first)
	}
	tickTeams(t, m, 2, noInput)
	ctx := &m.Runtimes[1].Context
	if len(ctx.TargetedBy) != 2 || ctx.TargetedBy[0].Slot != 2 || ctx.GetHit.StrikerSlot != 0 {
		t.Errorf("slot 1 held by %v, last hit by slot %d, want slots 2 then 0", ctx.TargetedBy, ctx.GetHit.StrikerSlot)
	}
}

// A fighter an earlier hit of the tick sent into another state (p2stateno) goes through the later ones without its
// HitOverrides (v1.0.0, char.go:10903: neither changing state and hit already): they neither catch the hit nor
// make it miss, and it goes to no other state.
func TestHit_AfterOneThatSentIntoAState_MeetsNoHitOverride(t *testing.T) {
	attr, err := evaluator.ParseAttr("SCA, AA", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, sent := range []bool{true, false} {
		s := newHitScenario(t, nil)
		var programs [match.MaxPlayers]FighterProgram
		var runtimes [match.MaxPlayers]FighterRuntime
		copy(programs[:], s.programs[:])
		copy(runtimes[:], s.runtimes[:])
		rt := &runtimes[1]
		rt.gotHitTick, rt.changing = true, sent
		rt.Context.HitOverrides[0] = evaluator.HitOverride{Attr: attr, StateNo: 777, Time: 20}
		getter := hitGetter{ref: evaluator.TargetRef{Slot: 1}, rt: rt}
		var sounds [match.MaxPlayers][]evaluator.SoundEvent
		land := func(missOnOverride string) bool {
			hitDef := cns.Controller{Type: "HitDef", Parameters: map[string]string{"attr": "S, NA", "damage": "30", "missonoverride": missOnOverride}}
			hit, guarded, params := strike(&runtimes, 0, getter, hitDef, resolveParams(hitDef, &runtimes[0].Context, runtimes[0].Context.RunsIkemenStates()), &runtimes[0].Context, false, comboClock{tick: 1, window: 60}, &sounds)
			team := teamStateOf(s.state)
			if err := applyHitReaction(&team, &programs, &runtimes, striker{slot: 0, rt: &runtimes[0]}, getter, params, hit, guarded); err != nil {
				t.Fatal(err)
			}
			return hit.Hit
		}
		stateBefore := rt.Context.StateNo
		if got := land("1"); got != sent {
			t.Errorf("sent into a state %v: a hit with missonoverride lands %v, want %v", sent, got, sent)
		}
		land("0")
		if rt.Context.HitOverridden == sent {
			t.Errorf("sent into a state %v: caught %v", sent, rt.Context.HitOverridden)
		}
		if changed := rt.Context.StateNo != stateBefore; changed == sent {
			t.Errorf("sent into a state %v: now in state %d, was in %d", sent, rt.Context.StateNo, stateBefore)
		}
	}
}

// MoveHitVar(Overridden) of a hit that misses for its missonoverride is 0, and a hit on a fighter an earlier one of the
// tick has sent into a state leaves it (v1.0.0, char.go:10903-10937).
func TestStrike_NotesTheHitOverrideMet(t *testing.T) {
	attr, err := evaluator.ParseAttr("SCA, AA", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, missOnOverride string
		before, sent, want   bool
	}{
		{"caught", "0", false, false, true},
		{"misses", "1", true, false, false},
		{"after one that sent into a state, 1 before", "0", true, true, true},
		{"after one that sent into a state, 0 before", "0", false, true, false},
	} {
		var runtimes [match.MaxPlayers]FighterRuntime
		var sounds [match.MaxPlayers][]evaluator.SoundEvent
		attacker, rt := &runtimes[0].Context, &runtimes[1]
		attacker.StateType = 'S'
		attacker.MoveHit.Overridden = tt.before
		rt.gotHitTick, rt.changing = tt.sent, tt.sent
		rt.Context.HitOverrides[0] = evaluator.HitOverride{Attr: attr, StateNo: 777, Time: 20}
		hitDef := cns.Controller{Type: "HitDef", Parameters: map[string]string{"attr": "S, NA", "missonoverride": tt.missOnOverride}}
		strike(&runtimes, 0, hitGetter{ref: evaluator.TargetRef{Slot: 1}, rt: rt}, hitDef, resolveParams(hitDef, attacker, attacker.RunsIkemenStates()), attacker, false, comboClock{tick: 1, window: 60}, &sounds)
		if got := attacker.MoveHit.Overridden; got != tt.want {
			t.Errorf("%s: overridden %v, want %v", tt.name, got, tt.want)
		}
	}
}

// projectilesThrownAt is a caster that throws a motionless projectile, on the fighter of hitflag P, at each of these ticks of its state.
func projectilesThrownAt(times ...string) FighterProgram {
	caster := casterProgram(map[string]string{"offset": "40, 0", "velocity": "0, 0", "damage": "100"})
	caster.Animations[1].Frames[0].Clsn2 = projBox
	triggers := make([]string, len(times))
	for i, time := range times {
		triggers[i] = "Time = " + time
	}
	caster.States[0].Controllers[0].Triggers = []string{strings.Join(triggers, " || ")}
	return caster
}

// spentCancelMatch is P1 throwing projectiles at P2, whose one HitDef has hitflag MAFP and hitonce 1.
func spentCancelMatch(t *testing.T, caster FighterProgram) (*match.MatchState, [2]FighterProgram, [2]FighterRuntime) {
	t.Helper()
	state, progs, rts := projMatch(t, caster, 40)
	progs[1] = withHurtBox(timedHitProgram("Time = 0", map[string]string{"hitflag": "MAFP", "hitonce": "1"}))
	rt, err := progs[1].NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt
	return state, progs, rts
}

// char.go:13776-13789: a HitDef cancels the projectiles its boxes touch whether it is spent or not, it asks no attr.
// The first projectile spends a hitonce HitDef (the contact of a cancel), the second still meets it.
func TestTick_ASpentHitDefOfHitFlagPStillCancelsProjectiles(t *testing.T) {
	state, progs, rts := spentCancelMatch(t, projectilesThrownAt("0", "10"))
	_, all := runProj(t, state, progs, rts, 25)
	if got := all[len(all)-1].State.Fighters[1].Health; got != 1000 {
		t.Errorf("life %d, want 1000: both projectiles cancelled", got)
	}
}

// A HitDef of hitonce 1 that has hit a fighter is spent too, and cancels the projectile that comes after.
func TestTick_AHitDefSpentOnAFighterStillCancelsProjectiles(t *testing.T) {
	state, progs, rts := spentCancelMatch(t, projectilesThrownAt("3"))
	spend := func(tick int, _ *match.MatchState, rts *[2]FighterRuntime) {
		if tick == 2 {
			rts[1].spendHitDef(evaluator.TargetRef{Slot: 0})
			rts[1].Context.SpendHitDef()
		}
		if tick == 3 && rts[1].Context.HitDef.Attr >= 0 {
			t.Fatalf("HitDef attr %d, want it spent", rts[1].Context.HitDef.Attr)
		}
	}
	res := runProjWith(t, state, progs, rts, make([]evaluator.Camera, 10), spend)
	if got := res[len(res)-1].State.Fighters[1].Health; got != 1000 {
		t.Errorf("life %d, want 1000: the projectile is cancelled", got)
	}
}

// char.go:13559: the HitDef of a fighter a ReversalDef reversed has its hitflag set to 0, so it cancels nothing.
func TestTick_AReversedHitDefCancelsNoProjectile(t *testing.T) {
	state, progs, rts := spentCancelMatch(t, projectilesThrownAt("3"))
	reverse := func(tick int, _ *match.MatchState, rts *[2]FighterRuntime) {
		if tick == 2 {
			r := reversalHit{attacker: hitGetter{ref: evaluator.TargetRef{Slot: 1}}, att: &rts[1], rev: &rts[0].Context, params: rts[1].Context.HitDef.Params}
			r.markReversed()
		}
	}
	res := runProjWith(t, state, progs, rts, make([]evaluator.Camera, 10), reverse)
	if got := res[len(res)-1].State.Fighters[1].Health; got != 900 {
		t.Errorf("life %d, want 900: the projectile is not cancelled", got)
	}
}

// char.go:10813-10817, 12542-12545: a projectile that touches while its owner lies down does not hit, and at the end of the
// tick the state type of the owner's HitDef attr is the owner's then: L, which is none of S, C and A.
func TestTick_AProjectileOfAFighterLyingDownDoesNotHitAndTakesTheStateTypeOfItsHitDef(t *testing.T) {
	caster := projectilesThrownAt("2")
	lies := ctrlWith("StateTypeSet", "Time = 2", map[string]string{"statetype": "L"})
	hitDef := cns.Controller{Type: "HitDef", Triggers: []string{"Time = 0"}, Parameters: map[string]string{"attr": "S, NA", "damage": "30"}}
	state0 := caster.States[0]
	state0.Controllers = append([]cns.Controller{hitDef}, append(state0.Controllers, lies)...)
	caster.States[0] = state0
	state, progs, rts := projMatch(t, caster, 40)
	_, all := runProj(t, state, progs, rts, 3)
	if got := all[2].State.Fighters[1].Health; got != 1000 {
		t.Errorf("life %d, want 1000: the projectile of a fighter lying down does not hit", got)
	}
	thrown, touched := all[1].Fighters[0].Context.ArmedAttr(), all[2].Fighters[0].Context.ArmedAttr()
	if want := evaluator.WithStateType(thrown, 'L'); touched != want || touched == thrown {
		t.Errorf("HitDef attr %#x on the tick of the touch, want %#x, the %#x thrown with no state type", touched, want, thrown)
	}
}

// char.go:12537-12546 run after the hits of the frame (system.go:2879-2890): the HitDef of hitonce that hit is spent on the
// tick of its contact, the fighter's next actions read a negative attr.
func TestTick_AHitOnceHitDefIsSpentOnTheTickOfItsContact(t *testing.T) {
	attacker := withHurtBox(timedHitProgram("Time = 0", map[string]string{"hitonce": "1"}))
	state, progs, rts := projMatch(t, attacker, 20)
	_, all := runProj(t, state, progs, rts, 4)
	for i, res := range all {
		if res.Fighters[0].Context.HitDefHits == 0 {
			continue
		}
		if attr := res.Fighters[0].Context.ArmedAttr(); attr >= 0 {
			t.Errorf("HitDef attr %#x on tick %d, that of its contact, want a spent one, negative", attr, i+1)
		}
		return
	}
	t.Fatal("the HitDef never hit")
}

// markedHitDef is the HitDef of rt with the state type of its attr as a projectile that touched while its fighter lay down leaves
// it (char.go:12542-12545), and that attr.
func markedHitDef(rt *FighterRuntime) int32 {
	next := *rt.Context.HitDef
	next.Attr = evaluator.WithStateType(next.Attr, 'L')
	rt.Context.HitDef = &next
	return next.Attr
}

// ghv.attr is the attr of the HitDef as it stands (char.go:11064, 13575): a marked HitDef gives the getter the attr without
// its state type, for a hit and for a reversal.
func TestTick_TheAttrAHitGivesIsTheOneOfTheHitDefAsItStands(t *testing.T) {
	for name, tt := range map[string]struct {
		attacker, getter FighterProgram
	}{
		"hit":      {withHurtBox(timedHitProgram("Time = 0", nil)), hurtProgram()},
		"reversal": {reverserWith(nil), withHurtBox(timedHitProgram("Time = 2", nil))},
	} {
		t.Run(name, func(t *testing.T) {
			state, progs, rts := projMatch(t, tt.attacker, 900)
			progs[1] = tt.getter
			rt, err := progs[1].NewRuntime(state.Fighters[1])
			if err != nil {
				t.Fatal(err)
			}
			rts[1] = rt
			var marked int32
			mark := func(tick int, s *match.MatchState, rts *[2]FighterRuntime) {
				if tick != 3 {
					return
				}
				if name == "reversal" {
					attr, _ := evaluator.ParseAttr("S, NA", true)
					rts[0].Context.HitDef.Attr = attr
				}
				marked = markedHitDef(&rts[0])
				rts[1].Context.Position.X = 20
				s.Fighters[1].Position.X = 20
			}
			res := runProjWith(t, state, progs, rts, make([]evaluator.Camera, 3), mark)
			got := res[2].Fighters[1].Context.GetHit.Attr
			if marked == 0 || got != marked {
				t.Errorf("GetHit attr %#x, want the marked %#x", got, marked)
			}
		})
	}
}

// The mark comes with the touch, not before: a projectile of a fighter lying down that is out of reach of the getter leaves the
// attr of its HitDef alone (char.go:13812-13817, the boxes come before hitResultCheck).
func TestTick_AProjectileOfAFighterLyingDownThatTouchesNobodyLeavesItsAttr(t *testing.T) {
	caster := projectilesThrownAt("2")
	lies := ctrlWith("StateTypeSet", "Time = 2", map[string]string{"statetype": "L"})
	hitDef := cns.Controller{Type: "HitDef", Triggers: []string{"Time = 0"}, Parameters: map[string]string{"attr": "S, NA", "damage": "30"}}
	state0 := caster.States[0]
	state0.Controllers = append([]cns.Controller{hitDef}, append(state0.Controllers, lies)...)
	caster.States[0] = state0
	state, progs, rts := projMatch(t, caster, 900)
	_, all := runProj(t, state, progs, rts, 6)
	want := all[1].Fighters[0].Context.ArmedAttr()
	for i, res := range all[2:] {
		if res.Fighters[0].Context.StateType != 'L' || len(res.Fighters[0].Projectiles) == 0 {
			t.Fatalf("tick %d: the owner does not lie down or the projectile is gone", i+3)
		}
		if got := res.Fighters[0].Context.ArmedAttr(); got != want {
			t.Errorf("tick %d: HitDef attr %#x, want %#x: the projectile touched nobody", i+3, got, want)
		}
	}
}

// Char.tick spends a HitDef that made contact whether the fighter is held by a pause or not (char.go:12537-12541 has no pause test).
func TestBindAndRecover_SpendsAContactInAPause(t *testing.T) {
	var runtimes [match.MaxPlayers]FighterRuntime
	rt := &runtimes[0]
	attr, err := evaluator.ParseAttr("S, NA", false)
	if err != nil {
		t.Fatal(err)
	}
	rt.Context.HitDef = &evaluator.HitDef{Attr: attr, HitOnce: true}
	rt.Context.HitDefContact, rt.heldByPause = true, true
	run := tickRun{runtimes: &runtimes, live: []int{0}, actors: []actor{{slot: 0}}}
	run.bindAndRecover()
	if got := rt.Context.ArmedAttr(); got >= 0 {
		t.Errorf("HitDef attr %#x, want a spent one, negative", got)
	}
}
