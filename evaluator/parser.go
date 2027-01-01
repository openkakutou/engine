package evaluator

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/openkakutou/engine/v2/combat"
)

// Expression is a parsed, evaluable MUGEN CNS trigger/parameter
// expression, as found verbatim in a character.cns Controller's Triggers
// or Parameters (see character/cns's Controller.Triggers/Parameters).
// Parse it once and call Eval as many times as needed — Expression itself
// holds no per-fighter state.
type Expression struct {
	root node
	// code is root compiled: what an evaluation runs.
	code code
	// hasAssign reports a := inside: Eval, which works on a copy of its
	// Context, refuses such an expression instead of dropping the write.
	hasAssign bool
}

// Parse parses a raw MUGEN CNS expression string into an Expression,
// honoring Ikemen GO's operator precedence (lowest to highest: ||, ^^, &&,
// |, ^, &, = and != (with intervals), < > <= >=, + -, * / %, **, unary
// ! - ~). It returns a descriptive error —
// never a panic — for an empty, unbalanced, or otherwise malformed
// expression.
func Parse(expr string) (*Expression, error) {
	return parse(expr, false)
}

// ParseShortCircuit is Parse for a .zss expression: its && and || stop at
// the left operand when it decides the result, as Ikemen GO compiles them
// outside a CNS controller (compiler.go expBoolAnd/expBoolOr with no state
// block: OC_jz/OC_jnz jumps). A CNS trigger evaluates both operands.
func ParseShortCircuit(expr string) (*Expression, error) {
	return parse(expr, true)
}

func parse(expr string, shortCircuit bool) (*Expression, error) {
	toks, err := lex(expr)
	if err != nil {
		return nil, err
	}

	p := &parser{toks: toks, src: expr, shortCircuit: shortCircuit}
	if p.peek().kind == tokEOF {
		return nil, fmt.Errorf("evaluator: empty expression")
	}

	root, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if p.peek().kind != tokEOF {
		return nil, leftoverTokenError{token: p.peek().text, expr: expr}
	}

	return &Expression{root: root, code: compile(root), hasAssign: p.hasAssign}, nil
}

// leftoverTokenError is a token left after a whole expression: Ikemen GO's
// fullExpression refuses it as "Invalid data" (compiler.go:6172-6181).
type leftoverTokenError struct{ token, expr string }

func (e leftoverTokenError) Error() string {
	return fmt.Sprintf("evaluator: unexpected token %q after expression %q", e.token, e.expr)
}

type parser struct {
	toks []token
	pos  int
	// src is the expression text, named in interval errors.
	src string
	// shortCircuit marks the && and || nodes it builds as short-circuiting
	// (see binaryNode.shortCircuit).
	shortCircuit bool
	hasAssign    bool
	// depth is how many values the parser is inside of: a parenthesis or a prefix
	// operator each adds one, to maxParseDepth.
	depth int
}

// maxParseDepth is how deep an expression may nest (parentheses and prefix operators):
// a trigger of a million "(" returns an error instead of exhausting the stack.
// Ikemen GO has no limit but no real character comes near this one.
const maxParseDepth = 1000

func (p *parser) peek() token {
	return p.toks[p.pos]
}

func (p *parser) next() token {
	t := p.toks[p.pos]
	if p.pos < len(p.toks)-1 {
		p.pos++
	}
	return t
}

func (p *parser) peekIsOp(ops ...string) bool {
	t := p.peek()
	if t.kind != tokOp {
		return false
	}
	for _, op := range ops {
		if t.text == op {
			return true
		}
	}
	return false
}

func (p *parser) parseOr() (node, error) {
	return p.parseBinaryLevel(p.parseLogicalXor, "||")
}

func (p *parser) parseLogicalXor() (node, error) {
	return p.parseBinaryLevel(p.parseAnd, "^^")
}

func (p *parser) parseAnd() (node, error) {
	return p.parseBinaryLevel(p.parseBitOr, "&&")
}

func (p *parser) parseBitOr() (node, error) {
	return p.parseBinaryLevel(p.parseBitXor, "|")
}

func (p *parser) parseBitXor() (node, error) {
	return p.parseBinaryLevel(p.parseBitAnd, "^")
}

func (p *parser) parseBitAnd() (node, error) {
	return p.parseBinaryLevel(p.parseEquality, "&")
}

func (p *parser) parseRelational() (node, error) {
	return p.parseBinaryLevel(p.parseAdditive, "<", ">", "<=", ">=")
}

func (p *parser) parseAdditive() (node, error) {
	return p.parseBinaryLevel(p.parseMultiplicative, "+", "-")
}

func (p *parser) parseMultiplicative() (node, error) {
	return p.parseBinaryLevel(p.parsePow, "*", "/", "%")
}

