package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// A player holds the command list of every player and steps all of them with its own keys, with one input buffer
// for all its lists (v1.0.0: compiler.go:8209-8214, char.go:13276-13312, the lists copied between the players in
// script.go:3115-3118). A MUGEN reader reads the list of the owner of the states the fighter runs, `recovery`
// and an Ikemen GO reader the fighter's own (OC_command, bytecode.go:2194-2212).

// commandsOf is a command file with the defaults of the files of these tests.
func commandsOf(commands ...cmd.Command) cmd.CommandFile {
	return cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1}, Commands: commands}
}

// pressing is the keys of a tick with the buttons held.
func pressing(buttons ...string) input.TickInput {
	keys := map[string]bool{}
	for _, b := range buttons {
		keys[b] = true
	}
	return input.TickInput{Buttons: keys}
}

// heldState is the state 900 of the owner: it keeps what the Command trigger reads for `mash` in var(1) and for
// `recovery` in var(2).
func heldState() cns.StateDef {
	return cns.StateDef{Number: 900, Type: cns.StateTypeStanding, Controllers: []cns.Controller{
		ctrlWith("VarSet", "1", map[string]string{"var(1)": `command = "mash"`}),
		ctrlWith("VarSet", "1", map[string]string{"var(2)": `command = "recovery"`}),
		ctrlWith("VarSet", "1", map[string]string{"var(3)": `selfcommand = "recovery"`}),
	}}
}

// heldMatch is P1, the owner, and P2 running state 900 of P1 (a custom state, as a throw leaves it), from the
// first tick. Each has the commands it is given.
func heldMatch(t *testing.T, owner, held cmd.CommandFile) (*match.MatchState, [2]FighterProgram, [2]FighterRuntime) {
	t.Helper()
	ownerProg := FighterProgram{States: map[int]cns.StateDef{
		0:   {Number: 0, Type: cns.StateTypeStanding, Ctrl: true},
		900: heldState(),
	}, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}}, Commands: owner}
	heldProg := hurtProgram()
	heldProg.Commands = held
	state, progs, rts := projMatch(t, ownerProg, 900)
	progs[match.SideP2] = heldProg
	p2 := match.FighterState{Side: match.SideP2, Position: match.Position{X: 900}, Facing: match.FacingLeft, Health: 1000}
	r2, err := heldProg.NewRuntime(p2)
	if err != nil {
		t.Fatal(err)
	}
	r2.Context.InOpponentStates, r2.Context.StateNo = true, 900
	state.Fighters[match.SideP2].StateNo = 900
	rts[match.SideP2] = r2
	return state, progs, rts
}

// heldTick runs one tick of a match with P1 pressing nothing and P2 the buttons, from the fighters given.
func heldTick(t *testing.T, state match.MatchState, progs [2]FighterProgram, rts [2]FighterRuntime, tick int, buttons ...string) TickResult {
	t.Helper()
	return heldTickOf(t, state, progs, rts, TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60}, buttons...)
}

