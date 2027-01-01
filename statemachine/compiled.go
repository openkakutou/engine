package statemachine

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// CompiledState is a .cns state with each controller resolved once, as Ikemen
// GO compiles a character when it loads it (.vibe/decisions/042): the handler
// of its type, its persistent and ignorehitpause as numbers, its triggerall
// and trigger groups as parsed expressions. A run reads none of them by their
// text again. The parameters are still read from the controller, by the
// handler (step 2 of backlog item 111).
//
// It holds the controllers it was built from: they must not be edited in
// place afterwards (Matches tells a replaced state from the compiled one, not
// an edited one).
type CompiledState struct {
	number      int
	source      []cns.Controller
	controllers []compiledController
}

type compiledController struct {
	ctrl cns.Controller
	// lowerType is the controller type in lower case, as the handlers and the
	// unsupported list name it.
	lowerType string
	// stateChange is true for ChangeState and SelfState, which are no
	// registered handler. entry is nil for a type with no handler.
	stateChange bool
	// changesState is true for the controllers that can change the state of the fighter they run on.
	changesState bool
	entry        *controllerEntry
	// resolved is set for a controller type read through the parameter table
	// (params.go): its parameters are read once, here, and the entry runs it.
	resolved *ResolvedController
	// persist is the controller's persistent as persistentValue reads it, 1
	// (every tick) in a negative state.
	persist        int32
	ignoreHitPause bool
	// A controller with neither triggerall nor trigger group, built by hand,
	// ANDs its flat Triggers; handBuilt says so.
	handBuilt  bool
	flat       []compiledExpression
	triggerAll []compiledExpression
	groups     [][]compiledExpression
}

// compiledExpression is a trigger line parsed once. A line this engine cannot
// parse keeps its error: the run fails with it when it reaches the line, not
// before, as when the line was parsed at its first evaluation.
type compiledExpression struct {
	expr *evaluator.Expression
	err  error
	// read is expr's Reader, nil when it has none.
	read func(ctx *evaluator.Context) evaluator.Value
}

// Compile resolves the controllers of state number. It never fails: a trigger
// it cannot parse fails the run that evaluates it.
func Compile(number int, def cns.StateDef) CompiledState {
	return compileWith(number, def, evaluator.NewParseMemo())
}

// CompileStates is Compile for every state of a character, sharing the parse
// of a trigger line written more than once.
func CompileStates(states map[int]cns.StateDef) map[int]CompiledState {
	return CompileStatesWith(states, evaluator.NewParseMemo())
}

// CompileStatesWith is CompileStates reading the parses from memo, which a
// loader also gives to its check of what Ikemen GO refuses: each distinct
// line is parsed once for both.
func CompileStatesWith(states map[int]cns.StateDef, memo *evaluator.ParseMemo) map[int]CompiledState {
	compiled := make(map[int]CompiledState, len(states))
	for number, def := range states {
		compiled[number] = compileWith(number, def, memo)
	}
	return compiled
}

func compileWith(number int, def cns.StateDef, memo *evaluator.ParseMemo) CompiledState {
	state := CompiledState{number: number, source: def.Controllers}
	state.controllers = make([]compiledController, len(def.Controllers))
	for i, ctrl := range def.Controllers {
		state.controllers[i] = compileController(number, ctrl, memo)
	}
	return state
}

func compileController(number int, ctrl cns.Controller, memo *evaluator.ParseMemo) compiledController {
	c := compiledController{ctrl: ctrl, lowerType: lowerType(ctrl.Type), persist: 1}
	c.stateChange = isStateChange(ctrl.Type)
	c.changesState = ChangesOwnState(ctrl.Type)
	c.entry = controllers[c.lowerType]
	if spec, moved := controllerSpecs[c.lowerType]; moved {
		c.resolved = &ResolvedController{}
		resolve(spec, ctrl, false, memo.Parse, c.resolved)
	}
	if number >= 0 {
		c.persist = persistentValue(ctrl.Parameters["persistent"])
	}
	c.ignoreHitPause = ignoresHitPause(ctrl)
	c.handBuilt = len(ctrl.TriggerAll) == 0 && len(ctrl.TriggerGroups) == 0
	if c.handBuilt {
		c.flat = compileLines(ctrl.Triggers, memo)
		return c
	}
	c.triggerAll = compileLines(ctrl.TriggerAll, memo)
	c.groups = make([][]compiledExpression, len(ctrl.TriggerGroups))
	for i, group := range ctrl.TriggerGroups {
		c.groups[i] = compileLines(group, memo)
	}
	return c
}

