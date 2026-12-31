package evaluator

// intField names an int of the Context. The triggers characters test the most
// (StateNo, Time, var(N)...) are such an int, read as it is: knowing which one
// when an expression is compiled lets "var(5) = 1" be one function that reads
// and compares, instead of one that calls another to read.
//
// The first maxVars are var(0) and on, the maxSysVars after them sysvar(0) and on.
type intField uint8

const (
	firstSysVar intField = maxVars
	fieldTime   intField = maxVars + maxSysVars + iota - 1
	fieldStateNo
	fieldPrevStateNo
	fieldAnim
	fieldLife
	fieldPower
	fieldRoundNo
	fieldRoundState
	fieldHitCount
	fieldHitPauseTime
	fieldMoveContact
)

// in reads the field in ctx.
func (f intField) in(ctx *Context) int {
	if int(f) < len(ctx.Vars) {
		return ctx.Vars[f]
	}
	return f.pastVars(ctx)
}

// pastVars is in for any field but a var: a call of its own, so that in is small
// enough for the compiler to inline.
//
//go:noinline
func (f intField) pastVars(ctx *Context) int {
	switch f {
	case fieldTime:
		return ctx.Time
	case fieldStateNo:
		return ctx.StateNo
	case fieldPrevStateNo:
		return ctx.PrevStateNo
	case fieldAnim:
		return ctx.Anim
	case fieldLife:
		return ctx.Health
	case fieldPower:
		return ctx.Player().Power
	case fieldRoundNo:
		return ctx.runner().Round
	case fieldRoundState:
		return ctx.runner().RoundState
	case fieldHitCount:
		return ctx.HitCount
	case fieldHitPauseTime:
		return ctx.HitPauseTime
	case fieldMoveContact:
		return ctx.MoveContactTime
	}
	return ctx.SysVars[f-firstSysVar]
}

// intTriggers are the triggers that are an int of the Context.
var intTriggers = map[string]intField{
	"time":         fieldTime,
	"statetime":    fieldTime, // StateTime is Time (compiler.go:4261)
	"stateno":      fieldStateNo,
	"prevstateno":  fieldPrevStateNo,
	"anim":         fieldAnim,
	"life":         fieldLife,
	"power":        fieldPower,
	"roundno":      fieldRoundNo,
	"roundstate":   fieldRoundState, // sys.roundState (system.go:1908-1923), set by the engine each tick
	"hitcount":     fieldHitCount,
	"hitpausetime": fieldHitPauseTime, // bytecode.go:2615-2616
	"movecontact":  fieldMoveContact,  // char.go:5967-5973: |mctime| unless the last contact was a reversal
}

// varField is var(idx) or sysvar(idx), ok false for another kind or an index past
// the fixed slots (see Context.ExtraVars).
func varField(kind string, idx int) (f intField, ok bool) {
	switch {
	case idx < 0:
		return 0, false
	case kind == "var" && idx < maxVars:
		return intField(idx), true
	case kind == "sysvar" && idx < maxSysVars:
		return firstSysVar + intField(idx), true
	}
	return 0, false
}

// onOpponent reads the field in another fighter, without the reading state a redirection sets, nil when the
// int has no such quick read.
func (f intField) onOpponent() opponentFunc {
	if f < maxVars {
		return func(o *Context) Value { return intValue(float64(o.Vars[f])) }
	}
	switch f {
	case fieldTime:
		return func(o *Context) Value { return intValue(float64(o.Time)) }
	case fieldStateNo:
		return func(o *Context) Value { return intValue(float64(o.StateNo)) }
	case fieldPrevStateNo:
		return func(o *Context) Value { return intValue(float64(o.PrevStateNo)) }
	case fieldAnim:
		return func(o *Context) Value { return intValue(float64(o.Anim)) }
	case fieldLife:
		return func(o *Context) Value { return intValue(float64(o.Health)) }
	case fieldPower:
		return func(o *Context) Value { return intValue(float64(o.Player().Power)) }
	case fieldHitPauseTime:
		return func(o *Context) Value { return intValue(float64(o.HitPauseTime)) }
	case fieldMoveContact:
		return func(o *Context) Value { return intValue(float64(o.MoveContactTime)) }
	}
	return nil
}

// readingField is a read of the int at f, as it is.
func readingField(f intField) code {
	c := reading(func(ctx *Context) Value { return intValue(float64(f.in(ctx))) })
	c.isField, c.field = true, f
	c.onOpponent = f.onOpponent()
	return c
}
