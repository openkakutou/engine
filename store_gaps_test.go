package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/match"
)

// A helper enters its first state at its own turn, later in the tick: the poweradd of its header is not taken yet from
// the player that has just made it (helperInit, v1.0.0, char.go:3497, 6746, 6939; the match erza-vs-vivi of the store,
// tick 1002).
func TestTick_AHelperEntersItsFirstStateAtItsOwnTurn(t *testing.T) {
	prog := spawnerProgram(nil, ctrlWith("VarSet", "Time = 0", map[string]string{"var(2)": "Power"}))
	def := prog.States[1000]
	def.PowerAdd = -300
	prog.States[1000] = def
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {prog, at(0, match.FacingRight)}, 1: {hurtProgram(), at(300, match.FacingLeft)},
		2: {hurtProgram(), at(-900, match.FacingRight)}, 3: {hurtProgram(), at(900, match.FacingLeft)},
	})
	m.State.Options.PowerShare = false
	m.State.Fighters[0].Power = 500
	tickTeams(t, m, 1, noInput)
	c := &m.Runtimes[0].Context
	if c.Vars[2] != 500 || c.Power != 200 {
		t.Errorf("power %v once the helper is made, %d at the end of the tick, want 500 and 200", c.Vars[2], c.Power)
	}
}

// A Pause and a SuperPause of one tick both start, the second running first (sys.pausetimebuffer and
// supertimebuffer, v1.0.0, char.go:9150-9195, system.go:2833-2853; the match athena-98-vs-ant-man of the store, tick
// 958).
func TestTick_APauseAndASuperPauseOfOneTickBothRun(t *testing.T) {
	prog := hurtProgramWith(ctrlWith("Pause", "Time = 0", map[string]string{"time": "3"}), ctrlWith("SuperPause", "Time = 0", map[string]string{"time": "2", "darken": "0"}))
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {prog, at(0, match.FacingRight)}, 1: {hurtProgram(), at(300, match.FacingLeft)},
		2: {hurtProgram(), at(-900, match.FacingRight)}, 3: {hurtProgram(), at(900, match.FacingLeft)},
	})
	var held int
	for tick := 1; tick < 12; tick++ {
		before := m.Runtimes[1].Context.Time
		tickTeams(t, m, tick, noInput)
		if m.Runtimes[1].Context.Time == before {
			held++
		}
	}
	if held != 5 {
		t.Errorf("the others are held for %d ticks, want 5", held)
	}
}

// The end of the guard is a change of state in the fighter's action: with control, a MUGEN character turns toward an
// opponent that is behind it (changeStateEx, v1.0.0, char.go:6732-6735, 12024-12028; the match blaque-vs-athena-98 of
// the store, tick 500).
func TestTick_TheEndOfTheGuardTurnsTheFighter(t *testing.T) {
	prog := hurtProgram()
	prog.States[140] = cns.StateDef{Number: 140, Type: cns.StateTypeStanding, Anim: 141, Ctrl: true}
	prog.Animations = append(prog.Animations, air.Animation{Number: 141, Frames: []air.Frame{{Time: 1}}})
	guard := at(0, match.FacingRight)
	guard.StateNo = 140
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {prog, guard}, 1: {hurtProgram(), at(-30, match.FacingRight)},
		2: {hurtProgram(), at(-900, match.FacingRight)}, 3: {hurtProgram(), at(-900, match.FacingRight)},
	})
	for tick := 1; tick < 6 && m.State.Fighters[0].StateNo == 140; tick++ {
		tickTeams(t, m, tick, noInput)
	}
	if f := m.State.Fighters[0]; f.StateNo != 0 || f.Facing != match.FacingLeft {
		t.Errorf("state %d, facing %v, want 0 and turned", f.StateNo, f.Facing)
	}
}
