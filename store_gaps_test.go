package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// A Pause and a SuperPause of one tick both start, the second running first (sys.pausetimebuffer and
// supertimebuffer, v1.0.0, char.go:9150-9195, system.go:2833-2853; the match athena-98-vs-ant-man of the store, tick
// 958).
func TestTick_APauseAndASuperPauseOfOneTickBothRun(t *testing.T) {
	prog := hurtProgramWith(ctrlWith("Pause", "Time = 0", map[string]string{"time": "3"}), ctrlWith("SuperPause", "Time = 0", map[string]string{"time": "2", "darken": "0"}))
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {prog, at(0, match.FacingRight)}, 1: {hurtProgram(), at(300, match.FacingLeft)},
		2: {hurtProgram(), at(-900, match.FacingRight)}, 3: {hurtProgram(), at(900, match.FacingLeft)},
	})
	var held int
	for tick := 1; tick < 12; tick++ {
		before := m.Runtimes[1].Context.Time
		tickTeams(t, m, tick, noInput)
		if m.Runtimes[1].Context.Time == before {
			held++
		}
	}
	if held != 5 {
		t.Errorf("the others are held for %d ticks, want 5", held)
	}
}
