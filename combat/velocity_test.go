package combat

import "testing"

// The third number of a velocity is its z (v1.0.0, compiler_functions.go, hitDefSub).
func TestParseHitDef_AVelocityOfThreeNumbersKeepsItsY(t *testing.T) {
	p := ParseHitDef(map[string]string{"ground.velocity": "-6, -3, 1", "air.velocity": "-4,-5,2", "down.velocity": "-1, -7, 2", "airguard.velocity": "-2, -8, 2"})
	got := [4]float64{p.GroundVelocityY, p.AirVelocityY, p.DownVelocityY, p.AirGuardVelocityY}
	if want := [4]float64{-3, -5, -7, -8}; got != want {
		t.Errorf("the y of ground, air, down and airguard.velocity = %v, want %v", got, want)
	}
}
