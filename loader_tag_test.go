package engine

import (
	"path/filepath"
	"slices"
	"testing"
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