// compileLines resolves the lines of a condition, which all must hold: one that
// always does ("trigger1 = 1") is left out.
func compileLines(lines []string, memo *evaluator.ParseMemo) []compiledExpression {
	out := make([]compiledExpression, 0, len(lines))
	for _, line := range lines {
		expr, err := memo.Parse(line)
		if err != nil {
			out = append(out, compiledExpression{err: err})
			continue
		}
		if expr.AlwaysHolds() {
			continue
		}
		out = append(out, compiledExpression{expr: expr, read: expr.Reader()})
	}
	return out
}

// Matches reports whether the state was compiled from def's controllers, the
// very slice and not an equal one: a program whose state table was replaced
// after it was compiled runs the new states, not the old ones.
func (s CompiledState) Matches(def cns.StateDef) bool {
	if len(s.source) != len(def.Controllers) {
		return false
	}
	if len(s.source) == 0 {
		return true
	}
	return &s.source[0] == &def.Controllers[0]
}

// RunCompiled is RunStateWith (or RunStateDuringHitPauseWith, when hitPause)
// for a state compiled by Compile: it updates *ctx itself and returns what
// the run reports besides it, its Applied only valid until the next run. When
// it fails *ctx is left as it was.
func RunCompiled(ctx *evaluator.Context, state CompiledState, exists func(int) bool, hitPause bool) (Effects, error) {
	working := &handlerCtx
	*working = *ctx
	effects, err := RunCompiledInPlace(working, state, exists, hitPause)
	if err != nil {
		return Effects{}, err
	}
	*ctx = *working
	return effects, nil
}

// handlerCtx is the Context RunCompiled runs the controllers on, for the length of
// one call, so that the Context of its caller is left as it was when the run fails.
// A handler is reached through the registry's function value, and a pointer passed
// to one is conservatively treated as leaking: the Context of every caller would
// move to the heap, a Context-sized allocation per fighter and tick
// (.vibe/decisions/016 measured it). A package variable is on the heap already, so
// the pointer handed to the handlers is this one. The engine, whose states change
// hundreds of times in one tick (backlog item 108), copies nothing: it runs them on
// the Context of the fighter's runtime (RunCompiledInPlace), and ApplyController
// runs on the Context it is given. No handler calls RunCompiled.
// Unsynchronized, as the other package-level caches: the simulation is
// single-threaded.
var handlerCtx evaluator.Context

// RunCompiledInPlace is RunCompiled on *ctx itself, which may be partly updated when
// it fails. ctx reaches the controllers' handlers, function values, so the
// compiler puts it on the heap: a caller that runs states every tick gives one
// it keeps, as the engine does with the Context of a fighter's runtime (.vibe/decisions/062).
func RunCompiledInPlace(ctx *evaluator.Context, state CompiledState, exists func(int) bool, hitPause bool) (Effects, error) {
	return runControllers(ctx, &state, exists, hitPause, nil)
}

// RunCompiledFollowing is RunCompiledInPlace for the run of the current state of a fighter, the outermost one: follow
// enters the state a ChangeState of the fighter on itself has just made, and runs it with the ones it changes to.
// A ChangeState with continue = 1 in a state that is not negative, in a hit pause as out of it, calls it at once, so that
// the controllers that follow it read the new state as it has run (changeStateEx, v1.0.0, char.go:6746-6755).
func RunCompiledFollowing(ctx *evaluator.Context, state CompiledState, exists func(int) bool, hitPause bool, follow func() error) (Effects, error) {
	return runControllers(ctx, &state, exists, hitPause, follow)
}

// appliedBuf is the buffer runControllers reports Effects.Applied in, kept between
// runs so that a run does not allocate its list: it is only valid until the next
// run, as Effects.Unsupported (decision 020). nestedApplied is the one of a run made inside another (runDepth above 1),
// whose list nobody reads.
var (
	appliedBuf    []int
	nestedApplied []int
	runDepth      int
)

