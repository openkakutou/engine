package statemachine

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

func init() {
	registerActing(ControllerTypeModifyPlayer, applyModifyPlayer)
	registerActing(ControllerTypeGetHitVarSet, applyGetHitVarSet)
}

// TeamSideParam is the teamside parameter of a HitDef, a Projectile or a
// ModifyPlayer as Ikemen GO reads it (bytecode.go:7597-7605, 8849-8856, 14639;
// compiler_functions.go:6377-6378): 0 is the neutral side (-1), 1 and 2 the teams (0 and 1);
// another number is no side, valid false.
func TeamSideParam(raw string, ctx *evaluator.Context) (side match.Side, valid bool, err error) {
	v, err := evaluator.EvaluateMut(raw, ctx)
	if err != nil {
		return 0, false, err
	}
	n := v.Int()
	if n < 0 || n > 2 {
		return 0, false, nil
	}
	return match.Side(n - 1), true, nil
}

// applyModifyPlayer is ModifyPlayer's lifemax, powermax, dizzypointsmax and guardpointsmax (v1.0.0, bytecode.go:14603-14640), then
// its teamside (compiler_functions.go:6377-6378, bytecode.go:14639), on the fighter on: it changes team, which the
// engine reads as its Side when it works out the enemies again, a number past 2 ignored.
// shortcut: the other parameters of ModifyPlayer (displayname...) are not read: each is reported in Unsupported as
// "modifyplayer:<name>".
func applyModifyPlayer(ctrl cns.Controller, runner, on *evaluator.Context) error {
	reportUnreadParams(ctrl, runner, "redirectid", "lifemax", "powermax", "teamside", "dizzypointsmax", "guardpointsmax")
	lifeMax, ok, err := evalOptional(ctrl, "lifemax", runner)
	if err != nil {
		return err
	}
	if ok {
		on.LifeMax = max(int(lifeMax), 1)
		on.Health = min(max(on.Health, 0), on.LifeMax)
	}
	powerMax, ok, err := evalOptional(ctrl, "powermax", runner)
	if err != nil {
		return err
	}
	if ok {
		on.ModifyPowerMax(int(powerMax))
	}
	for _, p := range []struct {
		key         string
		most, count *int
	}{{"dizzypointsmax", &on.DizzyPointsMax, &on.DizzyPoints}, {"guardpointsmax", &on.GuardPointsMax, &on.GuardPoints}} {
		v, ok, err := evalOptional(ctrl, p.key, runner)
		if err != nil {
			return err
		}
		if ok {
			*p.most = max(int(v), 0)
			*p.count = min(*p.count, *p.most)
		}
	}
	raw, ok := ctrl.Parameters["teamside"]
	if !ok {
		return nil
	}
	side, valid, err := TeamSideParam(raw, runner)
	if err != nil {
		return fmt.Errorf("%s teamside %q: %w", ctrl.Type, raw, err)
	}
	if valid && on.Side != side {
		on.Side = side
		// A change of a char that is no player type clears its own lists alone (bytecode.go:14639-14648).
		if runner.SidesChanged != nil && (on == runner || !on.IsHelper || on.PlayerType) {
			runner.SidesChanged(runner)
		}
	}
	return nil
}

