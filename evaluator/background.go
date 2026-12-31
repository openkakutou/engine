package evaluator

import "fmt"

// Background is the elements and the controllers of the stage's background, which the host runs and draws. A change is
// done at once: what reads it next sees it. Elements are named by an id, any for a negative one, and an index counted
// from 0 among those of that id, all of them for a negative one.
type Background interface {
	Count(id int) int
	// Read is a variable of an element under the name StageBGVar gives it ("delta.x"), lengths in the stage's space.
	Read(id, index int, name string) (v float64, found bool)
	Change(id, index int, change BackgroundChange)
	// ChangeControllers writes a parameter of the background controllers of that "sctrlid". Only the parts written
	// are in values, those left blank before another being nil.
	ChangeControllers(id int, name string, values []*float64)
}

// BackgroundChange is a parameter of ModifyStageBG, by its name ("delta.x").
type BackgroundChange struct {
	Name   string
	Values [2]float64
	// Trans is the type of a "trans", whose alpha is Values.
	Trans string
}

// backgroundVars are the variables of StageBGVar, true for a length given in the reader's space. Kinds are those of
// v1.0.0 (bytecode.go:4149-4192).
var backgroundVars = map[string]stageNumber{
	"actionno":   {},
	"delta.x":    {isFloat: true},
	"delta.y":    {isFloat: true},
	"id":         {},
	"layerno":    {},
	"pos.x":      {isLength: true, isFloat: true},
	"pos.y":      {isLength: true, isFloat: true},
	"start.x":    {isLength: true, isFloat: true},
	"start.y":    {isLength: true, isFloat: true},
	"tile.x":     {},
	"tile.y":     {},
	"velocity.x": {isLength: true, isFloat: true},
	"velocity.y": {isLength: true, isFloat: true},
}

// compileStageBGVar is StageBGVar(id, index, name), undefined for an element that is not there.
func compileStageBGVar(n callNode) code {
	if len(n.args) != 3 {
		return failing(fmt.Errorf("evaluator: StageBGVar() expects 3 arguments, got %d", len(n.args)))
	}
	name, ok := n.args[2].(identifierNode)
	if !ok {
		return failing(fmt.Errorf("evaluator: StageBGVar() expects a variable name"))
	}
	number, known := backgroundVars[name.name]
	if !known {
		return failing(fmt.Errorf("evaluator: StageBGVar: unknown variable %q", name.name))
	}
	return apply2To(n.args[0], n.args[1], func(ctx *Context, id, index Value) Value {
		background := ctx.runner().MatchInfo.Background
		if background == nil || index.Int() < 0 {
			return undefined
		}
		v, found := background.Read(id.Int(), index.Int(), name.name)
		if !found {
			return undefined
		}
		return number.value(v, ctx)
	})
}

// countBackground is NumStageBG(id) (Char.numStageBG, v1.0.0, char.go:8325-8335).
func countBackground(ctx *Context, id Value) Value {
	if id.Kind == KindUndefined {
		return undefined
	}
	background := ctx.runner().MatchInfo.Background
	if background == nil {
		return intValue(0)
	}
	return intValue(float64(background.Count(id.Int())))
}
