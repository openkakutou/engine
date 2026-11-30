package conformance

import (
	"reflect"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/statemachine"
)

func TestNeutralize_ControllersWithUnknownOrUnparsableTriggers_GetNeverTrueTriggers(t *testing.T) {
	original := map[int]cns.StateDef{0: {Number: 0, Controllers: []cns.Controller{
		{Type: "VarSet", Triggers: []string{"1", "nosuchtrigger = 1"}},                                               // unknown trigger
		{Type: "ChangeState", Triggers: []string{"time = 0"}, Parameters: map[string]string{"value": "nosuchparam"}}, // unknown in evaluated parameter
		{Type: "VarSet", Triggers: []string{"1 +* ("}},                                                               // unparsable
		{Type: "VarSet", Triggers: []string{"time = 0"}},                                                             // fine
		{Type: "HitDef", Triggers: []string{"1"}, Parameters: map[string]string{"animtype": "light"}},                // keyword parameter: not an expression
		{Type: "VarSet"}, // no triggers: untouched
	}}}

	got, unparsable := neutralize(original)

	ctrls := got[0].Controllers
	never := []string{"0"}
	for _, i := range []int{0, 1, 2} {
		if !reflect.DeepEqual(ctrls[i].Triggers, never) {
			t.Errorf("controller %d Triggers = %v, want %v", i, ctrls[i].Triggers, never)
		}
	}
	for _, i := range []int{3, 4, 5} {
		if !reflect.DeepEqual(ctrls[i].Triggers, original[0].Controllers[i].Triggers) {
			t.Errorf("controller %d Triggers = %v, want unchanged %v", i, ctrls[i].Triggers, original[0].Controllers[i].Triggers)
		}
	}
	if unparsable != 1 {
		t.Errorf("unparsable = %d, want 1", unparsable)
	}
	if !reflect.DeepEqual(original[0].Controllers[0].Triggers, []string{"1", "nosuchtrigger = 1"}) {
		t.Error("neutralize modified the original table")
	}
}

func TestExposureOf_RepeatedTypeAndName_CountedOncePerState(t *testing.T) {
	def := cns.StateDef{Controllers: []cns.Controller{
		{Type: "Bogus", Triggers: []string{"zzz = 1"}},
		{Type: "bogus", Triggers: []string{"zzz = 2 || yyy(1) = 3"}},
		{Type: "VarSet", Triggers: []string{"1"}},
	}}
	e := exposureOf(def)
	if !reflect.DeepEqual(e.unsupportedTypes, []string{"bogus"}) {
		t.Errorf("unsupportedTypes = %v, want [bogus]", e.unsupportedTypes)
	}
	if !reflect.DeepEqual(e.unknownTriggers, []string{"yyy()", "zzz"}) {
		t.Errorf("unknownTriggers = %v, want [yyy() zzz]", e.unknownTriggers)
	}
	if e.controllers != 3 || e.supported != 1 {
		t.Errorf("controllers/supported = %d/%d, want 3/1", e.controllers, e.supported)
	}
}

func TestExposureOf_HitDef_CountedAsSupported(t *testing.T) {
	def := cns.StateDef{Controllers: []cns.Controller{
		{Type: "hitdef", Triggers: []string{"1"}},
		{Type: "Bogus", Triggers: []string{"1"}},
	}}
	e := exposureOf(def)
	if !reflect.DeepEqual(e.unsupportedTypes, []string{"bogus"}) {
		t.Errorf("unsupportedTypes = %v, want [bogus]", e.unsupportedTypes)
	}
	if e.supported != 1 {
		t.Errorf("supported = %d, want 1", e.supported)
	}
}

func TestNeutralize_UnknownTriggerInMovementParameter_NeutralizesTheController(t *testing.T) {
	original := map[int]cns.StateDef{0: {Number: 0, Controllers: []cns.Controller{
		{Type: "VelSet", Triggers: []string{"1"}, Parameters: map[string]string{"x": "nosuchtrigger"}},
		{Type: "ChangeAnim", Triggers: []string{"1"}, Parameters: map[string]string{"value": "200", "elem": "nosuchtrigger"}},
		{Type: "LifeAdd", Triggers: []string{"1"}, Parameters: map[string]string{"value": "-1", "kill": "nosuchtrigger"}},
		{Type: "VelSet", Triggers: []string{"1"}, Parameters: map[string]string{"x": "3"}},
	}}}

	got, _ := neutralize(original)

	for i, want := range [][]string{{"0"}, {"0"}, {"0"}, {"1"}} {
		if !reflect.DeepEqual(got[0].Controllers[i].Triggers, want) {
			t.Errorf("controller %d Triggers = %v, want %v", i, got[0].Controllers[i].Triggers, want)
		}
	}
}

