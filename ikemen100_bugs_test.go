package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// TickConfig.Ikemen100Bugs is read by each fighter of a team match and by a helper in the tick it is made; it is off
// unless the host asks for it.
func TestTickTeams_Ikemen100Bugs_ReachesEveryFighterAndHelper(t *testing.T) {
	for _, asked := range []bool{false, true} {
		m := newTeamMatch(t, simul2v2, map[int]teamSlot{
			0: {spawnerProgram(nil), at(0, match.FacingRight)},
			1: {bodyProgram(), at(300, match.FacingLeft)},
			2: {bodyProgram(), at(-300, match.FacingRight)},
			3: {bodyProgram(), at(400, match.FacingLeft)},
		})
		_, err := TickTeams(m, &[match.MaxPlayers]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60, Ikemen100Bugs: asked})
		if err != nil {
			t.Fatal(err)
		}
		for slot := range 4 {
			if got := m.Runtimes[slot].Context.Ikemen100Bugs; got != asked {
				t.Errorf("asked %v: P%d has %v", asked, slot+1, got)
			}
		}
		helpers := m.Runtimes[0].Helpers
		if len(helpers) != 1 || helpers[0].Context.Ikemen100Bugs != asked {
			t.Errorf("asked %v: the helper made in the tick does not have it", asked)
		}
	}
}
