package engine

import (
	"math"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/physics"
	"github.com/openkakutou/engine/v2/statemachine"
	"github.com/openkakutou/engine/v2/zssexec"
)

// leaveState ends the turn of a fighter: what reads it from now on is not the state it is in (minus 1 after
// actionRun, 3 after update, v1.0.0, char.go:12191, 12472).
func leaveState(ctx *evaluator.Context) { ctx.InState = false }

// fighterTickOutput is tickFighter's result -- kept as a plain returned
// struct (not a shared mutable field) so the calls tickSlots makes (one per
// slot) stay independent.
type fighterTickOutput struct {
	Frame     air.Frame
	HasHitDef bool
	HitDef    cns.Controller
	// HitSide is the teamside of that HitDef.
	HitSide  match.Side
	Warnings []string
	// Frozen reports the fighter was frozen this tick (its hit pause after a
	// hit it landed, or a pause that left it no move time): only controllers
	// flagged ignorehitpause ran, Time/AnimElapsed were held, and Tick skips
	// its physics. A defender's shake freezes nothing (decision 039).
	Frozen bool
	// Start is the position the fighter's movement started from, after its
	// controllers (Ikemen GO oldPos, set at posUpdate, char.go:10086).
	Start match.Position
}

// specialStates are the negative states run every tick before the current
// one, in Ikemen GO's order (char.go actionRun): -4, which no pause or helper
// limit stops, then -3, -2 and -1.
var specialStates = [...]int{-4, -3, -2, -1}

// riseFromLyingDown is the engine's own end of a lie-down, Ikemen GO actionRun (char.go:
// 12573-12577, 12702-12704): a fighter lying in state 5110 for at least a
// tick whose down recover time ran out, alive and without
// nogetupfromliedown, enters 5120 and runs it; otherwise the time counts
// down while it lies there. Each hit sets the time (downRecoverTime).
func riseFromLyingDown(ctx *evaluator.Context, prog FighterProgram, runs *stateRuns) error {
	if ctx.StateNo != 5110 {
		return nil
	}
	if ctx.Time >= 1 && ctx.GetHit.DownRecoverTime <= 0 && !ctx.KnockedOut && !ctx.Asserted.Has("nogetupfromliedown") && prog.hasState(5120) {
		ctx.PrevStateNo = ctx.StateNo
		ctx.StateNo = 5120
		ctx.ResetCounters()
		ctx.StateChanged = true
		return runs.followChanges(fighterPrograms{prog, prog}, ctx, false)
	}
	if ctx.GetHit.DownRecoverTime > 0 {
		ctx.GetHit.DownRecoverTime--
	}
	return nil
}

// endGuard is the engine's own end of the guard end state (char.go:
// 12579-12583): once its animation is over, state 140 goes to 0 standing, 11
// crouching or 51 in the air, turning as any change of state does (TurnOnChange).
func endGuard(ctx *evaluator.Context, progs fighterPrograms, runs *stateRuns) error {
	for ctx.StateNo == 140 && ctx.Time >= animationLength(findAnimation(progs.anims(ctx), ctx.Anim)) {
		next := 0
		switch ctx.StateType {
		case 'C':
			next = 11
		case 'A':
			next = 51
		}
		statemachine.TurnOnChange(ctx)
		basicChangeState(ctx, progs.states(ctx), next)
		if err := runs.followChanges(progs, ctx, false); err != nil {
			return err
		}
	}
	return nil
}

// lowerThrownUp moves a fighter that a hit throws up from the ground by its movement.down.gethit.offset (posUpdate,
// v1.0.0, char.go:9807-9817): x goes to the right whichever way it faces, its facing being multiplied in twice
// (addX, char.go:7509; drill-lying, tick 302).
func lowerThrownUp(ctx *evaluator.Context) {
	own := float64(ctx.Consts.RawLocalScl())
	x := match.Rescale(ctx.Consts.Lookup("movement.down.gethit.offset.x").Float(), own, ctx.Scl())
	y := match.Rescale(ctx.Consts.Lookup("movement.down.gethit.offset.y").Float(), own, ctx.Scl())
	ctx.Position = match.Position{X: ctx.Position.X + x, Y: ctx.Position.Y - y}.Float32()
}

