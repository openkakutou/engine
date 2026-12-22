package statemachine

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// This file is the one place that says how the parameters of a controller are
// read (decision 043): the table below names, for each controller type
// moved to it, the parameters Ikemen GO's compiler reads and how. The match
// reads the resolved form (Compile), the conformance report reads the same
// table (ParameterExpressions) and the load refuses what Ikemen GO refuses
// (Refusal). A controller type joins by adding its entry and writing its
// handler on a ResolvedController (registerResolved); the types not moved
// keep their ControllerHandler.

// ReadMode is how Ikemen GO's compiler reads one parameter.
type ReadMode int

const (
	// ReadValue is paramValue (compiler.go:6551-6565): Args comma-separated
	// expressions. A .cns ignores an empty value as if the parameter was not
	// written; a .zss reads it, and fails.
	ReadValue ReadMode = iota
	// ReadStated is stateParam then scAdd (compiler.go:6411-6421, 6527-6549):
	// Args expressions, an empty value is read and fails in a .cns as well.
	ReadStated
)

// ParamSpec is one parameter of a controller type.
type ParamSpec struct {
	Name string
	Mode ReadMode
	// Args is the number of comma-separated expressions the compiler reads
	// (numArg): 1 reads the value whole, more split it at the top-level commas.
	Args int
	// Required is a parameter whose absence refuses the character
	// ("<name> not specified").
	Required bool
}

// ControllerSpec is the parameters of one controller type, in the order its
// handler indexes them.
type ControllerSpec struct {
	Params []ParamSpec
	// VarAssign is a controller that names the variable it writes, as varSetSub
	// reads it (compiler_functions.go:2741-2920): "var(N) = value" or "v" and
	// "value".
	VarAssign bool
	// OneOf lists parameters of which one at least must be written, and
	// OneOfMessage is the refusal when none is (VarRangeSet).
	OneOf        []string
	OneOfMessage string
}

// Indices of the parameters of the moved controller types, the order of their
// ControllerSpec.Params (paramIndexesAreInOrder in the tests keeps them in step).
const (
	varAssignRedirectID = 0

	varRandomRedirectID = 0
	varRandomV          = 1
	varRandomRange      = 2

	varRangeSetRedirectID = 0
	varRangeSetFirst      = 1
	varRangeSetLast       = 2
	varRangeSetValue      = 3
	varRangeSetFValue     = 4
)

var varAssignSpec = ControllerSpec{
	Params:    []ParamSpec{{Name: "redirectid", Mode: ReadValue, Args: 1}},
	VarAssign: true,
}

// controllerSpecs maps a lower-cased controller type to its parameters.
// Source: Ikemen GO src/compiler_functions.go @ 54d4148a: varSet, varAdd,
// parentVarSet, parentVarAdd (2891-2937), varRandom (4175), varRangeSet (4081).
var controllerSpecs = map[string]ControllerSpec{
	"varset":       varAssignSpec,
	"varadd":       varAssignSpec,
	"parentvarset": varAssignSpec,
	"parentvaradd": varAssignSpec,
	"varrandom": {Params: []ParamSpec{
		{Name: "redirectid", Mode: ReadValue, Args: 1},
		{Name: "v", Mode: ReadValue, Args: 1, Required: true},
		{Name: "range", Mode: ReadValue, Args: 2},
	}},
	"varrangeset": {
		Params: []ParamSpec{
			{Name: "redirectid", Mode: ReadValue, Args: 1},
			{Name: "first", Mode: ReadValue, Args: 1},
			{Name: "last", Mode: ReadValue, Args: 1},
			{Name: "value", Mode: ReadStated, Args: 1},
			{Name: "fvalue", Mode: ReadStated, Args: 1},
		},
		OneOf:        []string{"value", "fvalue"},
		OneOfMessage: "VarRangeSet value parameter not specified",
	},
}

// SpecOf returns the parameters of a controller type (any case), and whether
// the type is read through the table.
func SpecOf(controllerType string) (ControllerSpec, bool) {
	spec, ok := controllerSpecs[strings.ToLower(controllerType)]
	return spec, ok
}

// parseFunc parses one expression the way the caller needs it: a .cns trigger
// (evaluator.Parse) or a .zss one (evaluator.ParseShortCircuit).
type parseFunc func(raw string) (*evaluator.Expression, error)

// resolvedPart is one expression of a parameter, parsed; a text this engine
// cannot parse keeps its error, which fails the run that evaluates it.
type resolvedPart struct {
	raw  string
	expr compiledExpression
}