// parsePow is left-associative, as Ikemen GO's expPow loops
// (compiler.go:5739-5769): 2 ** 3 ** 2 is (2 ** 3) ** 2.
func (p *parser) parsePow() (node, error) {
	return p.parseBinaryLevel(p.parseUnary, "**")
}

// parseBinaryLevel parses one left-associative level of Ikemen GO's
// precedence ladder (compiler.go:5739-6127): operands from next, joined by
// any of ops. Only && and || nodes get the parser's shortCircuit flag.
func (p *parser) parseBinaryLevel(next func() (node, error), ops ...string) (node, error) {
	left, err := next()
	if err != nil {
		return nil, err
	}
	for p.peekIsOp(ops...) {
		op := p.next().text
		right, err := next()
		if err != nil {
			return nil, err
		}
		shortCircuit := p.shortCircuit && (op == "&&" || op == "||")
		left = binaryNode{op: op, left: left, right: right, shortCircuit: shortCircuit}
	}
	return left, nil
}

// parseEquality parses = and !=, whose right side may be an interval, as
// Ikemen GO's expEqne does (compiler.go:5945-5985).
func (p *parser) parseEquality() (node, error) {
	left, err := p.parseRelational()
	if err != nil {
		return nil, err
	}
	for p.peekIsOp("=", "!=") {
		op := p.next().text
		if p.peekIsOp("[") || p.peek().kind == tokLParen {
			interval, ok, err := p.parseInterval(left, op == "!=")
			if err != nil {
				return nil, err
			}
			if ok {
				left = interval
				continue
			}
		}
		right, err := p.parseRelational()
		if err != nil {
			return nil, err
		}
		left = binaryNode{op: op, left: left, right: right}
	}
	return left, nil
}

// parseInterval parses "[lo, hi]", "[lo, hi)", "(lo, hi]" or "(lo, hi)"
// compared to value, each bound a full expression (Ikemen GO expRange,
// compiler.go:5855-5943). A "(" with no comma after its first expression is
// a parenthesized operand instead: ok is false and nothing is consumed.
func (p *parser) parseInterval(value node, not bool) (node, bool, error) {
	start := p.pos
	loOpen := p.next().kind == tokLParen
	lo, err := p.parseOr()
	if err != nil {
		return nil, false, p.intervalError(err.Error())
	}
	if p.peek().kind != tokComma {
		if loOpen {
			p.pos = start
			return nil, false, nil
		}
		return nil, false, p.intervalError("missing ','")
	}
	p.next()
	hi, err := p.parseOr()
	if err != nil {
		return nil, false, p.intervalError(err.Error())
	}
	hiOpen, err := p.intervalClose()
	if err != nil {
		return nil, false, err
	}
	return intervalNode{value: value, lo: lo, hi: hi, loOpen: loOpen, hiOpen: hiOpen, not: not}, true, nil
}

// intervalClose consumes an interval's closing "]" or ")" and reports
// whether it excludes the bound.
func (p *parser) intervalClose() (bool, error) {
	if p.peek().kind == tokRParen {
		p.next()
		return true, nil
	}
	if p.peekIsOp("]") {
		p.next()
		return false, nil
	}
	return false, p.intervalError("missing ']' or ')'")
}

func (p *parser) intervalError(reason string) error {
	return fmt.Errorf("evaluator: malformed interval in %q: %s", p.src, reason)
}

// parseUnary parses the prefix operators of Ikemen GO's expValue (!, - and
// ~, compiler.go:1765-1823): each applies to the value right after it, so
// they bind tighter than every binary operator, ** included.
func (p *parser) parseUnary() (node, error) {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > maxParseDepth {
		return nil, fmt.Errorf("evaluator: expression nested more than %d deep", maxParseDepth)
	}
	if p.peekIsOp("!", "-", "~") {
		op := p.next().text
		operand, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return unaryNode{op: op, operand: operand}, nil
	}
	n, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	// A "!" after a value negates it in a CNS trigger (Ikemen GO
	// expPostNot with ignoreMostErrors, compiler.go:5689-5700):
	// "HitShakeOver!" is !HitShakeOver (Cody CVS).
	for !p.shortCircuit && p.peekIsOp("!") {
		p.next()
		n = unaryNode{op: "!", operand: n}
	}
	return n, nil
}

// typeTriggers are the triggers that read their own "= letter" comparison
// (Ikemen GO compiles "movetype = H" as one value): "!MoveType = H" is
// !(MoveType = H), "p2movetype=a+2*p2movetype=h" (Aya) adds two comparisons.
var typeTriggers = map[string]bool{"statetype": true, "movetype": true, "p2statetype": true, "p2movetype": true,
	"prevstatetype": true, "prevmovetype": true, "physics": true}