// tickFighter advances one fighter's own per-tick simulation -- input
// recognition, CNS state-machine execution, and current-frame resolution
// -- of the fighter whose runtime is given. Its match state (position, facing,
// health) is runtime.Context.FighterState, where the tick keeps it. It works on
// runtime where it stands, its Context included: the controllers change it in
// place, as a Context is several kilobytes, which a state that changes hundreds
// of times in a tick cannot copy at each run (statemachine.RunCompiledInPlace).
func tickFighter(progs fighterPrograms, runtime *FighterRuntime, in input.TickInput, tick int, screen [2]float64, camera evaluator.Camera, round int, seed int32) (fighterTickOutput, error) {
	ctx := &runtime.Context
	ctx.ScreenLeft, ctx.ScreenRight = screen[0], screen[1]
	ctx.Camera = camera
	ctx.HitPauseTime = runtime.HitPause
	ctx.Events = nil // those of its turn: a helper that acted before keeps its own aside
	// Its PalFX ages with the tick; a PalFX controller of this tick sets it afresh
	// (PalFX.step in actionFinish, char.go:12758-12760).
	if ctx.PalFX.Time != 0 {
		ctx.PalFX.Age++
	}
	ctx.InState = false   // until its current state runs
	defer leaveState(ctx) // and again when its turn is over (minus 1 after actionRun, char.go:12191)
	ctx.Round = round
	ctx.GameTime = tick
	ctx.RandSeed = seed
	ctx.YAccel = ctx.Consts.Lookup("movement.yaccel").Number
	prog := progs.own
	// The animation tables the triggers read: the fighter's own (set once
	// at its start when not precomputed) and the opponent's, which a
	// ChangeAnim2 shows, even one run later in this tick (built once when
	// not precomputed).
	if progs.own.animIndex != nil {
		ctx.Anims = progs.own.animIndex
	} else if ctx.Anims == nil {
		ctx.Anims = progs.own.animationTable()
	}
	if ctx.OwnStates == nil {
		ctx.OwnStates = programStates{progs.own}
	}
	if progs.opp.animIndex != nil {
		ctx.OpponentAnims = progs.opp.animIndex
	} else if ctx.OpponentAnims == nil {
		ctx.OpponentAnims = progs.opp.animationTable()
	}
	ctx.Sheet = progs.own.Sheet
	setStateOwnerCharacter(ctx, progs.opp)

	// The turn comes before the commands, so back and forward follow it the
	// same tick (system.go:13953-13958); stepCommands made it with them.
	if !ctx.IsHelper && !runtime.inputStepped {
		autoTurn(ctx)
	}
	facing := ctx.Facing // the facing of the start of the turn, which its states may change
	newInputState, active := runtime.Input, ctx.ActiveCommands
	if !runtime.inputStepped {
		newInputState, active = input.StepWith(runtime.Input, tick, facing, in, prog.Commands, input.Rules{ExtraBuffer: commandExtraTime(runtime.HitPause, ctx), FreezeBuffer: runtime.HitPause > 0, Legacy: !ctx.RunsIkemenStates(), AI: ctx.AILevel > 0})
	}
	newInputState.HeldTimes(evaluator.InputTimeKeys, ctx.InputTimes[:])
	runtime.inputStepped = false
	ctx.ActiveCommands = active

	// The frame active as this tick begins; a state entered this tick
	// replaces it below with its first frame (decision 033).
	frame := currentFrame(findAnimation(progs.anims(ctx), ctx.Anim), ctx.AnimElapsed)

	// A fighter in hit pause (the attacker's freeze: hitPause() is only
	// hitPauseTime, char.go:9510) runs only the controllers flagged
	// ignorehitpause, advances no Time/AnimElapsed and moves no physics; input
	// recognition above keeps running. The defender's shake is not a freeze.
	// See .vibe/decisions/018, 021 and 039.
	frozen := runtime.HitPause > 0
	animBefore, elapsedBefore := ctx.Anim, ctx.AnimElapsed

	// Ikemen GO's actionRun (char.go): states -3, -2 then -1 run every
	// tick, each as its own phase, before the current state. A ChangeState
	// stops only the state it is in; the next phase still runs and sees the
	// new StateNo. A state change made by them is entered (stateChange2)
	// before the current state -- now the new one -- runs, in this tick. The change of the basic action, made before anyone
	// acted (prepareActions), is there too.
	ctx.TurnSounds = nil
	var warnings []string
	unsupported := runtime.Unsupported[:0]
	skippedCalls := runtime.SkippedCalls[:0]
	var armedBySpecial stepEffects
	for _, number := range specialStates {
		// A helper runs one only with its keyctrl (char.go:12506-12527), and a
		// fighter in its opponent's states runs only its own -2.
		if !prog.hasState(number) || (ctx.IsHelper && !helperRunsSpecial(ctx, number)) || (ctx.InOpponentStates && number != -2 && number != -4) {
			continue
		}
		special, err := prog.stepIn(ctx, number, frozen)
		if err != nil {
			return fighterTickOutput{}, err
		}
		warnings = append(warnings, special.Warnings...)
		unsupported = appendMissing(unsupported, special.Unsupported)
		skippedCalls = appendMissing(skippedCalls, special.SkippedCalls)
		if special.HasHitDef {
			armedBySpecial = special
		}
	}
	// A ChangeState made by -3/-2/-1 -- even into the current number -- or
	// one left pending by a hit pause or by a hit is entered now, before the
	// current state runs (Ikemen GO stateChange2, char.go:12529). During a hit
	// pause the entry waits (char.go:6943-6944).
	enter := ctx.StateChanged || (ctx.StateEntryPending && !frozen)
	if enter && frozen {
		ctx.StateEntryPending = true
	}
	time := 0
	if !ctx.StateChanged {
		time = ctx.Time // 1 in the 5030 of a fighter that lost its last life out of a hit (knockOutLifeless)
	}
	ctx.StateChanged = false
	if enter && !frozen {
		ctx.StateEntryPending = false
		entered, _ := progs.states(ctx).stateHeader(ctx.StateNo)
		if _, err := enterState(ctx, entered); err != nil {
			return fighterTickOutput{}, err
		}
		ctx.Time = time
		// Ikemen GO applies the new animation in stateChange2, before
		// collision detection: this tick uses its first frame (char.go:6943,
		// 13049-13062).
		frame = currentFrame(findAnimation(progs.anims(ctx), ctx.Anim), ctx.AnimElapsed)
	}

	ctx.InState = true
	result, err := progs.states(ctx).stepIn(ctx, ctx.StateNo, frozen)
	if err != nil {
		return fighterTickOutput{}, err
	}
	runs := stateRuns{warnings: warnings, unsupported: unsupported, skippedCalls: skippedCalls}
	runs.add(&armedBySpecial, ctx)
	runs.add(&result, ctx)
	// A ChangeState made by the current state enters the new state and runs
	// it in this same tick (Ikemen GO changeStateEx, char.go:6966-6994).
	if err := runs.followChanges(progs, ctx, frozen); err != nil {
		return fighterTickOutput{}, err
	}
	warnings, unsupported, skippedCalls = runs.warnings, runs.unsupported, runs.skippedCalls
	// Guarding, then the guard entry again, after the states (char.go:
	// 12535-12551): a fighter that pressed back this tick starts guarding now.
	held := in.Directions(facing)
	ctx.Guarding = canGuardNow(ctx, held.Back || runtime.holdsPlayersBack)
	// Here the change turns a MUGEN character toward an opponent behind it:
	// minus is 0 (char.go:6966-6974).
	if startsGuard(ctx, held.Back, ctx.Asserted.Has("nohardcodedkeys")) {
		statemachine.TurnOnChange(ctx)
		basicChangeState(ctx, prog, 120)
		if err := runs.followChanges(progs, ctx, frozen); err != nil {
			return fighterTickOutput{}, err
		}
		warnings, unsupported, skippedCalls = runs.warnings, runs.unsupported, runs.skippedCalls
	}
	// State +1 (stored as -10) runs after the current state, even in a pause
	// (char.go:12551-12561); a state change it makes is entered and run too.
	if prog.hasState(zssexec.RelativeState) {
		ctx.InState = false
		after, err := prog.stepIn(ctx, zssexec.RelativeState, frozen)
		ctx.InState = true
		if err != nil {
			return fighterTickOutput{}, err
		}
		runs.add(&after, ctx)
		if err := runs.followChanges(progs, ctx, frozen); err != nil {
			return fighterTickOutput{}, err
		}
		warnings, unsupported, skippedCalls = runs.warnings, runs.unsupported, runs.skippedCalls
	}
	if !frozen {
		statemachine.GroundDust(ctx)
	}
	// A change of state waits for the end of a hit pause to be entered, and as long as it waits the
	// state runs a second time here, its ignorehitpause controllers (v1.0.0, char.go:11990-11994;
	// stateChange2, 6722-6745).
	if frozen && ctx.StateEntryPending {
		again, err := progs.states(ctx).stepIn(ctx, ctx.StateNo, frozen)
		if err != nil {
			return fighterTickOutput{}, err
		}
		runs.add(&again, ctx)
		if err := runs.followChanges(progs, ctx, frozen); err != nil {
			return fighterTickOutput{}, err
		}
		warnings, unsupported, skippedCalls = runs.warnings, runs.unsupported, runs.skippedCalls
	}
	if !frozen {
		// The body is settled between the states and what the engine itself changes: getting up, the end of
		// the guard, the movement (v1.0.0, char.go:11997-12030): a landing changes it at the next action only.
		ctx.Body.Settle(ctx.StateType)
		if err := riseFromLyingDown(ctx, prog, &runs); err != nil {
			return fighterTickOutput{}, err
		}
		if err := endGuard(ctx, progs, &runs); err != nil {
			return fighterTickOutput{}, err
		}
		warnings, unsupported, skippedCalls = runs.warnings, runs.unsupported, runs.skippedCalls
	}
	// A fighter in a guard state guards, back held or not: the guard end (140)
	// still blocks (Char.update, char.go:12895-12904).
	if inGuardState(ctx.StateNo) {
		ctx.Guarding = true
	}
	if frozen {
		warnings = warnProjectilesRefused(ctx, &runs)
	}
	if frozen {
		handOnSounds(ctx)
		// The runtime keeps every other field it had.
		// A ChangeAnim of the hit pause shows its frame at once (char.go:5043).
		changed := ctx.Anim != animBefore || ctx.AnimElapsed != elapsedBefore
		if changed || !runtime.hasShown {
			frame = currentFrame(findAnimation(progs.anims(ctx), ctx.Anim), ctx.AnimElapsed)
		} else {
			frame = runtime.shown
		}
		runtime.shown, runtime.hasShown = frame, true
		runtime.Input = newInputState
		runtime.Unsupported, runtime.SkippedCalls = unsupported, skippedCalls
		// A HitDef that a controller with ignorehitpause gives in the pause can hit at once (hitDef.Run,
		// v1.0.0; atktmp is set whatever the pause, char.go:12409-12411).
		return fighterTickOutput{Frame: frame, Frozen: true, Warnings: warnings, HasHitDef: runs.hasHitDef, HitDef: runs.hitDef, HitSide: runs.hitSide}, nil
	}
	// Ikemen GO actionRun moves the fighter after its states (posUpdate, v1.0.0,
	// char.go:12029), then lands it (char.go:12030-12036).
	start := ctx.Position
	ctx.PosMoved = [2]bool{} // what moves it from here on moves the start too
	// NoCornerPush is read as the tick's states left it: it removes the distance,
	// not the friction (v1.0.0, char.go:9774-9777).
	if ctx.Asserted.Has("nocornerpush") {
		ctx.CornerDist = 0
	}
	// A PosFreeze holds what moves it after (char.go:9807-9824; drill-lying, tick 644).
	if runtime.downHitOffset && ctx.GetHit.Bind.Time == 0 {
		lowerThrownUp(ctx)
	}
	runtime.downHitOffset = false
	moved := physics.Move(ctx.FighterState, gravityFor(ctx), ctx.CornerDist)
	// The facing a hit asked for is taken after the movement (char.go:12591-12592).
	if ctx.PendingFacing != 0 {
		moved.Facing = match.FacingRight
		if ctx.PendingFacing < 0 {
			moved.Facing = match.FacingLeft
		}
		ctx.PendingFacing = 0
	}
	if ctx.PosFreeze {
		// CSF_posfreeze keeps the position, the corner push still moving it;
		// the velocity still changes (char.go:10102-10105, then the physics
		// types).
		moved.Position = ctx.Position
		moved.Position.X = match.Float32(moved.Position.X + ctx.CornerDist)
	}
	if ctx.GetHit.Bind.Time != 0 {
		// A fighter bound by its opponent's TargetBind is not moved by its
		// velocity (nobind, char.go:10081-10084, 10108-10117); its binder
		// places it (updateBinding).
		moved.Position = ctx.Position
	}
	ctx.FighterState = moved
	applyFriction(ctx)
	fadeCornerPush(ctx)
	if err := land(ctx, prog, &runs); err != nil {
		return fighterTickOutput{}, err
	}
	warnings, unsupported, skippedCalls = runs.warnings, runs.unsupported, runs.skippedCalls
	warnings = warnProjectilesRefused(ctx, &runs)
	// Collision detection takes the frame the fighter shows once its states have
	// run: a state entered this tick shows its first frame, a ChangeAnim its
	// animation's (char.go:5043, 12608-12610); the animation steps after it
	// (char.go:13055-13061).
	frame = currentFrame(findAnimation(progs.anims(ctx), ctx.Anim), ctx.AnimElapsed)
	// Time grows once, at the end of the tick, after the new state's run
	// (char.go:12592).
	ctx.Time++
	// After every unfrozen action, a state change included, the contact
	// counter grows (char.go:12594-12596); a state entered without
	// movehitpersist has just reset it to 0.
	if ctx.MoveContactTime > 0 {
		ctx.MoveContactTime++
	}
	if ctx.MoveReversedTime > 0 {
		ctx.MoveReversedTime++
	}
	stepFall(ctx)
	if ctx.MoveType != 'A' && ctx.RunsIkemenStates() {
		ctx.Juggle = 0 // char.go:12706-12712
	}
	// The shake counts down while the fighter is hit and stops out of a hit
	// state, unless it is dizzy, which holds the shake (v1.0.0, char.go:12094-12107); the get-hit time counts down from the tick the shake ends on,
	// stopping at -1 (HitOver) (char.go:12644-12701).
	switch {
	case ctx.MoveType == 'H' && ctx.GetHit.HitShakeTime > 0:
		ctx.GetHit.HitShakeTime--
	case ctx.MoveType != 'H' && !ctx.Dizzy:
		ctx.GetHit.HitShakeTime = 0
	}
	if ctx.GetHit.Active && ctx.GetHit.HitShakeTime <= 0 && ctx.GetHit.HitTime >= 0 {
		ctx.GetHit.HitTime--
	}

	handOnSounds(ctx) // landing may have run a state
	runtime.shown, runtime.hasShown = frame, true
	runtime.Input = newInputState
	runtime.Unsupported, runtime.SkippedCalls = unsupported, skippedCalls
	runtime.animStep = true
	return fighterTickOutput{
		Frame:     frame,
		HasHitDef: runs.hasHitDef,
		HitDef:    runs.hitDef,
		HitSide:   runs.hitSide,
		Warnings:  warnings,
		Start:     start,
	}, nil
}

