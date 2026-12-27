package differential

import (
	"math"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// cameraHalfWidth is half the view, in the 320-wide space of the fighters.
const cameraHalfWidth = 160

// StageCamera is what the horizontal camera reads of a stage that does not
// zoom, in a 320-wide space: boundleft, boundright and tension of [Camera],
// screenleft and screenright of [Bound], one value for both.
type StageCamera struct {
	BoundLeft    float32 `json:"boundLeft"`
	BoundRight   float32 `json:"boundRight"`
	Tension      float32 `json:"tension"`
	ScreenMargin float32 `json:"screenMargin"`
}

// stage0Camera is the camera of Ikemen GO's stage0, the stage a match plays on
// unless match.json says otherwise (data/stages/stage0.def, the screen margins
// left at their default).
var stage0Camera = StageCamera{BoundLeft: -125, BoundRight: 125, Tension: 50, ScreenMargin: 15}

// minLeft and maxRight are how far the edges of the view may go.
func (s StageCamera) minLeft() float32  { return s.BoundLeft - cameraHalfWidth }
func (s StageCamera) maxRight() float32 { return s.BoundRight + cameraHalfWidth }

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
	// stage is the match's, nil for stage0's.
	stage                *StageCamera
	x, leftest, rightest float32
	stepped              bool
	// groundSet is true once the match's first camera step has run: Camera.Update sets
	// zoff then (camera.go:279-280) and no reset clears it, so the ground level is 0 only
	// before that step, in round 1.
	groundSet bool
}

// bounds is what the camera reads of its stage.
func (c *xCamera) bounds() StageCamera {
	if c.stage == nil {
		return stage0Camera
	}
	return *c.stage
}

// nextRound is the camera of the next round: where it looks starts again, the ground
// level stays set.
func (c xCamera) nextRound() xCamera { return xCamera{stage: c.stage, groundSet: c.groundSet} }

// screen is the left and right edges the fighters stay between with the
// camera where it is: its view less the stage's margins (sys.xmin and
// sys.xmax, system.go:2871-2876).
func (c *xCamera) screen() [2]float64 {
	margin := c.bounds().ScreenMargin
	return [2]float64{float64(c.x - cameraHalfWidth + margin), float64(c.x + cameraHalfWidth - margin)}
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
	stage := c.bounds()
	oldLeft, oldRight := left, right
	if c.leftest < left+stage.Tension {
		diff := left - max(c.leftest-stage.Tension, stage.minLeft())
		left = max(c.leftest-stage.Tension, stage.minLeft())
		right = max(oldRight-diff, min(c.rightest+stage.Tension, stage.maxRight()))
	} else if c.rightest > right-stage.Tension {
		diff := right - min(c.rightest+stage.Tension, stage.maxRight())
		right = min(c.rightest+stage.Tension, stage.maxRight())
		left = min(oldLeft-diff, max(c.leftest-stage.Tension, stage.minLeft()))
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
	stage := c.bounds()
	rLeft := max(left+stage.Tension-c.leftest, 0)
	rRight := max(c.rightest-(right-stage.Tension), 0)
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
	if c.leftest-left < stage.ScreenMargin {
		diff := min(stage.ScreenMargin-(c.leftest-left), left-stage.minLeft())
		if right-c.rightest < stage.ScreenMargin {
			diff -= min(stage.ScreenMargin-(right-c.rightest), stage.maxRight()-right)
		}
		left -= diff
		right -= diff
	} else if right-c.rightest < stage.ScreenMargin {
		diff := min(stage.ScreenMargin-(right-c.rightest), stage.maxRight()-right)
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
