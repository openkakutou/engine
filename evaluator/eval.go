// Package evaluator parses and evaluates MUGEN CNS trigger/parameter
// expressions — the strings character/cns's Controller deliberately leaves
// unevaluated (Controller.Triggers []string, Controller.Parameters
// map[string]string; see that package's decision 011). It supports Ikemen
// GO's operators (comparisons and intervals, logical, bitwise, arithmetic
// and **; see Parse), and a growing set of built-in trigger names and
// functions: var(), sysvar(), IfElse(), Cond(), Time, StateNo, Anim, AnimTime,
// Command, Ctrl, HitShakeOver, HitOver and GetHitVar(). Later engine items are expected to extend the
// built-in set incrementally as they need more of MUGEN's trigger
// vocabulary — this package deliberately does not attempt to implement it
// exhaustively up front.
package evaluator

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"math/bits"
	"strings"

	"github.com/openkakutou/engine/v2/match"
)

// Kind classifies a Value the same way MUGEN's own loosely-typed triggers
// do: a trigger result is fundamentally always a number, but callers often
// care whether it originated as a boolean, integer, or float expression.
type Kind int

const (
	// KindBool is the result of a comparison or logical operator.
	KindBool Kind = iota
	// KindInt is the result of an integer literal or arithmetic between
	// two integer-kinded operands.
	KindInt
	// KindFloat is the result of a float literal, or arithmetic where
	// either operand was float-kinded.
	KindFloat
)

// Value is a MUGEN-style trigger result. Every Kind stores its value in
// Number (a boolean as 1 or 0); Bool, Float, and Int expose it as whichever
// Go type the caller needs, matching MUGEN's own loose typing rules (e.g.
// true = 1, 3 = 3.0 both compare equal).
type Value struct {
	Kind   Kind
	Number float64
}

// Bool reports Number != 0 — MUGEN's rule for treating any numeric value
// as a boolean.
func (v Value) Bool() bool { return v.Number != 0 }

// Float returns Number as a float64.
func (v Value) Float() float64 { return v.Number }

// Int returns Number truncated to an int.
func (v Value) Int() int { return int(v.Number) }

func boolValue(b bool) Value {
	if b {
		return Value{Kind: KindBool, Number: 1}
	}
	return Value{Kind: KindBool, Number: 0}
}

func intValue(n float64) Value { return Value{Kind: KindInt, Number: n} }

// floatValue is a float as Ikemen GO holds it, a float32 (BytecodeFloat,
// SetF, bytecode.go:1396-1430): every operation rounds its result to one.
func floatValue(n float64) Value { return Value{Kind: KindFloat, Number: float64(float32(n))} }

// parseCache memoizes Parse by source string, so Evaluate's repeated calls
// with the same expr (e.g. a controller's trigger checked every simulation
// tick, across statemachine.Step/zssexec.Step calls) reuse the already-
// built Expression instead of re-lexing/re-parsing it from scratch each
// time -- CNS/`.zss` trigger and parameter strings are loaded once per
// character and never change for the life of a match, so the set of
// distinct keys stays bounded by the loaded character data, not by tick
// count. Safe as a plain, unsynchronized map: this engine targets a
// single-threaded GOOS=js GOARCH=wasm build with no goroutines anywhere in
// the simulation loop (see .vibe/decisions/009-011).
var parseCache = make(map[string]*Expression)

// Evaluate is a convenience that parses expr (reusing a cached parse if
// expr has been seen before -- see parseCache) and evaluates it against
// ctx in one call. Prefer Parse followed by repeated Expression.Eval calls
// when the caller already holds on to the same *Expression across calls;
// Evaluate itself now also avoids the repeated-parse cost via parseCache.
func Evaluate(expr string, ctx Context) (Value, error) {
	e, err := cachedParse(expr)
	if err != nil {
		return Value{}, err
	}
	return e.Eval(ctx)
}

// EvaluateMut is Evaluate through EvalMut: it may advance ctx.RandSeed. A
// ctx with ZSS set evaluates as EvaluateMutShortCircuit does.
func EvaluateMut(expr string, ctx *Context) (Value, error) {
	if ctx.ZSS {
		return EvaluateMutShortCircuit(expr, ctx)
	}
	e, err := cachedParse(expr)
	if err != nil {
		return Value{}, err
	}
	return e.EvalMut(ctx)
}

// shortCircuitParseCache is parseCache for ParseShortCircuit.
var shortCircuitParseCache = make(map[string]*Expression)

// EvaluateMutShortCircuit is EvaluateMut for a .zss expression, parsed by
// ParseShortCircuit.
func EvaluateMutShortCircuit(expr string, ctx *Context) (Value, error) {
	e, ok := shortCircuitParseCache[expr]
	if !ok {
		var err error
		if e, err = ParseShortCircuit(expr); err != nil {
			return Value{}, err
		}
		shortCircuitParseCache[expr] = e
	}
	return e.EvalMut(ctx)
}

// cachedParse is Parse behind parseCache.
func cachedParse(expr string) (*Expression, error) {
	e, ok := parseCache[expr]
	if ok {
		return e, nil
	}
	e, err := Parse(expr)
	if err != nil {
		return nil, err
	}
	parseCache[expr] = e
	return e, nil
}

// UnknownTriggerError reports a trigger identifier (Call false) or
// function-style trigger (Call true) the evaluator does not implement. Name
// is lower-cased, as the evaluator matches it.
type UnknownTriggerError struct {
	Name string
	Call bool
}

