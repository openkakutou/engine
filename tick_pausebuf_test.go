package engine

import (
	"strconv"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// pauseBufStates plays a SuperPause of 10 ticks (the first tick asks, ticks
// 2 to 11 are paused) while the opponent, who starts a move when its command
// "press" (the b button) completes, holds b on the ticks pressed says. It
// gives the opponent's state each tick: 200 is the move.
func pauseBufStates(t *testing.T, endCmdBufTime int, pressed func(tick int) bool) []int {
	t.Helper()
	params := map[string]string{"time": "10", "endcmdbuftime": strconv.Itoa(endCmdBufTime)}
	pauser := counterProgram(ctrlWith("SuperPause", "Time = 0", params))
	state, progs, rts := projMatch(t, pauser, 900)
	listener := FighterProgram{States: map[int]cns.StateDef{
		-1:  {Number: -1, Controllers: []cns.Controller{ctrlWith("ChangeState", `command = "press"`, map[string]string{"value": "200"})}},
		0:   {Number: 0, Type: cns.StateTypeStanding, Ctrl: true},
		200: {Number: 200, Type: cns.StateTypeStanding},
	}, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}},
		Commands: cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1}, Commands: []cmd.Command{{Name: "press", Input: "b"}}}}
	progs[1] = listener
	rt2, err := listener.NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt2
	var states []int
	current := *state
	for tick := 1; tick <= 16; tick++ {
		keys := input.TickInput{Buttons: map[string]bool{"b": pressed(tick)}}
		res, err := Tick(current, progs, rts, [2]input.TickInput{{}, keys}, TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		current, rts = res.State, res.Fighters
		states = append(states, res.Fighters[match.SideP2].Context.StateNo)
	}
	return states
}

func firstTickIn200(states []int) int {
	for i, s := range states {
		if s == 200 {
			return i + 1
		}
	}
	return 0
}

// A fighter the pause holds still has its commands updated (commandUpdate runs
// for every character, char.go:13961-13999): a button pressed in the pause
// completes its command there, and holding it past the pause is no new press.
// Frozen as the engine did, the command waited for the pause to end and the
// held button started the move on the first free tick.
func TestTick_AButtonHeldThroughAPauseIsNoNewPressWhenItEnds(t *testing.T) {
	states := pauseBufStates(t, 0, func(tick int) bool { return tick >= 5 })
	if tick := firstTickIn200(states); tick != 0 {
		t.Errorf("the move started on tick %d (states %v), want none: the press was made during the pause", tick, states)
	}
}

// With endcmdbuftime the commands completed in the last ticks of the pause are
// buffered one tick longer and their buffer time is not spent during it
// (pausebuf, char.go:13988-13999, input.go:2543-2559): a button pressed on the
// pause's last tick starts the move on the first tick after it.
func TestTick_ACommandCompletedInTheLastTicksOfAPauseSurvivesIt(t *testing.T) {
	states := pauseBufStates(t, 2, func(tick int) bool { return tick == 11 })
	if tick := firstTickIn200(states); tick != 12 {
		t.Errorf("the move started on tick %d (states %v), want 12, the first tick after the pause", tick, states)
	}
	states = pauseBufStates(t, 2, func(tick int) bool { return tick == 8 })
	if tick := firstTickIn200(states); tick != 0 {
		t.Errorf("a press before the last 2 ticks started the move on tick %d (states %v), want none", tick, states)
	}
	states = pauseBufStates(t, 0, func(tick int) bool { return tick == 11 })
	if tick := firstTickIn200(states); tick != 0 {
		t.Errorf("without endcmdbuftime the press of the last pause tick started the move on tick %d (states %v), want none", tick, states)
	}
}

// The commands of a fighter follow its own version, in another's states too (commandUpdate runs at
// minus 3, v1.0.0, char.go:3679-3685, 13294, 13311).
func TestCommandRules_AreOfTheFightersOwnVersion(t *testing.T) {
	rt := FighterRuntime{Context: evaluator.Context{MugenVersion: [2]int{0, 5}, InOpponentStates: true,
		P2: evaluator.Opponent{Valid: true, IkemenChar: true, MugenVersion: [2]int{1, 1}}}}
	if rules := commandRules(&match.TeamState{}, &rt, false); !rules.Legacy {
		t.Error("a MUGEN character in the states of an Ikemen GO one buffers as an Ikemen GO one")
	}
	if got := commandExtraTime(5, &rt.Context); got != 2 {
		t.Errorf("extra time in a hit pause = %d, want WinMUGEN's 2", got)
	}
}
