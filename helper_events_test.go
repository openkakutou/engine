package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

func typesOf(events []evaluator.ControllerEvent) map[string]int {
	types := map[string]int{}
	for _, e := range events {
		types[e.Type]++
	}
	return types
}

// zoomingHelper is a player whose helper, attacking or not, zooms and leaves a trail each tick.
func zoomingHelper(moveType cns.MoveType) FighterProgram {
	prog := spawnerProgram(nil)
	s := prog.States[1000]
	s.MoveType = moveType
	s.Controllers = append(s.Controllers, ctrlWith("Zoom", "1", map[string]string{"scale": "2"}), ctrlWith("AfterImage", "1", nil))
	prog.States[1000] = s
	return prog
}

// Zoom.Run writes the zoom at once (v1.0.0, bytecode.go:11736-11741): whoever acts first, the player or its helper.
func TestTick_AHelpersEventsAreKeptWhenItActsBeforeItsPlayer(t *testing.T) {
	for name, moveType := range map[string]cns.MoveType{"after its player": cns.MoveTypeIdle, "before its player": cns.MoveTypeAttack} {
		t.Run(name, func(t *testing.T) {
			state, progs, rts := projMatch(t, zoomingHelper(moveType), 200)
			_, all := runProj(t, state, progs, rts, 2)
			for i, result := range all {
				if got := typesOf(result.Events[match.SideP1])["Zoom"]; got != 1 {
					t.Errorf("tick %d: %d Zoom events, want 1", i+1, got)
				}
			}
		})
	}
}

func TestTick_AHelpersEventsAreKeptWhenAPauseHoldsItsPlayer(t *testing.T) {
	state, progs, rts := projMatch(t, zoomingHelper(cns.MoveTypeAttack), 200)
	first, _ := runProj(t, state, progs, rts, 1)
	paused := first.State
	paused.PauseTime = 10
	first.Fighters[match.SideP1].Helpers[0].PauseMoveTime = 10
	result, _ := runProj(t, &paused, progs, first.Fighters, 1)
	if got := typesOf(result.Events[match.SideP1])["Zoom"]; got != 1 {
		t.Errorf("%d Zoom events, want 1", got)
	}
}

func TestTick_AHelpersAfterImageIsNotItsPlayers(t *testing.T) {
	state, progs, rts := projMatch(t, zoomingHelper(cns.MoveTypeIdle), 200)
	result, _ := runProj(t, state, progs, rts, 1)
	if got := typesOf(result.Events[match.SideP1])["AfterImage"]; got != 0 {
		t.Errorf("%d AfterImage events, want none", got)
	}
}
