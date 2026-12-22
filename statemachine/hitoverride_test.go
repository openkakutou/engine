package statemachine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func TestHitOverride_ForceGuardIsReadAsABoolean(t *testing.T) {
	for value, want := range map[string]bool{"1": true, "0": false, "2": true} {
		ctx, err := applyHitOverride(cns.Controller{Type: "HitOverride", Parameters: map[string]string{"attr": "SCA, AA", "forceguard": value}}, evaluator.Context{})
		if err != nil {
			t.Fatalf("forceguard %s: %v", value, err)
		}
		if got := ctx.HitOverrides[0].ForceGuard; got != want {
			t.Errorf("forceguard %s: ForceGuard %v, want %v", value, got, want)
		}
	}
	ctx, _ := applyHitOverride(cns.Controller{Type: "HitOverride", Parameters: map[string]string{"attr": "SCA, AA"}}, evaluator.Context{})
	if ctx.HitOverrides[0].ForceGuard {
		t.Error("no forceguard: ForceGuard set, want false")
	}
}
