package statemachine

import (
	"fmt"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	RegisterController("Pause", func(ctrl cns.Controller, ctx *evaluator.Context) error {
		return applyPause(ctrl, ctx, false)
	})
	RegisterController("SuperPause", func(ctrl cns.Controller, ctx *evaluator.Context) error {
		return applyPause(ctrl, ctx, true)
	})
}

// applyPause records a Pause or SuperPause (bytecode.go pause.Run and
// superPause.Run, 11160-11245): time (30 for a SuperPause), movetime (0);
// a SuperPause also darkens (darken, 1), adds poweradd, shows anim (100 of
// the common fightfx; a S prefix is the character's, -1 none) at pos and
// makes the fighter unhittable (unhittable, 1).
// p2defmul (Const super.targetdefencemul, 1.5) raises the defence of an
// opponent already being hit; a value not above 0 keeps the default.
// movetime, pausebg and endcmdbuftime of a SuperPause in a .cns are read
// loosely (see readsLoosely).
// Its sound (askPauseSound) is played too.
// shortcut: pausebg and brightness are checked for Ikemen GO's
// compile errors but their value is not evaluated or applied; upgrade when the engine models them.
func applyPause(ctrl cns.Controller, ctx *evaluator.Context, super bool) error {
	r := evaluator.PauseRequest{Set: true, Darken: super, Unhittable: super, Anim: -1}
	if super {
		r.Time, r.Anim, r.AnimCommon = 30, 100, true
		r.P2DefMul = ctx.Consts.Lookup("super.targetdefencemul").Number
		v, ok, err := evalOptional(ctrl, "p2defmul", ctx)
		if err != nil {
			return err
		}
		if ok && v > 0 {
			r.P2DefMul = v
		}
	}
	ints := []struct {
		key string
		dst *int
	}{{"time", &r.Time}, {"movetime", &r.MoveTime}, {"poweradd", &r.PowerAdd}}
	for _, p := range ints {
		v, ok, err := evalParam(ctrl, p.key, ctx)
		if err != nil {
			return err
		}
		if ok {
			*p.dst = int(v)
		}
	}
	// shortcut: an endcmdbuftime the engine cannot evaluate (Ln(0) and the like,
	// which Ikemen GO reads as a number) is left out, as when it was not read.
	if v, ok, err := evalParam(ctrl, "endcmdbuftime", ctx); err == nil && ok {
		r.EndCmdBufTime = int(v)
	}
	if super {
		checkUnusedLoose(ctrl, "pausebg", ctx)
	}
	bools := []struct {
		key string
		dst *bool
	}{{"darken", &r.Darken}, {"unhittable", &r.Unhittable}}
	for _, p := range bools {
		v, ok, err := evalOptional(ctrl, p.key, ctx)
		if err != nil {
			return err
		}
		if ok {
			*p.dst = v != 0
		}
	}
	if raw, ok := ctrl.Parameters["anim"]; ok && super {
		raw = strings.TrimSpace(raw)
		r.AnimCommon = true
		if len(raw) > 1 && (raw[0] == 'S' || raw[0] == 's') {
			r.AnimCommon, raw = false, raw[1:]
		}
		// "F 30": the prefix of the common animations may stand apart from the
		// number (getDataPrefix, compiler.go:6425-6460).
		if len(raw) > 1 && (raw[0] == 'F' || raw[0] == 'f') {
			raw = raw[1:]
		}
		v, err := evalPart(ctrl, "anim", raw, ctx)
		if err != nil {
			return err
		}
		r.Anim = v.Int()
	}
	if raw, ok := ctrl.Parameters["pos"]; ok {
		for i, part := range evaluator.SplitList(raw) {
			if i > 1 || part == "" {
				break
			}
			v, err := evalPart(ctrl, "pos", part, ctx)
			if err != nil {
				return err
			}
			r.Pos[i] = v.Float()
		}
	}
	if raw, ok := ctrl.Parameters["sound"]; ok && super {
		if err := askPauseSound(raw, ctx); err != nil {
			return err
		}
	}
	r.Time = max(r.Time, 0)
	r.MoveTime = max(r.MoveTime, 0)
	if r.MoveTime > r.Time {
		r.MoveTime = 0 // not cut to the pause's time (setPauseTime, v1.0.0, char.go:9165-9170)
	}
	// Out of 0 to the pause's time it is 0 (setPauseTime, char.go:9390-9392).
	if r.EndCmdBufTime < 0 || r.EndCmdBufTime > r.Time {
		r.EndCmdBufTime = 0
	}
	if super {
		ctx.SuperPause = r
	} else {
		ctx.Pause = r
	}
	return nil
}