func (e *UnknownTriggerError) Error() string {
	if e.Call {
		return fmt.Sprintf("evaluator: unknown trigger function %q", e.Name)
	}
	return fmt.Sprintf("evaluator: unknown trigger %q", e.Name)
}

// TriggerName is one trigger identifier or function name used by an
// expression, lower-cased.
type TriggerName struct {
	Name string
	Call bool
}

// TriggerNames returns every trigger identifier and function name expr
// uses, in first-appearance order without duplicates. Quoted strings and
// the GetHitVar argument (a variable name read as written) are not
// trigger names. A parse error is returned as is.
func TriggerNames(expr string) ([]TriggerName, error) {
	e, err := cachedParse(expr)
	if err != nil {
		return nil, err
	}
	var names []TriggerName
	seen := make(map[TriggerName]bool)
	collectTriggerNames(e.root, &names, seen)
	return names, nil
}

func collectTriggerNames(n node, names *[]TriggerName, seen map[TriggerName]bool) {
	add := func(t TriggerName) {
		if !seen[t] {
			seen[t] = true
			*names = append(*names, t)
		}
	}
	switch tn := n.(type) {
	case identifierNode:
		add(TriggerName{Name: tn.name})
	case callNode:
		add(TriggerName{Name: tn.name, Call: true})
		if tn.name == "const" || tn.name == "map" || tn.name == "mugenversion" || tn.name == "gameoption" || tn.name == "gamevar" {
			return // its argument is a name, not a trigger
		}
		if tn.name == "gethitvar" {
			// One entry per variable, named "gethitvar(<var>)", so a variable
			// evalGetHitVar does not handle can be reported by IsKnownTrigger.
			if len(tn.args) == 1 {
				if id, ok := tn.args[0].(identifierNode); ok {
					add(TriggerName{Name: "gethitvar(" + id.name + ")"})
				}
			}
			return
		}
		for _, arg := range tn.args {
			collectTriggerNames(arg, names, seen)
		}
	case animElemNode:
		add(TriggerName{Name: "animelem"})
		collectTriggerNames(tn.value, names, seen)
	case redirectNode:
		if tn.arg != nil {
			collectTriggerNames(tn.arg, names, seen)
		}
		collectTriggerNames(tn.inner, names, seen)
	case hitDefAttrNode:
		add(TriggerName{Name: "hitdefattr"})
	case intervalNode:
		collectTriggerNames(tn.value, names, seen)
		collectTriggerNames(tn.lo, names, seen)
		collectTriggerNames(tn.hi, names, seen)
	case unaryNode:
		collectTriggerNames(tn.operand, names, seen)
	case assignNode:
		if tn.target != "map" { // a map's index is its name
			collectTriggerNames(tn.index, names, seen)
		}
		collectTriggerNames(tn.value, names, seen)
	case componentNode:
		add(TriggerName{Name: tn.name})
	case binaryNode:
		if trigger, _, ok := typeComparison(tn); ok {
			add(TriggerName{Name: trigger})
			return
		}
		collectTriggerNames(tn.left, names, seen)
		collectTriggerNames(tn.right, names, seen)
	}
}

// IsKnownTrigger reports whether the evaluator implements the trigger
// identifier (call false) or function (call true) called name, by probing
// evalIdentifier/evalCall: only an UnknownTriggerError means unknown.
//
// A "gethitvar(<var>)" name (as TriggerNames yields, call false) is probed
// through evalGetHitVar: known when it handles the variable.
func IsKnownTrigger(name string, call bool) bool {
	var err error
	probe := &Context{}
	if variable, ok := strings.CutPrefix(name, "gethitvar("); ok && !call {
		variable = strings.TrimSuffix(variable, ")")
		_, err = evalGetHitVar(callNode{name: "gethitvar", args: []node{identifierNode{name: variable}}}, probe)
		var unknown *unknownGetHitVarError
		return !errors.As(err, &unknown)
	}
	if call {
		_, err = evalCall(callNode{name: name}, probe)
	} else {
		_, err = evalIdentifier(name, probe)
	}
	var ute *UnknownTriggerError
	return !errors.As(err, &ute)
}

// Eval evaluates the parsed expression against ctx, returning MUGEN's
// loosely-typed result. It returns a descriptive error — never a panic —
// when the expression references an unsupported/unknown trigger name or
// function, uses a value in an unsupported way (e.g. a bare string
// literal), or hits a runtime error such as an out-of-range var() index.
func (e *Expression) Eval(ctx Context) (Value, error) {
	if e.hasAssign {
		return Value{}, errAssignNeedsMut
	}
	return evalNode(e.root, &ctx)
}

// EvalMut is Eval for a caller that keeps ctx: evaluating Random advances
// ctx.RandSeed, as Ikemen GO's shared generator advances on every draw, so
// the caller threads the seed on by passing the same ctx to the next call.
// Eval works on a copy and leaves the caller's seed untouched.
func (e *Expression) EvalMut(ctx *Context) (Value, error) {
	return evalNode(e.root, ctx)
}

