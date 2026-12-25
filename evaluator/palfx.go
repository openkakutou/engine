package evaluator

// PalFX is the colour effect of a PalFX controller, or of an Explod's palfx
// parameters, as Ikemen GO's PalFXDef (image.go:29-48) holds it after
// palFX.runSub (bytecode.go:6528-6597) read it. A fresh one is NewPalFX; the
// zero value has time 0, which is no effect at all.
//
// Colour is the colour over 256 (1 leaves it), Hue the hue over 512, Add and
// Mul the colour channels' addition and multiplier (256 leaves it). SinAdd,
// SinMul, SinColor and SinHue swing the same by a sine of CycleTime's period
// (CycleTime[0] for SinAdd, [1] SinMul, [2] SinColor, [3] SinHue), at the age
// Age: SinAdd[i] * sin(2 pi * (Age mod CycleTime[0]) / CycleTime[0]), the first
// half of a cycle time of 2 shifted by a quarter (image.go:210-285). Time is
// how many ticks it shows, -1 for ever.
// shortcut: the interpolation parameters are not read.
type PalFX struct {
	Time             int
	Color, Hue       float64
	Add, Mul         [3]int
	SinAdd, SinMul   [3]int
	SinColor, SinHue int
	CycleTime        [4]int
	InvertAll        bool
	InvertBlend      int
	// Age is how many ticks it has run: 0 in the tick it was set, -1 in the tick of the
	// hit that gave it, which it does not show yet. The engine counts it, the effect is the same every tick of the same Age.
	Age int
}

// NewPalFX is the PalFX a controller starts from (newPalFXDef, image.go:50-57,
// with the invertblend of the controller that makes it): the identity.
func NewPalFX(invertBlend int) PalFX {
	return PalFX{Color: 1, Mul: [3]int{256, 256, 256}, InvertBlend: invertBlend}
}

// Active reports whether the effect shows at this Age: Ikemen GO's enable is a
// time other than 0 (image.go:287-290), and time counts down by one a tick
// (image.go:340-348), a negative time never.
func (p PalFX) Active() bool {
	if p.Age < 0 {
		return false
	}
	if p.Time < 0 {
		return true
	}
	return p.Age < p.Time
}
