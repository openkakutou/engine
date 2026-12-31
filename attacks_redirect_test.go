package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/match"
)

// A projectile thrown for another joins the projectiles of its player in the tick, whether the one named acts after the
// runner or has acted (spawnProjectile, v1.0.0, char.go:7555-7571), thrown from where it stands.
func TestTick_ProjectileForAnother_IsThrownByTheOneNamedInTheTick(t *testing.T) {
	throw := namingTheEnemy("Projectile", map[string]string{"projid": "7", "projanim": "0", "offset": "9, 0"})
	for name, c := range map[string]struct {
		attacker, defender cns.Controller
		thrower, silent    match.Side
		from               float64
	}{
		// Player 2 stands at 5 facing left, player 1 at 0 facing right and moves 3 before player 2 acts.
		"named has not acted": {attacker: throw, thrower: match.SideP2, silent: match.SideP1, from: 5 - 9},
		"named has acted":     {defender: throw, thrower: match.SideP1, silent: match.SideP2, from: 3 + 9},
	} {
		t.Run(name, func(t *testing.T) {
			s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
				attacker[200] = standing(200)
				defender[0] = standing(0)
				if c.attacker.Type != "" {
					attacker[200] = standing(200, c.attacker)
				}
				if c.defender.Type != "" {
					defender[0] = standing(0, c.defender)
				}
			})
			s.step()
			made, silent := s.runtimes[c.thrower].Projectiles, s.runtimes[c.silent].Projectiles
			if len(made) != 1 || made[0].ID != 7 || len(silent) != 0 {
				t.Fatalf("%d projectiles for side %v and %d for side %v, want one of id 7 and none", len(made), c.thrower, len(silent), c.silent)
			}
			if got := made[0].Position.X; got != c.from {
				t.Errorf("thrown from %v, want %v: the place and the facing of the one named", got, c.from)
			}
		})
	}
}

// A HitDef given to another is the one named's, run in the states of the owner of its states: the player whose file it is
// in (hd.statePN = crun.stateOwner(), bytecode.go:7966-8000, char.go:831-844).
func TestTick_HitDefForAnother_IsRunInTheStatesTheOneNamedIsIn(t *testing.T) {
	giveHitDef := namingTheEnemy("HitDef", map[string]string{"attr": "S, NA", "damage": "9", "p2stateno": "7000"})
	for name, c := range map[string]struct {
		pull  bool
		owner int
	}{
		"in its own states":           {owner: 1},
		"in the states of the runner": {pull: true, owner: 0},
	} {
		t.Run(name, func(t *testing.T) {
			s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
				attacker[200] = standing(200, giveHitDef)
				attacker[300] = standing(300)
				if c.pull {
					attacker[200] = standing(200, changeStateOf("SelfState", "Time = 0", map[string]string{"value": "300", "readplayerid": "ID"}),
						ctrlWith("HitDef", "Time = 1", giveHitDef.Parameters))
				}
				defender[0] = standing(0)
			})
			s.step()
			s.step()
			rt := s.runtimes[match.SideP2]
			if rt.HitDef.Type != "HitDef" || rt.HitDef.Parameters["p2stateno"] != "7000" || rt.hitDefOwner != c.owner {
				t.Errorf("HitDef %q of owner %d, want one of p2stateno 7000 whose states are those of player %d", rt.HitDef.Type, rt.hitDefOwner, c.owner+1)
			}
			if got := s.runtimes[match.SideP1].HitDef.Type; got == "HitDef" && s.ctx(match.SideP1).HitDefAttr == 0 {
				t.Errorf("the runner holds a HitDef it did not give itself")
			}
		})
	}
}

// A helper is named: the HitDef is the helper's, and the projectile is its player's, thrown from where the helper stands.
func TestTick_AttacksForAnotherPlayersHelper_AreTheHelpersAndItsPlayers(t *testing.T) {
	s := helperScenario(t, map[int]cns.StateDef{1000: standing(1000)},
		ctrlWith("HitDef", "Time = 2", map[string]string{"attr": "S, NA", "damage": "9", "redirectid": "enemy, helper(5), ID"}),
		ctrlWith("Projectile", "Time = 2", map[string]string{"projid": "7", "projanim": "0", "redirectid": "enemy, helper(5), ID"}))
	for range 4 {
		s.step()
	}
	player, helper := s.runtimes[match.SideP2], s.runtimes[match.SideP2].Helpers[0]
	if helper.HitDef.Type != "HitDef" || player.HitDef.Type != "" {
		t.Errorf("HitDef %q for the helper and %q for its player, want the helper's alone", helper.HitDef.Type, player.HitDef.Type)
	}
	if len(player.Projectiles) != 1 || player.Projectiles[0].ID != 7 || player.Projectiles[0].Position.X != helper.Context.Position.X {
		t.Errorf("projectiles %v, want one of id 7 where the helper stands (%v)", player.Projectiles, helper.Context.Position.X)
	}
}
