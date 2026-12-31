package evaluator

// A redirected expression ("p2, X", "helper(5), X") reads a Context that is not its own: the one of the fighter it
// names. What belongs to the reading, not to that fighter, is kept here, beside the reading: who reads, whether the
// fighter read is in the state it runs, and the P2 it has for this expression. The simulation is single-threaded, so
// one package variable holds the reading in progress; withRedirect and its two variants (redirect.go) set it and put the
// one before it back, so that nothing has to be written on the fighter read.

// readState is the reading in progress of the Context at.
type readState struct {
	// at is the Context read: nil when no redirection runs. What is asked of any other Context is asked of
	// that Context itself.
	at *Context
	// runner is the fighter whose expression the redirections in progress are part of.
	runner *Context
	// reader is the fighter whose states the expression is, which names a command (oc, v1.0.0, bytecode.go:2206-2207):
	// the runner, but for a cond, which is read whole on the fighter it is redirected to (OC_run, bytecode.go:2029-2031).
	reader *Context
	// scl is the Scl of the fighter whose expression it is (bytecode.go's oc): the constants of at are
	// converted to that space.
	scl float64
	// hitID is the id of the hit the reader's player last took, for the NumTarget(id) of its enemy.
	hitID int
	// isIkemen is whether what the reader runs is of an Ikemen GO character.
	isIkemen bool
	// p2 is the P2 that at has for this expression.
	p2 *Context
}

// current is the reading in progress.
var current readState

// runAsOwnReader is run on ctx, a fighter a redirection reads, with the scale and the Ikemen GO flag of ctx itself
// where the reader's were, as the trigger names its own (ownReaderNode). The reading before is put back when run returns,
// or panics.
func runAsOwnReader(ctx *Context, run func(*Context) (Value, error)) (Value, error) {
	redirectStack = append(redirectStack, current)
	defer leaveRedirect()
	current.scl, current.isIkemen, current.reader = ctx.Scl(), ctx.RunsIkemenStates(), ctx
	return run(ctx)
}

// ResetReading drops the reading a recovered panic left, as a tick begins.
func ResetReading() {
	current = readState{}
	redirectStack = redirectStack[:0]
}

// leaveRedirect ends the reading enterRedirect began and puts back the one it interrupted, also when the
// expression failed.
func leaveRedirect() {
	last := len(redirectStack) - 1
	current = redirectStack[last]
	redirectStack = redirectStack[:last]
}

// runner is the fighter whose expression is being read, itself or the one that redirected to this Context: the only one
// that sees every other, and the one whose values are the match's (the round, the clock, the score, MatchInfo, SpecialFlags).
func (c *Context) runner() *Context {
	if current.at == c {
		return current.runner
	}
	return c
}

// reader is the fighter whose states name the commands the expression reads: the fighter itself, or the one that
// redirected to this Context (or this Context itself inside a cond, see readState.reader).
func (c *Context) reader() *Context {
	if current.at == c {
		return current.reader
	}
	return c
}

// readerScl is the ratio of the fighter whose expression is being read: the
// fighter itself, or the one that redirected to this Context.
func (c *Context) readerScl() float64 {
	if current.at == c {
		return current.scl
	}
	return c.Scl()
}

// readerIsIkemen is RunsIkemenStates of the fighter whose expression is being read (oc.stWgi, v1.0.0,
// char.go:9137-9145).
func (c *Context) readerIsIkemen() bool {
	if current.at == c {
		return current.isIkemen
	}
	return c.RunsIkemenStates()
}

// readerHitID is the id of the hit the player of the fighter that redirected to this Context last took, 0 for a
// Context no redirection reads.
func (c *Context) readerHitID() int {
	if current.at == c {
		return current.hitID
	}
	return 0
}

// outOfState is that what reads the fighter now is not the state it is in: no InState, or another fighter's
// expression through a redirection (minus other than 0, v1.0.0, char.go:3679-3685).
func (c *Context) outOfState() bool {
	return !c.InState || current.at == c
}

// p2 is the P2 the fighter has for the expression read: its own, or the one the redirection gave it.
func (c *Context) p2() *Context {
	if current.at == c {
		return current.p2
	}
	return c.P2
}

// p2Last is that the fighter has no P2 any more, its enemies being all over KO. A fighter a redirection reads
// has the one the redirection gave it.
func (c *Context) p2Last() bool {
	return current.at != c && c.P2Last
}
