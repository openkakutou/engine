package engine

import (
	"testing"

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
