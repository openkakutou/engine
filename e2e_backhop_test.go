package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// hopBackProgram is the back hop of Misc/Kung Fu Man (state 105 of its
// System.cns): it turns airborne at the second animation element, takes its
// gravity and its landing from "AnimElem = 2 > 0", written without a comma.
func hopBackProgram() FighterProgram {
	element2 := "AnimElem = 2 > 0"
	landed := "Vel Y > 0 && Pos Y >= 0"
	states := map[int]cns.StateDef{
		0: {Number: 0, Type: cns.StateTypeStanding, Anim: 0, Ctrl: true},
		105: {Number: 105, Type: cns.StateTypeStanding, MoveType: "I", Physics: "S", Anim: 105, Controllers: []cns.Controller{
			ctrlWith("StateTypeSet", "AnimElem = 2", map[string]string{"statetype": "A", "physics": "N"}),
			ctrlWith("VelSet", "AnimElem = 2", map[string]string{"x": "-3", "y": "-8"}),
			ctrlWith("VelAdd", element2, map[string]string{"y": ".58"}),
			ctrlWith("VelSet", element2+" && "+landed, map[string]string{"x": "0"}),
			ctrlWith("PosSet", element2+" && "+landed, map[string]string{"y": "0"}),
			ctrlWith("ChangeState", element2+" && "+landed, map[string]string{"value": "106"}),
		}},
		106: {Number: 106, Type: cns.StateTypeStanding, MoveType: "I", Physics: "S", Anim: 106, Controllers: []cns.Controller{
			ctrlWith("VelSet", "Time = 0", map[string]string{"y": "0"}),
			ctrlWith("PosSet", "Time = 0", map[string]string{"y": "0"}),
			ctrlWith("ChangeState", "!AnimTime", map[string]string{"value": "0", "ctrl": "1"}),
		}},
	}
	return FighterProgram{States: states, Animations: []air.Animation{
		{Number: 0, Frames: []air.Frame{{Time: -1}}},
		{Number: 105, Frames: []air.Frame{{Time: 3}, {Time: -1}}},
		{Number: 106, Frames: []air.Frame{{Time: 4}}},
	}}
}

// The hop leaves the floor at the second element, comes down on its gravity
// and lands in 106, then in 0 with control: it never goes through the floor
// (backlog item 103: it fell for ever).
func TestTick_ABackHopWhoseStatesReadAnimElemWithoutAComma_LandsAndEnds(t *testing.T) {
	progs := [2]FighterProgram{hopBackProgram(), hurtProgram()}
	p1 := match.FighterState{Side: match.SideP1, Position: match.Position{X: 0}, Facing: match.FacingRight, Health: 1000, StateNo: 105}
	p2 := match.FighterState{Side: match.SideP2, Position: match.Position{X: 900}, Facing: match.FacingLeft, Health: 1000}
	state, err := match.NewMatchState(1, 0, p1, p2)
	if err != nil {
		t.Fatal(err)
	}
	var rts [2]FighterRuntime
	for i, f := range []match.FighterState{p1, p2} {
		if rts[i], err = progs[i].NewRuntime(f); err != nil {
			t.Fatal(err)
		}
	}
	s := *state
	sawAir, landed := false, false
	var last match.FighterState
	for tick := 1; tick <= 120; tick++ {
		res, err := Tick(s, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		s, rts = res.State, res.Fighters
		last = s.Fighters[0]
		// The landing test runs before the move: one tick of speed under the
		// floor is the most the hop goes (a few units at its landing).
		if last.Position.Y < -10 {
			t.Fatalf("tick %d: below the floor, y = %v in state %d", tick, last.Position.Y, last.StateNo)
		}
		if (last.StateNo == 106 || last.StateNo == 0) && last.Position.Y != 0 {
			t.Fatalf("tick %d: state %d at y = %v, want the floor", tick, last.StateNo, last.Position.Y)
		}
		sawAir = sawAir || last.Position.Y > 0
		landed = landed || last.StateNo == 106
	}
	if !sawAir || !landed || last.StateNo != 0 || last.Position.Y != 0 {
		t.Errorf("after 120 ticks: left the floor %v, reached 106 %v, state %d at y %v; want true, true, 0 at y 0", sawAir, landed, last.StateNo, last.Position.Y)
	}
	if !rts[0].Context.Ctrl {
		t.Error("the fighter has no control after the hop")
	}
}

// stuckProgram is a fighter that goes into state 3000 at once and stays
// there in a hit state, as a character held in an opponent's custom state.
func stuckProgram() FighterProgram {
	return FighterProgram{States: map[int]cns.StateDef{
		5900: {Number: 5900, Type: cns.StateTypeStanding},
		0: {Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{
			ctrlWith("ChangeState", "1", map[string]string{"value": "3000"}),
		}},
		3000: {Number: 3000, Type: cns.StateTypeStanding, MoveType: "H"},
	}, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}}}
}

// system.go:3441-3466, 3541-3543: RoundState 4 waits for every fighter at
// rest, over.forcewintime (900 ticks) at most: a loser that never comes out
// of its hit state no longer holds the round for ever.
func TestRoundRunner_ALoserStuckInAHitState_StillReachesTheRoundEnd(t *testing.T) {
	progs := [2]FighterProgram{{States: map[int]cns.StateDef{
		5900: {Number: 5900, Type: cns.StateTypeStanding},
		0:    {Number: 0, Type: cns.StateTypeStanding, Ctrl: true},
	}, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}}}, stuckProgram()}
	starts := [2]match.FighterState{
		{Side: match.SideP1, Position: match.Position{X: -70}, Facing: match.FacingRight, Health: 1000},
		{Side: match.SideP2, Position: match.Position{X: 70}, Facing: match.FacingLeft, Health: 500},
	}
	timings := round.Timings{StartWaitTime: 5, CtrlTime: 5, OverWaitTime: 5, OverWinTime: 5, OverTime: 5}
	r, err := NewRoundRunner(progs, starts, 20, timings, 7)
	if err != nil {
		t.Fatal(err)
	}
	cfg := TickConfig{Bounds: testBounds()}
	decidedAt, overAt := 0, 0
	for tick := 1; tick <= 1500 && !r.Over; tick++ {
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
		if decidedAt == 0 && r.Decided.Outcome != round.OutcomeNone {
			decidedAt = tick
		}
		if r.Over {
			overAt = tick
		}
	}
	if !r.Over {
		t.Fatalf("the round is not over after 1500 ticks (decided at tick %d, clock state %d)", decidedAt, r.Clock.State())
	}
	if waited := overAt - decidedAt; waited < 900 || waited > 950 {
		t.Errorf("over %d ticks after the decision, want the 900 of over.forcewintime plus the short timings", waited)
	}
}
