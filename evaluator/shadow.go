package evaluator

// ShadowModifiers are what ModifyShadow or ModifyReflection changed in how a
// fighter's shadow or reflection is drawn this tick (Ikemen GO's shadowColor,
// shadowIntensity, ..., char.go:12443-12466, drawn at 13630-13745). They go back to
// nothing at each unfrozen tick, so the host reads them from the tick that
// drew the fighter. The zero value is Ikemen GO's reset: the stage's color,
// intensity, scale and projection, no offset, the fighter's own animation, the
// fighter's transform kept.
//
// Offset and Window are in the fighter's own units, added to the stage's shadow
// offset and size.shadowoffset (the host scales them by the fighter's localcoord).
// shortcut: the shader parameters of the controllers are not read.
type ShadowModifiers struct {
	// HasColor tells that Color (r, g, b, 0 to 255) replaces the stage's.
	HasColor bool
	Color    [3]int
	// HasIntensity tells that Intensity (0 to 255) replaces the stage's.
	HasIntensity bool
	Intensity    int
	// DropTransform is keeptransform = 0: the shadow does not take the fighter's own
	// transforms (angle, shear, scale of the animation).
	DropTransform bool
	// Offset is added to the shadow's place, x and y.
	Offset [2]float64
	// Window clips the shadow, x, y, width, height, all 0 for none.
	Window [4]float64
	// XScale and YScale replace the stage's shadow scales when not 0; XShear, Angle,
	// XAngle and YAngle turn and shear it.
	XScale, YScale, XShear float64
	Angle, XAngle, YAngle  float64
	// HasProjection tells that Projection (0 orthographic, 1 perspective, 2 perspective2)
	// replaces the stage's; FocalLength is the focal length for the perspective ones.
	HasProjection bool
	Projection    int
	FocalLength   float64
	// HasAnim tells that the shadow is drawn with another animation: AnimNo of the
	// fightfx prefix AnimFFX ("" for the fighter's own, "f" the common fightfx), at its
	// element AnimElem (0 for the first); AnimPlayerNo and SpritePlayerNo are the player
	// numbers (1 and up) the animation and its sprites come from, 0 for the fighter's.
	HasAnim                      bool
	AnimFFX                      string
	AnimNo, AnimElem             int
	AnimPlayerNo, SpritePlayerNo int
}

// ShadowAlpha is the alpha the fighter's shadow is drawn at: 255 less the
// destination alpha of its Trans controller this tick, 255 when there is none
// (ss.shadowAlpha = 255 - c.alpha[1], char.go:13667). The blend of the animation's
// own frame is not part of it.
func (c *Context) ShadowAlpha() int { return 255 - c.TransAlpha[1] }

// HitShakeOffset is the shake of a fighter being hit: while its hit shake time lasts, on
// every other tick of its state, it is drawn one unit toward the way it does not face
// (charSD.pos[0] -= c.facing, char.go:13619-13621), shadow and reflection with it. The
// value is in the fighter's own units, added to the x of what is drawn.
func (c *Context) HitShakeOffset() float64 {
	if c.GetHit.HitShakeTime > 0 && c.Time&1 != 0 {
		return -facingSign(c.Facing)
	}
	return 0
}
