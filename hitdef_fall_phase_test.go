package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/statemachine"
)

func shakePhase(t *testing.T, ctx *evaluator.Context) float64 {
	t.Helper()
	ctx.Events = nil
	if _, err := statemachine.ApplyController(cns.Controller{Type: "FallEnvShake"}, ctx, nil); err != nil {
		t.Fatal(err)
	}
	for _, event := range ctx.Events {
		for _, param := range event.Params {
			if event.Type == "EnvShake" && param.Name == "phase" {
				return param.Values[0]
			}
		}
	}
	t.Fatalf("no EnvShake event in %+v", ctx.Events)
	return 0
}

// A fall.envshake.phase not written stays NaN in the get-hit variables, read as 0, until FallEnvShake runs: that picks 90 from
// the frequency it has then, which GetHitVarSet may have changed (bytecode.go:1099-1112, 11115-11127; char.go:799, 11130;
// bytecode.go:14804-14805 for a phase written).
func TestFallEnvShake_APhaseNotWritten_IsChosenFromTheFrequencyWhenTheShakeRuns(t *testing.T) {
	var g evaluator.GetHit
	giveFall(&g, combat.ParseHitDef(map[string]string{"fall.envshake.time": "5", "fall.envshake.freq": "60"}), 1, 1)
	if g.FallEnvShake.Phase != 0 || g.FallEnvShake.PhaseWritten {
		t.Fatalf("at the hit the phase is %v written %v, want 0 not written", g.FallEnvShake.Phase, g.FallEnvShake.PhaseWritten)
	}
	ctx := &evaluator.Context{}
	ctx.GetHit = g
	if _, err := statemachine.ApplyController(cns.Controller{Type: "GetHitVarSet", Parameters: map[string]string{"fall.envshake.freq": "120"}}, ctx, nil); err != nil {
		t.Fatal(err)
	}
	if got := shakePhase(t, ctx); got != 90 {
		t.Errorf("shake phase = %v, want 90: the frequency is 120 when it runs", got)
	}
}

func TestFallEnvShake_APhaseSetByGetHitVarSet_IsKept(t *testing.T) {
	ctx := &evaluator.Context{}
	ctx.GetHit.FallEnvShake = evaluator.EnvShake{Time: 5, Freq: 120}
	if _, err := statemachine.ApplyController(cns.Controller{Type: "GetHitVarSet", Parameters: map[string]string{"fall.envshake.phase": "0"}}, ctx, nil); err != nil {
		t.Fatal(err)
	}
	if got := shakePhase(t, ctx); got != 0 || !ctx.GetHit.FallEnvShake.PhaseWritten {
		t.Errorf("shake phase = %v, written %v, want 0 written", got, ctx.GetHit.FallEnvShake.PhaseWritten)
	}
}
