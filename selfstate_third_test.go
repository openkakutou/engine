package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/match"
)

// v1.0.0, bytecode.go:5243-5247, char.go:6762-6772: a SelfState with a readplayerid runs the states of that player,
// whichever it is: a teammate that is neither the fighter nor its P2 in a team match gives its own file.
func TestTickTeams_SelfStateOfAThirdPlayer_RunsItsStates(t *testing.T) {
	runner := bodyProgram()
	runner.States[0] = cns.StateDef{Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{
		ctrlWith("SelfState", "Time = 1", map[string]string{"value": "400", "readplayerid": "partner, ID"}),
	}}
	partner := bodyProgram()
	partner.States[400] = standing(400, recordVar("5", "1"))
	enemy := bodyProgram()
	enemy.States[400] = standing(400, recordVar("6", "1"))
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {runner, at(0, match.FacingRight)},
		1: {enemy, at(100, match.FacingLeft)},
		2: {partner, at(-400, match.FacingRight)},
		3: {bodyProgram(), at(400, match.FacingLeft)},
	})
	teamTicks(t, m, 3)
	ctx := m.Runtimes[0].Context
	if ctx.StateNo != 400 || !ctx.InOpponentStates {
		t.Fatalf("state %d, in the states of another %v, want 400, true", ctx.StateNo, ctx.InOpponentStates)
	}
	if ctx.Vars[5] != 1 || ctx.Vars[6] != 0 {
		t.Errorf("var(5), var(6) = %v, %v, want 1, 0 (state 400 of the partner ran, not the one of the P2)", ctx.Vars[5], ctx.Vars[6])
	}
}
