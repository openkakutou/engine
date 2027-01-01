package statemachine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

func init() {
	namedCases["groundleveloffset"] = namedCase{
		params:  map[string]string{"value": differs},
		prepare: func(runner, enemy *evaluator.Context) { runner.LocalScl, enemy.LocalScl = 0.5, 0.25 },
		observe: func(runner, enemy *evaluator.Context) []any {
			return []any{runner.GroundLevelOffset, enemy.GroundLevelOffset}
		},
		want: []any{0.0, 6.0},
	}
}

// A GroundLevelOffset writes the value, a new one replacing the last (groundLevelOffset.Run, bytecode.go:14881-14896).
func TestGroundLevelOffset_ReplacesTheLastOne(t *testing.T) {
	var ctx evaluator.Context
	run(t, &ctx, "GroundLevelOffset", map[string]string{"value": "10"})
	run(t, &ctx, "GroundLevelOffset", map[string]string{"value": "-3.5"})
	if ctx.GroundLevelOffset != -3.5 {
		t.Errorf("ground level %v, want -3.5", ctx.GroundLevelOffset)
	}
}

// PosSet y counts from the ground level: y + groundLevel (bytecode.go:5803).
func TestPosSet_WithAGroundLevelOffset_PlacesFromTheGroundLevel(t *testing.T) {
	ctx := evaluator.Context{GroundLevelOffset: 10}
	run(t, &ctx, "PosSet", map[string]string{"y": "-5"})
	if want := match.Float32(-5); ctx.Position.Y != want {
		t.Errorf("Position.Y %v, want %v (y -5 from a ground level of 10 is 5 below the zero of the fighter)", ctx.Position.Y, want)
	}
}

// A fighter a bind holds keeps the y of a PosSet as the offset of the bind, from the ground level like the place it takes
// (bindPosAdd[1] = y, bytecode.go:5803-5808); one no bind holds has none.
func TestPosSet_OfABoundFighter_KeepsTheYFromTheGroundLevelAsTheOffsetOfTheBind(t *testing.T) {
	for _, c := range []struct {
		name string
		bind evaluator.HelperBind
		want float64
	}{
		{"held by a bind", evaluator.HelperBind{Time: 1}, 5},
		{"held by none", evaluator.HelperBind{}, 0},
	} {
		ctx := evaluator.Context{GroundLevelOffset: 10, Bind: c.bind}
		run(t, &ctx, "PosSet", map[string]string{"y": "-5"})
		if ctx.BindPosAdd[1] != c.want {
			t.Errorf("%s: offset of the bind %v, want %v (y -5 from a ground level of 10)", c.name, ctx.BindPosAdd[1], c.want)
		}
	}
}
