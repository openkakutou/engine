package evaluator

import (
	"fmt"

	"github.com/openkakutou/engine/v2/match"
)

// ShakeState is the shake of the screen, which the host runs (EnvShake, v1.0.0, system.go:6670-6750): the ticks left and,
// until the first tick after it, what it was asked with. Ampl is in the common space.
type ShakeState struct {
	Time            int
	Freq, Ampl, Dir float64
}

// NoShake is what a still screen reads.
var NoShake = ShakeState{Freq: 60, Ampl: -4}

// Begin makes s the shake an EnvShake event asks for, or none without a time.
func (s *ShakeState) Begin(e *ControllerEvent) {
	*s = NoShake
	time := int(e.Number("time", 0))
	if time <= 0 {
		return
	}
	*s = ShakeState{Time: time, Freq: e.Number("freq", NoShake.Freq), Ampl: e.Number("ampl", NoShake.Ampl), Dir: e.Number("dir", 0)}
}

// compileShakeVar is EnvShakeVar(name) (v1.0.0, bytecode.go:3586-3595), its ampl never negative.
func compileShakeVar(n callNode) code {
	name, err := onlyName(n)
	if err != nil {
		return failing(err)
	}
	var read func(ctx *Context, s *ShakeState) Value
	switch name {
	case "time":
		read = func(_ *Context, s *ShakeState) Value { return intValue(float64(s.Time)) }
	case "freq":
		read = func(_ *Context, s *ShakeState) Value { return floatValue(s.Freq) }
	case "ampl":
		read = func(ctx *Context, s *ShakeState) Value {
			size := match.FromCommon(s.Ampl, ctx.readerScl())
			return floatValue(max(size, -size))
		}
	case "dir":
		read = func(_ *Context, s *ShakeState) Value { return floatValue(s.Dir) }
	default:
		return failing(fmt.Errorf("evaluator: EnvShakeVar: unknown variable %q", name))
	}
	return reading(func(ctx *Context) Value {
		if ctx.runner().MatchInfo.Shake == nil {
			return read(ctx, &NoShake)
		}
		return read(ctx, ctx.runner().MatchInfo.Shake)
	})
}