// withTypeComparison is operand with the "= letter" or "!= letter" that
// follows it when it is a type trigger, or the '= "text"' when it is a name
// trigger (nameTriggers), else operand. In a CNS expression Ikemen GO skips
// any token before a name trigger's "=" (checkEquality): Shion's
// 'P2Name! = "millia"' is P2Name = "millia".
func (p *parser) withTypeComparison(operand node) node {
	id, ok := operand.(identifierNode)
	if ok && nameTriggers[id.name] {
		return p.withNameComparison(id)
	}
	if !ok || !typeTriggers[id.name] || !p.peekIsOp("=", "!=") {
		return operand
	}
	if p.pos+1 >= len(p.toks) || p.toks[p.pos+1].kind != tokIdent {
		return operand
	}
	op := p.next().text
	letter := p.next().text
	return binaryNode{op: op, left: id, right: identifierNode{name: strings.ToLower(letter)}}
}

// withNameComparison is a name trigger with its comparison: the tokens
// before an operator ending in "=" skipped in a CNS expression, a "!="
// negating, any other read as "=".
func (p *parser) withNameComparison(id identifierNode) node {
	start := p.pos
	if !p.peekIsOp("=", "!=") && !p.skipToOldEquality() {
		return id
	}
	op := p.next().text
	if p.peek().kind != tokString {
		p.pos = start
		return id
	}
	if op != "!=" {
		op = "="
	}
	return binaryNode{op: op, left: id, right: stringNode{value: p.next().text}}
}

func (p *parser) parsePrimary() (node, error) {
	t := p.peek()
	switch t.kind {
	case tokNumber:
		p.next()
		v, err := strconv.ParseFloat(t.text, 64)
		if err != nil && v == 0 {
			return nil, fmt.Errorf("evaluator: invalid numeric literal %q: %w", t.text, err)
		}
		isFloat := strings.Contains(t.text, ".")
		if !isFloat {
			// (number, v1.0.0, compiler.go:709-715; projhits = 999999999999999999999999999999999
			// in the match ramlethal-ex-moves-2)
			v = min(max(v, math.MinInt32), math.MaxInt32)
		}
		return numberNode{value: v, isFloat: isFloat}, nil

	case tokString:
		p.next()
		return stringNode{value: t.text}, nil

	case tokIdent:
		p.next()
		n, err := p.parseIdentifierOrCall(t.text)
		if err != nil {
			return nil, err
		}
		return p.withTypeComparison(n), nil

	case tokLocal:
		p.next()
		name := strings.ToLower(t.text)
		if !validLocalName(name) || name == "_" {
			return nil, fmt.Errorf("evaluator: invalid local variable name %q", "$"+t.text)
		}
		if p.peekIsOp(":=") {
			return nil, fmt.Errorf("evaluator: local variable assignment with := is not possible in an expression (%q)", "$"+t.text)
		}
		return localNode{name: name}, nil

	case tokLParen:
		p.next()
		inner, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		if p.peek().kind != tokRParen {
			return nil, fmt.Errorf("evaluator: expected ')' but found %q", p.peek().text)
		}
		p.next()
		return inner, nil

	case tokEOF:
		return nil, fmt.Errorf("evaluator: unexpected end of expression")

	default:
		return nil, fmt.Errorf("evaluator: unexpected token %q", t.text)
	}
}

// parseIdentifierOrCall resolves an already-consumed identifier token
// (name) into either a plain identifierNode, or -- if immediately followed
// by '(' -- a callNode wrapping its parsed argument list. The node's name is
// lower-cased here, once, so evaluation never has to (MUGEN trigger names
// are case-insensitive).
func (p *parser) parseIdentifierOrCall(name string) (node, error) {
	special, err := p.parseSpecialForm(name)
	if special != nil || err != nil {
		return special, err
	}
	lower := strings.ToLower(name)
	if _, isRedirect := redirectKinds[lower]; isRedirect {
		return p.parseRedirect(lower)
	}
	if p.peek().kind != tokLParen {
		return identifierNode{name: lower}, nil
	}
	special, err = p.parseSpecialCall(lower)
	if special != nil || err != nil {
		return special, err
	}
	return p.parseCallOrAssign(name, lower)
}

