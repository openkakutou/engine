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
// a PalFX controller, "palfx." for an Explod's), the others staying as they are
// (palFX.runSub, bytecode.go:6528-6597).
func readPalFX(ctrl cns.Controller, ctx *evaluator.Context, prefix string, pf *evaluator.PalFX) error {
	for _, key := range [...]string{"time", "color", "hue", "invertall", "invertblend"} {
		v, ok, err := evalOptional(ctrl, prefix+key, ctx)
		if err != nil {
			return err
		}
		if ok {
			setPalFXScalar(pf, key, v)
		}
	}
	for _, key := range [...]string{"add", "mul", "sinadd", "sinmul", "sincolor", "sinhue"} {
		values, err := palFXList(ctrl, ctx, prefix+key, palFXParts[key])
		if err != nil {
			return err
		}
		if values != nil {
			setPalFXList(pf, key, values)
		}
	}
	return nil
}

// setPalFXScalar stores the single-valued parameter key.
func setPalFXScalar(pf *evaluator.PalFX, key string, v float64) {
	switch key {
	case "time":
		pf.Time = int(v)
	case "color":
		pf.Color = float64(float32(v) / 256)
	case "hue":
		pf.Hue = float64(float32(v) / 512)
	case "invertall":
		pf.InvertAll = v != 0
	case "invertblend":
		pf.InvertBlend = min(max(int(v), -1), 2)
	}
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

// setPalFXList stores the list parameter key. For the sin ones a negative
// cycle time is its absolute value and turns the values over; a missing cycle
// time leaves the one there was (bytecode.go:6544-6591).
func setPalFXList(pf *evaluator.PalFX, key string, values []int) {
	switch key {
	case "add":
		copy(pf.Add[:], values)
	case "mul":
		copy(pf.Mul[:], values)
	case "sinadd":
		pf.SinAdd, pf.CycleTime[0] = sinValues(values, 3, pf.CycleTime[0])
	case "sinmul":
		pf.SinMul, pf.CycleTime[1] = sinValues(values, 3, pf.CycleTime[1])
	case "sincolor":
		sin, cycle := sinValues(values, 1, pf.CycleTime[2])
		pf.SinColor, pf.CycleTime[2] = sin[0], cycle
	case "sinhue":
		sin, cycle := sinValues(values, 1, pf.CycleTime[3])
		pf.SinHue, pf.CycleTime[3] = sin[0], cycle
	}
}

// sinValues splits a sin parameter into its n amplitudes and its cycle time,
// the amplitudes turned over for a negative cycle time.
func sinValues(values []int, n, cycle int) ([3]int, int) {
	side := 1
	if len(values) > n {
		cycle = values[n]
		if cycle < 0 {
			cycle = -cycle
			side = -1
		}
	}
	var amplitudes [3]int
	for i := 0; i < n; i++ {
		amplitudes[i] = values[i] * side
	}
	return amplitudes, cycle
}
