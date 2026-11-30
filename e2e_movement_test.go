package engine

import (
	"slices"
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// scenarioWalkThenJump: from standing, holding forward enters walk (20) and
// moves 2.4 per tick (velocity.walk.fwd, kfm.cns:53; common1.cns.zss:75-79);
// releasing returns to state 0; holding up runs jump start (40,
// common1.cns:144, zss:92), jump up (50, common1.cns:233, zss:145) and
// landing (52, common1.cns:267-297, zss:163-178; Ikemen GO char.go:12584-12590
// for the landing) back to state 0 with control. It returns the match and the distinct
// consecutive states P1 went through, starting with its initial state, and
// whether P1 was above the ground (Y > 0) while in state 50.
func scenarioWalkThenJump(t *testing.T, defPath string) (m *e2eMatch, states []int, walked float64, airborne bool) {
	m = newE2EMatch(t, loadReferenceProgram(t, defPath))
	initial, _, _ := m.p1()
	states = []int{initial}
	record := func(in input.TickInput) {
		t.Helper()
		if err := m.step(in); err != nil {
			t.Fatal(err)
		}
		no, pos, _ := m.p1()
		if no == 50 && pos.Y > 0 {
			airborne = true
		}
		if len(states) == 0 || states[len(states)-1] != no {
			states = append(states, no)
		}
	}
	_, start, _ := m.p1()
	for range 10 {
		record(input.TickInput{Right: true})
	}
	_, end, _ := m.p1()
	walked = end.X - start.X
	for range 5 {
		record(input.TickInput{})
	}
	record(input.TickInput{Up: true})
	for range 120 {
		record(input.TickInput{})
	}
	return m, states, walked, airborne
}

func TestE2E_WalkThenJump_GoesThroughCommon1StatesAndRegainsControl(t *testing.T) {
	tests := []struct{ name, def string }{
		{"common1.cns", kfmCnsDef},
		{"common1.cns.zss", kfmZssDef},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, states, walked, airborne := scenarioWalkThenJump(t, tt.def)
			want := []int{0, 20, 0, 40, 50, 52, 0}
			if !slices.Equal(states, want) {
				t.Errorf("states = %v, want %v", states, want)
			}
			// The tick that enters 20 already moves, so 10 ticks make 10 * 2.4.
			if !approx(walked, 24) {
				t.Errorf("walked %v over 10 ticks, want 24", walked)
			}
			ctx := m.runtimes[match.SideP1].Context
			if !airborne || !ctx.Ctrl || m.state.Fighters[match.SideP1].Position.Y != 0 {
				t.Errorf("airborne %v, ctrl %v, Y %v, want airborne in state 50 then control on the ground", airborne, ctx.Ctrl, m.state.Fighters[match.SideP1].Position.Y)
			}
		})
	}
}
