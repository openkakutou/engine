package evaluator

import (
	"errors"
	"fmt"
	"strings"
)

// ikemenRejectedCache is RejectedByIkemen's answers, keyed by expression.
var ikemenRejectedCache = make(map[string]bool)

// RejectedByIkemen reports whether Ikemen GO's compiler rejects expr, as
// against an expression this engine only fails to parse or evaluate (a gap):
// a syntax error, a trigger name absent from Ikemen GO's table (compiler.go
// "Invalid data"), or a StateType, MoveType, P2StateType, P2MoveType or
// Command used without its comparison (checkEquality, compiler.go:951-967).
// A redirection the engine does not parse yet is not rejected.
func RejectedByIkemen(expr string) bool {
	rejected, ok := ikemenRejectedCache[expr]
	if !ok {
		rejected = rejectedByIkemen(expr)
		ikemenRejectedCache[expr] = rejected
	}
	return rejected
}

func rejectedByIkemen(expr string) bool {
	e, err := cachedParse(expr)
	if err != nil {
		var gap unsupportedRedirectError
		return !errors.As(err, &gap)
	}
	names, err := TriggerNames(expr)
	if err != nil {
		return true
	}
	for _, n := range names {
		name, _, _ := strings.Cut(n.Name, "(")
		if !ikemenTriggerNames[name] {
			return true
		}
	}
	return hasBareComparedTrigger(e.root)
}

// hasBareComparedTrigger reports whether n uses a trigger that Ikemen GO
// compiles together with its comparison, without one.
func hasBareComparedTrigger(n node) bool {
	switch tn := n.(type) {
	case identifierNode:
		switch tn.name {
		case "statetype", "movetype", "p2statetype", "p2movetype", "prevstatetype", "prevmovetype", "physics", "command":
			return true
		}
	case callNode:
		for _, arg := range tn.args {
			if hasBareComparedTrigger(arg) {
				return true
			}
		}
	case unaryNode:
		return hasBareComparedTrigger(tn.operand)
	case binaryNode:
		if _, _, ok := typeComparison(tn); ok {
			return false
		}
		if id, ok := tn.left.(identifierNode); ok && id.name == "command" {
			if _, isString := tn.right.(stringNode); isString {
				return false
			}
		}
		return hasBareComparedTrigger(tn.left) || hasBareComparedTrigger(tn.right)
	case redirectNode:
		return hasBareComparedTrigger(tn.arg) || hasBareComparedTrigger(tn.inner)
	case assignNode:
		return hasBareComparedTrigger(tn.index) || hasBareComparedTrigger(tn.value)
	case intervalNode:
		return hasBareComparedTrigger(tn.value) || hasBareComparedTrigger(tn.lo) || hasBareComparedTrigger(tn.hi)
	case animElemNode:
		return hasBareComparedTrigger(tn.value)
	}
	return false
}

// IkemenRefusal returns why Ikemen GO's compiler cannot compile expr, or nil.
// Unlike RejectedByIkemen it names only the causes its source proves, so that
// a character is not refused for a form this engine's parser merely lacks:
//   - a closing ")" or "]" with nothing open: the expression ends before it
//     and fullExpression refuses what is left (compiler.go:6172-6181);
//   - a name holding a byte beyond ASCII where Ikemen GO has no place for one
//     (a name glued to white space, Shift-JIS bytes left at the end): the
//     tokenizer trims Unicode white space before a token and ends a token at
//     the next ASCII special symbol, and expValue refuses a name outside its
//     triggers (compiler.go:494-636, 5664). A map key and the token skipped
//     before the "=" of an old-style trigger are names too, and are played;
//   - a call whose name is not one of Ikemen GO's triggers ("Rand(1,100)",
//     expValue's default case, compiler.go:5664).
//
// zss is true for an expression of a .zss file.
func IkemenRefusal(expr string, zss bool) error {
	text := strings.TrimSpace(expr)
	if err := unmatchedCloser(text); err != nil {
		return err
	}
	if !zss {
		if err := operatorRefusal(text); err != nil {
			return err
		}
	}
	e, err := parse(text, zss)
	return refusalOfParse(text, e, err)
}

// refusalOfParse is IkemenRefusal once text has been parsed, as e and err.
func refusalOfParse(text string, e *Expression, err error) error {
	if err != nil {
		var left leftoverTokenError
		if errors.As(err, &left) && hasForeignByte(left.token) {
			return fmt.Errorf("evaluator: Invalid data: %q is no token in %q", left.token, text)
		}
		return nil
	}
	if name, found := unknownCall(e.root); found {
		return fmt.Errorf("evaluator: Invalid data: %q is not a trigger of Ikemen GO", name)
	}
	return nil
}

// unmatchedCloser reports a closer with no opener in text.
func unmatchedCloser(text string) error {
	depth, inString := 0, false
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c == '"':
			inString = !inString
		case inString:
		case c == '(' || c == '[':
			depth++
		case c == ')' || c == ']':
			depth--
			if depth < 0 {
				return fmt.Errorf("evaluator: Invalid data: %q at position %d closes nothing in %q", c, i, text)
			}
		}
	}
	return nil
}

// unknownCall returns the name of the first call in n that Ikemen GO has no
// trigger of.
func unknownCall(n node) (string, bool) {
	switch tn := n.(type) {
	case identifierNode:
		if hasForeignByte(tn.name) {
			return tn.name, true
		}
	case callNode:
		if !ikemenTriggerNames[tn.name] {
			return tn.name, true
		}
		if tn.name == "map" {
			// a map key is any token (compiler.go:5197)
			return "", false
		}
		for _, arg := range tn.args {
			if name, found := unknownCall(arg); found {
				return name, true
			}
		}
	case unaryNode:
		return unknownCall(tn.operand)
	case binaryNode:
		if name, found := unknownCall(tn.left); found {
			return name, true
		}
		return unknownCall(tn.right)
	case redirectNode:
		if name, found := unknownCall(tn.arg); found {
			return name, true
		}
		return unknownCall(tn.inner)
	case assignNode:
		if name, found := unknownCall(tn.index); found {
			return name, true
		}
		return unknownCall(tn.value)
	case intervalNode:
		for _, part := range []node{tn.value, tn.lo, tn.hi} {
			if name, found := unknownCall(part); found {
				return name, true
			}
		}
	case animElemNode:
		return unknownCall(tn.value)
	}
	return "", false
}
