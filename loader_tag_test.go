package engine

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/character"
	"github.com/openkakutou/character/cns"
)

func commandNames(p FighterProgram) []string {
	var names []string
	for _, c := range p.Commands.Commands {
		names = append(names, c.Name)
	}
	return names
}

func TestLoadTagFighterProgram_AddsTagStatesCommandsAndConstants(t *testing.T) {
	tag := loadTagReferenceProgram(t, kfmZssDef)
	plain := loadReferenceProgram(t, kfmZssDef)
	for _, number := range []int{stateTagEnteringScreen, stateTagLeavingScreen, stateTagWaitingOutside, 6565620, 6565621} {
		if !tag.hasState(number) || plain.hasState(number) {
			t.Errorf("state %d: Tag program has it %v, plain program %v, want true, false", number, tag.hasState(number), plain.hasState(number))
		}
	}
	if !slices.Contains(commandNames(tag), "TagShiftFwd") || !slices.Contains(commandNames(tag), "TagShiftBack") {
		t.Errorf("Tag commands = %v, want the TagShift commands of common.cmd:15-30", commandNames(tag))
	}
	if slices.Contains(commandNames(plain), "TagShiftFwd") {
		t.Errorf("a one-on-one program has the Tag commands: %v", commandNames(plain))
	}
	if got := tag.Constants.Lookup("taginvelx").Float(); got != 12.5 {
		t.Errorf("TagInVelX = %v, want 12.5 (common.const:38)", got)
	}
	if got := plain.Constants.Lookup("taginvelx").Float(); got != 0 {
		t.Errorf("a one-on-one program reads TagInVelX = %v, want 0: common.const is loaded for Tag only", got)
	}
}

func TestLoadTagFighterProgram_CharactersOwnValuesStayWithCommonOnesLoaded(t *testing.T) {
	tag := loadTagReferenceProgram(t, kfmZssDef)
	if got := tag.Constants.Lookup("velocity.run.fwd.x").Float(); got != float64(float32(4.6)) {
		t.Errorf("velocity.run.fwd.x = %v, want kfm.const's 4.6", got)
	}
}

func TestLoadTagFighterProgram_CommonFilesNotFound_AreReportedMissing(t *testing.T) {
	path := filepath.Join(referenceDir, kfmZssDef)
	_, missing, err := LoadTagFighterProgram(loadChar(t, path), path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"tag.zss", "common.cmd", "common.const"} {
		if !slices.Contains(missing, want) {
			t.Errorf("missing = %v, want it to list %s", missing, want)
		}
	}
}

// commonLoaders are the common-data loaders over an fs.FS with the OS loader
// they must agree with on the same files.
var commonLoaders = []struct {
	name   string
	fs     func(fsys fs.FS, ch *character.Character, defName string, searchDirs ...string) (FighterProgram, []string, error)
	disk   func(ch *character.Character, defPath string, searchDirs ...string) (FighterProgram, []string, error)
	number int // a state only its common file defines
}{
	{"Tag", LoadTagFighterProgramFS, LoadTagFighterProgram, stateTagEnteringScreen},
	{"Turns", LoadTurnsFighterProgramFS, LoadTurnsFighterProgram, -4},
}

func TestLoadCommonFighterProgramFS_OverTheReferenceFolder_BuildsTheProgramOfTheDisk(t *testing.T) {
	defPath := filepath.Join(referenceDir, kfmZssDef)
	ch := loadChar(t, defPath)
	for _, l := range commonLoaders {
		t.Run(l.name, func(t *testing.T) {
			want, wantMissing, err := l.disk(ch, defPath, referenceDir)
			if err != nil {
				t.Fatalf("disk loader: %v", err)
			}
			for fsName, fsys := range map[string]fs.FS{"MapFS": mapFSOf(t, referenceDir), "DirFS": os.DirFS(referenceDir)} {
				got, gotMissing, err := l.fs(fsys, ch, kfmZssDef, ".")
				if err != nil {
					t.Fatalf("%s: %v", fsName, err)
				}
				if len(gotMissing) != 0 || len(wantMissing) != 0 {
					t.Errorf("%s: missing = %v (disk %v), want none", fsName, gotMissing, wantMissing)
				}
				if !got.hasState(l.number) {
					t.Errorf("%s: the program lacks state %d of its common states file", fsName, l.number)
				}
				if !reflect.DeepEqual(got.States, want.States) {
					t.Errorf("%s: States differ from the disk program", fsName)
				}
				if !reflect.DeepEqual(commandNames(got), commandNames(want)) {
					t.Errorf("%s: commands = %v, want %v", fsName, commandNames(got), commandNames(want))
				}
				if !reflect.DeepEqual(got.Constants, want.Constants) || got.Constants == nil {
					t.Errorf("%s: Constants differ from the disk program, or are nil", fsName)
				}
				if got := got.Constants.Lookup("taginvelx").Float(); got != 12.5 {
					t.Errorf("%s: TagInVelX = %v, want 12.5 (common.const:38)", fsName, got)
				}
			}
		})
	}
}

