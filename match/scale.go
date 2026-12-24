package match

// ToCommon is a length of a space of ratio scl in the common 320-wide space:
// x * scl in float32, as Ikemen GO's `pos * localscl`. A ratio of 1 returns x
// as it is, so that a match of 320-wide fighters keeps its float64 numbers.
func ToCommon(x, scl float64) float64 {
	if scl == 1 {
		return x
	}
	return float64(float32(x) * float32(scl))
}

// FromCommon is a length of the common space in the space of ratio scl:
// x / scl in float32, as Ikemen GO's `/ c.localscl`. A ratio of 1 returns x.
func FromCommon(x, scl float64) float64 {
	if scl == 1 {
		return x
	}
	return float64(float32(x) / float32(scl))
}

// Rescale is a speed, acceleration or length written in the space of ratio from,
// read in the space of ratio to: v * (from / to) with the ratio taken in float32
// first, as Ikemen GO's `scaleratio := c.localscl / getter.localscl`
// (char.go:11684). Two spaces of the same ratio return v as it is.
func Rescale(v, from, to float64) float64 {
	if from == to {
		return v
	}
	return float64(float32(v) * (float32(from) / float32(to)))
}

// Float32 is x rounded to a float32, what Ikemen GO's float32 velocities hold
// after each operation on them.
func Float32(x float64) float64 {
	return float64(float32(x))
}

// Float32 is the position with each coordinate rounded to a float32: Ikemen GO's
// positions are float32, and each store rounds.
func (p Position) Float32() Position {
	return Position{X: Float32(p.X), Y: Float32(p.Y)}
}
