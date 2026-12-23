package engine

import (
	"strings"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// Ikemen GO resets every fighter's widths before any of them acts
// (actionPrepare, char.go:12279, 12401-12406, run for all of them from
// charList.action, char.go:14072-14078): the fighter that acts first reads the
// other with the widths of the Width controllers it has run this tick, none.
// Recorded in Kung Fu Man against himself, tick 1257: P2 crouches in state
// 1320 (Width value = 10,0) and P1's HitDef, which chooses on P2BodyDist X
// below 40, read the gap without the 10 the engine kept from the tick before.
func TestTick_AFighterThatActsFirstReadsTheOtherWithoutLastTicksWidth(t *testing.T) {
	consts, err := evaluator.ParseConstants(strings.NewReader("[Size]\nground.front = 16\nground.back = 15\nair.front = 16\nair.back = 12\n"))
	if err != nil {
		t.Fatal(err)
	}
	reader := FighterProgram{States: map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, Controllers: []cns.Controller{
		ctrlWith("VarSet", "1", map[string]string{"var(0)": "P2BodyDist X"}),
	}}}, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}}}
	widener := FighterProgram{States: map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, Controllers: []cns.Controller{
		ctrlWith("Width", "1", map[string]string{"player": "10, 0"}),
	}}}, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}}}
	reader.Constants, widener.Constants = consts, consts
	state, progs, rts := projMatch(t, reader, 100)
	progs[1] = widener
	rt2, err := widener.NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt2
	_, all := runProj(t, state, progs, rts, 3)
	for tick, res := range all {
		if got := res.Fighters[match.SideP1].Context.Vars[0]; got != 68 {
			t.Errorf("tick %d: P2BodyDist X read %d, want 68 (100 apart, 16 and 16 of front width)", tick+1, got)
		}
	}
}
