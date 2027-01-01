package input

import "github.com/openkakutou/character/cmd"

// Cheatable reports a command a computer player can be given without pressing
// it: one of more than one step, or whose first step holds more than one key
// (Char.command, char.go:5343-5376; a helper is given any command).
func Cheatable(c cmd.Command) bool {
	steps := compileCached(c.Input).steps
	if len(steps) > 1 {
		return true
	}
	if len(steps) == 0 {
		return false
	}
	first := steps[0]
	keys := len(first.buttons) + len(first.moreDirs)
	if first.hasDir {
		keys++
	}
	return keys > 1
}

// Cheat is one name of a fighter's command list, which the computer's cheated command is drawn among.
type Cheat struct {
	Name string
	// Player is that a player can be given it: its first command is Cheatable. A helper is given any.
	Player bool
	// BufferTime is the buffer time of its first command, 1 at least: the time an AssertCommand without a name gives a
	// command it drew (char.go:5398-5404; compiler.go:8299, 8315).
	BufferTime int
}

// CheatList are the names of the command list of a character in the order of their first appearance, those of own then
// those of common (data/common.cmd, appended to its text, compiler.go:8189-8203, 8621-8634): CommandList.Add groups the
// commands of a name at one index (input.go:2923-2940), the first of them being the one Char.command reads for the steps
// (char.go:5360-5370), and the computer's cheated command is an index among them (char.go:13246-13251).
func CheatList(own cmd.CommandFile, common []cmd.Command) []Cheat {
	list := make([]Cheat, 0, len(own.Commands)+len(common))
	seen := make(map[string]bool, cap(list))
	for _, commands := range [][]cmd.Command{own.Commands, common} {
		for _, c := range commands {
			if seen[c.Name] {
				continue
			}
			seen[c.Name] = true
			buffer := c.BufferTime
			if buffer == 0 && !c.ZeroBufferTime {
				buffer = own.Defaults.BufferTime
			}
			list = append(list, Cheat{Name: c.Name, Player: Cheatable(c), BufferTime: max(buffer, 1)})
		}
	}
	return list
}
