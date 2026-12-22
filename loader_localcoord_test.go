package engine

import (
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// char.go:4261-4267: the first "localcoord" of the first [Info], read by Atoi
// (a value left out keeps its default, 0 or text read as 0).
func TestReadLocalcoord_ReadsTheFirstInfoLine(t *testing.T) {
	cases := map[string]struct{ width, height int }{
		"[Info]\nname = \"A\"\n":                              {320, 240},
		"[Info]\nlocalcoord = 854,480\n":                      {854, 480},
		"[Info]\nlocalcoord = 640\n":                          {640, 240},
		"[Info]\nlocalcoord = 640.9, 480\n":                   {640, 480},
		"[Info]\nlocalcoord = x, 480\n":                       {0, 480},
		"[Info]\nlocalcoord = 640,480\nlocalcoord = 1,1\n":    {640, 480},
		"[Files]\nlocalcoord = 1,1\n[Info]\nlocalcoord=2,3\n": {2, 3},
		"[Info]\n[Info]\nlocalcoord = 5,6\n":                  {320, 240},
		"[Info]\nlocalcoord = 640,480 ; wide\n":               {640, 480},
		"":                                                    {320, 240},
	}
	for text, want := range cases {
		width, height := readLocalcoord(strings.NewReader(text))
		if width != want.width || height != want.height {
			t.Errorf("%q: %d x %d, want %d x %d", text, width, height, want.width, want.height)
		}
	}
}

// A character written in 640 by 480 carries that on its program and its
// constants, so that its defaults are scaled.
func TestLoadFighterProgramFS_ALocalcoordOf640_ScalesTheDefaults(t *testing.T) {
	defPath := filepath.Join(referenceDir, kfmCnsDef)
	ch := loadChar(t, defPath)
	fsys := mapFSOf(t, referenceDir)
	def := string(fsys[kfmCnsDef].Data)
	fsys[kfmCnsDef] = &fstest.MapFile{Data: []byte(strings.Replace(def, "localcoord = 320,240", "localcoord = 640,480", 1))}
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
