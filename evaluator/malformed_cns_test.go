package evaluator

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/match"
)

// The conditions of the real collection Ikemen GO reads though they are badly
// written (found by parsing every one of them, 2026-12-23). Element 1 starts
// at 0, 2 at 4, 5 at 16, 7 at 24.
func TestEvaluate_BadlyWrittenComparisonsOfTheCollection_ReadAsIkemenGO(t *testing.T) {
	frames := make([]air.Frame, 8)
	for i := range frames {
		frames[i].Time = 4
	}
	anims := map[int]air.Animation{0: {Frames: frames}}
	for _, c := range []struct {
		expr          string
		elapsed, time int
		want          bool
	}{
		// The interval after the number (evaluateComparison, compiler.go:1092-1121).
		{"timemod = 12,[3,5]", 0, 28, true},
		{"timemod = 12,[3,5]", 0, 30, false},
		{"timemod = 12, != [3,5]", 0, 30, true},
		{"animelem = 2 [0,66]", 4, 0, true},
		{"animelem = 2 [0,66]", 3, 0, false},
		// What stands between the operator and the number is skipped
		// (compareValues, compiler.go:1043-1055).
		{"AnimElem = 1, < = 80", 20, 0, true},
		{"AnimElem = 2, < = 10", 14, 0, false},
		{"AnimElem = 5>=,1", 17, 0, true},
		{"AnimElem = 5>=,1", 16, 0, false},
		{"AnimElem = 7,=>0", 24, 0, true},
		{"AnimElem = 7,=>0", 25, 0, false},
	} {
		got, err := EvaluateMut(c.expr, &Context{Anims: anims, AnimElapsed: c.elapsed, Time: c.time})
		if err != nil {
			t.Errorf("%q: %v", c.expr, err)
			continue
		}
		if got.Bool() != c.want {
			t.Errorf("%q at element time %d, time %d = %v, want %v", c.expr, c.elapsed, c.time, got, c.want)
		}
	}
}

// HitVel X and Y are the velocities of the last hit taken, x toward the
// fighter's facing (bytecode.go:2619-2623).
func TestEvaluate_HitVel_IsTheVelocityOfTheHitTaken(t *testing.T) {
	hit := contextWithHit(-3, 5)
	for facing, wantX := range map[match.Facing]float64{match.FacingRight: -3, match.FacingLeft: 3} {
		ctx := hit
		ctx.Facing = facing
		for expr, want := range map[string]float64{"HitVel X": wantX, "hitvel y": 5} {
			got, err := EvaluateMut(expr, &ctx)
			if err != nil || got.Number != want {
				t.Errorf("%s facing %v = %v, %v; want %v", expr, facing, got, err, want)
			}
		}
	}
	got, err := EvaluateMut("EnemyNear,HitVel Y > 1", &Context{P2: Opponent{Valid: true, GetHit: hit.GetHit}})
	if err != nil || !got.Bool() {
		t.Errorf("EnemyNear,HitVel Y > 1 = %v, %v, want true", got, err)
	}
}

func contextWithHit(x, y float64) Context {
	return Context{GetHit: GetHit{Active: true, Xvel: x, Yvel: y}}
}

// Any operator ending in "=" is an equality there (checkEquality,
// compiler.go:951-971): ROBO-KY MK-II writes command >= "holddown".
func TestEvaluate_CommandWithAnotherOperatorEndingInEqual_IsAnEquality(t *testing.T) {
	for active, want := range map[bool]bool{true: true, false: false} {
		ctx := Context{ActiveCommands: map[string]bool{"holddown": active}}
		got, err := EvaluateMut(`command >= "holddown"`, &ctx)
		if err != nil || got.Bool() != want {
			t.Errorf("active %v: %v, %v, want %v", active, got, err, want)
		}
	}
}

// Gallon reads gethitvar(recovertime), the ticks left lying down
// (compiler.go:2801, bytecode.go:3483).
func TestEvaluate_GetHitVarRecoverTime(t *testing.T) {
	ctx := Context{GetHit: GetHit{Active: true, DownRecoverTime: 41}}
	for _, name := range []string{"recovertime", "down.recovertime"} {
		got, err := EvaluateMut("gethitvar("+name+")", &ctx)
		if err != nil || got.Int() != 41 {
			t.Errorf("%s = %v, %v, want 41", name, got, err)
		}
	}
}
