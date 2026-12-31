package evaluator

import "fmt"

// An expression is parsed (parser.go) into nodes, and its nodes are compiled
// here into functions, once: every name, operator, constant index and special
// form is looked up at that time, and an evaluation calls the functions
// (.vibe/decisions/062).

// readFunc computes a part of an expression that cannot fail and only reads
// the Context.
type readFunc func(ctx *Context) Value

// opponentFunc is a readFunc for the snapshot of another fighter.
type opponentFunc func(o *Opponent) Value

// runFunc computes any other part: one that may fail, draw a random number
// (which advances the seed) or assign a variable.
type runFunc func(ctx *Context) (Value, error)

// code is a compiled part of an expression: read or run, never both. The
// difference decides what may be skipped. Ikemen GO evaluates both operands of
// a CNS && whatever the first one gives; not evaluating a read operand cannot
// be told from evaluating it, while a run one must be evaluated in its place.
type code struct {
	read readFunc
	run  runFunc
	// constant is set on a read that does not even look at the Context, of
	// this value.
	constant bool
	value    Value
	// isField is set on a read of the int at field, as it is.
	isField bool
	field   intField
	// onOpponent, when set, reads the same on the snapshot of another fighter: a
	// redirection then needs no Context made from it.
	onOpponent opponentFunc
}

func reading(f readFunc) code { return code{read: f} }

func running(f runFunc) code { return code{run: f} }

func constant(v Value) code {
	return code{read: func(*Context) Value { return v }, constant: true, value: v}
}

// failing is a part whose evaluation always fails with err: the expression
// fails when it gets there, not when it is parsed.
func failing(err error) code {
	return running(func(*Context) (Value, error) { return Value{}, err })
}

// asRun is c as a function that may fail, for a part that must handle both.
func (c code) asRun() runFunc {
	if c.run != nil {
		return c.run
	}
	return func(ctx *Context) (Value, error) { return c.read(ctx), nil }
}

// apply is f of an argument and of what the Context holds.
func apply(arg code, f func(ctx *Context, v Value) Value) code {
	if arg.constant {
		return reading(func(ctx *Context) Value { return f(ctx, arg.value) })
	}
	if arg.read != nil {
		return reading(func(ctx *Context) Value { return f(ctx, arg.read(ctx)) })
	}
	return running(func(ctx *Context) (Value, error) {
		v, err := arg.run(ctx)
		if err != nil {
			return Value{}, err
		}
		return f(ctx, v), nil
	})
}

// apply1 is f of one argument alone: of a constant it is a constant.
func apply1(arg code, f func(Value) Value) code {
	if arg.constant {
		return constant(f(arg.value))
	}
	return apply(arg, func(_ *Context, v Value) Value { return f(v) })
}

// apply2To is f of two arguments that also reads the Context.
func apply2To(left, right node, f func(ctx *Context, a, b Value) Value) code {
	first, second := compile(left), compile(right)
	if first.read != nil && second.read != nil {
		return reading(func(ctx *Context) Value {
			a := first.read(ctx)
			return f(ctx, a, second.read(ctx))
		})
	}
	firstRun, secondRun := first.asRun(), second.asRun()
	return running(func(ctx *Context) (Value, error) {
		a, err := firstRun(ctx)
		if err != nil {
			return Value{}, err
		}
		b, err := secondRun(ctx)
		if err != nil {
			return Value{}, err
		}
		return f(ctx, a, b), nil
	})
}

// apply2 is f of two arguments, evaluated in order: of two constants it is a
// constant.
func apply2(left, right code, f func(a, b Value) Value) code {
	if left.constant && right.constant {
		return constant(f(left.value, right.value))
	}
	if left.read != nil && right.read != nil {
		return reading(func(ctx *Context) Value {
			a := left.read(ctx)
			return f(a, right.read(ctx))
		})
	}
	first, second := left.asRun(), right.asRun()
	return running(func(ctx *Context) (Value, error) {
		a, err := first(ctx)
		if err != nil {
			return Value{}, err
		}
		b, err := second(ctx)
		if err != nil {
			return Value{}, err
		}
		return f(a, b), nil
	})
}

