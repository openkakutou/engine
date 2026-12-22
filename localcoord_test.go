package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// A stage start of -70 is -70 for a fighter 320 wide and -140 for one 640 wide
// (-70 / 0.5), and 70 / 0.5 = 140 on the other side.
func TestFighterProgram_StartX_IsTheStagesStartInTheFightersSpace(t *testing.T) {
	wide, err := evaluator.ParseConstantFilesAt(640, 480)
	if err != nil {
		t.Fatal(err)
	}
	if got := (FighterProgram{Constants: wide}).StartX(-70); got != -140 {
		t.Errorf("640 wide: StartX(-70) = %v, want -140", got)
	}
	if got := (FighterProgram{}).StartX(70); got != 70 {
		t.Errorf("320 wide: StartX(70) = %v, want 70", got)
	}
}

func TestFighterProgram_Scl_IsRawLocalScl(t *testing.T) {
	wide, err := evaluator.ParseConstantFilesAt(640, 480)
	if err != nil {
		t.Fatal(err)
	}
	if got := (FighterProgram{Constants: wide}).Scl(); got != 0.5 {
		t.Errorf("640 wide: Scl() = %v, want 0.5", got)
	}
	if got := (FighterProgram{}).Scl(); got != 1 {
		t.Errorf("no constants: Scl() = %v, want 1", got)
	}
}

// A program built from a request that names its localcoord has the defaults of
// that width: ground.front 16 doubles for 640, and 320 or none leaves nothing.
func TestFighterProgram_WithLocalcoord_ScalesTheDefaults(t *testing.T) {
	wide := FighterProgram{}.WithLocalcoord(640, 480)
	if got := wide.Constants.Lookup("size.ground.front").Number; got != 32 {
		t.Errorf("640: size.ground.front = %v, want 32", got)
	}
	if wide.LocalcoordWidth != 640 || wide.Scl() != 0.5 {
		t.Errorf("640: width %d, Scl %v, want 640 and 0.5", wide.LocalcoordWidth, wide.Scl())
	}
	if plain := (FighterProgram{}).WithLocalcoord(0, 0); plain.Constants != nil {
		t.Error("no localcoord: constants set, want the program as it was")
	}
}
