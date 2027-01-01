package statemachine

import (
	"fmt"
	"math"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	registerActing("Pause", func(ctrl cns.Controller, runner, on *evaluator.Context) error {
		return applyPause(ctrl, runner, on, false)
	})
	registerActing("SuperPause", func(ctrl cns.Controller, runner, on *evaluator.Context) error {
		return applyPause(ctrl, runner, on, true)
	})
}

// askBrightness is how bright the screen stays during the SuperPause r: brightness goes before darken, which the compiler
// reads first (superPause, v1.0.0, compiler_functions.go:3475-3482, bytecode.go:10493-10502).
func askBrightness(ctrl cns.Controller, ctx *evaluator.Context, r *evaluator.PauseRequest) error {
	r.Brightness = 1
	if r.Darken {
		r.Brightness = 0.5
	}
	v, ok, err := evalOptional(ctrl, "brightness", ctx)
	if err != nil {
		return err
	}
	if ok {
		r.Brightness = min(max(math.Trunc(v)/256, 0), 1)
		r.Darken = r.Brightness < 1
	}
	return nil
}

// applyPause records a Pause or SuperPause (bytecode.go pause.Run and
// superPause.Run, 10420-10560): time (30 for a SuperPause), movetime (0);
// a SuperPause also darkens (darken, 1), adds poweradd, shows anim (100 of
// the common fightfx; a S prefix is the character's, -1 none) at pos and
// makes the fighter unhittable (unhittable, 1).
// p2defmul (Const super.targetdefencemul, 1.5) raises the defence of an
// opponent already being hit; a value not above 0 keeps the default.
// movetime, pausebg and endcmdbuftime of a SuperPause in a .cns are read
// loosely (see readsLoosely).
// Its sound (askPauseSound) is played too.
// The request is the one of the fighter on, whose move time, defence and side it is; it is taken as it stands when the
// tick ends, so that of another fighter given to the one that asks for its own is that of the last to run
// (bytecode.go:10420-10560, char.go:9155-9215). The effect of a SuperPause is an explod of the runner.
// shortcut: pausebg is checked for Ikemen GO's
// compile errors but its value is not applied; upgrade when the engine models it.
func applyPause(ctrl cns.Controller, runner, on *evaluator.Context, super bool) error {
	// The power is given as the controller runs, not kept in the request.
	var powerAdd int
	r := evaluator.PauseRequest{Set: true, Darken: super, Unhittable: super, Anim: -1}
	if super {
		if err := readSuperPauseDefence(ctrl, runner, on, &r); err != nil {
			return err
		}
	}
	if err := readPauseTimes(ctrl, runner, &r, &powerAdd); err != nil {
		return err
	}
	if super {
		checkUnusedLoose(ctrl, "pausebg", runner)
	}
	if err := readPauseFlags(ctrl, runner, &r); err != nil {
		return err
	}
	if super {
		if err := askBrightness(ctrl, runner, &r); err != nil {
			return err
		}
	}
	if raw, ok := ctrl.Parameters["anim"]; ok && super {
		if err := readSuperPauseAnim(ctrl, runner, raw, &r); err != nil {
			return err
		}
	}
	if err := readPausePos(ctrl, runner, &r); err != nil {
		return err
	}
	if raw, ok := ctrl.Parameters["sound"]; ok && super {
		if err := askPauseSound(raw, runner, on); err != nil {
			return err
		}
	}
	dropTimesPastPause(&r)
	if super {
		// The power is given as the controller runs (bytecode.go:10518-10519).
		owner := on.Player()
		owner.Power = owner.ClampPower(owner.Power + powerAdd)
		r.By = runner.Ref()
		on.SuperPause = r
	} else {
		on.Pause = r
	}
	return nil
}

// readSuperPauseDefence gives r the time, the animation and the defence multiplier a SuperPause starts from.
func readSuperPauseDefence(ctrl cns.Controller, runner, on *evaluator.Context, r *evaluator.PauseRequest) error {
	r.Time, r.Anim, r.AnimCommon = 30, 100, true
	r.P2DefMul = on.Consts.Lookup("super.targetdefencemul").Number
	v, ok, err := evalOptional(ctrl, "p2defmul", runner)
	if err != nil {
		return err
	}
	if ok && v > 0 {
		r.P2DefMul = v
	}
	return nil
}

