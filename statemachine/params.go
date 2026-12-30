package statemachine

import (
	"fmt"
	"math/bits"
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
	// ReadPrefixed is paramPrefixValue (compiler.go:6485-6525): an optional
	// fight fx or sound prefix (F, S, M: getDataPrefix) and one expression;
	// a blank value is read and fails. A value holding a string may be the
	// dynamic prefix form (anim = "F", 40) and is not checked.
	ReadPrefixed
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
	// ReadUnless lists parameters that, written (blank or not), make the
	// compiler not read this one (Width reads value only when neither edge
	// nor player is written, compiler_functions.go:2618-2652).
	ReadUnless []string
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

	changeStateRedirectID   = 0
	changeStateValue        = 1
	changeStateCtrl         = 2
	changeStateAnim         = 3
	changeStateContinue     = 4
	changeStateReadPlayerID = 5

	posSetX = 1
	posSetY = 2

	lifeAddAbsolute = 1
	lifeAddKill     = 2
	lifeAddValue    = 3
	// redLifeAddValue is the index of the value of absoluteAddSpec: it has no kill.
	redLifeAddValue = 2

	// valueSpec: the value of LifeSet, PowerAdd, PowerSet, CtrlSet.
	valueParamValue = 1

	widthEdge   = 1
	widthPlayer = 2
	widthValue  = 3

	heightValue = 1

	sprPriorityLayerNo = 1
	sprPriorityValue   = 2
)

// redirectIDIndex is the place of redirectIDParam in every table that has it.
const redirectIDIndex = 0

var redirectIDParam = ParamSpec{Name: "redirectid", Mode: ReadValue, Args: 1}

// requiredValueParam is the "value" every one of the controllers of
// valueSpec reads, mandatory.
var requiredValueParam = ParamSpec{Name: "value", Mode: ReadValue, Args: 1, Required: true}

func optionalParams(names ...string) []ParamSpec {
	params := []ParamSpec{redirectIDParam}
	for _, name := range names {
		params = append(params, ParamSpec{Name: name, Mode: ReadValue, Args: 1})
	}
	return params
}

var (
	varAssignSpec = ControllerSpec{Params: []ParamSpec{redirectIDParam}, VarAssign: true}
	// posSetSpec is posSetSub: VelSet, VelAdd, VelMul, PosSet and PosAdd.
	posSetSpec = ControllerSpec{Params: optionalParams("x", "y", "z")}
	// valueSpec is LifeSet, PowerAdd, PowerSet and CtrlSet.
	valueSpec = ControllerSpec{Params: []ParamSpec{redirectIDParam, requiredValueParam}}
	// absoluteAddSpec is RedLifeAdd, DizzyPointsAdd and GuardPointsAdd.
	absoluteAddSpec = ControllerSpec{Params: []ParamSpec{
		redirectIDParam,
		{Name: "absolute", Mode: ReadValue, Args: 1},
		requiredValueParam,
	}}
	// redirectSpec is a controller that reads nothing but its redirectid
	// (Turn, Gravity).
	redirectSpec = ControllerSpec{Params: []ParamSpec{redirectIDParam}}
	// changeStateSpec is changeStateSub: ChangeState and SelfState.
	changeStateSpec = ControllerSpec{Params: []ParamSpec{
		redirectIDParam,
		requiredValueParam,
		{Name: "ctrl", Mode: ReadValue, Args: 1},
		{Name: "anim", Mode: ReadPrefixed, Args: 1},
		{Name: "continue", Mode: ReadValue, Args: 1},
		{Name: "readplayerid", Mode: ReadValue, Args: 1},
	}}
)