func TestLoadTagFighterProgramFS_TagCommandsOnlyForTag(t *testing.T) {
	defPath := filepath.Join(referenceDir, kfmZssDef)
	ch := loadChar(t, defPath)
	fsys := os.DirFS(referenceDir)
	tag, _, err := LoadTagFighterProgramFS(fsys, ch, kfmZssDef, ".")
	if err != nil {
		t.Fatal(err)
	}
	turns, _, err := LoadTurnsFighterProgramFS(fsys, ch, kfmZssDef, ".")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(commandNames(tag), "TagShiftFwd") || slices.Contains(commandNames(turns), "TagShiftFwd") {
		t.Errorf("TagShiftFwd: Tag %v, Turns %v, want true, false", slices.Contains(commandNames(tag), "TagShiftFwd"), slices.Contains(commandNames(turns), "TagShiftFwd"))
	}
}

func TestLoadCommonFighterProgramFS_CommonFilesNotFound_AreReportedMissing(t *testing.T) {
	defPath := filepath.Join(referenceDir, kfmZssDef)
	ch := loadChar(t, defPath)
	_, missing, err := LoadTagFighterProgramFS(os.DirFS(referenceDir), ch, kfmZssDef)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"tag.zss", "common.cmd", "common.const"} {
		if !slices.Contains(missing, want) {
			t.Errorf("Tag missing = %v, want it to list %s", missing, want)
		}
	}
	_, missing, err = LoadTurnsFighterProgramFS(os.DirFS(referenceDir), ch, kfmZssDef)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"system.zss", "common.const"} {
		if !slices.Contains(missing, want) {
			t.Errorf("Turns missing = %v, want it to list %s", missing, want)
		}
	}
}

func TestLoadTagFighterProgramFS_MalformedCommonCmd_ReturnsAnErrorNamingTheFile(t *testing.T) {
	fsys := mapFSOf(t, referenceDir)
	fsys["common.cmd"] = &fstest.MapFile{Data: []byte("[Command]\nname = \"x\"\ncommand = \n[Command\n")}
	ch := loadChar(t, filepath.Join(referenceDir, kfmZssDef))
	_, _, err := LoadTagFighterProgramFS(fsys, ch, kfmZssDef, ".")
	if err == nil {
		t.Fatal("LoadTagFighterProgramFS with a malformed common.cmd returned no error")
	}
	if !strings.Contains(err.Error(), "common.cmd") {
		t.Errorf("error = %q, want it to name common.cmd", err)
	}
}

// compiler.go:8466-8467, 8808-8817: a positive state is the first one compiled,
// the character's own before the common states file's, so the character's
// state wins over tag.zss's (only the negative states are merged).
func TestLoadTagFighterProgramFS_CharactersOwnStateWinsOverTagZss(t *testing.T) {
	ch := loadChar(t, filepath.Join(referenceDir, kfmZssDef))
	own := cns.StateDef{Number: stateTagEnteringScreen, Type: cns.StateTypeStanding, Anim: 777}
	ch.StateDefs = append(slices.Clone(ch.StateDefs), own)
	prog, _, err := LoadTagFighterProgramFS(os.DirFS(referenceDir), ch, kfmZssDef, ".")
	if err != nil {
		t.Fatal(err)
	}
	header, ok := prog.stateHeader(stateTagEnteringScreen)
	if !ok || header.script || header.Anim != 777 {
		t.Errorf("state %d: found %v, from a script %v, anim %d; want the character's own (anim 777), not tag.zss's", stateTagEnteringScreen, ok, header.script, header.Anim)
	}
	plain, _, err := LoadTagFighterProgramFS(os.DirFS(referenceDir), loadChar(t, filepath.Join(referenceDir, kfmZssDef)), kfmZssDef, ".")
	if err != nil {
		t.Fatal(err)
	}
	if header, _ := plain.stateHeader(stateTagEnteringScreen); !header.script {
		t.Error("without its own state, state 6565600 should come from tag.zss")
	}
}
