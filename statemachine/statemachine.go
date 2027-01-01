// Package statemachine drives a fighter's state transitions by
// interpreting character/cns's StateDef/Controller data using the trigger
// evaluator (engine/evaluator) against a fighter's live evaluator.Context.
//
// Each call to Step evaluates one simulation tick of the fighter's current
// state: its controllers are checked, in declared order, against the given
// Context, and every controller whose trigger conditions evaluate true is
// applied, updating the Context as it goes so that a later controller's
// trigger can observe an earlier one's effect within the same call. This
// package supports a growing set of controller types: ChangeState (state
// transition), VarSet (variable assignment), PowerAdd (power/meter gain or
// spend, clamped to [0, DefaultMaxPower]), PlaySnd (recording a triggered
// (group, sample) sound event -- engine never decodes or plays the audio
// itself), and the movement and state controllers of movement.go (VelSet,
// VelAdd, VelMul, PosSet, PosAdd, ChangeAnim, CtrlSet, StateTypeSet, Turn,
// LifeAdd, LifeSet, Gravity, Null). A controller of an unimplemented type
// is still recorded as "applied" when its trigger evaluates true, has no
// effect on the Context, and is reported by name in Result.Unsupported.
//
// A controller fires when every TriggerAll line holds and at least one of
// its TriggerGroups ("trigger1", "trigger2", ...) holds, a group holding when
// all its lines do -- evaluated in Ikemen GO's order with its short-circuit.
// See .vibe/decisions/032-controller-trigger-groups-ored-as-ikemen-go.md.
//
// Matching real MUGEN/Ikemen behavior, once a ChangeState controller
// applies, Step stops evaluating any further controllers in the current
// state for that call -- control has already moved to the new state.
package statemachine

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// Controller type names this package recognizes, declared once here rather
// than as separate string literals in every file that needs to classify a
// cns.Controller (the registry of ApplyController, the resolution of a
// HitDef, the inspection of controller types) -- a typo in one of several
// independently hardcoded literals would otherwise fail silently at runtime
// instead of at compile time.
const (
	ControllerTypeChangeState = "ChangeState"
	ControllerTypeVarSet      = "VarSet"
	ControllerTypeHitDef      = "HitDef"
	ControllerTypePowerAdd    = "PowerAdd"
	ControllerTypePlaySnd     = "PlaySnd"

	ControllerTypeVelSet       = "VelSet"
	ControllerTypeVelAdd       = "VelAdd"
	ControllerTypeVelMul       = "VelMul"
	ControllerTypePosSet       = "PosSet"
	ControllerTypePosAdd       = "PosAdd"
	ControllerTypeChangeAnim   = "ChangeAnim"
	ControllerTypeCtrlSet      = "CtrlSet"
	ControllerTypeStateTypeSet = "StateTypeSet"
	ControllerTypeTurn         = "Turn"
	ControllerTypeLifeAdd      = "LifeAdd"
	ControllerTypeRedLifeAdd   = "RedLifeAdd"
	ControllerTypeRedLifeSet   = "RedLifeSet"
	ControllerTypeLifeSet      = "LifeSet"
	ControllerTypeGravity      = "Gravity"
	ControllerTypeNull         = "Null"
	ControllerTypePlayerPush   = "PlayerPush"
	ControllerTypeModifyPlayer = "ModifyPlayer"
	ControllerTypeScoreAdd     = "ScoreAdd"
	ControllerTypeGetHitVarSet = "GetHitVarSet"
)

// DefaultMaxPower is the power cap of a fighter with no [Data] power, kept
// for callers; the cap itself is evaluator.Context.PowerMax (decision 035).
const DefaultMaxPower = evaluator.DefaultPowerMax

// Result is the outcome of one Step call.
type Result struct {
	// Context is the fighter's Context after applying every controller
	// that triggered true during this call.
	Context evaluator.Context
	Effects
}

// Effects is what one run of a state reports besides the Context it
// updated.
type Effects struct {
	// Stopped is that a controller changed the state of the fighter and ended the run (a ChangeState without
	// continue): the state it went to is entered at once; with continue = 1 it is only left pending when the run is itself
	// made at once (changeStateEx, v1.0.0, char.go:6746).
	Stopped bool
	// Applied lists the indices, into the current state's Controllers
	// slice, of every controller whose trigger conditions evaluated true
	// this call, in declared order. An index appears here even if the
	// controller's type has no implemented effect.
	Applied []int
	// Sounds lists every SoundEvent a PlaySnd controller recorded during
	// this call, in trigger order -- fresh, this-call-only data exactly
	// like Applied, never carried over from Context between calls (see
	// evaluator.Context.Sounds's own doc comment and
	// .vibe/decisions/017).
	Sounds []evaluator.SoundEvent
	// Unsupported lists, lower-cased and deduplicated in first-seen order,
	// the types of the controllers that applied this call without an
	// implementation (HitDef excepted: the root package's Tick acts on it).
	// Fresh per call like Applied and Sounds; nil when there were none. It
	// aliases a buffer the Context's own Unsupported keeps between calls, so
	// it is only valid until the next call that starts from Context. See
	// .vibe/decisions/020.
	Unsupported []string
	// Warnings lists the Ikemen GO console warnings of this call, in order
	// ("changed to invalid state N (from state M)", char.go:6639-6647); nil
	// when there were none.
	Warnings []string
}

