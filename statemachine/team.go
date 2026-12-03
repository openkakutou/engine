package statemachine

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

func init() {
	RegisterController(ControllerTypeModifyPlayer, applyModifyPlayer)
	RegisterController(ControllerTypeGetHitVarSet, applyGetHitVarSet)
}

// TeamSideParam is the teamside parameter of a HitDef, a Projectile or a
// ModifyPlayer as Ikemen GO reads it (bytecode.go:8262-8270, 9559-9565,
// 15905-15915): 0 is the neutral side (-1), 1 and 2 the teams (0 and 1);
// another number is no side, valid false.
func TeamSideParam(raw string, ctx *evaluator.Context) (side match.Side, valid bool, err error) {
	v, err := evaluator.EvaluateMut(raw, ctx)
	if err != nil {
		return 0, false, err
	}
	n := v.Int()
	if n < 0 || n > 2 {
		return 0, false, nil
	}
	return match.Side(n - 1), true, nil
}

// applyModifyPlayer is ModifyPlayer's teamside (compiler_functions.go:6469,
// bytecode.go:15905-15915): the fighter changes team, which the engine reads
// as its Side when it works out the enemies again, a number past 2 ignored.
// shortcut: the other parameters of ModifyPlayer (dizzypointsmax,
// guardpointsmax, displayname...) and redirectid are not read: each is
// reported in Unsupported as "modifyplayer:<name>".
func applyModifyPlayer(ctrl cns.Controller, ctx evaluator.Context) (evaluator.Context, error) {
	reportUnreadParams(ctrl, &ctx, "teamside")
	raw, ok := ctrl.Parameters["teamside"]
	if !ok {
		return ctx, nil
	}
	side, valid, err := TeamSideParam(raw, &ctx)
	if err != nil {
		return evaluator.Context{}, fmt.Errorf("%s teamside %q: %w", ctrl.Type, raw, err)
	}
	if valid {
		ctx.Side = side
	}
	return ctx, nil
}

// applyGetHitVarSet is GetHitVarSet's teamside (compiler_functions.go:6728,
// bytecode.go:16120-16121): ghv.teamside is the value less 1, whatever it is.
// shortcut: the other get-hit variables GetHitVarSet sets and redirectid are
// not read: each is reported in Unsupported as "gethitvarset:<name>".
func applyGetHitVarSet(ctrl cns.Controller, ctx evaluator.Context) (evaluator.Context, error) {
	reportUnreadParams(ctrl, &ctx, "teamside")
	raw, ok := ctrl.Parameters["teamside"]
	if !ok {
		return ctx, nil
	}
	v, err := evaluator.EvaluateMut(raw, &ctx)
	if err != nil {
		return evaluator.Context{}, fmt.Errorf("%s teamside %q: %w", ctrl.Type, raw, err)
	}
	ctx.GetHit.TeamSide = v.Int() + 1
	return ctx, nil
}

// reportUnreadParams reports in ctx.Unsupported, as "<type>:<name>", each
// parameter of ctrl the handler does not read (read lists the ones it does),
// so that a partly supported controller is not silently ignored. persistent
// and ignorehitpause belong to the state machine, not the controller.
func reportUnreadParams(ctrl cns.Controller, ctx *evaluator.Context, read ...string) {
	for name := range ctrl.Parameters {
		lower := strings.ToLower(name)
		if lower == "persistent" || lower == "ignorehitpause" || slices.Contains(read, lower) {
			continue
		}
		reportUnsupported(ctx, lowerType(ctrl.Type)+":"+lower)
	}
}
