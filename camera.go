package engine

import (
	"math"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// settleInterPos sets the position the camera follows (Ikemen GO's update,
// char.go:13004-13016): after the fighter's movement and before this tick's
// push, its position, or the position its movement started from when it was
// pushed in the tick before (its interpolation is held then) or when its
// position is frozen (posUpdate puts it there and update does not move it).
// A fighter that did not act keeps what it had. The pushed flag is read and
// cleared whether the fighter acted or not (char.go:13036-13042).
// shortcut: a fighter bound to a target does not follow the target's
// interpolation (char.go:10270-10296).
func settleInterPos(rt *FighterRuntime, out fighterTickOutput) {
	ctx := &rt.Context
	rt.movedAlone = false
	pushed := ctx.Pushed
	moved := ctx.PosMoved
	ctx.Pushed, ctx.PosMoved = false, [2]bool{}
	if out.Frozen {
		// It does not act: its interPos is the one it held, but a controller
		// that moved it sets that too (char.go:7760-7800).
		ctx.InterPos = ctx.HeldPos
		if moved[0] {
			ctx.InterPos.X = ctx.Position.X
		}
		if moved[1] {
			ctx.InterPos.Y = ctx.Position.Y
		}
		ctx.HeldPos = ctx.InterPos
		return
	}
	start := out.Start
	if moved[0] {
		start.X = ctx.Position.X
	}
	if moved[1] {
		start.Y = ctx.Position.Y
	}
	if pushed || ctx.PosFreeze {
		ctx.InterPos = start
	} else {
		ctx.InterPos = ctx.Position
		rt.shownFrom, rt.movedAlone = start, true
	}
	ctx.HeldPos = ctx.InterPos
}

// shownBeforeLast is the part of the tick's movement shown by the frame before its last one, 0
// when it has one frame.
func (cfg TickConfig) shownBeforeLast() float32 {
	if len(cfg.Shown) < 2 {
		return 0
	}
	return cfg.Shown[len(cfg.Shown)-2]
}

// shown is the part of the tick's movement the frame shows, all of it when the caller does not say.
func (cfg TickConfig) shown(frame int) float32 {
	if frame >= len(cfg.Shown) {
		return 1
	}
	return cfg.Shown[frame]
}

// showMovement puts the place the camera follows of the chars that moved in the tick at the part
// shown of their movement (update, v1.0.0, char.go:12431-12446), all of it for 1. One a bind
// holds goes with its binder's.
func showMovement(runtimes *[match.MaxPlayers]FighterRuntime, live []int, shown float32) {
	forEachChar(runtimes, live, func(_ evaluator.TargetRef, rt *FighterRuntime) {
		ctx := &rt.Context
		if !rt.movedAlone || (ctx.GetHit.Bind.Held && ctx.GetHit.Bind.Time != 0) {
			return
		}
		left := float64(1 - shown)
		ctx.InterPos = match.Position{
			X: ctx.Position.X - (ctx.Position.X-rt.shownFrom.X)*left,
			Y: ctx.Position.Y - (ctx.Position.Y-rt.shownFrom.Y)*left,
		}.Float32()
	})
}

// holdInside brings a fighter back inside the screen and the stage, the camera following it there
// (xScreenBound, v1.0.0, char.go:10031-10051): at the end of its action and of every frame.
func holdInside(rt *FighterRuntime, limits [2]float64, screen [2]float64) {
	ctx := &rt.Context
	x := heldX(ctx, limits, screen)
	if x == ctx.Position.X {
		return
	}
	ctx.Position.X, ctx.HeldPos.X, ctx.InterPos.X, rt.shownFrom.X = x, x, x, x // setPosX with all (char.go:10049)
}

// cameraTargets are what the players give the camera.
func cameraTargets(runtimes *[match.MaxPlayers]FighterRuntime, live []int) [match.MaxPlayers]CameraTarget {
	var targets [match.MaxPlayers]CameraTarget
	for _, i := range live {
		targets[i] = CameraTargetOf(&runtimes[i].Context)
		targets[i].Helpers = helperCameraTargets(runtimes[i].Helpers)
	}
	return targets
}

// heldX is where the screen, then the stage, let the fighter stand: the screen unless a ScreenBound
// controller lifted it this tick, the fighter is on standby or no screen is set (left not
// below right), the stage unless the controller's stagebound did.
func heldX(ctx *evaluator.Context, limits [2]float64, screen [2]float64) float64 {
	x := ctx.Position.X
	if ctx.ScreenBound && !ctx.Standby && screen[0] < screen[1] {
		left, right := screenSpan(ctx, screen)
		x = clampX(x, left, right)
	}
	if ctx.StageBound {
		scl := ctx.Scl()
		x = clampX(x, match.FromCommon(limits[0], scl), match.FromCommon(limits[1], scl))
	}
	return match.Float32(x)
}

// holdAllInside is holdInside for every player and helper.
func holdAllInside(runtimes *[match.MaxPlayers]FighterRuntime, live []int, limits [2]float64, screen [2]float64) {
	for _, i := range live {
		holdInside(&runtimes[i], limits, screen)
		for h := range runtimes[i].Helpers {
			holdInside(&runtimes[i].Helpers[h].FighterRuntime, limits, screen)
		}
	}
}

// screenSpan is where the screen lets a fighter stand, in its own space: the edge widths
// its Width controllers gave keep its body inside, the front one on the side it faces,
// the back one behind it (xScreenBound, v1.0.0, char.go:10035-10041).
func screenSpan(ctx *evaluator.Context, screen [2]float64) (left, right float64) {
	scl := ctx.Scl()
	low, high := ctx.Body.Edge[0], -ctx.Body.Edge[1]
	if ctx.Facing == match.FacingRight {
		low, high = -high, -low
	}
	return low + match.FromCommon(screen[0], scl), high + match.FromCommon(screen[1], scl)
}

// CameraTarget is what one fighter gives the camera for a tick (Ikemen GO
// track, char.go:12826-12873): whether it is on the field, the position the
// camera follows, whether it follows it on each axis (movecamera), and its
// velocity along the screen, 0 for a fighter that cannot move.
type CameraTarget struct {
	Present  bool
	InterPos match.Position
	// Left and Right are the edges of its body the camera keeps in view: InterPos.X
	// less or plus the front and back width edges of the Width controller on each
	// side, as the camera of Ikemen GO sees it (charleft and charright, char.go:12826-12835).
	Left, Right float64
	MoveCamera  [2]bool
	VelX        float64
	// Helpers are its helpers the camera follows too: those a ScreenBound of theirs puts on it.
	Helpers []CameraTarget
}

// CameraTargetOf is what a fighter or a helper gives the camera, in the common space (track, v1.0.0,
// char.go:12256-12310): its interpolated position, the edges of its body (the Width edges in front of and behind
// it, as two products and a sum in float32), the axes it moves the camera on, and its velocity, 0 when a pause, a
// hit pause or a PosFreeze holds it. The game gives the camera the same for a tick the engine does not step.
func CameraTargetOf(ctx *evaluator.Context) CameraTarget {
	scl := ctx.Scl()
	// The camera follows the body, not the point: its width edges in front of
	// and behind it count.
	edgeLeft, edgeRight := -ctx.Body.Edge[1], ctx.Body.Edge[0]
	if ctx.Facing == match.FacingLeft {
		edgeLeft, edgeRight = -edgeRight, -edgeLeft
	}
	target := CameraTarget{
		Present:    true,
		InterPos:   match.Position{X: match.ToCommon(ctx.InterPos.X, scl), Y: match.ToCommon(ctx.InterPos.Y, scl)},
		Left:       bodyEdge(ctx.InterPos.X, edgeLeft, scl),
		Right:      bodyEdge(ctx.InterPos.X, edgeRight, scl),
		MoveCamera: ctx.MoveCamera,
	}
	canMove := !ctx.PosFreeze && ctx.HitPauseTime <= 0
	if canMove {
		target.VelX = match.ToCommon(ctx.Velocity.X, scl)
	}
	return target
}

// bodyEdge is the edge of a body in the common space: the position and the edge each times the ratio, then added, in
// float32 (charleft and charright, char.go:12272-12273). A ratio of 1 changes nothing.
func bodyEdge(pos, edge, scl float64) float64 {
	if scl == 1 {
		return pos + edge
	}
	return float64(float32(match.ToCommon(pos, scl)) + float32(match.ToCommon(edge, scl)))
}

// helperCameraTargets are the targets of the helpers the camera follows, nil when it follows
// none: a helper starts each of its actions off the camera (char.go:11789-11793).
func helperCameraTargets(helpers []Helper) []CameraTarget {
	var targets []CameraTarget
	for h := range helpers {
		ctx := &helpers[h].Context
		if ctx.MoveCamera[0] || ctx.MoveCamera[1] {
			targets = append(targets, CameraTargetOf(ctx))
		}
	}
	return targets
}

// limits are the ends of the stage in the common space. Bounds must be set.
func (cfg *TickConfig) limits() [2]float64 {
	if cfg.Limits != nil {
		return *cfg.Limits
	}
	return [2]float64{float64(cfg.Bounds.Left), float64(cfg.Bounds.Right)}
}

// screenEdges is cfg.Screen, or the stage bounds when the caller gives no
// screen (a far-away edge on each side without bounds either).
func screenEdges(cfg TickConfig) [2]float64 {
	if cfg.Screen[0] < cfg.Screen[1] {
		return cfg.Screen
	}
	if cfg.Bounds != nil {
		return cfg.limits()
	}
	return [2]float64{-math.MaxFloat32, math.MaxFloat32}
}
