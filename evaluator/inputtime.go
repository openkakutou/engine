package evaluator

import (
	"fmt"
	"strings"
)

// InputTimeKeys are the keys InputTime reads, in the order of InputTimes: directions in capitals, buttons in small
// letters (v1.0.0, compiler.go:4673-4727).
const InputTimeKeys = "UDBFabcxyzsdwm"

// InputTimes is, for each key of InputTimeKeys, the ticks it has been held, or minus those it has not.
type InputTimes [len(InputTimeKeys)]int32

// parseInputTime parses "(key)" after InputTime: one letter whose case counts, b the button and B back.
func (p *parser) parseInputTime() (node, error) {
	p.next()
	key := p.next().text
	p.next()
	return callNode{name: "inputtime", args: []node{identifierNode{name: key}}}, nil
}

// compileInputTime reads InputTime(key), undefined for a helper without keyctrl (v1.0.0, bytecode.go:3353-3398).
// shortcut: L, R and N are refused; the engine counts the directions from the facing only.
func compileInputTime(n callNode) code {
	if len(n.args) != 1 {
		return failing(fmt.Errorf("evaluator: InputTime() expects 1 argument, got %d", len(n.args)))
	}
	key, ok := n.args[0].(identifierNode)
	if !ok || len(key.name) != 1 {
		return failing(fmt.Errorf("evaluator: InputTime() expects the letter of a key"))
	}
	index := strings.IndexByte(InputTimeKeys, key.name[0])
	if index < 0 {
		return failing(fmt.Errorf("evaluator: InputTime: unknown key %q", key.name))
	}
	return reading(func(ctx *Context) Value {
		if ctx.IsHelper && !ctx.KeyCtrl[0] {
			return undefined
		}
		return intValue(float64(ctx.InputTimes[index]))
	})
}

// compilePalFXVar reads PalFXVar(bg.time), the ticks left of the last BGPalFX (v1.0.0, bytecode.go:3658-3659,
// system.go:1728-1762).
// shortcut: the other variables of PalFXVar are unknown.
func compilePalFXVar(n callNode) code {
	if len(n.args) != 1 {
		return failing(fmt.Errorf("evaluator: PalFXVar() expects 1 argument, got %d", len(n.args)))
	}
	if readsBGTime(n) {
		return reading(func(ctx *Context) Value { return intValue(float64(ctx.BGPalFX.Left())) })
	}
	return failing(&UnknownTriggerError{Name: "palfxvar"})
}

// readsBGTime reports PalFXVar(bg.time).
func readsBGTime(n callNode) bool {
	if n.name != "palfxvar" || len(n.args) != 1 {
		return false
	}
	id, ok := n.args[0].(identifierNode)
	return ok && id.name == "bg.time"
}
