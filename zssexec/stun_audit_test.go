package zssexec

import (
	"strings"
	"testing"

	"github.com/openkakutou/character/zss"
	"github.com/openkakutou/engine/v2/evaluator"
)

// Ikemen GO v1.0.0's data/dizzy.zss and data/guardbreak.zss compile and have nothing the engine cannot run, the
// message on the lifebar aside.
func TestAudit_RealDizzyAndGuardBreakZss_HaveNoGapAndNoCompileError(t *testing.T) {
	consts := mustOpen(t, "../testdata/reference/common.const")
	defer consts.Close()
	constants, err := evaluator.ParseConstantFiles(consts)
	if err != nil {
		t.Fatal(err)
	}
	for name, states := range map[string][]int{
		"dizzy.zss":      {6565300, 6565301, 6565302, 6565303, 6565310, -2},
		"guardbreak.zss": {6565400, 6565401, -2},
	} {
		t.Run(name, func(t *testing.T) {
			file := mustOpen(t, "../testdata/reference/"+name)
			defer file.Close()
			script, err := zss.Parse(file)
			if err != nil {
				t.Fatalf("zss.Parse: %v", err)
			}
			prog := CompileWith(script, constants)
			if errs := prog.Errors(); len(errs) != 0 {
				t.Fatalf("Compile errors: %v", errs)
			}
			for _, number := range states {
				if _, ok := prog.Header(number); !ok {
					t.Errorf("no Statedef %d", number)
				}
			}
			for _, gap := range auditGaps(prog) {
				if !strings.HasSuffix(gap, "unsupported controller lifebarAction") {
					t.Error(gap)
				}
			}
		})
	}
}
