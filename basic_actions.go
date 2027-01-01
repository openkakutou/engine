package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/statemachine"
)

// inGuardState is Ikemen GO's inGuardState (char.go:9958-9961): the guard
// start, guarding, guard end and guard hit states.
func inGuardState(no int) bool {
	return no == 120 || no >= 130 && no <= 132 || no == 140 || no >= 150 && no <= 155
}

// canGuardNow is Ikemen GO's SCF_guard (char.go:11960-11968), set after the
// states run: idle with control (or landing, 52), or already guarding,
// holding back (or under autoguard), in a stance whose guard the states have
// not turned off.
func canGuardNow(ctx *evaluator.Context, back bool) bool {
	idle := (ctx.Ctrl || ctx.StateNo == 52) && ctx.MoveType == 'I'
	if !idle && !inGuardState(ctx.StateNo) {
		return false
	}
	if !back && !ctx.Asserted.Has("autoguard") {
		return false
	}
	switch ctx.StateType {
	case 'S':
		return !ctx.Asserted.Has("nostandguard")
	case 'C':
		return !ctx.Asserted.Has("nocrouchguard")
	case 'A':
		return !ctx.Asserted.Has("noairguard")
	}
	return false
}

// autoTurn turns a fighter toward an opponent behind it, Ikemen GO's
// autoTurn (char.go:6731-6745) as its main loop calls it (v1.0.0, char.go:
// 13261-13267): with control, or without it once the fight is over, in state 0, 11 or 20, or 52 on its first
// animation tick (any tick for an Ikemen GO character), unless the previous
// tick asserted noautoturn; standing it shows the turn animation 5,
// crouching 6.
// shortcut: the opponent's noturntarget and the stage's autoturn switch are
// not done.
func autoTurn(ctx *evaluator.Context) {
	canTurn := ctx.Ctrl || ctx.RoundState > 2
	if !canTurn || ctx.Asserted.Has("noautoturn") || ctx.TurnTarget() == nil || !ctx.MatchInfo.Stage.TurnsFighters() {
		return
	}
	switch ctx.StateNo {
	case 0, 11, 20:
	case 52:
		if !ctx.RunsIkemenStates() {
			if t, err := evaluator.EvaluateMut("animtime", ctx); err != nil || t.Int() != 0 {
				return
			}
		}
	default:
		return
	}
	statemachine.TurnToP2(ctx)
}

// hasBasicActions is whether the engine moves the fighter from its keys: a player always, a
// helper with keyctrl unless the computer plays it (v1.0.0, char.go:11740, 11973).
func hasBasicActions(ctx *evaluator.Context) bool {
	if !ctx.IsHelper {
		return true
	}
	return ctx.KeyCtrl[0] && ctx.ActiveCommands != nil && ctx.AILevel <= 0
}

// basicActions are the walk, jump and crouch a fighter with control gets
// from the engine itself, before its states -3, -2 and -1 run (Ikemen GO
// actionPrepare, char.go:12300-12345; common1 has no ChangeState into 20 or
// 40). Like a ChangeState there, the change is entered after state -1.
// asserted are the AssertSpecial flags of the previous tick: nohardcodedkeys
// turns them all off, nojump, nocrouch, nostand, nowalk and nobrake one
// each.
// upPressed is up becoming held this tick: the air jump (45) needs a press,
// not a hold (char.go:12313), at movement.airjump.height or more above the
// ground (the engine counts Y up, Ikemen GO down: its pos y <= -height) and with fewer than movement.airjump.num
// jumps made; a second tick in state 45 does not repeat it (char.go:12316).
// A fighter does not jump in RoundState 3, without postroundinput (v1.0.0, char.go:11746-11747).
// shortcut: the guard entry does not check for a lying fighter
// (char.go:12306).
func basicActions(ctx *evaluator.Context, prog FighterProgram, d input.Directions, upPressed bool, asserted evaluator.AssertFlags) {
	if asserted.Has("nohardcodedkeys") || ctx.Standby {
		return
	}
	// The guard entry comes first (char.go:12306). It does not turn the
	// fighter: changeStateEx turns only from minus 0 and below, and this runs
	// before state -1 (char.go:6732, 12300-12345).
	if startsGuard(ctx, d.Back, false) {
		basicChangeState(ctx, prog, 120)
		return
	}
	// Back walks outside guard distance, or when standing guard was off two
	// ticks ago (char.go:12332).
	backWalks := d.Back && (!ctx.InGuardDist || ctx.PrevNoStandGuard)
	jumps := !asserted.Has("nojump") && (ctx.RoundState != 3 || asserted.Has("postroundinput"))
	if ctx.HasControl() {
		switch {
		case ctx.StateType == 'S' && d.Up && jumps:
			if ctx.StateNo != 40 {
				basicChangeState(ctx, prog, 40)
			}
		case ctx.StateType == 'A' && upPressed && !asserted.Has("noairjump") && canAirJump(ctx):
			if ctx.StateNo != 45 || ctx.Time > 0 {
				ctx.AirJumpCount++
				basicChangeState(ctx, prog, 45)
			}
		case ctx.StateType == 'S' && d.Down && !asserted.Has("nocrouch"):
			if ctx.StateNo != 10 {
				if ctx.StateNo != 100 {
					ctx.Velocity.X = 0
				}
				basicChangeState(ctx, prog, 10)
			}
		case ctx.StateType == 'C' && !d.Down && !asserted.Has("nostand"):
			if ctx.StateNo != 12 {
				basicChangeState(ctx, prog, 12)
			}
		case ctx.StateType == 'S' && d.Forward != backWalks && !asserted.Has("nowalk"):
			if ctx.StateNo != 20 {
				basicChangeState(ctx, prog, 20)
			}
		}
	}
	// Braking does not need control (char.go:12338-12342).
	if ctx.StateNo == 20 && d.Back == d.Forward && !asserted.Has("nobrake") {
		basicChangeState(ctx, prog, 0)
	}
}

// canAirJump is the height and count a fighter in the air needs for an air
// jump (char.go:12314-12315).
func canAirJump(ctx *evaluator.Context) bool {
	height := ctx.Consts.Lookup("movement.airjump.height").Number
	num := ctx.Consts.Lookup("movement.airjump.num").Int()
	return ctx.Position.Y >= height && int(ctx.AirJumpCount) < num
}

// startsGuard is the rule of the two guard entries, before the states and
// after them (char.go:12306, 12548): a fighter with control that can guard,
// with an attack in reach and back held, not already in a guard state, whose
// keys are its own (no nohardcodedkeys, a helper only with keyctrl, not on standby).
func startsGuard(ctx *evaluator.Context, back, noHardcodedKeys bool) bool {
	if noHardcodedKeys || !hasBasicActions(ctx) {
		return false
	}
	return ctx.HasControl() && ctx.Guarding && back && ctx.InGuardDist && !inGuardState(ctx.StateNo)
}

// basicChangeState changes to state number as a ChangeState with no anim or
// ctrl does (statemachine applyChangeState); a character without that state
// enters it empty, with Ikemen GO's warning (char.go:6639-6647).
func basicChangeState(ctx *evaluator.Context, prog FighterProgram, number int) {
	warnIfMissing(ctx, prog, number)
	ctx.PrevStateNo = ctx.StateNo
	ctx.StateNo = number
	ctx.Time = 0
	ctx.StateChanged = true
	ctx.ResetCounters()
}