// heldTickOf is heldTick with the configuration of the tick.
func heldTickOf(t *testing.T, state match.MatchState, progs [2]FighterProgram, rts [2]FighterRuntime, cfg TickConfig, buttons ...string) TickResult {
	t.Helper()
	in := [2]input.TickInput{{}, pressing(buttons...)}
	res, err := Tick(state, progs, rts, in, cfg)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// readsOfHeld are the var(1) and var(2) P2 kept on the tick.
func readsOfHeld(res TickResult) [2]int {
	vars := res.Fighters[match.SideP2].Context.Vars
	return [2]int{int(vars[1]), int(vars[2])}
}

// A command only the owner of the states defines is read when the keys of the held player press it.
func TestTick_APlayerInTheStatesOfAnotherReadsACommandOnlyThatCharacterDefines(t *testing.T) {
	owner := commandsOf(cmd.Command{Name: "mash", Input: "a"})
	held := commandsOf(cmd.Command{Name: "other", Input: "b"})
	state, progs, rts := heldMatch(t, owner, held)
	res := heldTick(t, *state, progs, rts, 1, "a")
	if got := readsOfHeld(res); got != [2]int{1, 0} {
		t.Errorf("P2 in P1's state 900, pressing a, reads [mash recovery] = %v, want [1 0]: P1 defines mash as a", got)
	}
}

// A name both define asks for the keys of the owner of the states, `recovery` for the player's own.
func TestTick_APlayerInTheStatesOfAnotherReadsTheOwnersKeysForANameBothDefineAndItsOwnForRecovery(t *testing.T) {
	owner := commandsOf(cmd.Command{Name: "mash", Input: "a"}, cmd.Command{Name: "recovery", Input: "b"})
	held := commandsOf(cmd.Command{Name: "mash", Input: "b"}, cmd.Command{Name: "recovery", Input: "a"})
	for _, tc := range []struct {
		pressed string
		want    [2]int
	}{
		{"a", [2]int{1, 1}},
		{"b", [2]int{0, 0}},
	} {
		state, progs, rts := heldMatch(t, owner, held)
		res := heldTick(t, *state, progs, rts, 1, tc.pressed)
		if got := readsOfHeld(res); got != tc.want {
			t.Errorf("P2 pressing %s reads [mash recovery] = %v, want %v: mash is a for P1 and b for P2, recovery b for P1 and a for P2", tc.pressed, got, tc.want)
		}
	}
}

// SelfCommand reads the list of the owner of the code, by name, `recovery` too (OC_ex_selfcommand, bytecode.go:3564-3572):
// P2 in the states of P1 reads the recovery of P1 (b) and not its own (a).
func TestTick_SelfCommandInTheStatesOfAnotherReadsTheOwnersListEvenForRecovery(t *testing.T) {
	owner := commandsOf(cmd.Command{Name: "recovery", Input: "b"})
	held := commandsOf(cmd.Command{Name: "recovery", Input: "a"})
	for _, tc := range []struct {
		pressed string
		want    int
	}{
		{"b", 1},
		{"a", 0},
	} {
		state, progs, rts := heldMatch(t, owner, held)
		res := heldTick(t, *state, progs, rts, 1, tc.pressed)
		if got := int(res.Fighters[match.SideP2].Context.Vars[3]); got != tc.want {
			t.Errorf("P2 pressing %s reads selfcommand = recovery as %d, want %d: recovery is b for P1 and a for P2", tc.pressed, got, tc.want)
		}
	}
}

// A sequence begun before the throw goes on in the list of the owner, which v1.0.0 steps all the time.
func TestTick_ACommandBegunBeforeTheThrowIsRecognizedInTheOwnersList(t *testing.T) {
	owner := commandsOf(cmd.Command{Name: "mash", Input: "a, b"})
	held := commandsOf(cmd.Command{Name: "other", Input: "c"})
	state, progs, rts := heldMatch(t, owner, held)
	// The first tick, P2 is in its own state 0 and presses a.
	rts[match.SideP2].Context.InOpponentStates, rts[match.SideP2].Context.StateNo = false, 0
	state.Fighters[match.SideP2].StateNo = 0
	first := heldTick(t, *state, progs, rts, 1, "a")
	// Thrown between the ticks, it presses b.
	thrown := first.Fighters
	thrown[match.SideP2].Context.InOpponentStates, thrown[match.SideP2].Context.StateNo = true, 900
	next := first.State
	next.Fighters[match.SideP2].StateNo = 900
	res := heldTick(t, next, progs, thrown, 2, "b")
	if got := readsOfHeld(res); got[0] != 1 {
		t.Errorf("P2 thrown after pressing a and pressing b reads mash = %d, want 1: a, b is recognized from the tick it began", got[0])
	}
}

// A player whose keys do nothing forgets what it began in every list (BufReset of each, char.go:13280-13285).
func TestTick_APlayerWhoseKeysDoNothingForgetsTheSequenceBegunInTheOwnersList(t *testing.T) {
	owner := commandsOf(cmd.Command{Name: "mash", Input: "a, b"})
	held := commandsOf(cmd.Command{Name: "other", Input: "c"})
	state, progs, rts := heldMatch(t, owner, held)
	first := heldTick(t, *state, progs, rts, 1, "a")
	waiting := TickConfig{Bounds: testBounds(), Tick: 2, ComboWindow: 60, Round: &RoundProgress{State: 2, InputWait: true}}
	second := heldTickOf(t, first.State, progs, first.Fighters, waiting)
	res := heldTick(t, second.State, progs, second.Fighters, 3, "b")
	if got := readsOfHeld(res); got[0] != 0 {
		t.Errorf("P2 reads mash = %d after a, a tick of waiting and b, want 0: the wait emptied the lists", got[0])
	}
}

// A redirection reads the name at the place it has in the list of the owner of the reader's states, in the list
// of the owner of the fighter's states (OC_command, bytecode.go:2205-2211): P1 reads `p2,command = "mash"` as
// the second command of P2's list, `other`.
func TestTick_AMugenReaderThroughARedirectionReadsTheNameAtItsPlaceInItsOwnersList(t *testing.T) {
	owner := commandsOf(cmd.Command{Name: "first", Input: "x"}, cmd.Command{Name: "mash", Input: "y"})
	held := commandsOf(cmd.Command{Name: "mash", Input: "a"}, cmd.Command{Name: "other", Input: "b"})
	for _, tc := range []struct {
		pressed string
		want    int
	}{
		{"a", 0},
		{"b", 1},
	} {
		state, progs, rts := heldMatch(t, owner, held)
		rts[match.SideP2].Context.InOpponentStates, rts[match.SideP2].Context.StateNo = false, 0
		state.Fighters[match.SideP2].StateNo = 0
		reader := progs[match.SideP1]
		reader.States[0] = cns.StateDef{Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{
			ctrlWith("VarSet", "1", map[string]string{"var(3)": `p2,command = "mash"`}),
		}}
		progs[match.SideP1] = reader
		res := heldTick(t, *state, progs, rts, 1, tc.pressed)
		if got := int(res.Fighters[match.SideP1].Context.Vars[3]); got != tc.want {
			t.Errorf("P1 reads p2,command = mash as %d with P2 pressing %s, want %d: place 1 of P1's list is place 1 of P2's, other (b)", got, tc.pressed, tc.want)
		}
	}
}

// The name is looked up in the list of the reader: one it does not have reads false, whatever the fighter read
// presses (bytecode.go:2205-2211).
func TestTick_AMugenReaderThroughARedirectionReadsFalseForANameItsOwnListLacks(t *testing.T) {
	owner := commandsOf(cmd.Command{Name: "first", Input: "x"})
	held := commandsOf(cmd.Command{Name: "mash", Input: "a"})
	state, progs, rts := heldMatch(t, owner, held)
	rts[match.SideP2].Context.InOpponentStates, rts[match.SideP2].Context.StateNo = false, 0
	state.Fighters[match.SideP2].StateNo = 0
	reader := progs[match.SideP1]
	reader.States[0] = cns.StateDef{Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{
		ctrlWith("VarSet", "1", map[string]string{"var(3)": `p2,command = "mash"`}),
	}}
	progs[match.SideP1] = reader
	res := heldTick(t, *state, progs, rts, 1, "a")
	if got := int(res.Fighters[match.SideP1].Context.Vars[3]); got != 0 {
		t.Errorf("P1 reads p2,command = mash as %d, want 0: mash is not in P1's list", got)
	}
}

// A keyctrl helper holds a copy of every list too (char.go:12524-12531): sent into the states of a MUGEN character, it
// reads that character's commands with the keys of its player.
func TestTick_AKeyctrlHelperInTheStatesOfAnotherReadsACommandOnlyThatCharacterDefines(t *testing.T) {
	owner := commandsOf(cmd.Command{Name: "mash", Input: "a"})
	spawner := spawnerProgram(map[string]string{"keyctrl": "1"})
	spawner.Commands = commandsOf(cmd.Command{Name: "other", Input: "b"})
	state, progs, rts := heldMatch(t, owner, spawner.Commands)
	progs[match.SideP2] = spawner
	rts[match.SideP2].Context.InOpponentStates, rts[match.SideP2].Context.StateNo = false, 0
	state.Fighters[match.SideP2].StateNo = 0
	first := heldTick(t, *state, progs, rts, 1)
	if len(first.Fighters[match.SideP2].Helpers) != 1 {
		t.Fatalf("P2 has %d helpers after its first tick, want 1", len(first.Fighters[match.SideP2].Helpers))
	}
	sent := first.Fighters
	helper := &sent[match.SideP2].Helpers[0]
	helper.Context.InOpponentStates, helper.Context.StateNo, helper.Context.StateOwner = true, 900, int(match.SideP1)
	res := heldTick(t, first.State, progs, sent, 2, "a")
	if got := res.Fighters[match.SideP2].Helpers[0].Context.Vars[1]; got != 1 {
		t.Errorf("the helper in P1's state 900 reads mash = %d with its player pressing a, want 1", got)
	}
}

// helperReadsMatch is P1, whose list is [first, mash], with a helper without keyctrl in its state 1000 that keeps in
// var(3) what the expression reads, against P2 with [mash, other] in its own states.
func helperReadsMatch(t *testing.T, expression string) (*match.MatchState, [2]FighterProgram, [2]FighterRuntime) {
	t.Helper()
	owner := commandsOf(cmd.Command{Name: "first", Input: "x"}, cmd.Command{Name: "mash", Input: "y"})
	held := commandsOf(cmd.Command{Name: "mash", Input: "a"}, cmd.Command{Name: "other", Input: "b"})
	state, progs, rts := heldMatch(t, owner, held)
	rts[match.SideP2].Context.InOpponentStates, rts[match.SideP2].Context.StateNo = false, 0
	state.Fighters[match.SideP2].StateNo = 0
	spawner := spawnerProgram(nil)
	spawner.Commands = owner
	spawner.States[1000] = cns.StateDef{Number: 1000, Type: cns.StateTypeStanding, Anim: 100, Controllers: []cns.Controller{
		ctrlWith("VarSet", "1", map[string]string{"var(3)": expression}),
	}}
	progs[match.SideP1] = spawner
	return state, progs, rts
}

// The names are looked up in the list of the state owner's character whatever the reader is: a helper without keyctrl
// has one too, from the tick it is made (v1.0.0 looks the name up in the target's copy, bytecode.go:2205-2211).
func TestTick_AHelperWithoutKeyctrlReadsTheNameAtItsPlaceInItsPlayersList(t *testing.T) {
	state, progs, rts := helperReadsMatch(t, `p2,command = "mash"`)
	first := heldTick(t, *state, progs, rts, 1, "b")
	if got := int(first.Fighters[match.SideP1].Helpers[0].Context.Vars[3]); got != 1 {
		t.Errorf("a helper made on the tick reads p2,command = mash as %d with P2 pressing b, want 1: place 1 of its list is other", got)
	}
	released := heldTick(t, first.State, progs, first.Fighters, 2)
	second := heldTick(t, released.State, progs, released.Fighters, 3, "b")
	if got := int(second.Fighters[match.SideP1].Helpers[0].Context.Vars[3]); got != 1 {
		t.Errorf("a helper of an earlier tick reads p2,command = mash as %d with P2 pressing b again, want 1", got)
	}
}

// A target without keyctrl reads every command as false (Char.command, char.go:5343-5344): the reader's own keys do not count.
func TestTick_ACommandReadOnAHelperWithoutKeyctrlIsFalse(t *testing.T) {
	state, progs, rts := helperReadsMatch(t, `helper(5),command = "mash"`)
	first := heldTick(t, *state, progs, rts, 1)
	// P1 itself presses y, its own mash.
	second, err := Tick(first.State, progs, first.Fighters, [2]input.TickInput{pressing("y"), {}}, TickConfig{Bounds: testBounds(), Tick: 2, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	if got := int(second.Fighters[match.SideP1].Helpers[0].Context.Vars[3]); got != 0 {
		t.Errorf("helper(5),command = mash on a helper without keyctrl reads %d, want 0", got)
	}
}

// A cond is read whole on the redirected fighter (OC_run, bytecode.go:2029-2031): its name is looked up and read in the
// list of the owner of that fighter's states, where the same command outside cond is looked up in the reader's.
func TestTick_ACondThroughARedirectionReadsTheNameInTheListOfTheFighterRead(t *testing.T) {
	owner := commandsOf(cmd.Command{Name: "first", Input: "x"}, cmd.Command{Name: "mash", Input: "y"})
	held := commandsOf(cmd.Command{Name: "mash", Input: "a"}, cmd.Command{Name: "other", Input: "b"})
	for _, tc := range []struct {
		pressed     string
		plain, cond int
	}{
		{"a", 0, 1},
		{"b", 1, 0},
	} {
		state, progs, rts := heldMatch(t, owner, held)
		rts[match.SideP2].Context.InOpponentStates, rts[match.SideP2].Context.StateNo = false, 0
		state.Fighters[match.SideP2].StateNo = 0
		reader := progs[match.SideP1]
		reader.States[0] = cns.StateDef{Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{
			ctrlWith("VarSet", "1", map[string]string{"var(3)": `p2,command = "mash"`}),
			ctrlWith("VarSet", "1", map[string]string{"var(4)": `p2,cond(command = "mash", 1, 0)`}),
		}}
		progs[match.SideP1] = reader
		res := heldTick(t, *state, progs, rts, 1, tc.pressed)
		vars := res.Fighters[match.SideP1].Context.Vars
		if int(vars[3]) != tc.plain || int(vars[4]) != tc.cond {
			t.Errorf("P2 pressing %s: P1 reads [p2,command p2,cond(command)] = [%d %d], want [%d %d]", tc.pressed, vars[3], vars[4], tc.plain, tc.cond)
		}
	}
}
