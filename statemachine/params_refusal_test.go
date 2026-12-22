package statemachine

import (
	"strings"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

type refusalCase struct {
	name    string
	ctrl    string
	params  map[string]string
	refused string // the text the refusal must hold; empty: accepted
}

// Every case was run in the Ikemen GO nightly (2026-12-22, a Kung Fu Man whose
// kfm.cns gets one more state holding the controller): refused with the
// message the third column quotes, or played. Variants and results:
// .vibe/decisions/043.
var refusalCases = []refusalCase{
	// VarSet family: what names the variable (varSetSub).
	{"varset names no variable", "VarSet", map[string]string{}, "Variable or value parameter not specified"},
	{"varadd names no variable", "VarAdd", map[string]string{}, "Variable or value parameter not specified"},
	{"parentvarset names no variable", "ParentVarSet", map[string]string{}, "Variable or value parameter not specified"},
	{"parentvaradd names no variable", "ParentVarAdd", map[string]string{}, "Variable or value parameter not specified"},
	{"v without value", "VarSet", map[string]string{"v": "1"}, "Variable or value parameter not specified"},
	{"var() without index", "VarSet", map[string]string{"var()": "3"}, "Missing variable index"},
	{"v blank", "VarSet", map[string]string{"v": "", "value": "1"}, "Empty expression"},
	{"var(1) blank value", "VarSet", map[string]string{"var(1)": ""}, "Empty expression"},
	{"value blank beside v", "VarSet", map[string]string{"v": "1", "value": ""}, "Empty expression"},
	{"unknown trigger in value", "VarSet", map[string]string{"var(1)": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"closing bracket in value", "VarSet", map[string]string{"var(1)": "3 ]"}, "closes nothing"},
	{"byte outside ASCII in value", "VarSet", map[string]string{"var(1)": "Time \u00e9"}, "is no token"},
	{"unknown trigger in var index", "VarSet", map[string]string{"var(Foo(1))": "3"}, "not a trigger of Ikemen GO"},
	{"unknown trigger in v", "VarSet", map[string]string{"v": "Foo(1)", "value": "1"}, "not a trigger of Ikemen GO"},
	{"unknown trigger in value beside v", "VarSet", map[string]string{"v": "1", "value": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"unknown trigger in redirectid", "VarSet", map[string]string{"redirectid": "Foo(1)", "var(1)": "3"}, "not a trigger of Ikemen GO"},
	{"two expressions in value", "VarSet", map[string]string{"var(1)": "1, 2"}, "Invalid data: ,"},
	{"comma ends value", "VarSet", map[string]string{"var(1)": "3,"}, "Invalid data: ,"},
	{"two expressions in v", "VarSet", map[string]string{"v": "1, 2", "value": "1"}, "Invalid data: ,"},
	{"two expressions in value beside v", "VarSet", map[string]string{"v": "1", "value": "1, 2"}, "Invalid data: ,"},
	{"two expressions in var index", "VarSet", map[string]string{"var(1, 2)": "1"}, "Invalid data: ,"},
	{"two expressions in redirectid", "VarSet", map[string]string{"redirectid": "1, 2", "var(1)": "3"}, "Invalid data: ,"},
	// VarSet family: what Ikemen GO plays.
	{"var(N) form", "VarSet", map[string]string{"var(1)": "3"}, ""},
	{"v and value", "VarSet", map[string]string{"v": "1", "value": "3"}, ""},
	{"value without variable only warns", "VarSet", map[string]string{"value": "3"}, ""},
	{"two variables only warn", "VarSet", map[string]string{"var(1)": "1", "var(2)": "2"}, ""},
	{"blank redirectid is ignored", "VarSet", map[string]string{"redirectid": "", "var(1)": "3"}, ""},
	{"redirectid", "VarSet", map[string]string{"redirectid": "1", "var(1)": "3"}, ""},
	{"index is an expression", "VarSet", map[string]string{"var(1+1)": "3"}, ""},
	{"space before the bracket", "VarSet", map[string]string{"var (1)": "3"}, ""},
	{"sysfvar", "VarSet", map[string]string{"sysfvar(2)": "1.5"}, ""},
	{"two old forms only warn", "VarSet", map[string]string{"v": "1", "fv": "2", "value": "1"}, ""},
	{"redirection comma belongs to the expression", "VarSet", map[string]string{"var(1)": "root,var(2)"}, ""},
	{"redirection keyword comma", "VarSet", map[string]string{"var(1)": "enemynear,var(2)"}, ""},
	{"unknown parameter only warns", "VarSet", map[string]string{"var(1)": "3", "foo": "1"}, ""},
	{"value and var(N)", "VarSet", map[string]string{"value": "3", "var(1)": "4"}, ""},
	{"parentvarset", "ParentVarSet", map[string]string{"var(1)": "3"}, ""},
	{"v and value with an expression", "VarSet", map[string]string{"v": "1+1", "value": "Random"}, ""},
	// The library splits "var(42+(var(42)>=1))=(enemynear,stateno)" at the
	// first "=" (Tokinomiya Kamui, Zenia Valov of the collection); the
	// controller is not one that names no variable.
	{"key split wrongly by the library", "VarSet", map[string]string{"var(42+(var(42)>": "1)+(var(43)>=1))=(enemynear,stateno)"}, ""},
	// An expression this engine cannot parse is not a refusal (decision 040),
	// though Ikemen GO refuses this one ("Empty expression").
	{"unparsable value is no refusal", "VarSet", map[string]string{"var(1)": "3 +"}, ""},
	// VarRandom.
	{"varrandom without v", "VarRandom", map[string]string{}, "v not specified"},
	{"varrandom blank v", "VarRandom", map[string]string{"v": ""}, "v not specified"},
	{"varrandom unknown trigger in v", "VarRandom", map[string]string{"v": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"varrandom two expressions in v", "VarRandom", map[string]string{"v": "1, 2"}, "Invalid data: ,"},
	{"varrandom unknown trigger in range", "VarRandom", map[string]string{"v": "1", "range": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"varrandom three expressions in range", "VarRandom", map[string]string{"v": "1", "range": "1, 2, 3"}, "Invalid data: ,"},
	{"varrandom comma ends two expressions in range", "VarRandom", map[string]string{"v": "1", "range": "1, 2,"}, "Invalid data: ,"},
	{"varrandom comma first in range", "VarRandom", map[string]string{"v": "1", "range": ",5"}, "Invalid data: ,"},
	{"varrandom unknown trigger in redirectid", "VarRandom", map[string]string{"v": "1", "redirectid": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"varrandom v", "VarRandom", map[string]string{"v": "1"}, ""},
	{"varrandom range of one", "VarRandom", map[string]string{"v": "1", "range": "5"}, ""},
	{"varrandom range of two", "VarRandom", map[string]string{"v": "1", "range": "1, 5"}, ""},
	{"varrandom blank range is ignored", "VarRandom", map[string]string{"v": "1", "range": ""}, ""},
	{"varrandom comma ends one expression in range", "VarRandom", map[string]string{"v": "1", "range": "1,"}, ""},
	// VarRangeSet.
	{"varrangeset without value", "VarRangeSet", map[string]string{}, "VarRangeSet value parameter not specified"},
	{"varrangeset blank value", "VarRangeSet", map[string]string{"value": ""}, "Empty expression"},
	{"varrangeset blank fvalue", "VarRangeSet", map[string]string{"fvalue": ""}, "Empty expression"},
	{"varrangeset unknown trigger in value", "VarRangeSet", map[string]string{"value": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"varrangeset unknown trigger in fvalue", "VarRangeSet", map[string]string{"fvalue": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"varrangeset unknown trigger in first", "VarRangeSet", map[string]string{"value": "1", "first": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"varrangeset unknown trigger in last", "VarRangeSet", map[string]string{"value": "1", "last": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"varrangeset two expressions in value", "VarRangeSet", map[string]string{"value": "1, 2"}, "Invalid data: ,"},
	{"varrangeset range", "VarRangeSet", map[string]string{"value": "1", "first": "0", "last": "10"}, ""},
	{"varrangeset fvalue", "VarRangeSet", map[string]string{"fvalue": "1.5"}, ""},
	{"varrangeset blank first is ignored", "VarRangeSet", map[string]string{"value": "1", "first": ""}, ""},
	{"varrangeset value and fvalue", "VarRangeSet", map[string]string{"value": "1", "fvalue": "2.5"}, ""},
	{"varrangeset fvalue is not read beside value", "VarRangeSet", map[string]string{"value": "1", "fvalue": "Foo(1)"}, ""},
	// A controller type that is not read through the table refuses nothing.
	{"another controller", "HitVelSet", map[string]string{"x": "Foo(1)"}, ""},
}

func TestRefusal_ParametersIkemenGoRefuses_AreRefusedWithItsWording(t *testing.T) {
	for _, tc := range refusalCases {
		t.Run(tc.name, func(t *testing.T) {
			err := Refusal(cns.Controller{Type: tc.ctrl, Parameters: tc.params}, evaluator.NewParseMemo())
			if tc.refused == "" {
				if err != nil {
					t.Errorf("Refusal = %v, want none: Ikemen GO plays it", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.refused) {
				t.Errorf("Refusal = %v, want an error holding %q", err, tc.refused)
			}
		})
	}
}