// Step interprets one simulation tick of ctx's current state (ctx.StateNo)
// against states, the complete set of StateDefs for the fighter's loaded
// character, keyed by StateDef.Number.
//
// It evaluates that state's controllers in declared order, applying the
// effect of every controller whose trigger conditions evaluate true and
// skipping those that evaluate false, and returns the resulting Context.
// Processing stops early -- leaving any remaining controllers unevaluated
// -- as soon as a ChangeState controller applies. ctx itself is never
// mutated; Step returns an independent, updated copy.
//
// Step returns a descriptive error, never a panic, when ctx.StateNo is not
// present in states, when a controller's trigger expression fails to
// evaluate (e.g. an unknown trigger name), or when a ChangeState
// controller's target state is missing its "value" parameter, that
// parameter fails to evaluate, or the resulting target state number is not
// present in states.
func Step(ctx evaluator.Context, states map[int]cns.StateDef) (Result, error) {
	if _, ok := states[ctx.StateNo]; !ok {
		return Result{}, fmt.Errorf("statemachine: current state %d not found in loaded character", ctx.StateNo)
	}
	return StepState(ctx, ctx.StateNo, states)
}

// StepState runs the controllers of state number against ctx exactly as
// Step does for the current state, but for any state of the character --
// the special states -3, -2 and -1 are run this way, ahead of the current
// state, without becoming ctx's current state. It returns an error when
// number is not present in states.
func StepState(ctx evaluator.Context, number int, states map[int]cns.StateDef) (Result, error) {
	return stepState(ctx, number, states, func(n int) bool { _, ok := states[n]; return ok }, false)
}

// StepStateWith is StepState for a character whose states are not all in
// states: exists reports whether a state number is defined anywhere (here
// and in the .zss script of the same character), and validates ChangeState
// targets only -- Ikemen GO changes state in one table of .cns and .zss
// states (char.go changeState). number itself must be in states.
func StepStateWith(ctx evaluator.Context, number int, states map[int]cns.StateDef, exists func(int) bool) (Result, error) {
	return stepState(ctx, number, states, exists, false)
}

// StepStateDuringHitPause is StepState for a fighter frozen by a hit pause:
// only the controllers whose "ignorehitpause" parameter is not 0 are
// considered (their triggers are evaluated as usual); all others are
// skipped without evaluating their triggers. MUGEN 1.1 cns doc: a
// controller without ignorehitpause "will not be checked during a hit
// pause"; Ikemen GO wraps such blocks in ignoreHitPause{}.
func StepStateDuringHitPause(ctx evaluator.Context, number int, states map[int]cns.StateDef) (Result, error) {
	return stepState(ctx, number, states, func(n int) bool { _, ok := states[n]; return ok }, true)
}

// StepStateDuringHitPauseWith is StepStateDuringHitPause with the existence
// check of StepStateWith.
func StepStateDuringHitPauseWith(ctx evaluator.Context, number int, states map[int]cns.StateDef, exists func(int) bool) (Result, error) {
	return stepState(ctx, number, states, exists, true)
}

func stepState(ctx evaluator.Context, number int, states map[int]cns.StateDef, exists func(int) bool, hitPause bool) (Result, error) {
	effects, err := runState(&ctx, number, states, exists, hitPause)
	if err != nil {
		return Result{}, err
	}
	// Cloned: runState reports Applied in a buffer it reuses.
	effects.Applied = slices.Clone(effects.Applied)
	return Result{Context: ctx, Effects: effects}, nil
}

// RunStateWith is StepStateWith applied to *ctx itself: the Context is
// updated where it stands instead of being copied in and out, which is
// what a state making hundreds of changes in one tick cannot afford (a
// Context is several kilobytes). It returns what the run reports besides
// the Context, its Applied only valid until the next run. When it fails, *ctx
// is left as it was.
func RunStateWith(ctx *evaluator.Context, number int, states map[int]cns.StateDef, exists func(int) bool) (Effects, error) {
	return runState(ctx, number, states, exists, false)
}

// RunStateDuringHitPauseWith is StepStateDuringHitPauseWith applied to *ctx
// itself, as RunStateWith is for StepStateWith.
func RunStateDuringHitPauseWith(ctx *evaluator.Context, number int, states map[int]cns.StateDef, exists func(int) bool) (Effects, error) {
	return runState(ctx, number, states, exists, true)
}

func runState(ctx *evaluator.Context, number int, states map[int]cns.StateDef, exists func(int) bool, hitPause bool) (Effects, error) {
	def, ok := states[number]
	if !ok {
		return Effects{}, fmt.Errorf("statemachine: state %d not found in loaded character", number)
	}
	return RunCompiled(ctx, Compile(number, def), exists, hitPause)
}

// ignoresHitPause reads "ignorehitpause" as Ikemen GO does: its leading
// integer, not an expression (Atoi(data) != 0, compiler.go:7332-7335), so
// an empty value (Balrog CVS2) or one starting with a letter is 0.
func ignoresHitPause(ctrl cns.Controller) bool {
	raw, ok := ctrl.Parameters["ignorehitpause"]
	if !ok {
		return false
	}
	return ikemenAtoi(raw) != 0
}

