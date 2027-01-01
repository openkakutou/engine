package statemachine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// A ModifyHitDef does not fill again what its HitDef filled from the values it changes: guard.pausetime, given the pause
// time of the HitDef, stays as it was (bytecode.go:8366-8383 writes c.hitdef, finalizeParams runs only in hitDef.Run).
func TestModifyHitDef_DoesNotFillAgain_WhatTheHitDefFilled(t *testing.T) {
	var ctx evaluator.Context
	run(t, &ctx, "HitDef", map[string]string{"attr": "S, NA", "pausetime": "5, 6", "damage": "23"})
	run(t, &ctx, "ModifyHitDef", map[string]string{"pausetime": "20, 21", "damage": "100"})
	params := ctx.HitDef.Params
	if params.PauseTime != [2]int{20, 21} || params.GuardPauseTime != [2]int{5, 6} || params.GetPower[0] != 16 {
		t.Errorf("pause time %v, guard pause time %v, power %d; want [20 21], [5 6] and 16 as the HitDef filled them", params.PauseTime, params.GuardPauseTime, params.GetPower[0])
	}
}

func attrOf(t *testing.T, text string, state bool) int32 {
	t.Helper()
	attr, err := evaluator.ParseAttr(text, state)
	if err != nil {
		t.Fatal(err)
	}
	return attr
}

// A ModifyHitDef that writes an attr in the turn of the HitDef is the attr the triggers and the hits read, whatever ran
// before it (modifyHitDef.Run writes c.hitdef.attr, bytecode.go:8366-8383).
func TestModifyHitDef_AnAttrInTheTurnOfTheHitDef_IsTheOneRead(t *testing.T) {
	var ctx evaluator.Context
	run(t, &ctx, "HitDef", map[string]string{"attr": "S, NA"})
	run(t, &ctx, "ModifyHitDef", map[string]string{"attr": "A, HA"})
	if want := attrOf(t, "A, HA", true); ctx.ArmedAttr() != want || ctx.HitDef.Params.Attr != want {
		t.Errorf("attr %d and attr of the parameters %d, want %d", ctx.ArmedAttr(), ctx.HitDef.Params.Attr, want)
	}
}

// hitonce is worked out when the HitDef runs (char.go:851-858): true by default for a throw, and a ModifyHitDef changes it
// only by writing it, not by changing the attr.
func TestModifyHitDef_HitOnce_IsWorkedOutOnceAndChangedOnlyWhenWritten(t *testing.T) {
	var ctx evaluator.Context
	run(t, &ctx, "HitDef", map[string]string{"attr": "S, NA"})
	run(t, &ctx, "ModifyHitDef", map[string]string{"attr": "S, AT"})
	if ctx.HitDef.HitOnce {
		t.Error("hitonce true after an attr of a throw was written, want false as the HitDef ran")
	}
	run(t, &ctx, "ModifyHitDef", map[string]string{"hitonce": "1"})
	if !ctx.HitDef.HitOnce {
		t.Error("hitonce false after it was written 1")
	}
	run(t, &ctx, "HitDef", map[string]string{"attr": "S, AT"})
	if !ctx.HitDef.HitOnce {
		t.Error("hitonce false for a throw that writes none, want true")
	}
	run(t, &ctx, "ModifyHitDef", map[string]string{"attr": "S, NA"})
	if !ctx.HitDef.HitOnce {
		t.Error("hitonce false after the attr of a throw was changed, want true as the HitDef ran")
	}
}

// hitonce is a boolean: any number but 0 is true, a negative one too (hitDef_hitonce, bytecode.go:7620-7621, ToB 1121-1126).
func TestHitDef_ANegativeHitOnce_IsTrue(t *testing.T) {
	var ctx evaluator.Context
	run(t, &ctx, "HitDef", map[string]string{"attr": "S, NA", "hitonce": "-1"})
	if !ctx.HitDef.HitOnce {
		t.Error("hitonce false for -1, want true")
	}
}

// One finalizeParams fills a HitDef and a ReversalDef (bytecode.go:7997, 8035): the fighter reversed is unhittable for the
// pause time plus one (char.go:984-998), and a ModifyReversalDef that changes the pause time does not change it.
func TestReversalDef_UnhittableTime_IsFilledOnceAndNotChanged(t *testing.T) {
	var ctx evaluator.Context
	run(t, &ctx, "ReversalDef", map[string]string{"reversal.attr": "SCA, NA", "pausetime": "5, 5"})
	if got := ctx.HitDef.Params.UnhittableTime; got != [2]int{-1, 6} {
		t.Fatalf("unhittable time %v, want [-1 6]", got)
	}
	run(t, &ctx, "ModifyReversalDef", map[string]string{"pausetime": "30, 30"})
	if got := ctx.HitDef.Params.UnhittableTime; got != [2]int{-1, 6} {
		t.Errorf("unhittable time %v after the pause time was changed, want [-1 6] as filled", got)
	}
}

// A ReversalDef that reverses nothing (no reversal.attr) writes its attr all the same (hitDef.runSub, bytecode.go:8028-8030).
func TestReversalDef_WithoutAReversalAttr_HasTheAttrItWrites(t *testing.T) {
	var ctx evaluator.Context
	run(t, &ctx, "ReversalDef", map[string]string{"attr": "S, NA"})
	if ctx.ArmedAttr() != attrOf(t, "S, NA", true) || ctx.ReversalAttr() != 0 {
		t.Errorf("attr %d and reversal attr %d, want S, NA and none", ctx.ArmedAttr(), ctx.ReversalAttr())
	}
}