// parseSpecialForm reads the names that Ikemen GO reads with a syntax of their own, before the redirections and
// the ordinary calls. It returns nil, nil when name is none of them.
func (p *parser) parseSpecialForm(name string) (node, error) {
	lower := strings.ToLower(name)
	if axisTriggers[lower] && p.peek().kind == tokIdent {
		axis := strings.ToLower(p.peek().text)
		if axis == "x" || axis == "y" || axis == "z" {
			p.next()
			return componentNode{name: lower, axis: axis[0]}, nil
		}
	}
	// "Alpha source" (v1.0.0, compiler.go:5185-5194).
	if strings.EqualFold(name, "alpha") && p.peek().kind == tokIdent {
		return callNode{name: "alpha", args: []node{identifierNode{name: strings.ToLower(p.next().text)}}}, nil
	}
	// Ikemen GO reads every AnimElem as the old-style trigger, skipping any
	// token before the one ending in "=" (compiler.go:951-971, 4297).
	if strings.EqualFold(name, "animelem") && (p.peekIsOp("=", "!=", "<", ">", "<=", ">=") || p.skipToOldEquality()) {
		return p.parseAnimElem()
	}
	if strings.EqualFold(name, "hitdefattr") && p.peekIsOp("=", "!=") {
		return p.parseHitDefAttr(attrOfHitDef)
	}
	if strings.EqualFold(name, "reversaldefattr") && p.peekIsOp("=", "!=") {
		return p.parseHitDefAttr(attrOfReversalDef)
	}
	if lower == "teammode" && p.peekIsOp("=", "!=") && p.pos+1 < len(p.toks) && p.toks[p.pos+1].kind == tokIdent {
		not := p.next().text == "!="
		return teamModeNode{mode: strings.ToLower(p.next().text), not: not}, nil
	}
	// "ProjHit(1201) = 1": an id in parentheses is gibberish Ikemen GO reads as the id 0, any projectile, and
	// skips up to the operator (readOldProjectileID, v1.0.0, compiler.go:1243-1247; the match drill-projectiles).
	// shortcut: without an operator Ikemen GO refuses the expression, which is 0 here.
	if kind, _, ok := oldTimeTrigger(lower); ok && kind != "timemod" && p.peek().kind == tokLParen {
		if p.skipToOldEquality() {
			return p.parseOldTime(kind, 0)
		}
		if _, err := p.parseCallArgs(name); err != nil {
			return nil, err
		}
		return numberNode{}, nil
	}
	if kind, id, ok := oldTimeTrigger(lower); ok && p.skipToOldEquality() {
		return p.parseOldTime(kind, id)
	}
	// Command takes its "= \"name\"" at once (Ikemen GO eqne,
	// compiler.go:2197-2238), so "Time = command = \"x\"" (kfm.cns state
	// 1300) is Time = (command = "x").
	// checkEquality skips any token before the "=" (compiler.go:951-966).
	if strings.EqualFold(name, "command") {
		start := p.pos
		atEquality := p.peekOldEquality() || p.peekIsOp("!=") || p.skipToOldEquality()
		if atEquality && p.pos+1 < len(p.toks) && p.toks[p.pos+1].kind == tokString {
			op := p.next().text
			if op != "!=" {
				op = "=" // any other operator ending in "=" (compiler.go:951-971)
			}
			text := p.next().text
			return binaryNode{op: op, left: identifierNode{name: "command"}, right: stringNode{value: text}}, nil
		}
		p.pos = start
	}
	return nil, nil
}

// parseSpecialCall reads the calls of lower, followed by "(", that Ikemen GO reads with a syntax of their own. It
// returns nil, nil when lower is none of them.
func (p *parser) parseSpecialCall(lower string) (node, error) {
	if lower == "gethitvar" && p.namesOneWord() {
		return p.parseGetHitVar()
	}
	if lower == "movehitvar" && p.namesOneWord() {
		p.next()
		variable := strings.ToLower(p.next().text)
		p.next()
		return callNode{name: lower, args: []node{identifierNode{name: variable}}}, nil
	}
	if lower == "explodvar" || lower == "projvar" {
		return p.parseIndexedVar(lower)
	}
	if lower == "hitdefvar" {
		return p.parseHitDefVar()
	}
	if lower == "inputtime" && p.namesOneWord() {
		return p.parseInputTime()
	}
	return nil, nil
}

// parseCallOrAssign reads the arguments of the call name, and the ":=" that assigns it when it is a variable or a map.
func (p *parser) parseCallOrAssign(name, lower string) (node, error) {
	args, err := p.parseCallArgs(name)
	if err != nil {
		return nil, err
	}
	call := callNode{name: lower, args: args}
	if !p.peekIsOp(":=") {
		return call, nil
	}
	switch call.name {
	case "var", "sysvar", "fvar", "sysfvar", "map":
	default:
		return nil, fmt.Errorf("evaluator: %q cannot be assigned with :=; only var, sysvar, fvar, sysfvar and map can", name)
	}
	if len(args) != 1 {
		return nil, fmt.Errorf("evaluator: %s() expects 1 argument, got %d", call.name, len(args))
	}
	p.next() // consume ':='
	// The right side is Ikemen GO's expEqne (compiler.go:1331-1340): a
	// comparison or tighter, not && or ||.
	value, err := p.parseEquality()
	if err != nil {
		return nil, err
	}
	p.hasAssign = true
	return assignNode{target: call.name, index: args[0], value: value}, nil
}