// ikemenAtoi is Ikemen GO's Atoi (common.go:191-225): the optionally signed
// digits leading the trimmed text, 0 without any; past the int32 range it
// saturates to IMax, or IErr (MinInt32) on the negative side.
func ikemenAtoi(raw string) int32 {
	raw = strings.TrimSpace(raw)
	neg := false
	if raw != "" && (raw[0] == '-' || raw[0] == '+') {
		neg = raw[0] == '-'
		raw = raw[1:]
	}
	limit := int64(math.MaxInt32)
	if neg {
		limit++
	}
	n := int64(0)
	for i := 0; i < len(raw) && raw[i] >= '0' && raw[i] <= '9'; i++ {
		n = n*10 + int64(raw[i]-'0')
		if n > limit && neg {
			return math.MinInt32
		}
		if n > limit {
			return math.MaxInt32
		}
	}
	if neg {
		n = -n
	}
	return int32(n)
}

func init() {
	registerResolvedActing(ControllerTypeVarSet, applyVarSet)
	registerResolvedActing("VarAdd", applyVarAdd)
	registerResolvedActing("ParentVarSet", applyParentVarAssign("ParentVarSet", false))
	registerResolvedActing("ParentVarAdd", applyParentVarAssign("ParentVarAdd", true))
	registerResolvedActing("RootVarSet", applyRootVarAssign("RootVarSet", false))
	registerResolvedActing("RootVarAdd", applyRootVarAssign("RootVarAdd", true))
	registerResolvedActing("VarRangeSet", applyVarRangeSet)
	registerResolvedActing(ControllerTypePowerAdd, applyPowerAdd)
	registerActing(ControllerTypePlaySnd, applyPlaySnd)
}

// isStateChange reports whether a controller type (any case) changes the
// state: ChangeState, or SelfState, a ChangeState that also takes the
// fighter back to its own states from a custom state (bytecode.go
// selfState.Run, see applyChangeState).
func isStateChange(controllerType string) bool {
	return strings.EqualFold(controllerType, ControllerTypeChangeState) || strings.EqualFold(controllerType, "SelfState")
}

// IsSupportedController reports whether controllerType (case-insensitive)
// is ChangeState, SelfState or a type of the registry (redirect.go).
func IsSupportedController(controllerType string) bool {
	t := strings.ToLower(controllerType)
	if isStateChange(t) {
		return true
	}
	_, ok := controllers[t]
	return ok
}

// ApplyController applies ctrl's effect to ctx, mutating it in place. It
// reports whether the effect was a state change (ChangeState), so the
// caller can stop processing further controllers for this call. exists
// reports whether a given state number is defined in whatever the caller is
// currently executing -- used only to validate a ChangeState target.
//
// ChangeState and SelfState are handled directly: unlike every other controller type they need the exists predicate
// to validate their target and they end Step's run of the controllers;
// every other type dispatches through the function registered for ctrl.Type (redirect.go).
//
// Exported (rather than kept as Step's own private helper) so `.zss`
// execution (engine/zssexec) can apply this same small set of controller
// types to a controller-shaped statement without duplicating this logic --
// see that package's own doc comment and .vibe/decisions/008 in this repo.
//
// A controller type with no registered handler has no effect on ctx but is
// not silent: its lower-cased name is added to ctx.Unsupported (once per
// type), which Step surfaces as Result.Unsupported. HitDef is the exception:
// it has no handler here because the root package's Tick acts on it.
//
// ctx is the Context the handler runs on, where it stands: a handler that applies
// a controller to another fighter leaves it alone. A handler that fails may have
// changed it; RunCompiled is the entry that leaves it as it was.
func ApplyController(ctrl cns.Controller, ctx *evaluator.Context, exists func(int) bool) (bool, error) {
	if isStateChange(ctrl.Type) {
		return applyChangeStateText(ctrl, ctx, exists)
	}
	t := lowerType(ctrl.Type)
	entry, ok := controllers[t]
	if !ok {
		reportUnsupported(ctx, t)
		return false, nil
	}
	wasDestroyed := ctx.Destroyed
	if err := entry.runText(ctrl, ctx); err != nil {
		return false, err
	}
	// DestroySelf ends the state's run like a state change (bytecode.go:6013).
	return ctx.Destroyed && !wasDestroyed, nil
}

// TurnOnChange turns a MUGEN character toward an opponent behind it as it
// changes state with control, standing or crouching, while the round state is
// 2 or less (changeStateEx, char.go:6731-6735); not one with an ikemenversion,
// whose states' version counts when it runs another's.
// shortcut: the opponent's noturntarget and the stage's autoturn switch are not
// read, as in the engine's own autoTurn.
func TurnOnChange(ctx *evaluator.Context) {
	ikemenStates := ctx.RunsIkemenStates()
	grounded := ctx.StateType == 'S' || ctx.StateType == 'C'
	if ikemenStates || ctx.IsHelper || !ctx.Ctrl || !grounded || ctx.RoundState > 2 || ctx.TurnTarget() == nil {
		return
	}
	if ctx.Asserted.Has("nofacep2") || ctx.Asserted.Has("noautoturn") {
		return
	}
	// The opponent is where it stands at this moment (rdDistX, char.go:9318-9322).
	turnToward(ctx, evaluator.TurnDistX(ctx))
}

// TurnToP2 turns the fighter toward an opponent behind it, showing the turn
// animation (5 standing, 6 crouching) when it has it (autoTurn,
// char.go:6731-6745). It is the turn of the commands, which run before any
// fighter acts: the opponent is where the tick began.
func TurnToP2(ctx *evaluator.Context) {
	turnToward(ctx, evaluator.TurnDistXAtTickStart(ctx))
}

