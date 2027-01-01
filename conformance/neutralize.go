package conformance

import (
	"slices"
	"sort"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/statemachine"
)

// neverTrue is the trigger a neutralized controller gets: it never passes.
const neverTrue = "0"

// neutralizeState returns a copy of def in which every controller that mentions an unknown trigger, or whose trigger
// fails to parse, can never fire (its triggers are replaced by a never-true expression), so the run goes on instead of
// failing on the first unsupported trigger. It also returns the number of controllers neutralized for an unparsable
// trigger or parameter. The given state is not modified.
func neutralizeState(def cns.StateDef) (cns.StateDef, int) {
	unparsableCount := 0
	controllers := make([]cns.Controller, len(def.Controllers))
	copy(controllers, def.Controllers)
	for i, ctrl := range controllers {
		unknown, unparsable := statemachine.UnknownTriggers(ctrl)
		if unparsable {
			unparsableCount++
		}
		if unparsable || len(unknown) > 0 {
			controllers[i].Triggers = []string{neverTrue}
			controllers[i].TriggerAll = nil
			controllers[i].TriggerGroups = [][]string{{neverTrue}}
		}
	}
	def.Controllers = controllers
	return def, unparsableCount
}

// stateExposure is what a fighter standing in a state is exposed to each
// tick: the unsupported controller types and unknown trigger names its
// controllers use (each once per state), and its controller counts.
type stateExposure struct {
	unsupportedTypes []string
	unknownTriggers  []string
	controllers      int
	supported        int
}

// merged is the exposure of a state run as two parts, e and other: the controllers are added, the names united.
func (e stateExposure) merged(other stateExposure) stateExposure {
	e.controllers += other.controllers
	e.supported += other.supported
	e.unsupportedTypes = mergedNames(e.unsupportedTypes, other.unsupportedTypes)
	e.unknownTriggers = mergedNames(e.unknownTriggers, other.unknownTriggers)
	return e
}

// mergedNames is the sorted union of two sorted lists of names.
func mergedNames(a, b []string) []string {
	united := append(slices.Clone(a), b...)
	slices.Sort(united)
	return slices.Compact(united)
}

// exposureOf computes the exposure of one state.
func exposureOf(def cns.StateDef) stateExposure {
	// Controller types are matched case-insensitively (as statemachine does),
	// so they are reported lower-cased: one entry per type across characters.
	types := map[string]bool{}
	triggers := map[string]bool{}
	e := stateExposure{controllers: len(def.Controllers)}
	for _, ctrl := range def.Controllers {
		if statemachine.EngineHandles(ctrl.Type) {
			e.supported++
		} else {
			types[strings.ToLower(ctrl.Type)] = true
		}
		unknown, _ := statemachine.UnknownTriggers(ctrl)
		for _, name := range unknown {
			triggers[name] = true
		}
	}
	for name := range types {
		e.unsupportedTypes = append(e.unsupportedTypes, name)
	}
	for name := range triggers {
		e.unknownTriggers = append(e.unknownTriggers, name)
	}
	sort.Strings(e.unsupportedTypes)
	sort.Strings(e.unknownTriggers)
	return e
}
