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

func TestPreparedChange_ShowsTheAirJumpBeforeTheTurn(t *testing.T) {
	change := &preparedChange{stateNo: 45, prevStateNo: 50, airJumpCount: 1}
	seen := evaluator.Opponent{}
	change.showOn(&seen)
	if seen.AirJumpCount != 1 || seen.StateNo != 45 {
		t.Errorf("state %d, %d air jumps, want 45 and 1", seen.StateNo, seen.AirJumpCount)
	}
}

func TestKeepBetweenRounds_TheLastAnimationIsThePreviousOne(t *testing.T) {
	next, last := evaluator.Context{}, evaluator.Context{Anim: 181}
	keepBetweenRounds(&next, &last)
	if next.PrevAnim != 181 {
		t.Errorf("previous animation %d, want 181", next.PrevAnim)
	}
}
