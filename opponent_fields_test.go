package engine

import (
	"reflect"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/internal/testfill"
	"github.com/openkakutou/engine/v2/match"
)

// A field of evaluator.Opponent that snapshotOf forgets reads as 0 through
// every redirection, without any error (backlog items 109 and 110): from a
// Context with everything in it, the snapshot has everything in it.
func TestSnapshotOf_EveryFieldOfOpponentIsSet(t *testing.T) {
	var ctx evaluator.Context
	var fighter match.FighterState
	counter := 0
	testfill.NonZero(reflect.ValueOf(&ctx).Elem(), &counter, 0)
	testfill.NonZero(reflect.ValueOf(&fighter).Elem(), &counter, 0)
	ctx.OwnStates = programStates{} // an interface, which NonZero leaves nil, as the two sheets
	ctx.Sheet = onePaletteSheet{}
	o := snapshotOf(fighter, &ctx)
	ov := reflect.ValueOf(o)
	for i := 0; i < ov.NumField(); i++ {
		// ParentIsOwner is false for a parent that is a helper, which a filled Context's is.
		if ov.Field(i).IsZero() && ov.Type().Field(i).Name != "ParentIsOwner" {
			t.Errorf("snapshotOf does not set Opponent.%s: every trigger that reads it through a redirection reads 0", ov.Type().Field(i).Name)
		}
	}
}