// outermost is what the controllers of the outermost run of a state (minus 0, nest 0: the one given a follow) share with the
// run: the entry at once of the states it changes to, and what a controller that changes the state needs to ask for the
// entry before it has ended (TagIn: its ctrl comes after the new state ran, bytecode.go:5312-5316). Unsynchronized like the
// other package-level state: a run made at once has no follow, so there is one outermost run at a time.
var outermost struct {
	atOnce AtOnce
	// counters are those of the state the running controller is in, taken before it changed it.
	counters evaluator.Counters
	follow   func() error
	// active is that a controller that can change the state is running in it, and entered that it asked for the entry.
	active, entered bool
	// place is that of the running controller in its state, from 1.
	place int
}

// noteChangePlace keeps the place of the controller that changes the state of a MUGEN character in a hit pause, before the new
// state runs: that controller, and the one at its place in any state, is skipped until the pause is over (hitStateChangeIdx,
// set by stateChange1, v1.0.0, char.go:6661-6670; skipped by StateBlock.Run, bytecode.go:4576-4583). The last change wins.
func noteChangePlace(working *evaluator.Context, place int) {
	if place > 0 && working.HitPauseTime > 0 && !working.RunsIkemenStates() {
		working.HitStateChange = place
	}
}

// EnterNow enters the state the running controller has just changed the fighter to, and runs it, before the controller goes on:
// the parameters that come after read the new state as it has run (changeStateEx, v1.0.0, char.go:6746-6755). It does
// nothing for a change that is not made at once: a fighter that is not the runner, a run that is not the outermost.
func EnterNow(runner, on *evaluator.Context) error {
	if on != runner || !outermost.active || !runner.StateChanged {
		return nil
	}
	outermost.active, outermost.entered = false, true
	noteChangePlace(runner, outermost.place)
	return outermost.atOnce.Enter(runner, outermost.counters, outermost.follow)
}

// BeginOutermost starts the outermost run of a state, whose states it changes to are run by follow.
func BeginOutermost(follow func() error) {
	outermost.atOnce, outermost.follow = AtOnce{}, follow
}

// BeginController is called before a controller of the outermost run applies: it keeps what EnterNow and the entry at once need.
func BeginController(working *evaluator.Context, controllerType string, place int) {
	outermost.entered, outermost.place = false, place
	outermost.active = ChangesOwnState(controllerType)
	if outermost.active {
		outermost.counters = working.TakeCounters()
	}
}

// EnterChange enters the state the controller that has just run changed the fighter to, at once, unless it already did
// (EnterNow). It reports whether the state was entered.
func EnterChange(working *evaluator.Context) (bool, error) {
	outermost.active = false
	if outermost.entered {
		return true, nil
	}
	if !working.StateChanged {
		return false, nil
	}
	return true, outermost.atOnce.Enter(working, outermost.counters, outermost.follow)
}

// EndOutermost forgets the outermost run whatever way it ended: an error leaves nothing of it for the next run.
func EndOutermost() {
	outermost.atOnce, outermost.follow, outermost.active, outermost.entered = AtOnce{}, nil, false, false
}

// FinishOutermost ends the outermost run: the fighter has the counters of the state it ended in, unless the run itself ended
// with a change of state, whose counters are already those of the new state.
func FinishOutermost(working *evaluator.Context, stopped bool) {
	if !stopped {
		outermost.atOnce.Finish(working)
	}
	EndOutermost()
}

// skipsController reports a controller this run does not look at: one without ignorehitpause in a hit pause, the one that
// changed the state in this hit pause (and the one at its place in any other state) until the pause is over (v1.0.0,
// bytecode.go:4576-4583), and a one-time or counting controller that is still counting.
func skipsController(working *evaluator.Context, state *CompiledState, i int, hitPause, moved bool) bool {
	ctrl := &state.controllers[i]
	if hitPause && (!ctrl.ignoreHitPause || (working.HitStateChange == i+1 && !working.RunsIkemenStates())) {
		return true
	}
	// A negative state's controllers count nothing.
	return state.number >= 0 && !moved && working.CountDown(i)
}