// readPauseTimes reads the times of the pause and the power a SuperPause adds.
func readPauseTimes(ctrl cns.Controller, runner *evaluator.Context, r *evaluator.PauseRequest, powerAdd *int) error {
	ints := []struct {
		key string
		dst *int
	}{{"time", &r.Time}, {"movetime", &r.MoveTime}, {"poweradd", powerAdd}}
	for _, p := range ints {
		v, ok, err := evalParam(ctrl, p.key, runner)
		if err != nil {
			return err
		}
		if ok {
			*p.dst = int(v)
		}
	}
	// shortcut: an endcmdbuftime the engine cannot evaluate (Ln(0) and the like,
	// which Ikemen GO reads as a number) is left out, as when it was not read.
	if v, ok, err := evalParam(ctrl, "endcmdbuftime", runner); err == nil && ok {
		r.EndCmdBufTime = int(v)
	}
	return nil
}

// readPauseFlags reads whether the pause darkens the screen and makes the fighter unhittable.
func readPauseFlags(ctrl cns.Controller, runner *evaluator.Context, r *evaluator.PauseRequest) error {
	bools := []struct {
		key string
		dst *bool
	}{{"darken", &r.Darken}, {"unhittable", &r.Unhittable}}
	for _, p := range bools {
		v, ok, err := evalOptional(ctrl, p.key, runner)
		if err != nil {
			return err
		}
		if ok {
			*p.dst = v != 0
		}
	}
	return nil
}

// readSuperPauseAnim reads the animation of a SuperPause from raw, the value of its anim parameter.
func readSuperPauseAnim(ctrl cns.Controller, runner *evaluator.Context, raw string, r *evaluator.PauseRequest) error {
	// "F 30": the prefix of the common animations may stand apart from the
	// number (getDataPrefix, v1.0.0, compiler.go:6071-6115).
	prefix, number := splitAnimPrefix(raw)
	r.AnimCommon = !strings.EqualFold(prefix, "s")
	v, err := evalPart(ctrl, "anim", number, runner)
	if err != nil {
		return err
	}
	r.Anim = v.Int()
	return nil
}

// readPausePos reads where the animation of the pause is shown.
func readPausePos(ctrl cns.Controller, runner *evaluator.Context, r *evaluator.PauseRequest) error {
	raw, ok := ctrl.Parameters["pos"]
	if !ok {
		return nil
	}
	for i, part := range evaluator.SplitList(raw) {
		if i > 1 || part == "" {
			break
		}
		v, err := evalPart(ctrl, "pos", part, runner)
		if err != nil {
			return err
		}
		r.Pos[i] = v.Float()
	}
	return nil
}

// dropTimesPastPause sets to 0 the move time and the command buffer time that fall outside the time of the pause.
func dropTimesPastPause(r *evaluator.PauseRequest) {
	r.Time = max(r.Time, 0)
	r.MoveTime = max(r.MoveTime, 0)
	if r.MoveTime > r.Time {
		r.MoveTime = 0 // not cut to the pause's time (setPauseTime, v1.0.0, char.go:9165-9170)
	}
	// Out of 0 to the pause's time it is 0 (setPauseTime, char.go:9390-9392).
	if r.EndCmdBufTime < 0 || r.EndCmdBufTime > r.Time {
		r.EndCmdBufTime = 0
	}
}

// askPauseSound records the sound of a SuperPause of the fighter on (superPause_sound, v1.0.0, bytecode.go:10521-10529): one of the
// character with the prefix S, a common one with F or none (getDataPrefix with ffxDefault,
// compiler_functions.go:3475); none for a group below 0 (playSound, char.go:6399).
func askPauseSound(raw string, runner, on *evaluator.Context) error {
	value, err := splitPlaySndValue(raw)
	if err != nil {
		return err
	}
	var numbers [2]int
	for i, part := range value.halves {
		v, err := evaluator.EvaluateMut(part, runner)
		if err != nil {
			return fmt.Errorf("SuperPause sound %q: %w", part, err)
		}
		numbers[i] = v.Int()
	}
	if numbers[0] >= 0 && value.prefix != 'm' {
		common := value.prefix != 's'
		mix := DefaultMix()
		mix.AbsPan = true // from the middle of the screen: v1.0.0 gives it no place
		askSound(runner, on, evaluator.SoundEvent{Group: numbers[0], Sample: numbers[1], Common: common, Channel: -1, From: on.HelperSerial, Mix: mix})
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
