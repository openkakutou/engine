// Package input reads raw per-tick device input (directions and button
// presses) and matches it, within a buffered time window, against
// character/cmd's .cmd command definitions -- so a state-machine
// controller's "Command" trigger (already wired to read
// evaluator.Context.ActiveCommands, see engine/evaluator) can resolve
// correctly. See the package doc comment on Step for the buffered matching
// contract itself; this file covers only the small .cmd command-string
// mini-language used to describe a single command's required input
// sequence.
package input

import (
	"slices"
	"strings"
)

// directionSet is the set of directional inputs required (or, on a
// TickInput, currently held) at one tick. A diagonal is the simultaneous
// combination of its two axes (e.g. down-forward is down && forward), the
// same way a real 8-way stick/D-pad position is read -- there is no
// separate "diagonal" flag to keep in sync with its two components.
type directionSet struct {
	up, down, back, forward bool
}

// step is one element of a parsed command's required input sequence: an
// optional required direction (hasDir distinguishes "must be exactly this
// direction" from "direction is irrelevant to this step", since a
// button-only step like "a" must not care about stick position) plus zero
// or more buttons that must all be held simultaneously.
type step struct {
	// hold is set by a "/" prefix: the step matches on every tick its
	// inputs are held. Without it the step matches only on the tick they
	// become pressed (Ikemen GO input.go:2621-2625, "t == 1"), so a held
	// direction is one press, never a repeated one.
	hold bool
	// dollar is set by a "$" prefix: the step's directions are held whatever
	// else is (Ikemen GO input.go:901-960): $F holds on F, UF and DF.
	dollar bool
	// greater is set by a ">" prefix: no other key may change on the tick
	// the step is checked after the previous one (Ikemen GO input.go:1868).
	greater bool
	hasDir  bool
	dirs    directionSet
	// dirTilde and dirCharge are the "~" (release) and charge time
	// ("~30B": held at least 30 ticks) of the direction key.
	dirTilde  bool
	dirCharge int32
	// moreDirs are the direction keys a step writes after its first ("/$F+D", Dabura's
	// holddiagfwd), each a step of that direction alone: all must hold, and D, without a
	// "$", does not while another direction is held, so that one never matches.
	moreDirs []step
	buttons  []stepButton
}

// stepButton is one button of a step, with its own "~" and charge time:
// "~x+y" releases x while pressing y (Ikemen GO input.go:2223-2245 reads the
// prefixes of each "+" part).
type stepButton struct {
	name   string
	tilde  bool
	charge int32
}

// directionCodes maps every MUGEN/Ikemen GO direction token this package
// recognizes to the directionSet it requires. Matched case-sensitively,
// exactly as written (uppercase, per MUGEN convention) -- unlike buttons,
// direction tokens are never case-folded: a real .cmd command string can
// legitimately combine an uppercase direction with a same-letter lowercase
// button (e.g. "B" for back plus the "b" kick button both appear in "B+b"),
// so case is the only thing that tells them apart.
var directionCodes = map[string]directionSet{
	"U":  {up: true},
	"D":  {down: true},
	"B":  {back: true},
	"F":  {forward: true},
	"UB": {up: true, back: true},
	"UF": {up: true, forward: true},
	"DB": {down: true, back: true},
	"DF": {down: true, forward: true},
}

// compiledCommand is a command string parsed once: its steps and the order
// they are tried in each tick.
type compiledCommand struct {
	steps []step
	// order lists the step indexes from the last to the first, so one input
	// cannot complete two consecutive steps; a run of steps that match
	// together (dirToButton) is listed forwards, to complete in one tick
	// (Ikemen GO input.go:2385-2410).
	order []int
	// beginsAlone is set when the first step can match while no key moves: see
	// beginsAlone.
	beginsAlone bool
}

// holdOnly reports a command whose every step is held ("/$B"), which a
// character of a MUGEN version buffers for one tick.
func (c *compiledCommand) holdOnly() bool {
	for _, s := range c.steps {
		if !s.hold {
			return false
		}
	}
	return len(c.steps) > 0
}

