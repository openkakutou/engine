package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// A 2v2 Simul match of the real reference characters (kfm.def and
// kfm_zss.def) as Ikemen GO plays it: all four fighters step every tick
// (charList runs every member, char.go:14066-14092); P1's standing light
// kick (kfm_zss, kfm.zss:343-359: 26 damage at anim element 3) hits the
// nearest enemy, the P2 of p2list (char.go:15015-15080), not the far one, and
// never its teammates.
func TestE2E_Simul2v2_EveryFighterStepsAndTheKickHitsTheNearestEnemy(t *testing.T) {
	zss := loadReferenceProgram(t, kfmZssDef)
	kfm := loadReferenceProgram(t, kfmCnsDef)
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {zss, at(-100, match.FacingRight)},
		1: {kfm, at(-60, match.FacingLeft)},
		2: {kfm, at(-110, match.FacingRight)},
		3: {zss, at(400, match.FacingLeft)},
	})
	m.State.RandSeed = 1

	var timeAfter [3][match.MaxPlayers]int
	for tick := 1; tick <= 3; tick++ {
		tickTeams(t, m, tick, &[match.MaxPlayers]input.TickInput{})
		for slot := 0; slot < 4; slot++ {
			timeAfter[tick-1][slot] = m.Runtimes[slot].Context.Time
		}
	}
	for slot := 0; slot < 4; slot++ {
		if timeAfter[2][slot]-timeAfter[1][slot] != 1 || timeAfter[1][slot]-timeAfter[0][slot] != 1 {
			t.Errorf("slot %d Time after ticks 1..3 = %v, want it to grow by 1 a tick", slot, []int{timeAfter[0][slot], timeAfter[1][slot], timeAfter[2][slot]})
		}
	}
	if x := m.State.Fighters[0].Position.X; x != -100 {
		t.Errorf("P1 X = %v, want -100: its teammate, standing 10 behind, does not push it", x)
	}
	if x := m.State.Fighters[2].Position.X; x != -110 {
		t.Errorf("P3 X = %v, want -110: teammates do not push", x)
	}
	if got, want := m.Runtimes[0].Context.P2.Position, m.State.Fighters[1].Position; got != want {
		t.Errorf("P1's P2 at %v, want the nearest enemy (slot 1) at %v", got, want)
	}
	if got, want := m.Runtimes[3].Context.P2.Position, m.State.Fighters[0].Position; got != want {
		t.Errorf("P4's P2 at %v, want its nearest enemy (P1) at %v", got, want)
	}

	// P1 kicks: the light kick is button a.
	for tick := 4; tick <= 40; tick++ {
		in := &[match.MaxPlayers]input.TickInput{}
		if tick == 4 {
			in[0] = input.TickInput{Buttons: map[string]bool{"a": true}}
		}
		tickTeams(t, m, tick, in)
	}
	want := []int{1000, 974, 1000, 1000}
	for slot, health := range want {
		if got := m.State.Fighters[slot].Health; got != health {
			t.Errorf("slot %d health = %d, want %d", slot, got, health)
		}
	}
}
