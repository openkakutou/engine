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
	// KindUndefined is what a trigger gives when it has nothing to read: a redirection to a
	// fighter that is not there, an element the animation lacks, a division by 0. It counts
	// as 0 and false, but ! of it, an interval and most functions stay undefined (v1.0.0,
	// bytecode.go:1095-1895).
	KindUndefined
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

// Int returns Number truncated to an int32, as Ikemen GO's ToI: a number past its ends is the
// lowest one, what the conversion gives on the machines Ikemen GO is built for.
func (v Value) Int() int { return int(toInt32(v)) }

func boolValue(b bool) Value {
	if b {
		return Value{Kind: KindBool, Number: 1}
	}
	return Value{Kind: KindBool, Number: 0}
}

// undefined is the value of KindUndefined.
var undefined = Value{Kind: KindUndefined}

func intValue(n float64) Value { return Value{Kind: KindInt, Number: n} }

// floatValue is a float as Ikemen GO holds it, a float32 (BytecodeFloat,
// SetF, bytecode.go:1396-1430): every operation rounds its result to one.
// One that is not a number is undefined (BytecodeFloat, v1.0.0, bytecode.go:1167-1172).
func floatValue(n float64) Value {
	if math.IsNaN(n) {
		return undefined
	}
	return Value{Kind: KindFloat, Number: float64(float32(n))}
}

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
		if tn.name == "gethitvar" {
			// One entry per variable, named "gethitvar(<var>)", so a variable
			// getHitVariable does not read can be reported by IsKnownTrigger.
			if len(tn.args) == 1 {
				if id, ok := tn.args[0].(identifierNode); ok {
					add(TriggerName{Name: "gethitvar(" + id.name + ")"})
				}
			}
			return
		}
		for i, arg := range tn.args {
			if !tn.isNameAt(i) {
				collectTriggerNames(arg, names, seen)
			}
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
// identifier (call false) or function (call true) called name: only an
// UnknownTriggerError means unknown.
//
// A "gethitvar(<var>)" name (as TriggerNames yields, call false) is known when
// getHitVariable reads the variable.
func IsKnownTrigger(name string, call bool) bool {
	if variable, ok := strings.CutPrefix(name, "gethitvar("); ok && !call {
		return getHitVariable(strings.TrimSuffix(variable, ")")) != nil
	}
	probe := compileIdentifier(name)
	if call {
		probe = compileCall(callNode{name: name})
	}
	if probe.run == nil {
		return true
	}
	_, err := probe.run(&Context{})
	var unknown *UnknownTriggerError
	return !errors.As(err, &unknown)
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
	evalCtx = ctx
	v, err := e.code.evaluate(&evalCtx)
	evalCtx = Context{}
	return v, err
}

// evalCtx is the copy Eval works on, empty between two calls. The compiler puts on
// the heap any Context given to a compiled expression, a function value: this one
// is there once.
var evalCtx Context

// EvalMut is Eval for a caller that keeps ctx: evaluating Random advances
// ctx.RandSeed, as Ikemen GO's shared generator advances on every draw, so
// the caller threads the seed on by passing the same ctx to the next call.
// Eval works on a copy and leaves the caller's seed untouched.
func (e *Expression) EvalMut(ctx *Context) (Value, error) {
	return e.code.evaluate(ctx)
}

// AlwaysHolds reports a trigger line that is true whatever the Context, as the
// "trigger1 = 1" of every character.
func (e *Expression) AlwaysHolds() bool { return e.code.constant && e.code.value.Bool() }

// Reader is the function EvalMut calls when the expression cannot fail, draws no
// random number and assigns nothing, nil for any other. Calling it is EvalMut
// without its checks, for who runs hundreds of expressions a tick.
func (e *Expression) Reader() func(ctx *Context) Value { return e.code.read }

// compileGetHitVar reads GetHitVar(name). Like Command, its argument is a name
// read as written, never evaluated; an unknown name is an error rather than
// a silent 0.
func compileGetHitVar(n callNode) code {
	if len(n.args) != 1 {
		return failing(fmt.Errorf("evaluator: GetHitVar() expects 1 argument, got %d", len(n.args)))
	}
	id, ok := n.args[0].(identifierNode)
	if !ok {
		return failing(fmt.Errorf("evaluator: GetHitVar() expects a variable name"))
	}
	read := getHitVariable(id.name)
	if read == nil {
		return failing(fmt.Errorf("evaluator: GetHitVar: unknown variable %q", id.name))
	}
	return reading(read)
}

// getHitVariable is how the variable of GetHitVar called name is read, nil for
// none.
func getHitVariable(name string) readFunc {
	switch name {
	case "frame":
		return func(ctx *Context) Value { return boolValue(ctx.HitLastTick) }
	case "dizzypoints":
		return func(ctx *Context) Value { return intValue(float64(ctx.PendingDizzyPoints)) }
	case "guardpoints":
		return func(ctx *Context) Value { return intValue(float64(ctx.PendingGuardPoints)) }
	case "air.velocity.x":
		return func(ctx *Context) Value { return floatValue(ctx.toReader(ctx.GetHit.AirVelocity[0])) }
	case "air.velocity.y":
		return func(ctx *Context) Value { return floatValue(ctx.toReader(ctx.GetHit.AirVelocity[1])) }
	case "down.recover":
		return func(ctx *Context) Value { return boolValue(ctx.GetHit.DownRecover) }
	case "hittime":
		return func(ctx *Context) Value { return intValue(float64(ctx.GetHit.HitTime)) }
	case "score":
		return func(ctx *Context) Value { return floatValue(float64(ctx.GetHit.Score)) }
	case "playerid", "id":
		return func(ctx *Context) Value { return intValue(float64(ctx.strikerID())) }
	case "playerno":
		return func(ctx *Context) Value {
			if !ctx.GetHit.HasStriker {
				return intValue(-1) // v1.0.0, char.go:1135
			}
			return intValue(float64(ctx.GetHit.StrikerSlot + 1))
		}
	case "slidetime":
		return func(ctx *Context) Value { return intValue(float64(ctx.GetHit.SlideTime)) }
	case "hitshaketime":
		return func(ctx *Context) Value { return intValue(float64(ctx.GetHit.HitShakeTime)) }
	case "animtype":
		return func(ctx *Context) Value { return intValue(float64(ctx.GetHit.AnimType)) }
	case "groundtype":
		return func(ctx *Context) Value { return intValue(float64(ctx.GetHit.GroundType)) }
	case "airtype":
		return func(ctx *Context) Value { return intValue(float64(ctx.GetHit.AirType)) }
	case "ctrltime":
		return func(ctx *Context) Value { return intValue(float64(ctx.GetHit.CtrlTime)) }
	case "yvel":
		return func(ctx *Context) Value { return floatValue(ctx.toReader(ctx.GetHit.Yvel)) }
	case "yaccel":
		return func(ctx *Context) Value { return floatValue(ctx.toReader(ctx.GetHit.Yaccel)) }
	case "fall":
		return func(ctx *Context) Value { return boolValue(ctx.GetHit.Fall) }
	case "fall.yvel":
		return func(ctx *Context) Value { return floatValue(ctx.toReader(ctx.GetHit.FallYvel)) }
	case "fall.recover":
		return func(ctx *Context) Value { return boolValue(ctx.GetHit.FallRecover) }
	case "fall.recovertime":
		return func(ctx *Context) Value { return intValue(float64(ctx.GetHit.FallRecoverTime)) }
	case "fall.time":
		return func(ctx *Context) Value { return intValue(float64(ctx.GetHit.FallTime)) }
	case "fallcount":
		return func(ctx *Context) Value { return intValue(float64(ctx.GetHit.FallCount)) }
	case "hitcount":
		return func(ctx *Context) Value { return intValue(float64(ctx.GetHit.HitCount)) }
	case "damage":
		return func(ctx *Context) Value { return intValue(float64(ctx.GetHit.Damage)) }
	case "xvel":
		// bytecode.go:3491-3492: ghv.xvel, the knock-back away from the
		// attacker as the engine keeps it (char.go:11719-11778).
		return func(ctx *Context) Value { return floatValue(ctx.toReader(ctx.GetHit.Xvel)) }
	case "fall.xvel":
		return func(ctx *Context) Value {
			if !ctx.GetHit.HasFallXvel {
				return floatValue(ctx.GetHit.FallXvel)
			}
			return floatValue(ctx.toReader(ctx.GetHit.FallXvel))
		}
	case "fall.damage":
		return func(ctx *Context) Value { return intValue(float64(ctx.GetHit.FallDamage)) }
	case "fall.kill":
		return func(ctx *Context) Value { return boolValue(ctx.GetHit.FallKill) }
	case "fall.envshake.time":
		return func(ctx *Context) Value { return intValue(float64(ctx.GetHit.FallEnvShake.Time)) }
	case "fall.envshake.freq":
		return func(ctx *Context) Value { return floatValue(ctx.GetHit.FallEnvShake.Freq) }
	case "fall.envshake.ampl":
		return func(ctx *Context) Value { return intValue(float64(ctx.GetHit.FallEnvShake.Ampl)) }
	case "fall.envshake.phase":
		return func(ctx *Context) Value { return floatValue(ctx.GetHit.FallEnvShake.Phase) }
	case "recovertime", "down.recovertime":
		return func(ctx *Context) Value { return intValue(float64(ctx.GetHit.DownRecoverTime)) }
	case "hitid", "chainid":
		return func(ctx *Context) Value { return intValue(float64(max(ctx.GetHit.HitID, 0))) }
	case "teamside":
		return func(ctx *Context) Value { return intValue(float64(ctx.GetHit.TeamSide - 1)) }
	case "guarded":
		return func(ctx *Context) Value { return boolValue(ctx.GetHit.Guarded) }
	case "isbound":
		// bytecode.go:3511: bound by the opponent's TargetBind.
		return func(ctx *Context) Value { return boolValue(ctx.GetHit.Bind.Held) }
	case "keepstate":
		// shortcut: the HitDef parameter keepstate is not modelled, so no hit
		// keeps the defender's state.
		return func(ctx *Context) Value { return boolValue(false) }
	case "xaccel", "zaccel":
		// shortcut: a HitDef's own hit acceleration is not modelled; the
		// default, 0, is what data/system.zss:11 adds to the velocity.
		return func(ctx *Context) Value { return floatValue(0) }
	}
	return nil
}

var errAssignNeedsMut = errors.New("evaluator: an expression with := needs EvalMut/EvaluateMut: Eval works on a copy and would drop the write")

// VarValue reads var, sysvar, fvar or sysfvar idx.
func (c *Context) VarValue(target string, idx int) (Value, error) {
	switch target {
	case "var", "sysvar", "fvar", "sysfvar":
		return c.variable(target, idx), nil
	}
	return Value{}, fmt.Errorf("evaluator: unknown variable kind %q", target)
}

// variable is VarValue for one of the four kinds. Ikemen GO keeps its
// variables in maps (char.go:8233-8245, cnsvar): an index past the
// fixed slots reads the overflow map, 0 when never set, and a negative one
// reads 0.
func (c *Context) variable(kind string, idx int) Value {
	if idx < 0 {
		return undefined // varGet, v1.0.0, char.go:8011-8015
	}
	n, ok := c.slotRead(kind, idx)
	if !ok {
		n = c.ExtraVars[extraVarKey{kind, idx}]
	}
	if kind == "fvar" || kind == "sysfvar" {
		return floatValue(n)
	}
	return intValue(n)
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
		return undefined, nil // varSet, v1.0.0, char.go:8104-8108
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

// compileConst reads Const(name). Like GetHitVar, its argument is a name read as
// written (a dotted identifier), never evaluated. An unknown name reads int 0
// rather than failing, as Ikemen GO's does (compiler.go:2518-2521).
func compileConst(n callNode) code {
	if len(n.args) != 1 {
		return failing(fmt.Errorf("evaluator: Const() expects 1 argument, got %d", len(n.args)))
	}
	id, ok := n.args[0].(identifierNode)
	if !ok {
		return failing(fmt.Errorf("evaluator: Const() expects a constant name, e.g. Const(movement.yaccel)"))
	}
	if !isLengthConst(id.name) {
		return reading(func(ctx *Context) Value { return ctx.Consts.Lookup(id.name) })
	}
	return reading(func(ctx *Context) Value {
		v := ctx.Consts.Lookup(id.name)
		if v.Kind == KindFloat {
			// Own base localscl over the reader's: another one in a custom state
			// (bytecode.go:2864-3110).
			v.Number = match.Rescale(v.Number, float64(ctx.Consts.RawLocalScl()), ctx.readerScl())
		}
		return v
	})
}

func evalLocal(name string, ctx *Context) (Value, error) {
	for i, n := range ctx.Locals.Names {
		if n == name && i < len(ctx.Locals.Values) {
			return ctx.Locals.Values[i], nil
		}
	}
	return Value{}, fmt.Errorf("evaluator: unknown local variable %q", "$"+name)
}

// Add is a + b with Ikemen GO's int/float promotion (BytecodeExp.add), for
// callers outside an expression such as MapAdd.
func Add(a, b Value) (Value, error) { return arithmetic("+")(a, b), nil }

// arithmetic is the function of op's arithmetic (+, -, *, /, %) and bitwise
// (&, |, ^) forms, nil for any other (** is compilePower's), with Ikemen GO's typing
// (bytecode.go:1709-2000): / stays an int between ints, % and the bitwise operators
// always work on int32.
func arithmetic(op string) func(left, right Value) Value {
	switch op {
	case "+":
		return func(left, right Value) Value {
			if anyFloat(left, right) {
				return floatValue(left.Number + right.Number)
			}
			return intValue(float64(toInt32(left) + toInt32(right)))
		}
	case "-":
		return func(left, right Value) Value {
			if anyFloat(left, right) {
				return floatValue(left.Number - right.Number)
			}
			return intValue(float64(toInt32(left) - toInt32(right)))
		}
	case "*":
		return func(left, right Value) Value {
			if anyFloat(left, right) {
				return floatValue(left.Number * right.Number)
			}
			return intValue(float64(toInt32(left) * toInt32(right)))
		}
	case "/":
		return divide
	case "%":
		return func(left, right Value) Value {
			if toInt32(right) == 0 {
				return undefined
			}
			return intValue(float64(toInt32(left) % toInt32(right)))
		}
	case "&":
		return func(left, right Value) Value { return intValue(float64(toInt32(left) & toInt32(right))) }
	case "|":
		return func(left, right Value) Value { return intValue(float64(toInt32(left) | toInt32(right))) }
	case "^":
		return func(left, right Value) Value { return intValue(float64(toInt32(left) ^ toInt32(right))) }
	}
	return nil
}

// divide is left / right, undefined by 0, for which Ikemen GO only prints an error
// (bytecode.go:1759-1775).
func divide(left, right Value) Value {
	if right.Number == 0 {
		return undefined
	}
	if left.Kind == KindFloat || right.Kind == KindFloat {
		return floatValue(left.Number / right.Number)
	}
	return intValue(float64(toInt32(left) / toInt32(right)))
}

// toInt32 is Ikemen GO's BytecodeValue.ToI: the value truncated to an int32.
func toInt32(v Value) int32 {
	if v.Number > math.MaxInt32 || v.Number < math.MinInt32 {
		return math.MinInt32
	}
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

// power is base ** exponent in the states the fighter runs.
func (c *Context) power(base, exponent Value) Value {
	if c.RunsWinMugenStates() {
		return winMugenPower(base, exponent)
	}
	return power(base, exponent)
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
	return !c.RunsIkemenStates() && c.StatesMugenVersion() == winMugen
}

// IsWinMugenCharacter reports that the fighter's own character is written for WinMUGEN, whatever states it runs:
// what stWgi tells at minus other than 0 (v1.0.0, char.go:3679-3685).
func (c *Context) IsWinMugenCharacter() bool {
	return !c.IkemenChar && c.MugenVersion == winMugen
}

// StatesMugenVersion is the mugenversion of the character RunsIkemenStates tells of.
func (c *Context) StatesMugenVersion() [2]int {
	if c.InOpponentStates && !c.outOfState() {
		return c.StateOwnerCharacter.MugenVersion
	}
	return c.MugenVersion
}

// RunsMugen11States reports that those states are of a MUGEN 1.1 character with no ikemenversion.
func (c *Context) RunsMugen11States() bool {
	return !c.RunsIkemenStates() && c.StatesMugenVersion() == [2]int{1, 1}
}

// winMugen is the version Ikemen GO keeps for a character whose mugenversion is not
// 1.x (ParseMugenVersion, common.go:947-965).
var winMugen = [2]int{0, 5}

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

// intervalValue is an interval comparison, != with not: undefined when the value or a bound is
// (rangeCheck and blnot, v1.0.0, bytecode.go:1538-1542, 1368-1377).
func intervalValue(v, lo, hi Value, loOpen, hiOpen, not bool) Value {
	if v.Kind == KindUndefined || lo.Kind == KindUndefined || hi.Kind == KindUndefined {
		return undefined
	}
	return boolValue(inInterval(v, lo, hi, loOpen, hiOpen) != not)
}

// anyFloat is Ikemen GO's rule for arithmetic: in float32 when an operand is a float, else in
// int32, which wraps past its ends (v1.0.0, bytecode.go:1421-1498).
func anyFloat(left, right Value) bool {
	return left.Kind == KindFloat || right.Kind == KindFloat
}

// nameTriggers are the triggers that read a character's name as a string
// (compiler.go:3396-3413): only compared to a quoted name.
var nameTriggers = map[string]bool{
	"name": true, "p1name": true, "p2name": true, "p3name": true, "p4name": true,
	"p5name": true, "p6name": true, "p7name": true, "p8name": true, "authorname": true,
	"gamemode": true, "shader": true, "displayname": true, "helpername": true,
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

// textComparison recognizes "StageVar(info.name) = \"text\"" (or !=, either operand order) and the texts of the host,
// returning the call and the compared text.
func textComparison(n binaryNode) (call callNode, text string, ok bool) {
	call, isCall := n.left.(callNode)
	str, isStr := n.right.(stringNode)
	if !isCall || !isStr {
		call, isCall = n.right.(callNode)
		str, isStr = n.left.(stringNode)
	}
	if !isCall || !isStr {
		return callNode{}, "", false
	}
	readsText := call.name == "stagevar" || isHostTrigger(call.name)
	return call, str.value, readsText
}

// compileTextComparison is a call textComparison recognized, compared with text.
func compileTextComparison(call callNode, text string, not bool) code {
	if call.name == "stagevar" {
		return compileStageText(stageVarName(call), text, not)
	}
	return compileHostText(call, text, not)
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
	case "displayname":
		value = ctx.DisplayName
	case "helpername":
		// v1.0.0, bytecode.go:3335-3337
		if !ctx.IsHelper {
			return not
		}
		value = ctx.MadeWith.Name
	case "shader":
		value = "" // shortcut: no fighter has a shader, the engine does not know ShaderSet
	case "p2name":
		if !ctx.hasP2() {
			return not
		}
		value = ctx.p2().Name
	case "p3name", "p4name", "p5name", "p6name", "p7name", "p8name":
		other := nthPlayerName(name, ctx)
		if other == nil {
			return not
		}
		value = other.Name
	}
	return strings.EqualFold(value, text) != not
}

// isCommandTrigger reports Command, or SelfCommand.
func isCommandTrigger(name string) bool {
	return strings.EqualFold(name, "command") || strings.EqualFold(name, "selfcommand")
}

// commandReader is the method of Context that reads the command trigger named: SelfCommandReads or CommandReads.
func commandReader(trigger string) func(*Context, string) bool {
	if strings.EqualFold(trigger, "selfcommand") {
		return (*Context).SelfCommandReads
	}
	return (*Context).CommandReads
}

// commandComparisonTarget recognizes MUGEN's special-form Command trigger:
// "Command = \"name\"" (or "!="), where Command is not a generically
// evaluable identifier but a redirect checked against the currently
// recognized input commands (see Context.ActiveCommands). It returns the
// trigger and the compared-to command name, true only when the binary node is exactly
// that form, in either operand order.
func commandComparisonTarget(n binaryNode) (trigger, name string, ok bool) {
	if id, isID := n.left.(identifierNode); isID && isCommandTrigger(id.name) {
		if s, isText := n.right.(stringNode); isText {
			return id.name, s.value, true
		}
	}
	if id, isID := n.right.(identifierNode); isID && isCommandTrigger(id.name) {
		if s, isText := n.left.(stringNode); isText {
			return id.name, s.value, true
		}
	}
	return "", "", false
}
