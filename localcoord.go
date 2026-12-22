package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/hitdetect"
	"github.com/openkakutou/engine/v2/match"
)

// Scl is the ratio of the fighter's own space to the common 320-wide one:
// rawlocalscl, 320 over its localcoord width (decision 045). A consumer draws
// what the fighter owns (itself, its helpers, projectiles and explods) scaled
// by it; 1 for a character 320 wide and for a program with no constants.
func (p FighterProgram) Scl() float64 {
	return float64(p.Constants.RawLocalScl())
}

// StartX is the x a fighter starts a round at, in its own space, for a stage
// that gives the start in the common one (Ikemen GO's startx x stage.localscl
// / c.localscl, char.go:7751). The stage's localcoord is taken as 320 wide.
//
// shortcut: a stage of another localcoord is not read; upgrade with the stage's
// localcoord (row 9 of decision 045).
func (p FighterProgram) StartX(stageX float64) float64 {
	return match.FromCommon(stageX, p.Scl())
}

// spaceOf is what brings a fighter's place and boxes to the common space.
func spaceOf(ctx *evaluator.Context) hitdetect.Space {
	anim, xscale, yscale := ctx.ClsnScale()
	return hitdetect.Space{Pos: ctx.Scl(), Anim: anim, XScale: xscale, YScale: yscale}
}

// WithLocalcoord is the program written in a localcoord of width by height: its
// constants' defaults are scaled to it (decision 045). A width or height of 0 or
// less, or 320 wide, leaves the program as it is.
func (p FighterProgram) WithLocalcoord(width, height int) FighterProgram {
	p.LocalcoordWidth, p.LocalcoordHeight = width, height
	if width <= 0 || height <= 0 || width == evaluator.DefaultLocalcoordWidth {
		return p
	}
	p.Constants = evaluator.DefaultConstantsAt(width, height)
	return p
}
