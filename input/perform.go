package input

import (
	"slices"

	"github.com/openkakutou/engine/v2/match"
)

// Held is what a player holds for one tick, its directions told from the way it
// faces, as a command writes them.
type Held struct {
	Up, Down, Back, Forward bool
	Buttons                 []string
}

const (
	// pressTicks is how long each step of a performed command is held.
	pressTicks = 2
	// chargeMargin is how much longer than asked a charged key is held.
	chargeMargin = 3
)

// Perform is a way to give a command: what to hold, tick after tick, for
// the sequence of its Input ("~D, DF, F, a") to be recognized. It is nil for an Input
// without any key.
func Perform(commandInput string) []Held {
	var held []Held
	// kept are the keys of the "/" steps, held until the end.
	var kept Held
	for _, one := range compileCached(commandInput).steps {
		keys, ticks := one.keys()
		if one.hold {
			kept = join(kept, keys)
			keys = Held{}
		}
		released := one.releasesDirection()
		if released && one.greater {
			// The direction was pressed by the step before (expandRepeats): it is only let go.
			keys = Held{}
		}
		repeats := len(held) > 0 && sharesButton(held[len(held)-1], keys)
		if repeats {
			held = append(held, kept)
		}
		for range ticks {
			held = append(held, join(kept, keys))
		}
	}
	return held
}

// keys are what a step holds and for how long: a released key is first held, long
// enough for its charge.
func (s step) keys() (keys Held, ticks int) {
	ticks = pressTicks
	charge := s.dirCharge
	for _, part := range append([]step{s}, s.moreDirs...) {
		if part.hasDir {
			keys = join(keys, Held{Up: part.dirs.up, Down: part.dirs.down, Back: part.dirs.back, Forward: part.dirs.forward})
			charge = max(charge, part.dirCharge)
		}
	}
	for _, button := range s.buttons {
		keys.Buttons = append(keys.Buttons, button.name)
		charge = max(charge, button.charge)
	}
	if charge > 0 {
		ticks = int(charge) + chargeMargin
	}
	return keys, ticks
}

// releasesDirection is a "~D" without a button.
func (s step) releasesDirection() bool {
	return s.hasDir && s.dirTilde && len(s.buttons) == 0
}

func join(a, b Held) Held {
	joined := Held{Up: a.Up || b.Up, Down: a.Down || b.Down, Back: a.Back || b.Back, Forward: a.Forward || b.Forward}
	joined.Buttons = append(joined.Buttons, a.Buttons...)
	for _, name := range b.Buttons {
		if !slices.Contains(joined.Buttons, name) {
			joined.Buttons = append(joined.Buttons, name)
		}
	}
	return joined
}

func sharesButton(before, after Held) bool {
	return slices.ContainsFunc(after.Buttons, func(name string) bool { return slices.Contains(before.Buttons, name) })
}

// TickInput is what a fighter that faces so holds on the screen.
func (h Held) TickInput(facing match.Facing) TickInput {
	in := TickInput{Up: h.Up, Down: h.Down, Left: h.Back, Right: h.Forward, Buttons: map[string]bool{}}
	if facing == match.FacingLeft {
		in.Left, in.Right = h.Forward, h.Back
	}
	for _, name := range h.Buttons {
		in.Buttons[name] = true
	}
	return in
}