// resolvedParam is one parameter of a ControllerSpec as the controller writes
// it.
type resolvedParam struct {
	name    string
	present bool
	// raw is the value as written, for the messages.
	raw string
	// parts holds the first n expressions; maxArgs bounds ParamSpec.Args, so
	// that resolving a controller handed in as text allocates nothing.
	parts [maxArgs]resolvedPart
	n     int
}

// maxArgs is the largest ParamSpec.Args of the table.
const maxArgs = 2

// assignKind is what a VarAssign controller names (varSetSub).
type assignKind int

const (
	assignVariable assignKind = iota
	// assignValueOnly is a "value" with no variable: a .cns warns and the
	// controller does nothing (varSetOlderSub, "Hulk: value = var(31) = 0").
	assignValueOnly
	// assignMissingValue is "v" and its kind without "value".
	assignMissingValue
	// assignNothing is no variable and no value.
	assignNothing
	// assignUnreadable is a key that begins like a variable's and that no form
	// reads; Ikemen GO plays the controller when the key is its own.
	assignUnreadable
	// assignBlankIndex is a "var()" with nothing inside.
	assignBlankIndex
)

// resolvedAssign is the variable a VarAssign controller writes.
type resolvedAssign struct {
	kind assignKind
	// oldForm is "v" and "value", not "var(N) = value".
	oldForm            bool
	prefix             string
	indexRaw, valueRaw string
	index, value       compiledExpression
}

// ResolvedController is a controller of a moved type with its parameters read
// once. A handler of such a type reads it through its table's indices.
type ResolvedController struct {
	ctrl   cns.Controller
	params []resolvedParam
	assign resolvedAssign
}

// resolve reads ctrl's parameters as spec says. zss tells which compiler
// reads them: a .zss does not ignore an empty value.
func resolve(spec ControllerSpec, ctrl cns.Controller, zss bool, parse parseFunc, into *ResolvedController) {
	into.ctrl = ctrl
	into.params = into.params[:0]
	for _, p := range spec.Params {
		into.params = append(into.params, resolveParam(p, ctrl, zss, parse))
	}
	into.assign = resolvedAssign{}
	if spec.VarAssign {
		into.assign = resolveAssign(ctrl, parse)
	}
}

func resolveParam(p ParamSpec, ctrl cns.Controller, zss bool, parse parseFunc) resolvedParam {
	param := resolvedParam{name: p.Name}
	raw, written := ctrl.Parameters[p.Name]
	if !written {
		return param
	}
	if p.Mode == ReadValue && !zss && strings.TrimSpace(raw) == "" {
		return param
	}
	param.present, param.raw = true, raw
	if p.Args == 1 {
		param.parts[0], param.n = resolvePart(raw, parse), 1
		return param
	}
	for _, part := range evaluator.SplitList(raw) {
		if part == "" || param.n == p.Args {
			break
		}
		param.parts[param.n] = resolvePart(part, parse)
		param.n++
	}
	return param
}

func resolvePart(raw string, parse parseFunc) resolvedPart {
	expr, err := parse(raw)
	return resolvedPart{raw: raw, expr: compiledExpression{expr: expr, err: err}}
}

func resolveAssign(ctrl cns.Controller, parse parseFunc) resolvedAssign {
	form, ok := oldVarSetForm(ctrl)
	oldForm := ok
	if !ok {
		form, ok = newVarSetForm(ctrl)
	}
	switch {
	case !ok && hasAnyKey(ctrl, "value") && !hasAnyKey(ctrl, "v", "fv", "sysv", "sysfv"):
		return resolvedAssign{kind: assignValueOnly}
	case !ok && hasAnyKey(ctrl, "v", "fv", "sysv", "sysfv"):
		return resolvedAssign{kind: assignMissingValue}
	case !ok && looksLikeVarKey(ctrl):
		// A key that begins as one: the library split a line such as
		// "var(1+(var(2)>=1)) = 0" at its first "=" (Ikemen GO splits at the
		// first one outside brackets), so what is left is no variable to
		// refuse the character for. The engine fails at the tick that runs it.
		return resolvedAssign{kind: assignUnreadable}
	case !ok:
		return resolvedAssign{kind: assignNothing}
	case strings.TrimSpace(form.indexRaw) == "":
		return resolvedAssign{kind: assignBlankIndex, oldForm: oldForm, prefix: form.prefix}
	}
	assign := resolvedAssign{kind: assignVariable, oldForm: oldForm, prefix: form.prefix, indexRaw: form.indexRaw, valueRaw: form.valueRaw}
	index, indexErr := parse(form.indexRaw)
	assign.index = compiledExpression{expr: index, err: indexErr}
	value, valueErr := parse(form.valueRaw)
	assign.value = compiledExpression{expr: value, err: valueErr}
	return assign
}

