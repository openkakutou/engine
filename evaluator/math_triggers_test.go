package evaluator

import (
	"math"
	"testing"
)

// v1.0.0, bytecode.go:1831-1892.
func TestEvaluate_ClampLerpAndAngles(t *testing.T) {
	cases := map[string]float64{
		"Clamp(5, 0, 3)": 3, "Clamp(-5, 0, 3)": 0, "Clamp(2, 0, 3)": 2, "Clamp(1, 3, 0)": 3,
		"Clamp(7, 0, 3) / 2": 1.5, // a decimal number, even of whole ones
		"Lerp(10, 20, 0.25)": 12.5, "Lerp(10, 20, 3)": 20, "Lerp(10, 20, -1)": 10,
		"Sign(-0.5)": -1, "Sign(0)": 0, "Sign(12)": 1, "Sign(3) / 2": 0,
		"Rad(180)": float64(float32(math.Pi)), "Deg(Pi) = [179.99, 180.01]": 1, "Atan2(1, 0)": float64(float32(math.Pi / 2)),
	}
	for expr, want := range cases {
		v, err := Evaluate(expr, Context{})
		if err != nil {
			t.Errorf("%s: %v", expr, err)
			continue
		}
		if v.Number != want {
			t.Errorf("%s = %v, want %v", expr, v.Number, want)
		}
	}
	for _, expr := range []string{"Clamp(1, 2)", "Lerp(1)", "Atan2(1)", "Rad()"} {
		if _, err := Evaluate(expr, Context{}); err == nil {
			t.Errorf("%s: want an error", expr)
		}
	}
}

func TestEvaluate_ParentExist(t *testing.T) {
	alive, gone := Opponent{Valid: true}, Opponent{Valid: true, Destroyed: true}
	for name, c := range map[string]struct {
		ctx  Context
		want float64
	}{
		"a player":                     {Context{}, 0},
		"a helper":                     {Context{IsHelper: true, Parent: alive}, 1},
		"a helper whose maker is gone": {Context{IsHelper: true, Parent: gone}, 0},
	} {
		v, err := Evaluate("ParentExist", c.ctx)
		if err != nil {
			t.Fatal(err)
		}
		if v.Number != c.want {
			t.Errorf("ParentExist of %s = %v, want %v", name, v.Number, c.want)
		}
	}
}
