package engine

import (
	"testing"

	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/zss"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
)

// A fighter bound by its opponent's TargetBind does not move by its own
// velocity on the bound axes (Ikemen GO posUpdate, char.go:10081-10110: nobind
// is true only without bindTime), so a throw's victim thrown into the air
// (state 821 sets velocity 2.8, -6.6) stays on the bind's place for that
// tick: kfm mirror seed 21, tick 310, x -69.8 and y -50 in Ikemen GO.
func TestTick_BoundFighterKeepsItsPlaceUntilTheBindEnds(t *testing.T) {
	source := `
[StateDef 0; type: A; physics: N; ctrl: 0;]
velSet{x: 3; y: -2}
`
	prog := NewFighterProgram(nil, nil, cmd.CommandFile{}).WithScripts([]zss.Script{mustScript(t, source)})
	m := newE2EMatch(t, prog)
	m.runtimes[0].Context.GetHit.Bind = evaluator.TargetBind{Held: true, Slot: 1, Time: 1}
	var xs, ys []float64
	for i := 0; i < 2; i++ {
		if err := m.step(input.TickInput{}); err != nil {
			t.Fatal(err)
		}
		_, pos, _ := m.p1()
		xs, ys = append(xs, pos.X), append(ys, pos.Y)
	}
	if xs[0] != e2eP1X || ys[0] != 0 {
		t.Errorf("bound tick: at %v,%v, want %v,0 (no movement)", xs[0], ys[0], float64(e2eP1X))
	}
	if xs[1] != e2eP1X+3 || ys[1] != 2 {
		t.Errorf("free tick: at %v,%v, want %v,2", xs[1], ys[1], float64(e2eP1X+3))
	}
}
