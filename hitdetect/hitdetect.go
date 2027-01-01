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
	return DetectPairIn(events, attacker, Unscaled, defender, Unscaled, attackerFrame, defenderFrame)
}

// DetectPairIn is DetectPair for fighters written in spaces of ratio
// attackerScl and defenderScl to the common 320-wide one (localscl, decision
// 045): the boxes meet in the common space (char.go:10943-10948).
func DetectPairIn(events []HitEvent, attacker match.FighterState, attackerScl Space, defender match.FighterState, defenderScl Space, attackerFrame, defenderFrame air.Frame) []HitEvent {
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

// Space is what brings a fighter's place and boxes to the common space: Pos is
// its localscl (position), Anim the ratio of the character whose animation it
// shows (boxes, animlocalscl), XScale and YScale that character's size.xscale
// and size.yscale, which scale Clsn1 and Clsn2 (clsnScaleLocal, char.go:10601), and Angle is the angle in degrees a
// TransformClsn turns them by around the fighter, 0 for none.
type Space struct{ Pos, Anim, XScale, YScale, Angle float64 }

// Unscaled is the space of a fighter 320 wide whose scale is 1.
var Unscaled = Space{Pos: 1, Anim: 1, XScale: 1, YScale: 1}

// boxEdge is a box edge times the character's scale, then to the common space,
// in float32; untouched when both are 1.
func boxEdge(v, scale, anim float64) float64 {
	if scale != 1 {
		v = float64(float32(v) * float32(scale))
	}
	return match.ToCommon(v, anim)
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
	return WorldBoxIn(position, facing, box, Unscaled)
}

// WorldBoxIn is WorldBox for a fighter written in another space: the position
// is multiplied by sp.Pos and the box by its character's scale and sp.Anim, in
// float32 (char.go:10595-10706, 10943-10948). Unscaled leaves them as they are.
func WorldBoxIn(position match.Position, facing match.Facing, box air.ClsnBox, sp Space) (minX, minY, maxX, maxY float64) {
	return WorldEdgesIn(position, facing, Edges{float64(box.Left), float64(box.Top), float64(box.Right), float64(box.Bottom)}, sp)
}

// Edges is a box whose edges are not whole numbers, as an OverrideClsn gives them: left, top, right and bottom as a .air file
// writes them, y down.
type Edges struct{ Left, Top, Right, Bottom float64 }

// WorldEdgesIn is WorldBoxIn for a box of Edges.
func WorldEdgesIn(position match.Position, facing match.Facing, box Edges, sp Space) (minX, minY, maxX, maxY float64) {
	minX, minY, maxX, maxY = worldEdgesAsTested(position, facing, box, sp)
	if minY > maxY {
		minY, maxY = maxY, minY
	}
	return minX, minY, maxX, maxY
}

// worldEdgesAsTested is WorldEdgesIn with its y edges as clsnOverlap finds them: the edges x are put in order, but a box
// whose scale y is negative stays upside down, its top below its bottom, and is tested so (system.go:2112-2150, where only the
// x edges follow the facing).
func worldEdgesAsTested(position match.Position, facing match.Facing, box Edges, sp Space) (minX, minY, maxX, maxY float64) {
	left, right := boxEdge(box.Left, sp.XScale, sp.Anim), boxEdge(box.Right, sp.XScale, sp.Anim)
	if facing == match.FacingLeft {
		left, right = -right, -left
	}
	x := match.ToCommon(position.X, sp.Pos)
	minX, maxX = match.Float32(x+left), match.Float32(x+right)
	if minX > maxX {
		minX, maxX = maxX, minX
	}
	y := match.ToCommon(position.Y, sp.Pos)
	minY = match.Float32(y - boxEdge(box.Bottom, sp.YScale, sp.Anim))
	maxY = match.Float32(y - boxEdge(box.Top, sp.YScale, sp.Anim))
	return minX, minY, maxX, maxY
}

// Rect is an axis-aligned box in the common space, y up.
type Rect struct{ MinX, MinY, MaxX, MaxY float64 }

// Touches reports whether two boxes intersect, an edge in common being enough.
func (r Rect) Touches(o Rect) bool {
	return overlaps(r.MinX, r.MinY, r.MaxX, r.MaxY, o.MinX, o.MinY, o.MaxX, o.MaxY)
}

// overlaps reports whether two axis-aligned bounding boxes, each given as
// (minX, minY, maxX, maxY), intersect. Boxes that only touch at an edge
// (e.g. aMaxX == bMinX) do overlap, as in Ikemen GO (RectIntersectAABB, common.go:352).
func overlaps(aMinX, aMinY, aMaxX, aMaxY, bMinX, bMinY, bMaxX, bMaxY float64) bool {
	return aMinX <= bMaxX && bMinX <= aMaxX && aMinY <= bMaxY && bMinY <= aMaxY
}

// BoxesOverlap reports whether any attack box of an attacker at attackerPos
// facing attackerFacing overlaps any of defender's boxes, as Detect checks
// two fighters, for a projectile against a fighter.
func BoxesOverlap(attackerPos match.Position, attackerFacing match.Facing, attackBoxes []air.ClsnBox, defenderPos match.Position, defenderFacing match.Facing, hurtBoxes []air.ClsnBox) bool {
	return BoxesOverlapIn(attackerPos, attackerFacing, attackBoxes, Unscaled, defenderPos, defenderFacing, hurtBoxes, Unscaled)
}

// BoxesOverlapIn is BoxesOverlap for two spaces: each side's ratio to the
// common 320-wide space (see WorldBoxIn).
func BoxesOverlapIn(attackerPos match.Position, attackerFacing match.Facing, attackBoxes []air.ClsnBox, attackerScl Space, defenderPos match.Position, defenderFacing match.Facing, hurtBoxes []air.ClsnBox, defenderScl Space) bool {
	for _, a := range attackBoxes {
		attack := edgesOf(a)
		for _, d := range hurtBoxes {
			if edgesTouch(attackerPos, attackerFacing, attack, attackerScl, defenderPos, defenderFacing, edgesOf(d), defenderScl) {
				return true
			}
		}
	}
	return false
}

// EdgesOverlapIn is BoxesOverlapIn for boxes of Edges.
func EdgesOverlapIn(attackerPos match.Position, attackerFacing match.Facing, attackBoxes []Edges, attackerScl Space, defenderPos match.Position, defenderFacing match.Facing, hurtBoxes []Edges, defenderScl Space) bool {
	for _, a := range attackBoxes {
		for _, d := range hurtBoxes {
			if edgesTouch(attackerPos, attackerFacing, a, attackerScl, defenderPos, defenderFacing, d, defenderScl) {
				return true
			}
		}
	}
	return false
}

// edgesTouch is clsnOverlap (v1.0.0, system.go:2092-2160) for one pair of boxes: turned when either has an angle, else tested
// as they stand.
func edgesTouch(attackerPos match.Position, attackerFacing match.Facing, a Edges, attackerScl Space, defenderPos match.Position, defenderFacing match.Facing, d Edges, defenderScl Space) bool {
	if attackerScl.Angle != 0 || defenderScl.Angle != 0 {
		return turnedOverlap(turnedBoxIn(attackerPos, attackerFacing, a, attackerScl), turnedBoxIn(defenderPos, defenderFacing, d, defenderScl))
	}
	aMinX, aMinY, aMaxX, aMaxY := worldEdgesAsTested(attackerPos, attackerFacing, a, attackerScl)
	dMinX, dMinY, dMaxX, dMaxY := worldEdgesAsTested(defenderPos, defenderFacing, d, defenderScl)
	return overlaps(aMinX, aMinY, aMaxX, aMaxY, dMinX, dMinY, dMaxX, dMaxY)
}

// edgesOf is a box of a frame as Edges, its corners in order.
func edgesOf(box air.ClsnBox) Edges {
	return Edges{
		Left: float64(min(box.Left, box.Right)), Top: float64(min(box.Top, box.Bottom)),
		Right: float64(max(box.Left, box.Right)), Bottom: float64(max(box.Top, box.Bottom)),
	}
}