// A parsed controller's groups decide whether it fires (statemachine), so a
// neutralized one must lose them too, or its trigger1 would still fire.
func TestNeutralize_ControllerWithTriggerGroups_LosesItsGroups(t *testing.T) {
	original := map[int]cns.StateDef{0: {Number: 0, Controllers: []cns.Controller{
		{Type: "Null", TriggerAll: []string{"1"}, TriggerGroups: [][]string{{"1"}, {"nosuchtrigger"}}, Triggers: []string{"1", "1", "nosuchtrigger"}},
	}}}

	got, _ := neutralize(original)

	ctrl := got[0].Controllers[0]
	if ctrl.TriggerAll != nil || !reflect.DeepEqual(ctrl.TriggerGroups, [][]string{{"0"}}) {
		t.Errorf("TriggerAll = %v, TriggerGroups = %v, want nil and [[0]]", ctrl.TriggerAll, ctrl.TriggerGroups)
	}
	if len(original[0].Controllers[0].TriggerGroups) != 2 {
		t.Error("the given table was modified")
	}
}

// HitBy and NotHitBy read value and value2 as attributes (applyHitBy,
// Ikemen GO hitBySub), not expressions: common1.cns's NotHitBy value = SCA
// mentions no trigger and keeps firing.
func TestNeutralize_HitByAttributeValues_AreNotTriggers(t *testing.T) {
	for _, ctrl := range []cns.Controller{
		{Type: "NotHitBy", Triggers: []string{"1"}, Parameters: map[string]string{"value": "SCA", "time": "1"}},
		{Type: "HitBy", Triggers: []string{"1"}, Parameters: map[string]string{"value2": "SCA, NA"}},
	} {
		if unknown, _ := statemachine.UnknownTriggers(ctrl); len(unknown) != 0 {
			t.Errorf("%s unknown triggers = %v, want none", ctrl.Type, unknown)
		}
		got, _ := neutralize(map[int]cns.StateDef{170: {Number: 170, Controllers: []cns.Controller{ctrl}}})
		if !reflect.DeepEqual(got[170].Controllers[0].Triggers, ctrl.Triggers) {
			t.Errorf("%s neutralized: triggers %v", ctrl.Type, got[170].Controllers[0].Triggers)
		}
	}
}

func TestNeutralize_UnknownOrUnparsableParameterOutsideValueAndXY_NeverFires(t *testing.T) {
	original := map[int]cns.StateDef{0: {Number: 0, Controllers: []cns.Controller{
		{Type: "ChangeState", Triggers: []string{"1"}, Parameters: map[string]string{"value": "200", "anim": "nosuchanim"}},
		{Type: "HitDef", Triggers: []string{"1"}, Parameters: map[string]string{"damage": "nosuchdamage, 0"}},
		{Type: "VelSet", Triggers: []string{"1"}, Parameters: map[string]string{"x": "1 +"}},
		{Type: "HitDef", Triggers: []string{"1"}, Parameters: map[string]string{"damage": "20, 0", "priority": "3, Hit"}},
	}}}

	got, unparsable := neutralize(original)

	never := []string{"0"}
	for _, i := range []int{0, 1, 2} {
		if !reflect.DeepEqual(got[0].Controllers[i].Triggers, never) {
			t.Errorf("controller %d Triggers = %v, want %v", i, got[0].Controllers[i].Triggers, never)
		}
	}
	if !reflect.DeepEqual(got[0].Controllers[3].Triggers, []string{"1"}) {
		t.Errorf("clean HitDef Triggers = %v, want unchanged", got[0].Controllers[3].Triggers)
	}
	if unparsable != 1 {
		t.Errorf("unparsable = %d, want 1", unparsable)
	}
}