// turnToward is autoTurn for an opponent at dist: shouldFaceP2, the distance in
// the fighter's space is behind it (char.go:6731-6745).
func turnToward(ctx *evaluator.Context, dist float64) {
	behind := dist < 0
	if ctx.Facing == match.FacingLeft {
		behind = dist > 0
	}
	if !behind {
		return
	}
	turnAnim := -1
	switch ctx.StateType {
	case 'S':
		turnAnim = 5
	case 'C':
		turnAnim = 6
	}
	if turnAnim >= 0 && ctx.Anim != turnAnim && len(ctx.Anims[turnAnim].Frames) > 0 {
		ctx.ChangeAnim(turnAnim, evaluator.AnimSource{})
	}
	ctx.Facing = ctx.Facing.Opposite()
}

// stateChange is what a ChangeState or a SelfState asks of the fighter it names, its values read on the runner.
type stateChange struct {
	target           int
	anim, ctrl       float64
	hasAnim, hasCtrl bool
	// stop is whether the run of the runner ends (bytecode.go:5200, 5217-5218).
	stop bool
	// owner is the player whose file a SelfState goes to, with its slot; nil for a ChangeState, which stays in the file
	// of the owner of the states the fighter runs.
	owner     *evaluator.Context
	ownerSlot int
}

// applyChangeState is ChangeState and SelfState (bytecode.go:5196-5258, char.go:6727-6771): the fighter named, or
// the runner, goes to the state; the runner's run ends only when it changed its own state, or by continue.
func applyChangeState(c *ResolvedController, runner *evaluator.Context, exists func(int) bool) (bool, error) {
	on, err := namedOnResolved(c, runner)
	if err != nil || on == nil {
		return false, err
	}
	change, err := evalStateChange(c, runner, on)
	if err != nil {
		return false, err
	}
	// A target below 0 warns and goes to state 0 (stateChange1, Max(0, no), char.go:6569, 6617-6622).
	if change.target < 0 {
		runner.Warnings = append(runner.Warnings, "attempted to change to negative state")
		change.target = 0
	}
	// A target the character does not have is not an error: Ikemen GO warns and enters an empty state
	// (stateChange1, char.go:6639-6647); the caller enters it with unchanged types and physics.
	change.warnIfUndefined(runner, on, exists)
	if on == runner {
		TurnOnChange(on)
	}
	change.apply(runner, on)
	return change.stop, nil
}

// warnIfUndefined warns, as stateChange1 does, of a state the file it goes to lacks: it is entered empty all the same.
func (change *stateChange) warnIfUndefined(runner, on *evaluator.Context, exists func(int) bool) {
	if !change.defined(runner, on, exists) {
		runner.Warnings = append(runner.Warnings, fmt.Sprintf("changed to invalid state %d (from state %d)", change.target, on.StateNo))
	}
}

// evalStateChange reads the parameters of a ChangeState or a SelfState on the runner.
func evalStateChange(c *ResolvedController, runner, on *evaluator.Context) (stateChange, error) {
	change := stateChange{stop: on == runner}
	value := c.param(changeStateValue)
	if !value.present {
		return change, fmt.Errorf(`ChangeState is missing its required "value" parameter`)
	}
	v, err := value.parts[0].expr.eval(runner)
	if err != nil {
		return change, fmt.Errorf("ChangeState value %q: %w", value.raw, err)
	}
	change.target = v.Int()
	change.anim, change.hasAnim, err = evalAnim(c, runner)
	if err != nil {
		return change, err
	}
	change.ctrl, change.hasCtrl, err = c.evalParam(changeStateCtrl, runner)
	if err != nil {
		return change, err
	}
	keepGoing, written, err := c.evalParam(changeStateContinue, runner)
	if err != nil {
		return change, err
	}
	if written {
		change.stop = keepGoing == 0
	}
	if strings.EqualFold(c.typ, "SelfState") {
		return change, change.readSelfStateOwner(c, runner, on)
	}
	return change, nil
}

// readSelfStateOwner finds the file a SelfState goes to: the fighter's own, or that of the player readplayerid names;
// an id nobody has stops the reading of the parameters, the change is made (bytecode.go:5246-5250).
func (change *stateChange) readSelfStateOwner(c *ResolvedController, runner, on *evaluator.Context) error {
	change.owner, change.ownerSlot = on.Player(), on.SelfSlot()
	id, written, err := c.evalParam(changeStateReadPlayerID, runner)
	if err != nil || !written {
		return err
	}
	ref, found := runner.RefOfID(int(id))
	if !found {
		return nil
	}
	named := runner.OfRef(ref)
	if named == nil {
		runner.Warnings = append(runner.Warnings, fmt.Sprintf("SelfState readplayerid %d names a player out of reach", int(id)))
		return nil
	}
	change.owner = named.Player()
	change.ownerSlot = ref.Slot
	return nil
}

// statesOwner is the player whose file the state is looked up in.
func (change *stateChange) statesOwner(runner, on *evaluator.Context) *evaluator.Context {
	if change.owner != nil {
		return change.owner
	}
	if on.InOpponentStates {
		return runner.OfRef(evaluator.TargetRef{Slot: on.StateOwner})
	}
	return on.Player()
}

