package engine

import (
	"strings"
	"testing"

	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/zss"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
)

// hardcodedKeysZss has the standing, crouching, walking and jump-start
// states and no state -1: only the engine's built-in basic actions (Ikemen GO
// char.go:12300-12345) can move the fighter between them.
const hardcodedKeysZss = `
[StateDef 0; type: S; physics: S;]
null{}

[StateDef 10; type: C; physics: C;]
null{}

[StateDef 12; type: S; physics: S;]
null{}

[StateDef 20; type: S; physics: S;]
null{}

[StateDef 40; type: S; physics: S; ctrl: 0;]
null{}

[StateDef 100; type: S; physics: S;]
null{}
`

func runHardcodedKeys(t *testing.T, source string, inputs ...input.TickInput) []int {
	t.Helper()
	prog := NewFighterProgram(nil, nil, cmd.CommandFile{}).WithScripts([]zss.Script{mustScript(t, source)})
	m := newE2EMatch(t, prog)
	var states []int
	for _, in := range inputs {
		if err := m.step(in); err != nil {
			t.Fatal(err)
		}
		stateNo, _, _ := m.p1()
		states = append(states, stateNo)
	}
	return states
}

func TestTick_HardcodedKeys_BasicActionsWithControl(t *testing.T) {
	right, up, down := input.TickInput{Right: true}, input.TickInput{Up: true}, input.TickInput{Down: true}
	for _, tc := range []struct {
		name   string
		inputs []input.TickInput
		want   []int
	}{
		// char.go:12331-12335: forward held in a standing state walks.
		{"forward walks", []input.TickInput{right, right}, []int{20, 20}},
		// char.go:12338-12342: walking without forward brakes to state 0.
		{"release brakes", []input.TickInput{right, {}}, []int{20, 0}},
		// char.go:12308-12312: up held in a standing state jumps.
		{"up jumps", []input.TickInput{up}, []int{40}},
		// char.go:12320-12326: down comes before walking in the chain.
		{"down crouches", []input.TickInput{{Down: true, Right: true}}, []int{10}},
		// char.go:12327-12330: a crouching state without down stands up.
		{"release stands up", []input.TickInput{down, {}}, []int{10, 12}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := runHardcodedKeys(t, hardcodedKeysZss, tc.inputs...)
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("states = %v, want %v", got, tc.want)
				}
			}
		})
	}
}

func TestTick_HardcodedKeys_NothingWithoutControl(t *testing.T) {
	// char.go:12305: the basic actions need ctrl.
	source := hardcodedKeysZss + `
[StateDef 5; type: S; physics: S; ctrl: 0;]
null{}
[StateDef -1]
if stateNo = 0 && time = 0 {
	changeState{value: 5}
}
`
	got := runHardcodedKeys(t, source, input.TickInput{}, input.TickInput{Right: true}, input.TickInput{Up: true})
	if got[1] != 5 || got[2] != 5 {
		t.Errorf("states = %v, want to stay in 5 without control", got)
	}
}

// char.go:12300-12345 checks the flags the states asserted the tick before:
// a state 0 asserting nowalk keeps the fighter from walking.
func TestTick_NoWalkKeepsTheFighterStanding(t *testing.T) {
	source := strings.Replace(hardcodedKeysZss, "[StateDef 0; type: S; physics: S;]\nnull{}", "[StateDef 0; type: S; physics: S;]\nassertSpecial{flag: nowalk}", 1)
	fwd := input.TickInput{Right: true}
	states := runHardcodedKeys(t, source, input.TickInput{}, fwd, fwd, fwd)
	for _, s := range states {
		if s == 20 {
			t.Fatalf("states = %v, want no walk (20) under nowalk", states)
		}
	}
	if walked := runHardcodedKeys(t, hardcodedKeysZss, input.TickInput{}, fwd, fwd); walked[len(walked)-1] != 20 {
		t.Fatalf("without nowalk the fighter walks: %v", walked)
	}
}

