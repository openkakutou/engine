package engine

import (
	"strings"
	"testing"

	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/zss"
	"github.com/openkakutou/engine/v2/input"
)

// chargeCmd is a charge move written as the corpus characters write it
// (Blanka (SFA)'s and Bison (CVS2)'s "~45$B, F, a" shape, here 30 ticks): back
// held at least 30 ticks, then forward, then a.
const chargeCmd = `
[Defaults]
command.time = 15
command.buffer.time = 1

[Command]
name = "charge_a"
command = ~30$B, F, a
`

// chargeZss throws the move as the state -1 of a real .cmd does: when the
// command is recognized, change to state 1000.
const chargeZss = `
[StateDef 0; type: S; physics: S;]
null{}

[StateDef -1]
if command = "charge_a" {
	changeState{value: 1000}
}

[StateDef 1000; type: S; physics: S;]
null{}
`

// Ikemen GO matches "~30$B" on the tick back is released, once it had been
// held 30 ticks (input.go:1428-1434, 2628): the fighter enters state 1000 on
// the tick a is pressed after the charge and forward -- tick 32 for a 30-tick
// charge -- and never on a 29-tick one.
func TestE2E_ChargeMoveFiresOnlyAfterALongEnoughCharge(t *testing.T) {
	cf, err := cmd.Parse(strings.NewReader(chargeCmd))
	if err != nil {
		t.Fatal(err)
	}
	prog := NewFighterProgram(nil, nil, cf).WithScripts([]zss.Script{mustScript(t, chargeZss)})
	back, forward := input.TickInput{Left: true}, input.TickInput{Right: true}
	punch := input.TickInput{Right: true, Buttons: map[string]bool{"a": true}}
	for _, tc := range []struct {
		name   string
		charge int
		want   int // the tick the fighter enters state 1000, 0 for never
	}{
		{"29 ticks of charge", 29, 0},
		{"30 ticks of charge", 30, 32},
		{"45 ticks of charge", 45, 47},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newE2EMatch(t, prog)
			var seq []input.TickInput
			for i := 0; i < tc.charge; i++ {
				seq = append(seq, back)
			}
			seq = append(seq, forward, punch, input.TickInput{}, input.TickInput{})
			entered := 0
			for i, in := range seq {
				if err := m.step(in); err != nil {
					t.Fatal(err)
				}
				if stateNo, _, _ := m.p1(); stateNo == 1000 && entered == 0 {
					entered = i + 1
				}
			}
			if entered != tc.want {
				t.Errorf("entered state 1000 on tick %d, want %d", entered, tc.want)
			}
		})
	}
}