// validLocalName reports whether name matches [a-z_][0-9a-z_]*, Ikemen GO's
// varNameCheck (compiler.go:7695).
func validLocalName(name string) bool {
	if name == "" || (name[0] != '_' && (name[0] < 'a' || name[0] > 'z')) {
		return false
	}
	for i := 1; i < len(name); i++ {
		c := name[i]
		if c != '_' && (c < 'a' || c > 'z') && !isDigit(c) {
			return false
		}
	}
	return true
}

// parseCallArgs parses a parenthesized, comma-separated argument list for a
// call to name, starting at the '(' peek() must currently be positioned on
// and consuming through the matching ')'.
func (p *parser) parseCallArgs(name string) ([]node, error) {
	p.next() // consume '('
	var args []node
	if p.peek().kind != tokRParen {
		for {
			arg, err := p.parseOr()
			if err != nil {
				return nil, err
			}
			args = append(args, arg)
			if p.peek().kind == tokComma {
				p.next()
				continue
			}
			break
		}
	}
	if p.peek().kind != tokRParen {
		return nil, fmt.Errorf("evaluator: expected ')' to close call to %q", name)
	}
	p.next() // consume ')'
	return args, nil
}

// peekOldEquality reports the operator an old-style trigger (AnimElem,
// TimeMod, ProjHit...) takes before its number: "=", and in a CNS
// expression any operator ending in "=" (">=", "<=", "!="), which Ikemen GO
// reads as "=" there (checkEquality with ignoreMostErrors,
// compiler.go:951-971, 1296-1311).
func (p *parser) peekOldEquality() bool {
	if p.peekIsOp("=") {
		return true
	}
	return !p.shortCircuit && p.peekIsOp(">=", "<=", "!=")
}

// oldSecondComparison reports whether an old-style trigger has a second
// comparison, and skips the comma before it. Ikemen GO makes that comma
// optional before an operator: "AnimElem = 2 > 0" is "AnimElem = 2, > 0"
// (evaluateComparison, compiler.go:1057-1139).
func (p *parser) oldSecondComparison() bool {
	if p.peek().kind == tokComma {
		p.next()
		return true
	}
	return p.peekIsOp("=", "!=", "<", ">", "<=", ">=", "[")
}

// secondOperator takes the operator of an old-style trigger's second
// comparison, "=" and not written when there is none. In a CNS expression what
// stands between it and the number is skipped (compareValues,
// compiler.go:1043-1055): "< = 80" is < 80, ">=, 1" is >= 1.
func (p *parser) secondOperator() (op string, written bool) {
	if !p.peekIsOp("=", "!=", "<", ">", "<=", ">=") {
		return "=", false
	}
	op = p.next().text
	for !p.shortCircuit && (p.peek().kind == tokComma || p.peekIsOp("=", "!=", "<", ">", "<=", ">=")) {
		p.next()
	}
	return op, true
}

// parseAnimElem parses what follows the AnimElem trigger: "= n" and an
// optional "[,] op t" (see oldSecondComparison; Ikemen GO's old-style trigger,
// compiler.go:1296-1311 and 4297-4318). The first comparison is "=" with a positive integer; after the
// comma the operator may be omitted, meaning "=".
func (p *parser) parseAnimElem() (node, error) {
	if !p.peekOldEquality() {
		return nil, fmt.Errorf("evaluator: AnimElem only supports '=' before the element number, not %q", p.peek().text)
	}
	p.next()
	tok := p.peek()
	elem, err := strconv.Atoi(tok.text)
	if tok.kind != tokNumber || err != nil {
		return nil, fmt.Errorf("evaluator: AnimElem expects an integer element number, got %q", tok.text)
	}
	if elem <= 0 {
		return nil, fmt.Errorf("evaluator: AnimElem must be greater than 0")
	}
	p.next()
	if !p.oldSecondComparison() {
		return animElemNode{elem: elem, op: "=", value: numberNode{}}, nil
	}
	op, written := p.secondOperator()
	if !written && p.nothingToCompare() {
		// A comma and nothing to compare with: 0 (compiler.go:1115-1134).
		return animElemNode{elem: elem, op: "=", value: numberNode{}}, nil
	}
	if (op == "=" || op == "!=") && (p.peekIsOp("[") || p.peek().kind == tokLParen) {
		return p.parseAnimElemInterval(elem, op == "!=")
	}
	value, err := p.parseAdditive()
	if err != nil {
		return nil, err
	}
	return animElemNode{elem: elem, op: op, value: value}, nil
}

