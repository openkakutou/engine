package conformance

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/statemachine"
)

// auditStates lists, per state, the controller types the engine does not
// handle, the trigger names it does not know and the triggers that do not
// parse. Each gap names its state.
func auditStates(defs []cns.StateDef) []string {
	var gaps []string
	for _, def := range defs {
		exposure := exposureOf(def)
		if len(exposure.unsupportedTypes) > 0 {
			gaps = append(gaps, fmt.Sprintf("state %d: unsupported controllers %v", def.Number, exposure.unsupportedTypes))
		}
		if len(exposure.unknownTriggers) > 0 {
			gaps = append(gaps, fmt.Sprintf("state %d: unknown triggers %v", def.Number, exposure.unknownTriggers))
		}
		for _, ctrl := range def.Controllers {
			if _, unparsable := statemachine.UnknownTriggers(ctrl); unparsable {
				gaps = append(gaps, fmt.Sprintf("state %d: unparsable trigger in a %s controller", def.Number, ctrl.Type))
			}
		}
	}
	return gaps
}

func TestAudit_RealCommon1Cns_EveryStateIsRunnable(t *testing.T) {
	file, err := os.Open("../testdata/reference/common1.cns")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	defs, err := cns.Parse(file)
	if err != nil {
		t.Fatalf("cns.Parse: %v", err)
	}
	if len(defs) != 51 {
		t.Fatalf("parsed %d states, want the 51 of common1.cns", len(defs))
	}
	if gaps := auditStates(defs); len(gaps) != 0 {
		t.Errorf("common1.cns gaps:\n%s", strings.Join(gaps, "\n"))
	}
}

func TestAuditStates_SyntheticGaps_AreReportedWithTheirState(t *testing.T) {
	const source = `[Statedef 7]
type = S

[State 7, A]
type = NotARealController
trigger1 = 1

[State 7, B]
type = VarSet
trigger1 = bogusTrigger = 1
v = 1
value = 1

[State 7, C]
type = VarSet
trigger1 = (1 +
v = 1
value = 1
`
	defs, err := cns.Parse(strings.NewReader(source))
	if err != nil {
		t.Fatalf("cns.Parse: %v", err)
	}
	gaps := strings.Join(auditStates(defs), "\n")
	for _, want := range []string{
		"state 7: unsupported controllers [notarealcontroller]",
		"state 7: unknown triggers [bogustrigger]",
		"state 7: unparsable trigger in a VarSet controller",
	} {
		if !strings.Contains(gaps, want) {
			t.Errorf("gaps = %q, missing %q", gaps, want)
		}
	}
}

func TestAuditStates_CleanAndEmptyInput_ReportNothing(t *testing.T) {
	defs, err := cns.Parse(strings.NewReader("[Statedef 0]\ntype = S\n\n[State 0, A]\ntype = VelSet\ntrigger1 = Time = 0\nx = 1\n"))
	if err != nil {
		t.Fatalf("cns.Parse: %v", err)
	}
	if gaps := auditStates(defs); len(gaps) != 0 {
		t.Errorf("clean state: gaps = %q, want none", gaps)
	}
	if gaps := auditStates(nil); len(gaps) != 0 {
		t.Errorf("no state: gaps = %q, want none", gaps)
	}
}
