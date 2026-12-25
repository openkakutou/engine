package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// A program built by hand leaves its versions zero: it follows the rules of
// Mugen 1.0, not WinMUGEN's, and MugenVersion reads 1.0. The loader writes
// 0.5 for a .def without mugenversion.
func TestNewRuntime_ZeroMugenVersion_FollowsMugen10(t *testing.T) {
	prog := FighterProgram{States: idleStates()}
	rt, err := prog.NewRuntime(match.FighterState{Health: 1000})
	if err != nil {
		t.Fatal(err)
	}
	if got := rt.Context.MugenVersion; got != [2]int{1, 0} {
		t.Errorf("MugenVersion = %v, want [1 0]", got)
	}
	if got := attackerHitPause(&rt.Context, 5); got != 6 {
		t.Errorf("hit pause of a hand-built program = %d, want 6 (Mugen 1.0 rules: 5 and the tick of the hit, char.go:14348)", got)
	}
	prog.MugenVersion = [2]uint16{0, 5}
	rt, err = prog.NewRuntime(match.FighterState{Health: 1000})
	if err != nil {
		t.Fatal(err)
	}
	if got := attackerHitPause(&rt.Context, 5); got != 5 {
		t.Errorf("hit pause of a WinMUGEN program = %d, want 5", got)
	}
}
