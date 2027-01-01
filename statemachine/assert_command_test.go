package statemachine

import (
	"fmt"
	"github.com/openkakutou/character/cns"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
)

func init() {
	namedCases["assertcommand"] = namedCase{
		params: map[string]string{"name": `"x"`, "buffer.time": differs},
		prepare: func(runner, enemy *evaluator.Context) {
			runner.Cheats, enemy.Cheats = []input.Cheat{{Name: "x"}}, []input.Cheat{{Name: "x"}}
		},
		observe: func(runner, enemy *evaluator.Context) []any {
			return []any{runner.ActiveCommands["x"], enemy.ActiveCommands["x"], len(runner.CommandAsserts), fmt.Sprint(enemy.CommandAsserts)}
		},
		want: []any{false, true, 0, "[{x 3}]"},
	}
}

// AssertCommand reads the name as written between its quotes and a buffer.time of 1 without one (assertCommand.Run,
// bytecode.go:11866-11885); a name no list has is warned of (char.go:5412-5414).
func TestAssertCommand_NameAndBufferTime(t *testing.T) {
	ctx := evaluator.Context{Cheats: []input.Cheat{{Name: "QCF_a"}}}
	run(t, &ctx, "AssertCommand", map[string]string{"name": `"QCF_a"`})
	if !ctx.ActiveCommands["QCF_a"] || len(ctx.CommandAsserts) != 1 || ctx.CommandAsserts[0].Time != 1 {
		t.Errorf("recognized %v, asked %v, want QCF_a for 1 tick", ctx.ActiveCommands, ctx.CommandAsserts)
	}
	run(t, &ctx, "AssertCommand", map[string]string{"name": `"nobody"`, "buffer.time": "4"})
	if len(ctx.Warnings) != 1 || len(ctx.CommandAsserts) != 1 {
		t.Errorf("an unknown name: warnings %v, asked %v, want one warning and nothing asked", ctx.Warnings, ctx.CommandAsserts)
	}
}

