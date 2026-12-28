package statemachine

import (
	"fmt"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	RegisterController("Projectile", applyProjectile)
}

// projectileKeys are the Projectile parameters that are not its HitDef's.
var projectileKeys = map[string]bool{
	"projid": true, "projanim": true, "projhitanim": true, "projremanim": true, "projcancelanim": true,
	"projremove": true, "projremovetime": true, "projshadow": true, "projmisstime": true, "projhits": true,
	"projpriority": true, "projsprpriority": true, "projedgebound": true, "projstagebound": true,
	"projheightbound": true, "projlayerno": true, "projscale": true, "velocity": true, "velmul": true,
	"remvelocity": true, "accel": true, "offset": true, "postype": true, "pausemovetime": true, "supermovetime": true,
}

// applyProjectile is the Projectile controller (Ikemen GO projectileSub,
// compiler_functions.go:2404-2585, defaults char.go:2719-2760): it records a
// spawn the engine turns into a projectile. projhitanim and projremanim
// default to -1 and projhitanim; projremovetime to -1; velmul to 1.
// projhits and projpriority default to 1, projcancelanim to projremanim,
// projmisstime to 0, projremove to 1.
// projscale is the projectile's own drawing size; projsprpriority (3) and
// projlayerno (the fighter's own layer) are the order it is drawn in.
// The bounds default to 40, 40 and -240, 1 in a 320 wide space.
// shortcut: projdepthbound is not read.
func applyProjectile(ctrl cns.Controller, ctx *evaluator.Context) error {
	// The limit is judged before anything is read or allocated, as Ikemen GO
	// does (bytecode.go:8782-8785): a state throwing every run for hundreds
	// of runs costs nothing once the player is full.
	if ctx.ProjectileRefused() {
		return nil
	}
	s := evaluator.ProjectileSpawn{RemoveTime: -1, HitAnim: -1, VelMul: [2]float64{1, 1}, Scale: [2]float64{1, 1}, HitDef: map[string]string{}, Hits: 1, Priority: 1, SprPriority: 3, LayerNo: ctx.LayerNo, Reflection: -1, AttackMuls: ctx.AttackMuls}
	s.EdgeBound, s.HeightBound = projectileBound(ctx, 40), [2]int{projectileBound(ctx, -240), projectileBound(ctx, 1)}
	s.StageBound = s.EdgeBound
	// Ikemen GO reads the parameters in the order its compiler writes them
	// (compiler_functions.go:2404-2560), the HitDef block among them: a Random in one
	// draws before the ones that come after it.
	readInt := func(key string, dst *int) error {
		v, ok, err := evalOptional(ctrl, key, ctx)
		if err != nil {
			return err
		}
		if ok {
			*dst = int(v)
		}
		return nil
	}
	if err := readInt("projid", &s.ID); err != nil {
		return err
	}
	remove, hasRemove, err := evalOptional(ctrl, "projremove", ctx)
	if err != nil {
		return err
	}
	s.KeepsOnHit = hasRemove && remove == 0
	if err := readInt("projremovetime", &s.RemoveTime); err != nil {
		return err
	}
	if raw, ok := ctrl.Parameters["projshadow"]; ok {
		for i, part := range evaluator.SplitList(raw) {
			if i > 2 || part == "" {
				break
			}
			v, err := evalPart(ctrl, "projshadow", part, ctx)
			if err != nil {
				return err
			}
			s.Shadow[i] = v.Int()
		}
	}
	if err := readInt("projreflection", &s.Reflection); err != nil {
		return err
	}
	for _, key := range []struct {
		name string
		dst  *int
	}{{"projmisstime", &s.MissTime}, {"projhits", &s.Hits}, {"projpriority", &s.Priority}, {"projhitanim", &s.HitAnim}} {
		if err := readInt(key.name, key.dst); err != nil {
			return err
		}
	}
	remAnim, hasRemAnim, err := evalOptional(ctrl, "projremanim", ctx)
	if err != nil {
		return err
	}
	if hasRemAnim {
		s.RemAnim = int(remAnim)
	}
	cancelAnim, hasCancelAnim, err := evalOptional(ctrl, "projcancelanim", ctx)
	if err != nil {
		return err
	}
	readPair := func(key string, dst *[2]float64) error {
		raw, ok := ctrl.Parameters[key]
		if !ok {
			return nil
		}
		for i, part := range evaluator.SplitList(raw) {
			if i > 1 || part == "" {
				break
			}
			v, err := evalPart(ctrl, key, part, ctx)
			if err != nil {
				return err
			}
			dst[i] = v.Float()
		}
		return nil
	}
	for _, pair := range []struct {
		key string
		dst *[2]float64
	}{{"velocity", &s.Velocity}, {"velmul", &s.VelMul}, {"remvelocity", &s.RemVel}, {"accel", &s.Accel}, {"projscale", &s.Scale}} {
		if err := readPair(pair.key, pair.dst); err != nil {
			return err
		}
	}
	// The HitDef block, then the parameters after it.
	for k, v := range ctrl.Parameters {
		if !projectileKeys[k] {
			s.HitDef[k] = v
		}
	}
	s.HitDef = ResolveHitDef(cns.Controller{Type: ControllerTypeHitDef, Parameters: s.HitDef}, ctx).Parameters
	s.TeamSide = ctx.Side
	if raw, ok := ctrl.Parameters["teamside"]; ok {
		side, valid, err := TeamSideParam(raw, ctx)
		if err != nil {
			return fmt.Errorf("%s teamside %q: %w", ctrl.Type, raw, err)
		}
		if valid {
			s.TeamSide = side
		}
	}
	if err := readPair("offset", &s.Offset); err != nil {
		return err
	}
	if err := readInt("projsprpriority", &s.SprPriority); err != nil {
		return err
	}
	layer, hasLayer, err := evalOptional(ctrl, "projlayerno", ctx)
	if err != nil {
		return err
	}
	if hasLayer {
		s.LayerNo = min(max(int(layer), -1), 1)
	}
	if err := readInt("projstagebound", &s.StageBound); err != nil {
		return err
	}
	if err := readInt("projedgebound", &s.EdgeBound); err != nil {
		return err
	}
	height := [2]float64{float64(s.HeightBound[0]), float64(s.HeightBound[1])}
	if err := readPair("projheightbound", &height); err != nil {
		return err
	}
	s.HeightBound = [2]int{int(height[0]), int(height[1])}
	if err := readInt("projanim", &s.Anim); err != nil {
		return err
	}
	// An animation the character lacks is replaced by the one its thrower shows, boxes included
	// (commitProjectile, v1.0.0, char.go:7605-7617; match ramlethal-ex-moves-2, tick 2819).
	if _, ok := ctx.Anims[s.Anim]; !ok {
		s.Anim = ctx.Anim
	}
	for _, move := range []struct {
		name string
		dst  *int
	}{{"supermovetime", &s.SuperMoveTime}, {"pausemovetime", &s.PauseMoveTime}} {
		if err := readInt(move.name, move.dst); err != nil {
			return err
		}
		_, written := ctrl.Parameters[move.name]
		if written && *move.dst >= 0 {
			*move.dst++
		}
	}
	if !hasRemAnim {
		s.RemAnim = s.HitAnim // projhitanim unless given (bytecode.go:9021-9023)
	}
	s.CancelAnim = s.RemAnim // projremanim unless given (bytecode.go:9025-9027)
	if hasCancelAnim {
		s.CancelAnim = max(int(cancelAnim), -1)
	}
	s.From, s.FromFacing = ctx.Position, ctx.Facing
	s.PosType = "p1"
	if raw, ok := ctrl.Parameters["postype"]; ok {
		s.PosType = posTypeOf(raw)
	}
	s.P2From = ctx.CurrentP2()
	s.ScreenLeft, s.ScreenRight = ctx.ViewEdges()
	ctx.ThrowProjectile(s.ID)
	ctx.NewProjectiles = append(ctx.NewProjectiles, s)
	return nil
}

// projectileBound is a default bound written for a 320 wide space in the thrower's
// (int32(40 / localscl), char.go:2749-2751).
func projectileBound(ctx *evaluator.Context, bound float32) int {
	return int(bound / float32(ctx.Scl()))
}
