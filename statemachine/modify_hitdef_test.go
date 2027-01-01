package statemachine

import (
	"testing"

	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
)

func armedHitDef(t *testing.T, ctx *evaluator.Context) {
	t.Helper()
	attr, err := evaluator.ParseAttr("S, NA", true)
	if err != nil {
		t.Fatal(err)
	}
	written := map[string]string{"attr": "S, NA", "damage": "10, 5", "pausetime": "5, 6", "ground.hittime": "12"}
	ctx.HitDef = &evaluator.HitDef{Attr: attr, Written: written, GuardDist: [2]float64{10, 20}, Params: combat.ResolveHitDef(written, written["damage"], ctx.FillInput(attr, false, false))}
}

func armedReversalDef(t *testing.T, ctx *evaluator.Context) {
	t.Helper()
	armedHitDef(t, ctx)
	attr, err := evaluator.ParseAttr("SCA, NA", false)
	if err != nil {
		t.Fatal(err)
	}
	written := map[string]string{"reversal.attr": "SCA, NA", "pausetime": "5, 6"}
	ctx.HitDef = &evaluator.HitDef{Attr: ctx.HitDef.Attr, ReversalAttr: attr, Written: written, GuardDist: [2]float64{10, 20}, Params: combat.ResolveHitDef(written, "", ctx.FillInput(ctx.HitDef.Attr, true, false))}
}

func init() {
	for _, name := range []string{"modifyhitdef", "modifyreversaldef"} {
		namedCases[name] = namedCase{
			params: map[string]string{"damage": differs + ", 1"},
			prepare: func(runner, enemy *evaluator.Context) {
				for _, c := range []*evaluator.Context{runner, enemy} {
					c.HitDef = &evaluator.HitDef{Attr: 1, Written: map[string]string{"damage": "100, 50"}}
					if name == "modifyreversaldef" {
						c.HitDef = &evaluator.HitDef{Attr: 1, ReversalAttr: 1, Written: map[string]string{"damage": "100, 50"}}
					}
				}
			},
			observe: func(runner, enemy *evaluator.Context) []any {
				return []any{runner.HitDef.Written["damage"], enemy.HitDef.Written["damage"]}
			},
			want: []any{"100, 50", "3,1"},
		}
	}
}

// modifyHitDef.Run (bytecode.go:8366-8383): what the controller writes goes on the HitDef already armed, a part left out
// keeps what it was, and the engine is asked to write it on the HitDef it keeps.
func TestModifyHitDef_WritesWhatItNamesOnTheHitDefArmed(t *testing.T) {
	var ctx evaluator.Context
	armedHitDef(t, &ctx)
	before := ctx.HitDef.Written
	run(t, &ctx, "ModifyHitDef", map[string]string{"damage": "20", "ground.hittime": "30", "guard.dist": "7"})
	want := map[string]string{"attr": "S, NA", "damage": "20, 5", "pausetime": "5, 6", "ground.hittime": "30"}
	for key, v := range want {
		if ctx.HitDef.Written[key] != v {
			t.Errorf("%s = %q, want %q", key, ctx.HitDef.Written[key], v)
		}
	}
	if before["damage"] != "10, 5" {
		t.Errorf("the map it was given was written in place: damage %q", before["damage"])
	}
	if ctx.GuardDist() != [2]float64{7, 0} {
		t.Errorf("guard.dist %v, want the front 7 and a back left out 0", ctx.GuardDist())
	}
}

// A new attr is the one HitDefAttr reads at once, read as a HitDef's (one state type, the last, compiler.go:718-735).
func TestModifyHitDef_AnAttr_IsReadAtOnce(t *testing.T) {
	var ctx evaluator.Context
	armedHitDef(t, &ctx)
	run(t, &ctx, "ModifyHitDef", map[string]string{"attr": "A, ST"})
	want, _ := evaluator.ParseAttr("A, ST", true)
	if ctx.ArmedAttr() != want || ctx.HitDef.Written["attr"] != "A, ST" {
		t.Errorf("attr %d written %q, want %d and A, ST", ctx.ArmedAttr(), ctx.HitDef.Written["attr"], want)
	}
}

// It does nothing without an attr, or when a ReversalDef is armed (modifyHitDef.Run, bytecode.go:8376-8379).
func TestModifyHitDef_RefusedWithoutAHitDefOrWithAReversalDef(t *testing.T) {
	var none, reversal evaluator.Context
	run(t, &none, "ModifyHitDef", map[string]string{"damage": "20"})
	armedReversalDef(t, &reversal)
	run(t, &reversal, "ModifyHitDef", map[string]string{"damage": "20"})
	if none.HitDef != nil || reversal.HitDef.Written["damage"] != "" {
		t.Errorf("without a HitDef: %v; with a ReversalDef: %v, want nothing written", none.HitDef, reversal.HitDef.Written)
	}
}

// modifyReversalDef.Run (bytecode.go:8396-8425): it needs a ReversalDef armed; reversal.attr is read as a HitDef's attr is
// (compiler_functions.go:2339-2346, c.attr(data, true)): of the state types only the last letter counts.
func TestModifyReversalDef_ReadsTheReversalAttrOfItsOwn(t *testing.T) {
	var ctx evaluator.Context
	armedReversalDef(t, &ctx)
	run(t, &ctx, "ModifyReversalDef", map[string]string{"reversal.attr": "SCA, NA", "pausetime": "9", "reversal.guardflag": "H"})
	want, _ := evaluator.ParseAttr("SCA, NA", true)
	whole, _ := evaluator.ParseAttr("SCA, NA", false)
	if want == whole {
		t.Fatal("the attr of a HitDef and of a ReversalDef read the same: the test proves nothing")
	}
	if ctx.ReversalAttr() != want {
		t.Errorf("reversal attr %d, want %d (a state type only, the last)", ctx.ReversalAttr(), want)
	}
	if ctx.HitDef.Written["pausetime"] != "9, 6" || ctx.HitDef.Written["reversal.guardflag"] != "H" {
		t.Errorf("written %v", ctx.HitDef.Written)
	}
}

func TestModifyReversalDef_RefusedWithoutAReversalDef(t *testing.T) {
	var ctx evaluator.Context
	armedHitDef(t, &ctx)
	run(t, &ctx, "ModifyReversalDef", map[string]string{"pausetime": "9"})
	if ctx.HitDef.Written["pausetime"] != "5, 6" {
		t.Errorf("written %v, want nothing", ctx.HitDef.Written)
	}
}
