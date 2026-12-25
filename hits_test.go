package engine

import (
	"slices"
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
