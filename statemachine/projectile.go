package statemachine

import (
	"fmt"
	"maps"
	"slices"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	RegisterController("Projectile", applyProjectile)
	registerReadingRedirect("ModifyProjectile", applyModifyProjectile)
}

// projectileKeys are the Projectile parameters that are not its HitDef's.
var projectileKeys = map[string]bool{
	"projid": true, "projanim": true, "projhitanim": true, "projremanim": true, "projcancelanim": true,
	"projremove": true, "projremovetime": true, "projshadow": true, "projmisstime": true, "projhits": true,
	"projpriority": true, "projsprpriority": true, "projedgebound": true, "projstagebound": true,
	"projheightbound": true, "projlayerno": true, "projscale": true, "projangle": true, "projreflection": true, "velocity": true, "velmul": true,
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
// shortcut: projdepthbound, projxangle, projyangle, projclsnscale, projclsnangle, projwindow, projxshear,
// projprojection, projfocallength and the shader parameters are not read.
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
	if err := readProjectile(ctrl, ctx, &s); err != nil {
		return err
	}
	// An animation the character lacks is replaced by the one its thrower shows, boxes included
	// (commitProjectile, v1.0.0, char.go:7605-7617; match ramlethal-ex-moves-2, tick 2819).
	if _, ok := ctx.Anims[s.Anim]; !ok {
		s.Anim = ctx.Anim
	}
	if _, ok := ctrl.Parameters["projremanim"]; !ok {
		s.RemAnim = s.HitAnim // projhitanim unless given (bytecode.go:9021-9023)
	}
	if _, ok := ctrl.Parameters["projcancelanim"]; !ok {
		s.CancelAnim = s.RemAnim // projremanim unless given (bytecode.go:9025-9027)
	}
	s.From, s.FromFacing = ctx.Position, ctx.Facing
	s.PosType = "p1"
	if raw, ok := ctrl.Parameters["postype"]; ok {
		s.PosType = posTypeOf(raw)
	}
	s.P2From = ctx.PlaceOfP2()
	s.ScreenLeft, s.ScreenRight = ctx.ViewEdges()
	ctx.ThrowProjectile(s.ID)
	ctx.NewProjectiles = append(ctx.NewProjectiles, s)
	return nil
}

// readProjectile gives s the parameters ctrl writes and leaves the others as they are.
func readProjectile(ctrl cns.Controller, ctx *evaluator.Context, s *evaluator.ProjectileSpawn) error {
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
	if hasCancelAnim {
		s.CancelAnim = max(int(cancelAnim), -1)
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
	angle, _, err := evalOptional(ctrl, "projangle", ctx)
	if err != nil {
		return err
	}
	s.Angle = angle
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
	return nil
}

// applyModifyProjectile is ModifyProjectile (modifyProjectile.Run, v1.0.0, bytecode.go): it records a
// change the engine makes to the active projectiles of the player redirectid names, the
// fighter itself without one. A helper has none of its own: those it throws are its player's.
// shortcut: with a redirectid the values are read even when the player has no projectile to change (a
// Random in them then draws), and a projid it writes is counted by NumProjID from the end of the turn.
// What Projectile does not read is not changed.
func applyModifyProjectile(ctrl cns.Controller, ctx *evaluator.Context) error {
	player, found, err := projectilesPlayer(ctrl, ctx)
	if err != nil || !found {
		return err
	}
	change := evaluator.ProjectileChange{ID: -1, Index: -1, Slot: player, Thrown: len(ctx.NewProjectiles), Written: map[string]bool{}}
	for _, selector := range []struct {
		name string
		dst  *int
	}{{"id", &change.ID}, {"index", &change.Index}} {
		v, ok, err := evalOptional(ctrl, selector.name, ctx)
		if err != nil {
			return err
		}
		if ok {
			*selector.dst = int(v)
		}
	}
	own := player < 0
	matched := matchingProjectiles(ctx.ProjectileIDs, change.ID, change.Index)
	if own && len(matched) == 0 {
		return nil
	}
	params := maps.Clone(ctrl.Parameters)
	// It is not the id of the HitDef: the compiler takes it out once read (stateParam, compiler.go:6063).
	delete(params, "id")
	delete(params, "index")
	delete(params, "redirectid")
	for name := range params {
		change.Written[name] = true
	}
	change.Values.HitDef = map[string]string{}
	if err := readProjectile(cns.Controller{Type: ctrl.Type, Parameters: params}, ctx, &change.Values); err != nil {
		return err
	}
	if own && change.Written["projid"] {
		// Cloned: the list may be shared with a copy of the fighter, a match kept to be played again.
		ctx.ProjectileIDs = slices.Clone(ctx.ProjectileIDs)
		for _, i := range matched {
			ctx.ProjectileIDs[i] = change.Values.ID
		}
	}
	ctx.ProjectileChanges = append(ctx.ProjectileChanges, change)
	return nil
}

// matchingProjectiles are the places in ids of those id and index name, any for one below 0
// (getMultipleProjs, v1.0.0, char.go:7664).
func matchingProjectiles(ids []int, id, index int) []int {
	var places []int
	for i, projectile := range ids {
		if id < 0 || projectile == id {
			places = append(places, i)
		}
	}
	if index < 0 {
		return places
	}
	if index >= len(places) {
		return nil
	}
	return places[index : index+1]
}

// projectilesPlayer is the slot of the player whose projectiles a ModifyProjectile changes, -1 for
// the fighter itself; found is false when there is nobody, or nothing, to change.
func projectilesPlayer(ctrl cns.Controller, ctx *evaluator.Context) (slot int, found bool, err error) {
	id, redirected, err := evalOptional(ctrl, "redirectid", ctx)
	if err != nil {
		return -1, false, err
	}
	if !redirected {
		return -1, !ctx.IsHelper, nil
	}
	ref, found := ctx.RefOfID(int(id))
	if !found {
		ctx.Warnings = append(ctx.Warnings, fmt.Sprintf("invalid RedirectID for ModifyProjectile: %d", int(id)))
		return -1, false, nil
	}
	return ref.Slot, ref.Serial == 0, nil
}

// projectileBound is a default bound written for a 320 wide space in the thrower's
// (int32(40 / localscl), char.go:2749-2751).
func projectileBound(ctx *evaluator.Context, bound float32) int {
	return int(bound / float32(ctx.Scl()))
}
