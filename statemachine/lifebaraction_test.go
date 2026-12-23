package statemachine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// lifebarAction.Run (bytecode.go:12994-13070): the message goes to the side of
// the player it runs for, or of the one redirectid names; its parameters are
// reported as written, with the side as the TeamSide trigger numbers it (1 for
// P1's side, 2 for P2's).
func TestApplyController_LifebarActionIsReportedWithItsSideAndParameters(t *testing.T) {
	ctx := evaluator.Context{FighterState: match.FighterState{Side: match.SideP2}}
	err := applyCtrl(t, &ctx, "LifebarAction", map[string]string{"spr": "401, 0", "top": "1", "timemul": "2"})
	if err != nil {
		t.Fatal(err)
	}
	if len(ctx.Events) != 1 || ctx.Events[0].Type != "LifebarAction" {
		t.Fatalf("events = %+v, want one LifebarAction", ctx.Events)
	}
	e := ctx.Events[0]
	if !sameValues(e.Param("side").Values, []float64{2}) {
		t.Errorf("side = %v, want [2] (P2's side)", e.Param("side").Values)
	}
	if !sameValues(e.Param("spr").Values, []float64{401, 0}) || !sameValues(e.Param("timemul").Values, []float64{2}) || !sameValues(e.Param("top").Values, []float64{1}) {
		t.Errorf("parameters = %+v", e.Params)
	}
}

// getRedirectedChar (bytecode.go:5416-5432): redirectid is a player id, the
// message takes that player's side (action.zss:29-32 sends the parry to the
// enemy); an id nobody has reports nothing.
func TestApplyController_LifebarActionRedirectedTakesTheSideOfThePlayerNamed(t *testing.T) {
	ctx := evaluator.Context{}
	ctx.P2 = evaluator.Opponent{Valid: true, FighterState: match.FighterState{Side: match.SideP2}}
	if err := applyCtrl(t, &ctx, "LifebarAction", map[string]string{"spr": "403, 0", "redirectid": "57"}); err != nil {
		t.Fatal(err)
	}
	if len(ctx.Events) != 1 || !sameValues(ctx.Events[0].Param("side").Values, []float64{2}) {
		t.Fatalf("events = %+v, want one on P2's side", ctx.Events)
	}
	ctx.Events = nil
	if err := applyCtrl(t, &ctx, "LifebarAction", map[string]string{"spr": "403, 0", "redirectid": "99"}); err != nil {
		t.Fatal(err)
	}
	if len(ctx.Events) != 0 {
		t.Errorf("events = %+v, want none for an id nobody has", ctx.Events)
	}
	if len(ctx.Warnings) != 1 {
		t.Errorf("warnings = %v, want the invalid RedirectID warning", ctx.Warnings)
	}
}
