package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/match"
)

func ownSound(channel string) cns.Controller {
	return ctrlWith("PlaySnd", "Time = 0", map[string]string{"value": "5, 7", "channel": channel})
}

// A sound asked for another is heard from the one named, on its player's list: the one named has not acted yet (player 1
// names player 2) or has acted (player 2 names player 1), the result is the same (bytecode.go:5103-5183).
func TestTick_PlaySndForAnother_IsHeardFromTheOneNamed(t *testing.T) {
	asked := namingTheEnemy("PlaySnd", map[string]string{"value": "5, 7", "channel": "3"})
	for name, c := range map[string]struct {
		attacker, defender cns.Controller
		heardBy, silent    match.Side
	}{
		"named has not acted": {attacker: asked, heardBy: match.SideP2, silent: match.SideP1},
		"named has acted":     {defender: asked, heardBy: match.SideP1, silent: match.SideP2},
	} {
		t.Run(name, func(t *testing.T) {
			s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
				attacker[200] = standing(200, c.attacker)
				defender[0] = standing(0, c.defender)
				if c.attacker.Type == "" {
					attacker[200] = standing(200)
				}
				if c.defender.Type == "" {
					defender[0] = standing(0)
				}
			})
			got := s.step().Sounds
			if len(got[c.heardBy]) != 1 || got[c.heardBy][0].Group != 5 || got[c.heardBy][0].Channel != 3 || len(got[c.silent]) != 0 {
				t.Errorf("sounds %v, want one of 5,7 on channel 3 for side %v and none for side %v", got, c.heardBy, c.silent)
			}
		})
	}
}

// The helper of player 2 named by player 1: the sound is asked of the helper, in the list of player 2, whose file it is.
func TestTick_PlaySndForAnotherPlayersHelper_IsHeardFromThatHelper(t *testing.T) {
	s := helperScenario(t, map[int]cns.StateDef{1000: standing(1000)},
		ctrlWith("PlaySnd", "Time = 2", map[string]string{"value": "5, 7", "channel": "3", "redirectid": "enemy, helper(5), ID"}))
	var got [2][]int
	for range 4 {
		res := s.step()
		for side := range got {
			for _, sound := range res.Sounds[side] {
				got[side] = append(got[side], sound.From)
			}
		}
	}
	helper := s.runtimes[match.SideP2].Helpers[0]
	if len(got[match.SideP1]) != 0 || len(got[match.SideP2]) != 1 || got[match.SideP2][0] != helper.Serial {
		t.Errorf("sounds of player 1 from %v, of player 2 from %v, want none and one from the helper (serial %d)", got[match.SideP1], got[match.SideP2], helper.Serial)
	}
}

// A StopSnd of another takes the sounds of the channel of the one named whether it acted before (it asked for them
// already) or after (the runner asked for them for it): v1.0.0 stops the channels of the one named, whenever the sound began.
func TestTick_StopSndForAnother_StopsTheSoundsOfTheOneNamed(t *testing.T) {
	stop := namingTheEnemy("StopSnd", map[string]string{"channel": "3"})
	t.Run("named has acted", func(t *testing.T) {
		s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
			attacker[200] = standing(200, ownSound("3"), ownSound("4"))
			defender[0] = standing(0, stop)
		})
		got := s.step().Sounds[match.SideP1]
		if len(got) != 1 || got[0].Channel != 4 {
			t.Errorf("sounds of the one named %v, want only the one of channel 4", got)
		}
	})
	t.Run("named has not acted", func(t *testing.T) {
		s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
			asked := namingTheEnemy("PlaySnd", map[string]string{"value": "5, 7", "channel": "3"})
			attacker[200] = standing(200, asked, stop)
			defender[0] = standing(0)
		})
		if got := s.step().Sounds[match.SideP2]; len(got) != 0 {
			t.Errorf("sounds of the one named %v, want none", got)
		}
	})
	t.Run("named asks after the stop", func(t *testing.T) {
		s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
			attacker[200] = standing(200, stop)
			defender[0] = standing(0, ownSound("3"))
		})
		if got := s.step().Sounds[match.SideP2]; len(got) != 1 {
			t.Errorf("sounds of the one named %v, want the one it asked for after the stop", got)
		}
	})
}

// SndPan and ModifySnd of another change the channels of the one named as they stand when the controller runs
// (sndPan.Run and modifySnd.Run read crun.getOwnChannels, v1.0.0, bytecode.go:11336-11363, 13217-13350): the sound it asked
// for before is panned, at twice the speed; the one it asks for after is not, whoever names it.
func TestTick_SndPanAndModifySndForAnother_ChangeTheSoundsTheOneNamedHasAsked(t *testing.T) {
	pan := namingTheEnemy("SndPan", map[string]string{"channel": "3", "pan": "40"})
	modify := namingTheEnemy("ModifySnd", map[string]string{"channel": "3", "freqmul": "2"})
	t.Run("named has acted", func(t *testing.T) {
		s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
			attacker[200] = standing(200, ownSound("3"))
			defender[0] = standing(0, pan, modify)
		})
		got := s.step().Sounds[match.SideP1]
		if len(got) != 1 || got[0].Mix.Pan != 40 || got[0].Mix.AbsPan || got[0].Mix.FreqMul != 2 {
			t.Errorf("sounds of the one named %+v, want one panned 40 (player 1 faces right), at twice the speed", got)
		}
	})
	t.Run("named has not acted", func(t *testing.T) {
		s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
			attacker[200] = standing(200, pan, modify)
			defender[0] = standing(0, ownSound("3"))
		})
		got := s.step().Sounds[match.SideP2]
		if len(got) != 1 || got[0].Mix.Pan != 0 || got[0].Mix.FreqMul != 1 {
			t.Errorf("sounds of the one named %+v, want one that plays as it was asked: it had none when it was named", got)
		}
	})
}

// A StopSnd with channel = -1 stops the sounds of every player (stopAllCharSounds, v1.0.0, bytecode.go:11309-11312,
// system.go:2274-2279): those the runner asked for this turn, those an earlier player asked for, and those it asked of
// another. A sound asked for after it is heard.
func TestTick_StopSndOfAllChannels_StopsTheSoundsOfEveryPlayer(t *testing.T) {
	stopAll := ctrlWith("StopSnd", "Time = 0", map[string]string{"channel": "-1"})
	t.Run("the runner acted after the others", func(t *testing.T) {
		s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
			attacker[200] = standing(200, ownSound("3"))
			defender[0] = standing(0, ownSound("4"), stopAll)
		})
		got := s.step().Sounds
		if len(got[match.SideP1]) != 0 || len(got[match.SideP2]) != 0 {
			t.Errorf("sounds %v, want none: player 2 stopped every player's", got)
		}
	})
	t.Run("the runner acted first", func(t *testing.T) {
		s := newHitScenario(t, func(attacker, defender map[int]cns.StateDef) {
			asked := namingTheEnemy("PlaySnd", map[string]string{"value": "5, 7", "channel": "3"})
			attacker[200] = standing(200, ownSound("4"), asked, stopAll)
			defender[0] = standing(0, ownSound("5"))
		})
		got := s.step().Sounds
		if len(got[match.SideP1]) != 0 || len(got[match.SideP2]) != 1 || got[match.SideP2][0].Channel != 5 {
			t.Errorf("sounds %v, want only the one player 2 asked for after the stop", got)
		}
	})
}
