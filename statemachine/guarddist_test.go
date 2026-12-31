package statemachine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// v1.0.0, bytecode.go:7767-7780: both names write the same reach.
func TestOverrideGuardDist_ReadsBothItsNames(t *testing.T) {
	reach := [2]float64{160, 20}
	for name, c := range map[string]struct {
		params map[string]string
		want   [2]float64
	}{
		"not written":            {nil, [2]float64{160, 20}},
		"the old name":           {map[string]string{"guard.dist": "90, 5"}, [2]float64{90, 5}},
		"the new name":           {map[string]string{"guard.dist.width": "80, 6"}, [2]float64{80, 6}},
		"the back left out is 0": {map[string]string{"guard.dist": "90"}, [2]float64{90, 0}},
		"a negative part":        {map[string]string{"guard.dist.width": "-1, 7"}, [2]float64{160, 7}},
	} {
		var ctx evaluator.Context
		if got := OverrideGuardDist(reach, cns.Controller{Parameters: c.params}, &ctx); got != c.want {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}
