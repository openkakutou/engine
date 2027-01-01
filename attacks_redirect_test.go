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
			if armedType(&rt) != "HitDef" || writtenHitDef(&rt)["p2stateno"] != "7000" || rt.Context.HitDef.Owner != c.owner {
				t.Errorf("HitDef %q of owner %d, want one of p2stateno 7000 whose states are those of player %d", armedType(&rt), rt.Context.HitDef.Owner, c.owner+1)
			}
			if got := armedType(&s.runtimes[match.SideP1]); got != "" {
				t.Errorf("the runner holds a HitDef of type %q after giving it to another, want none", got)
			}
		})
	}
}

// A helper is named: the HitDef is the helper's, and the projectile is its player's, thrown from where the helper stands.
func TestTick_AttacksForAnotherPlayersHelper_AreTheHelpersAndItsPlayers(t *testing.T) {
	s := helperScenarioAt(t, "30, 0", map[int]cns.StateDef{1000: standing(1000)},
		ctrlWith("HitDef", "Time = 2", map[string]string{"attr": "S, NA", "damage": "9", "redirectid": "enemy, helper(5), ID"}),
		ctrlWith("Projectile", "Time = 2", map[string]string{"projid": "7", "projanim": "0", "redirectid": "enemy, helper(5), ID"}))
	for range 4 {
		s.step()
	}
	player, helper := s.runtimes[match.SideP2], s.runtimes[match.SideP2].Helpers[0]
	if armedType(&helper.FighterRuntime) != "HitDef" || armedType(&player) != "" {
		t.Errorf("HitDef %q for the helper and %q for its player, want the helper's alone", armedType(&helper.FighterRuntime), armedType(&player))
	}
	// Player 2 is made at 5 facing left, so its helper stands at -25, 30 in front of it, and stays: player 2 is at 20 by then.
	if got := helper.Context.Position.X; got != -25 {
		t.Fatalf("the helper stands at %v, want -25", got)
	}
	if len(player.Projectiles) != 1 || player.Projectiles[0].ID != 7 || player.Projectiles[0].Position.X != -25 {
		t.Errorf("projectiles %v, want one of id 7 at -25 where the helper stands, not at its player's %v", player.Projectiles, player.Context.Position.X)
	}
}

// A HitDef given to a fighter that has already run its own is the one it holds: the last run wins at once (hitDef.Run,
// bytecode.go:7966-7999, resets and writes crun.hitdef as it runs). Player 2 attacks, so it acts before player 1.
func TestTick_HitDefForAnother_ReplacesTheOneTheNamedRanEarlierInTheTick(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200, namingTheEnemy("HitDef", map[string]string{"attr": "S, NA", "damage": "9"}))
		own := standing(0, ctrlWith("HitDef", "Time = 0", map[string]string{"attr": "S, NA", "damage": "5"}))
		own.MoveType = cns.MoveTypeAttack
		defender[0] = own
	})
	s.step()
	if got := writtenHitDef(&s.runtimes[match.SideP2])["damage"]; got != "9" {
		t.Errorf("the HitDef of the one named has damage %q, want 9, the one given after its own", got)
	}
}

// A HitDef given to a helper made earlier in the same turn is the helper's at once: it is a char of sys.chars as soon as
// newHelper has run (hitDef.Run, bytecode.go:7966-7999; newHelper, char.go:6856). The helper enters its first state at its
// own turn (stateChange2, char.go:6704, 6736-6741), which resets the HitDef unless the state has hitdefpersist
// (bytecode.go:4902-4908): the HitDef is still there after the turn only then. The helper is the runner's own or one it
// made for the enemy.
func TestTick_HitDefForAHelperMadeInTheSameTurn_IsKeptByAStateWithHitDefPersist(t *testing.T) {
	for name, c := range map[string]struct {
		make    map[string]string
		name    string
		maker   match.Side
		persist bool
		want    string
	}{
		"own helper":                   {make: map[string]string{"id": "5", "stateno": "1000"}, name: "helper(5), ID", maker: match.SideP1, persist: true, want: "HitDef"},
		"enemy helper":                 {make: map[string]string{"id": "5", "stateno": "1000", "redirectid": "enemy, ID"}, name: "enemy, helper(5), ID", maker: match.SideP2, persist: true, want: "HitDef"},
		"own helper, no hitdefpersist": {make: map[string]string{"id": "5", "stateno": "1000"}, name: "helper(5), ID", maker: match.SideP1, want: ""},
	} {
		t.Run(name, func(t *testing.T) {
			s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
				attacker[200] = standing(200,
					ctrlWith("Helper", "Time = 0", c.make),
					ctrlWith("HitDef", "Time = 0", map[string]string{"attr": "S, NA", "damage": "9", "redirectid": c.name}))
				helperState := standing(1000)
				helperState.HitDefPersist = c.persist
				attacker[1000] = helperState
				defender[0] = standing(0)
				defender[1000] = helperState
			})
			s.step()
			s.step()
			helpers := s.runtimes[c.maker].Helpers
			if len(helpers) != 1 {
				t.Fatalf("%d helpers of side %v, want 1", len(helpers), c.maker)
			}
			if got := armedType(&helpers[0].FighterRuntime); got != c.want {
				t.Errorf("the helper holds a HitDef of type %q, want %q", got, c.want)
			}
		})
	}
}