func evalNode(n node, ctx *Context) (Value, error) {
	switch tn := n.(type) {
	case numberNode:
		if tn.isFloat {
			return floatValue(tn.value), nil
		}
		return intValue(tn.value), nil

	case stringNode:
		return Value{}, fmt.Errorf("evaluator: string literal %q cannot be evaluated outside of a Command comparison", tn.value)

	case identifierNode:
		return evalIdentifier(tn.name, ctx)

	case callNode:
		return evalCall(tn, ctx)

	case assignNode:
		return evalAssign(tn, ctx)

	case localNode:
		return evalLocal(tn.name, ctx)

	case animElemNode:
		return evalAnimElem(tn, ctx)

	case oldTimeNode:
		return evalOldTime(tn, ctx)

	case teamModeNode:
		// bytecode.go:2722-2734, compiler.go:4229-4255; an unknown mode is
		// false.
		mode, known := teamModes[tn.mode]
		return boolValue(known && (mode == ctx.teamMode()) != tn.not), nil

	case intervalNode:
		return evalInterval(tn, ctx)

	case redirectNode:
		return evalRedirect(tn, ctx)

	case hitDefAttrNode:
		return evalHitDefAttr(tn, ctx), nil

	case componentNode:
		return evalComponent(tn, ctx)

	case unaryNode:
		return evalUnary(tn, ctx)

	case binaryNode:
		return evalBinary(tn, ctx)

	default:
		return Value{}, fmt.Errorf("evaluator: internal error: unhandled node type %T", n)
	}
}

func evalIdentifier(name string, ctx *Context) (Value, error) {
	switch name {
	case "time", "statetime":
		// StateTime is Time (compiler.go:4261).
		return intValue(float64(ctx.Time)), nil
	case "stateno":
		return intValue(float64(ctx.StateNo)), nil
	case "anim":
		return intValue(float64(ctx.Anim)), nil
	case "animtime":
		return intValue(float64(animTime(ctx))), nil
	case "animelem":
		return Value{}, fmt.Errorf("evaluator: AnimElem must be compared to an element number, e.g. AnimElem = 3")
	case "ctrl":
		// Ctrl is false on standby (char.go:5750-5753).
		return boolValue(ctx.Ctrl && !ctx.Standby), nil
	case "incustomstate":
		// Ikemen GO: the fighter runs another player's states (a throw's
		// custom state).
		return boolValue(ctx.InOpponentStates), nil
	case "inrunstate":
		// shortcut: the RunState controller is not implemented, so no state
		// is ever run by it.
		return boolValue(false), nil
	case "hitshakeover":
		return boolValue(ctx.GetHit.HitShakeTime <= 0), nil
	case "hitover":
		return boolValue(!ctx.GetHit.Active || ctx.GetHit.HitTime < 0), nil
	case "command":
		return Value{}, fmt.Errorf(`evaluator: Command must be compared to a quoted command name, e.g. Command = "holdback"`)
	case "statetype", "movetype", "p2statetype", "p2movetype":
		return Value{}, fmt.Errorf("evaluator: %s must be compared to a state letter, e.g. StateType = S", name)
	case "hitdefattr":
		return Value{}, fmt.Errorf("evaluator: HitDefAttr must be compared to an attribute, e.g. HitDefAttr = SCA, NA")
	default:
		if axisTriggers[name] {
			return Value{}, fmt.Errorf("evaluator: %s needs an axis, e.g. %s X", name, name)
		}
		if v, ok, err := evalFighterTrigger(name, ctx); ok {
			return v, err
		}
		return Value{}, &UnknownTriggerError{Name: name}
	}
}

func evalCall(n callNode, ctx *Context) (Value, error) {
	switch n.name {
	case "var":
		return evalIndexedVar(n, ctx, "var", ctx.Vars[:])
	case "sysvar":
		return evalIndexedVar(n, ctx, "sysvar", ctx.SysVars[:])
	case "fvar":
		return evalIndexedFloatVar(n, ctx, "fvar", ctx.FVars[:])
	case "sysfvar":
		return evalIndexedFloatVar(n, ctx, "sysfvar", ctx.SysFVars[:])
	case "const":
		return evalConst(n, ctx)
	case "map":
		return evalMap(n, ctx)
	case "mugenversion":
		// compiler.go:5370-5384, bytecode.go:3887-3892.
		if len(n.args) == 1 {
			if id, ok := n.args[0].(identifierNode); ok {
				switch id.name {
				case "major":
					return intValue(float64(ctx.MugenVersion[0])), nil
				case "minor":
					return intValue(float64(ctx.MugenVersion[1])), nil
				}
			}
		}
		return Value{}, fmt.Errorf("evaluator: MugenVersion() expects major or minor")
	case "jugglepoints":
		// char.go:5933-5946: the juggle points left on target id, the
		// maximum data.airjuggle when id is not a target.
		// shortcut: the engine does not spend juggle points yet, so the
		// maximum is returned for a target too.
		if len(n.args) != 1 {
			return Value{}, fmt.Errorf("evaluator: JugglePoints() expects 1 argument, got %d", len(n.args))
		}
		if _, err := evalNode(n.args[0], ctx); err != nil {
			return Value{}, err
		}
		return intValue(ctx.Consts.Lookup("data.airjuggle").Number), nil
	case "gethitvar":
		return evalGetHitVar(n, ctx)
	case "ifelse":
		if len(n.args) != 3 {
			return Value{}, fmt.Errorf("evaluator: IfElse() expects 3 arguments, got %d", len(n.args))
		}
		// All three arguments are evaluated, in order, before one is chosen,
		// as Ikemen GO compiles IfElse (compiler.go:1852-1886): a Random in
		// the branch not taken still draws.
		cond, err := evalNode(n.args[0], ctx)
		if err != nil {
			return Value{}, err
		}
		then, err := evalNode(n.args[1], ctx)
		if err != nil {
			return Value{}, err
		}
		otherwise, err := evalNode(n.args[2], ctx)
		if err != nil {
			return Value{}, err
		}
		if cond.Bool() {
			return then, nil
		}
		return otherwise, nil
	case "cond":
		return evalCond(n, ctx)
	default:
		if v, ok, err := evalFighterCall(n, ctx); ok {
			return v, err
		}
		return Value{}, &UnknownTriggerError{Name: n.name, Call: true}
	}
}

