// Package hitdetect resolves Clsn (collision box) overlap between two
// fighters each simulation tick: hit boxes (Clsn1, attack) against hurt
// boxes (Clsn2, vulnerable), sourced from each fighter's currently active
// animation frame -- already fully resolved per-frame data exposed by
// character/air (Frame.Clsn1/Clsn2), regardless of whether that frame
// progression is being driven by CNS state-machine execution or .zss
// script execution. This package does not apply damage itself -- it only
// detects and reports collisions as HitEvents for a later package (damage/
// combo) to consume.
//
// A Clsn box's local coordinates increase downward, like screen/sprite
// space (confirmed against a real .air fixture: a standing character's
// Clsn2 box has a more-negative Top near the head and a Bottom of 0 at the
// feet), the opposite of match.Position.Y's "upward is positive"
// convention -- see .vibe/decisions/009 for the coordinate transform this
// implies, and for why this package holds to a zero-allocation result on
// the common zero-hit tick.
package hitdetect

import (
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/match"
)

// HitEvent reports one detected overlap between an attacker's Clsn1 box
// and a defender's Clsn2 box. AttackerBox/DefenderBox are the original,
// untransformed local air.ClsnBox values as found on each fighter's
// current frame -- not the world-space boxes actually compared -- so a
// consumer can trace an event back to the source .air data; recomputing
// world space from a fighter's live Position/Facing plus these values is
// cheap and lossless.
type HitEvent struct {
	Attacker    match.Side
	Defender    match.Side
	AttackerBox air.ClsnBox
	DefenderBox air.ClsnBox
}

// Detect checks both attack directions between state's two fighters --
// SideP1's Clsn1 boxes against SideP2's Clsn2 boxes, and SideP2's against
// SideP1's -- using each fighter's currently active animation frame, and
// returns one HitEvent per overlapping box pair found. frames must be
// indexed by Side the same way state.Fighters is: frames[match.SideP1] is
// P1's current frame, frames[match.SideP2] is P2's.
//
// A frame with no Clsn1 or Clsn2 boxes at all (e.g. an idle frame) simply
// contributes no events for that side -- there is no error path here, only
// geometry over whatever boxes each frame actually has.
func Detect(state *match.MatchState, frames [2]air.Frame) []HitEvent {
	p1, p2 := state.Fighter(match.SideP1), state.Fighter(match.SideP2)
	var events []HitEvent
	events = DetectPair(events, p1, p2, frames[match.SideP1], frames[match.SideP2])
	events = DetectPair(events, p2, p1, frames[match.SideP2], frames[match.SideP1])
	return events
}

// DetectPair appends to events every HitEvent found between attacker's
// Clsn1 boxes (on attackerFrame) and defender's Clsn2 boxes (on
// defenderFrame), and returns the (possibly still-nil) result -- so a tick
// with no overlaps anywhere never allocates. The events name the fighters by
// their own Side. It is Detect's one direction, for a caller that pairs
// fighters itself.
func DetectPair(events []HitEvent, attacker, defender match.FighterState, attackerFrame, defenderFrame air.Frame) []HitEvent {
	return DetectPairIn(events, attacker, 1, defender, 1, attackerFrame, defenderFrame)
}

// DetectPairIn is DetectPair for fighters written in spaces of ratio
// attackerScl and defenderScl to the common 320-wide one (localscl, decision
// 045): the boxes meet in the common space (char.go:10943-10948).
func DetectPairIn(events []HitEvent, attacker match.FighterState, attackerScl float64, defender match.FighterState, defenderScl float64, attackerFrame, defenderFrame air.Frame) []HitEvent {
	for _, hitBox := range attackerFrame.Clsn1 {
		aMinX, aMinY, aMaxX, aMaxY := WorldBoxIn(attacker.Position, attacker.Facing, hitBox, attackerScl)

		for _, hurtBox := range defenderFrame.Clsn2 {
			dMinX, dMinY, dMaxX, dMaxY := WorldBoxIn(defender.Position, defender.Facing, hurtBox, defenderScl)

			if overlaps(aMinX, aMinY, aMaxX, aMaxY, dMinX, dMinY, dMaxX, dMaxY) {
				events = append(events, HitEvent{
					Attacker:    attacker.Side,
					Defender:    defender.Side,
					AttackerBox: hitBox,
					DefenderBox: hurtBox,
				})
			}
		}
	}

	return events
}

