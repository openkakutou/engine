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
// cns.Controller (ApplyController's own switch below, and the root engine
// package's tick.go, which needs to recognize a HitDef controller to drive
// combat) -- a typo in one of two independently hardcoded literals would
// otherwise fail silently at runtime instead of at compile time.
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
	// ("changed to invalid state N (from state M)", char.go:6880-6887); nil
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

// ControllerHandler computes one non-state-changing controller type's
// effect on *ctx, in place. It must not keep ctx past its return: ctx is
// handlerCtx, reused by the next controller. ChangeState is deliberately
// not shaped as a ControllerHandler and is not registered through
// RegisterController: unlike every other controller type, it also needs the
// exists predicate to validate its target and it terminates Step's
// controller loop early, so it stays ApplyController's one direct,
// statically-dispatched special case.
type ControllerHandler func(ctrl cns.Controller, ctx *evaluator.Context) error

// controllerHandlers maps a lower-cased controller type name (excluding
// ChangeState, see ControllerHandler's doc comment) to the handler that
// applies its effect, each type registering itself through
// RegisterController from its own file's init -- growing this set is an
// addition to this registration, never a change to ApplyController's own
// code (unlike a switch statement, which would need a new case per type).
// Unsynchronized like this package's other package-level state: engine
// targets a single-threaded GOOS=js GOARCH=wasm build with no goroutines
// in the simulation loop.
var controllerHandlers = map[string]ControllerHandler{}

func init() {
	registerResolved(ControllerTypeVarSet, applyVarSet)
	registerResolved("VarAdd", applyVarAdd)
	registerResolved("ParentVarSet", applyParentVarAssign("ParentVarSet", false))
	registerResolved("ParentVarAdd", applyParentVarAssign("ParentVarAdd", true))
	registerResolved("RootVarSet", applyRootVarAssign("RootVarSet", false))
	registerResolved("RootVarAdd", applyRootVarAssign("RootVarAdd", true))
	registerResolved("VarRangeSet", applyVarRangeSet)
	registerResolved(ControllerTypePowerAdd, applyPowerAdd)
	RegisterController(ControllerTypePlaySnd, applyPlaySnd)
	RegisterController("MapSet", func(ctrl cns.Controller, ctx *evaluator.Context) error {
		return applyMapSet(ctrl, ctx, false)
	})
	RegisterController("MapAdd", func(ctrl cns.Controller, ctx *evaluator.Context) error {
		return applyMapSet(ctrl, ctx, true)
	})
}

// applyMapSet is MapSet (add false) or MapAdd (compiler_functions.go:4768-4900,
// char.go:9808-9852): the map is named by a map(name) key, a "map: map(name)
// := expr" value, or "map: name" with "value: expr" (see mapTarget); the name
// is lower-cased; MapAdd adds to the current value, 0 when unset.
// shortcut: indexed maps (map(name, index)) are not read, and the Parent,
// Root and Team variants report unsupported; upgrade when a character needs
// them.
func applyMapSet(ctrl cns.Controller, ctx *evaluator.Context, add bool) error {
	name, raw, err := mapTarget(ctrl)
	if err != nil {
		return err
	}
	v, err := evaluator.EvaluateMut(raw, ctx)
	if err != nil {
		return fmt.Errorf("%s value %q: %w", ctrl.Type, raw, err)
	}
	if add {
		v, err = evaluator.Add(ctx.MapValue(name), v)
		if err != nil {
			return err
		}
	}
	ctx.SetMap(name, v)
	return nil
}

// mapTarget returns the map name and value expression of a MapSet or MapAdd,
// read as mapSetSub does (compiler_functions.go:4785-4900): a single
// map(name) key first, then a "map" value written "map(name) := expr" (or
// "="), then "map: name" with "value: expr".
func mapTarget(ctrl cns.Controller) (name, raw string, err error) {
	var keys []string
	for k := range ctrl.Parameters {
		if strings.HasPrefix(k, "map(") && strings.HasSuffix(k, ")") {
			keys = append(keys, k)
		}
	}
	if len(keys) > 1 {
		return "", "", fmt.Errorf("%s can only set one map at a time", ctrl.Type)
	}
	if len(keys) == 1 {
		call, err := parseMapCall(keys[0])
		if err != nil {
			return "", "", fmt.Errorf("%s: %w", ctrl.Type, err)
		}
		return mapCallTarget(ctrl.Type, call, ctrl.Parameters[keys[0]])
	}
	param := ctrl.Parameters["map"]
	call, ok, err := mapAssignment(param)
	if err != nil {
		return "", "", fmt.Errorf("%s: %w", ctrl.Type, err)
	}
	if ok {
		return mapCallTarget(ctrl.Type, call, call.rest)
	}
	if repeated, found := mapNameRepeated(param); found {
		param = repeated
	}
	if strings.TrimSpace(ctrl.Parameters["index"]) != "" {
		return "", "", fmt.Errorf("%s: indexed map %q is not supported", ctrl.Type, strings.TrimSpace(param))
	}
	name = strings.Trim(strings.TrimSpace(param), `"`)
	if name == "" {
		return "", "", fmt.Errorf("%s needs a map name", ctrl.Type)
	}
	raw, ok = ctrl.Parameters["value"]
	if !ok {
		return "", "", fmt.Errorf("%s needs a value", ctrl.Type)
	}
	return name, raw, nil
}

