package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/match"
)

// fallingOver is a fighter in physics A, falling from the height given, whose state 0 gives the ground level each tick.
func fallingOver(t *testing.T, height float64, groundLevel string) (*match.MatchState, [2]FighterProgram, [2]FighterRuntime) {
	t.Helper()
	zero := cns.StateDef{Number: 0, Type: cns.StateTypeAir, Physics: cns.PhysicsAir, Controllers: []cns.Controller{
		ctrlWith("GroundLevelOffset", "1", map[string]string{"value": groundLevel, "ignorehitpause": "1"}),
	}}
	states := map[int]cns.StateDef{0: zero, 52: {Number: 52, Type: cns.StateTypeStanding, Physics: cns.PhysicsStanding}}
	caster := NewFighterProgram(states, []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}}, cmd.CommandFile{})
	state, progs, rts := projMatch(t, caster, 300)
	rts[0].Context.Position.Y, rts[0].Context.Velocity.Y = height, -1
	state.Fighters[0] = rts[0].Context.FighterState
	return state, progs, rts
}

// Landing counts from the ground level (char.go:12033: pos - groundLevel >= 0): a fighter under the ground that the
// ground level lowers is in the air still, one above it that the ground level raises has landed.
func TestTick_GroundLevelOffset_ChangesWhereTheFighterLands(t *testing.T) {
	for _, c := range []struct {
		name        string
		height      float64
		groundLevel string
		want        int
	}{
		{"none, under the ground", -2, "0", 52},
		{"a ground level below it", -2, "5", 0},
		{"none, above the ground", 3, "0", 0},
		{"a ground level above it", 3, "-4", 52},
	} {
		state, progs, rts := fallingOver(t, c.height, c.groundLevel)
		final, _ := runProj(t, state, progs, rts, 1)
		if got := final.Fighters[match.SideP1].Context.StateNo; got != c.want {
			t.Errorf("%s: state %d, want %d", c.name, got, c.want)
		}
	}
}

// The ground level is the fighter's for its turn: it reads it again at once, and not once the turn is over (char.go:12049).
func TestTick_GroundLevelOffset_IsForgottenWhenTheTurnIsOver(t *testing.T) {
	state, progs, rts := fallingOver(t, 20, "7")
	final, _ := runProj(t, state, progs, rts, 1)
	if got := final.Fighters[match.SideP1].Context.GroundLevelOffset; got != 0 {
		t.Errorf("ground level %v after the turn, want 0", got)
	}
}

// It is forgotten in a hit pause too (char.go:12045-12049: "must reset even during hitpause").
func TestTick_GroundLevelOffset_IsForgottenInAHitPause(t *testing.T) {
	state, progs, rts := fallingOver(t, 20, "7")
	rts[0].HitPause = 3
	final, _ := runProj(t, state, progs, rts, 1)
	if got := final.Fighters[match.SideP1].Context.GroundLevelOffset; got != 0 {
		t.Errorf("ground level %v after a turn in a hit pause, want 0", got)
	}
}
