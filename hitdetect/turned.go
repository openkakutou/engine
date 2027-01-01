package hitdetect

import (
	"math"

	"github.com/openkakutou/engine/v2/match"
)

// turnedBox is a box as v1.0.0's clsnOverlap takes it (system.go:2092-2160): its edges from the place of its fighter,
// y down, the place and the angle it turns by, all float32.
type turnedBox struct {
	left, top, right, bottom float32
	x, y                     float32
	angle                    float32
}

// turnedBoxIn is box of a fighter at position facing facing in space sp. A negative scale flips the box as the facing
// does; the angle follows the facing as it is (-Rad(angle * anface), char.go:10365-10376, system.go:2155-2156).
func turnedBoxIn(position match.Position, facing match.Facing, box Edges, sp Space) turnedBox {
	sign := float32(1)
	if facing == match.FacingLeft {
		sign = -1
	}
	flipped := facing
	xscale := sp.XScale
	if xscale < 0 {
		xscale = -xscale
		if flipped == match.FacingLeft {
			flipped = match.FacingRight
		} else {
			flipped = match.FacingLeft
		}
	}
	left, right := boxEdge(box.Left, xscale, sp.Anim), boxEdge(box.Right, xscale, sp.Anim)
	if flipped == match.FacingLeft {
		left, right = -right, -left
	}
	radians := float32(sp.Angle) * sign * math.Pi / 180
	return turnedBox{
		left: float32(left), right: float32(right),
		top: float32(boxEdge(box.Top, sp.YScale, sp.Anim)), bottom: float32(boxEdge(box.Bottom, sp.YScale, sp.Anim)),
		x: float32(match.ToCommon(position.X, sp.Pos)), y: -float32(match.ToCommon(position.Y, sp.Pos)),
		angle: -radians,
	}
}

// turnedOverlap is the clsnOverlap test of one box against another when one of the two is turned.
func turnedOverlap(a, b turnedBox) bool {
	first := rotated(a.left+a.x, a.top+a.y, a.right-a.left, a.bottom-a.top, a.x, a.y, a.angle)
	second := rotated(b.left+b.x, b.top+b.y, b.right-b.left, b.bottom-b.top, b.x, b.y, b.angle)
	return !apart(first, second) && !apart(second, first)
}

// rotated is the four corners of the rectangle at x, y of size w by h, turned by angle around cx, cy (RectRotate,
// common.go:269-286).
func rotated(x, y, w, h, cx, cy, angle float32) [4][2]float32 {
	corners := [4][2]float32{{x, y}, {x + w, y}, {x + w, y + h}, {x, y + h}}
	cos, sin := float32(math.Cos(float64(angle))), float32(math.Sin(float64(angle)))
	for i, p := range corners {
		tx, ty := p[0]-cx, p[1]-cy
		corners[i] = [2]float32{cos*tx - sin*ty + cx, sin*tx + cos*ty + cy}
	}
	return corners
}

// apart reports that an edge of first is an axis that tells the two rectangles apart (RectIntersect, common.go:289-331).
func apart(first, second [4][2]float32) bool {
	for i := range first {
		p1, p2 := first[i], first[(i+1)%len(first)]
		normal := [2]float32{p2[1] - p1[1], p1[0] - p2[0]}
		minA, maxA := projectionRange(first, normal)
		minB, maxB := projectionRange(second, normal)
		if maxA < minB || maxB < minA {
			return true
		}
	}
	return false
}

func projectionRange(corners [4][2]float32, normal [2]float32) (lowest, highest float32) {
	lowest, highest = math.MaxFloat32, -math.MaxFloat32
	for _, p := range corners {
		projected := normal[0]*p[0] + normal[1]*p[1]
		lowest, highest = min(lowest, projected), max(highest, projected)
	}
	return lowest, highest
}
