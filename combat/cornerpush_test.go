package combat

import (
	"math"
	"testing"
)

func wantCorner(t *testing.T, got [5]float64, want [5]float64) {
	t.Helper()
	for i := range got {
		if math.Abs(got[i]-want[i]) > 1e-5 {
			t.Errorf("corner push group %d = %v, want %v (all: %v, want %v)", i, got[i], want[i], got, want)
		}
	}
}

// An Ikemen GO character's absent veloff is the HitDef's ground.velocity x,
// the other groups taking the ground one, and its absent velmul is -1: the
// getter's own friction (v1.0.0, char.go:919-933).
func TestParseHitDef_IkemenCharacterCornerPushDefaultsToTheGroundVelocity(t *testing.T) {
	p := ParseHitDef(map[string]string{"ground.velocity": "-5", "guard.velocity": "-9"})
	off, mul := p.CornerPush(true, false)
	wantCorner(t, off, [5]float64{-5, -5, -5, -5, -5})
	wantCorner(t, mul, [5]float64{-1, -1, -1, -1, -1})

	// In the air it has none, as a MUGEN character's (v1.0.0, char.go:919-921).
	off, _ = p.CornerPush(true, true)
	wantCorner(t, off, [5]float64{})
}

// A MUGEN character's absent ground veloff is 1.3 times guard.velocity (the
// ground velocity x when absent) for a ground attack, 0 for an attack in the
// air, with a velmul of 0.7 (v1.0.0, char.go:919-925, 9750-9761).
func TestParseHitDef_MugenCharacterCornerPushDefaultsToGuardVelocityTimes1Point3(t *testing.T) {
	p := ParseHitDef(map[string]string{"ground.velocity": "-5", "guard.velocity": "-6"})
	off, mul := p.CornerPush(false, false)
	wantCorner(t, off, [5]float64{-7.8, -7.8, -7.8, -7.8, -7.8})
	wantCorner(t, mul, [5]float64{0.7, 0.7, 0.7, 0.7, 0.7})

	off, _ = p.CornerPush(false, true)
	wantCorner(t, off, [5]float64{0, 0, 0, 0, 0})

	p = ParseHitDef(map[string]string{"ground.velocity": "-5"})
	off, _ = p.CornerPush(false, false)
	wantCorner(t, off, [5]float64{-6.5, -6.5, -6.5, -6.5, -6.5})
}

// A written value is kept in its own group; the groups that are not written
// take the ground's, for both the distance and the multiplier.
func TestParseHitDef_WrittenCornerPushValuesAreKeptAndTheOthersFollowTheGroundOnes(t *testing.T) {
	p := ParseHitDef(map[string]string{
		"ground.velocity":            "-5",
		"ground.cornerpush.veloff":   "-2",
		"guard.cornerpush.veloff":    "-3",
		"airguard.cornerpush.velmul": "0.25",
		"ground.cornerpush.velmul":   "0.5",
	})
	off, mul := p.CornerPush(true, false)
	wantCorner(t, off, [5]float64{-2, -2, -2, -3, -2})
	wantCorner(t, mul, [5]float64{0.5, 0.5, 0.5, 0.5, 0.25})
}
