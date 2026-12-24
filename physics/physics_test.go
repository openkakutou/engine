package physics

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/stage"
)

const testGravity = 0.5

func TestStep_IntegratesVelocityIntoPosition_WithoutGravity(t *testing.T) {
	f := match.FighterState{
		Position: match.Position{X: 10, Y: 0},
		Velocity: match.Velocity{X: 2, Y: 0},
	}
	bounds := &stage.StageBoundaries{Left: -100, Right: 100}

	got, err := Step(f, bounds, 0)
	if err != nil {
		t.Fatalf("Step returned error: %v", err)
	}

	want := match.Position{X: 12, Y: 0}
	if got.Position != want || got.Velocity.Y != 0 {
		t.Errorf("Position, Velocity.Y = %+v, %v, want %+v, 0", got.Position, got.Velocity.Y, want)
	}
}

// Ikemen GO posUpdate (char.go:10102-10139): the position moves by the
// velocity first, then gravity changes the velocity: Y = 5 + 1 = 6, then
// Velocity.Y = 1 - 0.5 = 0.5.
func TestStep_MovesThenAppliesGravity(t *testing.T) {
	f := match.FighterState{
		Position: match.Position{X: 0, Y: 5},
		Velocity: match.Velocity{X: 0, Y: 1},
	}
	bounds := &stage.StageBoundaries{Left: -100, Right: 100}

	got, err := Step(f, bounds, testGravity)
	if err != nil {
		t.Fatalf("Step returned error: %v", err)
	}

	if got.Position.Y != 6 || got.Velocity.Y != 0.5 {
		t.Errorf("Position.Y, Velocity.Y = %v, %v, want 6, 0.5", got.Position.Y, got.Velocity.Y)
	}
}

// Ikemen GO's posUpdate has no ground: the landing is the caller's (Tick,
// state 52), so a fighter crossing Y 0 is left below it.
func TestStep_DoesNotStopAtTheGround(t *testing.T) {
	f := match.FighterState{
		Position: match.Position{X: 0, Y: 0.25},
		Velocity: match.Velocity{X: 0, Y: -0.5},
	}
	bounds := &stage.StageBoundaries{Left: -100, Right: 100}

	got, err := Step(f, bounds, testGravity)
	if err != nil {
		t.Fatalf("Step returned error: %v", err)
	}

	if got.Position.Y != -0.25 || got.Velocity.Y != -1 {
		t.Errorf("Position.Y, Velocity.Y = %v, %v, want -0.25, -1", got.Position.Y, got.Velocity.Y)
	}
}

func TestStep_ClampsPosition_ToStageRightBoundary(t *testing.T) {
	f := match.FighterState{
		Position: match.Position{X: 95, Y: 0},
		Velocity: match.Velocity{X: 50, Y: 0},
	}
	bounds := &stage.StageBoundaries{Left: -100, Right: 100}

	got, err := Step(f, bounds, testGravity)
	if err != nil {
		t.Fatalf("Step returned error: %v", err)
	}

	if got.Position.X != 100 {
		t.Errorf("Position.X = %v, want 100 (clamped to the right boundary despite overshoot)", got.Position.X)
	}
}

func TestStep_ClampsPosition_ToStageLeftBoundary(t *testing.T) {
	f := match.FighterState{
		Position: match.Position{X: -95, Y: 0},
		Velocity: match.Velocity{X: -50, Y: 0},
	}
	bounds := &stage.StageBoundaries{Left: -100, Right: 100}

	got, err := Step(f, bounds, testGravity)
	if err != nil {
		t.Fatalf("Step returned error: %v", err)
	}

	if got.Position.X != -100 {
		t.Errorf("Position.X = %v, want -100 (clamped to the left boundary despite overshoot)", got.Position.X)
	}
}

func TestStep_ReturnsError_WhenBoundsIsNil(t *testing.T) {
	f := match.FighterState{Position: match.Position{X: 0, Y: 0}}

	_, err := Step(f, nil, testGravity)
	if err == nil {
		t.Fatal("Step returned no error for nil stage boundary data, want a descriptive error")
	}
}

func TestStep_ReturnsError_WhenBoundsIsInvalid(t *testing.T) {
	f := match.FighterState{Position: match.Position{X: 0, Y: 0}}
	bounds := &stage.StageBoundaries{Left: 100, Right: -100}

	_, err := Step(f, bounds, testGravity)
	if err == nil {
		t.Fatal("Step returned no error for a left >= right stage boundary, want a descriptive error")
	}
}

// char.go:10343: the stage's limits are in the common space, a fighter of 640
// (localscl 0.5) is clamped to limit / 0.5: right limit 100 -> 200, left -100
// -> -200; a velocity of 30 from 190 stops at 200, and from -190 by -30 at -200.
func TestStepIn_FighterOf640_IsClampedToTheStageOverItsLocalScl(t *testing.T) {
	bounds := &stage.StageBoundaries{Left: -100, Right: 100}
	right, err := StepIn(match.FighterState{Position: match.Position{X: 190}, Velocity: match.Velocity{X: 30}}, bounds, 0, 0.5)
	if err != nil || right.Position.X != 200 {
		t.Errorf("right: %v, %v, want 200", right.Position.X, err)
	}
	left, err := StepIn(match.FighterState{Position: match.Position{X: -190}, Velocity: match.Velocity{X: -30}}, bounds, 0, 0.5)
	if err != nil || left.Position.X != -200 {
		t.Errorf("left: %v, %v, want -200", left.Position.X, err)
	}
}

// Ikemen GO's positions are float32 and each walking step rounds: the recorded
// Kung Fu Man of the film of Kira walks back at 2.55 from x 70 and is at
// 92.95002746582031 after nine steps (cam.x of that film, ticks 370-378, hangs on
// it), where float64 sums stay at 92.95.
func TestStep_PositionsAccumulateInFloat32(t *testing.T) {
	f := match.FighterState{Position: match.Position{X: 70}, Velocity: match.Velocity{X: 2.55}}
	bounds := &stage.StageBoundaries{Left: -1000, Right: 1000}
	for range 9 {
		var err error
		f, err = Step(f, bounds, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	if f.Position.X != 92.95002746582031 {
		t.Errorf("x after nine steps = %v, want 92.95002746582031", f.Position.X)
	}
}