// controllerSpecs maps a lower-cased controller type to its parameters.
// Source: Ikemen GO src/compiler_functions.go @ 54d4148a: varSet, varAdd,
// parentVarSet, parentVarAdd (2891-2937), varRandom (4175), varRangeSet (4081),
// changeStateSub, posSetSub, lifeAdd, lifeSet, powerAdd, powerSet, ctrlSet,
// turn, gravity, width (2618-2652), sprPriority.
var controllerSpecs = map[string]ControllerSpec{
	"varset":       varAssignSpec,
	"varadd":       varAssignSpec,
	"parentvarset": varAssignSpec,
	"parentvaradd": varAssignSpec,
	"rootvarset":   varAssignSpec,
	"rootvaradd":   varAssignSpec,
	"varrandom": {Params: []ParamSpec{
		redirectIDParam,
		{Name: "v", Mode: ReadValue, Args: 1, Required: true},
		{Name: "range", Mode: ReadValue, Args: 2},
	}},
	"varrangeset": {
		Params: []ParamSpec{
			redirectIDParam,
			{Name: "first", Mode: ReadValue, Args: 1},
			{Name: "last", Mode: ReadValue, Args: 1},
			{Name: "value", Mode: ReadStated, Args: 1},
			{Name: "fvalue", Mode: ReadStated, Args: 1},
		},
		OneOf:        []string{"value", "fvalue"},
		OneOfMessage: "VarRangeSet value parameter not specified",
	},
	"changestate": changeStateSpec,
	"selfstate":   changeStateSpec,
	"velset":      posSetSpec,
	"veladd":      posSetSpec,
	"velmul":      posSetSpec,
	"posset":      posSetSpec,
	"posadd":      posSetSpec,
	"lifeadd": {Params: []ParamSpec{
		redirectIDParam,
		{Name: "absolute", Mode: ReadValue, Args: 1},
		{Name: "kill", Mode: ReadValue, Args: 1},
		requiredValueParam,
	}},
	"redlifeadd":     absoluteAddSpec,
	"dizzypointsadd": absoluteAddSpec,
	"guardpointsadd": absoluteAddSpec,
	"redlifeset":     valueSpec,
	"dizzypointsset": valueSpec,
	"guardpointsset": valueSpec,
	"dizzyset":       valueSpec,
	"guardbreakset":  valueSpec,
	"lifeset":        valueSpec,
	"poweradd":       valueSpec,
	"powerset":       valueSpec,
	"scoreadd":       valueSpec,
	"ctrlset":        valueSpec,
	"turn":           redirectSpec,
	"gravity":        redirectSpec,
	"width": {Params: []ParamSpec{
		redirectIDParam,
		{Name: "edge", Mode: ReadValue, Args: 2},
		{Name: "player", Mode: ReadValue, Args: 2},
		{Name: "value", Mode: ReadValue, Args: 2, Required: true, ReadUnless: []string{"edge", "player"}},
	}},
	"height": {Params: []ParamSpec{
		redirectIDParam,
		{Name: "value", Mode: ReadValue, Args: 2, Required: true},
	}},
	"sprpriority": {Params: optionalParams("layerno", "value")},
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
	present bool
	// index is the parameter's place in the type's table, for the messages.
	index uint8
	// raw is the value as written, for the messages.
	raw string
	// prefix is the fight fx or sound prefix (f, s, m) of a ReadPrefixed
	// value, 0 for none.
	prefix byte
	// parts holds the expressions, up to ParamSpec.Args, in the buffer of the
	// ResolvedController, so that resolving a controller handed in as text
	// allocates nothing once warm and a resolved one holds only what it wrote.
	parts []resolvedPart
}

// assignKind is what a VarAssign controller names (varSetSub).
type assignKind int

const (
	assignVariable assignKind = iota
	// assignValueOnly is a "value" with no variable number (v, fv, sysv, sysfv), with
	// or without a var(N) key beside it: a .cns warns, and the controller made with no
	// index and no value sets var(0) to 0, or adds 0 (varSetOlderSub, cnsVarSet;
	// "Hulk: value = var(31) = 0").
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
	// typ is the controller type as written, for the messages.
	typ string
	// written has bit i set when parameter i of the type's table is present;
	// params holds those, in the table's order, and nothing for the others.
	written uint16
	params  []resolvedParam
	partBuf []resolvedPart
	// assign is set for a type that names a variable (ControllerSpec.VarAssign).
	assign *resolvedAssign
}