// askPauseSound records the sound of a SuperPause (superPause_sound, v1.0.0, bytecode.go:10521-10529): one of the
// character with the prefix S, a common one with F or none (getDataPrefix with ffxDefault,
// compiler_functions.go:3475); none for a group below 0 (playSound, char.go:6399).
func askPauseSound(raw string, ctx *evaluator.Context) error {
	value, err := splitPlaySndValue(raw)
	if err != nil {
		return err
	}
	var numbers [2]int
	for i, part := range value.halves {
		v, err := evaluator.EvaluateMut(part, ctx)
		if err != nil {
			return fmt.Errorf("SuperPause sound %q: %w", part, err)
		}
		numbers[i] = v.Int()
	}
	if numbers[0] >= 0 && value.prefix != 'm' {
		ctx.Sounds = append(ctx.Sounds, evaluator.SoundEvent{Group: numbers[0], Sample: numbers[1], Common: value.prefix != 's', Channel: -1})
	}
	return nil
}

// looseSuperPauseParams are the SuperPause parameters Ikemen GO reads with
// paramValueLoose (compiler_functions.go:3485-3495, compiler.go:6580-6619,
// issue #4099).
var looseSuperPauseParams = map[string]bool{"movetime": true, "pausebg": true, "endcmdbuftime": true}

// readsLoosely reports whether Ikemen GO's .cns compiler tolerates a value of
// that parameter that does not compile: it ignores it with a warning and keeps
// the default. A .zss compiler pushes the error as for any parameter
// (paramValueLoose returns it when zssMode is set).
func readsLoosely(ctrlType, key string) bool {
	return strings.EqualFold(ctrlType, "SuperPause") && looseSuperPauseParams[key]
}

// evalParam is evalOptional with the loose read: in a .cns, an empty value of
// a loose parameter is ignored silently and one Ikemen GO's compiler rejects
// (evaluator.RejectedByIkemen) with the warning of paramValueLoose minus its
// state and line prefix. Any other failure, an engine gap included, stays an
// error.
func evalParam(ctrl cns.Controller, key string, ctx *evaluator.Context) (value float64, ok bool, err error) {
	if ctx.ZSS || !readsLoosely(ctrl.Type, key) {
		return evalOptional(ctrl, key, ctx)
	}
	raw := ctrl.Parameters[key]
	if strings.TrimSpace(raw) == "" {
		return 0, false, nil
	}
	value, ok, err = evalOptional(ctrl, key, ctx)
	if err == nil || !evaluator.RejectedByIkemen(raw) {
		return value, ok, err
	}
	ctx.Warnings = append(ctx.Warnings, fmt.Sprintf("%s = %s, ignored", key, strings.TrimSpace(raw)))
	return 0, false, nil
}

// checkUnusedLoose warns about, and otherwise leaves alone, a loose parameter
// whose value the engine does not apply: it is never evaluated, so it cannot
// fail the controller. A .zss reads it strictly in Ikemen GO but the engine
// has nothing to fail on.
func checkUnusedLoose(ctrl cns.Controller, key string, ctx *evaluator.Context) {
	raw, present := ctrl.Parameters[key]
	if !present || ctx.ZSS || strings.TrimSpace(raw) == "" || !evaluator.RejectedByIkemen(raw) {
		return
	}
	ctx.Warnings = append(ctx.Warnings, fmt.Sprintf("%s = %s, ignored", key, strings.TrimSpace(raw)))
}