// mapCallTarget checks a map(name) target and pairs its name with value.
func mapCallTarget(controllerType string, call mapCall, value string) (name, raw string, err error) {
	if call.index != "" {
		return "", "", fmt.Errorf("%s: indexed map %q is not supported", controllerType, call.name)
	}
	if call.name == "" {
		return "", "", fmt.Errorf("%s needs a map name", controllerType)
	}
	if strings.TrimSpace(value) == "" {
		return "", "", fmt.Errorf("%s needs a value", controllerType)
	}
	return call.name, value, nil
}

// RegisterController associates a controller type name (matched
// case-insensitively, matching real .cns files' inconsistent casing) with
// the handler that applies its effect. Called during package
// initialization for this package's own built-in types; also usable by
// any future non-state-changing controller type -- built into this
// package or, if ever needed, added from outside it -- without modifying
// ApplyController's code. Re-registering the same type name
// (case-insensitively) replaces its previous handler. Does not accept
// ChangeState; see ControllerHandler's doc comment.
func RegisterController(controllerType string, handler ControllerHandler) {
	controllerHandlers[strings.ToLower(controllerType)] = handler
}

// isStateChange reports whether a controller type (any case) changes the
// state: ChangeState, or SelfState, a ChangeState that also takes the
// fighter back to its own states from a custom state (bytecode.go
// selfState.Run, see applyChangeState).
func isStateChange(controllerType string) bool {
	return strings.EqualFold(controllerType, ControllerTypeChangeState) || strings.EqualFold(controllerType, "SelfState")
}

// IsSupportedController reports whether controllerType (case-insensitive)
// is ChangeState or a type registered through RegisterController.
func IsSupportedController(controllerType string) bool {
	t := strings.ToLower(controllerType)
	if isStateChange(t) {
		return true
	}
	_, ok := controllerHandlers[t]
	return ok
}

// ApplyController applies ctrl's effect to ctx, mutating it in place. It
// reports whether the effect was a state change (ChangeState), so the
// caller can stop processing further controllers for this call. exists
// reports whether a given state number is defined in whatever the caller is
// currently executing -- used only to validate a ChangeState target.
//
// ChangeState is handled directly (see ControllerHandler's doc comment);
// every other type dispatches through whatever handler was registered for
// ctrl.Type via RegisterController.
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
func ApplyController(ctrl cns.Controller, ctx *evaluator.Context, exists func(int) bool) (bool, error) {
	if isStateChange(ctrl.Type) {
		return true, applyChangeStateText(ctrl, ctx, exists)
	}
	working := &handlerCtx
	*working = *ctx
	changedState, err := applyController(ctrl, working, exists)
	if err != nil {
		return false, err
	}
	*ctx = *working
	return changedState, nil
}

// handlerCtx is the Context the controllers run on, for the length of one
// runState or ApplyController call (neither calls the other). A handler is
// reached through the registry's function value, and a pointer passed to
// one is conservatively treated as leaking: the Context of every caller
// would move to the heap, a Context-sized allocation per fighter and tick
// (.vibe/decisions/016 measured it). A package variable is on the heap
// already, so the pointer handed to the handlers is this one and the callers'
// Contexts stay where they are. Copying a Context in and out once per state
// run replaces the three copies per applied controller a by-value handler
// costs, which a state that changes hundreds of times in one tick cannot
// afford (backlog item 108).
// Unsynchronized, as the other package-level caches: the simulation is
// single-threaded.
var handlerCtx evaluator.Context

// appliedBuf is the buffer runState reports Effects.Applied in, kept between
// runs so that a run does not allocate its list: it is only valid until the
// next run, as Effects.Unsupported (decision 020).
var appliedBuf []int