// helperRunsSpecial is whether a helper runs the special state number: -4 always, -3 and -2 with
// the keyctrl for it or as one of the player type, -1 with the keyctrl alone (actionRun, v1.0.0,
// char.go:11927-11955).
func helperRunsSpecial(ctx *evaluator.Context, number int) bool {
	if number == -4 {
		return true
	}
	return ctx.KeyCtrl[-1-number] || (ctx.PlayerType && number != -1)
}

// handOnSounds gives the sounds of the turn that ends to the list of the player, where a StopSnd, a SndPan or a
// ModifySnd of another fighter reaches them.
func handOnSounds(ctx *evaluator.Context) {
	player := ctx.Player()
	player.AskedSounds = append(player.AskedSounds, ctx.TurnSounds...)
	ctx.TurnSounds = nil
}

// stepFall is what a fighter's tick does to its fall: in a hit state the fall
// time counts while the fall flag is set, and the first tick out of one clears
// the flag (Ikemen GO char.go:12644-12673). canRecover reads the fall time.
// It is called once for each action the fighter takes. The first one in the
// bounce (5100) or the lie down from a trip (5070) counts a fall unless
// asserted nofallcount, and raises the fall defence by fall.defence_up unless
// asserted nofalldefenceup (char.go:12949-12957); out of a hit state the count
// and the fall and SuperPause defence multipliers are reset, and the down
// recover time is back to data.liedown.time (char.go:12671-12681).
func stepFall(ctx *evaluator.Context) {
	switch {
	case ctx.MoveType != 'H' && ctx.Dizzy:
		// A dizzy fighter keeps what its hits gave it (v1.0.0, char.go:12104).
	case ctx.MoveType != 'H':
		ctx.GetHit.Fall = false
		ctx.GetHit.FallCount = 0
		ctx.GetHit.HitID = min(ctx.GetHit.HitID, 0) // hitid >> 31, char.go:12675
		ctx.GetHit.DownRecoverTime = ctx.Consts.Lookup("data.liedown.time").Int()
		ctx.FallDefenceMul, ctx.SuperDefenceMul = 1, 1
	case ctx.GetHit.Fall:
		ctx.GetHit.FallTime++
	}
	landed := ctx.StateNo == 5070 || ctx.StateNo == 5100
	if !landed || ctx.Time != 1 {
		return
	}
	if !ctx.Asserted.Has("nofalldefenceup") {
		current := ctx.FallDefenceMul
		if current == 0 {
			current = 1
		}
		ctx.FallDefenceMul = current * fallDefenceStep(ctx)
	}
	if !ctx.Asserted.Has("nofallcount") {
		ctx.GetHit.FallCount++
	}
	// From the second fall the bounce halves the time to lie down, and a short one makes
	// the fighter invulnerable while it lies (char.go:12955-12967).
	if ctx.GetHit.FallCount > 1 && ctx.StateNo == 5100 {
		if ctx.GetHit.DownRecoverTime > 0 {
			ctx.GetHit.DownRecoverTime /= 2
		}
		if ctx.GetHit.DownRecoverTime <= 10 {
			ctx.HitBy[0] = evaluator.LieDownInvulnerability()
		}
	}
}

