package combat

import (
	"math"
	"strings"
	"testing"
)

// A HitDef is read, then what it leaves out is filled (HitDef.reset and finalizeParams, v1.0.0, char.go:685-1010):
// what depends on another value waits for the fill.
func TestReadHitDefAt_LeavesWhatDependsOnAnotherValueForTheFill(t *testing.T) {
	params := map[string]string{"ground.velocity": "-5, -3", "air.velocity": "-2, -4", "animtype": "Hard", "getpower": "30"}
	read := readHitDefAt(params, 1)
	if read.AirAnimType != Unwritten || read.FallAnimType != Unwritten || read.AirType != Unwritten || read.GuardPauseTime != [2]int{Unwritten, Unwritten} {
		t.Errorf("types %d, %d, %d, guard pause time %v, want all unset", read.AirAnimType, read.FallAnimType, read.AirType, read.GuardPauseTime)
	}
	if !math.IsNaN(read.GuardVelocityX) || !math.IsNaN(read.DownVelocityX) {
		t.Errorf("guard velocity %v, down velocity %v, want both unset (NaN)", read.GuardVelocityX, read.DownVelocityX)
	}
	read.fill()
	if read.AirAnimType != 2 || read.FallAnimType != 3 || read.GuardVelocityX != -5 || read.DownVelocityY != -4 || read.GetPower != [2]int{30, 15} || !read.ForceStand {
		t.Errorf("filled = %+v, want air.animtype 2, fall.animtype 3, guard velocity -5, down velocity y -4, getpower 30, 15 and forcestand", read)
	}
}

// A part of a value that ModifyProjectile leaves out is 0, written, for each value of a group (bytecode.go:8903-8932, 9107-9148,
// 9181-9296, 9457-9466).
func TestOverlay_APartLeftOut_IsZeroForEachValueOfAGroup(t *testing.T) {
	full := map[string]string{
		"pausetime": "8, 9", "guard.pausetime": "5, 6", "getpower": "30, 7", "givepower": "20, 8", "redlife": "4, 6",
		"air.velocity": "-3, -2", "down.velocity": "-6, -5", "airguard.velocity": "-4, -1", "mindist": "-10, -20", "maxdist": "10, 20",
	}
	only := map[string]string{}
	for key, value := range full {
		only[key] = value[:strings.Index(value, ",")]
	}
	p := ParseHitDef(full)
	p.Overlay(only)
	for name, got := range map[string]bool{
		"pausetime":         p.PauseTime == [2]int{8, 0},
		"guard.pausetime":   p.GuardPauseTime == [2]int{5, 0},
		"getpower":          p.GetPower == [2]int{30, 0},
		"givepower":         p.GivePower == [2]int{20, 0},
		"redlife":           p.RedLife == [2]int{4, 0} && p.HasRedLife == [2]bool{true, true},
		"air.velocity":      p.AirVelocityX == -3 && p.AirVelocityY == 0,
		"down.velocity":     p.DownVelocityX == -6 && p.DownVelocityY == 0,
		"airguard.velocity": p.AirGuardVelocityX == -4 && p.AirGuardVelocityY == 0,
		"mindist":           p.MinDist == [2]float64{-10, 0} && p.HasMinDist == [2]bool{true, true},
		"maxdist":           p.MaxDist == [2]float64{10, 0} && p.HasMaxDist == [2]bool{true, true},
	} {
		if !got {
			t.Errorf("%s written with one value: the second part is not 0 (%+v)", name, p)
		}
	}
}