// unknownGetHitVarError is evalGetHitVar's rejection of a variable it does
// not handle; IsKnownTrigger recognizes it by type.
type unknownGetHitVarError struct{ name string }

func (e *unknownGetHitVarError) Error() string {
	return fmt.Sprintf("evaluator: GetHitVar: unknown variable %q", e.name)
}

// evalGetHitVar reads GetHitVar(name). Like Command, its argument is a name
// read as written, never evaluated; an unknown name is an error rather than
// a silent 0.
func evalGetHitVar(n callNode, ctx *Context) (Value, error) {
	if len(n.args) != 1 {
		return Value{}, fmt.Errorf("evaluator: GetHitVar() expects 1 argument, got %d", len(n.args))
	}
	id, ok := n.args[0].(identifierNode)
	if !ok {
		return Value{}, fmt.Errorf("evaluator: GetHitVar() expects a variable name")
	}
	g := ctx.GetHit
	switch id.name {
	case "hittime":
		return intValue(float64(g.HitTime)), nil
	case "slidetime":
		return intValue(float64(g.SlideTime)), nil
	case "hitshaketime":
		return intValue(float64(g.HitShakeTime)), nil
	case "animtype":
		return intValue(float64(g.AnimType)), nil
	case "groundtype":
		return intValue(float64(g.GroundType)), nil
	case "airtype":
		return intValue(float64(g.AirType)), nil
	case "ctrltime":
		return intValue(float64(g.CtrlTime)), nil
	case "yvel":
		return floatValue(ctx.toReader(g.Yvel)), nil
	case "yaccel":
		return floatValue(ctx.toReader(g.Yaccel)), nil
	case "fall":
		return boolValue(g.Fall), nil
	case "fall.yvel":
		return floatValue(ctx.toReader(g.FallYvel)), nil
	case "fall.recover":
		return boolValue(g.FallRecover), nil
	case "fall.recovertime":
		return intValue(float64(g.FallRecoverTime)), nil
	case "fall.time":
		return intValue(float64(g.FallTime)), nil
	case "fallcount":
		return intValue(float64(g.FallCount)), nil
	case "hitcount":
		return intValue(float64(g.HitCount)), nil
	case "damage":
		return intValue(float64(g.Damage)), nil
	case "xvel":
		// bytecode.go:3491-3492: ghv.xvel, the knock-back away from the
		// attacker as the engine keeps it (char.go:11719-11778).
		return floatValue(ctx.toReader(g.Xvel)), nil
	case "fall.xvel":
		if !g.HasFallXvel {
			return floatValue(g.FallXvel), nil
		}
		return floatValue(ctx.toReader(g.FallXvel)), nil
	case "fall.damage":
		return intValue(float64(g.FallDamage)), nil
	case "fall.kill":
		return boolValue(g.FallKill), nil
	case "fall.envshake.time":
		return intValue(float64(g.FallEnvShake.Time)), nil
	case "fall.envshake.freq":
		return floatValue(g.FallEnvShake.Freq), nil
	case "fall.envshake.ampl":
		return intValue(float64(g.FallEnvShake.Ampl)), nil
	case "fall.envshake.phase":
		return floatValue(g.FallEnvShake.Phase), nil
	case "recovertime", "down.recovertime":
		return intValue(float64(g.DownRecoverTime)), nil
	case "hitid", "chainid":
		return intValue(float64(max(g.HitID, 0))), nil
	case "teamside":
		return intValue(float64(g.TeamSide - 1)), nil
	case "guarded":
		return boolValue(g.Guarded), nil
	case "isbound":
		// bytecode.go:3511: bound by the opponent's TargetBind.
		return boolValue(g.Bind.Held), nil
	case "keepstate":
		// shortcut: the HitDef parameter keepstate is not modelled, so no hit
		// keeps the defender's state.
		return boolValue(false), nil
	case "xaccel", "zaccel":
		// shortcut: a HitDef's own hit acceleration is not modelled; the
		// default, 0, is what data/system.zss:11 adds to the velocity.
		return floatValue(0), nil
	default:
		return Value{}, &unknownGetHitVarError{name: id.name}
	}
}

// evalVarIndex evaluates the single index argument of var(N), fvar(N) and
// their system forms.
func evalVarIndex(n callNode, ctx *Context, fnName string) (int, error) {
	if len(n.args) != 1 {
		return 0, fmt.Errorf("evaluator: %s() expects 1 argument, got %d", fnName, len(n.args))
	}
	idxVal, err := evalNode(n.args[0], ctx)
	if err != nil {
		return 0, err
	}
	return idxVal.Int(), nil
}

func evalIndexedVar(n callNode, ctx *Context, fnName string, _ []int) (Value, error) {
	idx, err := evalVarIndex(n, ctx, fnName)
	if err != nil {
		return Value{}, err
	}
	return ctx.VarValue(fnName, idx)
}

func evalIndexedFloatVar(n callNode, ctx *Context, fnName string, _ []float32) (Value, error) {
	idx, err := evalVarIndex(n, ctx, fnName)
	if err != nil {
		return Value{}, err
	}
	return ctx.VarValue(fnName, idx)
}