// fallDefenceStep is Ikemen GO's fall.defence_mul, (fall.defence_up + 100)
// / 100 in float32 (char.go:4412).
func fallDefenceStep(ctx *evaluator.Context) float64 {
	up := float32(ctx.Consts.Lookup("data.fall.defence_up").Number)
	return float64((up + 100) / 100)
}

// commandExtraTime is the ticks a command completed this tick stays
// recognized beyond its buffer time in the hit pause: 1 for the pause itself
// (hpbuf) and 1 more for a character that is neither an Ikemen GO one nor of
// Mugen 1.x (CommandList.Step's extratime and winbuf, char.go:13977-13986).
// shortcut: every command buffers in the hit pause (buffer.hitpause, default
// true) and input.pauseonhitpause is read as its default 1, none reads its own.
func commandExtraTime(hitPause int, c *evaluator.Context) int {
	if hitPause <= 0 {
		return 0
	}
	if c.IkemenChar || c.MugenVersion[0] == 1 {
		return 1
	}
	return 2
}

// applyFriction slows a fighter on the ground after it moved, Ikemen GO
// posUpdate (char.go:10121-10137): physics S multiplies the x velocity by
// the character's stand.friction and zeroes it under 1, physics C by its
// crouch.friction.
// shortcut: a HitDef's own ground friction for the fighter it hits
// (ghv.stand_friction, Ikemen GO only) is not read.
func applyFriction(ctx *evaluator.Context) {
	switch ctx.Physics {
	case 'S':
		ctx.Velocity.X = match.Float32(ctx.Velocity.X * ctx.Consts.Lookup("movement.stand.friction").Number)
		// 1 in the common space, 1 / localscl in the fighter's (char.go:10124).
		if math.Abs(ctx.Velocity.X) < match.FromCommon(1, ctx.Scl()) {
			ctx.Velocity.X = 0
		}
	case 'C':
		ctx.Velocity.X = match.Float32(ctx.Velocity.X * ctx.Consts.Lookup("movement.crouch.friction").Number)
	}
}

// gravityFor is the gravity physics.Step should apply to a fighter: its own
// movement.yaccel in physics type A, none otherwise. Ikemen GO's char.go
// posUpdate adds yaccel automatically only for ss.physics == ST_A; any other
// state gets gravity from its Gravity controller.
func gravityFor(ctx *evaluator.Context) float64 {
	if ctx.Physics != 'A' {
		return 0
	}
	return ctx.Gravity()
}
