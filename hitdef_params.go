package engine

import (
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/statemachine"
)

// resolveHitDef is hitDef with its numbers evaluated in the fighter's context
// (statemachine.ResolveHitDef): the Reversal of a ReversalDef is read the same way.
func resolveHitDef(hitDef cns.Controller, ctx *evaluator.Context) cns.Controller {
	return statemachine.ResolveHitDef(hitDef, ctx)
}
