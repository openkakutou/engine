package engine

import (
	"strings"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// A hit that throws up a fighter lying on the ground moves it by movement.down.gethit.offset, 0, 15 by default, at its
// next action (downHitOffset, v1.0.0, char.go:9807-9817, 12627-12630; the match mai-vs-bomberman of the store, tick 1289).
func TestHit_AThrownUpLyingFighterIsLoweredByTheDownOffset(t *testing.T) {
	for _, tt := range []struct {
		velocity string
		want     float64
	}{{"-4,-5", -15}, {"-4,0", 0}} {
		victim := hurtProgram()
		for _, no := range []int{0, 5080} {
			victim.States[no] = cns.StateDef{Number: no, Type: cns.StateTypeLiedown, MoveType: cns.MoveTypeHit, Physics: "N"}
		}
		m := newTeamMatch(t, simul2v2, map[int]teamSlot{
			0: {strikerWith(map[string]string{"hitflag": "MAFD", "ground.velocity": tt.velocity, "air.velocity": tt.velocity}), at(0, match.FacingRight)},
			1: {victim, at(20, match.FacingLeft)}, 2: {hurtProgram(), at(-900, match.FacingRight)}, 3: {hurtProgram(), at(900, match.FacingLeft)},
		})
		tickTeams(t, m, 1, noInput)
		if y := m.State.Fighters[1].Position.Y; y != 0 || m.State.Fighters[1].StateNo != 5080 {
			t.Fatalf("velocity %s: height %v, state %d in the tick of the hit, want 0 and 5080", tt.velocity, y, m.State.Fighters[1].StateNo)
		}
		for tick := 2; tick < 5; tick++ {
			tickTeams(t, m, tick, noInput)
			if y := m.State.Fighters[1].Position.Y; y != tt.want {
				t.Errorf("velocity %s, tick %d: height %v, want %v", tt.velocity, tick, y, tt.want)
			}
		}
	}
}

// A PosFreeze of the fighter does not hold the offset (v1.0.0, char.go:9807-9824; drill-lying, tick 644).
func TestHit_ThePosFreezeOfALyingFighterDoesNotHoldTheDownOffset(t *testing.T) {
	victim := hurtProgram()
	for _, no := range []int{0, 5080} {
		victim.States[no] = cns.StateDef{Number: no, Type: cns.StateTypeLiedown, MoveType: cns.MoveTypeHit, Physics: "N", Controllers: []cns.Controller{ctrlWith("PosFreeze", "1", nil)}}
	}
	up := map[string]string{"hitflag": "MAFD", "ground.velocity": "-4,-5", "air.velocity": "-4,-5"}
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {strikerWith(up), at(0, match.FacingRight)}, 1: {victim, at(20, match.FacingLeft)},
		2: {hurtProgram(), at(-900, match.FacingRight)}, 3: {hurtProgram(), at(900, match.FacingLeft)},
	})
	for tick := 1; tick < 4; tick++ {
		tickTeams(t, m, tick, noInput)
	}
	if y := m.State.Fighters[1].Position.Y; y != -15 {
		t.Errorf("height = %v, want -15", y)
	}
}

// Its x goes to the right whichever way the fighter faces (addX multiplies by the facing again, v1.0.0,
// char.go:7509, 9811; drill-lying, tick 302).
func TestLowerThrownUp_TheXOffsetGoesRightWhicheverWayItFaces(t *testing.T) {
	consts, err := evaluator.ParseConstants(strings.NewReader("[Movement]\ndown.gethit.offset = 12, 20\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, facing := range []match.Facing{match.FacingLeft, match.FacingRight} {
		ctx := evaluator.Context{Consts: consts}
		ctx.Facing = facing
		lowerThrownUp(&ctx)
		if ctx.Position != (match.Position{X: 12, Y: -20}) {
			t.Errorf("facing %v: moved to %v, want 12, -20", facing, ctx.Position)
		}
	}
}