// resolve reads ctrl's parameters as spec says. zss tells which compiler
// reads them: a .zss does not ignore an empty value.
func resolve(spec ControllerSpec, ctrl cns.Controller, zss bool, parse parseFunc, into *ResolvedController) {
	into.typ = ctrl.Type
	into.params = into.params[:0]
	into.partBuf = into.partBuf[:0]
	into.written = 0
	for i, p := range spec.Params {
		param := resolveParam(p, ctrl, zss, parse, &into.partBuf)
		if param.present {
			param.index = uint8(i)
			into.written |= 1 << i
			into.params = append(into.params, param)
		}
	}
	if spec.VarAssign {
		if into.assign == nil {
			into.assign = new(resolvedAssign)
		}
		*into.assign = resolveAssign(ctrl, parse)
	}
}

func resolveParam(p ParamSpec, ctrl cns.Controller, zss bool, parse parseFunc, buf *[]resolvedPart) resolvedParam {
	param := resolvedParam{}
	raw, written := ctrl.Parameters[p.Name]
	if !written || readUnlessWritten(p, ctrl) {
		return param
	}
	if p.Mode == ReadValue && !zss && strings.TrimSpace(raw) == "" {
		return param
	}
	param.present, param.raw = true, raw
	if p.Mode == ReadPrefixed {
		return resolvePrefixed(param, raw, parse, buf)
	}
	start := len(*buf)
	if p.Args == 1 {
		*buf = append(*buf, resolvePart(raw, parse))
	} else {
		for _, part := range evaluator.SplitList(raw) {
			if len(*buf)-start == p.Args {
				break
			}
			*buf = append(*buf, resolvePart(part, parse))
		}
	}
	param.parts = (*buf)[start:len(*buf):len(*buf)]
	return param
}

// readUnlessWritten reports a parameter the compiler does not read because
// another one is written.
func readUnlessWritten(p ParamSpec, ctrl cns.Controller) bool {
	for _, other := range p.ReadUnless {
		if _, written := ctrl.Parameters[other]; written {
			return true
		}
	}
	return false
}

// resolvePrefixed reads a ReadPrefixed value: the prefix getDataPrefix takes
// off, the rest as the one expression. A value with a top-level comma is the
// dynamic form ("F", 40) or an error, kept whole, which this engine cannot run.
func resolvePrefixed(param resolvedParam, raw string, parse parseFunc, buf *[]resolvedPart) resolvedParam {
	text := strings.TrimSpace(raw)
	if listCommas(text) == 0 {
		param.prefix, text = playSndPrefix(text)
	}
	start := len(*buf)
	*buf = append(*buf, resolvePart(text, parse))
	param.parts = (*buf)[start:len(*buf):len(*buf)]
	return param
}

func resolvePart(raw string, parse parseFunc) resolvedPart {
	expr, err := parse(raw)
	return resolvedPart{raw: raw, expr: compiledExpression{expr: expr, err: err}}
}

