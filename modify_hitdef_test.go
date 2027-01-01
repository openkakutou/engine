package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/statemachine"
)

// A ModifyHitDef after the HitDef, in the same turn, changes the hit that lands in that very tick (the hits come after the
// turns, and read the HitDef as the turn left it).
func TestTick_ModifyHitDefInTheTurnOfTheHitDef_ChangesTheHit(t *testing.T) {
	modify := ctrlWith("ModifyHitDef", "1", map[string]string{"damage": "10"})
	state, progs, rts := projMatch(t, timedHitProgram("Time = 0", map[string]string{"damage": "30"}, modify), 20)
	res, _ := runProj(t, state, progs, rts, 2) // the life is taken from the tick after the hit
	if got := res.State.Fighters[match.SideP2].Health; got != 990 {
		t.Errorf("life %d after the hit, want 990 (damage 10, not the 30 of the HitDef)", got)
	}
}

// A ModifyHitDef of a later tick changes the HitDef armed by an earlier one, which has not hit yet.
func TestTick_ModifyHitDefOfALaterTick_ChangesTheHitDefArmed(t *testing.T) {
	modify := ctrlWith("ModifyHitDef", "Time = 1", map[string]string{"damage": "10"})
	state, progs, rts := projMatch(t, timedHitProgram("Time = 0", map[string]string{"damage": "30"}, modify), 300)
	s := *state
	var res TickResult
	for tick := 1; tick <= 3; tick++ {
		if tick == 2 { // P2 walks into the reach of the HitDef between the ticks
			rts[1].Context.Position.X = 20
			s.Fighters[1].Position.X = 20
		}
		var err error
		res, err = Tick(s, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		s, rts = res.State, res.Fighters
		if tick == 1 && s.Fighters[match.SideP2].Health != 1000 {
			t.Fatal("P2 was hit at the first tick: the test proves nothing")
		}
	}
	if got := s.Fighters[match.SideP2].Health; got != 990 {
		t.Errorf("life %d after the hit, want 990", got)
	}
}

// reversalOf is the reversal of P1 with the parameters given, against the HitDef of P2 on it, and plays it after the
// changes asked of the reverser.
func reversalOf(t *testing.T, params map[string]string, changes ...map[string]string) *FighterRuntime {
	t.Helper()
	attr, err := evaluator.ParseAttr("SA, NA", false)
	if err != nil {
		t.Fatal(err)
	}
	hitAttr, err := evaluator.ParseAttr("S, NA", true)
	if err != nil {
		t.Fatal(err)
	}
	frame := air.Frame{Time: -1, Clsn1: []air.ClsnBox{{Left: -10, Top: -60, Right: 40, Bottom: 0}}}
	var programs [match.MaxPlayers]FighterProgram
	var runtimes [match.MaxPlayers]FighterRuntime
	var frames [match.MaxPlayers]air.Frame
	prog := FighterProgram{States: idleStates(), Animations: []air.Animation{{Number: 0, Frames: []air.Frame{frame}}}}
	programs[0], programs[1] = prog, prog
	runtimes[0], err = prog.NewRuntime(match.FighterState{Position: match.Position{X: 0}, Facing: match.FacingRight, Health: 1000})
	if err != nil {
		t.Fatal(err)
	}
	runtimes[1], err = prog.NewRuntime(match.FighterState{Side: match.SideP2, Position: match.Position{X: 20}, Facing: match.FacingLeft, Health: 1000})
	if err != nil {
		t.Fatal(err)
	}
	frames[0], frames[1] = frame, frame
	rev := &runtimes[0].Context
	setReversalDef(rev, attr, params)
	for _, written := range changes {
		if _, err := statemachine.ApplyController(cns.Controller{Type: "ModifyReversalDef", Parameters: written}, rev, nil); err != nil {
			t.Fatal(err)
		}
	}
	att := &runtimes[1]
	att.Context.MoveType, att.Context.Ctrl = 'A', true
	setHitDef(&att.Context, hitAttr, nil)
	att.hitActive = true
	state, err := match.NewTeamState(1, 0, [2]match.Team{{Mode: match.TeamSingle, Size: 1}, {Mode: match.TeamSingle, Size: 1}}, runtimes[0].Context.FighterState, runtimes[1].Context.FighterState)
	if err != nil {
		t.Fatal(err)
	}
	reverseIn(state, &frames, &programs, &runtimes, 1)
	return &runtimes[0]
}

// A ModifyReversalDef writes on the ReversalDef that lands: its power, and the part of it left out stays.
func TestReverse_ChangedReversalDef_LandsWithWhatWasWritten(t *testing.T) {
	got := reversalOf(t, map[string]string{"getpower": "30, 10"}, map[string]string{"getpower": "50"})
	if p := got.Context.PendingHitPower; p != 50 {
		t.Errorf("the reverser's power %d, want 50", p)
	}
	if got.Context.Reversal()["getpower"] != "50, 10" {
		t.Errorf("getpower written %q, want 50, 10", got.Context.Reversal()["getpower"])
	}
}

// What it filled from its damage is not filled again when a ModifyReversalDef changes the damage.
func TestReverse_ChangedReversalDef_IsNotFilledAgain(t *testing.T) {
	got := reversalOf(t, map[string]string{"damage": "23"}, map[string]string{"damage": "100"})
	if p := got.Context.PendingHitPower; p != 16 {
		t.Errorf("the reverser's power %d, want 16 (from the damage of 23 it was made with, not 70 from 100)", p)
	}
}
