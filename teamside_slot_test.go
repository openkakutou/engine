package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// The slot of a fighter is its player's, whatever its teamside (playerNo against teamside, v1.0.0): in a one-on-one match a
// fighter that a ModifyPlayer made neutral (teamside = 0) or sent to the other team (teamside = 2) still acts for its own
// slot, for its SuperPause and its effect, its helper, its projectile, its HitDef and what it does to its targets. The
// teamside is changed back at the end of the turn, as the match goes on only while each fighter has an enemy.
func TestTick_AFighterOfAnotherTeamside_ActsForItsOwnSlot(t *testing.T) {
	for name, teamside := range map[string]string{"neutral": "0", "the other team": "2"} {
		t.Run(name, func(t *testing.T) {
			change := func(side string, trigger string) cns.Controller {
				return ctrlWith("ModifyPlayer", trigger, map[string]string{"teamside": side})
			}
			s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
				attacking := standing(200,
					change(teamside, "Time = 0"),
					ctrlWith("SuperPause", "Time = 0", map[string]string{"time": "2", "anim": "30"}),
					ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000", "pos": "-60, 0"}),
					ctrlWith("Projectile", "Time = 0", map[string]string{"projid": "7", "projanim": "0", "offset": "-60, 0"}),
					ctrlWith("HitDef", "Time = 0", map[string]string{"attr": "S, NA", "damage": "9", "teamside": "1"}),
					change("1", "Time = 0"),
					change(teamside, "Time = 1"),
					ctrlWith("TargetLifeAdd", "Time = 1", map[string]string{"value": "-5"}),
					change("1", "Time = 1"))
				attacking.MoveType, attacking.Anim = cns.MoveTypeAttack, 200
				attacker[200] = attacking
				attacker[1000] = standing(1000)
			})
			for range 6 {
				s.step()
			}
			player := s.runtimes[match.SideP1]
			if len(player.Explods) != 1 || len(player.Helpers) != 1 || len(player.Projectiles) == 0 {
				t.Errorf("explods %d, helpers %d, projectiles %d of player 1, want the effect of its SuperPause, its helper and its projectile", len(player.Explods), len(player.Helpers), len(player.Projectiles))
			}
			enemy := s.runtimes[match.SideP2]
			if len(enemy.Explods) != 0 || len(enemy.Helpers) != 0 || len(enemy.Projectiles) != 0 {
				t.Errorf("player 2 has %d explods, %d helpers, %d projectiles, want none", len(enemy.Explods), len(enemy.Helpers), len(enemy.Projectiles))
			}
			if got := s.state.Fighters[match.SideP2].Health; got >= 991 {
				t.Errorf("player 2 has %d life, want it hit for 9 and then touched by the TargetLifeAdd of its attacker", got)
			}
		})
	}
}

// A fighter has the slot of its place in the team, not the side its teamside gives: -1 for a neutral one.
func TestContext_SelfSlot_IsTheSlotOfItsTeamPlaceWhateverItsSide(t *testing.T) {
	ctx := evaluator.Context{Team: evaluator.TeamInfo{Slot: 1, Size: 1}}
	ctx.Side = -1
	if got := ctx.SelfSlot(); got != 1 {
		t.Errorf("slot of a neutral fighter in slot 1 = %d, want 1", got)
	}
	ctx.Side = match.SideP1
	if got := ctx.SelfSlot(); got != 1 {
		t.Errorf("slot of a fighter of the other team in slot 1 = %d, want 1", got)
	}
}

// The combo of a landed hit counts for the teamside of its HitDef, not for the slot of its attacker (addComboHits(hd.teamside,
// hd.numhits), v1.0.0, char.go:11454): none for teamside = 0, the other team's for teamside = 2.
func TestTick_AHitDefsComboCountsForItsTeamside(t *testing.T) {
	for name, c := range map[string]struct {
		teamside string
		combo    [2]int // the combo each player reads
	}{
		"the own team": {teamside: "1", combo: [2]int{1, 0}},
		"neutral":      {teamside: "0", combo: [2]int{0, 0}},
		"the other":    {teamside: "2", combo: [2]int{0, 1}},
	} {
		t.Run(name, func(t *testing.T) {
			s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
				attacking := standing(200, ctrlWith("HitDef", "Time = 0", map[string]string{"attr": "S, NA", "damage": "9", "teamside": c.teamside, "affectteam": "B"}))
				attacking.MoveType, attacking.Anim = cns.MoveTypeAttack, 200
				attacker[200] = attacking
			})
			s.step()
			got := [2]int{s.ctx(match.SideP1).ComboCount, s.ctx(match.SideP2).ComboCount}
			if s.ctx(match.SideP2).MoveType != 'H' {
				t.Fatal("the hit did not land")
			}
			if got != c.combo {
				t.Errorf("combo counts %v, want %v", got, c.combo)
			}
		})
	}
}
