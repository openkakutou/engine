package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/match"
)

// watcherProgram's state 0 copies its P2's state number plus 1000 into var(1)
// (so that a state number of 0 is told from a var left alone).
func watcherProgram() FighterProgram {
	p := bodyProgram()
	p.States[0] = cns.StateDef{Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{
		ctrlWith("VarSet", "1", map[string]string{"var(1)": "p2,stateno + 1000"}),
	}}
	return p
}

// leaverProgram leaves state 0 for state 100 on its first tick.
func leaverProgram() FighterProgram {
	p := bodyProgram()
	p.States[0] = cns.StateDef{Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{
		ctrlWith("ChangeState", "1", map[string]string{"value": "100"}),
	}}
	p.States[100] = cns.StateDef{Number: 100, Type: cns.StateTypeStanding, Ctrl: true}
	p.Animations = append(p.Animations, air.Animation{Number: 100, Frames: []air.Frame{pushBody}})
	return p
}

// Ikemen GO gives the ids P1, P3, P2, P4 (initPlayerID, system.go:2235-2262)
// and runs equal priorities by id (updateRunOrder, char.go:14049-14057): in a
// Simul match P3 acts before P2, so it sees P2 as the previous tick left it,
// while P2 has acted by the time P4 would look.
func TestTickTeams_SimulOfFour_P3ActsBeforeP2AndSeesItsStateOfTheTickBefore(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {bodyProgram(), at(-300, match.FacingRight)},
		1: {leaverProgram(), at(0, match.FacingLeft)},
		2: {watcherProgram(), at(-200, match.FacingRight)},
		3: {bodyProgram(), at(300, match.FacingLeft)},
	})
	res := tickTeams(t, m, 1, noInput)
	if got := res.State.Fighters[1].StateNo; got != 100 {
		t.Fatalf("P2 state = %d, want 100 (it acts once)", got)
	}
	if got := m.Runtimes[2].Context.Vars[1]; got != 1000 {
		t.Errorf("P3 saw P2 in state %d, want 0 (P3 acts before P2)", got-1000)
	}
}
