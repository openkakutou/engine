package statemachine

import (
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// GuardDist is a HitDef's guard.dist x reach, front and back: its values,
// else the constants size.attack.dist.width front and back (Ikemen GO's
// HitDef defaults).
func GuardDist(hitDef cns.Controller, ctx *evaluator.Context) [2]float64 {
	return OverrideGuardDist(DefaultGuardDist(ctx), hitDef, ctx)
}

// DefaultGuardDist is the reach of an attack with no guard.dist: the
// constants size.attack.dist.width front and back.
func DefaultGuardDist(ctx *evaluator.Context) [2]float64 {
	return [2]float64{
		ctx.Consts.Lookup("size.attack.dist.width.front").Number,
		ctx.Consts.Lookup("size.attack.dist.width.back").Number,
	}
}

// OverrideGuardDist is reach with the parts guard.dist gives.
func OverrideGuardDist(reach [2]float64, hitDef cns.Controller, ctx *evaluator.Context) [2]float64 {
	raw, ok := hitDef.Parameters["guard.dist"]
	if !ok {
		return reach
	}
	for i, part := range evaluator.SplitList(raw) {
		if i > 1 {
			break
		}
		if v, err := evaluator.EvaluateMut(part, ctx); err == nil {
			reach[i] = v.Number
		}
	}
	return reach
}