// A .cns reaches the controller with the quotes of its name taken off by the character library (cns/parser.go, unquote): the
// name is asserted as it comes, and a .zss one that keeps its quotes gives the same.
func TestAssertCommand_NameOfAFileWithoutQuotes(t *testing.T) {
	states, err := cns.Parse(strings.NewReader("[Statedef 5]\n[State 5]\ntype = AssertCommand\ntrigger1 = 1\nname = \"QCF_a\"\nbuffer.time = 2\n"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := evaluator.Context{Cheats: []input.Cheat{{Name: "QCF_a"}}}
	if _, err := ApplyController(states[0].Controllers[0], &ctx, nil); err != nil {
		t.Fatal(err)
	}
	if !ctx.ActiveCommands["QCF_a"] || len(ctx.CommandAsserts) != 1 || ctx.CommandAsserts[0].Time != 2 {
		t.Errorf("recognized %v, asked %v, want QCF_a for 2 ticks", ctx.ActiveCommands, ctx.CommandAsserts)
	}
}

// A helper without keyctrl shares the lists of its player and its own command is always false (char.go:5344, 12534): the
// command is asserted on the player, whether the helper runs the controller or is named by a redirectid, and the helper keeps
// nothing (tick_commands.go writes its own set only with keyctrl).
func TestAssertCommand_HelperWithoutKeyCtrlAssertsOnItsPlayer(t *testing.T) {
	player := evaluator.Context{Cheats: []input.Cheat{{Name: "x"}}}
	helper := evaluator.Context{IsHelper: true, Root: &player, Cheats: player.Cheats}
	run(t, &helper, "AssertCommand", map[string]string{"name": `"x"`, "buffer.time": "2"})
	if !player.ActiveCommands["x"] || len(player.CommandAsserts) != 1 || player.CommandAsserts[0].Time != 2 {
		t.Errorf("player: recognized %v, asked %v, want x for 2 ticks", player.ActiveCommands, player.CommandAsserts)
	}
	if len(helper.CommandAsserts) != 0 || helper.ActiveCommands["x"] {
		t.Errorf("helper: recognized %v, asked %v, want nothing", helper.ActiveCommands, helper.CommandAsserts)
	}
}

// A helper with keyctrl has lists of its own: it keeps the assertion.
func TestAssertCommand_HelperWithKeyCtrlAssertsOnItself(t *testing.T) {
	player := evaluator.Context{Cheats: []input.Cheat{{Name: "x"}}}
	helper := evaluator.Context{IsHelper: true, Root: &player, Cheats: player.Cheats, KeyCtrl: [3]bool{true}}
	run(t, &helper, "AssertCommand", map[string]string{"name": `"x"`})
	if len(helper.CommandAsserts) != 1 || len(player.CommandAsserts) != 0 {
		t.Errorf("helper asked %v, player asked %v, want the helper's only", helper.CommandAsserts, player.CommandAsserts)
	}
}

// A helper has no list at its first action (Char.tick makes it after, char.go:12524-12536): nothing is asserted, a warning.
func TestAssertCommand_FirstActionOfAHelperAssertsNothing(t *testing.T) {
	player := evaluator.Context{Cheats: []input.Cheat{{Name: "x"}}}
	for _, keyctrl := range []bool{true, false} {
		helper := evaluator.Context{IsHelper: true, Root: &player, Cheats: player.Cheats, KeyCtrl: [3]bool{keyctrl}, NoCommandList: true}
		run(t, &helper, "AssertCommand", map[string]string{"name": `"x"`})
		if len(helper.CommandAsserts) != 0 || len(player.CommandAsserts) != 0 || len(helper.Warnings) != 1 {
			t.Errorf("keyctrl %v: helper asked %v, player asked %v, warnings %v, want nothing and one warning", keyctrl, helper.CommandAsserts, player.CommandAsserts, helper.Warnings)
		}
	}
}

// An empty name draws a command of the fighter's own list with Rand, which moves the seed, for the buffer time given or the
// command's own when it is 0 or less (Char.assertCommand, char.go:5386-5405).
func TestAssertCommand_EmptyNameDrawsACommandOfTheOwnList(t *testing.T) {
	cheats := []input.Cheat{{Name: "a", BufferTime: 4}, {Name: "b", BufferTime: 5}, {Name: "c", BufferTime: 6}}
	for _, c := range []struct {
		params map[string]string
		time   int
	}{{map[string]string{"name": `""`}, 1}, {map[string]string{"name": `""`, "buffer.time": "0"}, -1}, {map[string]string{"name": `""`, "buffer.time": "2"}, 2}} {
		ctx := evaluator.Context{RandSeed: 12345, Cheats: cheats}
		seen := evaluator.Context{RandSeed: 12345}
		picked := cheats[evaluator.RandomRange(&seen, 0, 2)]
		want := c.time
		if want == -1 {
			want = picked.BufferTime
		}
		run(t, &ctx, "AssertCommand", c.params)
		if len(ctx.CommandAsserts) != 1 || ctx.CommandAsserts[0] != (evaluator.CommandAssertion{Name: picked.Name, Time: want}) {
			t.Errorf("%v: asked %v, want %s for %d", c.params, ctx.CommandAsserts, picked.Name, want)
		}
		if ctx.RandSeed != seen.RandSeed || ctx.RandSeed == 12345 {
			t.Errorf("%v: seed %d, want it moved to %d", c.params, ctx.RandSeed, seen.RandSeed)
		}
	}
}

// A list without a command asserts nothing and does not draw.
func TestAssertCommand_EmptyNameWithoutCommandsAssertsNothing(t *testing.T) {
	ctx := evaluator.Context{RandSeed: 12345}
	run(t, &ctx, "AssertCommand", map[string]string{"name": `""`})
	if len(ctx.CommandAsserts) != 0 || ctx.RandSeed != 12345 || len(ctx.Warnings) != 0 {
		t.Errorf("asked %v, seed %d, warnings %v, want nothing, 12345 and none", ctx.CommandAsserts, ctx.RandSeed, ctx.Warnings)
	}
}
