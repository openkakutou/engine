package statemachine

import (
	"strings"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
)

// The HitDef and the ReversalDef of the fighter named by a redirectid are filled with that fighter's constants, localcoord and
// Ikemen100Bugs, only their numbers are evaluated on the fighter that runs them (v1.0.0, hitDef.Run and reversalDef.Run:
// crun.hitdef.reset(crun), finalizeParams(crun), bytecode.go:7972, 7997, 8017).
func TestHitDefAndReversalDef_AreFilledWithTheConstantsOfTheFighterNamed(t *testing.T) {
	for _, name := range []string{"HitDef", "ReversalDef"} {
		t.Run(name, func(t *testing.T) {
			runner, enemy := redirectedPair()
			runner.Consts, enemy.Consts = evaluator.DefaultConstantsAt(320, 240), evaluator.DefaultConstantsAt(1280, 960)
			enemy.Ikemen100Bugs = true
			params := map[string]string{"attr": "S, NA", "reversal.attr": "SCA, NA", "ground.slidetime": "5", "ground.hittime": "12", "redirectid": "enemynear, ID"}
			if err := controllers[strings.ToLower(name)].runText(cns.Controller{Type: name, Parameters: params}, runner); err != nil {
				t.Fatal(err)
			}
			hitDef := enemy.HitDef
			if hitDef == nil {
				t.Fatal("the fighter named has no HitDef")
			}
			ownScale, runnerScale := combat.ParseHitDefAt(nil, enemy.OriginScl()), combat.ParseHitDefAt(nil, runner.OriginScl())
			if ownScale.YAccel == runnerScale.YAccel {
				t.Fatalf("the two fighters have the same yaccel %v by default: the test tells nothing", ownScale.YAccel)
			}
			if got := hitDef.Params.YAccel; got != ownScale.YAccel {
				t.Errorf("yaccel %v, want %v of the fighter named, not %v of the runner", got, ownScale.YAccel, runnerScale.YAccel)
			}
			if got := hitDef.Params.GuardHitTime; got != 5 {
				t.Errorf("guard.hittime %d, want 5: the Ikemen100Bugs of the fighter named give the ground.slidetime", got)
			}
		})
	}
}

// A HitDef whose attr names no attack class is 0, so it arms nothing (finalizeParams, v1.0.0, char.go:845-847); one with a class
// keeps its attr.
func TestHitDef_AnAttrWithNoAttackClass_ArmsNothing(t *testing.T) {
	for _, c := range []struct {
		attr  string
		armed bool
	}{{"S", false}, {"C", false}, {"S, NA", true}} {
		var ctx evaluator.Context
		run(t, &ctx, "HitDef", map[string]string{"attr": c.attr})
		if got := ctx.ArmedAttr() > 0; got != c.armed {
			t.Errorf("attr %q: armed %v (attr %d), want %v", c.attr, got, ctx.ArmedAttr(), c.armed)
		}
	}
}

// A HitDef writes its guard.dist whatever its attr (v1.0.0, bytecode.go:7767-7780 sets it as it reads the parameter).
func TestHitDef_GuardDist_IsWrittenWhateverTheAttr(t *testing.T) {
	for _, attr := range []string{"S, NA", "S", ""} {
		var ctx evaluator.Context
		run(t, &ctx, "HitDef", map[string]string{"attr": attr, "guard.dist": "50, 20"})
		if got := ctx.GuardDist(); got != [2]float64{50, 20} {
			t.Errorf("attr %q: guard distance %v, want [50 20]", attr, got)
		}
	}
}
