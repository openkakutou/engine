package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// End-to-end scenario for backlog 090: Kung Fu Man (kfm.def with MUGEN's
// common1.cns) gets a hand-built .cns state 7000 whose SuperPause has a
// movetime, a pausebg and an endcmdbuftime that do not compile. Ikemen GO
// reads them with paramValueLoose (compiler_functions.go:3485-3495): it
// ignores them with a warning and runs the SuperPause with its defaults, so
// the match pauses for the time given (superPause.Run, bytecode.go) and the
// pauser, whose movetime defaults to 0, stands frozen with the opponent.
func TestE2E_KfmSuperPauseWithBadLooseParameters_PausesTheMatchWithDefaults(t *testing.T) {
	prog := loadReferenceProgram(t, kfmCnsDef)
	prog.States[7000] = cns.StateDef{Number: 7000, Type: cns.StateTypeStanding, Controllers: []cns.Controller{
		ctrlWith("VarAdd", "1", map[string]string{"var(0)": "1"}),
		ctrlWith("SuperPause", "Time = 0", map[string]string{
			"time": "10", "movetime": "abc", "pausebg": "unknowntrigger(1)", "endcmdbuftime": "1 +",
		}),
	}}
	m := newE2EMatchAt(t, prog, 7000)
	if err := m.step(input.TickInput{}); err != nil {
		t.Fatalf("a SuperPause with bad loose parameters must not stop the match: %v", err)
	}
	if m.state.SuperTime != 10 {
		t.Fatalf("SuperTime = %d after the SuperPause, want its time 10", m.state.SuperTime)
	}
	want := []string{"movetime = abc, ignored", "pausebg = unknowntrigger(1), ignored", "endcmdbuftime = 1 +, ignored"}
	if got := m.warnings[match.SideP1]; len(got) != len(want) {
		t.Fatalf("warnings = %q, want %q", got, want)
	}
	before := m.runtimes[match.SideP1].Context.Vars[0]
	for range 9 {
		if err := m.step(input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
	if got := m.runtimes[match.SideP1].Context.Vars[0]; got != before {
		t.Errorf("the pauser ran %d ticks during the pause, want 0 (default movetime)", got-before)
	}
	if m.state.SuperTime != 1 {
		t.Errorf("SuperTime = %d after 9 more ticks, want 1 left", m.state.SuperTime)
	}
}