var errAssignNeedsMut = errors.New("evaluator: an expression with := needs EvalMut/EvaluateMut: Eval works on a copy and would drop the write")

// VarValue reads var, sysvar, fvar or sysfvar idx. Ikemen GO keeps its
// variables in maps (char.go:8233-8245, cnsvar): an index past the
// fixed slots reads the overflow map, 0 when never set, and a negative one
// reads 0.
func (c *Context) VarValue(target string, idx int) (Value, error) {
	isFloat := target == "fvar" || target == "sysfvar"
	if !isFloat && target != "var" && target != "sysvar" {
		return Value{}, fmt.Errorf("evaluator: unknown variable kind %q", target)
	}
	n, ok := c.slotRead(target, idx)
	if !ok {
		n = c.ExtraVars[extraVarKey{target, idx}]
	}
	if isFloat {
		return floatValue(n), nil
	}
	return intValue(n), nil
}

// slotRead is the fixed slot target idx, false outside them.
func (c *Context) slotRead(target string, idx int) (float64, bool) {
	if idx < 0 {
		return 0, true
	}
	switch target {
	case "var":
		if idx < len(c.Vars) {
			return float64(c.Vars[idx]), true
		}
	case "sysvar":
		if idx < len(c.SysVars) {
			return float64(c.SysVars[idx]), true
		}
	case "fvar":
		if idx < len(c.FVars) {
			return float64(c.FVars[idx]), true
		}
	case "sysfvar":
		if idx < len(c.SysFVars) {
			return float64(c.SysFVars[idx]), true
		}
	}
	return 0, false
}

// extraVarKey is a variable past the fixed slots.
type extraVarKey struct {
	kind string
	idx  int
}

// IntValue is an int Value, FloatValue a float one.
func IntValue(n int) Value { return intValue(float64(n)) }

// FloatValue is a float Value.
func FloatValue(f float64) Value { return floatValue(f) }

// AssignVar stores v in var(idx), sysvar(idx), fvar(idx) or sysfvar(idx) (target
// names the function, lower-case) and returns the stored value, as Ikemen
// GO's varSet family does (char.go:8325-8404): an int variable keeps v
// truncated, a float one keeps it as float32. An index past the fixed slots
// goes to the overflow map, copied first so a context handed out before keeps
// its own; a negative one stores nothing (Ikemen GO warns).
func (c *Context) AssignVar(target string, idx int, v Value) (Value, error) {
	stored := float64(v.Int())
	isFloat := target == "fvar" || target == "sysfvar"
	if isFloat {
		stored = float64(float32(v.Number))
	}
	if !isFloat && target != "var" && target != "sysvar" {
		return Value{}, fmt.Errorf("evaluator: %q is not a variable", target)
	}
	switch {
	case idx < 0:
	case target == "var" && idx < len(c.Vars):
		c.Vars[idx] = int(stored)
	case target == "sysvar" && idx < len(c.SysVars):
		c.SysVars[idx] = int(stored)
	case target == "fvar" && idx < len(c.FVars):
		c.FVars[idx] = float32(stored)
	case target == "sysfvar" && idx < len(c.SysFVars):
		c.SysFVars[idx] = float32(stored)
	default:
		extra := maps.Clone(c.ExtraVars)
		if extra == nil {
			extra = map[extraVarKey]float64{}
		}
		extra[extraVarKey{target, idx}] = stored
		c.ExtraVars = extra
	}
	if isFloat {
		return floatValue(stored), nil
	}
	return intValue(stored), nil
}

// evalAssign runs "var(i) := v" and friends, in Ikemen GO's order (index
// pushed first, then the value; compiler.go:1331-1345) and returns the
// stored value as char.go:8333 varSet does.
func evalAssign(n assignNode, ctx *Context) (Value, error) {
	if n.target == "map" {
		return evalMapAssign(n, ctx)
	}
	idxVal, err := evalNode(n.index, ctx)
	if err != nil {
		return Value{}, err
	}
	value, err := evalNode(n.value, ctx)
	if err != nil {
		return Value{}, err
	}
	return ctx.AssignVar(n.target, idxVal.Int(), value)
}

// evalMapAssign runs "map(name) := v": the value is stored under the name,
// written as an identifier or a quoted string, and is the expression's value.
func evalMapAssign(n assignNode, ctx *Context) (Value, error) {
	var name string
	switch arg := n.index.(type) {
	case identifierNode:
		name = arg.name
	case stringNode:
		name = arg.value
	default:
		return Value{}, fmt.Errorf("evaluator: map assignment expects a name, e.g. map(combo) := 1")
	}
	value, err := evalNode(n.value, ctx)
	if err != nil {
		return Value{}, err
	}
	ctx.SetMap(name, value)
	return value, nil
}

// evalConst reads Const(name). Like GetHitVar, its argument is a name read as
// written (a dotted identifier), never evaluated. An unknown name reads int 0
// rather than failing, as Ikemen GO's does (compiler.go:2518-2521).
func evalConst(n callNode, ctx *Context) (Value, error) {
	if len(n.args) != 1 {
		return Value{}, fmt.Errorf("evaluator: Const() expects 1 argument, got %d", len(n.args))
	}
	id, ok := n.args[0].(identifierNode)
	if !ok {
		return Value{}, fmt.Errorf("evaluator: Const() expects a constant name, e.g. Const(movement.yaccel)")
	}
	v := ctx.Consts.Lookup(id.name)
	if isLengthConst(id.name) && v.Kind == KindFloat {
		// Own base localscl over the reader's: another one in a custom state
		// (bytecode.go:2864-3110).
		v.Number = match.Rescale(v.Number, float64(ctx.Consts.RawLocalScl()), ctx.readerScl())
	}
	return v, nil
}

