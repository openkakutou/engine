package statemachine

import (
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// GuardDist is the guard.dist x reach, front and back, of a HitDef or a ReversalDef the fighter
// gives itself: its values, else the reach the fighter has already, the one of an AttackDist of the
// state or the default it was entered with (v1.0.0, char.go:760, bytecode.go:4902-4909).
func GuardDist(hitDef cns.Controller, ctx *evaluator.Context) [2]float64 {
	return OverrideGuardDist(ctx.HitDefGuardDist, hitDef, ctx)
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