// param returns the parameter at index i of the type's table.
func (c *ResolvedController) param(i int) *resolvedParam {
	return &c.params[i]
}

// evalParam evaluates the first expression of parameter i, as the handlers
// that took the whole value did: its Float and whether it is written.
func (c *ResolvedController) evalParam(i int, ctx *evaluator.Context) (value float64, written bool, err error) {
	p := c.param(i)
	if !p.present {
		return 0, false, nil
	}
	v, err := c.evalPart(p, 0, ctx)
	if err != nil {
		return 0, false, err
	}
	return v.Float(), true, nil
}

// evalPart evaluates expression n of p; an error names the controller, the
// parameter and the text.
func (c *ResolvedController) evalPart(p *resolvedParam, n int, ctx *evaluator.Context) (evaluator.Value, error) {
	part := p.parts[n]
	v, err := part.expr.eval(ctx)
	if err != nil {
		return v, fmt.Errorf("%s %s %q: %w", c.ctrl.Type, p.name, part.raw, err)
	}
	return v, nil
}

// eval evaluates a resolved expression against ctx.
func (e compiledExpression) eval(ctx *evaluator.Context) (evaluator.Value, error) {
	if e.err != nil {
		return evaluator.Value{}, e.err
	}
	return e.expr.EvalMut(ctx)
}

// ResolvedHandler is the handler of a controller type read through the table.
type ResolvedHandler func(c *ResolvedController, ctx *evaluator.Context) error

// resolvedHandlers are the handlers of the moved types, by lower-cased type.
var resolvedHandlers = map[string]ResolvedHandler{}

// textParses memoizes the parse of the parameter texts a caller of
// ApplyController hands in (a .zss controller statement), by text, as the
// parse caches of the evaluator do; zssTextParses is for a .zss expression.
var (
	textParses    = map[string]compiledExpression{}
	zssTextParses = map[string]compiledExpression{}
)

func textParse(raw string) (*evaluator.Expression, error) {
	if e, ok := textParses[raw]; ok {
		return e.expr, e.err
	}
	expr, err := evaluator.Parse(raw)
	textParses[raw] = compiledExpression{expr: expr, err: err}
	return expr, err
}

func zssTextParse(raw string) (*evaluator.Expression, error) {
	if e, ok := zssTextParses[raw]; ok {
		return e.expr, e.err
	}
	expr, err := evaluator.ParseShortCircuit(raw)
	zssTextParses[raw] = compiledExpression{expr: expr, err: err}
	return expr, err
}

// textResolved is where the controller a caller of ApplyController hands in is
// resolved: one value reused, since the simulation is single-threaded and a
// handler does not keep it.
var textResolved ResolvedController

// registerResolved registers the handler of a moved controller type: the
// compile resolves its parameters once, and ApplyController, which is handed
// a controller as text (a .zss statement, a caller's own), resolves it at each
// call and runs the same handler.
func registerResolved(controllerType string, handler ResolvedHandler) {
	lower := strings.ToLower(controllerType)
	spec := controllerSpecs[lower]
	resolvedHandlers[lower] = handler
	RegisterController(controllerType, func(ctrl cns.Controller, ctx *evaluator.Context) error {
		parse := parseFunc(textParse)
		if ctx.ZSS {
			parse = zssTextParse
		}
		resolve(spec, ctrl, ctx.ZSS, parse, &textResolved)
		return handler(&textResolved, ctx)
	})
}

// Refusal returns why Ikemen GO's compiler refuses the parameters of ctrl, in
// the wording of its error, or nil: for a controller type read through the
// table, and only for the causes confirmed by running the Ikemen GO nightly
// (decisions 040 and 043). An expression this engine fails to parse is not one, as in
// decision 040; the ones refused are those of evaluator.IkemenRefusal, written
// as a .cns reads them. memo parses each line once for the check and the
// compile.
func Refusal(ctrl cns.Controller, memo *evaluator.ParseMemo) error {
	spec, moved := SpecOf(ctrl.Type)
	if !moved {
		return nil
	}
	var c ResolvedController
	resolve(spec, ctrl, false, memo.Parse, &c)
	return refusalOf(spec, &c, memo)
}

