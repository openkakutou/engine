package evaluator

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

func TestEval_EnvShakeVar(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	checkTriggers(t, ctx, map[string]float64{"EnvShakeVar(time)": 0, "EnvShakeVar(freq)": 60, "EnvShakeVar(ampl)": 4, "EnvShakeVar(dir)": 0})
	ctx.LocalScl = 0.25
	ctx.MatchInfo.Shake = &ShakeState{Time: 9, Freq: 45, Ampl: -5, Dir: 30}
	checkTriggers(t, ctx, map[string]float64{"EnvShakeVar(time)": 9, "EnvShakeVar(freq)": 45, "EnvShakeVar(ampl)": 20, "EnvShakeVar(dir)": 30})
}