// defined reports whether the file the fighter goes to has the state. exists is the one of the states the runner runs.
func (change *stateChange) defined(runner, on *evaluator.Context, exists func(int) bool) bool {
	runnerChangesItself := on == runner
	if runnerChangesItself && change.owner == nil {
		return exists(change.target)
	}
	owner := change.statesOwner(runner, on)
	// A SelfState to the player whose states the runner already runs is a change in them.
	if runnerChangesItself && owner == on.Player() && !on.InOpponentStates {
		return exists(change.target)
	}
	return owner != nil && owner.OwnStates != nil && owner.OwnStates.HasState(change.target)
}

// apply changes the state of the fighter named. Its animation is its own, even in the states of another; a missing
// one changes nothing (changeAnimEx, v1.0.0, char.go:4648-4661, 6738-6740). A ctrl is only set when it is not negative
// (changeStateEx, char.go:6742-6744).
func (change *stateChange) apply(runner, on *evaluator.Context) {
	if change.hasAnim && int(change.anim) != -1 {
		number := int(change.anim)
		if number < 0 && number != invisibleAnim {
			number = 0
		}
		if on.AnimDefined(number, evaluator.AnimSource{}) {
			on.ChangeAnim(number, evaluator.AnimSource{})
		}
	}
	if change.hasCtrl && change.ctrl >= 0 {
		on.Ctrl = change.ctrl != 0
	}
	change.moveToOwner(on)
	if on != runner {
		PendState(on, change.target)
		on.FollowStateOwner()
		return
	}
	on.PrevStateNo = on.StateNo
	on.StateNo = change.target
	on.Time = 0
	on.StateChanged = true
	on.ChangeCounters()
}

// moveToOwner sends the fighter to the states of the owner a SelfState names, back to its own when it is its own.
func (change *stateChange) moveToOwner(on *evaluator.Context) {
	if change.owner == nil {
		return
	}
	if change.owner == on.Player() {
		on.InOpponentStates = false
		return
	}
	on.InOpponentStates = true
	on.StateOwner = change.ownerSlot
	on.StateOwnerCharacter = evaluator.OwnerCharacter{Consts: change.owner.Consts, MugenVersion: change.owner.MugenVersion, IkemenChar: change.owner.IkemenChar, Cheats: change.owner.Cheats}
}

// PendState is the change of a fighter to state number that another makes: the state is entered at the start of the
// fighter's next action (stateChange1 and stateChange2, v1.0.0, char.go:6561-6700, 6704-6725), the control stays as it is.
func PendState(ctx *evaluator.Context, number int) {
	ctx.PrevStateNo, ctx.StateNo = ctx.StateNo, number
	ctx.Time = 0
	ctx.ChangeCounters()
	ctx.StateEntryPending = true
}

// evalAnim evaluates the anim of a ChangeState. A fight fx or sound prefix
// (anim = F100) names an animation of a file the engine does not load: the
// run fails, as it did when the whole text was evaluated.
func evalAnim(c *ResolvedController, ctx *evaluator.Context) (float64, bool, error) {
	p := c.param(changeStateAnim)
	if p.present && p.prefix != 0 {
		return 0, false, fmt.Errorf("%s anim %q: the fight fx and sound prefixes are not supported", c.typ, p.raw)
	}
	return c.evalParam(changeStateAnim, ctx)
}

// applyChangeStateText is applyChangeState for a controller handed in as
// text: a .zss statement, a caller's own.
func applyChangeStateText(ctrl cns.Controller, ctx *evaluator.Context, exists func(int) bool) (bool, error) {
	spec := controllerSpecs["changestate"]
	if ctx.ZSS {
		resolve(spec, ctrl, true, zssTextParse, &textResolved)
	} else {
		resolve(spec, ctrl, false, textParse, &textResolved)
	}
	return applyChangeState(&textResolved, ctx, exists)
}

// varSetForm is one "var(N) = expr"-style VarSet parameter.
type varSetForm struct {
	prefix   string // "var", "sysvar", "fvar" or "sysfvar"
	indexRaw string
	valueRaw string
}

// varSetPrefixes is the order Ikemen GO matches a key's prefix in
// (src/compiler_functions.go:2739-2876 varSetNewerSub/varSetSub): the longer
// "sys..." names first so "sysvar(" is not read as "var(".
var varSetPrefixes = []string{"sysfvar", "sysvar", "fvar", "var"}

// parseVarSetKey reports whether key is a "var(N)"-style parameter name and
// returns its prefix and raw index expression. Matching is case-insensitive,
// spaces may precede "(", the index runs to the matching ")" and anything
// after it is ignored, as Ikemen GO does (compiler_functions.go:2814-2876).
func parseVarSetKey(key string) (prefix, index string, ok bool) {
	lower := strings.ToLower(strings.TrimSpace(key))
	for _, p := range varSetPrefixes {
		rest, found := strings.CutPrefix(lower, p)
		if !found {
			continue
		}
		rest = strings.TrimLeft(rest, " \t")
		if !strings.HasPrefix(rest, "(") {
			continue
		}
		depth := 0
		for i, r := range rest {
			if r == '(' {
				depth++
			}
			if r == ')' {
				depth--
			}
			if depth == 0 {
				return p, rest[1:i], true
			}
		}
		return p, "", false
	}
	return "", "", false
}

