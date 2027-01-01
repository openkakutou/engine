package engine

import (
	"testing"

	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// v1.0.0, compiler.go:8189-8203, 8621-8634: the commands of data/common.cmd are appended to every character's, a
// one-on-one one too, and read their keys: TagShiftFwd is the button w (common.cmd:23-30). The blank ones, with no
// step (input.go:2031-2036), read nothing.
func TestTick_ACommonCommandACharacterLacksIsReadInAOneOnOneMatch(t *testing.T) {
	prog := loadReferenceProgram(t, kfmZssDef).WithStates(map[int]cns.StateDef{
		0: standing(0,
			recordVar("0", `command = "TagShiftFwd"`),
			recordVar("1", `command = "TagShiftBack"`),
			recordVar("2", `command = "holdfwd"`)),
	})
	state, progs, rts := projMatch(t, prog, 900)
	for _, tc := range []struct {
		button string
		want   [3]int
	}{
		{"w", [3]int{1, 0, 0}},
		{"d", [3]int{0, 1, 0}},
	} {
		in := [2]input.TickInput{pressing(tc.button), {}}
		res, err := Tick(*state, progs, rts, in, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		vars := res.Fighters[match.SideP1].Context.Vars
		if got := [3]int{int(vars[0]), int(vars[1]), int(vars[2])}; got != tc.want {
			t.Errorf("pressing %s reads [TagShiftFwd TagShiftBack holdfwd] = %v, want %v", tc.button, got, tc.want)
		}
	}
}

// The [Remap] of the character's command file applies to the commands of data/common.cmd as to its own (compiler.go:8217-8268
// reads the remap once, for every command of the text, common.cmd's included): with w = a, TagShiftFwd is the button a.
func TestTick_ACharactersRemapAppliesToTheCommonCommands(t *testing.T) {
	prog := NewFighterProgram(map[int]cns.StateDef{0: standing(0, recordVar("0", `command = "TagShiftFwd"`))}, nil,
		cmd.CommandFile{Remap: map[string]string{"w": "a"}}).
		WithCommonCommands([]cmd.Command{{Name: "TagShiftFwd", Input: "w", Time: 1, BufferTime: 1}})
	state, progs, rts := projMatch(t, prog, 900)
	for button, want := range map[string]int{"a": 1, "w": 0} {
		in := [2]input.TickInput{pressing(button), {}}
		res, err := Tick(*state, progs, rts, in, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		if got := int(res.Fighters[match.SideP1].Context.Vars[0]); got != want {
			t.Errorf("pressing %s reads TagShiftFwd = %d, want %d", button, got, want)
		}
	}
}
