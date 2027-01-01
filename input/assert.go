package input

import (
	"slices"

	"github.com/openkakutou/character/cmd"
)

// Asserted is the state with every command of cmds named name recognized for time ticks, this one counted: it sets the
// buffer time left of each to time, as CommandList.Assert does (v1.0.0, input.go:2854-2869), alternatives of the name
// included. A time of 0 or less ends what they had. The state given is left as it was.
func (s State) Asserted(name string, time int, cmds cmd.CommandFile) State {
	next := s
	if len(s.progress) == len(cmds.Commands) {
		next.progress = slices.Clone(s.progress)
	} else {
		next.progress = make([]commandProgress, len(cmds.Commands))
		for i := range next.progress {
			next.progress[i].matchedTick = -1
		}
	}
	for i := range cmds.Commands {
		if cmds.Commands[i].Name == name {
			next.progress[i].bufferLeft = max(time, 0) // below 0 it reads as 0
		}
	}
	// The steps are skipped while nothing is buffered, so a command that is must say so.
	next.buffered = next.buffered || time > 0
	return next
}

// blankBuffer is a command without keys asserted: its name and the ticks left of its buffer time.
type blankBuffer struct {
	name string
	left int
}

// AssertedBlank is the state with a command that is not stepped, a blank one of data/common.cmd, recognized for time ticks:
// it counts its buffer time down as any command does (Command.Step, v1.0.0, input.go:2449-2456). A time of 0 or less ends it.
func (s State) AssertedBlank(name string, time int) State {
	next := s
	next.blanks = nil
	for _, b := range s.blanks {
		if b.name != name {
			next.blanks = append(next.blanks, b)
		}
	}
	if time > 0 {
		next.blanks = append(next.blanks, blankBuffer{name: name, left: time})
		next.buffered = true
	}
	return next
}

// stepBlanks counts the buffer time of the blank commands down by a tick, unless the buffer is frozen, and adds those that
// are still recognized to active. Without one, it does nothing and asks for nothing.
func stepBlanks(blanks []blankBuffer, rules Rules, active map[string]bool) ([]blankBuffer, map[string]bool) {
	if len(blanks) == 0 {
		return nil, active
	}
	var left []blankBuffer
	for _, b := range blanks {
		if !rules.FreezeBuffer {
			b.left--
		}
		if b.left > 0 {
			left = append(left, b)
			active = withActive(active, b.name)
		}
	}
	return left, active
}