// applyVarSet sets one variable, in either form Ikemen GO accepts
// (varSetSub, compiler_functions.go:2814-2876): "v"/"fv"/"sysv"/"sysfv" = N
// with "value" = expr, the last of them winning, else a "var(N) = expr"
// style parameter. A CNS controller naming more Ikemen GO warns about and
// sets the first (Ryo XIII: "VAR(16) = 0" beside "V = 16" and "VALUE = 0").
// A negative or too-large index is an error (Ikemen GO only warns on a
// negative one, char.go:8295-8365).
// shortcut: a .zss VarSet naming two variables is not refused.
func applyVarSet(c *ResolvedController, runner, on *evaluator.Context) error {
	return applyVarAssign(c, runner, on, "VarSet", false)
}

// oldVarSetForm is the v / fv / sysv / sysfv form, read only with a value
// (varSetOlderSub): the last of them written wins.
func oldVarSetForm(ctrl cns.Controller) (varSetForm, bool) {
	value, ok := ctrl.Parameters["value"]
	if !ok {
		return varSetForm{}, false
	}
	var form varSetForm
	found := false
	for _, old := range [...]struct{ key, prefix string }{{"v", "var"}, {"fv", "fvar"}, {"sysv", "sysvar"}, {"sysfv", "sysfvar"}} {
		if raw, ok := ctrl.Parameters[old.key]; ok {
			form, found = varSetForm{prefix: old.prefix, indexRaw: raw, valueRaw: value}, true
		}
	}
	return form, found
}

// hasAnyKey reports ctrl writing one of keys.
func hasAnyKey(ctrl cns.Controller, keys ...string) bool {
	for _, k := range keys {
		if _, ok := ctrl.Parameters[k]; ok {
			return true
		}
	}
	return false
}

// newVarSetForm is the "var(N) = expr" form: of several, the first key in
// order (Ikemen GO takes one in map order).
func newVarSetForm(ctrl cns.Controller) (varSetForm, bool) {
	var form varSetForm
	firstKey := ""
	for key, raw := range ctrl.Parameters {
		prefix, index, ok := parseVarSetKey(key)
		if ok && (firstKey == "" || key < firstKey) {
			form, firstKey = varSetForm{prefix: prefix, indexRaw: index, valueRaw: raw}, key
		}
	}
	return form, firstKey != ""
}

// applyVarAdd is VarAdd: VarSet's forms, the value added to the variable
// (compiler_functions.go:2889-2898, varSetSub with add). An int variable
// adds the value truncated to an int first, as Ikemen GO compiles it.
func applyVarAdd(c *ResolvedController, runner, on *evaluator.Context) error {
	return applyVarAssign(c, runner, on, "VarAdd", true)
}

