package statemachine

import (
	"fmt"
	"strings"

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
	"remvelocity": true, "accel": true, "offset": true, "postype": true,
}

// applyProjectile is the Projectile controller (Ikemen GO projectileSub,
// compiler_functions.go:2404-2585, defaults char.go:2719-2760): it records a
// spawn the engine turns into a projectile. projhitanim and projremanim
// default to -1 and projhitanim; projremovetime to -1; velmul to 1.
// projhits and projpriority default to 1, projcancelanim to projremanim,
// projmisstime to 0, projremove to 1.
// projscale is the projectile's own drawing size; projsprpriority (3) and
// projlayerno (the fighter's own layer) are the order it is drawn in.
// shortcut: the bounds are not read.
func applyProjectile(ctrl cns.Controller, ctx *evaluator.Context) error {
	// The limit is judged before anything is read or allocated, as Ikemen GO
	// does (bytecode.go:8782-8785): a state throwing every run for hundreds
	// of runs costs nothing once the player is full.
	if ctx.ProjectileRefused() {
		return nil
	}
	s := evaluator.ProjectileSpawn{RemoveTime: -1, HitAnim: -1, VelMul: [2]float64{1, 1}, Scale: [2]float64{1, 1}, HitDef: map[string]string{}, Hits: 1, Priority: 1, SprPriority: 3, LayerNo: ctx.LayerNo, Reflection: -1}
	ints := []struct {
		key string
		dst *int
	}{{"projid", &s.ID}, {"projanim", &s.Anim}, {"projhitanim", &s.HitAnim}, {"projremovetime", &s.RemoveTime},
		{"projhits", &s.Hits}, {"projpriority", &s.Priority}, {"projmisstime", &s.MissTime}, {"projsprpriority", &s.SprPriority}}
	for _, p := range ints {
		v, ok, err := evalOptional(ctrl, p.key, ctx)
		if err != nil {
			return err
		}
		if ok {
			*p.dst = int(v)
		}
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
	if v, ok, err := evalOptional(ctrl, "projreflection", ctx); err != nil {
		return err
	} else if ok {
		s.Reflection = int(v)
	}
	layer, hasLayer, err := evalOptional(ctrl, "projlayerno", ctx)
	if err != nil {
		return err
	}
	if hasLayer {
		s.LayerNo = min(max(int(layer), -1), 1)
	}
	remAnim, hasRemAnim, err := evalOptional(ctrl, "projremanim", ctx)
	if err != nil {
		return err
	}
	if hasRemAnim {
		s.RemAnim = int(remAnim)
	}
	pairs := []struct {
		key string
		dst *[2]float64
	}{{"velocity", &s.Velocity}, {"accel", &s.Accel}, {"velmul", &s.VelMul}, {"remvelocity", &s.RemVel}, {"offset", &s.Offset}, {"projscale", &s.Scale}}
	for _, p := range pairs {
		raw, ok := ctrl.Parameters[p.key]
		if !ok {
			continue
		}
		for i, part := range evaluator.SplitList(raw) {
			if i > 1 || part == "" {
				break
			}
			v, err := evalPart(ctrl, p.key, part, ctx)
			if err != nil {
				return err
			}
			p.dst[i] = v.Float()
		}
	}
	for k, v := range ctrl.Parameters {
		if !projectileKeys[k] {
			s.HitDef[k] = v
		}
	}
	// The HitDef block is evaluated where the controller reads it, after the
	// projectile's own parameters (compiler_functions.go:2404-2580, hitDefSub),
	// with the draws of Random in the fighter's sequence.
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
	if !hasRemAnim {
		s.RemAnim = s.HitAnim // projhitanim unless given (bytecode.go:9021-9023)
	}
	remove, hasRemove, err := evalOptional(ctrl, "projremove", ctx)
	if err != nil {
		return err
	}
	s.KeepsOnHit = hasRemove && remove == 0
	s.CancelAnim = s.RemAnim // projremanim unless given (bytecode.go:9025-9027)
	cancelAnim, hasCancelAnim, err := evalOptional(ctrl, "projcancelanim", ctx)
	if err != nil {
		return err
	}
	if hasCancelAnim {
		s.CancelAnim = max(int(cancelAnim), -1)
	}
	s.From, s.FromFacing = ctx.Position, ctx.Facing
	s.PosType = "p1"
	if raw, ok := ctrl.Parameters["postype"]; ok {
		s.PosType = strings.ToLower(strings.TrimSpace(raw))
	}
	s.P2From = ctx.P2
	s.ScreenLeft, s.ScreenRight = ctx.ViewEdges()
	ctx.ThrowProjectile(s.ID)
	ctx.NewProjectiles = append(ctx.NewProjectiles, s)
	return nil
}
