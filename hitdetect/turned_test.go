package hitdetect

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/match"
)

// A box that a fighter's Clsn angle turns is tested as v1.0.0's clsnOverlap does (system.go:2092-2160): each box is turned
// around the place of its fighter by -Rad(angle * facing) (y down), a positive angle turning it counter-clockwise for
// a fighter facing right, and the two turned boxes are tested on the axes of their edges (RectIntersect, common.go:269-331).
func TestBoxesOverlapIn_AnAngle_TurnsTheBoxesAroundTheFighter(t *testing.T) {
	// A hit box 30 to 40 in front of a fighter on the ground, and a hurt box 30 to 40 above another at the same place.
	front := []air.ClsnBox{{Left: 30, Top: -5, Right: 40, Bottom: 5}}
	above := []air.ClsnBox{{Left: -5, Top: -40, Right: 5, Bottom: -30}}
	at := match.Position{}
	for _, c := range []struct {
		name   string
		angle  float64
		facing match.Facing
		want   bool
	}{
		{"no angle", 0, match.FacingRight, false},
		{"90 degrees lifts it", 90, match.FacingRight, true},
		{"minus 90 lowers it", -90, match.FacingRight, false},
		{"a fighter facing left lifts it too: the angle follows the facing", 90, match.FacingLeft, true},
		{"a fighter facing left and minus 90 lowers it", -90, match.FacingLeft, false},
		{"45 degrees is not enough", 45, match.FacingRight, false},
	} {
		attacker := Unscaled
		attacker.Angle = c.angle
		got := BoxesOverlapIn(at, c.facing, front, attacker, at, match.FacingRight, above, Unscaled)
		if got != c.want {
			t.Errorf("%s: touch %v, want %v", c.name, got, c.want)
		}
	}
}

// Without an angle on either side the test is the one with no turn: a box whose edge touches another does.
func TestBoxesOverlapIn_NoAngle_StillCountsATouchingEdge(t *testing.T) {
	a := []air.ClsnBox{{Left: 0, Top: -10, Right: 10, Bottom: 0}}
	b := []air.ClsnBox{{Left: 10, Top: -10, Right: 20, Bottom: 0}}
	if !BoxesOverlapIn(match.Position{}, match.FacingRight, a, Unscaled, match.Position{}, match.FacingRight, b, Unscaled) {
		t.Error("boxes whose edges touch do not overlap")
	}
}

// A negative scale flips the box as the facing does, but the angle follows the facing of the fighter as it is: a box flipped
// twice, in front of a fighter facing left, is turned up by an angle of minus 90.
func TestBoxesOverlapIn_ANegativeScale_FlipsTheBoxAndKeepsTheAngleSideOfTheFacing(t *testing.T) {
	front := []air.ClsnBox{{Left: 30, Top: -5, Right: 40, Bottom: 5}}
	above := []air.ClsnBox{{Left: -5, Top: -40, Right: 5, Bottom: -30}}
	flipped := Unscaled
	flipped.XScale, flipped.Angle = -1, -90
	if !BoxesOverlapIn(match.Position{}, match.FacingLeft, front, flipped, match.Position{}, match.FacingRight, above, Unscaled) {
		t.Error("a box flipped twice and turned by -90 on a fighter facing left does not reach above it")
	}
}

// A negative scale y with no angle leaves the box upside down, its top below its bottom, and it is tested so (clsnOverlap, v1.0.0,
// system.go:2112-2150): a box from 0 to 50 up, turned over, no longer touches one 5 above and below the ground, where put
// back in order it would.
func TestBoxesOverlapIn_ANegativeScaleY_KeepsTheBoxUpsideDown(t *testing.T) {
	tall := []air.ClsnBox{{Left: -10, Top: -50, Right: 10, Bottom: 0}}
	low := []air.ClsnBox{{Left: -10, Top: -5, Right: 10, Bottom: 5}}
	turnedOver := Space{Pos: 1, Anim: 1, XScale: 1, YScale: -1}
	at := match.Position{}
	if BoxesOverlapIn(at, match.FacingRight, tall, turnedOver, at, match.FacingRight, low, Unscaled) {
		t.Error("the box turned over touches the low one, as if put back in order")
	}
	if !BoxesOverlapIn(at, match.FacingRight, tall, Unscaled, at, match.FacingRight, low, Unscaled) {
		t.Error("the box as it is does not touch the low one: the test proves nothing")
	}
}

// The second box turns around the place of its own fighter, not that of the first: a box 30 to 40 in front of a fighter at 100,
// turned by 90, lies 30 to 40 above that fighter, so it touches a box there and not one 130 to 140 above a fighter at 0, where
// it would lie were it turned around the first one (RectRotate around each box's own place, system.go:2150-2156).
func TestBoxesOverlapIn_TheSecondBoxTurnsAroundItsOwnFighter(t *testing.T) {
	front := []air.ClsnBox{{Left: 30, Top: -5, Right: 40, Bottom: 5}}
	turned := Unscaled
	turned.Angle = 90
	for _, c := range []struct {
		name  string
		first []air.ClsnBox
		want  bool
	}{
		{"a box above the fighter it turned around", []air.ClsnBox{{Left: 95, Top: -40, Right: 105, Bottom: -30}}, true},
		{"a box above the first fighter's place", []air.ClsnBox{{Left: -5, Top: -140, Right: 5, Bottom: -130}}, false},
	} {
		got := BoxesOverlapIn(match.Position{}, match.FacingRight, c.first, Unscaled, match.Position{X: 100}, match.FacingRight, front, turned)
		if got != c.want {
			t.Errorf("%s: touch %v, want %v", c.name, got, c.want)
		}
	}
}

// Each turned box tells the two apart along the axes of its own edges: a thin box turned by 45 degrees, a diagonal from the feet
// of its fighter, does not touch a box in the corner that the bounds of its own box cover, whichever of the
// two is turned and comes first (RectIntersect, common.go:289-331).
func TestBoxesOverlapIn_BothTurnedBoxesTellTheTwoApart(t *testing.T) {
	corner := []air.ClsnBox{{Left: 60, Top: -20, Right: 80, Bottom: 0}}
	thin := []air.ClsnBox{{Left: 0, Top: -1, Right: 100, Bottom: 1}}
	turned := Unscaled
	turned.Angle = 45
	at := match.Position{}
	if BoxesOverlapIn(at, match.FacingRight, thin, turned, at, match.FacingRight, corner, Unscaled) {
		t.Error("the first box, turned, touches a box in the corner of its own box")
	}
	if BoxesOverlapIn(at, match.FacingRight, corner, Unscaled, at, match.FacingRight, thin, turned) {
		t.Error("the second box, turned, touches a box in the corner of its own box")
	}
	onIt := []air.ClsnBox{{Left: 30, Top: -40, Right: 40, Bottom: -30}}
	if !BoxesOverlapIn(at, match.FacingRight, thin, turned, at, match.FacingRight, onIt, Unscaled) {
		t.Error("the turned box does not touch a box on its diagonal: the test proves nothing")
	}
}
