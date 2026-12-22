package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// p2facing = -1 turns the defender to face the attacker's way
// (char.go:12194-12206): the turn is in the match state the tick returns,
// so the next tick starts from it. A synthetic pair: the real kfm only
// uses p2facing = 1, which the defender's own autoturn hides.
func TestTick_P2FacingTurnReachesTheMatchState(t *testing.T) {
	hit := ctrl("HitDef", "damage", "30", "attr", "S, NA", "p2facing", "-1")
	attacker := hitProgram()
	def := attacker.States[0]
	def.Controllers = stateWith(hit)[0].Controllers
	attacker.States[0] = def
	fighters := [2]match.FighterState{
		match.SideP1: {Facing: match.FacingRight, Health: 1000},
		match.SideP2: {Position: match.Position{X: 3}, Facing: match.FacingLeft, Health: 1000},
	}
	result := tickPair(t, [2]FighterProgram{attacker, hurtProgram()}, fighters, 0)
	// The hit lands; its damage is taken in P2's next action (char.go:12612-12617).
	if !result.Fighters[match.SideP2].Context.GetHit.Active {
		t.Fatal("P2 was not hit")
	}
	if got := result.State.Fighters[match.SideP2].Facing; got != match.FacingRight {
		t.Errorf("P2 facing in the match state = %v, want right (p2facing = -1)", got)
	}
}
