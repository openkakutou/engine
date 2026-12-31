package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

func TestHitMoveType_ASecondHitOfTheTickKeepsTheTypeOfBeforeTheFirst(t *testing.T) {
	ctx := evaluator.Context{MoveType: 'A'}
	for _, hitBefore := range []bool{false, true} {
		hitMoveType(&ctx, hitBefore)
		ctx.EnterMoveType('H')
		ctx.KeepPrevMoveType = false
	}
	if ctx.PrevMoveType != 'A' || ctx.MoveType != 'H' {
		t.Errorf("move type %c, before %c, want H, before A", ctx.MoveType, ctx.PrevMoveType)
	}
}

func TestKeepBetweenRounds_TheLastAnimationIsThePreviousOne(t *testing.T) {
	next, last := evaluator.Context{}, evaluator.Context{Anim: 181}
	keepBetweenRounds(&next, &last)
	if next.PrevAnim != 181 {
		t.Errorf("previous animation %d, want 181", next.PrevAnim)
	}
}
