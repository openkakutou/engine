package engine

import (
	"reflect"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// The runtimes and the Context the engine keeps from tick to tick are empty when
// Tick returns, whether it succeeds or fails: a match that is over is let go.
func TestTick_WhatItKeepsBetweenTicks_HoldsNothingOfTheMatch(t *testing.T) {
	for _, name := range []string{"a tick", "a tick that fails"} {
		s := newHitScenario(t, nil)
		if name == "a tick that fails" {
			s.programs[match.SideP2].States = map[int]cns.StateDef{0: standing(0, changeTo("200", "notatrigger"))}
		}
		_, err := Tick(s.state, s.programs, s.runtimes, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 1})
		if failed := err != nil; failed != (name == "a tick that fails") {
			t.Fatalf("%s: err = %v", name, err)
		}
		if !reflect.ValueOf(tickRuntimes).IsZero() {
			t.Errorf("%s leaves something in tickRuntimes", name)
		}
		if !reflect.ValueOf(commandCtx).IsZero() {
			t.Errorf("%s leaves something in commandCtx", name)
		}
	}
}