// getHitVarSetters are the get-hit variables GetHitVarSet sets, in the order it evaluates them (v1.0.0,
// compiler_functions.go getHitVarSet, bytecode.go:14766-14875). The velocities and the acceleration are in the space of
// the fighter that gets them: the value is times scale, that of the runner to it.
var getHitVarSetters = []struct {
	name string
	set  func(on *evaluator.Context, v evaluator.Value, scale float64)
}{
	{"chainid", func(on *evaluator.Context, v evaluator.Value, _ float64) { on.GetHit.HitID = v.Int() }},
	{"dizzypoints", func(on *evaluator.Context, v evaluator.Value, _ float64) { on.PendingDizzyPoints = v.Int() }},
	{"down.recover", func(on *evaluator.Context, v evaluator.Value, _ float64) { on.GetHit.DownRecover = v.Bool() }},
	{"down.recovertime", func(on *evaluator.Context, v evaluator.Value, _ float64) { on.GetHit.DownRecoverTime = v.Int() }},
	{"fall", func(on *evaluator.Context, v evaluator.Value, _ float64) { on.GetHit.Fall = v.Bool() }},
	{"fall.damage", func(on *evaluator.Context, v evaluator.Value, _ float64) { on.GetHit.FallDamage = v.Int() }},
	// The amplitude is a whole number, as the one of v1.0.0's get-hit variables (bytecode.go:14798-14799).
	{"fall.envshake.ampl", func(on *evaluator.Context, v evaluator.Value, scale float64) {
		on.GetHit.FallEnvShake.Ampl = float64(int32(match.ToCommon(v.Float(), scale)))
	}},
	{"fall.envshake.freq", func(on *evaluator.Context, v evaluator.Value, _ float64) { on.GetHit.FallEnvShake.Freq = v.Float() }},
	{"fall.envshake.phase", func(on *evaluator.Context, v evaluator.Value, _ float64) {
		on.GetHit.FallEnvShake.Phase, on.GetHit.FallEnvShake.PhaseWritten = v.Float(), true
	}},
	{"fall.envshake.time", func(on *evaluator.Context, v evaluator.Value, _ float64) { on.GetHit.FallEnvShake.Time = v.Int() }},
	{"fall.recover", func(on *evaluator.Context, v evaluator.Value, _ float64) { on.GetHit.FallRecover = v.Bool() }},
	{"fall.recovertime", func(on *evaluator.Context, v evaluator.Value, _ float64) { on.GetHit.FallRecoverTime = v.Int() }},
	{"fall.xvel", func(on *evaluator.Context, v evaluator.Value, scale float64) {
		on.GetHit.FallXvel, on.GetHit.HasFallXvel = match.ToCommon(v.Float(), scale), true
	}},
	{"fall.yvel", func(on *evaluator.Context, v evaluator.Value, scale float64) {
		on.GetHit.FallYvel = match.ToCommon(v.Float(), scale)
	}},
	{"guardpoints", func(on *evaluator.Context, v evaluator.Value, _ float64) { on.PendingGuardPoints = v.Int() }},
	// ghv.teamside is the value less 1, whatever it is.
	{"teamside", func(on *evaluator.Context, v evaluator.Value, _ float64) { on.GetHit.TeamSide = v.Int() + 1 }},
	{"xvel", func(on *evaluator.Context, v evaluator.Value, scale float64) {
		on.GetHit.Xvel = match.ToCommon(v.Float(), scale)
	}},
	{"yaccel", func(on *evaluator.Context, v evaluator.Value, scale float64) {
		on.GetHit.Yaccel = match.ToCommon(v.Float(), scale)
	}},
	{"yvel", func(on *evaluator.Context, v evaluator.Value, scale float64) {
		on.GetHit.Yvel = match.ToCommon(v.Float(), scale)
	}},
}

// applyGetHitVarSet is GetHitVarSet with the variables of getHitVarSetters, on the fighter on.
// shortcut: the others are not read: each is reported in Unsupported as "gethitvarset:<name>".
func applyGetHitVarSet(ctrl cns.Controller, runner, on *evaluator.Context) error {
	names := []string{"redirectid"}
	for _, s := range getHitVarSetters {
		names = append(names, s.name)
	}
	reportUnreadParams(ctrl, runner, names...)
	scale := spaceScale(runner, on)
	for _, s := range getHitVarSetters {
		raw, ok := ctrl.Parameters[s.name]
		if !ok {
			continue
		}
		v, err := evaluator.EvaluateMut(raw, runner)
		if err != nil {
			return fmt.Errorf("%s %s %q: %w", ctrl.Type, s.name, raw, err)
		}
		s.set(on, v, scale)
	}
	return nil
}

// reportUnreadParams reports in ctx.Unsupported, as "<type>:<name>", each
// parameter of ctrl the handler does not read (read lists the ones it does),
// so that a partly supported controller is not silently ignored. persistent
// and ignorehitpause belong to the state machine, not the controller.
func reportUnreadParams(ctrl cns.Controller, ctx *evaluator.Context, read ...string) {
	for name := range ctrl.Parameters {
		lower := strings.ToLower(name)
		if lower == "persistent" || lower == "ignorehitpause" || slices.Contains(read, lower) {
			continue
		}
		reportUnsupported(ctx, lowerType(ctrl.Type)+":"+lower)
	}
}
