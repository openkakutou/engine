package input

import "github.com/openkakutou/character/cmd"

// Cheatable reports a command a computer player can be given without pressing
// it: one of more than one step, or whose first step holds more than one key
// (Char.command, char.go:5693-5703; a helper is given any command).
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

// DistinctNames are the names of the commands of the file in the order of
// their first appearance: Ikemen GO's CommandList groups the commands of a name
// at one index (Add, input.go:3031-3045), and the computer's cheated command is
// drawn among these indexes (char.go:13935-13944).
func DistinctNames(f cmd.CommandFile) []string {
	names := make([]string, 0, len(f.Commands))
	seen := make(map[string]bool, len(f.Commands))
	for _, c := range f.Commands {
		if !seen[c.Name] {
			seen[c.Name] = true
			names = append(names, c.Name)
		}
	}
	return names
}
