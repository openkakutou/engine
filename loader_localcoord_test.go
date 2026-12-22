package engine

import (
	"path/filepath"
	"testing"

	"github.com/openkakutou/character"
)

func TestLocalcoordOf_AWidthOrHeightOfZeroOrLess_Reads320By240(t *testing.T) {
	cases := map[[2]int][2]int{{854, 480}: {854, 480}, {0, 480}: {320, 240}, {640, 0}: {320, 240}, {-1, 480}: {320, 240}, {0, 0}: {320, 240}}
	for written, want := range cases {
		width, height := localcoordOf(&character.Character{LocalCoordWidth: written[0], LocalCoordHeight: written[1]})
		if width != want[0] || height != want[1] {
			t.Errorf("%v: %d x %d, want %v", written, width, height, want)
		}
	}
}

// A character written in 640 by 480 carries that on its program and its
// constants, so that its defaults are scaled.
func TestLoadFighterProgramFS_ALocalcoordOf640_ScalesTheDefaults(t *testing.T) {
	defPath := filepath.Join(referenceDir, kfmCnsDef)
	ch := loadChar(t, defPath)
	ch.LocalCoordWidth, ch.LocalCoordHeight = 640, 480
	fsys := mapFSOf(t, referenceDir)
	prog, _, err := LoadFighterProgramFS(fsys, ch, kfmCnsDef, ".")
	if err != nil {
		t.Fatalf("LoadFighterProgramFS: %v", err)
	}
	if prog.LocalcoordWidth != 640 || prog.LocalcoordHeight != 480 {
		t.Errorf("localcoord = %d x %d, want 640 x 480", prog.LocalcoordWidth, prog.LocalcoordHeight)
	}
	// kfm.cns does not write size.depth.top: its default 4 doubles.
	if got := prog.Constants.Lookup("size.depth.top").Number; got != 8 {
		t.Errorf("Const(size.depth.top) = %v, want 8", got)
	}
	// kfm.cns writes ground.front = 16: read as written.
	if got := prog.Constants.Lookup("size.ground.front").Number; got != 16 {
		t.Errorf("Const(size.ground.front) = %v, want the written 16", got)
	}
}

func TestLoadFighterProgram_AKfmOf320_HasTheDefaultLocalcoord(t *testing.T) {
	prog := loadReferenceProgram(t, kfmCnsDef)
	if prog.LocalcoordWidth != 320 || prog.LocalcoordHeight != 240 {
		t.Errorf("localcoord = %d x %d, want 320 x 240", prog.LocalcoordWidth, prog.LocalcoordHeight)
	}
}
