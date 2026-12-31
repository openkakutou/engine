package engine

import (
	"reflect"
	"strconv"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// handedIn is what a runtime handed to Tick holds of the match, copied by value: the
// fields the tick changes (state, time, position, variables) and the lists it replaces.
type handedIn struct {
	Fighter     match.FighterState
	Time        int
	Vars        any
	Projectiles int
	Explods     int
	Helpers     []helperWitness
}

type helperWitness struct {
	Fighter match.FighterState
	Time    int
	Vars    any
}

func witnessOf(rt FighterRuntime) handedIn {
	w := handedIn{Fighter: rt.Context.FighterState, Time: rt.Context.Time, Vars: rt.Context.Vars, Projectiles: len(rt.Projectiles), Explods: len(rt.Explods)}
	for _, h := range rt.Helpers {
		w.Helpers = append(w.Helpers, helperWitness{Fighter: h.Context.FighterState, Time: h.Context.Time, Vars: h.Context.Vars})
	}
	return w
}

// The runtimes handed to Tick stay as they were, whether the tick succeeds or fails after a
// fighter has had its turn: a match saved can be played again (decision 062).
func TestTick_TheRuntimesHandedIn_StayAsTheyWereAfterATickThatSucceedsAndAfterOneThatFails(t *testing.T) {
	state, progs, rts := projMatch(t, spawnerProgram(nil), 900)
	res, _ := runProj(t, state, progs, rts, 3)
	rts = res.Fighters
	if len(rts[0].Helpers) == 0 {
		t.Fatal("the player has no helper to hand in")
	}
	// P1 acts first and its turn changes everything the witness holds; P2's turn then fails.
	failing := progs
	failing[1].States = map[int]cns.StateDef{0: standing(0, changeTo("200", "notatrigger"))}
	for name, programs := range map[string][2]FighterProgram{"a tick that succeeds": progs, "a tick that fails": failing} {
		before := [2]handedIn{witnessOf(rts[0]), witnessOf(rts[1])}
		_, err := Tick(res.State, programs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 4, ComboWindow: 60})
		if failed := err != nil; failed != (name == "a tick that fails") {
			t.Fatalf("%s: err = %v", name, err)
		}
		after := [2]handedIn{witnessOf(rts[0]), witnessOf(rts[1])}
		if !reflect.DeepEqual(before, after) {
			t.Errorf("%s changed the runtimes handed in:\n before %+v\n after  %+v", name, before, after)
		}
	}
}

// helpersMakingHelpers: state 0 makes three helpers in state 1000 at once; each of them makes two
// of state 1001 in its own turn, at Time = 1, so the list of helpers grows while they take their
// turns, and moves 2 a tick.
func helpersMakingHelpers() FighterProgram {
	made := func(id int) cns.Controller {
		return ctrlWith("Helper", "Time = 0", map[string]string{"id": strconv.Itoa(id), "stateno": "1000"})
	}
	child := func(id int) cns.Controller {
		return ctrlWith("Helper", "Time = 1", map[string]string{"id": strconv.Itoa(id), "stateno": "1001"})
	}
	states := map[int]cns.StateDef{
		0: standing(0, made(5), made(6), made(7)),
		1000: {Number: 1000, Type: cns.StateTypeStanding, Anim: 100, Controllers: []cns.Controller{
			ctrlWith("VelSet", "1", map[string]string{"x": "2"}),
			ctrlWith("VarAdd", "1", map[string]string{"var(2)": "1"}),
			child(8), child(9),
		}},
		1001: {Number: 1001, Type: cns.StateTypeStanding, Anim: 100, Controllers: []cns.Controller{
			ctrlWith("VarAdd", "1", map[string]string{"var(2)": "1"}),
		}},
	}
	return FighterProgram{States: states, Animations: []air.Animation{
		{Number: 0, Frames: []air.Frame{{Time: -1}}},
		{Number: 100, Frames: []air.Frame{{Time: -1}}},
	}}
}

// A helper that makes helpers in its own turn: the list grows under the ones whose turns are still
// to come, and each of them, those made included, keeps what its own turn did. They fix today's
// behaviour: the test was written before the turn was run in place.
func TestTick_AHelperThatMakesHelpersInItsTurn_EveryHelperKeepsItsOwnTurn(t *testing.T) {
	state, progs, rts := projMatch(t, helpersMakingHelpers(), 900)
	_, all := runProj(t, state, progs, rts, 3)
	type outcome struct{ id, serial, parent, acts, time int }
	var got []outcome
	for _, h := range all[2].Helpers[match.SideP1] {
		got = append(got, outcome{h.Context.HelperID, h.Serial, h.Parent, h.Context.Vars[2], h.Context.Time})
	}
	// The first three act in three ticks. Each makes two in its turn of tick 2, which act in it and
	// in tick 3, and are made by the helper, not by the player (Parent).
	want := []outcome{{5, 1, 0, 3, 3}, {6, 2, 0, 3, 3}, {7, 3, 0, 3, 3}}
	for n, parent := range []int{1, 2, 3} {
		want = append(want, outcome{8, 4 + 2*n, parent, 2, 2}, outcome{9, 5 + 2*n, parent, 2, 2})
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("helpers after three ticks (id, serial, parent, turns, time):\n got  %v\n want %v", got, want)
	}
}

