package differential

import (
	"math"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// cameraHalfWidth is half the view, in the 320-wide space of the fighters.
const cameraHalfWidth = 160

// pixelsPerUnit is how many pixels of the window one unit of the fighters' height takes
// (sys.heightScale): 720 over 240, the window record.sh plays in.
const pixelsPerUnit = 3

// StageCamera is what the camera reads of a stage that does not zoom, in a
// 320-wide space: boundleft, boundright, tension, boundhigh, boundlow,
// verticalfollow and floortension of [Camera], zoffset of [StageInfo] (the row of the
// screen the ground is on), screenleft and screenright of [Bound], one value for both.
type StageCamera struct {
	BoundLeft      float32 `json:"boundLeft"`
	BoundRight     float32 `json:"boundRight"`
	Tension        float32 `json:"tension"`
	ScreenMargin   float32 `json:"screenMargin"`
	BoundHigh      float32 `json:"boundHigh"`
	BoundLow       float32 `json:"boundLow"`
	VerticalFollow float32 `json:"verticalFollow"`
	FloorTension   float32 `json:"floorTension"`
	GroundLevel    float32 `json:"groundLevel"`
}

// stage0Camera is the camera of Ikemen GO's stage0, the stage a match plays on
// unless match.json says otherwise (data/stages/stage0.def, the screen margins
// left at their default).
var stage0Camera = StageCamera{BoundLeft: -125, BoundRight: 125, Tension: 50, ScreenMargin: 15,
	BoundHigh: -25, VerticalFollow: 0.2, GroundLevel: 190}

// minLeft and maxRight are how far the edges of the view may go.
func (s StageCamera) minLeft() float32  { return s.BoundLeft - cameraHalfWidth }
func (s StageCamera) maxRight() float32 { return s.BoundRight + cameraHalfWidth }

// matchCamera is the camera of a stage that does not zoom: where it looks (x, the
// middle of its view, and y, negative above the ground) and the extremes of the
// fighters it last followed. The game's StageCamera
// (game/native/internal/game/camera.go) is the whole of it, with the zoom; this is
// Ikemen GO's Camera.action and Update without it (v1.0.0, camera.go:281-508).
//
// It reckons in float32 as Ikemen GO does: the quarter its x is rounded to reads the difference.
//
// shortcut: no zoom, and the camerafreeze flag is not read; upgrade when a recorded
// match plays on a stage that zooms.
type matchCamera struct {
	// stage is the match's, nil for stage0's.
	stage                *StageCamera
	x, leftest, rightest float32
	// y is the camera's height, and freeY the one it would have without the stage's bounds
	// nor its speed limit (ywithoutbound). highest is the y of the highest fighter it follows,
	// kept from a round to the next (prevHighest, camera.go:220-224).
	y, freeY, highest float32
	stepped           bool
	// scale is sys.cam.Scale: 1, or a hair less when the float32 edges of the view are more than its width
	// apart (newScale, camera.go:487). 0 before the first step reads 1.
	scale float32
	// groundSet is true once the match's first camera step has run: Camera.Update sets
	// zoff then (camera.go:279-280) and no reset clears it, so the ground level is 0 only
	// before that step, in round 1.
	groundSet bool
}

// bounds is what the camera reads of its stage.
func (c *matchCamera) bounds() StageCamera {
	if c.stage == nil {
		return stage0Camera
	}
	return *c.stage
}

// nextRound is the camera of the next round: where it looks starts again, the ground
// level stays set.
func (c matchCamera) nextRound() matchCamera {
	return matchCamera{stage: c.stage, groundSet: c.groundSet, highest: c.highest}
}

// screen is the left and right edges the fighters stay between with the
// camera where it is: its view less the stage's margins (sys.xmin and
// sys.xmax, system.go:2871-2876).
func (c *matchCamera) screen() [2]float64 {
	margin := c.bounds().ScreenMargin
	left := c.x - cameraHalfWidth/c.zoom()
	return [2]float64{float64(left + margin), float64(left + 2*cameraHalfWidth/c.zoom() - margin)}
}

// zoom is the scale, 1 before the first step.
func (c *matchCamera) zoom() float32 {
	if c.scale == 0 {
		return 1
	}
	return c.scale
}

// limits is how far the edges of the view can go on the stage.
func (c *matchCamera) limits() [2]float64 {
	stage := c.bounds()
	return [2]float64{float64(stage.minLeft()), float64(stage.maxRight())}
}

// view is the camera the fighters' camera triggers read (ScreenPos, CameraPos):
// where it looks, without zoom, the ground at the stage's row.
func (c *matchCamera) view() evaluator.Camera {
	ground := 0.0
	if c.groundSet {
		ground = float64(c.bounds().GroundLevel)
	}
	return evaluator.Camera{Pos: [2]float64{float64(c.x), float64(c.y)}, Zoom: float64(c.zoom()), GroundLevel: ground}
}

// follow moves the camera toward the fighters of runtimes the camera follows
// (ScreenBound off the camera: movecamera x), the first call snapping to them.
func (c *matchCamera) follow(players [match.MaxPlayers]engine.CameraTarget) {
	targets := withHelpers(players)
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
	oldLeft, oldRight := c.x-cameraHalfWidth/c.zoom(), c.x+cameraHalfWidth/c.zoom()
	targetLeft, targetRight := c.followEdges(oldLeft, oldRight)
	targetLeft, targetRight = c.fitEdges(targetLeft, targetRight)
	newLeft, newRight := targetLeft, targetRight
	if c.stepped {
		newLeft, newRight = easeEdges(oldLeft, oldRight, targetLeft, targetRight, leftVel, rightVel)
	}
	scale := min(cameraHalfWidth*2/(newRight-newLeft), 1)
	c.y /= c.zoom()
	c.followHeight(targets)
	c.y *= scale
	c.scale = scale
	c.stepped = true
	c.groundSet = true
	// Ikemen GO lowers the precision of x to prevent errors (system.go:2957-2960).
	c.x = float32(math.Ceil(float64((newLeft+newRight)/2)*4-0.5) / 4)
}

// withHelpers are the players and, after each, its helpers the camera follows.
// shortcut: Ikemen GO goes through them in the order they acted, which decides whose speed the
// camera takes between two at the same place.
func withHelpers(players [match.MaxPlayers]engine.CameraTarget) []engine.CameraTarget {
	targets := make([]engine.CameraTarget, 0, len(players))
	for _, player := range players {
		targets = append(targets, player)
		targets = append(targets, player.Helpers...)
	}
	return targets
}

// followHeight moves the camera's y toward verticalfollow times the height of the highest
// fighter it follows (movecamera y), in three passes, then keeps it within the stage; the
// first call snaps to it (camera.go:389-417, 494, 12304 of char.go).
func (c *matchCamera) followHeight(targets []engine.CameraTarget) {
	stage := c.bounds()
	c.highest = highestFollowed(targets, c.highest)
	follow := max(stage.VerticalFollow, 0)
	target := (c.highest + stage.FloorTension) * follow
	if c.stepped {
		for range 3 {
			c.freeY = c.freeY*0.85 + target*0.15
			if float32(math.Abs(float64(target-c.freeY)))*pixelsPerUnit < 1 {
				c.freeY = target
			}
			c.y = easeHeight(c.y, c.freeY, follow)
		}
	} else {
		c.freeY = target
		c.y = target
	}
	lowest := max(stage.BoundHigh, stage.BoundLow)
	c.y = min(max(c.y, stage.BoundHigh), lowest)
}

// highestFollowed is the least y, downward, of the fighters the camera follows in height,
// before when it follows none.
func highestFollowed(targets []engine.CameraTarget, before float32) float32 {
	highest, follows := before, false
	for _, t := range targets {
		if !t.Present || !t.MoveCamera[1] || math.IsInf(t.InterPos.Y, 0) {
			continue
		}
		y := float32(-t.InterPos.Y)
		if !follows || y < highest {
			highest = y
		}
		follows = true
	}
	return highest
}

// easeHeight moves y onto target when it is near, or half a unit and a part of the way.
func easeHeight(y, target, follow float32) float32 {
	const near = 5.5
	const step = 0.5
	if float32(math.Abs(float64(y-target))) < near {
		return target
	}
	if y > target {
		y -= step
		return y - (y-target)*follow/10
	}
	y += step
	return y + (target-y)*follow/10
}

// followEdges moves the view's edges once a fighter comes within tension of
// one, within the stage (camera.go:385-396).
func (c *matchCamera) followEdges(left, right float32) (float32, float32) {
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
func (c *matchCamera) fitEdges(left, right float32) (float32, float32) {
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
