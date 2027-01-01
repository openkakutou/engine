package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// The quirk of a MUGEN command is decided when the file is read, by the version of its character (compiler.go:8333-8335):
// a MUGEN character that runs the states of an Ikemen GO one still buffers a command of held keys for one tick, whichever
// way the tick recognizes its commands.
func TestTickFighter_AMugenCharactersCommandsKeepTheQuirkInTheStatesOfAnIkemenOne(t *testing.T) {
	own := FighterProgram{States: idleStates(), Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}}}
	own.Commands = cmd.CommandFile{
		Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 3},
		Commands: []cmd.Command{{Name: "holdback", Input: "/$B", Time: 1}},
	}
	opp := own
	opp.IkemenVersion = [3]uint16{1, 0, 0}
	rt, err := own.NewRuntime(match.FighterState{Side: match.SideP1, Facing: match.FacingRight, Health: 1000})
	if err != nil {
		t.Fatal(err)
	}
	rt.Context.InOpponentStates = true
	rt.Context.StateOwner = 1
	var all [match.MaxPlayers]FighterProgram
	all[0], all[1] = own, opp
	progs := fighterPrograms{own: own, all: &all}
	for tick, in := range []input.TickInput{{Left: true}, {}} {
		if _, err := tickFighterAgainst(progs, &rt, &evaluator.Context{}, in, tick+1, [2]float64{}, evaluator.Camera{}, 1, 0); err != nil {
			t.Fatal(err)
		}
	}
	if rt.Context.ActiveCommands["holdback"] {
		t.Error("holdback is still active one tick after the release, want the one tick of a MUGEN character")
	}
}