// WorldBox transforms box from a fighter's local .air coordinates (Left/
// Right along facing-relative X, Top/Bottom increasing downward) into a
// world-space axis-aligned bounding box: minX/maxX/minY/maxY, in that
// order. facing mirrors the X axis (FacingLeft negates and swaps Left/
// Right); the Y axis is always flipped (worldY = position.Y - localY),
// since match.Position.Y increases upward while a Clsn box's local Y
// increases downward. Both axes are returned already sorted (min <= max)
// regardless of a box's own Left/Top vs. Right/Bottom ordering.
func WorldBox(position match.Position, facing match.Facing, box air.ClsnBox) (minX, minY, maxX, maxY float64) {
	return WorldBoxIn(position, facing, box, 1)
}

// WorldBoxIn is WorldBox for a fighter written in a space of ratio scl to the
// common 320-wide one: the position and the box are each multiplied by scl, in
// float32 (char.go:10943-10948). A scl of 1 leaves them as they are.
func WorldBoxIn(position match.Position, facing match.Facing, box air.ClsnBox, scl float64) (minX, minY, maxX, maxY float64) {
	left, right := float64(box.Left), float64(box.Right)
	if facing == match.FacingLeft {
		left, right = -right, -left
	}
	x := match.ToCommon(position.X, scl)
	minX, maxX = x+match.ToCommon(left, scl), x+match.ToCommon(right, scl)
	if minX > maxX {
		minX, maxX = maxX, minX
	}

	y := match.ToCommon(position.Y, scl)
	minY, maxY = y-match.ToCommon(float64(box.Bottom), scl), y-match.ToCommon(float64(box.Top), scl)
	if minY > maxY {
		minY, maxY = maxY, minY
	}

	return minX, minY, maxX, maxY
}

// overlaps reports whether two axis-aligned bounding boxes, each given as
// (minX, minY, maxX, maxY), intersect. Boxes that only touch at an edge
// (e.g. aMaxX == bMinX) do not count as overlapping.
func overlaps(aMinX, aMinY, aMaxX, aMaxY, bMinX, bMinY, bMaxX, bMaxY float64) bool {
	return aMinX < bMaxX && bMinX < aMaxX && aMinY < bMaxY && bMinY < aMaxY
}

// BoxesOverlap reports whether any attack box of an attacker at attackerPos
// facing attackerFacing overlaps any of defender's boxes, as Detect checks
// two fighters, for a projectile against a fighter.
func BoxesOverlap(attackerPos match.Position, attackerFacing match.Facing, attackBoxes []air.ClsnBox, defenderPos match.Position, defenderFacing match.Facing, hurtBoxes []air.ClsnBox) bool {
	return BoxesOverlapIn(attackerPos, attackerFacing, attackBoxes, 1, defenderPos, defenderFacing, hurtBoxes, 1)
}

// BoxesOverlapIn is BoxesOverlap for two spaces: each side's ratio to the
// common 320-wide space (see WorldBoxIn).
func BoxesOverlapIn(attackerPos match.Position, attackerFacing match.Facing, attackBoxes []air.ClsnBox, attackerScl float64, defenderPos match.Position, defenderFacing match.Facing, hurtBoxes []air.ClsnBox, defenderScl float64) bool {
	for _, a := range attackBoxes {
		aMinX, aMinY, aMaxX, aMaxY := WorldBoxIn(attackerPos, attackerFacing, a, attackerScl)
		for _, d := range hurtBoxes {
			dMinX, dMinY, dMaxX, dMaxY := WorldBoxIn(defenderPos, defenderFacing, d, defenderScl)
			if overlaps(aMinX, aMinY, aMaxX, aMaxY, dMinX, dMinY, dMaxX, dMaxY) {
				return true
			}
		}
	}
	return false
}