// nothingToCompare reports whether the old-style comparison ends at its comma:
// the expression, its parenthesis, its argument or its operand is over.
func (p *parser) nothingToCompare() bool {
	switch p.peek().kind {
	case tokEOF, tokRParen, tokComma:
		return true
	}
	return p.peekIsOp("&&", "||", "^^")
}

// oldTimeTrigger recognizes TimeMod and the ProjHit<id>, ProjGuarded<id>
// and ProjContact<id> forms (compiler.go:5590-5592), the id being digits.
func oldTimeTrigger(name string) (kind string, id int, ok bool) {
	if name == "timemod" {
		return "timemod", 0, true
	}
	if strings.HasSuffix(name, "time") && strings.HasPrefix(name, "proj") {
		return "", 0, false // ProjHitTime and its siblings are triggers of their own
	}
	for _, k := range [...]string{"projhit", "projguarded", "projcontact"} {
		rest, found := strings.CutPrefix(name, k)
		if !found {
			continue
		}
		// Only a fully numeric suffix is an id; any other reads 0 with a
		// warning (readOldProjectileID, compiler.go:1251-1276): Sagat's
		// "projguardede" is ProjGuarded0.
		n := 0
		for _, c := range rest {
			if c < '0' || c > '9' {
				return strings.TrimPrefix(k, "proj"), 0, true
			}
			n = n*10 + int(c-'0')
		}
		return strings.TrimPrefix(k, "proj"), n, true
	}
	return "", 0, false
}

// skipToOldEquality moves to the operator an old-style trigger takes before
// its number: in a CNS expression Ikemen GO skips any token before one
// ending in "=" (checkEquality with ignoreMostErrors, compiler.go:951-971),
// so Robert's "projhitid[3001] = 1" is ProjHit0 = 1. It reports false, and
// moves nothing, when there is none.
func (p *parser) skipToOldEquality() bool {
	start := p.pos
	for p.pos < len(p.toks) {
		if p.peekOldEquality() {
			return true
		}
		if p.shortCircuit || p.peek().kind == tokEOF {
			break
		}
		p.next()
	}
	p.pos = start
	return false
}

// parseOldTime parses "= n" and an optional "[,] op value" after an old time
// trigger (parseOldAnimElemStyle, then evaluateComparison).
func (p *parser) parseOldTime(kind string, id int) (node, error) {
	p.next() // "="
	tok := p.next()
	n, err := strconv.Atoi(tok.text)
	if tok.kind != tokNumber || err != nil {
		return nil, fmt.Errorf("evaluator: %s expects an integer after '=', got %q", kind, tok.text)
	}
	if kind == "timemod" && n <= 0 {
		return nil, fmt.Errorf("evaluator: TimeMod must be greater than 0")
	}
	node := oldTimeNode{kind: kind, id: id, n: n, op: "=", value: numberNode{}}
	contacted := p.peek().kind == tokComma
	if !p.oldSecondComparison() {
		return node, nil
	}
	node.op, _ = p.secondOperator()
	if kind == "timemod" && (node.op == "=" || node.op == "!=") && (p.peekIsOp("[") || p.peek().kind == tokLParen) {
		rest := binaryNode{op: "%", left: identifierNode{name: "time"}, right: numberNode{value: float64(n)}}
		interval, ok, err := p.parseInterval(rest, node.op == "!=")
		if ok || err != nil {
			return interval, err
		}
	}
	value, err := p.parseAdditive()
	if err != nil {
		return nil, err
	}
	node.value, node.contacted = value, contacted
	return node, nil
}

// parseAnimElemInterval parses the "[lo, hi]" after AnimElem's comma: unlike
// a general interval, its bounds are integer literals (Ikemen GO intRange,
// compiler.go:973-1041, via evaluateComparison :1096-1121).
func (p *parser) parseAnimElemInterval(elem int, not bool) (node, error) {
	n := animElemNode{elem: elem, interval: true, not: not}
	n.loOpen = p.next().kind == tokLParen
	lo, err := p.intervalInt()
	if err != nil {
		return nil, err
	}
	if p.peek().kind != tokComma {
		return nil, p.intervalError("missing ','")
	}
	p.next()
	hi, err := p.intervalInt()
	if err != nil {
		return nil, err
	}
	if n.hiOpen, err = p.intervalClose(); err != nil {
		return nil, err
	}
	n.lo, n.hi = lo, hi
	return n, nil
}

