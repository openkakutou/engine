package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// dialogueTeam is a Simul match of two against two, slot 3 on standby when asked, each named after its slot.
func dialogueTeam(standby bool) []dialoguePlayer {
	players := make([]dialoguePlayer, match.MaxPlayers)
	for slot, name := range []string{"Ann", "Bob", "Cid", "Dan"} {
		rt := &FighterRuntime{Context: evaluator.Context{Name: name}}
		rt.Context.Team.Mode, rt.Context.Team.Size, rt.Context.Team.Slot = match.TeamSimul, 2, slot
		players[slot] = dialoguePlayer{
			present: true, standby: standby && slot == 3,
			program: &FighterProgram{Name: name}, runtime: rt, state: &match.FighterState{Side: match.SideOfSlot(slot)},
		}
	}
	return players
}

// The players a tag names, as dialogueRedirection reads them (v1.0.0, motif.go:3992-4043).
func TestDialogueSlot_NamesThePlayersOfATeamMatch(t *testing.T) {
	for _, c := range []struct {
		redirection string
		speaker     int
		standby     bool
		want        int
	}{
		{"self", 2, false, 2},
		{"SELF", 2, false, 2},
		{"playerno(4)", 0, false, 3},
		{"playerno(5)", 0, false, -1},
		{"playerno(0)", 0, false, -1},
		{"partner", 0, false, 2},
		{"partner(0)", 2, false, 0},
		{"partner(1)", 0, false, -1},
		{"partnername(cid)", 0, false, 2},
		{"partnername(Bob)", 0, false, -1},
		{"enemy", 2, false, 1},
		{"enemy(1)", 0, false, 3},
		{"enemy(1)", 0, true, -1},
		{"enemy(-1)", 0, false, -1},
		{"enemyname(DAN)", 0, false, 3},
		{"enemyname(Ann)", 0, false, -1},
		{"somebody", 0, false, -1},
		{"", 0, false, -1},
	} {
		if got := dialogueSlot(c.redirection, c.speaker, dialogueTeam(c.standby)); got != c.want {
			t.Errorf("%q from slot %d (standby %v) = %d, want %d", c.redirection, c.speaker, c.standby, got, c.want)
		}
	}
}