// applyController is ApplyController on ctx itself; ctx must be handlerCtx.
func applyController(ctrl cns.Controller, ctx *evaluator.Context, exists func(int) bool) (bool, error) {
	if isStateChange(ctrl.Type) {
		return true, applyChangeStateText(ctrl, ctx, exists)
	}
	t := lowerType(ctrl.Type)
	handler, ok := controllerHandlers[t]
	if !ok {
		reportUnsupported(ctx, t)
		return false, nil
	}
	wasDestroyed := ctx.Destroyed
	if err := handler(ctrl, ctx); err != nil {
		return false, err
	}
	// DestroySelf ends the state's run like a state change (bytecode.go:6013).
	return ctx.Destroyed && !wasDestroyed, nil
}

// runsIkemenStates reports that the states ctx runs are of an Ikemen GO character (stWgi).
func runsIkemenStates(ctx *evaluator.Context) bool {
	if ctx.InOpponentStates {
		return ctx.P2.IkemenChar
	}
	return ctx.IkemenChar
}

// keepsCounters reports a hit pause of a MUGEN character's states, in which a change of state
// leaves the persistent counters as they are (char.go:6893-6908).
func keepsCounters(ctx *evaluator.Context) bool {
	return ctx.HitPauseTime > 0 && !runsIkemenStates(ctx)
}

// TurnOnChange turns a MUGEN character toward an opponent behind it as it
// changes state with control, standing or crouching, while the round state is
// 2 or less (changeStateEx, char.go:6966-6974); not one with an ikemenversion,
// whose states' version counts when it runs another's.
// shortcut: the opponent's noturntarget and the stage's autoturn switch are not
// read, as in the engine's own autoTurn.
func TurnOnChange(ctx *evaluator.Context) {
	ikemenStates := runsIkemenStates(ctx)
	grounded := ctx.StateType == 'S' || ctx.StateType == 'C'
	if ikemenStates || ctx.IsHelper || !ctx.Ctrl || !grounded || ctx.RoundState > 2 || !ctx.P2.Valid {
		return
	}
	if ctx.Asserted.Has("nofacep2") || ctx.Asserted.Has("noautoturn") {
		return
	}
	// The opponent is where it stands at this moment (rdDistX, char.go:9318-9322).
	turnToward(ctx, evaluator.DistX(ctx))
}

// TurnToP2 turns the fighter toward an opponent behind it, showing the turn
// animation (5 standing, 6 crouching) when it has it (autoTurn,
// char.go:6731-6745). It is the turn of the commands, which run before any
// fighter acts: the opponent is where the tick began.
func TurnToP2(ctx *evaluator.Context) {
	turnToward(ctx, evaluator.DistXAtTickStart(ctx))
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
		ctx.Anim, ctx.AnimElapsed = turnAnim, 0
	}
	ctx.Facing = ctx.Facing.Opposite()
}

