package differential

import (
	"testing"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// Camera.Update sets zoff on every step (camera.go:279-280) and nothing clears it: the
// ground level (camera.go:336-338) is 0 only before the match's very first camera step.
func TestXCamera_GroundLevelIsZeroOnlyBeforeTheMatchsFirstStep(t *testing.T) {
	var camera xCamera
	if got := camera.view().GroundLevel; got != 0 {
		t.Errorf("tick 1 ground level = %v, want 0", got)
	}
	camera.follow([match.MaxPlayers]engine.CameraTarget{})
	if got := camera.view().GroundLevel; got != evaluator.DefaultGroundLevel {
		t.Errorf("tick 2 ground level = %v, want %v", got, evaluator.DefaultGroundLevel)
	}
	camera = camera.nextRound()
	if got := camera.view().GroundLevel; got != evaluator.DefaultGroundLevel {
		t.Errorf("round 2 ground level = %v, want %v", got, evaluator.DefaultGroundLevel)
	}
}