func resolveAssign(ctrl cns.Controller, parse parseFunc) resolvedAssign {
	form, ok := oldVarSetForm(ctrl)
	oldForm := ok
	if !ok && hasAnyKey(ctrl, "value") && !hasAnyKey(ctrl, "v", "fv", "sysv", "sysfv") {
		// A value without v, fv, sysv or sysfv is read by varSetOlderSub as a value
		// with no variable number, whatever var(N) keys sit beside it: the
		// controller is made, with no index, and sets var(0) to 0 when it runs
		// (recorded in the real program).
		return resolvedAssign{kind: assignValueOnly}
	}
	if !ok {
		form, ok = newVarSetForm(ctrl)
	}
	switch {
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
	if c.written&(1<<i) == 0 {
		return &absentParam
	}
	return &c.params[bits.OnesCount16(c.written&(1<<i-1))]
}

// absentParam is what param returns for a parameter the controller does not
// write.
var absentParam resolvedParam

// paramName is the name of parameter i of a controller type's table.
func paramName(controllerType string, i int) string {
	spec, _ := SpecOf(controllerType)
	return spec.Params[i].Name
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

// evalRequired is evalParam for a parameter the handler cannot run without.
func (c *ResolvedController) evalRequired(i int, ctx *evaluator.Context) (float64, error) {
	value, written, err := c.evalParam(i, ctx)
	if err != nil {
		return 0, err
	}
	if !written {
		return 0, fmt.Errorf("%s is missing its required %q parameter", c.typ, paramName(c.typ, i))
	}
	return value, nil
}

// evalPart evaluates expression n of p; an error names the controller, the
// parameter and the text.
func (c *ResolvedController) evalPart(p *resolvedParam, n int, ctx *evaluator.Context) (evaluator.Value, error) {
	part := p.parts[n]
	v, err := part.expr.eval(ctx)
	if err != nil {
		return v, fmt.Errorf("%s %s %q: %w", c.typ, paramName(c.typ, int(p.index)), part.raw, err)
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

// ZSSRefusal returns why Ikemen GO refuses a .zss controller at load, or nil. Only
// one cause is known so far: a VarSet or VarAdd (or the parent and root forms) with a
// `value` and no variable number, which a .cns only warns of (varSetOlderSub,
// compiler_functions.go:2718-2722: refused when c.zssMode).
func ZSSRefusal(ctrl cns.Controller) error {
	spec, moved := SpecOf(ctrl.Type)
	if !moved || !spec.VarAssign {
		return nil
	}
	var c ResolvedController
	resolve(spec, ctrl, true, zssTextParse, &c)
	if c.assign.kind == assignValueOnly {
		return fmt.Errorf("VarSet does not specify variable number")
	}
	return nil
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
	return refusalOf(spec, &c, ctrl, memo)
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
		if err := refusalOf(controllerSpecs[c.lowerType], c.resolved, c.ctrl, memo); err != nil {
			return i, err
		}
	}
	return 0, nil
}

func refusalOf(spec ControllerSpec, c *ResolvedController, ctrl cns.Controller, memo *evaluator.ParseMemo) error {
	if spec.VarAssign {
		if err := assignRefusal(*c.assign, memo); err != nil {
			return err
		}
	}
	return paramsRefusal(spec, c, ctrl, memo)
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

func paramsRefusal(spec ControllerSpec, c *ResolvedController, ctrl cns.Controller, memo *evaluator.ParseMemo) error {
	oneOfRead := false
	for i, p := range spec.Params {
		param := c.param(i)
		if slices.Contains(spec.OneOf, p.Name) {
			// Only the first of the alternatives written is read.
			if oneOfRead {
				continue
			}
			oneOfRead = param.present
		}
		if !param.present {
			if p.Required && !readUnlessWritten(p, ctrl) {
				return fmt.Errorf("%s not specified", p.Name)
			}
			continue
		}
		if strings.TrimSpace(param.raw) == "" {
			return fmt.Errorf("%s: Empty expression", p.Name)
		}
		if p.Mode == ReadPrefixed && strings.Contains(param.raw, `"`) {
			// The dynamic prefix form (anim = "F", 40) or a string expression:
			// not checked.
			continue
		}
		if listCommas(param.raw) >= p.Args || (len(param.parts) > 1 && param.parts[0].raw == "") {
			return fmt.Errorf("%s %q: Invalid data: ,", p.Name, param.raw)
		}
		for _, part := range param.parts {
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
		for _, part := range c.params[i].parts {
			exprs = append(exprs, part.raw)
		}
	}
	if spec.VarAssign && c.assign.kind == assignVariable {
		exprs = append(exprs, c.assign.indexRaw, c.assign.valueRaw)
	}
	return exprs, true
}