func applyVarAssign(c *ResolvedController, runner, on *evaluator.Context, name string, add bool) error {
	op, ok, err := evalVarAssign(c, runner, name, add)
	if err != nil || !ok {
		return err
	}
	if err := on.ApplyVarOp(op); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// applyParentVarAssign is ParentVarSet and ParentVarAdd (bytecode.go, VarSet's forms redirected to the parent): the
// variable is written in the parent of the fighter on. A player has no parent, nor a helper whose parent is gone:
// the value is read all the same and nothing is written (cnsVarSet, v1.0.0, char.go:8064-8080).
func applyParentVarAssign(name string, add bool) ResolvedActFunc {
	return func(c *ResolvedController, runner, on *evaluator.Context) error {
		op, ok, err := evalVarAssign(c, runner, name, add)
		if err != nil || !ok {
			return err
		}
		if !on.IsHelper || on.Parent == nil {
			return nil
		}
		return on.Parent.ApplyVarOp(op)
	}
}

// applyRootVarAssign is RootVarSet and RootVarAdd: VarSet's forms written to the root of the fighter on, the player a
// helper is of. A player has no root and nothing is written (char.go:8064-8080, 4881-4891).
func applyRootVarAssign(name string, add bool) ResolvedActFunc {
	return func(c *ResolvedController, runner, on *evaluator.Context) error {
		op, ok, err := evalVarAssign(c, runner, name, add)
		if err != nil || !ok {
			return err
		}
		if !on.IsHelper || on.Root == nil {
			return nil
		}
		if err := on.Root.ApplyVarOp(op); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		return nil
	}
}

// evalVarAssign evaluates a VarSet-family controller's variable, index and
// value; ok is false for a value without a variable, which does nothing.
func evalVarAssign(c *ResolvedController, ctx *evaluator.Context, name string, add bool) (evaluator.VarOp, bool, error) {
	assign := c.assign
	switch assign.kind {
	case assignValueOnly:
		// A value with no variable number: Ikemen GO warns and makes the
		// controller without an index or a value, which sets var(0) to 0 (adds 0)
		// when it runs (varSetOlderSub, compiler_functions.go:2671-2739, Run
		// bytecode.go:10335-10364, cnsVarSet; Hulk: "value = var(31) = 0").
		return evaluator.VarOp{Target: "var", Index: 0, Value: evaluator.IntValue(0), Add: add}, true, nil
	case assignMissingValue:
		return evaluator.VarOp{}, false, fmt.Errorf(`%s is missing its required "value" parameter`, name)
	case assignNothing, assignUnreadable:
		return evaluator.VarOp{}, false, fmt.Errorf("%s needs a variable: var(N), sysvar(N), fvar(N), sysfvar(N), or v/sysv/fv/sysfv and value", name)
	case assignBlankIndex:
		return evaluator.VarOp{}, false, fmt.Errorf("%s: Missing variable index", name)
	}
	idxVal, err := assign.index.eval(ctx)
	if err != nil {
		return evaluator.VarOp{}, false, fmt.Errorf("%s %s index %q: %w", name, assign.prefix, assign.indexRaw, err)
	}
	val, err := assign.value.eval(ctx)
	if err != nil {
		return evaluator.VarOp{}, false, fmt.Errorf("%s %s value %q: %w", name, assign.prefix, assign.valueRaw, err)
	}
	return evaluator.VarOp{Target: assign.prefix, Index: idxVal.Int(), Value: val, Add: add}, true, nil
}

// applyVarRangeSet is VarRangeSet (bytecode.go:12025-12050, char.go:
// 8424-8476): var(first..last) to value, or fvar(first..last) to fvalue;
// first defaults to 0 and last to 59, and a range with first < 0 or first >
// last sets nothing. Indices past the variables the fighter has are left
// out (Ikemen GO's variables are unbounded maps).
func applyVarRangeSet(c *ResolvedController, runner, on *evaluator.Context) error {
	first, _, err := c.evalParam(varRangeSetFirst, runner)
	if err != nil {
		return err
	}
	last, hasLast, err := c.evalParam(varRangeSetLast, runner)
	if err != nil {
		return err
	}
	if !hasLast {
		last = 59 // Ikemen GO's legacy default
	}
	value, isInt, err := c.evalParam(varRangeSetValue, runner)
	if err != nil {
		return err
	}
	target := "var"
	if !isInt {
		var isFloat bool
		value, isFloat, err = c.evalParam(varRangeSetFValue, runner)
		if err != nil {
			return err
		}
		if !isFloat {
			return fmt.Errorf("VarRangeSet value parameter not specified")
		}
		target = "fvar"
	}
	lo, hi := int(first), int(last)
	if lo < 0 || lo > hi {
		return nil
	}
	size := len(on.Vars)
	v := evaluator.IntValue(int(value))
	if target == "fvar" {
		size = len(on.FVars)
		v = evaluator.FloatValue(value)
	}
	for i := lo; i <= min(hi, size-1); i++ {
		if _, err := on.AssignVar(target, i, v); err != nil {
			return fmt.Errorf("VarRangeSet: %w", err)
		}
	}
	return nil
}

// applyPowerAdd adds the "value" parameter (an evaluated MUGEN trigger expression, positive or negative) to the power of
// the player of the fighter on (a helper's own), then clamps the result to [0, the player's PowerMax], as Ikemen GO's
// setPower does (powerAdd.Run, bytecode.go:10139-10160; char.go:8796-8816).
func applyPowerAdd(c *ResolvedController, runner, on *evaluator.Context) error {
	p := c.param(valueParamValue)
	if !p.present {
		return fmt.Errorf(`PowerAdd is missing its required "value" parameter`)
	}
	v, err := c.evalPart(p, 0, runner)
	if err != nil {
		return err
	}
	owner := on.Player()
	owner.Power = owner.ClampPower(owner.Power + v.Int())
	return nil
}

// playSndValue is a PlaySnd "value" parameter split once: its sound-file
// prefix (0, 'f', 's' or 'm', lower-cased, goFxPrefix) and its two "group,sample"
// half-expressions with the prefix removed.
type playSndValue struct {
	prefix byte
	halves [2]string
}

// goFxPrefix is the prefix byte of "GO 5300, 0", a sound of Ikemen GO's data/gofx/gofx.snd.
const goFxPrefix = 'g'

// playSndValueCache memoizes splitting a PlaySnd controller's raw "value"
// parameter into its prefix and two half-expressions, keyed by the raw
// string itself -- the same per-tick reparse-avoidance convention
// evaluator.Evaluate's own parseCache and zssexec's bodyCache already
// follow (see their doc comments): a controller's raw parameter text is
// loaded once per character and never changes for the life of a match, so
// re-splitting it on every tick a PlaySnd fires would reintroduce exactly
// the per-tick string/slice allocation those caches exist to avoid. A
// malformed value (missing comma) is deliberately not cached -- see
// splitPlaySndValue. Safe as a plain, unsynchronized map for the same
// single-threaded, no-goroutines reason those caches are.
var playSndValueCache = make(map[string]playSndValue)

// SplitPlaySndValue is splitPlaySndValue's two half-expressions for callers
// outside the package (the conformance harness inspects each half).
func SplitPlaySndValue(raw string) ([2]string, error) {
	value, err := splitPlaySndValue(raw)
	return value.halves, err
}

// splitPlaySndValue removes raw's sound-file prefix (see playSndPrefix) and
// splits the rest into its two "group,sample" half-expressions (trimmed of
// surrounding whitespace), reusing playSndValueCache on repeat calls with
// the same raw string. Returns a descriptive error, never cached, when raw
// has no comma to split on.
func splitPlaySndValue(raw string) (playSndValue, error) {
	if value, ok := playSndValueCache[raw]; ok {
		return value, nil
	}
	raw = strings.TrimSpace(raw)
	prefix, rest := playSndPrefix(raw)
	if hasGoFxPrefix(raw) {
		prefix, rest = goFxPrefix, raw[len("go"):]
	}
	// The group, then the sample, 0 when not given (Ikemen GO reads up to
	// two values, compiler_functions.go:357-365); a comma inside parentheses
	// or an interval belongs to its expression.
	parts := evaluator.SplitList(rest)
	if len(parts) == 0 || parts[0] == "" {
		return playSndValue{}, fmt.Errorf(`PlaySnd value %q must be "group,sample"`, raw)
	}
	sample := "0"
	if len(parts) > 1 && parts[1] != "" {
		sample = parts[1]
	}
	value := playSndValue{prefix: prefix, halves: [2]string{parts[0], sample}}
	playSndValueCache[raw] = value
	return value, nil
}

// playSndPrefix is Ikemen GO's CharCompiler.getDataPrefix (src/compiler.go:
// 6425-6476, commit 54d4148a, called with ffxDefault false by playSnd,
// src/compiler_functions.go:363): a value longer than one character that
// starts with F, S or M (any case) loses that letter when the letters right
// after it are none ("S5", "S $bank") or a known trigger ("Fvar(0)"), so
// "StateNo" stays an expression. Returns the lower-cased prefix, or 0, and
// the rest of value.
//
// shortcut: Ikemen GO also matches the prefixes of the extra fightfx files
// a fight.def or a character declares (sys.ffx); the engine loads none, so
// only F, S and M are recognized.
func playSndPrefix(value string) (byte, string) {
	if len(value) < 2 {
		return 0, value
	}
	prefix := value[0] | 0x20 // ASCII lower case
	if prefix != 'f' && prefix != 's' && prefix != 'm' {
		return 0, value
	}
	rest := value[1:]
	end := 0
	for end < len(rest) && isASCIILetter(rest[end]) {
		end++
	}
	if end > 0 {
		token := strings.ToLower(rest[:end])
		if !evaluator.IsKnownTrigger(token, false) && !evaluator.IsKnownTrigger(token, true) {
			return 0, value
		}
	}
	return prefix, rest
}

func isASCIILetter(b byte) bool {
	lower := b | 0x20
	return lower >= 'a' && lower <= 'z'
}

// applyPlaySnd applies a PlaySnd controller's effect: its "value" parameter
// ("group,sample", each half a MUGEN trigger expression, not necessarily a
// literal, optionally prefixed by F, S or M -- see playSndPrefix) is split
// and evaluated against ctx, and the resolved evaluator.SoundEvent is
// appended to ctx.Sounds -- engine only records which sample was triggered;
// it never decodes or plays the audio itself (see .vibe/decisions/017).
//
// The event carries every parameter Ikemen GO's playSnd.Run reads (v1.0.0,
// bytecode.go:5103-5183), how the sound plays in its Mix (playSndMix). It is a sound of the
// fighter on, of its player's file, on its channels, at its place.
func applyPlaySnd(ctrl cns.Controller, runner, on *evaluator.Context) error {
	raw, ok := ctrl.Parameters["value"]
	if !ok {
		return fmt.Errorf(`PlaySnd is missing its required "value" parameter`)
	}
	value, err := splitPlaySndValue(raw)
	if err != nil {
		return err
	}
	parts := value.halves

	groupVal, err := evaluator.EvaluateMut(parts[0], runner)
	if err != nil {
		return fmt.Errorf("PlaySnd value group %q: %w", parts[0], err)
	}
	sampleVal, err := evaluator.EvaluateMut(parts[1], runner)
	if err != nil {
		return fmt.Errorf("PlaySnd value sample %q: %w", parts[1], err)
	}
	event := evaluator.SoundEvent{Group: groupVal.Int(), Sample: sampleVal.Int(), Common: value.prefix == 'f', Channel: -1, From: on.HelperSerial,
		X: match.ToCommon(on.Position.X, on.Scl())}
	if expr, ok := ctrl.Parameters["channel"]; ok {
		channel, err := evaluator.EvaluateMut(expr, runner)
		if err != nil {
			return fmt.Errorf("PlaySnd channel %q: %w", expr, err)
		}
		event.Channel = channel.Int()
	}
	if expr, ok := ctrl.Parameters["lowpriority"]; ok {
		lowPriority, err := evaluator.EvaluateMut(expr, runner)
		if err != nil {
			return fmt.Errorf("PlaySnd lowpriority %q: %w", expr, err)
		}
		event.LowPriority = lowPriority.Bool()
	}
	mix, err := playSndMix(ctrl, runner, on, value.prefix != 0, event.Channel)
	if err != nil {
		return err
	}
	event.Mix, event.GoFx = mix, value.prefix == goFxPrefix
	// The M prefix reads sys.ffx["m"] (Ikemen GO src/char.go:6660), which
	// nothing sets at commit 54d4148a: no sound plays, so none is recorded.
	if value.prefix == 'm' {
		return nil
	}

	askSound(runner, on, event)
	return nil
}

// persistentValue is a controller's persistent as Ikemen GO compiles it
// (compiler.go:7319-7330): an integer read as Atoi, 1 when absent or above
// 128, and "only once" (MaxInt32) when 0 or below.
func persistentValue(raw string) int32 {
	if strings.TrimSpace(raw) == "" {
		return 1
	}
	n := ikemenAtoi(raw)
	if n > 128 {
		return 1
	}
	if n <= 0 {
		return math.MaxInt32
	}
	return n
}
