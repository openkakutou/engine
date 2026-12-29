package statemachine

import (
	"slices"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// Ikemen GO reads SuperPause's movetime, pausebg and endcmdbuftime with
// paramValueLoose (compiler_functions.go:3485-3495, compiler.go:6580-6619):
// a .cns value that does not compile is ignored with the console warning
// "<name> = <text>, ignored" and the parameter keeps its default.
func TestApplyController_SuperPauseLooseParameter_KeepsDefaultAndWarns(t *testing.T) {
	// "abc" and "unknowntrigger(1)" are unknown triggers, "1 +" does not parse.
	for _, param := range []string{"movetime", "pausebg", "endcmdbuftime"} {
		for _, bad := range []string{"abc", "unknowntrigger(1)", "1 +"} {
			ctx := apply(t, controller("SuperPause", "time", "20", param, bad), fighterCtx(match.FacingRight, match.Position{}, match.Velocity{}))
			if ctx.SuperPause.Time != 20 || ctx.SuperPause.MoveTime != 0 {
				t.Errorf("SuperPause %s = %q: time %d movetime %d, want 20 and the default 0", param, bad, ctx.SuperPause.Time, ctx.SuperPause.MoveTime)
			}
			want := []string{param + " = " + bad + ", ignored"}
			if !slices.Equal(ctx.Warnings, want) {
				t.Errorf("SuperPause %s = %q: warnings %q, want %q", param, bad, ctx.Warnings, want)
			}
		}
	}
}

func TestApplyController_SuperPauseValidLooseParameter_DoesNotWarn(t *testing.T) {
	ctx := apply(t, controller("SuperPause", "time", "20", "movetime", "5", "pausebg", "1", "endcmdbuftime", "2"), fighterCtx(match.FacingRight, match.Position{}, match.Velocity{}))
	if ctx.SuperPause.MoveTime != 5 || len(ctx.Warnings) != 0 {
		t.Errorf("movetime %d warnings %q, want 5 and none", ctx.SuperPause.MoveTime, ctx.Warnings)
	}
}

// A .zss controller pushes the error like any parameter (paramValueLoose
// returns it when zssMode is set), and Pause's movetime is not loose.
func TestApplyController_LooseParameterOutsideCnsSuperPause_StillFails(t *testing.T) {
	zss := fighterCtx(match.FacingRight, match.Position{}, match.Velocity{})
	zss.ZSS = true
	if err := applyErr(t, controller("SuperPause", "movetime", "abc"), zss); err == nil {
		t.Error("zss SuperPause movetime = abc: no error, want one")
	}
	cns := fighterCtx(match.FacingRight, match.Position{}, match.Velocity{})
	if err := applyErr(t, controller("Pause", "time", "10", "movetime", "abc"), cns); err == nil {
		t.Error("Pause movetime = abc: no error, want one")
	}
	if err := applyErr(t, controller("SuperPause", "darken", "abc"), cns); err == nil {
		t.Error("SuperPause darken = abc: no error, want one")
	}
}

func TestUnknownTriggers_SuperPauseLooseParameters_AreNotReported(t *testing.T) {
	for _, param := range []string{"movetime", "pausebg", "endcmdbuftime"} {
		unknown, unparsable := UnknownTriggers(controller("SuperPause", param, "abc + unknowntrigger(1) +"))
		if len(unknown) != 0 || unparsable {
			t.Errorf("SuperPause %s: unknown %q unparsable %v, want neither", param, unknown, unparsable)
		}
	}
	unknown, _ := UnknownTriggers(controller("SuperPause", "darken", "abc"))
	if !slices.Equal(unknown, []string{"abc"}) {
		t.Errorf("SuperPause darken = abc: unknown %q, want [abc] (not a loose parameter)", unknown)
	}
	unknown, _ = UnknownTriggers(controller("Pause", "movetime", "abc"))
	if !slices.Equal(unknown, []string{"abc"}) {
		t.Errorf("Pause movetime = abc: unknown %q, want [abc]", unknown)
	}
}

// Ikemen GO's compiler rejects StateType used without its comparison
// (checkEquality, compiler.go:951-967): loose for the three parameters.
func TestApplyController_SuperPauseLooseParameterBareStateType_KeepsDefaultAndWarns(t *testing.T) {
	for _, param := range []string{"movetime", "pausebg", "endcmdbuftime"} {
		ctx := apply(t, controller("SuperPause", "time", "20", param, "StateType"), fighterCtx(match.FacingRight, match.Position{}, match.Velocity{}))
		want := []string{param + " = StateType, ignored"}
		if ctx.SuperPause.Time != 20 || ctx.SuperPause.MoveTime != 0 || !slices.Equal(ctx.Warnings, want) {
			t.Errorf("SuperPause %s = StateType: time %d movetime %d warnings %q, want 20, 0 and %q", param, ctx.SuperPause.Time, ctx.SuperPause.MoveTime, ctx.Warnings, want)
		}
	}
}

// Ikemen GO compiles the stateowner redirection (compiler.go:221, 1597) but
// this engine does not parse it yet: that gap is no loose value, it stays an
// error and UnknownTriggers keeps reporting it.
func TestApplyController_SuperPauseMovetimeWithEngineGap_StillFailsAndIsReported(t *testing.T) {
	c := controller("SuperPause", "movetime", "stateowner, var(1)")
	if err := applyErr(t, c, fighterCtx(match.FacingRight, match.Position{}, match.Velocity{})); err == nil {
		t.Error("SuperPause movetime = stateowner, var(1): no error, want the engine's gap")
	}
	if _, unparsable := UnknownTriggers(c); !unparsable {
		t.Error("UnknownTriggers does not report SuperPause movetime = stateowner, var(1)")
	}
}

// The values of pausebg and endcmdbuftime are not used, so a value that
// compiles never fails the controller, even one that errors when evaluated
// (ln(0) is out of range).
func TestApplyController_SuperPauseUnusedLooseParameterFailingAtRunTime_DoesNotFail(t *testing.T) {
	for _, param := range []string{"pausebg", "endcmdbuftime"} {
		ctx := apply(t, controller("SuperPause", "time", "20", param, "ln(0)"), fighterCtx(match.FacingRight, match.Position{}, match.Velocity{}))
		if ctx.SuperPause.Time != 20 || len(ctx.Warnings) != 0 {
			t.Errorf("SuperPause %s = ln(0): time %d warnings %q, want 20 and none", param, ctx.SuperPause.Time, ctx.Warnings)
		}
	}
}

// Ikemen GO ignores an empty value silently (paramValue, compiler.go:6566).
func TestApplyController_SuperPauseEmptyLooseParameter_IsIgnoredWithoutWarning(t *testing.T) {
	for _, param := range []string{"movetime", "pausebg", "endcmdbuftime"} {
		ctx := apply(t, controller("SuperPause", "time", "20", param, " "), fighterCtx(match.FacingRight, match.Position{}, match.Velocity{}))
		if ctx.SuperPause.MoveTime != 0 || len(ctx.Warnings) != 0 {
			t.Errorf("SuperPause %s empty: movetime %d warnings %q, want 0 and none", param, ctx.SuperPause.MoveTime, ctx.Warnings)
		}
	}
}

// A SuperPause asks for its sound: one of the character with S, of the common file without a letter (v1.0.0,
// bytecode.go:10521-10529; the match homer-moves-2, tick 988).
func TestApplyController_ASuperPauseAsksForItsSound(t *testing.T) {
	for raw, want := range map[string][]evaluator.SoundEvent{
		"s3, 16":  {{Group: 3, Sample: 16, Channel: -1}},
		"20, 0":   {{Group: 20, Common: true, Channel: -1}},
		"F5, 1+1": {{Group: 5, Sample: 2, Common: true, Channel: -1}},
		"-1, 0":   nil,
	} {
		var ctx evaluator.Context
		if _, err := ApplyController(controller("SuperPause", "sound", raw), &ctx, func(int) bool { return true }); err != nil {
			t.Fatal(err)
		}
		if !soundEventsEqual(ctx.Sounds, want) {
			t.Errorf("sound = %s: asked for %+v, want %+v", raw, ctx.Sounds, want)
		}
		for _, sound := range ctx.Sounds {
			if !sound.Mix.AbsPan || sound.Mix.Pan != 0 {
				t.Errorf("sound = %s: panned %+v, want the middle of the screen", raw, sound.Mix)
			}
		}
	}
}