// Refusal is the refusal of the first controller of the state whose
// parameters Ikemen GO refuses, read from the form the compile resolved, and
// that controller's index; none when there is no such controller.
func (s CompiledState) Refusal(memo *evaluator.ParseMemo) (int, error) {
	for i := range s.controllers {
		c := &s.controllers[i]
		if c.resolved == nil {
			continue
		}
		if err := refusalOf(controllerSpecs[c.lowerType], c.resolved, memo); err != nil {
			return i, err
		}
	}
	return 0, nil
}

func refusalOf(spec ControllerSpec, c *ResolvedController, memo *evaluator.ParseMemo) error {
	if spec.VarAssign {
		if err := assignRefusal(c.assign, memo); err != nil {
			return err
		}
	}
	return paramsRefusal(spec, c, memo)
}

func assignRefusal(a resolvedAssign, memo *evaluator.ParseMemo) error {
	switch a.kind {
	case assignNothing, assignMissingValue:
		return fmt.Errorf("Variable or value parameter not specified")
	case assignBlankIndex:
		if a.oldForm {
			return fmt.Errorf("Empty expression")
		}
		return fmt.Errorf("Missing variable index")
	case assignValueOnly, assignUnreadable:
		return nil
	}
	if strings.TrimSpace(a.valueRaw) == "" {
		return fmt.Errorf("value: Empty expression")
	}
	for _, raw := range [...]string{a.indexRaw, a.valueRaw} {
		if listCommas(raw) >= 1 {
			return fmt.Errorf("%q: Invalid data: ,", raw)
		}
		if err := memo.Refusal(raw); err != nil {
			return fmt.Errorf("%q: %w", raw, err)
		}
	}
	return nil
}

func paramsRefusal(spec ControllerSpec, c *ResolvedController, memo *evaluator.ParseMemo) error {
	oneOfRead := false
	for i, p := range spec.Params {
		param := &c.params[i]
		if slices.Contains(spec.OneOf, p.Name) {
			// Only the first of the alternatives written is read.
			if oneOfRead {
				continue
			}
			oneOfRead = param.present
		}
		if !param.present {
			if p.Required {
				return fmt.Errorf("%s not specified", p.Name)
			}
			continue
		}
		if strings.TrimSpace(param.raw) == "" {
			return fmt.Errorf("%s: Empty expression", p.Name)
		}
		if listCommas(param.raw) >= p.Args {
			return fmt.Errorf("%s %q: Invalid data: ,", p.Name, param.raw)
		}
		for _, part := range param.parts[:param.n] {
			if err := memo.Refusal(part.raw); err != nil {
				return fmt.Errorf("%s %q: %w", p.Name, part.raw, err)
			}
		}
	}
	if len(spec.OneOf) > 0 && !oneOfRead {
		return fmt.Errorf("%s", spec.OneOfMessage)
	}
	return nil
}

// listCommas counts the commas of raw that separate or end its expressions:
// the ones a redirection ("enemynear,var(2)") owns are inside an expression.
// A parameter read as n expressions refuses the comma that follows the n-th
// ("Invalid data: ,").
func listCommas(raw string) int {
	commas := len(evaluator.SplitList(raw)) - 1
	if strings.HasSuffix(strings.TrimSpace(raw), ",") {
		commas++
	}
	return commas
}

// looksLikeVarKey reports a parameter whose key begins like a variable's:
// var, fvar, sysvar or sysfvar, then a bracket.
func looksLikeVarKey(ctrl cns.Controller) bool {
	for key := range ctrl.Parameters {
		lower := strings.ToLower(strings.TrimSpace(key))
		for _, prefix := range varSetPrefixes {
			rest, found := strings.CutPrefix(lower, prefix)
			if found && strings.HasPrefix(strings.TrimLeft(rest, " \t"), "(") {
				return true
			}
		}
	}
	return false
}

// ParameterExpressions returns the expressions of ctrl that Ikemen GO compiles,
// for a controller type read through the table, and whether it is one: the
// conformance report asks the same table the match reads.
func ParameterExpressions(ctrl cns.Controller) ([]string, bool) {
	spec, moved := SpecOf(ctrl.Type)
	if !moved {
		return nil, false
	}
	var c ResolvedController
	resolve(spec, ctrl, false, func(string) (*evaluator.Expression, error) { return nil, nil }, &c)
	var exprs []string
	for i := range c.params {
		for _, part := range c.params[i].parts[:c.params[i].n] {
			exprs = append(exprs, part.raw)
		}
	}
	if spec.VarAssign && c.assign.kind == assignVariable {
		exprs = append(exprs, c.assign.indexRaw, c.assign.valueRaw)
	}
	return exprs, true
}
