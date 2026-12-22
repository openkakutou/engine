package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// The real kfm's counter (kfm.cns state 1300): its ReversalDef (reversal.attr
// SA, AA; p1stateno 1310) reverses the other kfm's standing punch when their
// attack boxes meet: the reverser goes to 1310 untouched, the puncher's move
// counts as reversed (MoveReversed) and its HitDef is spent.
func TestE2E_KfmReversesAPunch(t *testing.T) {
	prog := loadReferenceProgram(t, kfmCnsDef)
	m := newE2EMatchAt(t, prog, 1300)
	p2 := match.FighterState{Side: match.SideP2, Position: match.Position{X: e2eP1X + 40}, Facing: match.FacingLeft, Health: 1000}
	rt2, err := prog.NewRuntime(p2)
	if err != nil {
		t.Fatal(err)
	}
	m.programs[match.SideP2], m.runtimes[match.SideP2], m.state.Fighters[match.SideP2] = prog, rt2, p2
	saw1310, reversed := false, false
	for i := 0; i < 30; i++ {
		var in [2]input.TickInput
		if i == 0 {
			in[1] = input.TickInput{Buttons: map[string]bool{"x": true}}
		}
		m.tick++
		res, err := Tick(m.state, m.programs, m.runtimes, in, TickConfig{Bounds: testBounds(), Tick: m.tick, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		m.state, m.runtimes = res.State, res.Fighters
		saw1310 = saw1310 || m.runtimes[match.SideP1].Context.StateNo == 1310
		reversed = reversed || m.runtimes[match.SideP2].Context.MoveReversedTime > 0
	}
	if !saw1310 || !reversed {
		t.Errorf("reverser in 1310 %v, punch reversed %v; want both", saw1310, reversed)
	}
	if h := m.state.Fighters[match.SideP1].Health; h != 1000 {
		t.Errorf("reverser's life = %d, want 1000 (the punch reversed)", h)
	}
}

// char.go:14490 and 12209: the reverser's p1stateno is stateChange1, the number
// changes at the reversal and the state's header (anim = 1310) runs at the start
// of its next tick, as the recorded trace shows (frame 381 of the seeded kfm
// mirror): on the tick it goes to 1310 it still shows 1300, and shows 1310 on the next.
func TestE2E_KfmReversing_EntersState1310AtItsNextTickWithAContact(t *testing.T) {
	prog := loadReferenceProgram(t, kfmCnsDef)
	m := newE2EMatchAt(t, prog, 1300)
	p2 := match.FighterState{Side: match.SideP2, Position: match.Position{X: e2eP1X + 40}, Facing: match.FacingLeft, Health: 1000}
	rt2, err := prog.NewRuntime(p2)
	if err != nil {
		t.Fatal(err)
	}
	m.programs[match.SideP2], m.runtimes[match.SideP2], m.state.Fighters[match.SideP2] = prog, rt2, p2
	var animsIn1310, contacts []int
	for i := 0; i < 30 && len(animsIn1310) < 2; i++ {
		var in [2]input.TickInput
		if i == 0 {
			in[1] = input.TickInput{Buttons: map[string]bool{"x": true}}
		}
		m.tick++
		res, err := Tick(m.state, m.programs, m.runtimes, in, TickConfig{Bounds: testBounds(), Tick: m.tick, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		m.state, m.runtimes = res.State, res.Fighters
		if c := m.runtimes[match.SideP1].Context; c.StateNo == 1310 {
			animsIn1310 = append(animsIn1310, c.Anim)
			contacts = append(contacts, c.MoveContactTime)
		}
	}
	if len(animsIn1310) < 2 || animsIn1310[0] != 1300 || animsIn1310[1] != 1310 {
		t.Errorf("animations on the first two ticks in state 1310 = %v, want [1300 1310]", animsIn1310)
	}
	// The reversal is a hit of the reverser: MoveContact and MoveHit read 1 on
	// the tick it happens (the trace's frame 381) and 0 after.
	if len(contacts) < 2 || contacts[0] != 1 || contacts[1] != 0 {
		t.Errorf("MoveContact time on the first two ticks in state 1310 = %v, want [1 0]", contacts)
	}
}