func runControllers(working *evaluator.Context, state *CompiledState, exists func(int) bool, hitPause bool, follow func() error) (Effects, error) {
	// Sounds is this call's own event log, never Context's carried-forward
	// state -- reset here so a previous tick's already-reported events
	// (still sitting in ctx.Sounds because the caller threads Context
	// tick-to-tick via FighterRuntime) can never be mistaken for this
	// call's. See evaluator.Context.Sounds's own doc comment.
	working.Sounds = nil
	working.Warnings = nil
	working.Unsupported = working.Unsupported[:0]
	runDepth++
	defer func() {
		runDepth--
		if follow != nil {
			EndOutermost()
		}
	}()
	buffer := &appliedBuf
	if runDepth > 1 {
		buffer = &nestedApplied
	}
	applied := (*buffer)[:0]
	if follow != nil {
		BeginOutermost(follow)
	}
	if working.CountersCarried && state.number >= 0 {
		correctCounters(working, state.controllers)
	}
	// moved is that a controller of the run changed the state of the fighter itself and went on (continue = 1), and the
	// new state was not run at once (a negative state, or a run made at once): the persistent counters are those of the new
	// state from then on, which the controllers of the old one that follow do not count in.
	// shortcut: v1.0.0 keeps counting them in the slice of the old state (StateBlock.Run writes into the ps it captured,
	// bytecode.go:4604-4611, 4728-4730).
	moved, stopped := false, false
	for i := range state.controllers {
		ctrl := &state.controllers[i]
		if skipsController(working, state, i, hitPause, moved) {
			continue
		}
		pass, err := ctrl.triggersPass(working)
		if err != nil {
			return Effects{}, fmt.Errorf("statemachine: state %d controller %d (%s): evaluating triggers: %w", state.number, i, ctrl.ctrl.Type, err)
		}
		if !pass {
			continue
		}
		applied = append(applied, i)
		changedState, changedHere, entered, err := applyController(working, state, i, exists, follow)
		if err != nil {
			return Effects{}, err
		}
		stopped = changedState
		switch {
		case changedState:
		case entered:
			continue
		case changedHere:
			moved = true
			continue
		default:
			// A run that kept the state sets the counter again: once for persistent 0, every N ticks for N.
			if state.number >= 0 && !moved {
				working.SetCounter(i, ctrl.persist)
			}
			continue
		}
		break
	}
	if follow != nil {
		FinishOutermost(working, stopped)
	}
	*buffer = applied
	return endEffects(working, applied, stopped), nil
}

// applyController applies the controller i of the state and reports what it did to the state of the fighter: it ended the run
// (changedState), changed the number (changedHere), and the new state was entered at once, in the outermost run (entered).
func applyController(working *evaluator.Context, state *CompiledState, i int, exists func(int) bool, follow func() error) (changedState, changedHere, entered bool, err error) {
	ctrl := &state.controllers[i]
	if follow != nil && state.number >= 0 {
		BeginController(working, ctrl.ctrl.Type, i+1)
	}
	// Whether this controller changed the state is told by the flag, which it sets and the run before it may have left.
	changedBefore := working.StateChanged
	working.StateChanged = false
	changedState, err = ctrl.apply(working, exists)
	changedHere = working.StateChanged
	working.StateChanged = changedBefore || changedHere
	if err != nil {
		return false, false, false, fmt.Errorf("statemachine: state %d controller %d (%s): %w", state.number, i, ctrl.ctrl.Type, err)
	}
	if changedState || changedHere {
		noteChangePlace(working, i+1)
	}
	if changedState || follow == nil || state.number < 0 {
		return changedState, changedHere, false, nil
	}
	entered, err = EnterChange(working)
	return false, changedHere || entered, entered, err
}

// endEffects is what the run reports: the sounds, warnings and unsupported types it gathered, which are its own.
func endEffects(working *evaluator.Context, applied []int, stopped bool) Effects {
	sounds := working.Sounds
	working.Sounds = nil
	warnings := working.Warnings
	working.Warnings = nil
	unsupported := TakeUnsupported(working)
	if len(applied) == 0 {
		applied = nil
	}
	return Effects{Applied: applied, Sounds: sounds, Unsupported: unsupported, Warnings: warnings, Stopped: stopped}
}

// AtOnce is the entry at once of the states a run of the fighter's current state changes to with continue = 1: the
// state they change to is entered and run before the controllers that follow (changeStateEx, v1.0.0, char.go:6746-6755),
// which go on with the counters of their own state. One mechanism for the .cns and the .zss dialect.
type AtOnce struct {
	ran   bool
	ended evaluator.Counters
}