// commandsCache memoizes compile by its raw input string, so Step's
// per-tick, per-fighter call (see matcher.go) does not re-split/re-parse
// the same character-loaded, match-lifetime-static c.Input string on every
// simulation tick. Safe as a plain, unsynchronized map for the same
// single-threaded, no-goroutines reason engine/evaluator's own parseCache
// is (see .vibe/decisions/009-011).
var commandsCache = make(map[string]*compiledCommand)

// compileCached returns the compiled form of input, reusing a cached result
// for an input string already seen.
func compileCached(input string) *compiledCommand {
	if c, ok := commandsCache[input]; ok {
		return c
	}
	steps := parseSteps(input)
	c := &compiledCommand{steps: steps, order: tryOrder(steps)}
	c.beginsAlone = len(steps) > 0 && matchesQuiet(steps[0])
	commandsCache[input] = c
	return c
}

// matchesQuiet reports a step that can match with every key let go for two ticks or
// more: every state of a press is then below 0 and of a release above 1, which only
// a held step takes.
func matchesQuiet(s step) bool {
	if !s.hasDir && len(s.buttons) == 0 {
		return true
	}
	if !s.hold {
		return false
	}
	if s.hasDir && s.dirTilde {
		return true
	}
	return slices.ContainsFunc(s.buttons, func(k stepButton) bool { return k.tilde })
}

// tryOrder returns the order the steps are tried in.
func tryOrder(steps []step) []int {
	order := make([]int, 0, len(steps))
	for i := len(steps) - 1; i >= 0; {
		if i == 0 || !dirToButton(steps[i-1], steps[i]) {
			order = append(order, i)
			i--
			continue
		}
		start := i - 1
		for start > 0 && dirToButton(steps[start-1], steps[start]) {
			start--
		}
		for j := start; j <= i; j++ {
			order = append(order, j)
		}
		i = start - 1
	}
	return order
}

// parseSteps splits a .cmd Command.Input string (e.g. "~D, DF, F, a") into
// its ordered sequence of required steps. Steps are comma-separated;
// within a step, "+" joins inputs that must be held simultaneously (e.g.
// "D+a"). A stray empty step (e.g. from a doubled or trailing comma) is
// dropped rather than producing an unmatchable step that would block the
// whole command from ever completing. An input with no recognizable
// tokens at all returns a nil slice. Consecutive identical direction steps
// are expanded as Ikemen GO does (expandRepeats).
func parseSteps(input string) []step {
	var steps []step
	for _, tok := range strings.Split(input, ",") {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		steps = append(steps, parseStep(tok))
	}
	return expandRepeats(steps)
}

// prefix is the modifiers written before one "+" part of a step (Ikemen GO
// input.go:2214-2264). charge is the number written after "~".
type prefix struct {
	greater, slash, tilde, dollar bool
	charge                        int32
}

// parsePrefix reads the modifiers at the start of part and returns them with
// the rest of the part.
func parsePrefix(part string) (prefix, string) {
	var p prefix
	for part != "" {
		switch part[0] {
		case '>':
			p.greater = true
			part = strings.TrimSpace(part[1:])
		case '~':
			p.tilde = true
			p.charge, part = readCharge(part[1:], p.charge)
		case '/':
			// shortcut: Ikemen GO also reads a charge time after "/" ("/30B", held
			// 30 ticks); no corpus command writes it, so the digits stay in the
			// token, which then never matches. Add it with a real command.
			p.slash = true
			part = strings.TrimSpace(part[1:])
		case '$':
			p.dollar = true
			part = strings.TrimSpace(part[1:])
		default:
			return p, part
		}
	}
	return p, part
}

