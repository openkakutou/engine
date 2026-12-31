package statemachine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
)

func TestHitOverride_ForceGuardIsReadAsABoolean(t *testing.T) {
	for value, want := range map[string]bool{"1": true, "0": false, "2": true} {
		var ctx evaluator.Context
		err := applyHitOverride(cns.Controller{Type: "HitOverride", Parameters: map[string]string{"attr": "SCA, AA", "forceguard": value}}, &ctx, &ctx)
		if err != nil {
			t.Fatalf("forceguard %s: %v", value, err)
		}
		if got := ctx.HitOverrides[0].ForceGuard; got != want {
			t.Errorf("forceguard %s: ForceGuard %v, want %v", value, got, want)
		}
	}
	var ctx evaluator.Context
	_ = applyHitOverride(cns.Controller{Type: "HitOverride", Parameters: map[string]string{"attr": "SCA, AA"}}, &ctx, &ctx)
	if ctx.HitOverrides[0].ForceGuard {
		t.Error("no forceguard: ForceGuard set, want false")
	}
}

func TestHitOverride_ReadsForceAirAndTheGuardFlags(t *testing.T) {
	var ctx evaluator.Context
	err := applyHitOverride(cns.Controller{Type: "HitOverride", Parameters: map[string]string{
		"attr": "SCA, AA", "forceair": "1", "guardflag": "HA", "guardflag.not": "L",
	}}, &ctx, &ctx)
	if err != nil {
		t.Fatal(err)
	}
	o := ctx.HitOverrides[0]
	if !o.ForceAir || !o.HasGuardFlag || o.GuardFlag != combat.GuardHigh|combat.GuardAir || !o.HasGuardFlagNot || o.GuardFlagNot != combat.GuardLow {
		t.Errorf("override %+v, want forceair, guardflag H and A, guardflag.not L", o)
	}
	var bare evaluator.Context
	_ = applyHitOverride(cns.Controller{Type: "HitOverride", Parameters: map[string]string{"attr": "SCA, AA"}}, &bare, &bare)
	if b := bare.HitOverrides[0]; b.ForceAir || b.HasGuardFlag || b.HasGuardFlagNot {
		t.Errorf("override %+v, want none of them set", b)
	}
}
