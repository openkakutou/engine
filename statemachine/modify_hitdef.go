package statemachine

import (
	"maps"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	registerActing("ModifyHitDef", applyModifyHitDef)
	registerActing("ModifyReversalDef", applyModifyReversalDef)
}

// applyModifyHitDef is modifyHitDef.Run (bytecode.go:8366-8383): what it writes goes on the HitDef of on that is armed, with
// no fill after it. It does nothing without a HitDef, or with a ReversalDef armed (the TODO of v1.0.0, "might be too
// restrictive").
func applyModifyHitDef(ctrl cns.Controller, runner, on *evaluator.Context) error {
	if on.ArmedAttr() <= 0 || on.ReversalAttr() > 0 {
		return nil
	}
	return changeHitDef(ctrl, runner, on)
}

// applyModifyReversalDef is modifyReversalDef.Run (bytecode.go:8396-8425): the same on the ReversalDef of on, which it needs.
// Its reversal.attr is read as the attr of a HitDef, of which only the last state type counts
// (compiler_functions.go:2339-2346: c.attr(data, true), where ReversalDef reads c.attr(data, false)).
func applyModifyReversalDef(ctrl cns.Controller, runner, on *evaluator.Context) error {
	if on.ReversalAttr() <= 0 {
		return nil
	}
	return changeHitDef(ctrl, runner, on)
}

// changeHitDef replaces the HitDef of on by one with what ctrl writes, its numbers evaluated on runner. The parameters are
// written as they are, in no space but the one on has. Its callers have checked that on has a HitDef.
func changeHitDef(ctrl cns.Controller, runner, on *evaluator.Context) error {
	resolved, err := resolveHitDef(ctrl, runner)
	if err != nil {
		return err
	}
	changes := maps.Clone(resolved.Parameters)
	delete(changes, "redirectid")
	on.HitDef = changedHitDef(on.HitDef, changes, runner, on)
	return nil
}

// changedHitDef is the HitDef value old with what a ModifyHitDef or ModifyReversalDef writes, a new one as v1.0.0 writes at
// once on c.hitdef (bytecode.go:8366-8425): the parameters named are changed, a part of a value it leaves out stays, and
// nothing is filled again. The attr, the reversal.attr, the teamside, the guard distance and the hitonce change only when
// written.
func changedHitDef(old *evaluator.HitDef, changes map[string]string, runner, on *evaluator.Context) *evaluator.HitDef {
	next := *old
	next.Written = MergeHitDefParameters(old.Written, changes)
	next.Params.Change(changes)
	if raw, written := changes["attr"]; written {
		if attr, err := evaluator.ParseAttr(raw, true); err == nil {
			next.Attr, next.Params.Attr = attr, attr
		}
	}
	if raw, written := changes["reversal.attr"]; written && old.ReversalAttr > 0 {
		if attr, err := evaluator.ParseAttr(raw, true); err == nil {
			next.ReversalAttr = attr
		}
	}
	if _, written := changes["teamside"]; written {
		next.Side = hitDefSideOf(cns.Controller{Parameters: changes}, on)
	}
	if _, written := changes["hitonce"]; written {
		next.HitOnce = evaluator.HitOnceOf(changes, false)
	}
	next.GuardDist = OverrideGuardDist(old.GuardDist, cns.Controller{Parameters: changes}, runner)
	return &next
}

// keepsParts are the parameters a change writes part by part: a part it leaves out stays as it was (hitDef.runSub,
// bytecode.go:7577-7990).
var keepsParts = map[string]bool{
	"damage": true, "getpower": true, "givepower": true, "redlife": true, "score": true, "pausetime": true,
	"guard.pausetime": true, "hitsound": true, "guardsound": true, "sparkxy": true, "mindist": true, "maxdist": true,
	"snap": true, "air.velocity": true, "airguard.velocity": true, "guard.velocity": true, "down.velocity": true,
	"ground.velocity": true, "unhittabletime": true, "sparkscale": true, "guard.sparkscale": true, "nochainid": true,
}

// MergeHitDefParameters is the parameters written of a HitDef with those a ModifyHitDef writes: each replaces the one it names,
// a value of several parts only in the parts it gives. The map given is not changed.
func MergeHitDefParameters(written, changes map[string]string) map[string]string {
	merged := maps.Clone(written)
	if merged == nil {
		merged = make(map[string]string, len(changes))
	}
	for key, raw := range changes {
		merged[key] = raw
		if keepsParts[key] {
			if old, ok := written[key]; ok {
				merged[key] = mergeParts(old, raw)
			}
		}
	}
	return merged
}

// mergeParts is the list old with the parts of the list changed written over it, by place.
func mergeParts(old, changed string) string {
	parts := strings.Split(old, ",")
	for i, part := range strings.Split(changed, ",") {
		if i < len(parts) {
			parts[i] = part
			continue
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, ",")
}
