package input

import (
	"math"
	"strings"
)

// The input buffer: for each of the four directions and ten buttons, a
// signed tick counter -- n > 0 is the n-th consecutive tick the key is held,
// -n the n-th it is not (Ikemen GO updateInputTime, input.go:697-760). A
// press is a counter at 1, a release at -1 right after; everything a step
// asks of a key (press, hold, release, charge) reads these counters, the
// current tick's and the previous tick's.

// Indices of the directions in inputBuffer.dirs, the order of
// directionSet.flags.
const (
	dirUp = iota
	dirDown
	dirBack
	dirForward
	numDirs
)

// buttonLetters are the ten buttons of a command string (input.go:2160-2170),
// the order of inputBuffer.buttons.
const buttonLetters = "abcxyzsdwm"

const numButtons = len(buttonLetters)

// buttonIndex returns the index of the button name in inputBuffer.buttons, -1
// for a name no command string can use.
func buttonIndex(name string) int {
	if len(name) != 1 {
		return -1
	}
	return strings.IndexByte(buttonLetters, name[0])
}

// flags returns d as flags in the order of inputBuffer.dirs.
func (d directionSet) flags() [numDirs]bool {
	return [numDirs]bool{d.up, d.down, d.back, d.forward}
}

// inputBuffer holds one tick's counters. Its zero value reads every key as
// not held, as the buffer of a fighter that has not been fed any input.
type inputBuffer struct {
	dirs    [numDirs]int32
	buttons [numButtons]int32
}

// buffers is the current tick's input buffer with the previous tick's, which
// release and charge read (Ikemen GO's Up, Dp... fields, input.go:699-715).
type buffers struct {
	cur, prev inputBuffer
}

// advanceCounter moves one key's counter one tick on.
func advanceCounter(c int32, held bool) int32 {
	if held != (c > 0) {
		if held {
			return 1
		}
		return -1
	}
	if held {
		return c + 1
	}
	return c - 1
}

// next returns the buffer after a tick on which the given directions and
// buttons are held.
func (b inputBuffer) next(dirs directionSet, buttons [numButtons]bool) inputBuffer {
	for i, held := range dirs.flags() {
		b.dirs[i] = advanceCounter(b.dirs[i], held)
	}
	for i, held := range buttons {
		b.buttons[i] = advanceCounter(b.buttons[i], held)
	}
	return b
}

// quiet reports every key let go for two ticks or more.
func (b *inputBuffer) quiet() bool {
	for _, n := range b.dirs {
		if n > -2 {
			return false
		}
	}
	for _, n := range b.buttons {
		if n > -2 {
			return false
		}
	}
	return true
}

// strictHold is the counter of exactly the directions d: the time they are
// held and every other direction is not, negative when they are not (the
// "simple" directions of Ikemen GO's State, input.go:770-899). A diagonal is
// both its axes, and only them.
func (b inputBuffer) strictHold(d directionSet) int32 {
	intended := int32(math.MaxInt32)
	others := int32(math.MinInt32)
	for i, member := range d.flags() {
		if member {
			intended = min(intended, b.dirs[i])
		} else {
			others = max(others, b.dirs[i])
		}
	}
	return min(-others, intended)
}

// membersMin is the smallest counter of the directions d.
func (b inputBuffer) membersMin(d directionSet) int32 {
	least := int32(math.MaxInt32)
	for i, member := range d.flags() {
		if member {
			least = min(least, b.dirs[i])
		}
	}
	return least
}

// held reports every direction of d held.
func (b inputBuffer) held(d directionSet) bool {
	return b.membersMin(d) > 0
}

// leaving reports every direction of d released this tick or held the tick
// before: the gate of the release states, which keeps UF held from triggering
// ~U (Ikemen GO input.go:984-990, issue 2626).
func (b buffers) leaving(d directionSet) bool {
	for i, member := range d.flags() {
		if member && b.cur.dirs[i] >= 0 && b.prev.dirs[i] <= 0 {
			return false
		}
	}
	return true
}

// releaseStrict is the state of "~D": the strict hold of D, negated, once D
// is leaving (input.go:981-1164). It is 1 on the tick the exact directions
// stop being held, whether they are let go or another is added.
func (b buffers) releaseStrict(d directionSet) int32 {
	if !b.leaving(d) {
		return 0
	}
	return -b.cur.strictHold(d)
}

// releaseDollar is the state of "~$D": ticks since a direction of d was
// released, or, when they are all still held, since another direction last
// changed (input.go:1166-1284).
func (b buffers) releaseDollar(d directionSet) int32 {
	if !b.leaving(d) {
		return 0
	}
	if least := b.cur.membersMin(d); least < 0 {
		return -least
	}
	nearest := int32(math.MaxInt32)
	for i, member := range d.flags() {
		if !member {
			nearest = min(nearest, abs32(b.cur.dirs[i]))
		}
	}
	return nearest
}

func abs32(n int32) int32 {
	if n < 0 {
		return -n
	}
	return n
}

// holdDollar is the state of "$D": 0 when the directions of d are not all
// held, else the ticks since any direction last changed, held or released
// (the smallest of the four counters, input.go:901-960): "$F" is fresh again
// when D is let go with F held, as kfm's blocking, "$F, x", needs.
func (b buffers) holdDollar(d directionSet) int32 {
	if !b.cur.held(d) {
		return 0
	}
	least := int32(math.MaxInt32)
	for _, n := range b.cur.dirs {
		least = min(least, abs32(n))
	}
	return least
}

// dirState is the state of the direction key of s: the number of ticks the
// press, hold or release has lasted.
func (b buffers) dirState(s step) int32 {
	switch {
	case !s.dirTilde && !s.dollar:
		return b.cur.strictHold(s.dirs)
	case !s.dirTilde:
		return b.holdDollar(s.dirs)
	case !s.dollar:
		return b.releaseStrict(s.dirs)
	}
	return b.releaseDollar(s.dirs)
}

// dirCharge is the charge of the direction key of s, a "~" key: how many
// ticks it was held before the release (StateCharge, input.go:1428-1451,
// 1532-1781).
func (b buffers) dirCharge(s step) int32 {
	if s.dollar {
		return b.prev.membersMin(s.dirs)
	}
	return b.releaseCharge(s.dirs)
}

// releaseCharge is the charge of "~D": the previous hold, capped by the time
// the other directions have been let go -- except a direction pressed this
// very tick, which a charge released into it must not lose to
// (input.go:1388-1400, 1532-1541).
func (b buffers) releaseCharge(d directionSet) int32 {
	others := int32(math.MinInt32)
	for i, member := range d.flags() {
		if member {
			continue
		}
		c := b.cur.dirs[i]
		if c == 1 {
			c = math.MinInt32
		}
		others = max(others, c)
	}
	return max(0, min(-others, b.prev.membersMin(d)))
}

// buttonState is the state of the button i: its counter, or, for "~", the
// ticks since its release (input.go:1286-1347).
func (b buffers) buttonState(i int, tilde bool) int32 {
	c, p := b.cur.buttons[i], b.prev.buttons[i]
	if !tilde {
		return c
	}
	if c < 0 || p > 0 {
		return -c
	}
	return 0
}

// buttonCharge is the ticks the button i was held before its release
// (input.go:1818-1850).
func (b buffers) buttonCharge(i int) int32 {
	return b.prev.buttons[i]
}
