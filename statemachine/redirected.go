package statemachine

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// redirect is who the redirectid of a controller names.
type redirect int

const (
	// redirectSelf is no redirectid, or the fighter itself.
	redirectSelf redirect = iota
	redirectOther
	// redirectNobody is an id nobody has: the controller does nothing.
	redirectNobody
)

// redirectedRef evaluates ctrl's redirectid (getRedirectedChar, v1.0.0, bytecode.go:4858-4874).
func redirectedRef(ctrl cns.Controller, ctx *evaluator.Context) (evaluator.TargetRef, redirect, error) {
	self := evaluator.TargetRef{Slot: ctx.SelfSlot(), Serial: ctx.HelperSerial}
	id, written, err := evalOptional(ctrl, "redirectid", ctx)
	if err != nil {
		return self, redirectNobody, err
	}
	if !written {
		return self, redirectSelf, nil
	}
	ref, found := ctx.RefOfID(int(id))
	if !found {
		ctx.Warnings = append(ctx.Warnings, fmt.Sprintf("invalid RedirectID for %s: %d", ctrl.Type, int(id)))
		return self, redirectNobody, nil
	}
	if ref == self {
		return self, redirectSelf, nil
	}
	return ref, redirectOther, nil
}

// spaceParams are the parameters in the space of the fighter that runs a controller, which the one it is for reads in
// its own (redirscale: v1.0.0, bytecode.go:9969-9988 and the other controllers of the targets).
var spaceParams = map[string]bool{"x": true, "y": true, "z": true, "pos": true}

// redirectableResolved is redirectable for a controller type read through the parameter table.
func redirectableResolved(handler ResolvedHandler) ResolvedHandler {
	return func(c *ResolvedController, ctx *evaluator.Context) error {
		if !c.param(redirectIDIndex).present {
			return handler(c, ctx)
		}
		written := cns.Controller{Type: c.typ, Parameters: make(map[string]string, len(c.params))}
		for i := range c.params {
			written.Parameters[paramName(c.typ, int(c.params[i].index))] = c.params[i].raw
		}
		ref, redirected, err := redirectedRef(written, ctx)
		if err != nil {
			return err
		}
		switch redirected {
		case redirectSelf:
			return handler(c, ctx)
		case redirectNobody:
			return nil
		}
		return handOver(written, ctx, ref)
	}
}

// redirectable makes handler obey redirectid: the parameters are worth what the fighter that runs the controller reads,
// and the one named runs it at the end of the turn (Context.RedirectedOps).
// shortcut: Ikemen GO runs it at once; what the rest of the turn reads of the one named is not changed yet.
func redirectable(handler ControllerHandler) ControllerHandler {
	return func(ctrl cns.Controller, ctx *evaluator.Context) error {
		ref, redirected, err := redirectedRef(ctrl, ctx)
		if err != nil {
			return err
		}
		switch redirected {
		case redirectSelf:
			return handler(ctrl, ctx)
		case redirectNobody:
			return nil
		}
		return handOver(ctrl, ctx, ref)
	}
}

// handOver leaves ctrl to the engine, for the fighter ref names, its parameters evaluated.
func handOver(ctrl cns.Controller, ctx *evaluator.Context, ref evaluator.TargetRef) error {
	scale := 1.0
	if named := ctx.OfRef(ref); named != nil {
		scale = match.ToCommon(1, ctx.Scl()) / match.ToCommon(1, named.Scl())
	}
	given := make(map[string]string, len(ctrl.Parameters))
	names := make([]string, 0, len(ctrl.Parameters))
	for name := range ctrl.Parameters {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		if name == "redirectid" || !readsParameter(ctrl.Type, name) || name == "persistent" || name == "ignorehitpause" {
			continue
		}
		var values []string
		expressions, hasKeywords := lookupParam(keywordParams, ctrl.Type, name)
		for i, part := range evaluator.SplitList(ctrl.Parameters[name]) {
			isKeyword := hasKeywords && i >= expressions
			if part == "" || isKeyword {
				values = append(values, part)
				continue
			}
			v, err := evalPart(ctrl, name, part, ctx)
			if err != nil {
				return err
			}
			number := v.Float()
			if spaceParams[name] {
				number *= scale
			}
			// An infinite number has no spelling: the largest one ends on the same bounds.
			number = max(-math.MaxFloat32, min(math.MaxFloat32, number))
			values = append(values, strconv.FormatFloat(number, 'f', -1, 64))
		}
		given[name] = strings.Join(values, ", ")
	}
	ctx.RedirectedOps = append(ctx.RedirectedOps, evaluator.RedirectedOp{To: ref, Controller: cns.Controller{Type: ctrl.Type, Parameters: given}})
	return nil
}
