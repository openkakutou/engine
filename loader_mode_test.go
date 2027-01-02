package engine

import (
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"
)

// modeStatesFile is a states file a host gives as one of its mode's: a state only it defines.
const modeStatesFile = "[Statedef 77777]\ntype = S\n"

func TestLoadModeFighterProgramFS_LoadsTheStatesFileTheHostNames(t *testing.T) {
	defPath := filepath.Join(referenceDir, kfmZssDef)
	ch := loadChar(t, defPath)
	fsys := mapFSOf(t, referenceDir)
	fsys["mode.zss"] = &fstest.MapFile{Data: []byte(modeStatesFile)}

	with, missing, err := LoadModeFighterProgramFS(fsys, ch, kfmZssDef, []string{"mode.zss", "absent.zss"}, ".")
	if err != nil {
		t.Fatal(err)
	}
	if !with.hasState(77777) {
		t.Error("the program lacks state 77777 of the host's states file")
	}
	if !slices.Equal(missing, []string{"absent.zss"}) {
		t.Errorf("missing = %v, want only the file the host named and the folders lack", missing)
	}
	without, _, err := LoadActionFighterProgramFS(fsys, ch, kfmZssDef, ".")
	if err != nil {
		t.Fatal(err)
	}
	if without.hasState(77777) {
		t.Error("the action loader holds the host's states file, which it was not given")
	}
	if !with.hasState(stateTagEnteringScreen) || !without.hasState(stateTagEnteringScreen) {
		t.Error("the program lacks the states of tag.zss, which the mode's files come after")
	}
}
