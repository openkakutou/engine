package evaluator

// node is one element of a parsed expression's abstract syntax tree. It
// carries no behavior of its own — eval (in eval.go) walks it to produce a
// Value, matching the rest of this package's separation between parsing
// (lexer.go/parser.go) and evaluation (eval.go).
type node interface {
	isNode()
}

// numberNode is a numeric literal, e.g. "10" or "3.5". isFloat records
// whether the source text contained a decimal point, so evaluation can
// report the MUGEN-typed result (int vs float) the literal actually is.
type numberNode struct {
	value   float64
	isFloat bool
}

// stringNode is a double-quoted string literal, e.g. "holdback". Only
// meaningful as an operand of the Command trigger (see eval.go); evaluated
// in any other position it is a descriptive error, not a panic.
type stringNode struct {
	value string
}

// identifierNode is a bare trigger name, e.g. Time, Ctrl, StateNo,
// Command, or an unrecognized name — unknown names are resolved to a
// descriptive error at evaluation time, not at parse time. name is
// lower-cased by the parser.
type identifierNode struct {
	name string
}

// callNode is a function-style trigger, e.g. var(0), sysvar(1),
// IfElse(cond, a, b), or an unrecognized function name (name is
// lower-cased by the parser).
type callNode struct {
	name string
	args []node
}

// isNameAt reports an argument that is a name, never evaluated: Const(size.height), ExplodVar(1, 0, time).
func (n callNode) isNameAt(i int) bool {
	switch n.name {
	case "const", "map", "mugenversion", "gameoption", "gamevar", "isasserted", "animelemvar", "hitbyattr", "movehitvar", "helpervar", "gethitvar", "inputtime", "stagevar", "stageconst", "spritevar", "drawpal", "zoomvar", "envshakevar", "hitdefvar", "alpha", "ikemenversion":
		return true
	case "palfxvar":
		return readsBGTime(n)
	case "explodvar", "stagebgvar", "projclsnoverlap":
		return i == 2
	case "projvar":
		return i >= 2
	case "soundvar":
		return i == 1
	case "clsnoverlap", "clsnvar":
		return i != 1
	}
	return isHostTrigger(n.name)
}

// readersNode is an argument written after a redirection: it is read on the fighter whose expression it is, not on the
// one the redirection names. "enemy, Var(Var(0))" is the enemy's variable whose number is the reader's var(0)
// (OC_nordrun and OC_rdreset, v1.0.0, bytecode.go:2027-2036, compiler.go:1124-1126, 1183-1185).
type readersNode struct {
	arg node
}

func (readersNode) isNode() {}

// ownReaderNode is a trigger the redirected fighter reads as its own expression: its lengths stay in its space.
// shortcut: the redirections written inside it take their arguments from the fighter that redirected.
type ownReaderNode struct {
	call callNode
}

func (ownReaderNode) isNode() {}

// withReadersArgs is n, redirected, with its arguments read on the reader.
func withReadersArgs(n node) node {
	switch tn := n.(type) {
	case callNode:
		if tn.name == "cond" { // the one trigger read whole on the redirected fighter (OC_run, compiler.go:1770-1772)
			return ownReaderNode{call: tn}
		}
		args := make([]node, len(tn.args))
		for i, arg := range tn.args {
			args[i] = arg
			if !tn.isNameAt(i) {
				args[i] = readersNode{arg: arg}
			}
		}
		return callNode{name: tn.name, args: args}
	case assignNode:
		index := tn.index
		if tn.target != "map" { // a map's index is its name
			index = readersNode{arg: tn.index}
		}
		return assignNode{target: tn.target, index: index, value: readersNode{arg: tn.value}}
	case redirectNode:
		if tn.arg != nil {
			tn.arg = readersNode{arg: tn.arg}
		}
		return tn
	}
	return n
}

// unaryNode is a prefix operator applied to a single operand: "!" (logical
// not), "-" (numeric negation) or "~" (bitwise not).
type unaryNode struct {
	op      string
	operand node
}

// binaryNode is an infix operator applied to two operands: comparison
// (=, !=, <, >, <=, >=), logical (&&, ||, ^^), bitwise (&, |, ^), or
// arithmetic (+, -, *, /, %, **).
type binaryNode struct {
	op          string
	left, right node
	// shortCircuit, set only on && and || parsed by ParseShortCircuit,
	// skips the right operand when the left decides the result.
	shortCircuit bool
}

// componentNode is an axis-qualified trigger such as "Pos Y" or "Vel X":
// the trigger name (lower-cased) followed by a bare axis letter. The parser
// builds it only for the names in axisTriggers.
type componentNode struct {
	name string
	axis byte // 'x', 'y' or 'z'
}

// localNode is a local variable read, "$name" (name lower-cased).
type localNode struct {
	name string
}

// assignNode is "var(i) := v", "sysvar(i) := v", "fvar(i) := v" or
// "sysfvar(i) := v": target is the lower-cased variable function name. Its
// value is the assigned value.
type assignNode struct {
	target string
	index  node
	value  node
}

// animElemNode is "AnimElem = n" or "AnimElem = n[,] op t": the
// AnimElemTime(n) comparison Ikemen GO compiles it to. op is "=" and value 0
// when no second comparison follows (see oldSecondComparison for the comma).
//
// With interval set it is "AnimElem = n, = [lo, hi]" (or "!=", not set):
// AnimElemTime(n) checked against integer bounds, op and value unused.
type animElemNode struct {
	elem  int
	op    string
	value node

	interval       bool
	not            bool
	lo, hi         int
	loOpen, hiOpen bool
}

// intervalNode is "value = [lo, hi]" or "value != [lo, hi]", each bound
// included with "[" "]" and excluded with "(" ")"; not is set for !=.
type intervalNode struct {
	value, lo, hi  node
	loOpen, hiOpen bool
	not            bool
}

func (animElemNode) isNode()   {}
func (intervalNode) isNode()   {}
func (localNode) isNode()      {}
func (assignNode) isNode()     {}
func (componentNode) isNode()  {}
func (numberNode) isNode()     {}
func (stringNode) isNode()     {}
func (identifierNode) isNode() {}
func (callNode) isNode()       {}
func (unaryNode) isNode()      {}
func (binaryNode) isNode()     {}

// oldTimeNode is one of MUGEN's old comparison forms Ikemen GO compiles to a
// time test (compiler.go:4318-4332, 5587-5650): "TimeMod = d, op v" is
// Time % d op v; "ProjHit<id> = 1" is ProjHitTime(id) = 0, with ", op v"
// ProjHitTime(id) op v and at least 0 (contacted; not without the comma,
// compiler.go:5623, 5634-5648), and "= 0" negating either (likewise
// ProjGuarded and ProjContact).
type oldTimeNode struct {
	kind      string // "timemod", "hit", "guarded" or "contact"
	id, n     int
	op        string
	value     node
	contacted bool
}

func (oldTimeNode) isNode() {}

// teamModeNode is "TeamMode = mode" (or !=), compiler.go:4229-4255.
type teamModeNode struct {
	mode string
	not  bool
}

func (teamModeNode) isNode() {}
