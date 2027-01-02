package engine

import (
	"fmt"
	"math"

	"github.com/openkakutou/character/air"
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
// struct (not a shared mutable field) so that the result of one turn is its own.
type fighterTickOutput struct {
	Frame    air.Frame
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
// 12021-12023; its countdown, 12702-12704, is not placed in v1.0.0): a fighter lying in state 5110 for at least a
// tick whose down recover time ran out, alive and without
// nogetupfromliedown, enters 5120 and runs it; otherwise the time counts
// down while it lies there. Each hit sets the time (downRecoverTime).
// It enters the 5120 of the character whose states the fighter is in (changeState, char.go:6758-6760); one that
// character lacks is entered empty, warned.
func riseFromLyingDown(ctx *evaluator.Context, progs fighterPrograms, runs *stateRuns) error {
	if ctx.StateNo != 5110 {
		return nil
	}
	if ctx.Time >= 1 && ctx.GetHit.DownRecoverTime <= 0 && !ctx.KnockedOut && !ctx.Asserted.Has("nogetupfromliedown") {
		warnIfMissing(ctx, progs.states(ctx), 5120)
		ctx.PrevStateNo = ctx.StateNo
		ctx.StateNo = 5120
		ctx.ResetCounters()
		ctx.StateChanged = true
		return runs.followChanges(progs, ctx, false)
	}
	if ctx.GetHit.DownRecoverTime > 0 {
		ctx.GetHit.DownRecoverTime--
	}
	return nil
}

// endGuard is the engine's own end of the guard end state (char.go:
// 12024-12028): once its animation is over, state 140 goes to 0 standing, 11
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

// fighterTurn is what the parts of tickFighter share while one fighter takes its turn: they read and change it in
// the order tickFighter runs them.
type fighterTurn struct {
	progs   fighterPrograms
	prog    FighterProgram
	runtime *FighterRuntime
	ctx     *evaluator.Context
	in      input.TickInput
	// frozen is a fighter in hit pause (the attacker's freeze: hitPause() is only
	// hitPauseTime, char.go:9510): it runs only the controllers flagged
	// ignorehitpause, advances no Time/AnimElapsed and moves no physics; input
	// recognition keeps running. The defender's shake is not a freeze.
	// See .vibe/decisions/018, 021 and 039.
	frozen bool
	// facing is the facing of the start of the turn, which its states may change.
	facing match.Facing
	// frame is the frame the fighter shows, which each step that changes its animation replaces.
	frame                     air.Frame
	newInputState             input.State
	animBefore, elapsedBefore int
	// runs collects the warnings, the unsupported controllers and the skipped calls the states of the turn produce.
	runs stateRuns
	// start is the position the movement started from.
	start match.Position
}

// tickFighter advances one fighter's own per-tick simulation -- input
// recognition, CNS state-machine execution, and current-frame resolution
// -- of the fighter whose runtime is given. Its match state (position, facing,
// health) is runtime.Context.FighterState, where the tick keeps it. It works on
// runtime where it stands, its Context included: the controllers change it in
// place, as a Context is several kilobytes, which a state that changes hundreds
// of times in a tick cannot copy at each run (statemachine.RunCompiledInPlace).
func tickFighter(progs fighterPrograms, runtime *FighterRuntime, in input.TickInput, tick int, screen [2]float64, camera evaluator.Camera, round int, seed int32) (fighterTickOutput, error) {
	t := &turnNow
	*t = fighterTurn{progs: progs, prog: progs.own, runtime: runtime, ctx: &runtime.Context, in: in}
	defer func() { *t = fighterTurn{} }()
	ctx := t.ctx
	t.startTurn(screen, camera)
	defer leaveState(ctx) // and again when its turn is over (minus 1 after actionRun, char.go:12191)
	t.readTables(round, tick, seed)
	t.readInput(tick)
	t.readFrame()
	if err := t.runSpecialStates(); err != nil {
		return fighterTickOutput{}, err
	}
	if err := t.enterPendingState(); err != nil {
		return fighterTickOutput{}, err
	}
	if err := t.runCurrentState(); err != nil {
		return fighterTickOutput{}, err
	}
	if err := t.startGuarding(); err != nil {
		return fighterTickOutput{}, err
	}
	if err := t.runRelativeState(); err != nil {
		return fighterTickOutput{}, err
	}
	if !t.frozen {
		statemachine.GroundDust(ctx)
	}
	if err := t.settleBody(); err != nil {
		return fighterTickOutput{}, err
	}
	// A fighter in a guard state guards, back held or not: the guard end (140)
	// still blocks (Char.update, char.go:12895-12904).
	if inGuardState(ctx.StateNo) {
		ctx.Guarding = true
	}
	if t.frozen {
		return t.endFrozenTurn(), nil
	}
	if err := t.move(); err != nil {
		return fighterTickOutput{}, err
	}
	t.endTurn()
	return t.output(), nil
}

// startTurn gives the fighter what its turn starts from: the screen, the camera, its hit pause and its PalFX age.
func (t *fighterTurn) startTurn(screen [2]float64, camera evaluator.Camera) {
	ctx, runtime := t.ctx, t.runtime
	ctx.ScreenLeft, ctx.ScreenRight = screen[0], screen[1]
	ctx.Camera = camera
	ctx.HitPauseTime = runtime.HitPause
	ctx.Events = nil // those of its turn: a helper that acted before keeps its own aside
	// Its PalFX ages with the tick; a PalFX controller of this tick sets it afresh
	// (PalFX.step in actionFinish, char.go:12758-12760).
	if ctx.PalFX.Time != 0 {
		ctx.PalFX.Age++
	}
	ctx.InState = false // until its current state runs
}

// readTables gives the fighter the round, the clock, the seed and the tables its triggers read.
func (t *fighterTurn) readTables(round, tick int, seed int32) {
	ctx, progs := t.ctx, t.progs
	ctx.Round = round
	ctx.GameTime = tick
	ctx.RandSeed = seed
	ctx.YAccel = ctx.Consts.Lookup("movement.yaccel").Number
	// The animation table the triggers read: the fighter's own (set at its start when not precomputed).
	if progs.own.animIndex != nil {
		ctx.Anims = progs.own.animIndex
	}
	ctx.Sheet = progs.own.Sheet
	if ctx.InOpponentStates {
		setStateOwnerCharacter(ctx, progs.of(ctx.StateOwner))
	}
}

// readInput turns the fighter toward its opponent and recognizes its commands, unless the tick did.
func (t *fighterTurn) readInput(tick int) {
	ctx, runtime := t.ctx, t.runtime
	// The turn comes before the commands, so back and forward follow it the
	// same tick (system.go:13953-13958); stepCommands made it with them.
	if !ctx.IsHelper && !runtime.inputStepped {
		autoTurn(ctx)
	}
	t.facing = ctx.Facing // the facing of the start of the turn, which its states may change
	newInputState, active := runtime.Input, ctx.ActiveCommands
	if !runtime.inputStepped {
		newInputState, active = input.StepWith(runtime.Input, tick, t.facing, t.in, t.prog.steppedCommands(), ownCommandRules(runtime))
	}
	newInputState.HeldTimes(evaluator.InputTimeKeys, ctx.InputTimes[:])
	runtime.inputStepped = false
	ctx.ActiveCommands = active
	t.newInputState = newInputState
}

// readFrame takes the frame shown as the turn begins, and whether the fighter is frozen.
func (t *fighterTurn) readFrame() {
	ctx := t.ctx
	// The frame active as this tick begins; a state entered this tick
	// replaces it below with its first frame (decision 033).
	t.frame = currentFrame(findAnimation(t.progs.anims(ctx), ctx.Anim), ctx.AnimElapsed)
	t.frozen = t.runtime.HitPause > 0
	t.animBefore, t.elapsedBefore = ctx.Anim, ctx.AnimElapsed
}

// runSpecialStates runs the special states before the current one.
func (t *fighterTurn) runSpecialStates() error {
	ctx := t.ctx
	// Ikemen GO's actionRun (char.go): states -3, -2 then -1 run every
	// tick, each as its own phase, before the current state. A ChangeState
	// stops only the state it is in; the next phase still runs and sees the
	// new StateNo. A state change made by them is entered (stateChange2)
	// before the current state -- now the new one -- runs, in this tick. The change of the basic action, made before anyone
	// acted (prepareActions), is there too.
	ctx.TurnSounds = nil
	t.runs = stateRuns{unsupported: t.runtime.Unsupported[:0], skippedCalls: t.runtime.SkippedCalls[:0]}
	for _, number := range specialStates {
		if err := t.runSpecialState(number); err != nil {
			return err
		}
	}
	return nil
}

// runSpecialState runs the special state number when the fighter runs it, and collects what it reports.
func (t *fighterTurn) runSpecialState(number int) error {
	ctx, prog := t.ctx, t.prog
	// A helper runs one only with its keyctrl (char.go:11934-11950), and a
	// fighter in its opponent's states runs only its own -2.
	if !prog.hasState(number) || (ctx.IsHelper && !helperRunsSpecial(ctx, number)) || (ctx.InOpponentStates && number != -2 && number != -4) {
		return nil
	}
	special, err := prog.stepIn(ctx, number, t.frozen)
	if err != nil {
		return err
	}
	t.runs.warnings = append(t.runs.warnings, special.Warnings...)
	t.runs.unsupported = appendMissing(t.runs.unsupported, special.Unsupported)
	t.runs.skippedCalls = appendMissing(t.runs.skippedCalls, special.SkippedCalls)
	return nil
}

// enterPendingState enters the state the special states changed to, or one left pending.
func (t *fighterTurn) enterPendingState() error {
	ctx, frozen := t.ctx, t.frozen
	// A ChangeState made by -3/-2/-1 -- even into the current number -- or
	// one left pending by a hit pause or by a hit is entered now, before the
	// current state runs (Ikemen GO stateChange2, char.go:11954). During a hit
	// pause the entry waits (stateChange2, char.go:6704-6706).
	if !ctx.StateChanged && !(ctx.StateEntryPending && !frozen) {
		return nil
	}
	time := 0
	if !ctx.StateChanged {
		time = ctx.Time // 1 in the 5030 of a fighter that lost its last life out of a hit (knockOutLifeless), and the one a change left waiting was given
	}
	if err := enterChanged(t.progs, ctx, frozen); err != nil || frozen {
		return err
	}
	ctx.Time = time
	// Ikemen GO applies the new animation in stateChange2, before collision detection: this tick uses its first frame
	// (stateChange2, char.go:6704-6725).
	t.frame = currentFrame(findAnimation(t.progs.anims(ctx), ctx.Anim), ctx.AnimElapsed)
	return nil
}

// runCurrentState runs the current state, the outermost run of the turn.
func (t *fighterTurn) runCurrentState() error {
	ctx := t.ctx
	ctx.InState = true
	return t.runOutermost()
}

// runOutermost runs the state the fighter is in as the outermost run (minus 0, nest 0: see the note in state_runs.go): a
// change of state it makes with continue runs the new state at once, between its controllers (followChanges); one that
// ends it enters the new state after it.
func (t *fighterTurn) runOutermost() error {
	ctx := t.ctx
	result, err := t.progs.states(ctx).stepInFollowing(ctx, ctx.StateNo, t.frozen, followTurn)
	if err != nil {
		return err
	}
	t.runs.add(&result)
	if !result.Stopped {
		return nil
	}
	return t.runs.followChanges(t.progs, ctx, t.frozen)
}

// turnNow is the turn that is taken: one fighter at a time acts, and what an outermost run calls back is a function with no
// captured variable, so that no tick allocates one (the simulation is single-threaded, like tickWork).
var turnNow fighterTurn

// followTurn is what an outermost run does at a change with continue (statemachine.AtOnce): the state the change names
// is entered and run, and the changes that run makes after it (followChanges).
func followTurn() error {
	t := &turnNow
	return t.runs.followChanges(t.progs, t.ctx, t.frozen)
}

// startGuarding sets whether the fighter guards, and enters the guard of one that pressed back.
func (t *fighterTurn) startGuarding() error {
	ctx := t.ctx
	// Guarding, then the guard entry again, after the states (char.go:
	// 11960-11980): a fighter that pressed back this tick starts guarding now.
	held := t.in.Directions(t.facing)
	ctx.Guarding = canGuardNow(ctx, held.Back || t.runtime.holdsPlayersBack)
	// Here the change turns a MUGEN character toward an opponent behind it:
	// minus is 0 (changeStateEx, char.go:6731-6735).
	if startsGuard(ctx, held.Back, ctx.Asserted.Has("nohardcodedkeys")) {
		statemachine.TurnOnChange(ctx)
		basicChangeState(ctx, t.progs.states(ctx), 120)
		return t.runs.followChanges(t.progs, ctx, t.frozen)
	}
	return nil
}

// runRelativeState runs the state +1 of the character, then enters what is left waiting.
func (t *fighterTurn) runRelativeState() error {
	ctx := t.ctx
	// State +1 (stored as -10) runs after the current state, even in a pause (char.go:11986-11991), as a negative state:
	// a change it makes only changes the number.
	if t.prog.hasState(zssexec.RelativeState) {
		ctx.InState = false
		after, err := t.prog.stepIn(ctx, zssexec.RelativeState, t.frozen)
		ctx.InState = true
		if err != nil {
			return err
		}
		t.runs.add(&after)
	}
	return t.enterLeftPending()
}

// enterLeftPending enters the state a change left waiting and runs it as the outermost run, as v1.0.0 does after the state
// +1 (char.go:11991-11996); in a hit pause the state is not entered, and as long as its change waits the state runs a
// second time here, its ignorehitpause controllers (stateChange2, 6704-6725).
func (t *fighterTurn) enterLeftPending() error {
	ctx := t.ctx
	if !ctx.StateChanged && !(t.frozen && ctx.StateEntryPending) {
		return nil
	}
	if ctx.StateChanged {
		if err := enterChanged(t.progs, ctx, t.frozen); err != nil {
			return err
		}
	}
	return t.runOutermost()
}

// settleBody settles the body and does what the engine itself changes: getting up, the end of the guard.
func (t *fighterTurn) settleBody() error {
	if t.frozen {
		return nil
	}
	ctx := t.ctx
	// The body is settled between the states and what the engine itself changes: getting up, the end of
	// the guard, the movement (v1.0.0, char.go:11997-12030): a landing changes it at the next action only.
	ctx.Body.Settle(ctx.StateType)
	if err := riseFromLyingDown(ctx, t.progs, &t.runs); err != nil {
		return err
	}
	return endGuard(ctx, t.progs, &t.runs)
}

// endFrozenTurn ends the turn of a fighter in hit pause.
func (t *fighterTurn) endFrozenTurn() fighterTickOutput {
	ctx, runtime := t.ctx, t.runtime
	ctx.GroundLevelOffset = 0 // a hit pause forgets it too (char.go:12045-12049)
	warnings := warnProjectilesRefused(ctx, &t.runs)
	handOnSounds(ctx)
	// The runtime keeps every other field it had.
	// A ChangeAnim of the hit pause shows its frame at once (char.go:5043).
	changed := ctx.Anim != t.animBefore || ctx.AnimElapsed != t.elapsedBefore
	if changed || !runtime.hasShown {
		t.frame = currentFrame(findAnimation(t.progs.anims(ctx), ctx.Anim), ctx.AnimElapsed)
	} else {
		t.frame = runtime.shown
	}
	runtime.shown, runtime.hasShown = t.frame, true
	runtime.Input = t.newInputState
	runtime.Unsupported, runtime.SkippedCalls = t.runs.unsupported, t.runs.skippedCalls
	return fighterTickOutput{Frame: t.frame, Frozen: true, Warnings: warnings}
}

// move moves the fighter after its states and lands it.
func (t *fighterTurn) move() error {
	ctx, runtime := t.ctx, t.runtime
	// Ikemen GO actionRun moves the fighter after its states (posUpdate, v1.0.0,
	// char.go:12029), then lands it (char.go:12030-12036).
	t.start = ctx.Position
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
	// The facing a hit asked for is taken after the movement (char.go:12037-12038).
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
	ctx.BindPosAdd = [2]float64{}
	if err := land(ctx, t.progs, &t.runs); err != nil {
		return err
	}
	ctx.GroundLevelOffset = 0 // after the position is updated (char.go:12045-12049)
	warnProjectilesRefused(ctx, &t.runs)
	return nil
}

// endTurn ends the turn of a fighter that moved: its frame, its time and its counters.
func (t *fighterTurn) endTurn() {
	ctx := t.ctx
	// A change still waiting is entered at the start of the next action (stateChange2, char.go:11954), and the time it was
	// given (0, stateChange1, char.go:6570) is the one the end of this tick counts.
	if ctx.StateChanged {
		ctx.StateChanged, ctx.StateEntryPending = false, true
	}
	// Collision detection takes the frame the fighter shows once its states have
	// run: a state entered this tick shows its first frame, a ChangeAnim its
	// animation's (char.go:5043, 12054); the animation steps after it
	// (char.go:13055-13061).
	t.frame = currentFrame(findAnimation(t.progs.anims(ctx), ctx.Anim), ctx.AnimElapsed)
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
}

// output hands the turn over to the runtime and reports it.
func (t *fighterTurn) output() fighterTickOutput {
	runtime := t.runtime
	handOnSounds(t.ctx) // landing may have run a state
	runtime.shown, runtime.hasShown = t.frame, true
	runtime.Input = t.newInputState
	runtime.Unsupported, runtime.SkippedCalls = t.runs.unsupported, t.runs.skippedCalls
	runtime.animStep = true
	return fighterTickOutput{
		Frame:    t.frame,
		Warnings: t.runs.warnings,
		Start:    t.start,
	}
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

// runGlobalState runs the Statedef -4 of a fighter or helper a pause holds: Ikemen GO's actionRun runs it before it looks
// at the pause, so that no pause or super pause stops it (v1.0.0, char.go:11926-11931, 13385-13393; "not halted by
// Pause/SuperPause" says data/training.zss). The states -3 to -1 and the current state wait for the pause to end. It
// returns the warnings of the run.
func runGlobalState(progs fighterPrograms, runtime *FighterRuntime, in input.TickInput, tick int, screen [2]float64, camera evaluator.Camera, round int, seed int32) ([]string, error) {
	ctx := &runtime.Context
	if !progs.own.hasState(-4) {
		return nil, nil
	}
	t := &turnNow
	*t = fighterTurn{progs: progs, prog: progs.own, runtime: runtime, ctx: ctx, in: in, frozen: runtime.HitPause > 0}
	defer func() { *t = fighterTurn{} }()
	ctx.ScreenLeft, ctx.ScreenRight = screen[0], screen[1]
	ctx.Camera = camera
	ctx.HitPauseTime = runtime.HitPause
	t.readTables(round, tick, seed)
	ctx.TurnSounds = nil
	t.runs = stateRuns{unsupported: runtime.Unsupported[:0], skippedCalls: runtime.SkippedCalls[:0]}
	err := t.runSpecialState(-4)
	leaveState(ctx)
	if err != nil {
		return nil, fmt.Errorf("Statedef -4: %w", err)
	}
	runtime.Unsupported, runtime.SkippedCalls = t.runs.unsupported, t.runs.skippedCalls
	handOnSounds(ctx)
	return t.runs.warnings, nil
}
