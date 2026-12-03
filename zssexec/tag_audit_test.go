package zssexec

import (
	"os"
	"strings"
	"testing"

	"github.com/openkakutou/character/zss"
	"github.com/openkakutou/engine/v2/evaluator"
)

// Ikemen GO's data/tag.zss, with the constants of data/common.const that name
// its states, compiles and has nothing the engine cannot run.
func TestAudit_RealTagZss_HasNoGapAndNoCompileError(t *testing.T) {
	consts := mustOpen(t, "../testdata/reference/common.const")
	defer consts.Close()
	constants, err := evaluator.ParseConstantFiles(consts)
	if err != nil {
		t.Fatal(err)
	}
	file := mustOpen(t, "../testdata/reference/tag.zss")
	defer file.Close()
	script, err := zss.Parse(file)
	if err != nil {
		t.Fatalf("zss.Parse: %v", err)
	}
	prog := CompileWith(script, constants)
	if errs := prog.Errors(); len(errs) != 0 {
		t.Fatalf("Compile errors: %v", errs)
	}
	if len(prog.entries) != 3+5+3 {
		t.Fatalf("%d blocks compiled, want the 3 Functions and 8 Statedefs of tag.zss", len(prog.entries))
	}
	for _, number := range []int{6565600, 6565610, 6565611, 6565620, 6565621, -4, -2, RelativeState} {
		if _, ok := prog.Header(number); !ok {
			t.Errorf("Statedef %d is not indexed (StateTag* of common.const:216-220, +1 as %d)", number, RelativeState)
		}
	}
	// LifebarAction shows the "partner change" message on the lifebar, which
	// the engine does not have: it is reported in Unsupported, nothing more.
	var gaps []string
	for _, gap := range auditGaps(prog) {
		if !strings.HasSuffix(gap, "unsupported controller lifebarAction") {
			gaps = append(gaps, gap)
		}
	}
	if len(gaps) != 0 {
		t.Errorf("tag.zss gaps:\n%s", strings.Join(gaps, "\n"))
	}
}

func mustOpen(t *testing.T, path string) *os.File {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return f
}
