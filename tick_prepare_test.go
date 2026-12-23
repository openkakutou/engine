package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// Ikemen GO makes every fighter's walk, jump, crouch and guard before any of
// them acts (actionPrepare, char.go:12279-12345, called for all from
// charList.action, char.go:14072-14078): the state number, the previous one
// and the time of the change are already the new state's when the first to act
// reads the other, though the state is entered when its own turn comes
// (stateChange1 now, stateChange2 later, char.go:6811-6815, 6943). Recorded in
// Blanka against Kung Fu Man, tick 350: P2 presses up, and Blanka's
// var(9) = enemynear,Time reads 0, not the 123 of the tick before.
func TestTick_TheFighterThatActsFirstSeesTheOthersKeyChangeOfState(t *testing.T) {
	reader := FighterProgram{States: map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{
		ctrlWith("VarSet", "1", map[string]string{"var(0)": "P2StateNo"}),
		ctrlWith("VarSet", "1", map[string]string{"var(1)": "P2,Time"}),
		ctrlWith("VarSet", "1", map[string]string{"var(2)": "P2,PrevStateNo"}),
		ctrlWith("VarSet", "1", map[string]string{"var(3)": "P2,Vel X"}),
	}}}, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}}}
	listener := FighterProgram{States: map[int]cns.StateDef{
		0:  {Number: 0, Type: cns.StateTypeStanding, Ctrl: true},
		10: {Number: 10, Type: cns.StateTypeCrouching},
	}, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}}}
	state, progs, rts := projMatch(t, reader, 100)
	progs[1] = listener
	rt2, err := listener.NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt2
	first, err := Tick(*state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	if first.Fighters[match.SideP1].Context.Vars[1] != 0 {
		t.Fatalf("on the first tick P1 read the other's time %d, want 0", first.Fighters[match.SideP1].Context.Vars[1])
	}
	first.Fighters[match.SideP2].Context.Velocity.X = 3
	first.State.Fighters[match.SideP2].Velocity.X = 3
	res, err := Tick(first.State, progs, first.Fighters, [2]input.TickInput{{}, {Down: true}}, TickConfig{Bounds: testBounds(), Tick: 2, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	vars := res.Fighters[match.SideP1].Context.Vars
	if vars[0] != 10 || vars[1] != 0 || vars[2] != 0 || vars[3] != 0 {
		t.Errorf("P1 read the other's state %d, time %d, previous state %d, velocity %d; want 10, 0, 0, 0 (it crouches on the second tick, after a tick in state 0, and the crouch stops it, char.go:12322-12324)", vars[0], vars[1], vars[2], vars[3])
	}
}
