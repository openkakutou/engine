package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/match"
)

// givenPalFX is a PalFX that player 1 gives to the fighter redirectid names.
func givenPalFX(redirect string) cns.Controller {
	return ctrlWith("PalFX", "1", map[string]string{"time": "5", "redirectid": redirect})
}

// A fighter held by a pause keeps the event another fighter gave it in the tick, as one that acts does.
func TestTick_EventGivenToAFighterHeldByAPause_IsKept(t *testing.T) {
	for name, redirect := range map[string]string{"a player": "enemy, ID", "a helper": "enemy, helper(5), ID"} {
		for held, pause := range map[string]bool{"acting": false, "held by a pause": true} {
			t.Run(name+" "+held, func(t *testing.T) {
				s := helperScenario(t, map[int]cns.StateDef{1000: standing(1000)}, givenPalFX(redirect))
				s.step()
				s.step()
				if pause {
					s.state.PauseTime = 10
					s.runtimes[match.SideP1].PauseMoveTime = 10
				}
				res := s.step()
				if got := typesOf(res.Events[match.SideP2])["PalFX"]; got != 1 {
					t.Errorf("%d PalFX events of player 2 in the tick, want 1", got)
				}
			})
		}
	}
}

// An AfterImage another fighter gives a helper is not reported with its player's, as the helper's own is not (handOnEvents):
// the game would put the trail on the player.
func TestTick_AfterImageGivenToAHelperIsNotItsPlayers(t *testing.T) {
	s := helperScenario(t, map[int]cns.StateDef{1000: standing(1000)},
		ctrlWith("AfterImage", "1", map[string]string{"time": "5", "redirectid": "enemy, helper(5), ID"}))
	s.step()
	s.step()
	res := s.step()
	if got := typesOf(res.Events[match.SideP2])["AfterImage"]; got != 0 {
		t.Errorf("%d AfterImage events of player 2, want none", got)
	}
}

// An event given to a helper that has already acted in the tick is reported like the others: a helper that attacks acts
// before the players.
func TestTick_EventGivenToAHelperThatHasActedIsKept(t *testing.T) {
	attacking := standing(1000)
	attacking.MoveType = cns.MoveTypeAttack
	s := helperScenario(t, map[int]cns.StateDef{1000: attacking}, givenPalFX("enemy, helper(5), ID"))
	s.step()
	s.step()
	res := s.step()
	if got := typesOf(res.Events[match.SideP2])["PalFX"]; got != 1 {
		t.Errorf("%d PalFX events of player 2 in the tick, want 1", got)
	}
}
