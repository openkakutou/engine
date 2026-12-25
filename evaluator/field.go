package evaluator

import "unsafe"

// intField is the place of an int in the Context. The triggers characters test the
// most (StateNo, Time, var(N)...) are such an int, read as it is: knowing the place
// when an expression is compiled lets "var(5) = 1" be one function that reads
// and compares, instead of one that calls another to read.
type intField uintptr

// in reads the field in ctx.
func (f intField) in(ctx *Context) int {
	return *(*int)(unsafe.Add(unsafe.Pointer(ctx), uintptr(f)))
}

const intSize = unsafe.Sizeof(int(0))

// intTriggers are the triggers that are an int of the Context.
var intTriggers = map[string]intField{
	"time":         intField(unsafe.Offsetof(Context{}.Time)),
	"statetime":    intField(unsafe.Offsetof(Context{}.Time)), // StateTime is Time (compiler.go:4261)
	"stateno":      intField(unsafe.Offsetof(Context{}.StateNo)),
	"prevstateno":  intField(unsafe.Offsetof(Context{}.PrevStateNo)),
	"anim":         intField(unsafe.Offsetof(Context{}.Anim)),
	"life":         intField(unsafe.Offsetof(Context{}.Health)),
	"power":        intField(unsafe.Offsetof(Context{}.Power)),
	"roundno":      intField(unsafe.Offsetof(Context{}.Round)),
	"roundstate":   intField(unsafe.Offsetof(Context{}.RoundState)), // sys.roundState (system.go:1908-1923), set by the engine each tick
	"hitcount":     intField(unsafe.Offsetof(Context{}.HitCount)),
	"hitpausetime": intField(unsafe.Offsetof(Context{}.HitPauseTime)),    // bytecode.go:2615-2616
	"movecontact":  intField(unsafe.Offsetof(Context{}.MoveContactTime)), // char.go:5967-5973: |mctime| unless the last contact was a reversal
}

// varField is the place of var(idx) or sysvar(idx), ok false for another kind or
// an index past the fixed slots (see Context.ExtraVars).
func varField(kind string, idx int) (f intField, ok bool) {
	switch {
	case idx < 0:
		return 0, false
	case kind == "var" && idx < maxVars:
		return intField(unsafe.Offsetof(Context{}.Vars) + uintptr(idx)*intSize), true
	case kind == "sysvar" && idx < maxSysVars:
		return intField(unsafe.Offsetof(Context{}.SysVars) + uintptr(idx)*intSize), true
	}
	return 0, false
}

// opponentFields are where a snapshot of another fighter has the same ints, for
// those it carries.
var opponentFields = map[intField]uintptr{
	intTriggers["time"]:         unsafe.Offsetof(Opponent{}.Time),
	intTriggers["stateno"]:      unsafe.Offsetof(Opponent{}.StateNo),
	intTriggers["prevstateno"]:  unsafe.Offsetof(Opponent{}.PrevStateNo),
	intTriggers["anim"]:         unsafe.Offsetof(Opponent{}.Anim),
	intTriggers["life"]:         unsafe.Offsetof(Opponent{}.Health),
	intTriggers["power"]:        unsafe.Offsetof(Opponent{}.Power),
	intTriggers["hitpausetime"]: unsafe.Offsetof(Opponent{}.HitPauseTime),
	intTriggers["movecontact"]:  unsafe.Offsetof(Opponent{}.MoveContactTime),
}

// onOpponent reads the field in a snapshot, nil when a snapshot has no such int.
func (f intField) onOpponent() opponentFunc {
	offset, ok := opponentFields[f]
	vars := intField(unsafe.Offsetof(Context{}.Vars))
	if f >= vars && f < vars+maxVars*intField(intSize) {
		offset, ok = unsafe.Offsetof(Opponent{}.Vars)+uintptr(f-vars), true
	}
	if !ok {
		return nil
	}
	return func(o *Opponent) Value {
		return intValue(float64(*(*int)(unsafe.Add(unsafe.Pointer(o), offset))))
	}
}

// readingField is the int at f as an operand.
func readingField(f intField) code {
	c := reading(func(ctx *Context) Value { return intValue(float64(f.in(ctx))) })
	c.isField, c.field = true, f
	c.onOpponent = f.onOpponent()
	return c
}