// airJumpZss has the air states and no state -1 or 40: only the engine's own
// air jump (Ikemen GO char.go:12313-12319) can enter state 45. State 50 puts
// the fighter 100 above the ground (no gravity, physics N), 55 puts it 20
// above, 60 is the ground between two flights.
const airJumpZss = `
[StateDef 45; type: A; physics: N; ctrl: 0;]
if time = 2 {
	changeState{value: 50; ctrl: 1}
}

[StateDef 50; type: A; physics: N; ctrl: 1;]
if time = 0 {
	posSet{y: -100}
}

[StateDef 55; type: A; physics: N; ctrl: 1;]
if time = 0 {
	posSet{y: -20}
}

[StateDef 60; type: S; physics: N; ctrl: 0;]
if time = 0 {
	posSet{y: 0}
}
if time = 1 {
	changeState{value: 50; ctrl: 1}
}
`

func runStatesWithAirJump(t *testing.T, start int, source string, inputs ...input.TickInput) []int {
	t.Helper()
	consts, err := evaluator.ParseConstants(strings.NewReader("[Movement]\nairjump.num = 1\nairjump.height = 35\n"))
	if err != nil {
		t.Fatal(err)
	}
	prog := NewFighterProgram(nil, nil, cmd.CommandFile{}).WithScripts([]zss.Script{mustScript(t, source)})
	prog.Constants = consts
	m := newE2EMatchAt(t, prog, start)
	var states []int
	for _, in := range inputs {
		if err := m.step(in); err != nil {
			t.Fatal(err)
		}
		stateNo, _, _ := m.p1()
		states = append(states, stateNo)
	}
	return states
}

func equalStates(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// char.go:12313-12319: up pressed on this tick (Ub == 1) in the air, at least
// movement.airjump.height (35 by default) above the ground, with fewer than
// movement.airjump.num (1) jumps made, enters state 45; it runs two ticks (time
// 0 and 1 in the script) before state 50 comes back.
func TestTick_AirJumpEntersState45OnUpPressedHighEnough(t *testing.T) {
	up, none := input.TickInput{Up: true}, input.TickInput{}
	cases := []struct {
		name   string
		start  int
		inputs []input.TickInput
		want   []int
	}{
		{"pressed 100 above the ground", 50, []input.TickInput{none, up, none, none, none}, []int{50, 45, 45, 50, 50}},
		{"held from the tick before is not a press", 50, []input.TickInput{up, up, up}, []int{50, 50, 50}},
		{"pressed only 20 above the ground", 55, []input.TickInput{none, up, none}, []int{55, 55, 55}},
		// A second press while the first jump is the only one allowed.
		{"a second press with no landing between", 50, []input.TickInput{none, up, none, none, none, up, none, up}, []int{50, 45, 45, 50, 50, 50, 50, 50}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := runStatesWithAirJump(t, tc.start, airJumpZss, tc.inputs...)
			if !equalStates(got, tc.want) {
				t.Fatalf("states = %v, want %v", got, tc.want)
			}
		})
	}
}

// char.go:12347: a fighter out of the air has made no air jump: the ground
// state 60 between two flights gives it its jump back.
func TestTick_AirJumpCountResetsOnTheGround(t *testing.T) {
	up, none := input.TickInput{Up: true}, input.TickInput{}
	source := airJumpZss + `
[StateDef -1]
if stateNo = 50 && time = 4 {
	changeState{value: 60}
}
`
	got := runStatesWithAirJump(t, 50, source, none, up, none, none, none, none, none, none, none, none, up, none)
	jumps := 0
	for i, s := range got {
		if s == 45 && (i == 0 || got[i-1] != 45) {
			jumps++
		}
	}
	if jumps != 2 {
		t.Fatalf("states = %v, want two air jumps, one before and one after the ground", got)
	}
}