// evaluate runs a whole compiled expression.
func (c code) evaluate(ctx *Context) (Value, error) {
	if c.read != nil {
		return c.read(ctx), nil
	}
	return c.run(ctx)
}

func compile(n node) code { return comparedTrigger(n, compileNode(n)) }

func compileNode(n node) code {
	switch tn := n.(type) {
	case numberNode:
		if tn.isFloat {
			return constant(floatValue(tn.value))
		}
		return constant(intValue(tn.value))
	case stringNode:
		return failing(fmt.Errorf("evaluator: string literal %q cannot be evaluated outside of a Command comparison", tn.value))
	case identifierNode:
		return compileIdentifier(tn.name)
	case callNode:
		return compileCall(tn)
	case assignNode:
		return compileAssign(tn)
	case localNode:
		return running(func(ctx *Context) (Value, error) { return evalLocal(tn.name, ctx) })
	case animElemNode:
		return compileAnimElem(tn)
	case oldTimeNode:
		return compileOldTime(tn)
	case teamModeNode:
		// bytecode.go:2722-2734, compiler.go:4229-4255; an unknown mode is
		// false.
		mode, known := teamModes[tn.mode]
		return reading(func(ctx *Context) Value { return boolValue(known && (mode == ctx.teamMode()) != tn.not) })
	case intervalNode:
		return compileInterval(tn)
	case redirectNode:
		return compileRedirect(tn)
	case ownReaderNode:
		return compileOwnReader(tn)
	case readersNode:
		return compileReadersArg(tn)
	case hitDefAttrNode:
		return reading(func(ctx *Context) Value { return evalHitDefAttr(tn, ctx) })
	case componentNode:
		return compileComponent(tn)
	case unaryNode:
		return compileUnaryOperator(tn)
	case binaryNode:
		return compileBinary(tn)
	}
	return failing(fmt.Errorf("evaluator: internal error: unhandled node type %T", n))
}

func compileOwnReader(n ownReaderNode) code {
	call := compile(n.call)
	if call.constant {
		return call
	}
	run := call.asRun()
	return running(func(ctx *Context) (Value, error) {
		if ctx.ReaderScl == 0 { // the redirection names the reader itself
			return run(ctx)
		}
		scl, isIkemen := ctx.ReaderScl, ctx.ReaderIsIkemen
		ctx.ReaderScl, ctx.ReaderIsIkemen = ctx.Scl(), ctx.RunsIkemenStates()
		v, err := run(ctx)
		ctx.ReaderScl, ctx.ReaderIsIkemen = scl, isIkemen
		return v, err
	})
}

func compileReadersArg(n readersNode) code {
	arg := compile(n.arg)
	if arg.constant {
		return arg
	}
	if arg.read != nil {
		return reading(func(ctx *Context) Value { return arg.read(ctx.runner()) })
	}
	return running(func(ctx *Context) (Value, error) { return arg.run(ctx.runner()) })
}

