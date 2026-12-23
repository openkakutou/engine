package engine

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/character"
	"github.com/openkakutou/character/cmd"
)

const zeroTimeCmd = `
[Defaults]
command.time = 12

[Command]
name = "plain"
command = F, B

[Command]
name = "zero"   ; written out
command = F, B, F
time = 0

[Command]
name = "five"
command = B
time = 5

[Command 2]
Name = "zeroagain"
Command = D
TIME = 0
`

// character/cmd keeps "time = 0" and no time at all as the same 0, and the
// recognition window of a command with none is the file's default; Ikemen GO
// reads a written 0 as its own (a window of one tick, input.go:2698,
// compiler.go:8737). The loader marks the commands that wrote it with a
// negative Time.
func TestLoadFighterProgramFS_ACommandWithAWrittenZeroTimeIsMarked(t *testing.T) {
	commands, err := cmd.Parse(strings.NewReader(zeroTimeCmd))
	if err != nil {
		t.Fatal(err)
	}
	fsys := fstest.MapFS{"chars/a/a.def": {}, "chars/a/a.cmd": {Data: []byte(zeroTimeCmd)}}
	ch := &character.Character{CommandFile: "a.cmd", Commands: commands}
	prog, _, err := LoadFighterProgramFS(fsys, ch, "chars/a/a.def")
	if err != nil {
		t.Fatal(err)
	}
	times := map[string]int{}
	for _, c := range prog.Commands.Commands {
		times[c.Name] = c.Time
	}
	want := map[string]int{"plain": 0, "zero": -1, "five": 5, "zeroagain": -1}
	for name, w := range want {
		if times[name] != w {
			t.Errorf("command %q has Time %d, want %d", name, times[name], w)
		}
	}
}

// A host may list the .cmd and refuse to open it (the game follows no symlink):
// the character is loaded with the commands the caller read.
func TestLoadFighterProgramFS_ACommandFileThatCannotBeOpenedKeepsTheCommandsRead(t *testing.T) {
	fsys := unopenable{fstest.MapFS{"chars/a/a.def": {}, "chars/a/a.cmd": {Data: []byte(zeroTimeCmd)}}, "chars/a/a.cmd"}
	ch := &character.Character{CommandFile: "a.cmd"}
	if _, _, err := LoadFighterProgramFS(fsys, ch, "chars/a/a.def"); err != nil {
		t.Fatal(err)
	}
}

type unopenable struct {
	fstest.MapFS
	name string
}

func (u unopenable) Open(name string) (fs.File, error) {
	if name == u.name {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return u.MapFS.Open(name)
}