// helperDestroyer: state 0 makes three helpers, the first of state 1000 which attacks, so acts first,
// and destroys itself in its turn of tick 2, the others of state 1001, which act after it and count
// the helpers they see in var(3). No controller destroys another helper: DestroySelf has no redirectid.
func helperDestroyer() FighterProgram {
	made := func(id, state int) cns.Controller {
		return ctrlWith("Helper", "Time = 0", map[string]string{"id": strconv.Itoa(id), "stateno": strconv.Itoa(state)})
	}
	count := ctrlWith("VarAdd", "1", map[string]string{"var(2)": "1"})
	states := map[int]cns.StateDef{
		0: standing(0, made(5, 1000), made(6, 1001), made(7, 1001)),
		1000: {Number: 1000, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeAttack, Anim: 100, Controllers: []cns.Controller{
			count,
			ctrlWith("DestroySelf", "Time = 1", nil),
		}},
		1001: {Number: 1001, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeIdle, Anim: 100, Controllers: []cns.Controller{count,
			ctrlWith("VarSet", "1", map[string]string{"var(3)": "NumHelper"})}},
	}
	return FighterProgram{States: states, Animations: []air.Animation{
		{Number: 0, Frames: []air.Frame{{Time: -1}}},
		{Number: 100, Frames: []air.Frame{{Time: -1}}},
	}}
}

// A helper destroyed between the turns of others: they keep their turns, and the list is closed up
// behind it with every helper as its turn left it. It fixes today's behaviour.
func TestTick_AHelperDestroyedBetweenTheTurnsOfOthers_TheOthersKeepTheirTurnsAndTheListClosesUp(t *testing.T) {
	state, progs, rts := projMatch(t, helperDestroyer(), 900)
	_, all := runProj(t, state, progs, rts, 2)
	type outcome struct{ id, turns, seen int }
	var after1, after2 []outcome
	for _, h := range all[0].Helpers[match.SideP1] {
		after1 = append(after1, outcome{h.Context.HelperID, h.Context.Vars[2], h.Context.Vars[3]})
	}
	for _, h := range all[1].Helpers[match.SideP1] {
		after2 = append(after2, outcome{h.Context.HelperID, h.Context.Vars[2], h.Context.Vars[3]})
	}
	if want := []outcome{{5, 1, 0}, {6, 1, 3}, {7, 1, 3}}; !reflect.DeepEqual(after1, want) {
		t.Errorf("tick 1: helpers (id, turns, helpers seen) = %v, want %v", after1, want)
	}
	if want := []outcome{{6, 2, 2}, {7, 2, 2}}; !reflect.DeepEqual(after2, want) {
		t.Errorf("tick 2: helpers (id, turns, helpers seen) = %v, want %v", after2, want)
	}
}

// A fighter's turn changes the runtime it is given where it stands, not a copy given back: nothing else
// holds the Context its controllers ran on. It fails to build on the code before item 146 step 1, whose
// tickFighter takes the runtime by value.
func TestTickFighter_ChangesTheRuntimeItIsGiven(t *testing.T) {
	states := map[int]cns.StateDef{0: standing(0, ctrlWith("VarSet", "1", map[string]string{"var(1)": "5"}))}
	prog := FighterProgram{States: states}
	rt, err := NewFighterRuntime(match.FighterState{Side: match.SideP1, Health: 1000}, states)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tickFighter(fighterPrograms{prog, prog}, &rt, evaluator.Opponent{}, input.TickInput{}, 1, [2]float64{}, evaluator.Camera{}, 1, 0); err != nil {
		t.Fatal(err)
	}
	if rt.Context.Vars[1] != 5 || rt.Context.Time != 1 || !rt.animStep {
		t.Errorf("after its turn: var(1) = %d, Time = %d, animStep = %v, want 5, 1, true", rt.Context.Vars[1], rt.Context.Time, rt.animStep)
	}
}

// The match state a tick hands out is what the fighters hold of it, the helpers' turns and the hits
// included: the fighters are where the match state is read from, until it is handed out.
func TestTick_TheMatchStateHandedOut_IsTheFightersOwn(t *testing.T) {
	state, progs, rts := projMatch(t, helpersMakingHelpers(), 40)
	_, all := runProj(t, state, progs, rts, 4)
	for n, res := range all {
		for i := range res.Fighters {
			if res.State.Fighters[i] != res.Fighters[i].Context.FighterState {
				t.Errorf("tick %d, fighter %d: the match state holds %+v, the fighter %+v", n+1, i, res.State.Fighters[i], res.Fighters[i].Context.FighterState)
			}
		}
	}
}
