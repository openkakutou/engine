package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// A HitDef is read by the controllers after it, then for as long as its state lasts (hitDef.Run and hitdefpersist,
// v1.0.0, bytecode.go:7966-8000, 4902-4909).
func TestTick_HitDefVarReadsTheHitDefOfTheState(t *testing.T) {
	prog := orderProgram(nil,
		varFrom("0", "Time = 0 && Var(9) = 0", "HitDefVar(HitDamage)"),
		ctrlWith("HitDef", "Time = 0 && Var(9) = 0", map[string]string{"attr": "S, NA", "damage": "10 + 13", "hitflag": "MA"}),
		varFrom("1", "Time = 0 && Var(9) = 0", "HitDefVar(HitDamage)"),
		varFrom("2", "Time = 1 && Var(9) = 0", "HitDefVar(HitDamage)"),
		varFrom("9", "Time = 1 && Var(9) = 0", "1"),
		ctrlWith("ChangeState", "Time = 1 && Var(9) = 1 && Var(8) = 0", map[string]string{"value": "0"}),
		varFrom("8", "Var(9) = 1", "1"),
		varFrom("3", "Time = 0 && Var(9) = 1", "HitDefVar(HitDamage)"))
	state, progs, rts := projMatch(t, prog, 900)
	rts[match.SideP1].Context.Vars[3] = -5
	_, all := runProj(t, state, progs, rts, 4)
	if got, want := [4]int(all[3].Fighters[match.SideP1].Context.Vars[:4]), [4]int{0, 23, 23, 0}; got != want {
		t.Errorf("read before it, after it, the next tick and in the next state: %v, want %v", got, want)
	}
}
