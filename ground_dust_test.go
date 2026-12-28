package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

const slidingState = 7000

// newSlideMatch is a match whose P1 slides on the ground in a hit state from its first tick.
func newSlideMatch(t *testing.T, more ...cns.Controller) *e2eMatch {
	t.Helper()
	prog := loadReferenceProgram(t, kfmCnsDef)
	prog.States[slidingState] = cns.StateDef{Number: slidingState, Type: cns.StateTypeStanding, Controllers: append([]cns.Controller{
		ctrlWith("StateTypeSet", "1", map[string]string{"movetype": "H", "physics": "N"}),
		ctrlWith("VelSet", "1", map[string]string{"x": "2"}),
	}, more...)}
	return newE2EMatchAt(t, prog, slidingState)
}

// dustTicks plays ticks ticks and returns those that made a dust of P1. before runs ahead of each.
func dustTicks(t *testing.T, m *e2eMatch, ticks int, before func(tick int)) []int {
	t.Helper()
	var made []int
	for tick := range ticks {
		before(tick)
		shown := len(m.runtimes[match.SideP1].Explods)
		if err := m.step(input.TickInput{}); err != nil {
			t.Fatal(err)
		}
		if len(m.runtimes[match.SideP1].Explods) > shown {
			made = append(made, tick)
		}
	}
	return made
}

func TestTick_ASlideMakesADustEveryThreeTicks(t *testing.T) {
	made := dustTicks(t, newSlideMatch(t), 12, func(int) {})
	if len(made) < 3 {
		t.Fatalf("dusts at %v, want one every 3 ticks", made)
	}
	for i := 1; i < len(made); i++ {
		if made[i]-made[i-1] != 3 {
			t.Fatalf("dusts at %v, want one every 3 ticks", made)
		}
	}
}

// The place of the dust is kept while a pause holds the fighter, so its end alone is no slide (v1.0.0,
// char.go:11979-11984; data/system.zss:40).
func TestTick_TheEndOfAPauseMakesNoDust(t *testing.T) {
	const pausedFrom, pause = 6, 5
	m := newSlideMatch(t)
	held := 0.0
	made := dustTicks(t, m, pausedFrom+pause+1, func(tick int) {
		if tick == pausedFrom {
			m.state.PauseTime = pause
			held = m.runtimes[match.SideP1].Context.Position.X
		}
	})
	if now := m.runtimes[match.SideP1].Context.Position.X; now != held+2 {
		t.Fatalf("P1 moved from %v to %v, want the pause just over", held, now)
	}
	for _, tick := range made {
		if tick >= pausedFrom {
			t.Errorf("dusts at %v, want none from tick %d, the pause and its end", made, pausedFrom)
		}
	}
}

func TestTick_AHitPauseMakesNoDust(t *testing.T) {
	m := newSlideMatch(t)
	made := dustTicks(t, m, 12, func(int) { m.runtimes[match.SideP1].HitPause = 2 })
	if len(made) > 0 {
		t.Errorf("dusts at %v, want none", made)
	}
}

// A dust has no id: NumExplod does not count it, in its own tick either (Explod.matchId, v1.0.0, char.go:1849-1851).
func TestTick_NumExplodDoesNotCountADust(t *testing.T) {
	m := newSlideMatch(t,
		ctrlWith("MakeDust", "1", map[string]string{"spacing": "1"}),
		ctrlWith("VarSet", "NumExplod > 0", map[string]string{"var(3)": "1"}))
	if made := dustTicks(t, m, 6, func(int) {}); len(made) == 0 {
		t.Fatal("no dust was made")
	}
	if got := m.runtimes[match.SideP1].Context.Vars[3]; got != 0 {
		t.Error("NumExplod counted a dust")
	}
}
