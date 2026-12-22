package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// A projectile is drawn at its thrower's ratio times its projscale; with
// size.proj.doscale also times the thrower's size.xscale and size.yscale
// (char.go:7915-7919, 3283-3291).
func TestSpawnProjectiles_DrawScaleIsProjscaleTimesDoscale(t *testing.T) {
	consts := evaluator.DefaultConstantsAt(320, 240).WithSize(map[string]float64{"size.xscale": 1.5, "size.yscale": 2, "size.proj.doscale": 1})
	for name, tc := range map[string]struct {
		consts *evaluator.Constants
		want   [2]float64
	}{
		"projscale only":     {evaluator.DefaultConstantsAt(320, 240), [2]float64{0.5, 3}},
		"with doscale":       {consts, [2]float64{0.75, 6}},
		"doscale is checked": {consts.WithSize(map[string]float64{"size.proj.doscale": 0}), [2]float64{0.5, 3}},
	} {
		thrower := &evaluator.Context{FighterState: match.FighterState{Facing: match.FacingRight}, Consts: tc.consts}
		thrower.NewProjectiles = []evaluator.ProjectileSpawn{{ID: 1, Scale: [2]float64{0.5, 3}}}
		var rt FighterRuntime
		spawnProjectiles(thrower, &rt)
		if got := rt.Projectiles[0].DrawScale(); got != tc.want {
			t.Errorf("%s: draw scale = %v, want %v", name, got, tc.want)
		}
	}
}

// A hit's spark is drawn at sparkscale, 1, 1 when the HitDef gives none
// (char.go:761, 11399).
func TestHitSpark_ReportsItsSparkscale(t *testing.T) {
	attacker := &evaluator.Context{FighterState: match.FighterState{Facing: match.FacingRight}}
	defender := &evaluator.Context{FighterState: match.FighterState{Facing: match.FacingLeft}}
	for name, tc := range map[string]struct {
		params  map[string]string
		guarded bool
		want    []float64
	}{
		"given":         {map[string]string{"sparkscale": "2, 3"}, false, []float64{2, 3}},
		"x only":        {map[string]string{"sparkscale": "2"}, false, []float64{2, 1}},
		"absent":        {map[string]string{}, false, []float64{1, 1}},
		"guard":         {map[string]string{"sparkscale": "2, 3", "guard.sparkscale": "0.5, 4"}, true, []float64{0.5, 4}},
		"guard default": {map[string]string{"sparkscale": "2, 3"}, true, []float64{1, 1}},
	} {
		got := hitSpark(attacker, defender, tc.params, tc.guarded).Param("sparkscale").Values
		if len(got) != 2 || got[0] != tc.want[0] || got[1] != tc.want[1] {
			t.Errorf("%s: scale = %v, want %v", name, got, tc.want)
		}
	}
}

// A helper made with size.xscale draws and bumps at its own size, not its
// root's, and the root keeps its own (bytecode.go:6191-6194).
func TestSpawnHelpers_TakesItsOwnSizeParameters(t *testing.T) {
	prog := casterProgram(nil)
	rt, err := prog.NewRuntime(match.FighterState{Facing: match.FacingRight, Health: 1000})
	if err != nil {
		t.Fatal(err)
	}
	rt.Context.NewHelpers = []evaluator.HelperSpawn{{PosType: "p1", Facing: 1, Size: map[string]float64{"size.xscale": 0.5}}}
	spawnHelpers(&rt, &rt.Context, 0, prog, evaluator.Opponent{}, nil)
	if len(rt.Helpers) != 1 {
		t.Fatalf("%d helpers, want 1", len(rt.Helpers))
	}
	hx, _ := rt.Helpers[0].Context.Consts.Scales()
	rx, _ := rt.Context.Consts.Scales()
	if hx != 0.5 || rx != 1 {
		t.Errorf("helper xscale %v (want 0.5), root xscale %v (want 1)", hx, rx)
	}
}