// evalMap reads a named variable: map(name) or map("name") (bytecode.go:
// 3829-3831, compiler.go:5197-5230).
func evalMap(n callNode, ctx *Context) (Value, error) {
	if len(n.args) != 1 {
		return Value{}, fmt.Errorf("evaluator: Map() expects 1 argument, got %d", len(n.args))
	}
	switch arg := n.args[0].(type) {
	case identifierNode:
		return ctx.MapValue(arg.name), nil
	case stringNode:
		return ctx.MapValue(arg.value), nil
	}
	return Value{}, fmt.Errorf("evaluator: Map() expects a name, e.g. Map(combo) or Map(\"combo\")")
}

func evalLocal(name string, ctx *Context) (Value, error) {
	for i, n := range ctx.Locals.Names {
		if n == name && i < len(ctx.Locals.Values) {
			return ctx.Locals.Values[i], nil
		}
	}
	return Value{}, fmt.Errorf("evaluator: unknown local variable %q", "$"+name)
}

func evalUnary(n unaryNode, ctx *Context) (Value, error) {
	operand, err := evalNode(n.operand, ctx)
	if err != nil {
		return Value{}, err
	}
	switch n.op {
	case "!":
		return boolValue(!operand.Bool()), nil
	case "-":
		if operand.Kind == KindFloat {
			return floatValue(-operand.Number), nil
		}
		return intValue(-operand.Number), nil
	case "~":
		// bytecode.go:1684 bwnot: on the value as an int32.
		return intValue(float64(^toInt32(operand))), nil
	default:
		return Value{}, fmt.Errorf("evaluator: internal error: unhandled unary operator %q", n.op)
	}
}

func evalBinary(n binaryNode, ctx *Context) (Value, error) {
	// "root,p2movetype = H": a redirected type comparison is read whole on
	// the fighter the redirection names.
	if rn, ok := n.left.(redirectNode); ok {
		inner := binaryNode{op: n.op, left: rn.inner, right: n.right}
		if _, _, isType := typeComparison(inner); isType {
			rn.inner = inner
			return evalRedirect(rn, ctx)
		}
	}
	if n.op == "=" || n.op == "!=" {
		if v, ok, err := evalTypeComparison(n, ctx); ok {
			return v, err
		}
		if text, ok := stageVarComparison(n); ok {
			// A stage name or author the engine does not know is "".
			return boolValue((text == "") != (n.op == "!=")), nil
		}
		if name, text, redirect, ok := nameComparison(n); ok {
			return evalNameComparison(name, text, redirect, n.op == "!=", ctx)
		}
		if cmdName, ok := commandComparisonTarget(n); ok {
			active := ctx.ActiveCommands[cmdName]
			if n.op == "!=" {
				active = !active
			}
			return boolValue(active), nil
		}
	}

	left, err := evalNode(n.left, ctx)
	if err != nil {
		return Value{}, err
	}
	// A CNS trigger evaluates both operands of && and || (Ikemen GO
	// compiles them as OC_bland/OC_blor inside a state controller,
	// compiler.go:6042-6045, 6086-6090), so a Random on the right draws
	// even when the left decides; a .zss expression stops early.
	if n.shortCircuit && n.op == "&&" && !left.Bool() {
		return boolValue(false), nil
	}
	if n.shortCircuit && n.op == "||" && left.Bool() {
		return boolValue(true), nil
	}
	right, err := evalNode(n.right, ctx)
	if err != nil {
		return Value{}, err
	}

	if v, ok, err := evalComparisonOrLogical(n.op, left, right); ok || err != nil {
		return v, err
	}
	if n.op == "**" && ctx.RunsWinMugenStates() {
		return winMugenPower(left, right), nil
	}
	return evalArithmetic(n.op, left, right)
}

// evalComparisonOrLogical handles op's comparison (=, !=, <, >, <=, >=) and
// logical (&&, ||) forms. ok is false, with a zero Value and nil error,
// when op is not one of those -- the caller falls through to
// evalArithmetic instead.
func evalComparisonOrLogical(op string, left, right Value) (v Value, ok bool, err error) {
	switch op {
	case "=":
		return boolValue(left.Float() == right.Float()), true, nil
	case "!=":
		return boolValue(left.Float() != right.Float()), true, nil
	case "<":
		return boolValue(left.Float() < right.Float()), true, nil
	case ">":
		return boolValue(left.Float() > right.Float()), true, nil
	case "<=":
		return boolValue(left.Float() <= right.Float()), true, nil
	case ">=":
		return boolValue(left.Float() >= right.Float()), true, nil
	case "&&":
		return boolValue(left.Bool() && right.Bool()), true, nil
	case "||":
		return boolValue(left.Bool() || right.Bool()), true, nil
	case "^^":
		return boolValue(left.Bool() != right.Bool()), true, nil
	default:
		return Value{}, false, nil
	}
}

// Add is a + b with Ikemen GO's int/float promotion (BytecodeExp.add), for
// callers outside an expression such as MapAdd.
func Add(a, b Value) (Value, error) { return evalArithmetic("+", a, b) }

