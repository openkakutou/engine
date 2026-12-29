package statemachine

import (
	"fmt"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// applyScoreAdd is scoreAdd.Run (v1.0.0, bytecode.go:12847-12860): it adds to the points of the side of the fighter, or
// of the one redirectid names (getRedirectedChar: an id nobody has warns and adds nothing).
func applyScoreAdd(c *ResolvedController, ctx *evaluator.Context) error {
	side, asserted := ctx.Side, ctx.Asserted
	id, redirected, err := c.evalParam(redirectIDIndex, ctx)
	if err != nil {
		return err
	}
	if redirected {
		named := ctx.OfID(int(id))
		if named == nil {
			ctx.Warnings = append(ctx.Warnings, fmt.Sprintf("invalid RedirectID for ScoreAdd: %d", int(id)))
			return nil
		}
		side, asserted = named.Side, named.Asserted
	}
	value, err := c.evalRequired(valueParamValue, ctx)
	if err != nil {
		return err
	}
	AddScore(&ctx.Score, side, asserted, float32(value))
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
