package statemachine

import (
	"math"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

const (
	// dustAnim is the animation of the common fightfx a dust shows.
	dustAnim = 120
	// dustSpacing is the ticks between two dusts of a fighter when nothing says otherwise.
	dustSpacing = 3
	// landingState is the common state of a fighter that lands from a jump.
	landingState = 52
)

// applyMakeDust is MakeDust (v1.0.0, bytecode.go:10916-10966), the dust of the fighter on. Its pos2 shows nothing there: the dust of pos has just
// set the count of makeDust back to 0, and spacing is at least 1.
// The places are as written, in no space of the fighter's but the common one.
func applyMakeDust(ctrl cns.Controller, runner, on *evaluator.Context) error {
	var pos [2]float64
	for i, part := range evaluator.SplitList(ctrl.Parameters["pos"]) {
		if i >= len(pos) || part == "" {
			break
		}
		v, err := evalPart(ctrl, "pos", part, runner)
		if err != nil {
			return err
		}
		pos[i] = v.Float()
	}
	spacing, written, err := evalOptional(ctrl, "spacing", runner)
	if err != nil {
		return err
	}
	if !written {
		spacing = dustSpacing
	}
	makeDust(on, pos, int(spacing))
	return nil
}

// makeDust shows the common dust at pos from the fighter less its size.draw.offset, over the others of its layer, when
// at least spacing ticks have passed since its last one (v1.0.0, char.go:9314-9341).
func makeDust(ctx *evaluator.Context, pos [2]float64, spacing int) {
	if ctx.Asserted.Has("nomakedust") || ctx.DustSpacing < max(spacing, 1) {
		return
	}
	ctx.DustSpacing = 0
	e := &readSpawn
	*e = evaluator.ExplodSpawn{ID: -1, Anim: dustAnim, Common: true, PosType: "p1", Facing: 1, VFacing: 1, BindTime: 1, RemoveTime: -2,
		Scale: [2]float64{1, 1}, PalFX: evaluator.NewPalFX(0), RemapPal: [2]int{-1, 0}, Reflection: -1, OwnPal: true,
		LayerNo: ctx.LayerNo, SprPriority: math.MaxInt32}
	for i, key := range [2]string{"size.draw.offset.x", "size.draw.offset.y"} {
		e.Pos[i] = float64(float32(pos[i]) - float32(ctx.Consts.Lookup(key).Float()))
	}
	queueValid(e, ctx)
}

// GroundDust shows the dust of a fighter that slides on the ground in a hit state, or lands: what the Statedef +1 of
// Ikemen GO's common states does for every character (v1.0.0, data/system.zss:32-41), after its other states. A hit pause
// keeps it from running; a Pause or a SuperPause shows no dust, the place still being kept (KeepDustPlace).
func GroundDust(ctx *evaluator.Context) {
	last := ctx.DustX
	KeepDustPlace(ctx)
	if ctx.PauseTime > 0 || ctx.SuperTime > 0 {
		return
	}
	slides := ctx.MoveType == 'H' && (ctx.StateType == 'S' || ctx.StateType == 'C')
	if !slides && ctx.StateNo != landingState {
		return
	}
	if ctx.Position.Y == 0 && math.Abs(float64(ctx.DustX-last)) >= 1 {
		makeDust(ctx, [2]float64{}, dustSpacing)
	}
}

// KeepDustPlace is what the ground dust still does for a char a pause holds: the Statedef +1 runs for it too
// (v1.0.0, char.go:11979-11984).
func KeepDustPlace(ctx *evaluator.Context) { ctx.DustX = float32(ctx.Position.X) }
