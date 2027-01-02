package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// A fighter asserting skipRoundDisplay and skipFightDisplay (as Ikemen GO's data/training.zss does before the fight)
// has the fight start as soon as the intros are done: with start.waittime 30, ctrl.time 50 and a call of 60, RoundState 2
// comes at tick 32 instead of 141.
func TestRoundRunner_AFighterSkippingTheCallsStartsTheFightSooner(t *testing.T) {
	skipping := hurtProgram()
	skipping.States[-2] = cns.StateDef{Number: -2, Controllers: []cns.Controller{
		ctrlWith("AssertSpecial", "1", map[string]string{"flag": "skiprounddisplay"}),
		ctrlWith("AssertSpecial", "1", map[string]string{"flag": "skipfightdisplay"}),
	}}
	starts := [2]match.FighterState{
		{Side: match.SideP1, Position: match.Position{X: -100}, Facing: match.FacingRight, Health: 1000},
		{Side: match.SideP2, Position: match.Position{X: 100}, Facing: match.FacingLeft, Health: 1000},
	}
	timings := round.Timings{StartWaitTime: 30, CtrlTime: 50, CallTime: 60, OverWaitTime: 45, OverWinTime: 45, OverTime: 210}
	for name, programs := range map[string][2]FighterProgram{"skipping": {skipping, hurtProgram()}, "not skipping": {hurtProgram(), hurtProgram()}} {
		r, err := NewRoundRunner(programs, starts, 99*60, timings, 1)
		if err != nil {
			t.Fatal(err)
		}
		fight := 0
		for tick := 1; tick <= 200 && fight == 0; tick++ {
			if err := r.Step([2]input.TickInput{}, TickConfig{Bounds: testBounds(), ComboWindow: 60}); err != nil {
				t.Fatal(err)
			}
			if r.Clock.State() == 2 {
				fight = tick
			}
		}
		want := 141
		if name == "skipping" {
			want = 32
		}
		if fight != want {
			t.Errorf("%s: RoundState 2 at tick %d, want %d", name, fight, want)
		}
	}
}

// The team runner gives the clock what the fighters skip, as the one-on-one runner does: a 2 against 2 whose leader skips
// both calls has its fight at tick 32 as well.
func TestTeamRunner_AFighterSkippingTheCallsStartsTheFightSooner(t *testing.T) {
	skipping := hurtProgram()
	skipping.States[-2] = cns.StateDef{Number: -2, Controllers: []cns.Controller{
		ctrlWith("AssertSpecial", "1", map[string]string{"flag": "skiprounddisplay"}),
		ctrlWith("AssertSpecial", "1", map[string]string{"flag": "skipfightdisplay"}),
	}}
	member := func(prog FighterProgram, x float64, facing match.Facing) TeamMember {
		return TeamMember{Program: prog, Start: match.FighterState{Position: match.Position{X: x}, Facing: facing, Health: 1000}}
	}
	timings := round.Timings{StartWaitTime: 30, CtrlTime: 50, CallTime: 60, OverWaitTime: 45, OverWinTime: 45, OverTime: 210}
	for name, leader := range map[string]FighterProgram{"skipping": skipping, "not skipping": hurtProgram()} {
		sides := [2]TeamSetup{
			{Team: match.Team{Mode: match.TeamSimul, Size: 2}, Members: []TeamMember{member(leader, -100, match.FacingRight), member(hurtProgram(), -110, match.FacingRight)}},
			{Team: match.Team{Mode: match.TeamSimul, Size: 2}, Members: []TeamMember{member(hurtProgram(), 100, match.FacingLeft), member(hurtProgram(), 110, match.FacingLeft)}},
		}
		r, err := NewTeamRunner(sides, match.DefaultTeamOptions(), 99*60, timings, 1)
		if err != nil {
			t.Fatal(err)
		}
		fight := 0
		for tick := 1; tick <= 200 && fight == 0; tick++ {
			var in [match.MaxPlayers]input.TickInput
			if err := r.Step(in, TickConfig{Bounds: testBounds(), ComboWindow: 60}); err != nil {
				t.Fatal(err)
			}
			if r.Clock.State() == 2 {
				fight = tick
			}
		}
		want := 141
		if name == "skipping" {
			want = 32
		}
		if fight != want {
			t.Errorf("%s: RoundState 2 at tick %d, want %d", name, fight, want)
		}
	}
}
