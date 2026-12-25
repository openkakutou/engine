package differential

import (
	"math"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// The camera of Ikemen GO's stage0, the stage every recorded one-on-one match
// plays on (data/stages/stage0.def of the nightly: [Camera] boundleft -125,
// boundright 125, tension 50, no zoom, [Bound] screenleft and screenright
// left at their default 15), in the 320-wide space of the fighters.
const (
	cameraHalfWidth  = 160
	cameraTension    = 50
	cameraBoundLeft  = -125
	cameraBoundRight = 125
	cameraMinLeft    = cameraBoundLeft - cameraHalfWidth
	cameraMaxRight   = cameraBoundRight + cameraHalfWidth
	screenMargin     = 15
)

// xCamera is the horizontal camera of a stage that does not zoom: where it
// looks (x, the middle of its view) and the extremes of the fighters it last
// followed. The game's StageCamera (game/native/internal/game/camera.go) is the
// whole of it, with the zoom and the height; this is its x of a stage without
// zoom, Ikemen GO's Camera.action (camera.go:340-625) and Update.
//
// It reckons in float32 as Ikemen GO does: the quarter its x is rounded to reads the difference.
//
// shortcut: no zoom, no height, and the camerafreeze flag is not read; upgrade
// when a recorded match plays on a stage that zooms.
type xCamera struct {
	x, leftest, rightest float32
	stepped              bool
	// groundSet is true once the match's first camera step has run: Camera.Update sets
	// zoff then (camera.go:279-280) and no reset clears it, so the ground level is 0 only
	// before that step, in round 1.
	groundSet bool
}

// nextRound is the camera of the next round: where it looks starts again, the ground
// level stays set.
func (c xCamera) nextRound() xCamera { return xCamera{groundSet: c.groundSet} }

// screen is the left and right edges the fighters stay between with the
// camera where it is: its view less the stage's margins (sys.xmin and
// sys.xmax, system.go:2871-2876).
func (c *xCamera) screen() [2]float64 {
	return [2]float64{float64(c.x - cameraHalfWidth + screenMargin), float64(c.x + cameraHalfWidth - screenMargin)}
}

// view is the camera the fighters' camera triggers read (ScreenPos, CameraPos):
// where it looks, without zoom, the ground at its usual height.
func (c *xCamera) view() evaluator.Camera {
	ground := 0.0
	if c.groundSet {
		ground = evaluator.DefaultGroundLevel
	}
	return evaluator.Camera{Pos: [2]float64{float64(c.x)}, Zoom: 1, GroundLevel: ground}
}

// follow moves the camera toward the fighters of runtimes the camera follows
// (ScreenBound off the camera: movecamera x), the first call snapping to them.
func (c *xCamera) follow(targets [match.MaxPlayers]engine.CameraTarget) {
	var left, right, leftVel, rightVel float32
	follows := false
	for _, t := range targets {
		if !t.Present || !t.MoveCamera[0] {
			continue
		}
		if !follows || float32(t.Left) < left {
			left, leftVel = float32(t.Left), float32(t.VelX)
		}
		if !follows || float32(t.Right) > right {
			right, rightVel = float32(t.Right), float32(t.VelX)
		}
		follows = true
	}
	if follows {
		c.leftest, c.rightest = left, right
	}
	oldLeft, oldRight := c.x-cameraHalfWidth, c.x+cameraHalfWidth
	targetLeft, targetRight := c.followEdges(oldLeft, oldRight)
	targetLeft, targetRight = c.fitEdges(targetLeft, targetRight)
	newLeft, newRight := targetLeft, targetRight
	if c.stepped {
		newLeft, newRight = easeEdges(oldLeft, oldRight, targetLeft, targetRight, leftVel, rightVel)
	}
	c.stepped = true
	c.groundSet = true
	// Ikemen GO lowers the precision of x to prevent errors (system.go:2957-2960).
	c.x = float32(math.Ceil(float64((newLeft+newRight)/2)*4-0.5) / 4)
}

// followEdges moves the view's edges once a fighter comes within tension of
// one, within the stage (camera.go:385-396).
func (c *xCamera) followEdges(left, right float32) (float32, float32) {
	oldLeft, oldRight := left, right
	if c.leftest < left+cameraTension {
		diff := left - max(c.leftest-cameraTension, cameraMinLeft)
		left = max(c.leftest-cameraTension, cameraMinLeft)
		right = max(oldRight-diff, min(c.rightest+cameraTension, cameraMaxRight))
	} else if c.rightest > right-cameraTension {
		diff := right - min(c.rightest+cameraTension, cameraMaxRight)
		right = min(c.rightest+cameraTension, cameraMaxRight)
		left = min(oldLeft-diff, max(c.leftest-cameraTension, cameraMinLeft))
	}
	return left, right
}

// fitEdges narrows edges wider than the view allows, taking the excess from
// the side whose fighter is farther from its tension, then keeps the fighters
// their screen margins (camera.go:398-431).
func (c *xCamera) fitEdges(left, right float32) (float32, float32) {
	if cameraHalfWidth*2/(right-left) >= 1 {
		return left, right
	}
	rLeft := max(left+cameraTension-c.leftest, 0)
	rRight := max(c.rightest-(right-cameraTension), 0)
	diff := 2 * ((right-left)/2 - cameraHalfWidth)
	if rLeft > rRight {
		diff2 := rLeft - rRight
		right -= min(diff2, diff)
		diff -= min(diff2, diff)
	} else if rRight > rLeft {
		diff2 := rRight - rLeft
		left += min(diff2, diff)
		diff -= min(diff2, diff)
	}
	left += diff / 2
	right -= diff / 2
	if c.leftest-left < screenMargin {
		diff := min(screenMargin-(c.leftest-left), left-cameraMinLeft)
		if right-c.rightest < screenMargin {
			diff -= min(screenMargin-(right-c.rightest), cameraMaxRight-right)
		}
		left -= diff
		right -= diff
	} else if right-c.rightest < screenMargin {
		diff := min(screenMargin-(right-c.rightest), cameraMaxRight-right)
		left += diff
		right += diff
	}
	return left, right
}

// easeEdges moves the edges toward their targets in the three passes of
// Ikemen GO's camera (camera.go:560-600), each at least as fast as the
// fastest fighter on its side.
func easeEdges(oldLeft, oldRight, targetLeft, targetRight, leftVel, rightVel float32) (left, right float32) {
	const tensionVel = 1
	step := float32(cameraHalfWidth) * 2 / 3200 * tensionVel
	left, right = oldLeft, oldRight
	for range 3 {
		left += (targetLeft - left) * 0.05 * tensionVel
		right += (targetRight - right) * 0.05 * tensionVel
		left = keepUp(easeStep(left, targetLeft, step), oldLeft, targetLeft, leftVel, rightVel)
		right = keepUp(easeStep(right, targetRight, step), oldRight, targetRight, leftVel, rightVel)
	}
	return left, right
}

// easeStep moves v a step toward target, onto it when within a step.
func easeStep(v, target, step float32) float32 {
	d := target - v
	if float32(math.Abs(float64(d))) <= step {
		return target
	}
	if d > 0 {
		return v + step
	}
	return v - step
}

// keepUp makes an edge that moved less than the fastest fighter on its side
// move as fast, up to its target.
func keepUp(v, old, target, leftVel, rightVel float32) float32 {
	moved := v - old
	if moved > 0 && moved < rightVel {
		return min(old+rightVel, target)
	}
	if moved < 0 && moved > leftVel {
		return max(old+leftVel, target)
	}
	return v
}
