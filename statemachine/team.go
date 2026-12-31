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

// applyModifyPlayer is ModifyPlayer's dizzypointsmax and guardpointsmax (v1.0.0, bytecode.go:14625-14638), then its
// teamside (compiler_functions.go:6469,
// bytecode.go:15905-15915): the fighter changes team, which the engine reads
// as its Side when it works out the enemies again, a number past 2 ignored.
// shortcut: the other parameters of ModifyPlayer (displayname...) and redirectid are not read: each is
// reported in Unsupported as "modifyplayer:<name>".
func applyModifyPlayer(ctrl cns.Controller, ctx *evaluator.Context) error {
	reportUnreadParams(ctrl, ctx, "teamside", "dizzypointsmax", "guardpointsmax")
	for _, p := range []struct {
		key         string
		most, count *int
	}{{"dizzypointsmax", &ctx.DizzyPointsMax, &ctx.DizzyPoints}, {"guardpointsmax", &ctx.GuardPointsMax, &ctx.GuardPoints}} {
		v, ok, err := evalOptional(ctrl, p.key, ctx)
		if err != nil {
			return err
		}
		if ok {
			*p.most = max(int(v), 0)
			*p.count = min(*p.count, *p.most)
		}
	}
	raw, ok := ctrl.Parameters["teamside"]
	if !ok {
		return nil
	}
	side, valid, err := TeamSideParam(raw, ctx)
	if err != nil {
		return fmt.Errorf("%s teamside %q: %w", ctrl.Type, raw, err)
	}
	if valid {
		ctx.Side = side
	}
	return nil
}

// getHitVarSetters are the get-hit variables GetHitVarSet sets, in the order it evaluates them (v1.0.0,
// compiler_functions.go getHitVarSet, bytecode.go:14766-14875).
var getHitVarSetters = []struct {
	name string
	set  func(ctx *evaluator.Context, v evaluator.Value)
}{
	{"chainid", func(ctx *evaluator.Context, v evaluator.Value) { ctx.GetHit.HitID = v.Int() }},
	{"dizzypoints", func(ctx *evaluator.Context, v evaluator.Value) { ctx.PendingDizzyPoints = v.Int() }},
	{"down.recover", func(ctx *evaluator.Context, v evaluator.Value) { ctx.GetHit.DownRecover = v.Bool() }},
	{"down.recovertime", func(ctx *evaluator.Context, v evaluator.Value) { ctx.GetHit.DownRecoverTime = v.Int() }},
	{"fall", func(ctx *evaluator.Context, v evaluator.Value) { ctx.GetHit.Fall = v.Bool() }},
	{"fall.recover", func(ctx *evaluator.Context, v evaluator.Value) { ctx.GetHit.FallRecover = v.Bool() }},
	{"fall.recovertime", func(ctx *evaluator.Context, v evaluator.Value) { ctx.GetHit.FallRecoverTime = v.Int() }},
	{"guardpoints", func(ctx *evaluator.Context, v evaluator.Value) { ctx.PendingGuardPoints = v.Int() }},
	// ghv.teamside is the value less 1, whatever it is.
	{"teamside", func(ctx *evaluator.Context, v evaluator.Value) { ctx.GetHit.TeamSide = v.Int() + 1 }},
	{"xvel", func(ctx *evaluator.Context, v evaluator.Value) { ctx.GetHit.Xvel = v.Float() }},
	{"yvel", func(ctx *evaluator.Context, v evaluator.Value) { ctx.GetHit.Yvel = v.Float() }},
}

// applyGetHitVarSet is GetHitVarSet with the variables of getHitVarSetters.
// shortcut: the others and redirectid are not read: each is reported in Unsupported as "gethitvarset:<name>".
func applyGetHitVarSet(ctrl cns.Controller, ctx *evaluator.Context) error {
	names := make([]string, len(getHitVarSetters))
	for i, s := range getHitVarSetters {
		names[i] = s.name
	}
	reportUnreadParams(ctrl, ctx, names...)
	for _, s := range getHitVarSetters {
		raw, ok := ctrl.Parameters[s.name]
		if !ok {
			continue
		}
		v, err := evaluator.EvaluateMut(raw, ctx)
		if err != nil {
			return fmt.Errorf("%s %s %q: %w", ctrl.Type, s.name, raw, err)
		}
		s.set(ctx, v)
	}
	return nil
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
