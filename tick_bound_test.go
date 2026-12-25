package engine

import (
	"testing"

	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/character/zss"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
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

// char.go:14905-14918: a fighter bound to a helper that was pushed is put back at its place from it.
func TestTick_AFighterBoundToAPushedHelperFollowsIt(t *testing.T) {
	maker := pushProgram(ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "50", "pos": "40, 0"}))
	maker.States[50] = cns.StateDef{Number: 50, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeAttack, Controllers: []cns.Controller{
		ctrlWith("PlayerPush", "Time = 3", map[string]string{"value": "1"}),
		ctrlWith("HitDef", "Time = 0", map[string]string{"attr": "S, NA"}),
		ctrlWith("TargetBind", "Time = 1", map[string]string{"time": "50", "pos": "100, 0"}),
	}}
	maker.Animations[0].Frames[0].Clsn1 = pushBody.Clsn2
	near, held := pushProgram(), pushProgram(ctrlWith("PlayerPush", "1", map[string]string{"value": "0"}))
	held.States[5000] = cns.StateDef{Number: 5000, Type: cns.StateTypeStanding, MoveType: "H"}
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {maker, at(-300, match.FacingRight)},
		1: {held, at(-240, match.FacingLeft)},
		2: {pushProgram(), at(-900, match.FacingRight)},
		3: {near, at(900, match.FacingLeft)},
	})
	teamTicks(t, m, 3)
	m.State.Fighters[3].Position.X = -250
	m.Runtimes[3].Context.Position.X = -250
	before := m.Runtimes[0].Helpers[0].Context.Position.X
	tickTeams(t, m, 4, noInput)
	helper, bound := m.Runtimes[0].Helpers[0].Context, m.Runtimes[1].Context
	if helper.Position.X == before || bound.Position.X != helper.Position.X+100 {
		t.Errorf("the helper pushed from %v to %v, the fighter it binds 100 ahead at %v", before, helper.Position.X, bound.Position.X)
	}
}
