// Package physics implements Ikemen GO's per-tick position update for a
// fighter (v1.0.0, char.go posUpdate, 9793-9870): velocity integrates into
// position, then gravity is subtracted from the vertical velocity. Step
// clamps the horizontal position to the stage's boundaries too, Move does not. Position.Y follows an
// "upward is positive" convention, 0 being ground level.
//
// Like Ikemen GO's posUpdate, Step knows no ground: landing is the caller's
// (Tick changes a falling physics A fighter to state 52, decision 029).
//
// Stage boundary data and the gravity rate are both read-only inputs
// supplied by the caller on every call, not stored or defaulted internally
// -- see .vibe/decisions/007 for why.
package physics

import (
	"fmt"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/stage"
)

// Step advances f by one simulation tick in Ikemen GO's order: velocity
// integrates into position, the horizontal position is clamped to bounds so a
// fighter can never move outside the stage, then gravity (0 when the caller's
// physics type adds none) is subtracted from the vertical velocity.
//
// bounds is the current stage's horizontal movement limits, read-only. A
// nil bounds, meaning no stage boundary data was supplied, and a bounds
// whose Left is not strictly less than its Right, meaning the data is not a
// usable range, both produce a descriptive error rather than a panic or a
// silently unclamped result.
func Step(f match.FighterState, bounds *stage.StageBoundaries, gravity float64) (match.FighterState, error) {
	return StepIn(f, bounds, gravity, 1)
}

// StepIn is Step for a fighter written in a space of ratio scl to the common
// one (localscl, decision 045): the stage's limits are in the common space, so
// the fighter is clamped to them over scl (v1.0.0, char.go:10044), its velocity and
// gravity being its own. A scl of 1 is Step.
func StepIn(f match.FighterState, bounds *stage.StageBoundaries, gravity, scl float64) (match.FighterState, error) {
	if err := CheckBounds(bounds); err != nil {
		return match.FighterState{}, err
	}
	out := Move(f, gravity, 0)
	out.Position.X = clamp(out.Position.X, match.FromCommon(float64(bounds.Left), scl), match.FromCommon(float64(bounds.Right), scl))
	return out, nil
}

// CheckBounds is the error of a stage's limits that are missing or no usable range.
func CheckBounds(bounds *stage.StageBoundaries) error {
	if bounds == nil {
		return fmt.Errorf("physics: Step requires stage boundary data, got nil")
	}
	if bounds.Left >= bounds.Right {
		return fmt.Errorf("physics: Step received an invalid stage boundary (left %d, right %d)", bounds.Left, bounds.Right)
	}
	return nil
}

// Move is Step without the stage's limits, as Ikemen GO's posUpdate has none (v1.0.0,
// char.go:9793-9870): push is what the fighter's last hit moves it by along x this tick, after
// its velocity (the corner push).
func Move(f match.FighterState, gravity, push float64) match.FighterState {
	out := f
	// Ikemen GO's positions are float32: each addition rounds, which the camera's
	// quarter-pixel rounding of x reads at a tie.
	out.Position.X = match.Float32(out.Position.X + match.Float32(out.Velocity.X))
	out.Position.X = match.Float32(out.Position.X + push)
	out.Position.Y = match.Float32(out.Position.Y + match.Float32(out.Velocity.Y))
	out.Velocity.Y = match.Float32(out.Velocity.Y - gravity)
	return out
}

// clamp restricts x to the inclusive range [min, max].
func clamp(x, min, max float64) float64 {
	if x < min {
		return min
	}
	if x > max {
		return max
	}
	return x
}
