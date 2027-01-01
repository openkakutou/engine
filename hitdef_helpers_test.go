package engine

import (
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
)

// setHitDef gives ctx the HitDef value of written, of attr, filled as its controller fills it.
func setHitDef(ctx *evaluator.Context, attr int32, written map[string]string) {
	ctx.HitDef = &evaluator.HitDef{
		Written: written, Attr: attr, Side: ctx.Side, GuardDist: ctx.GuardDist(),
		Params:  combat.ResolveHitDef(written, written["damage"], ctx.FillInput(attr, false, ctx.RunsIkemenStates())),
		HitOnce: evaluator.HitOnceOf(written, evaluator.IsThrow(attr)),
	}
}

// setReversalDef gives ctx the ReversalDef value of written, reversing attacks of reversalAttr.
func setReversalDef(ctx *evaluator.Context, reversalAttr int32, written map[string]string) {
	attr, _ := evaluator.ParseAttr(written["attr"], true)
	ctx.HitDef = &evaluator.HitDef{
		Written: written, Attr: attr, ReversalAttr: reversalAttr, Side: ctx.Side, GuardDist: ctx.GuardDist(),
		Params:  combat.ResolveHitDef(written, written["damage"], ctx.FillInput(attr, true, ctx.RunsIkemenStates())),
		HitOnce: evaluator.HitOnceOf(written, false),
	}
}

// armedType is "HitDef" for a fighter that has a HitDef that can hit, "" for one that has none.
func armedType(rt *FighterRuntime) string {
	if rt.armed() {
		return "HitDef"
	}
	return ""
}

// writtenHitDef are the parameters the fighter's HitDef writes.
func writtenHitDef(rt *FighterRuntime) map[string]string {
	if rt.Context.HitDef == nil {
		return nil
	}
	return rt.Context.HitDef.Written
}