// readCharge reads the digits at the start of s as a charge time, keeping
// current when there are none (or they read 0, input.go:2223-2245), and
// returns the rest of s.
func readCharge(s string, current int32) (int32, string) {
	s = strings.TrimSpace(s)
	var n int32
	for s != "" && s[0] >= '0' && s[0] <= '9' {
		n = n*10 + int32(s[0]-'0')
		s = strings.TrimSpace(s[1:])
	}
	if n > 0 {
		return n, s
	}
	return current, s
}

// parseStep parses one comma-separated token of a command string into the
// step it requires.
func parseStep(tok string) step {
	var s step
	for _, part := range strings.Split(tok, "+") {
		part = strings.TrimSpace(part)
		pre, body := parsePrefix(part)
		if body == "" {
			continue
		}
		body = firstKey(body)
		s.greater = s.greater || pre.greater
		// A "/" in any part holds the whole step, as Ikemen GO propagates it
		// (input.go:2480-2503).
		s.hold = s.hold || pre.slash
		if dirs, ok := directionCodes[body]; ok {
			if s.hasDir {
				s.moreDirs = append(s.moreDirs, step{hasDir: true, dirs: dirs, dollar: pre.dollar, dirTilde: pre.tilde, dirCharge: pre.charge})
				continue
			}
			s.hasDir, s.dirs, s.dollar, s.dirTilde, s.dirCharge = true, dirs, pre.dollar, pre.tilde, pre.charge
			continue
		}
		s.buttons = append(s.buttons, stepButton{name: strings.ToLower(body), tilde: pre.tilde, charge: pre.charge})
	}
	return s
}

// firstKey is the one key a "+" part is read as: a part that writes several
// keys without a "+" ("BD", "xy") is an error that a character without an
// ikemenversion ignores, and only the first key is parsed (input.go:2154-2178,
// 2266-2342, compiler.go:8752-8757). A direction with its second letter
// ("DB") is one key. shortcut: a part that does not start with a key the
// engine reads is kept whole.
func firstKey(body string) string {
	if _, ok := directionCodes[body]; ok {
		return body
	}
	if len(body) > 1 {
		if _, ok := directionCodes[body[:2]]; ok {
			return body[:2]
		}
	}
	if strings.IndexByte("UDBF"+buttonLetters, body[0]) < 0 {
		return body
	}
	return body[:1]
}

// expandRepeats rewrites each direction step identical to the one before it
// into ">~X, >X" (Ikemen GO AutoGreaterExpand, input.go:2415-2466), so that
// "F, F" needs F released, with nothing else changing, before the second
// press. Ikemen GO does it for every command whose autogreater is on, which
// is its default (compiler.go:8732) and what character/cmd carries no
// override of. shortcut: always on, so a [Command] with "autogreater = 0"
// gets the expansion anyway; character/cmd would have to carry it.
func expandRepeats(steps []step) []step {
	need := false
	for i := 1; i < len(steps); i++ {
		if repeatsDirection(steps[i-1], steps[i]) {
			need = true
			break
		}
	}
	if !need {
		return steps
	}
	out := make([]step, 0, 2*len(steps))
	out = append(out, steps[0])
	for i := 1; i < len(steps); i++ {
		prev, cur := steps[i-1], steps[i]
		if !repeatsDirection(prev, cur) {
			out = append(out, cur)
			continue
		}
		release := step{greater: true, hasDir: true, dirs: cur.dirs, dirTilde: !cur.dirTilde, dollar: cur.dollar}
		press := cur
		press.greater = true
		out = append(out, release, press)
	}
	return out
}

// repeatsDirection reports whether a and b are the same lone direction step
// (IsSingleDirection and EqualSteps, input.go:2024-2028, 2078-2093).
func repeatsDirection(a, b step) bool {
	if !a.hasDir || !b.hasDir || len(a.buttons) > 0 || len(b.buttons) > 0 || len(a.moreDirs) > 0 || len(b.moreDirs) > 0 {
		return false
	}
	return a.hold == b.hold && a.dollar == b.dollar && a.greater == b.greater &&
		a.dirs == b.dirs && a.dirTilde == b.dirTilde && a.dirCharge == b.dirCharge
}