func compileIdentifier(name string) code {
	if f, ok := intTriggers[name]; ok {
		return readingField(f)
	}
	switch name {
	case "animtime":
		return reading(func(ctx *Context) Value { return intValue(float64(animTime(ctx))) })
	case "ctrl":
		return reading(func(ctx *Context) Value { return boolValue(ctx.HasControl()) })
	case "incustomstate":
		// Ikemen GO: the fighter runs another player's states (a throw's
		// custom state).
		return reading(func(ctx *Context) Value { return boolValue(ctx.InOpponentStates) })
	case "inrunstate":
		// shortcut: the RunState controller is not implemented, so no state
		// is ever run by it.
		return constant(boolValue(false))
	case "hitshakeover":
		return reading(func(ctx *Context) Value { return boolValue(ctx.GetHit.HitShakeTime <= 0) })
	case "hitover":
		return reading(func(ctx *Context) Value { return boolValue(!ctx.GetHit.Active || ctx.GetHit.HitTime < 0) })
	case "random":
		return running(func(ctx *Context) (Value, error) { return intValue(float64(drawRandom(ctx))), nil })
	case "animelem":
		return failing(fmt.Errorf("evaluator: AnimElem must be compared to an element number, e.g. AnimElem = 3"))
	case "command":
		return failing(fmt.Errorf(`evaluator: Command must be compared to a quoted command name, e.g. Command = "holdback"`))
	case "gamemode":
		return failing(fmt.Errorf("evaluator: GameMode must be compared to a quoted name, e.g. GameMode = \"versus\""))
	case "statetype", "movetype", "p2statetype", "p2movetype", "prevstatetype", "prevmovetype", "physics":
		return failing(fmt.Errorf("evaluator: %s must be compared to a state letter, e.g. StateType = S", name))
	case "hitdefattr":
		return failing(fmt.Errorf("evaluator: HitDefAttr must be compared to an attribute, e.g. HitDefAttr = SCA, NA"))
	}
	if axisTriggers[name] {
		return failing(fmt.Errorf("evaluator: %s needs an axis, e.g. %s X", name, name))
	}
	if f := fighterTrigger(name); f != nil {
		return reading(f)
	}
	return failing(&UnknownTriggerError{Name: name})
}

func compileCall(n callNode) code {
	switch n.name {
	case "var", "sysvar", "fvar", "sysfvar":
		return compileVariable(n)
	case "const":
		return compileConst(n)
	case "map":
		return compileMap(n)
	case "mugenversion":
		return compileMugenVersion(n)
	case "jugglepoints":
		// char.go:5933-5946: the juggle points left on target id, the
		// maximum data.airjuggle when id is not a target.
		// shortcut: the engine does not spend juggle points yet, so the
		// maximum is returned for a target too.
		if len(n.args) != 1 {
			return failing(fmt.Errorf("evaluator: JugglePoints() expects 1 argument, got %d", len(n.args)))
		}
		return apply(compile(n.args[0]), func(ctx *Context, _ Value) Value {
			return intValue(ctx.Consts.Lookup("data.airjuggle").Number)
		})
	case "gethitvar":
		return compileGetHitVar(n)
	case "inputtime":
		return compileInputTime(n)
	case "palfxvar":
		return compilePalFXVar(n)
	case "ifelse":
		return compileIfElse(n)
	case "cond":
		return compileCond(n)
	}
	if c, known := compileFighterCall(n); known {
		return c
	}
	if isHostTrigger(n.name) {
		return compileHostVariable(n)
	}
	return failing(&UnknownTriggerError{Name: n.name, Call: true})
}

// compileVariable is var(N) and its kind. An index written as a number, by far
// the most common, reads its slot directly.
func compileVariable(n callNode) code {
	if len(n.args) != 1 {
		return failing(fmt.Errorf("evaluator: %s() expects 1 argument, got %d", n.name, len(n.args)))
	}
	index := compile(n.args[0])
	if index.constant {
		if f, ok := varField(n.name, index.value.Int()); ok {
			return readingField(f)
		}
		if c, ok := compileFloatVariable(n.name, index.value.Int()); ok {
			return c
		}
	}
	return apply(index, func(ctx *Context, idx Value) Value { return ctx.variable(n.name, idx.Int()) })
}