// intervalInt reads an integer literal bound, optionally negative.
func (p *parser) intervalInt() (int, error) {
	sign := 1
	if p.peekIsOp("-") {
		p.next()
		sign = -1
	}
	tok := p.next()
	v, err := strconv.Atoi(tok.text)
	if tok.kind != tokNumber || err != nil {
		return 0, p.intervalError(fmt.Sprintf("expected an integer bound, got %q", tok.text))
	}
	return sign * v, nil
}

// namesOneWord reports "(word)" next.
func (p *parser) namesOneWord() bool {
	return p.pos+2 < len(p.toks) && p.toks[p.pos].kind == tokLParen && p.toks[p.pos+1].kind == tokIdent && p.toks[p.pos+2].kind == tokRParen
}

// parseIndexedVar parses "(id, index, variable)" after ExplodVar or ProjVar, a variable of an axis being two words,
// "vel y" (v1.0.0, compiler.go:2373-2375, 3303-3528).
func (p *parser) parseIndexedVar(trigger string) (node, error) {
	p.next()
	id, err := p.parseArgBeforeComma(trigger)
	if err != nil {
		return nil, err
	}
	index, err := p.parseArgBeforeComma(trigger)
	if err != nil {
		return nil, err
	}
	name := p.next()
	if name.kind != tokIdent {
		return nil, fmt.Errorf("evaluator: %s() expects a variable name", trigger)
	}
	variable := strings.ToLower(name.text)
	if p.peek().kind == tokIdent {
		variable += " " + strings.ToLower(p.next().text)
	}
	if p.next().kind != tokRParen {
		return nil, fmt.Errorf("evaluator: missing ')' in %s", trigger)
	}
	call := callNode{name: trigger, args: []node{id, index, identifierNode{name: variable}}}
	isFlag := trigger == "projvar" && (variable == "attr" || variable == "guardflag" || variable == "hitflag")
	if !isFlag {
		return call, nil
	}
	mask, err := p.parseFlagMask(trigger, variable)
	if err != nil {
		return nil, err
	}
	call.args = append(call.args, numberNode{value: float64(mask)})
	return call, nil
}

// parseFlagMask parses "= HLA" or "= SCA, NP" after a ProjVar or a HitDefVar that is a flag, "!=" being every other flag (v1.0.0,
// compiler.go:1355-1414, 3496-3522).
func (p *parser) parseFlagMask(trigger, variable string) (int32, error) {
	if !p.peekIsOp("=", "!=") {
		return 0, fmt.Errorf("evaluator: %s(%s) must be compared to flags with = or !=", trigger, variable)
	}
	var mask int32
	var isNot bool
	if variable == "attr" {
		attr, not, _, err := p.parseComparedAttr()
		if err != nil {
			return 0, err
		}
		mask, isNot = attr, not
	} else {
		isNot = p.next().text == "!="
		letters := p.next()
		flags, ok := combat.ParseFlags(letters.text)
		if letters.kind != tokIdent || !ok {
			return 0, fmt.Errorf("evaluator: %s(%s): invalid flags %q", trigger, variable, letters.text)
		}
		mask = flags
		// The sign of the flags is glued to them.
		if p.peekIsOp("+", "-") {
			sign, _ := combat.ParseFlags(p.next().text)
			mask |= sign
		}
	}
	if isNot {
		return ^mask, nil
	}
	return mask, nil
}

// parseHitDefVar parses "(variable)" after HitDefVar, and the flags a guardflag or a hitflag is compared to.
func (p *parser) parseHitDefVar() (node, error) {
	p.next()
	name := p.next()
	if name.kind != tokIdent {
		return nil, fmt.Errorf("evaluator: HitDefVar() expects a variable name")
	}
	if p.next().kind != tokRParen {
		return nil, fmt.Errorf("evaluator: missing ')' in HitDefVar")
	}
	variable := strings.ToLower(name.text)
	call := callNode{name: "hitdefvar", args: []node{identifierNode{name: variable}}}
	if variable != "guardflag" && variable != "hitflag" {
		return call, nil
	}
	mask, err := p.parseFlagMask("hitdefvar", variable)
	if err != nil {
		return nil, err
	}
	call.args = append(call.args, numberNode{value: float64(mask)})
	return call, nil
}

func (p *parser) parseArgBeforeComma(trigger string) (node, error) {
	arg, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if p.next().kind != tokComma {
		return nil, fmt.Errorf("evaluator: missing ',' in %s", trigger)
	}
	return arg, nil
}

// parseGetHitVar parses "(variable)" after GetHitVar: a name, even one that is a redirection elsewhere, as playerid.
func (p *parser) parseGetHitVar() (node, error) {
	p.next()
	variable := strings.ToLower(p.next().text)
	p.next()
	if variable == "attr" && p.peekIsOp("=", "!=") {
		return p.parseHitDefAttr(attrOfHitTaken)
	}
	return callNode{name: "gethitvar", args: []node{identifierNode{name: variable}}}, nil
}