// evalArithmetic handles op's arithmetic (+, -, *, /, %, **) and bitwise (&,
// |, ^) forms -- every binary operator evalComparisonOrLogical does not
// recognize -- with Ikemen GO's typing (bytecode.go:1709-2000): / and **
// stay ints between ints, % and the bitwise operators always work on int32.
func evalArithmetic(op string, left, right Value) (Value, error) {
	switch op {
	case "+":
		return arithResult(left, right, left.Float()+right.Float()), nil
	case "-":
		return arithResult(left, right, left.Float()-right.Float()), nil
	case "*":
		return arithResult(left, right, left.Float()*right.Float()), nil
	case "/":
		// Ikemen GO makes a division by 0 undefined and only prints an
		// error (bytecode.go:1759-1775); undefined reads 0 here.
		if right.Float() == 0 {
			return intValue(0), nil
		}
		if left.Kind == KindFloat || right.Kind == KindFloat {
			return floatValue(left.Float() / right.Float()), nil
		}
		return intValue(float64(toInt32(left) / toInt32(right))), nil
	case "%":
		if toInt32(right) == 0 {
			return intValue(0), nil // undefined, as a division by 0
		}
		return intValue(float64(toInt32(left) % toInt32(right))), nil
	case "**":
		return power(left, right), nil
	case "&":
		return intValue(float64(toInt32(left) & toInt32(right))), nil
	case "|":
		return intValue(float64(toInt32(left) | toInt32(right))), nil
	case "^":
		return intValue(float64(toInt32(left) ^ toInt32(right))), nil
	default:
		return Value{}, fmt.Errorf("evaluator: internal error: unhandled binary operator %q", op)
	}
}

// toInt32 is Ikemen GO's BytecodeValue.ToI: the value truncated to an int32.
func toInt32(v Value) int32 {
	return int32(v.Number)
}

// power is Ikemen GO's pow (bytecode.go:1709-1757): a float power when an
// operand is a float or the exponent is negative, else an int32 power by
// squaring that wraps on overflow.
func power(base, exponent Value) Value {
	if base.Kind == KindFloat || exponent.Kind == KindFloat || exponent.Number < 0 {
		return floatValue(math.Pow(base.Float(), exponent.Float()))
	}
	result, square := int32(1), toInt32(base)
	for bits := uint32(toInt32(exponent)); bits != 0; bits >>= 1 {
		if bits&1 != 0 {
			result *= square
		}
		square *= square
	}
	return intValue(float64(result))
}

// winMugenPower is power in a state of a WinMUGEN character: an int power reads the
// bits of the exponent below its highest one in the opposite order, as WinMUGEN does
// (bytecode.go:1725-1731), so 2 ** 12 is 512 and 2 ** 9 is 4096.
func winMugenPower(base, exponent Value) Value {
	if base.Kind == KindFloat || exponent.Kind == KindFloat || exponent.Number < 0 {
		return power(base, exponent)
	}
	exp := uint32(toInt32(exponent))
	highest := bits.Len32(exp) - 1
	result, square := int32(1), toInt32(base)
	for bit := 0; bit <= highest; bit++ {
		read := bit
		if bit != highest {
			read = highest - 1 - bit
		}
		if exp&(1<<read) != 0 {
			result *= square
		}
		square *= square
	}
	return intValue(float64(result))
}

// RunsWinMugenStates reports a fighter in a state of a character written for WinMUGEN:
// no ikemenversion, and a mugenversion other than 1.x, or none (stWgi, char.go).
func (c *Context) RunsWinMugenStates() bool {
	ikemen, version := c.IkemenChar, c.MugenVersion
	if c.InOpponentStates {
		owner := c.customStateOwner()
		ikemen, version = owner.IkemenChar, owner.MugenVersion
	}
	return !ikemen && version == winMugen
}

// winMugen is the version Ikemen GO keeps for a character whose mugenversion is not
// 1.x (ParseMugenVersion, common.go:947-965).
var winMugen = [2]int{0, 5}

// evalInterval checks an interval comparison (Ikemen GO bytecode.go:1863
// rangeCheck): value, then the bounds, are evaluated in order.
func evalInterval(n intervalNode, ctx *Context) (Value, error) {
	v, err := evalNode(n.value, ctx)
	if err != nil {
		return Value{}, err
	}
	lo, err := evalNode(n.lo, ctx)
	if err != nil {
		return Value{}, err
	}
	hi, err := evalNode(n.hi, ctx)
	if err != nil {
		return Value{}, err
	}
	return boolValue(inInterval(v, lo, hi, n.loOpen, n.hiOpen) != n.not), nil
}

// inInterval reports whether v lies between lo and hi, each excluded when
// its open flag is set. The check is in floats when one of the three is a
// float, else in int32 (rangeCheck).
func inInterval(v, lo, hi Value, loOpen, hiOpen bool) bool {
	x, a, b := v.Number, lo.Number, hi.Number
	if v.Kind != KindFloat && lo.Kind != KindFloat && hi.Kind != KindFloat {
		x, a, b = float64(toInt32(v)), float64(toInt32(lo)), float64(toInt32(hi))
	}
	above := x >= a
	if loOpen {
		above = x > a
	}
	below := x <= b
	if hiOpen {
		below = x < b
	}
	return above && below
}