// Enter enters the state the controller that just ran changed to, and runs it, with follow. counters are those of the
// state the controller is in, taken before it changed it (Context.TakeCounters). What the run has produced so far
// belongs to the old state, before the new one cuts its sounds; its warnings and unsupported types are kept aside.
func (a *AtOnce) Enter(working *evaluator.Context, counters evaluator.Counters, follow func() error) error {
	working.TurnSounds = append(working.TurnSounds, working.Sounds...)
	working.Sounds = nil
	warnings := working.Warnings
	unsupported := slices.Clone(working.Unsupported)
	err := follow()
	working.Warnings = warnings
	working.Unsupported = append(working.Unsupported[:0], unsupported...)
	a.ended = working.TakeCounters()
	working.PutCounters(counters)
	a.ran = true
	return err
}

// Finish gives the fighter the counters of the state the run at once ended in, the one it left pending included (its
// counters were made as it was changed to, char.go:6643-6677). It is not called when the run itself ended with a change of
// state, whose counters are already those of the new state.
func (a *AtOnce) Finish(working *evaluator.Context) {
	if a.ran {
		working.PutCounters(a.ended)
	}
}

// ChangesOwnState reports the controllers that change the state of the fighter that runs them: ChangeState and SelfState,
// and TagIn and TagOut, whose stateno goes through changeState as well (bytecode.go:5274-5432).
func ChangesOwnState(controllerType string) bool {
	return isStateChange(controllerType) || strings.EqualFold(controllerType, "TagIn") || strings.EqualFold(controllerType, "TagOut")
}

// correctCounters makes the counters carried in a hit pause those of the state's controllers.
// shortcut: Ikemen GO does it at the change itself, so two changes before the state runs are corrected
// twice there, once here; a .zss state of a MUGEN character keeps them as they were.
func correctCounters(ctx *evaluator.Context, controllers []compiledController) {
	ctx.CountersCarried = false
	ctx.DropCounters(len(controllers))
	for i := range controllers {
		ctx.CarryCounter(i, controllers[i].persist)
	}
}

// triggersPass reports whether the controller's trigger condition holds, in
// Ikemen GO's evaluation order (stateCompileCNS, src/compiler.go:7442-7495,
// commit 54d4148a): every TriggerAll line first, stopping at the first false
// one, then the groups in order, each stopping at its first false line, the
// whole stopping at the first true group -- so a later line's ":=" or Random
// never runs once the outcome is known. Non-empty Triggers with no
// TriggerGroups means no trigger1, which Ikemen GO refuses ("Missing
// trigger1", src/compiler.go:7439-7441): such a controller never fires.
//
// shortcut: a controller with neither TriggerAll nor TriggerGroups (built
// by hand, not by cns.Parse) falls back to ANDing its flat Triggers, and
// an empty Triggers is unconditional, as before groups existed.
func (c *compiledController) triggersPass(ctx *evaluator.Context) (bool, error) {
	if c.handBuilt {
		return allHold(c.flat, ctx)
	}
	pass, err := allHold(c.triggerAll, ctx)
	if err != nil || !pass {
		return false, err
	}
	for _, group := range c.groups {
		pass, err := allHold(group, ctx)
		if err != nil {
			return false, err
		}
		if pass {
			return true, nil
		}
	}
	return false, nil
}

// allHold reports whether every expression in lines evaluates true,
// stopping at the first false one; an empty list holds.
func allHold(lines []compiledExpression, ctx *evaluator.Context) (bool, error) {
	for i := range lines {
		line := &lines[i]
		if line.read != nil {
			if !line.read(ctx).Bool() {
				return false, nil
			}
			continue
		}
		if line.err != nil {
			return false, line.err
		}
		v, err := line.expr.EvalMut(ctx)
		if err != nil {
			return false, err
		}
		if !v.Bool() {
			return false, nil
		}
	}
	return true, nil
}

// apply is applyController for a controller resolved at compile time.
func (c *compiledController) apply(ctx *evaluator.Context, exists func(int) bool) (bool, error) {
	if c.stateChange {
		return applyChangeState(c.resolved, ctx, exists)
	}
	if c.entry == nil {
		reportUnsupported(ctx, c.lowerType)
		return false, nil
	}
	wasDestroyed := ctx.Destroyed
	var err error
	if c.entry.isTable() {
		err = c.entry.runResolved(c.resolved, ctx)
	} else {
		err = c.entry.runText(c.ctrl, ctx)
	}
	if err != nil {
		return false, err
	}
	// DestroySelf ends the state's run like a state change (bytecode.go:6013).
	return ctx.Destroyed && !wasDestroyed, nil
}
