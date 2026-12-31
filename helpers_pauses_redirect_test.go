package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/match"
)

// A Helper is made by the fighter named, a helper of its player that runs a state of the player's file: the number is
// looked up there, not in the runner's (bytecode.go:5612-5800, char.go:6856-6939). The one named has not acted yet
// (player 1 names player 2) or has (player 2 names player 1).
func TestTick_HelperForAnother_IsAHelperOfTheOneNamedInItsFile(t *testing.T) {
	made := func(stateno string) cns.Controller {
		return namingTheEnemy("Helper", map[string]string{"id": "5", "stateno": stateno, "pos": "9, 0"})
	}
	for name, c := range map[string]struct {
		attacker, defender cns.Controller
		owner, other       match.Side
		file               int
		from               float64
	}{
		// 1002 is in the file of player 2 alone, 2000 in the file of player 1 alone.
		"named has not acted": {attacker: made("1002"), owner: match.SideP2, other: match.SideP1, file: 9, from: 5 - 9},
		"named has acted":     {defender: made("2000"), owner: match.SideP1, other: match.SideP2, file: 7, from: 3 + 9},
	} {
		t.Run(name, func(t *testing.T) {
			s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
				attacker[200] = standing(200)
				defender[0] = standing(0)
				attacker[2000] = standing(2000, recordVar("7", "1"))
				defender[1002] = standing(1002, recordVar("9", "1"))
				if c.attacker.Type != "" {
					attacker[200] = standing(200, c.attacker)
				}
				if c.defender.Type != "" {
					defender[0] = standing(0, c.defender)
				}
			})
			s.step()
			s.step()
			owner, other := s.runtimes[c.owner], s.runtimes[c.other]
			if len(owner.Helpers) != 1 || len(other.Helpers) != 0 {
				t.Fatalf("%d helpers for the one named and %d for the runner, want 1 and 0", len(owner.Helpers), len(other.Helpers))
			}
			helper := owner.Helpers[0].Context
			if helper.HelperID != 5 || helper.Vars[c.file] != 1 || helper.Position.X != c.from {
				t.Errorf("helper %d at %v with var(%d) = %d, want id 5 at %v that ran the state of its player's file", helper.HelperID, helper.Position.X, c.file, helper.Vars[c.file], c.from)
			}
			if owner.Helpers[0].Parent != 0 {
				t.Errorf("the helper was made by the helper %d, want the player", owner.Helpers[0].Parent)
			}
		})
	}
}

// DestroySelf on the helper of another goes through at the end of the tick, and the controller after it runs
// (bytecode.go:5443-5470: only the runner's own ends the run).
func TestTick_DestroySelfForAnotherPlayersHelper_RemovesItAndTheRunnerGoesOn(t *testing.T) {
	s := helperScenario(t, map[int]cns.StateDef{1000: standing(1000)},
		ctrlWith("DestroySelf", "Time = 2", map[string]string{"redirectid": "enemy, helper(5), ID"}),
		recordVar("3", "1", "Time = 2"))
	for range 4 {
		s.step()
	}
	if got := len(s.runtimes[match.SideP2].Helpers); got != 0 {
		t.Errorf("%d helpers left, want none", got)
	}
	if got := s.ctx(match.SideP1).Vars[3]; got != 1 {
		t.Errorf("the controller after it did not run: var(3) = %d", got)
	}
}

// A Pause given to another is its own: its time, whoever asked; asked by both in the tick, the last to run wins, as
// the same player's request replaces its own (setPauseTime, v1.0.0, char.go:9155-9171).
func TestTick_PauseForAnother_IsTheOneNamedsAndTheLastAskedWins(t *testing.T) {
	for name, c := range map[string]struct {
		attacker, defender cns.Controller
		pause              int
		moveTime           [2]int // the move time of each player after the tick: the one named keeps it, not the runner
	}{
		"given to the one that acts after":    {attacker: namingTheEnemy("Pause", map[string]string{"time": "5", "movetime": "2"}), pause: 5, moveTime: [2]int{0, 2}},
		"asked by both, the later is its own": {attacker: namingTheEnemy("Pause", map[string]string{"time": "5"}), defender: ctrlWith("Pause", "Time = 0", map[string]string{"time": "3"}), pause: 3},
		"asked by both, the later is given":   {attacker: ctrlWith("Pause", "Time = 0", map[string]string{"time": "3"}), defender: namingTheEnemy("Pause", map[string]string{"time": "5"}), pause: 5},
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
			res := s.step()
			if got := res.State.PauseTime; got != c.pause {
				t.Errorf("pause of %d ticks, want %d", got, c.pause)
			}
			got := [2]int{s.runtimes[match.SideP1].PauseMoveTime, s.runtimes[match.SideP2].PauseMoveTime}
			if got != c.moveTime {
				t.Errorf("move time of player 1 and 2 %v, want %v", got, c.moveTime)
			}
		})
	}
}

// A SuperPause given to another gives it the power at once and the pause its move time, while its effect is an explod
// of the runner (bytecode.go:10463-10560): the power is read by the controller after it.
func TestTick_SuperPauseForAnother_GivesPowerAtOnceAndTheEffectIsTheRunners(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200,
			namingTheEnemy("SuperPause", map[string]string{"time": "6", "movetime": "3", "poweradd": "70", "anim": "30", "p2defmul": "2"}),
			recordVar("3", "enemynear, Power", "Time = 0"))
		defender[0] = standing(0)
	})
	s.step()
	if got := s.ctx(match.SideP1).Vars[3]; got != 70 {
		t.Errorf("the controller after it read the power of the one named: %d, want 70", got)
	}
	if p1, p2 := s.ctx(match.SideP1).Power, s.ctx(match.SideP2).Power; p1 != 0 || p2 != 70 {
		t.Errorf("powers %d and %d, want 0 and 70", p1, p2)
	}
	runner, named := s.runtimes[match.SideP1], s.runtimes[match.SideP2]
	if len(runner.Explods) != 1 || len(named.Explods) != 0 {
		t.Errorf("%d explods of the runner and %d of the one named, want the effect on the runner's alone", len(runner.Explods), len(named.Explods))
	}
}

// A helper that gives its player a SuperPause and destroys itself in the same tick still has the effect explod: it is the
// helper's, made as the controller runs (superPause.Run, v1.0.0, bytecode.go:10534-10550), where the helper stood.
func TestTick_SuperPauseForAnother_KeepsItsEffectWhenTheRunnerDestroysItself(t *testing.T) {
	s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
		attacker[200] = standing(200)
		defender[0] = standing(0, ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000", "pos": "40, 0"}))
		defender[1000] = standing(1000,
			ctrlWith("SuperPause", "Time = 0", map[string]string{"time": "6", "anim": "30", "redirectid": "root, ID"}),
			ctrlWith("DestroySelf", "Time = 0", nil))
	})
	s.step()
	player := s.runtimes[match.SideP2]
	if len(player.Helpers) != 0 {
		t.Fatalf("%d helpers left, want none", len(player.Helpers))
	}
	if len(player.Explods) != 1 {
		t.Fatalf("the player has %d explods, want the one effect of the pause", len(player.Explods))
	}
	// Player 2 at 5 faces left: its helper stands 40 in front of it.
	if got := player.Explods[0].Position.X; got != -35 {
		t.Errorf("effect at %v, want -35, where the helper stood", got)
	}
}
