package evaluator

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/hitdetect"
	"github.com/openkakutou/engine/v2/match"
)

// projectileContext is a fighter 320 wide with a projectile of a 640-wide space, its second one of the id 900.
func projectileContext() Context {
	attr, _ := ParseAttr("S, SP", true)
	p := ProjectileState{
		ID: 900, Anim: 200, AnimElapsed: 4, Time: 7, Facing: match.FacingLeft, Scl: 0.5,
		Pos: [2]float64{100, -40}, Vel: [2]float64{6, -2}, Accel: [2]float64{0.5, 1}, VelMul: [2]float64{0.75, 0.5}, RemVel: [2]float64{-4, 2},
		Scale: [2]float64{0.5, 2}, Angle: 30, HitAnim: 201, RemAnim: 202, CancelAnim: 203, Hits: 2, HitsMax: 3, Priority: 4,
		RemoveTime: 36, MissTime: 5, PauseMoveTime: 6, SuperMoveTime: -1, EdgeBound: 81, StageBound: 90, HeightBound: [2]int{-481, 3},
		SprPriority: 3, LayerNo: 1, Shadow: [3]int{10, 20, 30}, Side: match.SideP2, Attr: attr, GuardFlag: combat.HitHigh | combat.HitLow, HitFlag: combat.HitAir,
	}
	return Context{
		Anims:  map[int]air.Animation{200: {Frames: []air.Frame{{Time: 3}, {Time: 4}}}},
		Camera: Camera{Pos: [2]float64{10, 0}, Zoom: 1},
		SeeProjectile: func(_, _ *Context, id, index int) (ProjectileState, bool) {
			return p, id == 900 && index == 1
		},
	}
}

