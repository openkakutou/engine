package statemachine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// envShake.Run (v1.0.0, bytecode.go:10302-10333): the controllers after it read the new shake.
func TestApplyController_EnvShakeIsReadAtOnce(t *testing.T) {
	ctx := evaluator.Context{LocalScl: 0.25, MatchInfo: evaluator.MatchInfo{Shake: &evaluator.ShakeState{}}}
	if err := applyCtrl(t, &ctx, "EnvShake", map[string]string{"time": "40", "ampl": "-20"}); err != nil {
		t.Fatal(err)
	}
	if want := (evaluator.ShakeState{Time: 40, Freq: 60, Ampl: -5}); *ctx.MatchInfo.Shake != want {
		t.Errorf("shake = %+v, want %+v", *ctx.MatchInfo.Shake, want)
	}
	ctx.GetHit.FallEnvShake = evaluator.EnvShake{Time: 12, Freq: 45, Ampl: -8}
	if err := applyCtrl(t, &ctx, "FallEnvShake", nil); err != nil {
		t.Fatal(err)
	}
	if want := (evaluator.ShakeState{Time: 12, Freq: 45, Ampl: -2}); *ctx.MatchInfo.Shake != want {
		t.Errorf("after FallEnvShake, shake = %+v, want %+v", *ctx.MatchInfo.Shake, want)
	}
	if err := applyCtrl(t, &ctx, "EnvShake", map[string]string{"ampl": "-20"}); err != nil {
		t.Fatal(err)
	}
	if *ctx.MatchInfo.Shake != evaluator.NoShake {
		t.Errorf("without a time, shake = %+v, want none", *ctx.MatchInfo.Shake)
	}
}