// compileFloatVariable is fvar(idx) or sysfvar(idx), ok false for another kind or an
// index past the fixed slots (see Context.ExtraVars).
func compileFloatVariable(kind string, idx int) (c code, ok bool) {
	switch {
	case idx < 0:
		return code{}, false
	case kind == "fvar" && idx < maxFVars:
		c = reading(func(ctx *Context) Value { return floatValue(float64(ctx.FVars[idx])) })
		c.onOpponent = func(o *Opponent) Value { return floatValue(float64(o.FVars[idx])) }
		return c, true
	case kind == "sysfvar" && idx < maxSysFVars:
		return reading(func(ctx *Context) Value { return floatValue(float64(ctx.SysFVars[idx])) }), true
	}
	return code{}, false
}

// compileAssign runs "var(i) := v" and friends, in Ikemen GO's order (index
// pushed first, then the value; compiler.go:1331-1345) and returns the
// stored value as char.go:8333 varSet does.
func compileAssign(n assignNode) code {
	value := compile(n.value).asRun()
	if n.target == "map" {
		return compileMapAssign(n, value)
	}
	index := compile(n.index).asRun()
	return running(func(ctx *Context) (Value, error) {
		idx, err := index(ctx)
		if err != nil {
			return Value{}, err
		}
		v, err := value(ctx)
		if err != nil {
			return Value{}, err
		}
		return ctx.assignFromExpression(n.target, idx.Int(), v)
	})
}

// assignFromExpression is "var(1) := v" on the fighter, which behind a redirection is another than the reader.
func (c *Context) assignFromExpression(target string, idx int, v Value) (Value, error) {
	stored, err := c.AssignVar(target, idx, v)
	reader := c.runner()
	if err != nil || reader == c || stored.Kind == KindUndefined {
		return stored, err
	}
	to := TargetRef{Slot: c.selfSlot(), Serial: c.HelperSerial}
	return stored, reader.WriteVarOf(to, VarOp{Target: target, Index: idx, Value: stored})
}

// compileMapAssign runs "map(name) := v": the value is stored under the name,
// written as an identifier or a quoted string, and is the expression's value.
func compileMapAssign(n assignNode, value runFunc) code {
	name, ok := writtenName(n.index)
	if !ok {
		return failing(fmt.Errorf("evaluator: map assignment expects a name, e.g. map(combo) := 1"))
	}
	return running(func(ctx *Context) (Value, error) {
		v, err := value(ctx)
		if err != nil {
			return Value{}, err
		}
		ctx.SetMap(name, v)
		return v, nil
	})
}

// writtenName is a name read as written, an identifier or a quoted string.
func writtenName(n node) (string, bool) {
	switch arg := n.(type) {
	case identifierNode:
		return arg.name, true
	case stringNode:
		return arg.value, true
	}
	return "", false
}

// compileMap reads a named variable: map(name) or map("name") (bytecode.go:
// 3829-3831, compiler.go:5197-5230).
func compileMap(n callNode) code {
	if len(n.args) != 1 {
		return failing(fmt.Errorf("evaluator: Map() expects 1 argument, got %d", len(n.args)))
	}
	name, ok := writtenName(n.args[0])
	if !ok {
		return failing(fmt.Errorf("evaluator: Map() expects a name, e.g. Map(combo) or Map(\"combo\")"))
	}
	return reading(func(ctx *Context) Value { return ctx.MapValue(name) })
}

// compileMugenVersion is MugenVersion(major|minor) (compiler.go:5370-5384,
// bytecode.go:3887-3892).
func compileMugenVersion(n callNode) code {
	if len(n.args) == 1 {
		if id, ok := n.args[0].(identifierNode); ok {
			switch id.name {
			case "major":
				return reading(func(ctx *Context) Value { return intValue(float64(ctx.MugenVersion[0])) })
			case "minor":
				return reading(func(ctx *Context) Value { return intValue(float64(ctx.MugenVersion[1])) })
			}
		}
	}
	return failing(fmt.Errorf("evaluator: MugenVersion() expects major or minor"))
}

