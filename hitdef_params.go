package engine

import (
	"maps"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/statemachine"
)

// resolveHitDef is hitDef with its numbers evaluated in the fighter's context
// (statemachine.ResolveHitDef): the Reversal of a ReversalDef is read the same way.
func resolveHitDef(hitDef cns.Controller, ctx *evaluator.Context) cns.Controller {
	return statemachine.ResolveHitDef(hitDef, ctx)
}

// resolveParams is hitDef's parameters with everything the HitDef leaves out filled in, as v1.0.0 does once, when its
// controller runs (combat.ResolveHitDef): owner is the fighter that runs it, its localscl, constants and bugs settings
// decide, and ikemenStates says that the states that run it are an Ikemen GO character's. What it fills is not worked out
// again when the HitDef lands, nor when a ModifyProjectile changes the projectile.
func resolveParams(hitDef cns.Controller, owner *evaluator.Context, ikemenStates bool) combat.HitDefParams {
	attr, _ := evaluator.ParseAttr(hitDef.Parameters["attr"], true)
	return combat.ResolveHitDef(hitDef.Parameters, hitDef.Parameters["damage"], owner.FillInput(attr, false, ikemenStates))
}

// modifyIgnores are the parameters of a HitDef that ModifyProjectile does not write: it has no case for them
// (modifyProjectile.Run, bytecode.go:8433-9560, against hitDef.runSub, 7577-7990).
var modifyIgnores = []string{
	"ground.cornerpush.veloff", "air.cornerpush.veloff", "down.cornerpush.veloff", "guard.cornerpush.veloff",
	"airguard.cornerpush.veloff", "crouch.friction", "stand.friction", "sparkscale", "guard.sparkscale",
	"ignorereversaldef", "keepstate", "missonoverride", "p1facing", "p1getp2facing", "p1sprpriority", "sprpriority",
	"unhittabletime",
}

// modifyIgnoredPrefix starts the palfx.* parameters, which ModifyProjectile does not write either: its default case takes
// only the afterimage ones (bytecode.go:9516).
const modifyIgnoredPrefix = "palfx."

// modifiedHitDef is the HitDef of a projectile with the parameters a ModifyProjectile writes, those it does not
// write left out: the parameters as they are after it, and the HitDef as it lands.
func modifiedHitDef(hitDef cns.Controller, params *combat.HitDefParams, written map[string]string) (cns.Controller, *combat.HitDefParams) {
	changes := maps.Clone(written)
	for _, key := range modifyIgnores {
		delete(changes, key)
	}
	maps.DeleteFunc(changes, func(key, _ string) bool { return strings.HasPrefix(key, modifyIgnoredPrefix) })
	parameters := maps.Clone(hitDef.Parameters)
	maps.Copy(parameters, changes)
	modified := *params
	modified.Overlay(changes)
	if raw, ok := changes["attr"]; ok {
		modified.Attr, _ = evaluator.ParseAttr(raw, true)
	}
	return cns.Controller{Type: hitDef.Type, Parameters: parameters}, &modified
}
