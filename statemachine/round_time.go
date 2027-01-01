package statemachine

import (
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	// v1.0.0 declares a redirectid on both and reads none (bytecode.go:12576-12614): they change the round's clock.
	registerForMatch("RoundTimeAdd", applyRoundTimeAdd)
	registerForMatch("RoundTimeSet", applyRoundTimeSet)
}

// applyRoundTimeAdd is roundTimeAdd.Run (bytecode.go:12576-12589): value ticks more, kept between 0 and the round's time.
func applyRoundTimeAdd(ctrl cns.Controller, ctx *evaluator.Context) error {
	value, written, err := evalOptional(ctrl, "value", ctx)
	if err != nil || !written {
		return err
	}
	setRoundTimer(ctx, ctx.RoundTimer+int(value))
	return nil
}

// applyRoundTimeSet is roundTimeSet.Run (bytecode.go:12596-12609): the time left becomes value, kept between 0 and the
// round's time.
func applyRoundTimeSet(ctrl cns.Controller, ctx *evaluator.Context) error {
	value, written, err := evalOptional(ctrl, "value", ctx)
	if err != nil || !written {
		return err
	}
	setRoundTimer(ctx, int(value))
	return nil
}

// setRoundTimer gives the round the time left, between 0 and the time it began with. A round with no time limit
// (RoundTimerMax 0) keeps its clock.
func setRoundTimer(ctx *evaluator.Context, ticks int) {
	if ctx.RoundTimerMax <= 0 {
		return
	}
	ctx.RoundTimer = min(max(ticks, 0), ctx.RoundTimerMax)
}