// compileIfElse is IfElse(c, a, b). All three arguments are evaluated, in
// order, before one is chosen, as Ikemen GO compiles it (compiler.go:
// 1852-1886): a Random in the branch not taken still draws.
func compileIfElse(n callNode) code {
	if len(n.args) != 3 {
		return failing(fmt.Errorf("evaluator: IfElse() expects 3 arguments, got %d", len(n.args)))
	}
	cond, then, otherwise := compile(n.args[0]), compile(n.args[1]), compile(n.args[2])
	if cond.read != nil && then.read != nil && otherwise.read != nil {
		return reading(chooseRead(cond, then, otherwise))
	}
	first, second, third := cond.asRun(), then.asRun(), otherwise.asRun()
	return running(func(ctx *Context) (Value, error) {
		c, err := first(ctx)
		if err != nil {
			return Value{}, err
		}
		a, err := second(ctx)
		if err != nil {
			return Value{}, err
		}
		b, err := third(ctx)
		if err != nil {
			return Value{}, err
		}
		if c.Bool() {
			return a, nil
		}
		return b, nil
	})
}

// compileCond is Cond(c, a, b): the condition, then only the branch it
// picks, as Ikemen GO compiles it with jumps (compiler.go:1888-1940), so a
// Random or := in the other branch does not run. IfElse evaluates all three.
func compileCond(n callNode) code {
	if len(n.args) != 3 {
		return failing(fmt.Errorf("evaluator: Cond() expects 3 arguments, got %d", len(n.args)))
	}
	cond, then, otherwise := compile(n.args[0]), compile(n.args[1]), compile(n.args[2])
	if cond.read != nil && then.read != nil && otherwise.read != nil {
		return reading(chooseRead(cond, then, otherwise))
	}
	first, second, third := cond.asRun(), then.asRun(), otherwise.asRun()
	return running(func(ctx *Context) (Value, error) {
		c, err := first(ctx)
		if err != nil {
			return Value{}, err
		}
		if c.Bool() {
			return second(ctx)
		}
		return third(ctx)
	})
}

// chooseRead is IfElse and Cond of three parts that only read: which ones are
// evaluated cannot be told.
func chooseRead(cond, then, otherwise code) readFunc {
	return func(ctx *Context) Value {
		if cond.read(ctx).Bool() {
			return then.read(ctx)
		}
		return otherwise.read(ctx)
	}
}

func compileUnaryOperator(n unaryNode) code {
	operand := compile(n.operand)
	switch n.op {
	case "!":
		if operand.isField {
			return reading(func(ctx *Context) Value { return boolValue(operand.field.in(ctx) == 0) })
		}
		return apply1(operand, func(v Value) Value {
			if v.Kind == KindUndefined {
				return undefined
			}
			return boolValue(!v.Bool())
		})
	case "-":
		return apply1(operand, func(v Value) Value {
			if v.Kind == KindFloat {
				return floatValue(-v.Number)
			}
			return intValue(float64(-toInt32(v)))
		})
	case "~":
		// bytecode.go:1684 bwnot: on the value as an int32.
		return apply1(operand, func(v Value) Value { return intValue(float64(^toInt32(v))) })
	}
	return failing(fmt.Errorf("evaluator: internal error: unhandled unary operator %q", n.op))
}

func compileBinary(n binaryNode) code {
	if special, ok := compileSpecialComparison(n); ok {
		return special
	}
	left, right := compile(n.left), compile(n.right)
	switch n.op {
	case "&&", "||":
		return compileAndOr(n, left, right)
	case "^^":
		return apply2(left, right, func(a, b Value) Value { return boolValue(a.Bool() != b.Bool()) })
	}
	if op := operatorOf(n.op); op != notComparison {
		return compileComparison(op, left, right)
	}
	if n.op == "**" {
		return compilePower(left, right)
	}
	if f := arithmetic(n.op); f != nil {
		return apply2(left, right, f)
	}
	return failing(fmt.Errorf("evaluator: internal error: unhandled binary operator %q", n.op))
}

