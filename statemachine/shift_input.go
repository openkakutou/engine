package statemachine

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	registerActing("ShiftInput", applyShiftInput)
}

// shiftKeyNames are the keys a ShiftInput names, at the index the keys have in the pairs (compiler_functions.go:7036-7068).
var shiftKeyNames = [...]string{"U", "D", "L", "R", "a", "b", "c", "x", "y", "z", "s", "d", "w", "m"}

// shiftKey is the index of the key called name, -1 for none. B and F are refused, as v1.0.0 refuses them when it reads the
// character.
func shiftKey(name string) (int, error) {
	for i, key := range shiftKeyNames {
		if name == key {
			return i, nil
		}
	}
	if strings.EqualFold(name, "none") {
		return -1, nil
	}
	if name == "B" || name == "F" {
		return -1, fmt.Errorf("ShiftInput: 'B' and 'F' symbols not accepted, must be 'L' or 'R'")
	}
	return -1, fmt.Errorf("ShiftInput: invalid key name %q", name)
}

// applyShiftInput is shiftInput.Run (bytecode.go:15378-15416). v1.0.0 writes the pairs on the fighter that runs it, c, not
// on the one a redirectid names, crun, which it only looks up: that is reproduced, on runner (bytecode.go:15395-15413).
func applyShiftInput(ctrl cns.Controller, runner, _ *evaluator.Context) error {
	src, err := shiftKey(strings.TrimSpace(ctrl.Parameters["input"]))
	if err != nil {
		return err
	}
	dst, err := shiftKey(strings.TrimSpace(ctrl.Parameters["output"]))
	if err != nil {
		return err
	}
	// Both none forget every pair; a source of none alone does nothing.
	if src < 0 {
		if dst < 0 {
			runner.InputShift = nil
		}
		return nil
	}
	// A list of its own: the one given may be a caller's.
	pairs := slices.Clone(runner.InputShift)
	for i := range pairs {
		if pairs[i][0] == src {
			pairs[i][1] = dst
			runner.InputShift = pairs
			return nil
		}
	}
	runner.InputShift = append(pairs, [2]int{src, dst})
	return nil
}