func TestProjVar_ReadsTheProjectileOfThatIDAndIndex(t *testing.T) {
	ctx := projectileContext()
	for name, want := range map[string]float64{
		"Pos X": 40, "Pos Y": -20, "Pos Z": 0, "Vel X": 3, "Vel Y": -1, "Vel Z": 0, "Accel X": 0.25, "Accel Y": 0.5, "Accel Z": 0,
		"VelMul X": 0.75, "VelMul Y": 0.5, "VelMul Z": 1, "RemVelocity X": -2, "RemVelocity Y": 1, "RemVelocity Z": 0,
		"Scale X": 0.5, "Scale Y": 2, "Angle": 30, "Angle X": 0, "Angle Y": 0, "XShear": 0,
		"Anim": 200, "AnimElem": 2, "Time": 7, "Facing": -1, "TeamSide": 2,
		"ProjID": 900, "ProjHitAnim": 201, "ProjRemAnim": 202, "ProjCancelAnim": 203, "ProjHits": 2, "ProjHitsMax": 3, "ProjPriority": 4,
		"ProjRemove": 1, "ProjRemoveTime": 36, "ProjMissTime": 5, "PauseMoveTime": 6, "SuperMoveTime": -1,
		"ProjEdgeBound": 40, "ProjStageBound": 45, "LowBound": -240, "HighBound": 1, "ProjSprPriority": 3, "ProjLayerNo": 1,
		"Shadow R": 10, "Shadow G": 20, "Shadow B": 30,
	} {
		if got := evalFloat(t, "ProjVar(900, 1, "+name+")", ctx); got != want {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
}

func TestProjVar_ComparesTheFlags(t *testing.T) {
	ctx := projectileContext()
	for text, want := range map[string]float64{
		"Attr) = SCA, SP": 1, "Attr) = SCA, NP": 0, "Attr) = A, SP": 0, "Attr) != SCA, NP": 0, "Attr) != A, NP": 1,
		"GuardFlag) = L": 1, "GuardFlag) = M": 1, "GuardFlag) = A": 0, "GuardFlag) != M": 0, "GuardFlag) != H": 1,
		"HitFlag) = MA": 1, "HitFlag) = H+": 0, "HitFlag) = A && 1": 1,
	} {
		if got := evalFloat(t, "ProjVar(900, 1, "+text, ctx); got != want {
			t.Errorf("%s = %v, want %v", text, got, want)
		}
	}
}

func TestProjVar_OfNoProjectileIsUndefined(t *testing.T) {
	ctx := projectileContext()
	for _, text := range []string{"ProjVar(900, 0, Time)", "ProjVar(900, -1, Time)", "ProjVar(1, 1, Pos X)", "ProjVar(900, 0, Attr) = SCA, SP"} {
		v, err := Evaluate(text, ctx)
		if err != nil || v.Kind != KindUndefined {
			t.Errorf("%s = %v, %v, want undefined", text, v, err)
		}
	}
}

// Its projectiles are its player's (canOwnProjectiles, v1.0.0, char.go:6046-6048).
func TestProjVar_OfAHelperIsUndefined(t *testing.T) {
	ctx := projectileContext()
	ctx.IsHelper = true
	v, err := Evaluate("ProjVar(900, 1, Time)", ctx)
	if err != nil || v.Kind != KindUndefined {
		t.Errorf("ProjVar = %v, %v, want undefined", v, err)
	}
}

func TestProjVar_RefusesWhatIsNoVariable(t *testing.T) {
	for _, text := range []string{"ProjVar(900, 0, Speed)", "ProjVar(900, 0, Vel)", "ProjVar(900, 0)", "ProjVar(900, 0, 3)", "ProjVar(900, 0, HitFlag)",
		"ProjVar(900, 0, HitFlag) = Z", "ProjVar(900, 0, Attr) > SCA, NP"} {
		if _, err := Evaluate(text, projectileContext()); err == nil {
			t.Errorf("%s: no error", text)
		}
	}
}

func TestProjClsnOverlap_LooksAtBothBoxesOfTheProjectile(t *testing.T) {
	box := []air.ClsnBox{{Left: -5, Top: -5, Right: 5, Bottom: 5}}
	target := &Context{FighterState: match.FighterState{Side: match.SideP2, Position: match.Position{X: 50}},
		Anims: map[int]air.Animation{0: {Frames: []air.Frame{{Time: -1, Clsn2: box}}}}}
	for name, frame := range map[string]air.Frame{"attack box": {Time: -1, Clsn1: box}, "hurt box": {Time: -1, Clsn2: box}} {
		for x, want := range map[float64]float64{52: 1, 80: 0} {
			ctx := Context{P2: target, Anims: map[int]air.Animation{200: {Frames: []air.Frame{frame}}}}
			ctx.SeeProjectile = func(_, _ *Context, id, index int) (ProjectileState, bool) {
				place := ProjectileState{Anim: 200, Scl: 1, Position: match.Position{X: x}, Space: hitdetect.Space{Pos: 1, Anim: 1, XScale: 1, YScale: 1}}
				return place, id == -1 && index == 0
			}
			for text, wanted := range map[string]float64{"ProjClsnOverlap(0, 57, Clsn2)": want, "ProjClsnOverlap(0, 57, Clsn1)": 0, "ProjClsnOverlap(1, 57, Clsn2)": 0, "ProjClsnOverlap(0, 99, Clsn2)": 0} {
				if got := evalFloat(t, text, ctx); got != wanted {
					t.Errorf("%s at %v: %s = %v, want %v", name, x, text, got, wanted)
				}
			}
		}
	}
}

// The boxes of the fighter a projectile is tested against are the changed ones: moved by an OverrideClsn, scaled by a
// TransformClsn, and a size box that was taken away is no box, not one at the origin (projClsnCheckSingle, v1.0.0,
// char.go:10300-10382, getClsn 10205-10290).
func TestProjClsnOverlap_FollowsTheChangesOfTheBoxesOfItsTarget(t *testing.T) {
	box := []air.ClsnBox{{Left: -5, Top: -5, Right: 5, Bottom: 5}}
	for _, c := range []struct {
		name    string
		changes ClsnChanges
		kept    ClsnScaleKept
		kind    string
		at      float64
		want    float64
	}{
		{"as it is, out of reach", ClsnChanges{}, ClsnScaleKept{}, "Clsn2", 62, 0},
		{"scaled to reach it", ClsnChanges{}, ClsnScaleKept{Mul: [2]float64{3, 3}, Set: true}, "Clsn2", 62, 1},
		{"scaled away from it", ClsnChanges{}, ClsnScaleKept{Mul: [2]float64{0.1, 0.1}, Set: true}, "Clsn2", 58, 0},
		{"as it is, in reach", ClsnChanges{}, ClsnScaleKept{}, "Clsn2", 58, 1},
		{"its box moved to it", ClsnChanges{Overrides: []ClsnOverride{{Group: 2, Index: 0, Rect: [4]float64{5, -5, 25, 5}}}}, ClsnScaleKept{}, "Clsn2", 70, 1},
		{"its box taken away", ClsnChanges{Overrides: []ClsnOverride{{Group: 2, Index: -1}}}, ClsnScaleKept{}, "Clsn2", 52, 0},
		{"its size box taken away, not put at the origin", ClsnChanges{Overrides: []ClsnOverride{{Group: 3, Index: -1}}}, ClsnScaleKept{}, "Size", 0, 0},
	} {
		target := &Context{FighterState: match.FighterState{Side: match.SideP2, Position: match.Position{X: 50}},
			Anims:       map[int]air.Animation{0: {Frames: []air.Frame{{Time: -1, Clsn2: box}}}},
			ClsnChanges: c.changes, ClsnScaleKept: c.kept}
		ctx := Context{P2: target, Anims: map[int]air.Animation{200: {Frames: []air.Frame{{Time: -1, Clsn1: box}}}}}
		ctx.SeeProjectile = func(_, _ *Context, id, index int) (ProjectileState, bool) {
			place := ProjectileState{Anim: 200, Scl: 1, Position: match.Position{X: c.at}, Space: hitdetect.Space{Pos: 1, Anim: 1, XScale: 1, YScale: 1}}
			return place, id == -1 && index == 0
		}
		if got := evalFloat(t, "ProjClsnOverlap(0, 57, "+c.kind+")", ctx); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