// compilePower is **, which depends on the character whose states the fighter runs
// (RunsWinMugenStates): of two constants it still reads the Context.
func compilePower(left, right code) code {
	if left.read != nil && right.read != nil {
		return reading(func(ctx *Context) Value {
			base := left.read(ctx)
			return ctx.power(base, right.read(ctx))
		})
	}
	first, second := left.asRun(), right.asRun()
	return running(func(ctx *Context) (Value, error) {
		base, err := first(ctx)
		if err != nil {
			return Value{}, err
		}
		exponent, err := second(ctx)
		if err != nil {
			return Value{}, err
		}
		return ctx.power(base, exponent), nil
	})
}

// compileSpecialComparison is the comparisons whose operands are not values: a
// state type and a letter, a name or a command and a quoted text. ok is false
// for any other.
func compileSpecialComparison(n binaryNode) (c code, ok bool) {
	not := n.op == "!="
	if !not && n.op != "=" {
		return code{}, false
	}
	// "root,p2movetype = H": a redirected type comparison is read whole on
	// the fighter the redirection names, and so is one of the stage's texts.
	if rn, redirected := n.left.(redirectNode); redirected {
		inner := binaryNode{op: n.op, left: rn.inner, right: n.right}
		_, _, isType := typeComparison(inner)
		_, _, isText := textComparison(inner)
		if isType || isText {
			rn.inner = inner
			return compileRedirect(rn), true
		}
	}
	if trigger, letter, isType := typeComparison(n); isType {
		return compileTypeComparison(trigger, letter, not), true
	}
	if call, text, isText := textComparison(n); isText {
		return compileTextComparison(call, text, not), true
	}
	if name, text, redirect, isName := nameComparison(n); isName {
		return compileNameComparison(name, text, redirect, not), true
	}
	if command, isCommand := commandComparisonTarget(n); isCommand {
		return reading(func(ctx *Context) Value { return boolValue(ctx.ActiveCommands[command] != not) }), true
	}
	return code{}, false
}

// compileAndOr is && and ||. A CNS trigger evaluates both operands (Ikemen GO
// compiles them as OC_bland/OC_blor inside a state controller,
// compiler.go:6042-6045, 6086-6090), so a Random on the right draws even when
// the left decides; a .zss expression stops early (n.shortCircuit). A right
// operand that only reads is skipped in both.
func compileAndOr(n binaryNode, left, right code) code {
	// decided is the left operand that gives the result alone.
	decided := n.op == "||"
	if left.constant && right.read != nil {
		if left.value.Bool() == decided {
			return constant(boolValue(decided))
		}
		return apply1(right, func(v Value) Value { return boolValue(v.Bool()) })
	}
	if left.read != nil && right.read != nil {
		return reading(func(ctx *Context) Value {
			if left.read(ctx).Bool() == decided {
				return boolValue(decided)
			}
			return boolValue(right.read(ctx).Bool())
		})
	}
	mayStop := n.shortCircuit || right.read != nil
	first, second := left.asRun(), right.asRun()
	return running(func(ctx *Context) (Value, error) {
		a, err := first(ctx)
		if err != nil {
			return Value{}, err
		}
		if mayStop && a.Bool() == decided {
			return boolValue(decided), nil
		}
		b, err := second(ctx)
		if err != nil {
			return Value{}, err
		}
		if a.Bool() == decided {
			return boolValue(decided), nil
		}
		return boolValue(b.Bool()), nil
	})
}

// operator is a comparison operator.
type operator uint8

const (
	notComparison operator = iota
	equal
	notEqual
	less
	greater
	lessOrEqual
	greaterOrEqual
)

func operatorOf(op string) operator {
	switch op {
	case "=":
		return equal
	case "!=":
		return notEqual
	case "<":
		return less
	case ">":
		return greater
	case "<=":
		return lessOrEqual
	case ">=":
		return greaterOrEqual
	}
	return notComparison
}