// parseHitDefAttr parses what follows the HitDefAttr trigger, or another that compares the attr of.
func (p *parser) parseHitDefAttr(of attrSource) (node, error) {
	attr, not, isMalformed, err := p.parseComparedAttr()
	if err != nil {
		return nil, err
	}
	if isMalformed {
		return numberNode{}, nil
	}
	return hitDefAttrNode{attr: attr, not: not, of: of}, nil
}

// parseComparedAttr parses "= attr" or "!= attr", the attr being a word of state types and any number of attack
// classes after commas, bare or in quotes (Ikemen GO compiler.go:1510-1535,
// 830-897). A comma followed by a word that is no attack class ends the
// attribute, as trgAttr stops there.
func (p *parser) parseComparedAttr() (attr int32, not, isMalformed bool, err error) {
	not = p.next().text == "!="
	tok := p.next()
	var text string
	switch tok.kind {
	case tokString:
		text = tok.text
	case tokIdent:
		text = tok.text
		for p.peek().kind == tokComma && p.toks[p.pos+1].kind == tokIdent {
			if _, ok := attackClass(p.toks[p.pos+1].text); !ok {
				break
			}
			p.next()
			text += "," + p.next().text
		}
	case tokComma:
		// No state letters ("HitDefAttr = ,AT", Baiken EX): Ikemen GO warns
		// and reads false for a malformed attr in a CNS expression
		// (compiler.go:3043-3052); its attack classes are consumed.
		p.pos--
		for p.peek().kind == tokComma && p.toks[p.pos+1].kind == tokIdent {
			if _, ok := attackClass(p.toks[p.pos+1].text); !ok {
				break
			}
			p.next()
			p.next()
		}
		return 0, not, true, nil
	default:
		return 0, not, false, fmt.Errorf("evaluator: HitDefAttr expects an attribute such as SCA, NA after the operator, got %q", tok.text)
	}
	attr, err = ParseAttr(text, false)
	return attr, not, false, err
}

// parseRedirect parses a redirection keyword already consumed: an optional
// "(index)", a comma and the trigger it redirects (Ikemen GO compiler.go:
// 836-883). The redirection reaches only the next primary, so "p2,time > 1"
// is (p2,time) > 1, and a state or move type comparison belongs to it. A
// redirection to a helper or the like fails at parse time, naming itself.
func (p *parser) parseRedirect(kind string) (node, error) {
	var arg node
	if p.peek().kind == tokLParen {
		args, err := p.parseCallArgs(kind)
		if err != nil {
			return nil, err
		}
		if len(args) != 1 {
			return nil, fmt.Errorf("evaluator: %s() expects 1 argument, got %d", kind, len(args))
		}
		arg = args[0]
	}
	if p.peek().kind != tokComma {
		return nil, fmt.Errorf("evaluator: %s must be followed by ',' and a trigger, e.g. %s, Life", kind, kind)
	}
	p.next()
	outerAssign := p.hasAssign
	p.hasAssign = false
	innerStart := p.pos
	inner, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	reads := enemiesNamed(p.toks[innerStart:p.pos])
	if id, ok := inner.(identifierNode); ok && typeTriggers[id.name] && p.peekIsOp("=", "!=") {
		op := p.next().text
		letter := p.next()
		if letter.kind != tokIdent {
			return nil, fmt.Errorf("evaluator: %s must be compared to a state letter, got %q", id.name, letter.text)
		}
		inner = binaryNode{op: op, left: id, right: identifierNode{name: strings.ToLower(letter.text)}}
	}
	p.hasAssign = outerAssign || p.hasAssign
	return redirectNode{kind: kind, arg: arg, inner: inner, reads: reads}, nil
}

// enemiesNamed is what the words of a redirected expression read of the enemies of the fighter it is
// redirected to: ownEnemy for Enemy, EnemyNear, NumEnemy and a player named by its number, which count one that is KO, ownP2 for the
// P2 redirection, P2Dist, P2StateNo and the others of its name, which do not, noP2 for neither.
func enemiesNamed(tokens []token) redirectedP2 {
	reads := noP2
	for _, tok := range tokens {
		if tok.kind != tokIdent {
			continue
		}
		word := strings.ToLower(tok.text)
		switch word {
		case "enemy", "enemynear", "numenemy", "player", "playerid", "playerindex":
			return ownEnemy
		}
		if strings.HasPrefix(word, "p2") {
			reads = ownP2
		}
	}
	return reads
}