// evalCond evaluates Cond(c, a, b): the condition, then only the branch it
// picks, as Ikemen GO compiles it with jumps (compiler.go:1888-1940), so a
// Random or := in the other branch does not run. IfElse evaluates all three.
func evalCond(n callNode, ctx *Context) (Value, error) {
	if len(n.args) != 3 {
		return Value{}, fmt.Errorf("evaluator: Cond() expects 3 arguments, got %d", len(n.args))
	}
	c, err := evalNode(n.args[0], ctx)
	if err != nil {
		return Value{}, err
	}
	if c.Bool() {
		return evalNode(n.args[1], ctx)
	}
	return evalNode(n.args[2], ctx)
}

// arithResult applies MUGEN's type-propagation rule for arithmetic: the
// result is float-kinded if either operand is, otherwise int-kinded.
func arithResult(left, right Value, result float64) Value {
	if left.Kind == KindFloat || right.Kind == KindFloat {
		return floatValue(result)
	}
	return intValue(result)
}

// nameTriggers are the triggers that read a character's name as a string
// (compiler.go:3396-3413): only compared to a quoted name.
var nameTriggers = map[string]bool{
	"name": true, "p1name": true, "p2name": true, "p3name": true, "p4name": true,
	"p5name": true, "p6name": true, "p7name": true, "p8name": true, "authorname": true,
	"gamemode": true,
}

// nameComparison recognizes "Name = \"text\"" (or !=, either operand order)
// for the name triggers, also redirected ("enemy,name = \"text\""), then
// returned with its redirection.
func nameComparison(n binaryNode) (name, text string, redirect *redirectNode, ok bool) {
	operand := n.left
	str, isStr := n.right.(stringNode)
	if !isStr {
		operand = n.right
		str, isStr = n.left.(stringNode)
	}
	if !isStr {
		return "", "", nil, false
	}
	if r, isRedirect := operand.(redirectNode); isRedirect {
		redirect = &r
		operand = r.inner
	}
	id, isID := operand.(identifierNode)
	if !isID || !nameTriggers[id.name] {
		return "", "", nil, false
	}
	return id.name, str.value, redirect, true
}

// stageVarComparison recognizes "StageVar(info.name) = \"text\"" (or !=,
// either operand order), returning the compared text.
func stageVarComparison(n binaryNode) (string, bool) {
	call, isCall := n.left.(callNode)
	str, isStr := n.right.(stringNode)
	if !isCall || !isStr {
		call, isCall = n.right.(callNode)
		str, isStr = n.left.(stringNode)
	}
	if !isCall || !isStr || call.name != "stagevar" {
		return "", false
	}
	return str.value, true
}

// evalNameComparison is a name comparison on the fighter, or on the one its
// redirection names; the name of a fighter that is not there equals no text and
// differs from all (undefined, bytecode.go:1909-1947).
func evalNameComparison(name, text string, redirect *redirectNode, not bool, ctx *Context) (Value, error) {
	if redirect == nil {
		return boolValue(compareName(name, text, not, ctx)), nil
	}
	target, found, err := redirectTarget(*redirect, ctx)
	if err != nil || !found {
		return boolValue(not), err
	}
	redirected := redirectedTo(target, ctx)
	return boolValue(compareName(name, text, not, &redirected)), nil
}

// compareName is a name trigger compared to text, case-insensitively as
// Ikemen GO's string eq (bytecode.go:1909-1923); a name that does not exist
// (no opponent, no partner) equals no text and differs from all (bytecode.go:
// 3107-3123, 1931-1947): Arale asks P3name != "Kid Goku" alone.
func compareName(name, text string, not bool, ctx *Context) bool {
	value := ctx.Name
	switch name {
	case "authorname":
		value = ctx.AuthorName
	case "gamemode":
		value = ctx.GameMode
	case "p2name":
		if !ctx.P2.Valid {
			return not
		}
		value = ctx.P2.Name
	case "p3name", "p4name", "p5name", "p6name", "p7name", "p8name":
		other, found := nthPlayerName(name, ctx)
		if !found {
			return not
		}
		value = other.Name
	}
	return strings.EqualFold(value, text) != not
}

// commandComparisonTarget recognizes MUGEN's special-form Command trigger:
// "Command = \"name\"" (or "!="), where Command is not a generically
// evaluable identifier but a redirect checked against the currently
// recognized input commands (see Context.ActiveCommands). It returns the
// compared-to command name and true only when the binary node is exactly
// that form, in either operand order.
func commandComparisonTarget(n binaryNode) (string, bool) {
	if id, ok := n.left.(identifierNode); ok && strings.EqualFold(id.name, "command") {
		if s, ok := n.right.(stringNode); ok {
			return s.value, true
		}
	}
	if id, ok := n.right.(identifierNode); ok && strings.EqualFold(id.name, "command") {
		if s, ok := n.left.(stringNode); ok {
			return s.value, true
		}
	}
	return "", false
}

// evalOldTime evaluates an oldTimeNode.
func evalOldTime(n oldTimeNode, ctx *Context) (Value, error) {
	right, err := evalNode(n.value, ctx)
	if err != nil {
		return Value{}, err
	}
	if n.kind == "timemod" {
		v, _, err := evalComparisonOrLogical(n.op, intValue(float64(ctx.Time%n.n)), right)
		return v, err
	}
	t := projTime(ctx, n.kind, n.id)
	v, _, err := evalComparisonOrLogical(n.op, intValue(float64(t)), right)
	if err != nil {
		return Value{}, err
	}
	res := v.Bool()
	if n.contacted {
		res = res && t >= 0
	}
	if n.n == 0 {
		res = !res
	}
	return boolValue(res), nil
}
