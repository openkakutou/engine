package differential

import (
	"math"
	"testing"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/match"
)

// Camera.Update sets zoff on every step (camera.go:279-280) and nothing clears it: the
// ground level (camera.go:336-338) is 0 only before the match's very first camera step.
func TestMatchCamera_GroundLevelIsZeroOnlyBeforeTheMatchsFirstStep(t *testing.T) {
	var camera matchCamera
	if got := camera.view().GroundLevel; got != 0 {
		t.Errorf("tick 1 ground level = %v, want 0", got)
	}
	camera.follow([match.MaxPlayers]engine.CameraTarget{})
	if got := camera.view().GroundLevel; got != float64(stage0Camera.GroundLevel) {
		t.Errorf("tick 2 ground level = %v, want %v", got, float64(stage0Camera.GroundLevel))
	}
	camera = camera.nextRound()
	if got := camera.view().GroundLevel; got != float64(stage0Camera.GroundLevel) {
		t.Errorf("round 2 ground level = %v, want %v", got, float64(stage0Camera.GroundLevel))
	}
}

// Camera.action (v1.0.0, camera.go:389-417, 602-612): rayman-vs-nool of the collection reads
// this height through a ScreenPos Y.
func TestMatchCamera_FollowsTheHighestFighterThenIsHeldByTheStage(t *testing.T) {
	jump := func(height float64) [match.MaxPlayers]engine.CameraTarget {
		var targets [match.MaxPlayers]engine.CameraTarget
		targets[0] = engine.CameraTarget{Present: true, MoveCamera: [2]bool{true, true}, InterPos: match.Position{Y: height}}
		targets[1] = engine.CameraTarget{Present: true, MoveCamera: [2]bool{true, true}}
		return targets
	}
	var camera matchCamera
	camera.follow(jump(0))
	camera.follow(jump(20))
	// Three passes of 15% of the way to 20 * 0.2: -4 * (1 - 0.85^3).
	if got := camera.view().Pos[1]; math.Abs(got+1.5435) > 0.0001 {
		t.Errorf("height after a tick = %v, want -1.5435", got)
	}
	for range 100 {
		camera.follow(jump(400))
	}
	if got := camera.view().Pos[1]; got != -25 {
		t.Errorf("height under a fighter at 400 = %v, want boundhigh, -25", got)
	}
	frozen := jump(0)
	frozen[0].MoveCamera[1] = false
	frozen[1].MoveCamera[1] = false
	camera.follow(frozen)
	if got := camera.view().Pos[1]; got != -25 {
		t.Errorf("height with nobody to follow = %v, want -25 still", got)
	}
}

// The view of a stage that does not zoom is still a hair under 1 when its float32 edges are more than its width
// apart (newScale, v1.0.0, camera.go:487), which CameraZoom reads: tag.zss places the waiting fighter by it
// (tag-riesz-kirby-kfm-chaka, tick 1077).
func TestMatchCamera_ItsZoomIsThatOfItsFloat32Edges(t *testing.T) {
	var camera matchCamera
	below := 0
	for step := range 4000 {
		x := -100 - 0.013*float64(step)
		camera.follow([match.MaxPlayers]engine.CameraTarget{
			{Present: true, MoveCamera: [2]bool{true, true}, Left: x, Right: x, VelX: -0.3},
			{Present: true, MoveCamera: [2]bool{true, true}, Left: x + 100, Right: x + 100},
		})
		zoom := camera.view().Zoom
		if zoom > 1 || zoom < 0.99999 {
			t.Fatalf("step %d: zoom %v, want 1 or a hair less", step, zoom)
		}
		if zoom < 1 {
			below++
		}
	}
	if below == 0 {
		t.Error("the zoom was never under 1")
	}
}