// A HitDef without a valid attr has none: hitdef.reset clears what the last one wrote (char.go:867-871).
func TestHitDef_WithoutAnAttr_ForgetsTheOneBefore(t *testing.T) {
	var ctx evaluator.Context
	run(t, &ctx, "HitDef", map[string]string{"attr": "S, NA"})
	run(t, &ctx, "HitDef", map[string]string{"damage": "5"})
	if ctx.ArmedAttr() != 0 {
		t.Errorf("attr %d, want none", ctx.ArmedAttr())
	}
}

// The teamside a ModifyHitDef writes is the one the HitDef hits for from then on, and is left alone when not written.
func TestModifyHitDef_ATeamside_ChangesTheSideAndOnlyThen(t *testing.T) {
	var ctx evaluator.Context
	run(t, &ctx, "HitDef", map[string]string{"attr": "S, NA", "teamside": "1"})
	if ctx.HitDef.Side != match.SideP1 {
		t.Fatalf("side %v, want P1's", ctx.HitDef.Side)
	}
	run(t, &ctx, "ModifyHitDef", map[string]string{"damage": "5"})
	if ctx.HitDef.Side != match.SideP1 {
		t.Errorf("side %v after a change that writes none, want P1's", ctx.HitDef.Side)
	}
	run(t, &ctx, "ModifyHitDef", map[string]string{"teamside": "2"})
	if ctx.HitDef.Side != match.SideP2 {
		t.Errorf("side %v, want P2's", ctx.HitDef.Side)
	}
}

// What a change writes on a fighter that is not the one that runs it goes on that fighter's HitDef alone, and the value
// of the one it was made from is not written in place.
func TestModifyHitDef_OnAnotherFighter_ChangesItsHitDefAlone(t *testing.T) {
	var runner, on evaluator.Context
	run(t, &runner, "HitDef", map[string]string{"attr": "S, NA", "damage": "10"})
	run(t, &on, "HitDef", map[string]string{"attr": "S, NA", "damage": "10"})
	before := on.HitDef
	ctrl := cns.Controller{Type: "ModifyHitDef", Parameters: map[string]string{"damage": "20"}}
	if err := applyModifyHitDef(ctrl, &runner, &on); err != nil {
		t.Fatal(err)
	}
	if on.HitDef.Written["damage"] != "20" || runner.HitDef.Written["damage"] != "10" || before.Written["damage"] != "10" {
		t.Errorf("damage %q on the fighter, %q on the runner, %q in the value it had, want 20, 10 and 10", on.HitDef.Written["damage"], runner.HitDef.Written["damage"], before.Written["damage"])
	}
}

// A ReversalDef that runs after a modified one keeps nothing of the changes.
func TestReversalDef_AfterAModifiedOne_KeepsNothingOfIt(t *testing.T) {
	var ctx evaluator.Context
	run(t, &ctx, "ReversalDef", map[string]string{"reversal.attr": "SCA, NA", "pausetime": "5, 5", "sparkno": "1"})
	run(t, &ctx, "ModifyReversalDef", map[string]string{"pausetime": "30, 30", "sparkno": "2", "reversal.guardflag": "H"})
	run(t, &ctx, "ReversalDef", map[string]string{"reversal.attr": "SCA, NA", "pausetime": "3, 3"})
	if ctx.HitDef.Written["sparkno"] != "" || ctx.HitDef.Written["reversal.guardflag"] != "" || ctx.HitDef.Params.PauseTime != [2]int{3, 3} || ctx.HitDef.Params.UnhittableTime != [2]int{-1, 4} {
		t.Errorf("written %v, pause time %v, unhittable time %v, want nothing of the first and 3, 3 and [-1 4]", ctx.HitDef.Written, ctx.HitDef.Params.PauseTime, ctx.HitDef.Params.UnhittableTime)
	}
}

// Each parameter of keepsParts is written part by part: a part a change leaves out stays as it was.
func TestMergeHitDefParameters_EveryParameterOfKeepsParts_KeepsTheParts(t *testing.T) {
	for key := range keepsParts {
		merged := MergeHitDefParameters(map[string]string{key: "1, 2"}, map[string]string{key: "9"})
		if merged[key] != "9, 2" {
			t.Errorf("%s: %q after writing 9 over 1, 2, want 9, 2", key, merged[key])
		}
	}
}

// A ModifyHitDef and a ModifyReversalDef on a spent HitDef or ReversalDef are refused: its attrs are negative
// (modifyHitDef.Run, bytecode.go:8373; modifyReversalDef.Run, 8403).
func TestModifyHitDef_OnASpentOne_IsRefused(t *testing.T) {
	var ctx evaluator.Context
	run(t, &ctx, "HitDef", map[string]string{"attr": "S, NA", "hitonce": "1", "damage": "10"})
	ctx.HitDefContact = true
	ctx.SpendHitDef()
	run(t, &ctx, "ModifyHitDef", map[string]string{"damage": "99"})
	if ctx.HitDef.Written["damage"] != "10" {
		t.Errorf("damage %q after a change of a spent HitDef, want 10", ctx.HitDef.Written["damage"])
	}
	run(t, &ctx, "ReversalDef", map[string]string{"reversal.attr": "SCA, NA", "hitonce": "1", "damage": "10"})
	ctx.HitDefContact = true
	ctx.SpendHitDef()
	run(t, &ctx, "ModifyReversalDef", map[string]string{"damage": "99"})
	if ctx.HitDef.Written["damage"] != "10" {
		t.Errorf("damage %q after a change of a spent ReversalDef, want 10", ctx.HitDef.Written["damage"])
	}
}
