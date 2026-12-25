package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/match"
)

// Hit pauses count down once every char has acted (char.go:13213, Char.tick), so the char that acts first
// reads what is left of the other's, not what the other had when it last acted.
func TestTick_TheHitPauseOfAnotherCountsDownOnceEveryoneHasActed(t *testing.T) {
	reader := hurtProgramWith(ctrlWith("VarSet", "Time = 0", map[string]string{"var(1)": "p2,HitPauseTime"}),
		ctrlWith("VarSet", "Time = 1", map[string]string{"var(2)": "p2,HitPauseTime"}))
	state, progs, rts := projMatch(t, reader, 100)
	rts[1].HitPause, rts[1].Context.HitPauseTime = 3, 3
	res, _ := runProj(t, state, progs, rts, 2)
	p1 := res.Fighters[match.SideP1].Context
	if p1.Vars[1] != 3 || p1.Vars[2] != 2 {
		t.Errorf("P1 read a hit pause of %d then %d, want 3 then 2", p1.Vars[1], p1.Vars[2])
	}
}

// targetPair is P1, running controllers in state 0, with P2 as its target in a
// hit state; P2 runs victim in its state 0 and has a state 1 out of a hit state.
func targetPair(t *testing.T, controllers, victim []cns.Controller) (*match.MatchState, [2]FighterProgram, [2]FighterRuntime) {
	t.Helper()
	state, progs, rts := projMatch(t, hurtProgramWith(controllers...), 100)
	progs[1] = hurtProgramWith(victim...)
	progs[1].States[1] = cns.StateDef{Number: 1, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeIdle, Controllers: victim}
	progs[1].States[5150] = cns.StateDef{Number: 5150, Type: "L", MoveType: "H"}
	rt, err := progs[1].NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt
	rts[1].Context.MoveType = 'H'
	rts[0].Context.HasTarget, rts[0].targetSlot = true, 1
	return state, progs, rts
}

// A target that leaves its hit states is dropped once every char has acted (Char.update's exitTarget,
// char.go:12977-12979), not when its attacker's turn comes: the attacker that acts after it still has it.
func TestTick_ATargetThatLeavesItsHitStateStaysOneUntilEveryoneHasActed(t *testing.T) {
	state, progs, rts := targetPair(t, []cns.Controller{
		ctrlWith("VarSet", "Time = 1", map[string]string{"var(1)": "NumTarget"}),
		ctrlWith("VarSet", "Time = 2", map[string]string{"var(2)": "NumTarget"}),
	}, []cns.Controller{
		ctrlWith("AssertSpecial", "1", map[string]string{"flag": "runfirst"}),
		ctrlWith("ChangeState", "StateNo = 0 && Time = 1", map[string]string{"value": "1"}),
	})
	res, _ := runProj(t, state, progs, rts, 3)
	p1 := res.Fighters[match.SideP1].Context
	if p1.Vars[1] != 1 || p1.Vars[2] != 0 {
		t.Errorf("NumTarget %d in the tick the target left its hit state, %d in the next; want 1, 0", p1.Vars[1], p1.Vars[2])
	}
}

// A knocked out fighter is nobody's target once it lies in 5150 (char.go:12977).
func TestTick_AFighterInState5150IsNoTarget(t *testing.T) {
	state, progs, rts := targetPair(t, nil, []cns.Controller{ctrlWith("ChangeState", "1", map[string]string{"value": "5150"})})
	res, _ := runProj(t, state, progs, rts, 1)
	if res.Fighters[match.SideP1].Context.HasTarget {
		t.Error("the fighter in 5150 is still a target")
	}
}
