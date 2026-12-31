package evaluator

import "fmt"

// HelperParams are the parameters of a Helper controller that HelperVar reads back (v1.0.0, bytecode.go:4361-4388).
// The other two it reads, the id and the keyctrl, are the helper's HelperID and KeyCtrl.
type HelperParams struct {
	// IsProjectile is helpertype = projectile, which changes nothing.
	IsProjectile         bool
	ClsnProxy, Preserve  bool
	OwnPal, OwnClsnScale bool
	OwnProjectile        bool
	// Name is the helper's name, for HelperName.
	Name string
}

// The helpertypes, as HelperVar gives them (v1.0.0, char.go:3331).
const (
	helperTypeNormal = iota + 1
	helperTypePlayer
	helperTypeProjectile
)

// compileHelperVar is HelperVar(name), a parameter of the Helper that made the fighter; undefined for a player.
func compileHelperVar(n callNode) code {
	name, err := onlyName(n)
	if err != nil {
		return failing(err)
	}
	read := helperVariable(name)
	if read == nil {
		return failing(fmt.Errorf("evaluator: HelperVar: unknown variable %q", name))
	}
	return reading(func(ctx *Context) Value {
		if !ctx.IsHelper {
			return undefined
		}
		return read(ctx)
	})
}

// onlyName is the only argument of n, the name of a variable.
func onlyName(n callNode) (string, error) {
	if len(n.args) != 1 {
		return "", fmt.Errorf("evaluator: %s() expects 1 argument, got %d", n.name, len(n.args))
	}
	name, ok := n.args[0].(identifierNode)
	if !ok {
		return "", fmt.Errorf("evaluator: %s() expects a variable name", n.name)
	}
	return name.name, nil
}

func helperVariable(name string) readFunc {
	switch name {
	case "clsnproxy":
		return func(ctx *Context) Value { return boolValue(ctx.MadeWith.ClsnProxy) }
	case "helpertype":
		return func(ctx *Context) Value { return intValue(float64(ctx.helperType())) }
	case "id":
		return func(ctx *Context) Value { return intValue(float64(ctx.HelperID)) }
	case "keyctrl":
		return func(ctx *Context) Value { return boolValue(ctx.KeyCtrl[0]) }
	case "ownclsnscale":
		return func(ctx *Context) Value { return boolValue(ctx.MadeWith.OwnClsnScale) }
	case "ownpal":
		return func(ctx *Context) Value { return boolValue(ctx.MadeWith.OwnPal) }
	case "ownprojectile":
		return func(ctx *Context) Value { return boolValue(ctx.MadeWith.OwnProjectile) }
	case "preserve":
		return func(ctx *Context) Value { return boolValue(ctx.MadeWith.Preserve) }
	}
	return nil
}

func (c *Context) helperType() int {
	if c.PlayerType {
		return helperTypePlayer
	}
	if c.MadeWith.IsProjectile {
		return helperTypeProjectile
	}
	return helperTypeNormal
}
