package engine

import (
	"github.com/openkakutou/character/cmd"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// Ikemen GO steps every animation once all the fighters have acted
// (Char.tick, char.go:13050-13061, after hit detection): a fighter that acts
// after another, its enemy or one of its helpers, reads that other's animation
// element as it stood for the other's own controllers this tick.
func TestTick_AFighterActingAfterAnotherReadsItsAnimationBeforeThisTicksStep(t *testing.T) {
	// P1's animation 100 shows element 1 on its ticks 1 and 2, element 2 on
	// ticks 3 and 4.
	slow := FighterProgram{
		States: map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Anim: 100}},
		Animations: []air.Animation{
			{Number: 100, Frames: []air.Frame{{Time: 2}, {Time: 2}}},
		},
	}
	// P2 acts after P1 and writes the element of its P2, P1, into var(0) each
	// tick.
	watcher := FighterProgram{
		States: map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{
			ctrlWith("VarSet", "1", map[string]string{"var(0)": "p2,AnimElemNo(0)"}),
		}}},
		Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}},
	}
	p1 := match.FighterState{Side: match.SideP1, Position: match.Position{X: -100}, Facing: match.FacingRight, Health: 1000}
	p2 := match.FighterState{Side: match.SideP2, Position: match.Position{X: 100}, Facing: match.FacingLeft, Health: 1000}
	progs := [2]FighterProgram{slow, watcher}
	var rts [2]FighterRuntime
	var err error
	if rts[0], err = progs[0].NewRuntime(p1); err != nil {
		t.Fatal(err)
	}
	if rts[1], err = progs[1].NewRuntime(p2); err != nil {
		t.Fatal(err)
	}
	state, err := match.NewMatchState(1, 0, p1, p2)
	if err != nil {
		t.Fatal(err)
	}
	s := *state
	var seen []int
	for tick := 1; tick <= 4; tick++ {
		res, err := Tick(s, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		s, rts = res.State, res.Fighters
		seen = append(seen, res.Fighters[match.SideP2].Context.Vars[0])
	}
	want := []int{1, 1, 2, 2}
	for i := range want {
		if seen[i] != want[i] {
			t.Fatalf("element of P1 read by P2 on ticks 1 to 4 = %v, want %v", seen, want)
		}
	}
}

// Every command is updated before anyone acts (char.go:13924-14003): P1, acting
// first, reads the command P2 has made with this tick's input. P1 has the command too: a MUGEN reader
// looks the name up in its own list, and reads false for one it does not have (bytecode.go:2205-2211).
func TestTick_AFighterActingFirstReadsTheCommandItsEnemyMakesThisTick(t *testing.T) {
	commands := cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1}, Commands: []cmd.Command{{Name: "atk", Input: "a"}}}
	watcher := FighterProgram{
		States: map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{
			ctrlWith("VarSet", "1", map[string]string{"var(0)": `p2,command = "atk"`}),
		}}},
		Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}},
		Commands:   commands,
	}
	presser := FighterProgram{
		States:     map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, Ctrl: true}},
		Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}},
		Commands:   commands,
	}
	p1 := match.FighterState{Side: match.SideP1, Position: match.Position{X: -100}, Facing: match.FacingRight, Health: 1000}
	p2 := match.FighterState{Side: match.SideP2, Position: match.Position{X: 100}, Facing: match.FacingLeft, Health: 1000}
	progs := [2]FighterProgram{watcher, presser}
	r1, err := progs[0].NewRuntime(p1)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := progs[1].NewRuntime(p2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := match.NewMatchState(1, 0, p1, p2)
	if err != nil {
		t.Fatal(err)
	}
	in := [2]input.TickInput{{}, {Buttons: map[string]bool{"a": true}}}
	res, err := Tick(*state, progs, [2]FighterRuntime{r1, r2}, in, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Fighters[match.SideP1].Context.Vars[0]; got != 1 {
		t.Errorf("P1 read p2,command = atk as %d on the tick P2 pressed a, want 1", got)
	}
}

// A player reads its helper after the tick's step: the next tick sees
// helper(id),AnimTime as the helper's own tick left it, animation stepped
// (Ikemen GO reads the live char). Minori's intro waits for helper(190),
// AnimTime = 0, which lasts one tick.
func TestTick_APlayerReadsItsHelpersAnimationAsTheLastTickStepped(t *testing.T) {
	prog := spawnerProgram(nil, ctrlWith("VarSet", "1", map[string]string{"var(3)": "helper(5),AnimTime"}))
	prog.Animations = []air.Animation{
		{Number: 0, Frames: []air.Frame{{Time: -1}}},
		{Number: 100, Frames: []air.Frame{{Time: 3}}},
	}
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 2)
	// The helper ran its tick 1 at animation time 0, stepped at the tick's end to 1:
	// AnimTime = 1 - 3 = -2 on tick 2 (it would read 0 - 3 before the step).
	if got := all[1].Fighters[match.SideP1].Context.Vars[3]; got != -2 {
		t.Errorf("helper(5),AnimTime read on tick 2 = %d, want -2", got)
	}
}
