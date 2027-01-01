package evaluator

// CommandAssertion is a command an AssertCommand keeps recognized for Time ticks, this one counted.
type CommandAssertion struct {
	Name string
	Time int
}

// AssertCommand is Char.assertCommand (v1.0.0, char.go:5386-5415) for a name: the command is recognized for time ticks in
// each list of the fighter that has it, its own and those of the other players (c.cmd). The sets of the commands
// recognized say so at once, and the next command step sets the buffer time of the lists (CommandAsserts). It reports
// whether some list has the name.
// shortcut: a name that is not written ("") asserts nothing, where v1.0.0 draws one of the commands of the list.
func (c *Context) AssertCommand(name string, time int) bool {
	found := false
	own := c.selfSlot()
	present := c.presentSlots()
	if indexOfCheat(c.Cheats, name) >= 0 {
		c.ActiveCommands = withCommand(c.ActiveCommands, name, time > 0)
		found = true
	}
	for slot := range c.OtherCommands {
		if slot == own || present&slotBit(slot) == 0 || indexOfCheat(c.commandNames(slot), name) < 0 {
			continue
		}
		c.OtherCommands[slot] = withCommand(c.OtherCommands[slot], name, time > 0)
		found = true
	}
	if found {
		c.CommandAsserts = append(c.CommandAsserts, CommandAssertion{Name: name, Time: time})
	}
	return found
}

// withCommand is the set with name in it, or without it, as a set of its own: the one given may be a caller's.
func withCommand(set map[string]bool, name string, recognized bool) map[string]bool {
	next := make(map[string]bool, len(set)+1)
	for other := range set {
		next[other] = true
	}
	if recognized {
		next[name] = true
	} else {
		delete(next, name)
	}
	return next
}
