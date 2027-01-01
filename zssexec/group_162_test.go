package zssexec

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
)

// The nine controllers of item 162 run from a .zss state as they do from a .cns one: the registry is the same.
func TestStep_TheControllersThatChangeAHitABoxTheGroundOrTheKeys_RunInZSS(t *testing.T) {
	ctx := evaluator.Context{
		RoundTimer: 500, RoundTimerMax: 1000, Cheats: []input.Cheat{{Name: "held"}},
		HitDef: &evaluator.HitDef{Attr: 1, Written: map[string]string{"damage": "10, 5"}},
	}
	result := stepBody(t, ctx,
		"GroundLevelOffset{value: 5}",
		`AssertCommand{name: "held"; buffer.time: 3}`,
		"ShiftInput{input: a; output: b}",
		"RoundTimeAdd{value: 20}",
		"RoundTimeSet{value: 40}",
		"RoundTimeAdd{value: -10}",
		"TransformClsn{scale: 2, 1; angle: 10}",
		"OverrideClsn{group: Clsn1; index: 0; rect: 1, 2, 3, 4}",
		"ModifyHitDef{damage: 20}",
	)
	got := result.Context
	if len(result.Unsupported) != 0 {
		t.Errorf("unsupported: %v", result.Unsupported)
	}
	if got.GroundLevelOffset != 5 || !got.ActiveCommands["held"] || len(got.InputShift) != 1 || got.RoundTimer != 30 {
		t.Errorf("ground level %v, commands %v, shift %v, timer %d", got.GroundLevelOffset, got.ActiveCommands, got.InputShift, got.RoundTimer)
	}
	if !got.ClsnChanges.Scaled || got.ClsnChanges.Angle != 10 || len(got.ClsnChanges.Overrides) != 1 || got.HitDef.Written["damage"] != "20, 5" {
		t.Errorf("boxes %+v, damage %q", got.ClsnChanges, got.HitDef.Written["damage"])
	}
}
