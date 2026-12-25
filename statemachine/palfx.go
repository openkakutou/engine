package statemachine

import (
	"fmt"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	RegisterController("PalFX", applyPalFX)
}

// applyPalFX is the PalFX controller (palFX.Run, bytecode.go:6599-6630): it
// reports the event, and sets the fighter's own PalFX afresh from its
// parameters, with the invertblend of a MUGEN 1.1 character when it writes
// none. A helper that shares its maker's PalFX (no ownpal) changes nothing.
// shortcut: redirectid is not read.
func applyPalFX(ctrl cns.Controller, ctx *evaluator.Context) error {
	ctx.Events = append(ctx.Events, controllerEvent("PalFX", ctrl, ctx))
	if ctx.SharesPalFX {
		return nil
	}
	pf := evaluator.NewPalFX(defaultInvertBlend(ctx))
	if err := readPalFX(ctrl, ctx, "", &pf); err != nil {
		return err
	}
	ctx.PalFX = pf
	return nil
}

// applyRemapPal is the RemapPal controller (remapPal.Run, bytecode.go:12052-12085):
// it reports the event and records the remap for the engine to keep on the
// palfx of the fighter it is for, itself (the one it shares for a helper
// without ownpal) or the player redirectid names. source and dest are read as
// the controller does: a second number not written is 0, and a dest not written
// is -1, which resets the source to itself.
// shortcut: the id of a helper is not a redirectid (helper ids are not
// modelled, evaluator.slotOfID): it names nobody, with a warning.
func applyRemapPal(ctrl cns.Controller, ctx *evaluator.Context) error {
	// The remap is read from the event's values: evaluating the parameters a
	// second time would draw a random palette twice.
	event := eventOf("RemapPal", ctrl, ctx, []string{"redirectid", "source", "dest"})
	ctx.Events = append(ctx.Events, event)
	for _, p := range event.Params {
		if p.Name != "redirectid" && len(p.Values) == 0 {
			return nil // a palette that does not evaluate remaps nothing
		}
	}
	op := evaluator.PalRemapOp{Target: -1, Source: palettePair(event.Param("source")), Dest: palettePair(event.Param("dest"))}
	if _, redirected := ctrl.Parameters["redirectid"]; redirected {
		values := event.Param("redirectid").Values
		if len(values) == 0 {
			return fmt.Errorf("RemapPal redirectid %q does not evaluate", ctrl.Parameters["redirectid"])
		}
		slot, found := ctx.SlotOfID(int(values[0]))
		if !found {
			ctx.Warnings = append(ctx.Warnings, fmt.Sprintf("invalid RedirectID for RemapPal: %d", int(values[0])))
			return nil
		}
		op.Target = slot
	}
	ctx.QueuePalRemap(op)
	return nil
}

// palettePair is the palette (group, item) a parameter of RemapPal names:
// {-1, 0} when it is not written (bytecode.go:12066-12067).
func palettePair(p evaluator.EventParam) [2]int {
	pair := [2]int{-1, 0}
	for i, v := range p.Values[:min(len(p.Values), len(pair))] {
		pair[i] = int(v)
	}
	return pair
}

// defaultInvertBlend is the invertblend a PalFX of the fighter starts with:
// -2 for a MUGEN 1.1 character (bytecode.go:6615-6619), else 0.
func defaultInvertBlend(ctx *evaluator.Context) int {
	if ctx.MugenVersion == [2]int{1, 1} && !ctx.IkemenChar {
		return -2
	}
	return 0
}

// palFXParts is how many values each list parameter of a PalFX takes at
// least, below which Ikemen GO's compiler refuses the controller
// (compiler_functions.go:1460-1560); a shorter one is left unread here.
var palFXParts = map[string]int{"add": 3, "mul": 3, "sinadd": 3, "sinmul": 3, "sincolor": 2, "sinhue": 2}