// Overlay writes what its parameters name and leaves the rest as it is; a part of a value it leaves out is 0, written
// (modifyProjectile.Run, v1.0.0, bytecode.go:8433-9560).
func TestOverlay_WritesOnlyWhatItNames(t *testing.T) {
	p := ParseHitDef(map[string]string{"pausetime": "8, 9", "guard.pausetime": "5", "airguard.velocity": "-3, -2", "redlife": "4, 6", "mindist": "-10, -20", "ground.velocity": "-5, -3"})
	p.Overlay(map[string]string{"guard.pausetime": "3", "airguard.velocity": "-7", "redlife": "8", "mindist": "-1", "ground.velocity": "-9"})
	if p.GuardPauseTime != [2]int{3, 0} || p.PauseTime != [2]int{8, 9} {
		t.Errorf("guard pause time %v, pause time %v, want 3, 0 and 8, 9", p.GuardPauseTime, p.PauseTime)
	}
	if p.AirGuardVelocityX != -7 || p.AirGuardVelocityY != 0 {
		t.Errorf("airguard velocity = %v, %v, want -7, 0", p.AirGuardVelocityX, p.AirGuardVelocityY)
	}
	if p.RedLife != [2]int{8, 0} || p.HasRedLife != [2]bool{true, true} {
		t.Errorf("redlife = %v written %v, want 8, 0 both written", p.RedLife, p.HasRedLife)
	}
	if p.MinDist != [2]float64{-1, 0} || p.HasMinDist != [2]bool{true, true} {
		t.Errorf("mindist = %v written %v, want -1, 0 both written", p.MinDist, p.HasMinDist)
	}
	if p.GroundVelocityX != -9 || p.GroundVelocityY != -3 {
		t.Errorf("ground velocity = %v, %v, want -9, -3: ground.velocity gives its parts one by one", p.GroundVelocityX, p.GroundVelocityY)
	}
}

// snap only gives mindist and maxdist their value when the HitDef is filled: written later it changes nothing
// (finalizeParams, char.go:966-974; modifyProjectile.Run writes hitdef.snap alone, bytecode.go).
func TestOverlay_SnapWrittenLater_LeavesMinAndMaxDist(t *testing.T) {
	p := ParseHitDef(map[string]string{"snap": "-4, 2"})
	if p.MinDist != [2]float64{-4, 2} || p.MaxDist != [2]float64{-4, 2} {
		t.Fatalf("mindist %v, maxdist %v, want -4, 2 each from snap", p.MinDist, p.MaxDist)
	}
	p.Overlay(map[string]string{"snap": "9, 9"})
	if p.MinDist != [2]float64{-4, 2} || p.MaxDist != [2]float64{-4, 2} {
		t.Errorf("mindist %v, maxdist %v after snap 9, 9, want -4, 2 as before", p.MinDist, p.MaxDist)
	}
}

// An empty or invalid phase is not written: the compiler ignores an empty parameter (compiler.go:6161-6165), and the phase then
// follows the frequency.
func TestParseHitDef_AnEmptyOrInvalidPhase_IsNotWritten(t *testing.T) {
	for _, raw := range []string{"", "  ", "abc"} {
		p := ParseHitDef(map[string]string{"fall.envshake.phase": raw, "fall.envshake.freq": "120", "envshake.phase": raw})
		if p.HasFallEnvShakePhase || p.FallEnvShakePhase != 0 || p.EnvShake.HasPhase {
			t.Errorf("phase %q: fall phase written %v, value %v, envshake phase written %v; want none written and 0", raw, p.HasFallEnvShakePhase, p.FallEnvShakePhase, p.EnvShake.HasPhase)
		}
	}
}

// What a HitDef writes, in the order v1.0.0 reads it: p2stateno makes p2getp1state true, a p2getp1state written after it
// is its own, and a ModifyHitDef or ModifyProjectile that writes p2stateno makes it true again (bytecode.go:7664-7668, 8996-9003).
func TestHitDefParams_GetsStatesOfAttacker_FollowsWhatIsWrittenInOrder(t *testing.T) {
	for _, tc := range []struct {
		name   string
		first  map[string]string
		modify map[string]string
		want   bool
	}{
		{"nothing written", map[string]string{}, nil, false},
		{"p2stateno", map[string]string{"p2stateno": "9400"}, nil, true},
		{"p2getp1state alone", map[string]string{"p2getp1state": "1"}, nil, true},
		{"p2stateno and p2getp1state 0", map[string]string{"p2stateno": "9400", "p2getp1state": "0"}, nil, false},
		{"p2stateno rewritten by a Modify", map[string]string{"p2stateno": "9400", "p2getp1state": "0"}, map[string]string{"p2stateno": "9401"}, true},
		{"p2getp1state rewritten by a Modify", map[string]string{"p2stateno": "9400"}, map[string]string{"p2getp1state": "0"}, false},
	} {
		params := ParseHitDef(tc.first)
		if tc.modify != nil {
			params.Overlay(tc.modify)
		}
		if got := params.GetsStatesOfAttacker(); got != tc.want {
			t.Errorf("%s: gets the attacker's states %v, want %v", tc.name, got, tc.want)
		}
	}
}
