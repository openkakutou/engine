package statemachine

import (
	"fmt"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	registerActing("AssertCommand", applyAssertCommand)
}

// applyAssertCommand is assertCommand.Run (bytecode.go:11866-11885): the command is recognized in the lists of on for
// buffer.time ticks (1 without one). The name is taken as written, not read as an expression (compiler_functions.go:6470-6477).
func applyAssertCommand(ctrl cns.Controller, runner, on *evaluator.Context) error {
	name := commandName(ctrl.Parameters["name"])
	time, written, err := evalOptional(ctrl, "buffer.time", runner)
	if err != nil {
		return err
	}
	if !written {
		time = 1
	}
	// A helper at its first action has no list yet (Char.tick makes it after, char.go:12524-12536): nothing is asserted.
	if on.NoCommandList {
		runner.Warnings = append(runner.Warnings, fmt.Sprintf("attempted to assert an invalid command: %s", name))
		return nil
	}
	lists := commandListOf(on)
	if name == "" {
		var drawn bool
		name, time, drawn = drawCommand(runner, lists, time)
		if !drawn {
			return nil
		}
	}
	if !lists.AssertCommand(name, int(time)) {
		runner.Warnings = append(runner.Warnings, fmt.Sprintf("attempted to assert an invalid command: %s", name))
	}
	return nil
}

// commandName is the name a controller gives, without its quotes. The compiler demands them (compiler_functions.go:6470-6474),
// but the character library takes them off a .cns value (cns/parser.go, unquote) and keeps them in a .zss one, and it cannot
// tell a value that had them: both forms are accepted, and the "not enclosed in quotes" error of Ikemen GO is not raised.
func commandName(written string) string {
	name := strings.TrimSpace(written)
	if len(name) >= 2 && name[0] == '"' && name[len(name)-1] == '"' {
		return name[1 : len(name)-1]
	}
	return name
}

// commandListOf is the fighter whose lists an AssertCommand on c sets: a helper without keyctrl shares the lists of its
// player (c.cmd, v1.0.0, char.go:12534) and its own command is always false (5344), so it is its player.
func commandListOf(c *evaluator.Context) *evaluator.Context {
	if c.IsHelper && !c.KeyCtrl[0] && c.Root != nil {
		return c.Root
	}
	return c
}

// drawCommand is the command an AssertCommand without a name asserts: one of the fighter's own list, drawn with Rand from the
// match's seed, and for the buffer time it was given, or its own when that is 0 or less (Char.assertCommand, v1.0.0,
// char.go:5386-5405). It reports false for a list without a command, where v1.0.0 asserts nothing and warns of nothing.
func drawCommand(runner, lists *evaluator.Context, time float64) (name string, bufferTime float64, drawn bool) {
	if len(lists.Cheats) == 0 {
		return "", time, false
	}
	picked := lists.Cheats[evaluator.RandomRange(runner, 0, int32(len(lists.Cheats)-1))]
	if time <= 0 {
		time = float64(picked.BufferTime)
	}
	return picked.Name, time, true
}
