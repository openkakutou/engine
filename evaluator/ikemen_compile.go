package evaluator

import (
	"errors"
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
		case "statetype", "movetype", "p2statetype", "p2movetype", "command":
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
