package statemachine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// roundTimeSet.Run and roundTimeAdd.Run (bytecode.go:12576-12614) keep the time between 0 and the time the round began
// with, and touch nothing of an untimed round (maxRoundTime -1).
func TestRoundTime_KeepsTheTimeBetweenZeroAndTheMax(t *testing.T) {
	for _, c := range []struct {
		name, controller, value string
		timer, max, want        int
	}{
		{"add", "RoundTimeAdd", "100", 500, 1000, 600},
		{"add over the max", "RoundTimeAdd", "700", 500, 1000, 1000},
		{"add under 0", "RoundTimeAdd", "-800", 500, 1000, 0},
		{"set", "RoundTimeSet", "42", 500, 1000, 42},
		{"set over the max", "RoundTimeSet", "5000", 500, 1000, 1000},
		{"set under 0", "RoundTimeSet", "-3", 500, 1000, 0},
		{"add in an untimed round", "RoundTimeAdd", "100", 0, 0, 0},
		{"set in an untimed round", "RoundTimeSet", "100", 0, 0, 0},
	} {
		ctx := evaluator.Context{RoundTimer: c.timer, RoundTimerMax: c.max}
		run(t, &ctx, c.controller, map[string]string{"value": c.value})
		if ctx.RoundTimer != c.want {
			t.Errorf("%s: %d, want %d", c.name, ctx.RoundTimer, c.want)
		}
	}
}

// Neither reads its redirectid: both run whatever it says (compiler_functions.go declares it, the Run ignores it).
func TestRoundTime_RunsWhateverTheRedirectIDSays(t *testing.T) {
	ctx := evaluator.Context{RoundTimer: 500, RoundTimerMax: 1000}
	run(t, &ctx, "RoundTimeSet", map[string]string{"value": "7", "redirectid": "9999"})
	if ctx.RoundTimer != 7 || len(ctx.Warnings) != 0 {
		t.Errorf("time %d, warnings %v, want 7 and none", ctx.RoundTimer, ctx.Warnings)
	}
}
