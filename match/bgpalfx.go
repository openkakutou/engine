package match

// BGPalFX is how long the palette effect of the background lasts, for PalFXVar(bg.time).
type BGPalFX struct {
	// Time is what is left of it, -1 for one that lasts.
	Time int `json:"time"`
	// Shown is whether it had begun when the match last stepped: the triggers do not see one asked for in the same tick
	// before (pfx.enable, v1.0.0, system.go:1737 and image.go:281).
	Shown bool `json:"shown"`
}

// Left is PalFXVar(bg.time).
func (b BGPalFX) Left() int {
	if !b.Shown {
		return 0
	}
	return b.Time
}

// Step counts a tick, once everyone has acted (PalFX.step, v1.0.0, image.go:346-349).
func (b *BGPalFX) Step() {
	b.Shown = b.Time != 0
	if b.Time > 0 {
		b.Time--
	}
}
