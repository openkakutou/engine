package engine

import (
	"strings"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

func channelsOf(sounds []evaluator.SoundEvent) []int {
	channels := []int{}
	for _, s := range sounds {
		channels = append(channels, s.Channel)
	}
	return channels
}

// v1.0.0, char.go:11035-11043: a hit resets the sounds of the char hit that stop on it, those that started in the same
// frame too, as its hits follow its actions. The channel 0 stops on a hit by itself.
func TestTick_AHitEndsTheSoundsThatStopOnIt(t *testing.T) {
	state, progs, rts := projMatch(t, casterProgram(nil), 60)
	idle := progs[match.SideP2].States[0]
	idle.Controllers = append(idle.Controllers,
		ctrlWith("PlaySnd", "1", map[string]string{"value": "1, 0", "channel": "0"}),
		ctrlWith("PlaySnd", "1", map[string]string{"value": "1, 0", "channel": "1"}))
	progs[match.SideP2].States[0] = idle
	_, all := runProj(t, state, progs, rts, 20)
	hits := 0
	for tick, res := range all {
		got := channelsOf(res.Sounds[match.SideP2])
		cuts := res.Fighters[match.SideP2].Context.SoundCuts
		if cuts.GotHit {
			hits++
			if len(got) != 1 || got[0] != 1 {
				t.Errorf("tick %d: hit, sounds on channels %v, want 1 alone", tick+1, got)
			}
		}
		if hits == 0 && len(got) != 2 {
			t.Errorf("tick %d: not hit, sounds on channels %v, want 0 and 1", tick+1, got)
		}
	}
	if hits != 1 {
		t.Errorf("hit in %d ticks, want 1", hits)
	}
}

// v1.0.0, char.go:6714-6720.
func TestTick_AChangeOfStateEndsTheSoundsThatStopOnIt(t *testing.T) {
	states := stateWith()
	states[0] = cns.StateDef{Number: 0, Type: cns.StateTypeStanding, Controllers: []cns.Controller{
		ctrlWith("PlaySnd", "1", map[string]string{"value": "1, 0", "channel": "1", "stoponchangestate": "1"}),
		ctrlWith("PlaySnd", "1", map[string]string{"value": "1, 0", "channel": "2"}),
		ctrlWith("ChangeState", "Time = 1", map[string]string{"value": "10"}),
	}}
	states[10] = cns.StateDef{Number: 10, Type: cns.StateTypeStanding}
	fighters := [2]match.FighterState{{Health: 1000}, {Position: match.Position{X: 900}, Health: 1000}}
	progs := [2]FighterProgram{{States: states}, {States: idleStates()}}
	for ticks, want := range map[int]struct {
		channels int
		changed  bool
	}{1: {2, false}, 2: {1, true}, 3: {0, false}} {
		res := tickPairFor(t, progs, fighters, 0, ticks)
		got := channelsOf(res.Sounds[match.SideP1])
		changed := res.Fighters[match.SideP1].Context.SoundCuts.ChangedState
		if len(got) != want.channels || changed != want.changed {
			t.Errorf("tick %d: channels %v, state changed %v, want %d and %v", ticks, got, changed, want.channels, want.changed)
		}
	}
}

// The KO's sound at the character's volume, then its echo when data.ko.echo asks for it.
func TestTick_TheSoundOfAKOAndItsEcho(t *testing.T) {
	for echo, want := range map[string][]int{"0": {128}, "1": {128, 64, 32}} {
		consts, err := evaluator.ParseConstants(strings.NewReader("[Data]\nvolumescale = 50\nko.echo = " + echo + "\n"))
		if err != nil {
			t.Fatal(err)
		}
		prog := FighterProgram{States: stateWith(ctrl("LifeSet", "value", "0")), Constants: consts}
		state, progs, rts := projMatch(t, prog, 900)
		_, all := runProj(t, state, progs, rts, 130)
		var volumes []int
		for _, res := range all {
			for _, s := range res.Sounds[match.SideP1] {
				volumes = append(volumes, s.Mix.Volume)
			}
		}
		if len(volumes) != len(want) {
			t.Fatalf("ko.echo = %s: volumes %v, want %v", echo, volumes, want)
		}
		for i := range want {
			if volumes[i] != want[i] {
				t.Errorf("ko.echo = %s: volumes %v, want %v", echo, volumes, want)
			}
		}
	}
}

// A helper that changes state then destroys itself in the same tick has still ended its sounds.
func TestEachSoundCuts_CountsTheHelpersDestroyedInTheTick(t *testing.T) {
	states := stateWith()
	states[0] = cns.StateDef{Number: 0, Type: cns.StateTypeStanding, Controllers: []cns.Controller{
		ctrlWith("Helper", "Time = 0", map[string]string{"stateno": "20"}),
	}}
	states[20] = cns.StateDef{Number: 20, Type: cns.StateTypeStanding, Controllers: []cns.Controller{
		ctrlWith("ChangeState", "Time = 1", map[string]string{"value": "21"}),
	}}
	states[21] = cns.StateDef{Number: 21, Type: cns.StateTypeStanding, Controllers: []cns.Controller{ctrlWith("DestroySelf", "1", nil)}}
	state, progs, rts := projMatch(t, FighterProgram{States: states}, 900)
	_, all := runProj(t, state, progs, rts, 6)
	changed := 0
	for _, res := range all {
		player := res.Fighters[match.SideP1]
		if len(player.Helpers) != 0 {
			continue
		}
		player.EachSoundCuts(func(serial int, cuts evaluator.SoundCuts) {
			if serial != 0 && cuts.ChangedState {
				changed++
			}
		})
	}
	if last := all[len(all)-1].Fighters[match.SideP1]; len(last.Helpers) != 0 {
		t.Fatal("the helper is still there")
	}
	if changed != 1 {
		t.Errorf("%d changes of state of a helper, want 1", changed)
	}
}
