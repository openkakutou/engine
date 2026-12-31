package evaluator

import (
	"reflect"
	"testing"

	"github.com/openkakutou/engine/v2/internal/testfill"
)

// opponentNotInContext are the fields of Opponent that fillContext does not
// carry, and why.
var opponentNotInContext = map[string]string{
	"Valid":         "an Opponent exists by being redirected to; a Context has no such flag",
	"TickStart":     "where it stood as the tick began, read by the opponent's turn only; a redirected Context never turns",
	"HasTickStart":  "goes with TickStart",
	"ParentSnap":    "a pointer to the parent a helper read through a redirection saw; Context.Parent holds it by value (TestEval_HelperRedirectionReadsTheHelpersParent)",
	"RootSnap":      "a pointer to the root, as ParentSnap",
	"ParentIsOwner": "tells which fighter ParentSnap is, read by the redirection to a helper only",
	"RootIsOwner":   "as ParentIsOwner",
}

// opponentNamedOtherwise are the fields of Opponent that fillContext carries
// under another name of Context.
var opponentNamedOtherwise = map[string]string{
	"InCustomState": "InOpponentStates",
}

// A field of Opponent that fillContext forgets reads as 0 through every
// redirection, without any error (backlog items 109 and 110).
func TestOpponent_EveryFieldIsCarriedByFillContext(t *testing.T) {
	var o Opponent
	counter := 0
	testfill.NonZero(reflect.ValueOf(&o).Elem(), &counter, 0)
	o.OwnStates = fewStates{1: true} // an interface, which NonZero leaves nil, as the two sheets
	o.Sheet = fakeSheet{}
	var c Context
	o.fillContext(&c)
	cv := reflect.ValueOf(c)
	ot := reflect.TypeOf(o)
	for i := 0; i < ot.NumField(); i++ {
		field := ot.Field(i)
		if field.Anonymous {
			// match.FighterState, embedded in both.
			if !reflect.DeepEqual(reflect.ValueOf(o).Field(i).Interface(), cv.FieldByName(field.Name).Interface()) {
				t.Errorf("fillContext does not carry the embedded %s", field.Name)
			}
			continue
		}
		if _, ok := opponentNotInContext[field.Name]; ok {
			continue
		}
		name := field.Name
		if other, ok := opponentNamedOtherwise[name]; ok {
			name = other
		}
		target := cv.FieldByName(name)
		if !target.IsValid() {
			t.Errorf("Opponent.%s has no Context.%s: name it in opponentNamedOtherwise or list it in opponentNotInContext with a reason", field.Name, name)
			continue
		}
		if target.IsZero() {
			t.Errorf("fillContext does not carry Opponent.%s into Context.%s: a redirection reads it as 0", field.Name, name)
			continue
		}
		if !reflect.DeepEqual(reflect.ValueOf(o).Field(i).Interface(), target.Interface()) {
			t.Errorf("fillContext carries Opponent.%s into Context.%s with another value", field.Name, name)
		}
	}
	for name := range opponentNotInContext {
		if _, ok := ot.FieldByName(name); !ok {
			t.Errorf("opponentNotInContext lists %s, which Opponent no longer has", name)
		}
	}
}
