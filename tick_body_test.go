package engine

import (
	"strings"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// A Width controller's widths hold until its fighter's next action ends (v1.0.0, char.go:
// 11997-12015): the fighter that acts first reads the other with the widths of the tick before.
func TestTick_AFighterThatActsFirstReadsTheOtherWithLastTicksWidth(t *testing.T) {
	consts, err := evaluator.ParseConstants(strings.NewReader("[Size]\nground.front = 16\nground.back = 15\n"))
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
	for tick, want := range []int{68, 58, 58} {
		if got := all[tick].Fighters[match.SideP1].Context.Vars[0]; got != want {
			t.Errorf("tick %d: P2BodyDist X read %d, want %d (100 apart, 16 of front width each, 10 more from the Width)", tick+1, got, want)
		}
	}
}

// widthMatch is a fighter that, at its state's first tick only, writes a Width of 20 in front, against one
// 34 away: their boxes of 16 overlap only while the Width holds.
func widthMatch(t *testing.T) (*match.MatchState, [2]FighterProgram, [2]FighterRuntime) {
	t.Helper()
	prog := pushProgram()
	prog.States = map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, Controllers: []cns.Controller{
		ctrlWith("Width", "Time = 0", map[string]string{"player": "20, 0"}),
	}}}
	progs := [2]FighterProgram{prog, pushProgram()}
	state := &match.MatchState{Fighters: [2]match.FighterState{
		{Side: match.SideP1, Health: 1000, Facing: match.FacingRight},
		{Side: match.SideP2, Health: 1000, Facing: match.FacingLeft, Position: match.Position{X: 34}},
	}}
	var rts [2]FighterRuntime
	for i := range rts {
		rt, err := progs[i].NewRuntime(state.Fighters[i])
		if err != nil {
			t.Fatal(err)
		}
		rts[i] = rt
	}
	return state, progs, rts
}

// A tick played again from the state kept before it reads the body kept from the tick before: the two
// plays give the same fighters.
func TestTick_PlayedAgainFromAKeptState_HasTheBodyOfTheTickBefore(t *testing.T) {
	state, progs, rts := widthMatch(t)
	first, err := Tick(*state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	kept := first.Fighters
	if got := kept[0].Context.Body.Width; got != [2]float64{20, 0} {
		t.Fatalf("width kept after the tick = %v, want 20, 0", got)
	}
	play := func() [2]FighterRuntime {
		res, err := Tick(first.State, progs, kept, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 2, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		return res.Fighters
	}
	once, again := play(), play()
	if once[0].Context.Body != again[0].Context.Body || once[0].Context.Position != again[0].Context.Position || once[1].Context.Position != again[1].Context.Position {
		t.Errorf("played again: %+v at %v, first %+v at %v", again[0].Context.Body, again[0].Context.Position, once[0].Context.Body, once[0].Context.Position)
	}
	if kept[0].Context.Body.Width != [2]float64{20, 0} || once[0].Context.Body.Width != [2]float64{} {
		t.Errorf("kept width %v, after the next tick %v, want 20, 0 and none", kept[0].Context.Body.Width, once[0].Context.Body.Width)
	}
}

// A fighter that lands keeps its body in the air for that tick, and has the standing one after its next
// action (v1.0.0, char.go:11997-12015: the box is settled before posUpdate and the landing).
func TestTick_AFighterThatLands_KeepsItsBodyInTheAirForTheTick(t *testing.T) {
	prog := pushProgram()
	prog.States = map[int]cns.StateDef{
		0:  {Number: 0, Type: cns.StateTypeStanding},
		50: {Number: 50, Type: cns.StateTypeAir, Physics: cns.PhysicsAir},
		52: {Number: 52, Type: cns.StateTypeStanding},
	}
	state, progs, rts := projMatch(t, prog, 300)
	rts[0].Context.StateNo, rts[0].Context.StateType, rts[0].Context.Physics = 50, 'A', 'A'
	state.Fighters[0].StateNo = 50
	state.Fighters[0].Position.Y, state.Fighters[0].Velocity.Y = 1, -5
	rts[0].Context.FighterState = state.Fighters[0]
	_, all := runProj(t, state, progs, rts, 2)
	landed, after := all[0].Fighters[0].Context, all[1].Fighters[0].Context
	if landed.StateType == 'A' || landed.Body.StateType != 'A' {
		t.Errorf("landing tick: state type %c, body %c, want landed with the body in the air", landed.StateType, landed.Body.StateType)
	}
	if after.Body.StateType != 'S' {
		t.Errorf("next tick: body %c, want the standing one", after.Body.StateType)
	}
}

// A pause settles the body of the fighter it holds, unless it is in a hit pause too (v1.0.0, char.go:
// 11997-11999: only hitPause() is asked).
func TestTickOrFreeze_AFighterHeldByAPause_HasItsBodySettled(t *testing.T) {
	for hitPause, want := range map[int]byte{0: 'S', 3: 'A'} {
		state, progs, rts := projMatch(t, pushProgram(), 300)
		state.PauseTime = 5
		rts[0].Context.Body.StateType, rts[0].HitPause = 'A', hitPause
		res, err := Tick(*state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		if got := res.Fighters[0].Context.Body.StateType; got != want {
			t.Errorf("hit pause %d: body %c, want %c", hitPause, got, want)
		}
	}
}
