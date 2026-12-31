package statemachine

import (
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// GuardDist is the guard.dist x reach, front and back, of a HitDef or a ReversalDef the fighter
// gives itself: its values, else the reach the fighter has already, the one of an AttackDist of the
// state or the default it was entered with (v1.0.0, char.go:760, bytecode.go:4902-4909).
func GuardDist(hitDef cns.Controller, runner, on *evaluator.Context) [2]float64 {
	return OverrideGuardDist(on.HitDefGuardDist, hitDef, runner)
}

// DefaultGuardDist is the reach of an attack with no guard.dist: the
// constants size.attack.dist.width front and back.
func DefaultGuardDist(ctx *evaluator.Context) [2]float64 {
	return [2]float64{
		ctx.Consts.Lookup("size.attack.dist.width.front").Number,
		ctx.Consts.Lookup("size.attack.dist.width.back").Number,
	}
}

// OverrideGuardDist is reach with the parts guard.dist, or its newer name guard.dist.width, gives: a back left out is 0,
// and a negative part changes nothing (v1.0.0, bytecode.go:7767-7780, compiler_functions.go:2025-2032).
func OverrideGuardDist(reach [2]float64, hitDef cns.Controller, ctx *evaluator.Context) [2]float64 {
	for _, key := range []string{"guard.dist", "guard.dist.width"} {
		raw, ok := hitDef.Parameters[key]
		if !ok {
			continue
		}
		given := [2]float64{-1, 0}
		for i, part := range evaluator.SplitList(raw) {
			if i > 1 {
				break
			}
			v, err := evaluator.EvaluateMut(part, ctx)
			if err == nil {
				given[i] = v.Number
			}
		}
		for i, v := range given {
			if v >= 0 {
				reach[i] = v
			}
		}
	}
	return reach
}