// A projectile thrown for a helper made earlier in the turn is thrown once, whatever the turn makes after it (spawnProjectile
// then commitProjectile, once and at once, on crun, v1.0.0, bytecode.go:8098-8112, 8356). The helper list grows with the
// helper made after it, which moves the first one in memory.
func TestTick_ProjectileForAHelperMadeInTheTurn_IsThrownOnce(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000"}),
			ctrlWith("Projectile", "Time = 0", map[string]string{"projid": "7", "projanim": "0", "redirectid": "helper(5), ID"}),
			ctrlWith("Helper", "Time = 0", map[string]string{"id": "6", "stateno": "1000"}))
		attacker[1000] = standing(1000)
		defender[0] = standing(0)
	})
	s.step()
	s.step()
	thrown := 0
	for _, p := range s.runtimes[match.SideP1].Projectiles {
		if p.ID == 7 {
			thrown++
		}
	}
	if thrown != 1 {
		t.Errorf("%d projectiles of id 7, want 1", thrown)
	}
}

// An animation given to a helper that has acted is the one its boxes are read from in the same tick (changeAnim on crun,
// v1.0.0, char.go:4648-4661, then the collision pass). The helper attacks, so it acts before the player that changes its
// animation: animation 0 has no attack box, animation 200 has.
func TestTick_ChangeAnimForAHelperThatHasActed_ShowsItsNewBoxesInTheTick(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000", "pos": "14, 0"}),
			ctrlWith("ChangeAnim", "Time = 1", map[string]string{"value": "200", "redirectid": "helper(5), ID"}))
		helperState := standing(1000, ctrlWith("HitDef", "Time = 0", map[string]string{"attr": "S, NA", "damage": "9"}))
		helperState.MoveType = cns.MoveTypeAttack
		helperState.Anim = 0
		attacker[1000] = helperState
	})
	s.step()
	s.step()
	if got := s.ctx(match.SideP2).MoveType; got != 'H' {
		t.Errorf("the enemy has move type %c after the tick, want H: hit by the box of the animation the helper was given", got)
	}
	if s.runtimes[match.SideP1].Helpers[0].Context.FrameChanged {
		t.Errorf("the helper still has its frame changed flag set after the tick")
	}
}

// Projectile and ModifyProjectile run for the same other fighter in one turn act in the order they ran (bytecode.go:8433
// onwards, against the list of projectiles as it is then): a ModifyProjectile after the Projectile changes it, one before
// finds none.
func TestTick_ProjectileAndModifyProjectileForTheSameOther_ActInTheOrderTheyRan(t *testing.T) {
	throw := namingTheEnemy("Projectile", map[string]string{"projid": "7", "projanim": "0", "projhits": "1"})
	modify := namingTheEnemy("ModifyProjectile", map[string]string{"id": "7", "projhits": "5"})
	for name, c := range map[string]struct {
		ctrls []cns.Controller
		want  int
	}{
		"modify after the throw":  {[]cns.Controller{throw, modify}, 5},
		"modify before the throw": {[]cns.Controller{modify, throw}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
				attacker[200] = standing(200, c.ctrls...)
				defender[0] = standing(0)
			})
			s.step()
			got := s.runtimes[match.SideP2].Projectiles
			if len(got) != 1 || got[0].Hits != c.want {
				t.Errorf("projectiles of the one named %+v, want one with %d hits", got, c.want)
			}
		})
	}
}