func compare(op operator, a, b float64) bool {
	switch op {
	case equal:
		return a == b
	case notEqual:
		return a != b
	case less:
		return a < b
	case greater:
		return a > b
	case lessOrEqual:
		return a <= b
	}
	return a >= b
}

// compileComparison compares two values. An int of the Context compared to a
// number, most of what a character writes, is read by the function itself.
func compileComparison(op operator, left, right code) code {
	if left.isField && right.constant {
		field, number := left.field, right.value.Number
		switch op {
		case equal:
			return reading(func(ctx *Context) Value { return boolValue(float64(field.in(ctx)) == number) })
		case notEqual:
			return reading(func(ctx *Context) Value { return boolValue(float64(field.in(ctx)) != number) })
		}
		return reading(func(ctx *Context) Value { return boolValue(compare(op, float64(field.in(ctx)), number)) })
	}
	if left.read != nil && !left.constant && right.constant {
		number := right.value.Number
		return reading(func(ctx *Context) Value { return boolValue(compare(op, left.read(ctx).Number, number)) })
	}
	return apply2(left, right, func(a, b Value) Value { return boolValue(compare(op, a.Number, b.Number)) })
}

// compileInterval checks an interval comparison (Ikemen GO bytecode.go:1863
// rangeCheck): value, then the bounds, are evaluated in order.
func compileInterval(n intervalNode) code {
	value, lo, hi := compile(n.value), compile(n.lo), compile(n.hi)
	if value.isField && lo.constant && hi.constant {
		return reading(func(ctx *Context) Value {
			v := intValue(float64(value.field.in(ctx)))
			return intervalValue(v, lo.value, hi.value, n.loOpen, n.hiOpen, n.not)
		})
	}
	if value.read != nil && lo.read != nil && hi.read != nil {
		return reading(func(ctx *Context) Value {
			v := value.read(ctx)
			low := lo.read(ctx)
			return intervalValue(v, low, hi.read(ctx), n.loOpen, n.hiOpen, n.not)
		})
	}
	first, second, third := value.asRun(), lo.asRun(), hi.asRun()
	return running(func(ctx *Context) (Value, error) {
		v, err := first(ctx)
		if err != nil {
			return Value{}, err
		}
		low, err := second(ctx)
		if err != nil {
			return Value{}, err
		}
		high, err := third(ctx)
		if err != nil {
			return Value{}, err
		}
		return intervalValue(v, low, high, n.loOpen, n.hiOpen, n.not), nil
	})
}

// compileNameComparison is a name comparison on the fighter, or on the one its
// redirection names; through a redirection to a fighter that is not there it is undefined, !=
// as well as = (nameSub's OC_blnot is in the block that is jumped over, v1.0.0,
// compiler.go:1365-1375, bytecode.go:1928-1938).
func compileNameComparison(name, text string, redirect *redirectNode, not bool) code {
	comparison := reading(func(ctx *Context) Value { return boolValue(compareName(name, text, not, ctx)) })
	if redirect == nil {
		return comparison
	}
	if redirect.namesPlayer() {
		// shortcut: the name of a player named by its number, id or index is not
		// read: it equals no text and differs from all. Upgrade with redirectTarget,
		// which knows that player.
		if redirect.arg == nil {
			return constant(boolValue(not))
		}
		return apply(compile(redirect.arg), func(*Context, Value) Value { return boolValue(not) })
	}
	return redirectTo(*redirect, comparison, redirect.p2Kind())
}

// compileOldTime is an oldTimeNode.
func compileOldTime(n oldTimeNode) code {
	op := operatorOf(n.op)
	return apply(compile(n.value), func(ctx *Context, right Value) Value {
		if n.kind == "timemod" {
			return boolValue(compare(op, float64(ctx.Time%n.n), right.Number))
		}
		t := projTime(ctx, n.kind, n.id)
		holds := compare(op, float64(t), right.Number) && (!n.contacted || t >= 0)
		return boolValue(holds != (n.n == 0))
	})
}
