package statemachine

import (
	"fmt"
	"maps"
	"slices"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	registerActing("Projectile", applyProjectile)
	registerActing("ModifyProjectile", applyModifyProjectile)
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
// spawn the engine turns into a projectile of the fighter on, thrown from where it stands, its speeds, reach and
// bounds in its space (bytecode.go:8098-8258) and its HitDef as written. projhitanim and projremanim
// default to -1 and projhitanim; projremovetime to -1; velmul to 1.
// projhits and projpriority default to 1, projcancelanim to projremanim,
// projmisstime to 0, projremove to 1.
// projscale is the projectile's own drawing size; projsprpriority (3) and
// projlayerno (the fighter's own layer) are the order it is drawn in.
// The bounds default to 40, 40 and -240, 1 in a 320 wide space.
// shortcut: projdepthbound, projxangle, projyangle, projclsnscale, projclsnangle, projwindow, projxshear,
// projprojection, projfocallength and the shader parameters are not read.
func applyProjectile(ctrl cns.Controller, runner, on *evaluator.Context) error {
	// The limit is judged before anything is read or allocated, as Ikemen GO
	// does (bytecode.go:8782-8785): a state throwing every run for hundreds
	// of runs costs nothing once the player is full.
	if on.ProjectileRefused() {
		return nil
	}
	s := evaluator.ProjectileSpawn{RemoveTime: -1, HitAnim: -1, VelMul: [2]float64{1, 1}, Scale: [2]float64{1, 1}, HitDef: map[string]string{}, Hits: 1, Priority: 1, SprPriority: 3, LayerNo: on.LayerNo, Reflection: -1, AttackMuls: on.AttackMuls, TeamSide: on.Side}
	s.EdgeBound, s.HeightBound = projectileBound(on, 40), [2]int{projectileBound(on, -240), projectileBound(on, 1)}
	s.StageBound = s.EdgeBound
	if err := readProjectile(ctrl, runner, spaceScale(runner, on), &s); err != nil {
		return err
	}
	// An animation the character lacks is replaced by the one its thrower shows, boxes included
	// (commitProjectile, v1.0.0, char.go:7605-7617; match ramlethal-ex-moves-2, tick 2819).
	if _, ok := on.Anims[s.Anim]; !ok {
		s.Anim = on.Anim
	}
	if _, ok := ctrl.Parameters["projremanim"]; !ok {
		s.RemAnim = s.HitAnim // projhitanim unless given (bytecode.go:9021-9023)
	}
	if _, ok := ctrl.Parameters["projcancelanim"]; !ok {
		s.CancelAnim = s.RemAnim // projremanim unless given (bytecode.go:9025-9027)
	}
	s.From, s.FromFacing = on.Position, on.Facing
	s.HitDefIkemen = on.RunsIkemenStates()
	s.PosType = "p1"
	if raw, ok := ctrl.Parameters["postype"]; ok {
		s.PosType = posTypeOf(raw)
	}
	s.P2From = on.PlaceOfP2()
	s.ScreenLeft, s.ScreenRight = on.ViewEdges()
	on.ThrowProjectile(s.ID)
	on.NewProjectiles = append(on.NewProjectiles, s)
	if on != runner {
		runner.ThrowsFor = append(runner.ThrowsFor, on.Ref())
	}
	return nil
}

// readProjectile gives s the parameters ctrl writes, read on runner, and leaves the others as they are: the speeds, the
// offset and the bounds times scale, which is that of the space of the fighter that throws it.
func readProjectile(ctrl cns.Controller, runner *evaluator.Context, scale float64, s *evaluator.ProjectileSpawn) error {
	// Ikemen GO reads the parameters in the order its compiler writes them
	// (compiler_functions.go:2404-2560), the HitDef block among them: a Random in one
	// draws before the ones that come after it.
	readInt := func(key string, dst *int) error {
		v, ok, err := evalOptional(ctrl, key, runner)
		if err != nil {
			return err
		}
		if ok {
			*dst = int(v)
		}
		return nil
	}
	// A length is a whole number of the space of the fighter that throws it (bytecode.go:8217-8226).
	// shortcut: v1.0.0 goes through a float32, which makes 99999999 of a bound 100000000; kept as written, as the recorded
	// matches have it.
	readLength := func(key string, dst *int) error {
		v, ok, err := evalOptional(ctrl, key, runner)
		if err != nil {
			return err
		}
		if ok {
			*dst = int(v * scale)
		}
		return nil
	}
	if err := readInt("projid", &s.ID); err != nil {
		return err
	}
	remove, hasRemove, err := evalOptional(ctrl, "projremove", runner)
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
			v, err := evalPart(ctrl, "projshadow", part, runner)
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
	remAnim, hasRemAnim, err := evalOptional(ctrl, "projremanim", runner)
	if err != nil {
		return err
	}
	if hasRemAnim {
		s.RemAnim = int(remAnim)
	}
	cancelAnim, hasCancelAnim, err := evalOptional(ctrl, "projcancelanim", runner)
	if err != nil {
		return err
	}
	if hasCancelAnim {
		s.CancelAnim = max(int(cancelAnim), -1)
	}
	readPair := func(key string, dst *[2]float64, factor float64) error {
		raw, ok := ctrl.Parameters[key]
		if !ok {
			return nil
		}
		for i, part := range evaluator.SplitList(raw) {
			if i > 1 || part == "" {
				break
			}
			v, err := evalPart(ctrl, key, part, runner)
			if err != nil {
				return err
			}
			dst[i] = v.Float() * factor
		}
		return nil
	}
	for _, pair := range []struct {
		key    string
		dst    *[2]float64
		factor float64
	}{{"velocity", &s.Velocity, scale}, {"velmul", &s.VelMul, 1}, {"remvelocity", &s.RemVel, scale}, {"accel", &s.Accel, scale}, {"projscale", &s.Scale, 1}} {
		if err := readPair(pair.key, pair.dst, pair.factor); err != nil {
			return err
		}
	}
	angle, _, err := evalOptional(ctrl, "projangle", runner)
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
	s.HitDef = ResolveHitDef(cns.Controller{Type: ControllerTypeHitDef, Parameters: s.HitDef}, runner).Parameters
	if raw, ok := ctrl.Parameters["teamside"]; ok {
		side, valid, err := TeamSideParam(raw, runner)
		if err != nil {
			return fmt.Errorf("%s teamside %q: %w", ctrl.Type, raw, err)
		}
		if valid {
			s.TeamSide = side
		}
	}
	if err := readPair("offset", &s.Offset, scale); err != nil {
		return err
	}
	if err := readInt("projsprpriority", &s.SprPriority); err != nil {
		return err
	}
	layer, hasLayer, err := evalOptional(ctrl, "projlayerno", runner)
	if err != nil {
		return err
	}
	if hasLayer {
		s.LayerNo = min(max(int(layer), -1), 1)
	}
	if err := readLength("projstagebound", &s.StageBound); err != nil {
		return err
	}
	if err := readLength("projedgebound", &s.EdgeBound); err != nil {
		return err
	}
	height := [2]float64{float64(s.HeightBound[0]), float64(s.HeightBound[1])}
	if err := readPair("projheightbound", &height, scale); err != nil {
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

// applyModifyProjectile is ModifyProjectile (modifyProjectile.Run, v1.0.0, bytecode.go:8433): it records a
// change the engine makes to the active projectiles of the fighter on. A helper has none of its own: those it throws
// are its player's, and none are changed through it.
// shortcut: for another fighter the values are read even when the player has no projectile to change (a
// Random in them then draws), and a projid it writes is counted by NumProjID from the end of the turn.
// What Projectile does not read is not changed.
func applyModifyProjectile(ctrl cns.Controller, runner, on *evaluator.Context) error {
	if on.IsHelper {
		return nil
	}
	player := -1
	if on != runner {
		player = on.SelfSlot()
	}
	change := evaluator.ProjectileChange{ID: -1, Index: -1, Slot: player, Thrown: len(runner.NewProjectiles), Written: map[string]bool{}}
	for _, selector := range []struct {
		name string
		dst  *int
	}{{"id", &change.ID}, {"index", &change.Index}} {
		v, ok, err := evalOptional(ctrl, selector.name, runner)
		if err != nil {
			return err
		}
		if ok {
			*selector.dst = int(v)
		}
	}
	own := player < 0
	matched := matchingProjectiles(on.ProjectileIDs, change.ID, change.Index)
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
	if err := readProjectile(cns.Controller{Type: ctrl.Type, Parameters: params}, runner, 1, &change.Values); err != nil {
		return err
	}
	if own && change.Written["projid"] {
		// Cloned: the list may be shared with a copy of the fighter, a match kept to be played again.
		on.ProjectileIDs = slices.Clone(on.ProjectileIDs)
		for _, i := range matched {
			on.ProjectileIDs[i] = change.Values.ID
		}
	}
	runner.ProjectileChanges = append(runner.ProjectileChanges, change)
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

// projectileBound is a default bound written for a 320 wide space in the thrower's
// (int32(40 / localscl), char.go:2749-2751).
func projectileBound(ctx *evaluator.Context, bound float32) int {
	return int(bound / float32(ctx.Scl()))
}
