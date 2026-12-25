package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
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