// readPalFX reads into pf the PalFX parameters ctrl writes under prefix ("" for
// a PalFX controller, "palfx." for an Explod's or a HitDef's), the others staying as they are
// (palFX.runSub, bytecode.go:6528-6597).
func readPalFX(ctrl cns.Controller, ctx *evaluator.Context, prefix string, pf *evaluator.PalFX) error {
	ops, err := palFXOps(ctrl, ctx, prefix)
	if err != nil {
		return err
	}
	for _, op := range ops {
		evaluator.ApplyPalFXOp(pf, op)
	}
	return nil
}

// palFXScalars and palFXLists are the PalFX parameters of one number and of
// several, in the order palFX.runSub reads them.
var (
	palFXScalars = [...]string{"time", "color", "hue", "invertall", "invertblend"}
	palFXLists   = [...]string{"add", "mul", "sinadd", "sinmul", "sincolor", "sinhue"}
)

// palFXOps are the PalFX parameters ctrl writes under prefix, in the order
// palFX.runSub reads them, to apply to a PalFX now or, for a ModifyExplod, to each
// explod it reaches later.
func palFXOps(ctrl cns.Controller, ctx *evaluator.Context, prefix string) ([]evaluator.PalFXOp, error) {
	var ops []evaluator.PalFXOp
	for _, key := range palFXScalars {
		v, ok, err := evalOptional(ctrl, palFXName(prefix, key), ctx)
		if err != nil {
			return nil, err
		}
		if ok {
			ops = append(ops, evaluator.PalFXOp{Key: key, Scalar: v})
		}
	}
	for _, key := range palFXLists {
		values, err := palFXList(ctrl, ctx, palFXName(prefix, key), palFXParts[key])
		if err != nil {
			return nil, err
		}
		if values != nil {
			ops = append(ops, evaluator.PalFXOp{Key: key, List: values})
		}
	}
	return ops, nil
}

// explodPalFXNames are the names of the PalFX parameters of a controller that is
// not a PalFX ("palfx.time"), by their own, built once so that reading them
// builds no text.
var explodPalFXNames = func() map[string]string {
	names := map[string]string{}
	for _, key := range append(palFXScalars[:], palFXLists[:]...) {
		names[key] = "palfx." + key
	}
	return names
}()

// writesPalFX reports a controller that is not a PalFX writing a PalFX parameter.
func writesPalFX(ctrl cns.Controller) bool {
	for _, name := range explodPalFXNames {
		if _, written := ctrl.Parameters[name]; written {
			return true
		}
	}
	return false
}

// palFXName is the parameter key as written under prefix.
func palFXName(prefix, key string) string {
	if prefix == "palfx." {
		return explodPalFXNames[key]
	}
	return prefix + key
}

// palFXList is the values of the list parameter key, up to four, nil when it is
// not written or has fewer than least.
func palFXList(ctrl cns.Controller, ctx *evaluator.Context, key string, least int) ([]int, error) {
	raw, ok := ctrl.Parameters[key]
	if !ok {
		return nil, nil
	}
	var values []int
	for i, part := range evaluator.SplitList(raw) {
		if i > 3 || part == "" {
			break
		}
		v, err := evalPart(ctrl, key, part, ctx)
		if err != nil {
			return nil, err
		}
		values = append(values, v.Int())
	}
	if len(values) < least {
		return nil, nil
	}
	return values, nil
}

// HitPalFX is the effect a hit of hitDef puts on the fighter it lands on, its numbers resolved
// (ResolveHitDef), ok false when it has none or one that does not evaluate: a HitDef's palfx starts from
// a mul of 255 and needs a time over 0 (char.go:881-883, 12230-12233). It has not run yet: it shows from
// the fighter's next tick.
func HitPalFX(hitDef cns.Controller, ctx *evaluator.Context) (effect evaluator.PalFX, ok bool) {
	if _, written := hitDef.Parameters["palfx.time"]; !written {
		return evaluator.PalFX{}, false
	}
	pf := evaluator.PalFX{Color: 1, Mul: [3]int{255, 255, 255}, Age: -1}
	if err := readPalFX(hitDef, ctx, "palfx.", &pf); err != nil {
		return evaluator.PalFX{}, false
	}
	return pf, pf.Time > 0
}