func applyChangeState(c *ResolvedController, ctx *evaluator.Context, exists func(int) bool) error {
	// SelfState goes back to the fighter's own states and animations from a
	// custom state (bytecode.go selfState).
	if strings.EqualFold(c.typ, "SelfState") {
		ctx.InOpponentStates = false
	}
	value := c.param(changeStateValue)
	if !value.present {
		return fmt.Errorf(`ChangeState is missing its required "value" parameter`)
	}
	v, err := value.parts[0].expr.eval(ctx)
	if err != nil {
		return fmt.Errorf("ChangeState value %q: %w", value.raw, err)
	}
	target := v.Int()
	// A negative target warns and goes to state 0 (stateChange1, Max(0, no),
	// char.go:6812, 6855-6860).
	if target < 0 {
		ctx.Warnings = append(ctx.Warnings, "attempted to change to negative state")
		target = 0
	}
	// A target the character does not have is not an error: Ikemen GO warns
	// and enters an empty state (changeStateEx, char.go:6880-6887); the
	// caller enters it with unchanged types and physics.
	if !exists(target) {
		ctx.Warnings = append(ctx.Warnings, fmt.Sprintf("changed to invalid state %d (from state %d)", target, ctx.StateNo))
	}
	TurnOnChange(ctx)
	// Ikemen GO changeStateEx (char.go:6976-6983): an "anim" other than -1
	// restarts that animation and a non-negative "ctrl" sets the control,
	// both before the new state's header runs.
	anim, hasAnim, err := evalAnim(c, ctx)
	if err != nil {
		return err
	}
	if hasAnim && int(anim) != -1 {
		ctx.Anim = int(anim)
		if ctx.Anim < 0 && ctx.Anim != invisibleAnim {
			ctx.Anim = 0
		}
		ctx.AnimElapsed = 0
	}
	ctrlValue, hasCtrl, err := c.evalParam(changeStateCtrl, ctx)
	if err != nil {
		return err
	}
	if hasCtrl && ctrlValue >= 0 {
		ctx.Ctrl = ctrlValue != 0
	}

	ctx.PrevStateNo = ctx.StateNo
	ctx.StateNo = target
	ctx.Time = 0
	ctx.StateChanged = true
	// Ikemen GO zeroes the persistent(N) counters on every state entry (char.go:6896-6903),
	// but for a MUGEN character's change in a hit pause: once that pause is over.
	// shortcut: a change to another state zeroes them at once; Ikemen GO leaves the new state's
	// controllers those of the old one at the same places.
	if !keepsCounters(ctx) || ctx.PrevStateNo != target {
		ctx.Persistent = [evaluator.MaxPersistent]int32{}
	}
	return nil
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
func applyChangeStateText(ctrl cns.Controller, ctx *evaluator.Context, exists func(int) bool) error {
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
func applyVarSet(c *ResolvedController, ctx *evaluator.Context) error {
	return applyVarAssign(c, ctx, "VarSet", false)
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
func applyVarAdd(c *ResolvedController, ctx *evaluator.Context) error {
	return applyVarAssign(c, ctx, "VarAdd", true)
}

func applyVarAssign(c *ResolvedController, ctx *evaluator.Context, name string, add bool) error {
	op, ok, err := evalVarAssign(c, ctx, name, add)
	if err != nil || !ok {
		return err
	}
	if err := ApplyVarOp(ctx, op); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// applyParentVarAssign is ParentVarSet and ParentVarAdd (bytecode.go,
// VarSet's forms redirected to the parent): a helper's write to its
// parent's variable, evaluated in the helper and applied by the engine to
// the parent. A player has no parent: Ikemen GO warns and does nothing.
func applyParentVarAssign(name string, add bool) ResolvedHandler {
	return func(c *ResolvedController, ctx *evaluator.Context) error {
		if !ctx.IsHelper {
			return nil
		}
		op, ok, err := evalVarAssign(c, ctx, name, add)
		if err != nil || !ok {
			return err
		}
		ctx.ParentVarOps = append(ctx.ParentVarOps, op)
		// The write is at once for the helper's own reads too (Ikemen GO writes
		// the parent's variable as the controller runs): the snapshots of its
		// parent, and of its root when that is the parent, take it.
		if !ctx.Parent.Valid {
			return nil
		}
		writeToSnapshot(&ctx.Parent, op)
		if !ctx.Parent.IsHelper {
			writeToSnapshot(&ctx.Root, op)
		}
		return nil
	}
}

// applyRootVarAssign is RootVarSet and RootVarAdd: VarSet's forms written to the
// root, the player. A player is its own root; a helper's write is made by the
// engine on the player (RootVarOps) and is at once in the snapshots it reads.
func applyRootVarAssign(name string, add bool) ResolvedHandler {
	return func(c *ResolvedController, ctx *evaluator.Context) error {
		op, ok, err := evalVarAssign(c, ctx, name, add)
		if err != nil || !ok {
			return err
		}
		if !ctx.IsHelper {
			if err := ApplyVarOp(ctx, op); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			return nil
		}
		ctx.RootVarOps = append(ctx.RootVarOps, op)
		if ctx.Root.Valid {
			writeToSnapshot(&ctx.Root, op)
		}
		return nil
	}
}

// writeToSnapshot writes op to the variables a snapshot of a fighter carries.
// The write the engine makes to the fighter itself reports an index out of
// range; here there is nothing to report.
func writeToSnapshot(o *evaluator.Opponent, op evaluator.VarOp) {
	vars := evaluator.Context{Vars: o.Vars, FVars: o.FVars, SysVars: o.SysVars}
	if err := ApplyVarOp(&vars, op); err != nil {
		return
	}
	o.Vars, o.FVars, o.SysVars = vars.Vars, vars.FVars, vars.SysVars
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

// ApplyVarOp writes op to ctx's variable: set, or added to its current
// value, an int variable adding the value truncated first.
func ApplyVarOp(ctx *evaluator.Context, op evaluator.VarOp) error {
	val := op.Value
	if op.Add {
		cur, err := ctx.VarValue(op.Target, op.Index)
		if err != nil {
			return err
		}
		if cur.Kind == evaluator.KindInt {
			val = evaluator.IntValue(val.Int())
		}
		if val, err = evaluator.Add(cur, val); err != nil {
			return err
		}
	}
	_, err := ctx.AssignVar(op.Target, op.Index, val)
	return err
}

// applyVarRangeSet is VarRangeSet (bytecode.go:12025-12050, char.go:
// 8424-8476): var(first..last) to value, or fvar(first..last) to fvalue;
// first defaults to 0 and last to 59, and a range with first < 0 or first >
// last sets nothing. Indices past the variables the fighter has are left
// out (Ikemen GO's variables are unbounded maps).
func applyVarRangeSet(c *ResolvedController, ctx *evaluator.Context) error {
	first, _, err := c.evalParam(varRangeSetFirst, ctx)
	if err != nil {
		return err
	}
	last, hasLast, err := c.evalParam(varRangeSetLast, ctx)
	if err != nil {
		return err
	}
	if !hasLast {
		last = 59 // Ikemen GO's legacy default
	}
	value, isInt, err := c.evalParam(varRangeSetValue, ctx)
	if err != nil {
		return err
	}
	target := "var"
	if !isInt {
		var isFloat bool
		value, isFloat, err = c.evalParam(varRangeSetFValue, ctx)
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
	size := len(ctx.Vars)
	v := evaluator.IntValue(int(value))
	if target == "fvar" {
		size = len(ctx.FVars)
		v = evaluator.FloatValue(value)
	}
	for i := lo; i <= min(hi, size-1); i++ {
		if _, err := ctx.AssignVar(target, i, v); err != nil {
			return fmt.Errorf("VarRangeSet: %w", err)
		}
	}
	return nil
}

// applyPowerAdd applies a PowerAdd controller's effect to ctx: its "value"
// parameter (an evaluated MUGEN trigger expression, positive or negative)
// is added to ctx.Power, then the result is clamped to [0, the fighter's
// PowerMax], as Ikemen GO's setPower does (char.go:9019-9029).
func applyPowerAdd(c *ResolvedController, ctx *evaluator.Context) error {
	p := c.param(valueParamValue)
	if !p.present {
		return fmt.Errorf(`PowerAdd is missing its required "value" parameter`)
	}
	v, err := c.evalPart(p, 0, ctx)
	if err != nil {
		return err
	}

	ctx.Power = min(max(ctx.Power+v.Int(), 0), ctx.PowerMax())
	return nil
}

// playSndValue is a PlaySnd "value" parameter split once: its sound-file
// prefix (0, 'f', 's' or 'm', lower-cased) and its two "group,sample"
// half-expressions with the prefix removed.
type playSndValue struct {
	prefix byte
	halves [2]string
}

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
	prefix, rest := playSndPrefix(strings.TrimSpace(raw))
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
// Of the parameters Ikemen GO's playSnd.Run reads (src/bytecode.go:
// 5671-5717), the event carries channel and lowpriority, which decide
// whether the sound stops the one playing on its channel. Ignored for now:
// redirectid, pan, abspan, volume, volumescale, freqmul, loop, priority,
// loopstart, loopend, startposition, loopcount, stopongethit,
// stoponchangestate.
func applyPlaySnd(ctrl cns.Controller, ctx *evaluator.Context) error {
	raw, ok := ctrl.Parameters["value"]
	if !ok {
		return fmt.Errorf(`PlaySnd is missing its required "value" parameter`)
	}
	value, err := splitPlaySndValue(raw)
	if err != nil {
		return err
	}
	parts := value.halves

	groupVal, err := evaluator.EvaluateMut(parts[0], ctx)
	if err != nil {
		return fmt.Errorf("PlaySnd value group %q: %w", parts[0], err)
	}
	sampleVal, err := evaluator.EvaluateMut(parts[1], ctx)
	if err != nil {
		return fmt.Errorf("PlaySnd value sample %q: %w", parts[1], err)
	}
	event := evaluator.SoundEvent{Group: groupVal.Int(), Sample: sampleVal.Int(), Common: value.prefix == 'f', Channel: -1}
	if expr, ok := ctrl.Parameters["channel"]; ok {
		channel, err := evaluator.EvaluateMut(expr, ctx)
		if err != nil {
			return fmt.Errorf("PlaySnd channel %q: %w", expr, err)
		}
		event.Channel = channel.Int()
	}
	if expr, ok := ctrl.Parameters["lowpriority"]; ok {
		lowPriority, err := evaluator.EvaluateMut(expr, ctx)
		if err != nil {
			return fmt.Errorf("PlaySnd lowpriority %q: %w", expr, err)
		}
		event.LowPriority = lowPriority.Bool()
	}
	// The M prefix reads sys.ffx["m"] (Ikemen GO src/char.go:6660), which
	// nothing sets at commit 54d4148a: no sound plays, so none is recorded.
	if value.prefix == 'm' {
		return nil
	}

	ctx.Sounds = append(ctx.Sounds, event)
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
