package evaluator

import "testing"

// Ikemen GO's floats are float32: each operation rounds its result to one
// (BytecodeExp.add, mul, div: SetF of float32 operands, bytecode.go:1396-1402,
// 1790-1850). Aino's homing velocity y = 12*((p2dist y-30)/(abs(p2dist x)+
// abs(p2dist y-30)+0.0000001)) with p2dist x 28 and y 10 is -5 there, where a
// float64 gives -4.99999998958: the fighter then reached "Pos Y <= -25" one
// tick sooner (seed 12 tick 499).
func TestEval_FloatArithmetic_RoundsEachResultToFloat32(t *testing.T) {
	ctx := fighterCtx()
	cases := []struct {
		expr string
		want float64
	}{
		{"12*((10-30)/(28+20+0.0000001))", -5},
		{"0.1+0.2", float64(float32(0.1) + float32(0.2))},
		{"16777216.0+1", 16777216},
	}
	for _, tc := range cases {
		if got := evalFloat(t, tc.expr, ctx); got != tc.want {
			t.Errorf("%s = %v, want %v", tc.expr, got, tc.want)
		}
	}
}
