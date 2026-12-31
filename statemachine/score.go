package statemachine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// applyScoreAdd is scoreAdd.Run (v1.0.0, bytecode.go:12847-12860, char.go:8895-8900): it adds to the points of the
// side of the fighter on, which are the match's, the runner's.
func applyScoreAdd(c *ResolvedController, runner, on *evaluator.Context) error {
	value, err := c.evalRequired(valueParamValue, runner)
	if err != nil {
		return err
	}
	AddScore(&runner.Score, on.Side, on.Asserted, float32(value))
	return nil
}

// AddScore adds points to a side: none for a fighter of no team nor under AssertSpecial noscore (scoreAdd, v1.0.0,
// char.go:8895-8900).
func AddScore(score *[2]float32, side match.Side, asserted evaluator.AssertFlags, points float32) {
	if side < 0 || asserted.Has("noscore") {
		return
	}
	score[side] += points
}
