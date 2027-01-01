package engine

import (
	"slices"
	"strconv"
	"testing"

	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// The sequence of a change of state (see the note in state_runs.go): only the outermost run enters the new state at once; a
// run made at once only changes the number, and what it leaves waiting is entered after the state +1, as an outermost run.
const sequenceScript = "[Statedef 0; type: S; physics: S;]\nchangeState{value: 200; continue: 1}\n" +
	"[Statedef 200; type: S;]\nchangeState{value: 300; continue: 1}\nvar(0) := var(0) * 10 + 2;\n" +
	"[Statedef 300; type: S;]\nchangeState{value: 400; continue: 1}\nvar(0) := var(0) * 10 + 3;\n" +
	"[Statedef 400; type: S;]\nvar(0) := var(0) * 10 + 5;\n" +
	"[Statedef +1]\nvar(0) := var(0) * 10 + 4;\n"

// char.go:11986-11996: a change left waiting by a run made at once is entered after the state +1, not before it.
func TestTick_AChangeLeftWaitingIsEnteredAfterTheStateRelativeOne(t *testing.T) {
	prog := zssProgram(t, sequenceScript)
	result, err := tickP1Only(t, prog, newP1Runtime(t, prog))
	if err != nil {
		t.Fatal(err)
	}
	ctx := result.Fighters[match.SideP1].Context
	if ctx.StateNo != 400 {
		t.Fatalf("StateNo = %d, want 400", ctx.StateNo)
	}
	// 2 (state 200), 4 (state +1), then 300 as an outermost run: 400 at once (5), then the rest of 300 (3).
	if got := ctx.Vars[0]; got != 2453 {
		t.Errorf("var(0) = %d, want 2453: state 200, state +1, state 400 run at once by state 300, state 300", got)
	}
	if ctx.Time != 1 {
		t.Errorf("Time = %d, want 1: entered in the tick, counted once at its end", ctx.Time)
	}
}

// A HitDef run before a change with continue is cleared by the entry of the new state, whichever the dialect of the states
// and the keeper of the HitDef of the one entered; hitdefpersist keeps it, armed.
func TestTick_AHitDefBeforeAContinueIsKeptByHitDefPersistOfAScriptState(t *testing.T) {
	states := map[int]cns.StateDef{0: standing(0,
		ctrlWith("HitDef", "Time = 0", map[string]string{"attr": "S, NA", "damage": "5"}),
		continueTo("201", "Time = 0"))}
	for name, c := range map[string]struct {
		script string
		armed  bool
	}{
		"kept":    {"[Statedef 201; type: S; hitdefpersist: 1;]\nvar(0) := 1;\n", true},
		"cleared": {"[Statedef 201; type: S;]\nvar(0) := 1;\n", false},
	} {
		t.Run(name, func(t *testing.T) {
			prog := zssProgram(t, c.script).WithStates(states)
			result, err := tickP1Only(t, prog, newP1Runtime(t, prog))
			if err != nil {
				t.Fatal(err)
			}
			rt := result.Fighters[match.SideP1]
			if armed := rt.HitDef.Type != ""; armed != c.armed || (rt.Context.HitDefAttr != 0) != c.armed {
				t.Errorf("armed %v, HitDefAttr %d, want armed %v", armed, rt.Context.HitDefAttr, c.armed)
			}
		})
	}
}

// char.go:6643-6677: the new counters are made as the change is, so a state left waiting starts with its own, not with
// those of the state that was left.
func TestTick_AChangeLeftWaitingStartsWithItsOwnCounters(t *testing.T) {
	once := recordVar("5", "var(5) + 1", "1")
	once.Parameters["persistent"] = "0"
	onceIn300 := recordVar("6", "var(6) + 1", "1")
	onceIn300.Parameters["persistent"] = "0"
	rt := runContinueStates(t, map[int]cns.StateDef{
		0:   standing(0, once, continueTo("200", "Time = 2")),
		200: standing(200, continueTo("300")),
		300: standing(300, onceIn300),
	}, 4)
	if got := rt.Context.Vars[6]; got != 1 {
		t.Errorf("var(6) = %v, want 1: the persistent = 0 controller of state 300 runs once, whatever the old state had spent", got)
	}
}

// bytecode.go:4576-4603 and char.go:6746-6755: changeStateEx has no test of the hit pause: the new state runs at once in
// one as out of it, its ignorehitpause controllers only.
func TestTick_AChangeWithContinueInAHitPauseRunsTheNewStateAtOnce(t *testing.T) {
	cont := withFlag(ctrl("ChangeState", "value", "300", "continue", "1"), "1")
	states := state0(cont, withFlag(ctrl("VarSet", "v", "3", "value", "var(1) * 10 + 5"), "1"))
	// At the place of the ChangeState a controller is skipped until the pause is over (bytecode.go:4576-4583).
	states[300] = cns.StateDef{Number: 300, Type: cns.StateTypeStanding, Controllers: []cns.Controller{
		withFlag(ctrl("VarSet", "v", "9", "value", "1"), "1"),
		withFlag(ctrl("VarSet", "v", "1", "value", "1"), "1"),
	}}
	ctx := tickFrozenP1(t, states).Fighters[match.SideP1].Context
	if ctx.Vars[3] != 15 {
		t.Errorf("var(3) = %d, want 15: state 300 ran before the controller after the change", ctx.Vars[3])
	}
	if ctx.Vars[9] != 0 {
		t.Errorf("var(9) = %d, want 0: the controller at the place of the change is skipped in the new state (bytecode.go:4576-4583)", ctx.Vars[9])
	}
	if !ctx.StateEntryPending {
		t.Error("the entry of state 300 is not pending, want it to wait for the end of the hit pause (stateChange2)")
	}
}

// A TagIn on oneself with a stateno runs the new state at once, as a ChangeState with continue does, in both dialects
// (tagIn.Run calls changeState, bytecode.go:5274-5432): the controllers after it read what the new state did.
func TestTickTeams_ATagInOnSelfRunsTheNewStateAtOnce(t *testing.T) {
	cnsProg := hurtProgramWith(
		ctrlWith("TagIn", "Time = 0", map[string]string{"stateno": "7000"}),
		recordVar("3", "var(5) * 10 + 1", "Time = 0"))
	cnsProg.States[7000] = cns.StateDef{Number: 7000, Type: cns.StateTypeAir, Controllers: []cns.Controller{recordVar("5", "1")}}
	for name, prog := range map[string]FighterProgram{"cns": cnsProg} {
		t.Run(name, func(t *testing.T) {
			m := tagMatch(t, 0, prog)
			tickTeams(t, m, 1, noInput)
			if got := m.Runtimes[0].Context.Vars[3]; got != 11 {
				t.Errorf("var(3) = %d, want 11: state 7000 ran before the controller after the TagIn", got)
			}
		})
	}
}

// timesAfterEachTick runs n ticks of P1 with prog from rt, P2 idle far away, and returns the Time of P1 after each.
func timesAfterEachTick(t *testing.T, prog FighterProgram, p1 match.FighterState, gravity float64, n int) []int {
	t.Helper()
	p1.Side, p1.Health = match.SideP1, 1000
	p2 := match.FighterState{Side: match.SideP2, Position: match.Position{X: 900}, Health: 1000}
	r1, err := prog.NewRuntime(p1)
	if err != nil {
		t.Fatal(err)
	}
	yaccel(t, &r1, gravity)
	r2, err := newRuntimeFromStates(p2, idleStates())
	if err != nil {
		t.Fatal(err)
	}
	state, err := match.NewMatchState(1, 1000, p1, p2)
	if err != nil {
		t.Fatal(err)
	}
	progs := [2]FighterProgram{match.SideP1: prog, match.SideP2: {States: idleStates()}}
	rts := [2]FighterRuntime{r1, r2}
	cur := *state
	var times []int
	for tick := 1; tick <= n; tick++ {
		res, err := Tick(cur, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		cur, rts = res.State, res.Fighters
		times = append(times, rts[match.SideP1].Context.Time)
	}
	return times
}

// char.go:6570, 6704-6725: stateChange1 sets the time to 0 and nothing sets it again: a change left waiting at the end of the
// tick is entered at the next one with the time the tick's end gave it, 1.
func TestTick_AChangeLeftWaitingAtTheEndOfTheTickKeepsItsTime(t *testing.T) {
	landing := landingStates()
	landing[52] = cns.StateDef{Number: 52, Type: cns.StateTypeStanding, Physics: cns.PhysicsStanding, Anim: 47, Controllers: []cns.Controller{
		continueTo("300", "Time = 0"),
	}}
	landing[300] = cns.StateDef{Number: 300, Type: cns.StateTypeStanding, Physics: cns.PhysicsStanding}
	chain := map[int]cns.StateDef{0: standing(0, continueTo("200"))}
	for _, n := range []int{200, 300, 400} {
		chain[n] = standing(n, continueTo(strconv.Itoa(n+100)))
	}
	chain[500] = standing(500)
	for name, c := range map[string]struct {
		states  map[int]cns.StateDef
		p1      match.FighterState
		gravity float64
	}{
		"landing": {landing, match.FighterState{Position: match.Position{X: 5, Y: 1}, Velocity: match.Velocity{X: 2, Y: -2}}, 0.5},
		"a chain": {chain, match.FighterState{}, 0},
	} {
		t.Run(name, func(t *testing.T) {
			times := timesAfterEachTick(t, FighterProgram{States: c.states}, c.p1, c.gravity, 3)
			if !slices.Equal(times, []int{1, 2, 3}) {
				t.Errorf("Time after each tick = %v, want [1 2 3]", times)
			}
		})
	}
}

// tagIn.Run reads stateno and changes state at once (bytecode.go:5289-5290), then ctrl (5312-5316): the control it writes wins
// over the one the header of the new state gives, as the ChangeState a controller makes with continue would be run first.
func TestTickTeams_ATagInOnSelfGivesItsCtrlAfterTheHeaderOfTheNewState(t *testing.T) {
	for _, c := range []struct {
		name          string
		written, want string
	}{{"control taken", "0", "0"}, {"control given", "1", "1"}} {
		header := "1"
		if c.written == "1" {
			header = "0"
		}
		cnsProg := hurtProgramWith(ctrlWith("TagIn", "Time = 0", map[string]string{"stateno": "7000", "ctrl": c.written}))
		cnsProg.States[7000] = cns.StateDef{Number: 7000, Type: cns.StateTypeStanding, Ctrl: header == "1", Written: map[string]string{"ctrl": header}}
		zssProg := zssProgram(t, "[Statedef 0; type: S; ctrl: 1;]\nif time = 0 {\n  tagIn{stateno: 7000; ctrl: "+c.written+"}\n}\n[Statedef 7000; type: S; ctrl: "+header+";]\n")
		zssProg.Animations = cnsProg.Animations
		for dialect, prog := range map[string]FighterProgram{"cns": cnsProg, "zss": zssProg} {
			t.Run(c.name+" "+dialect, func(t *testing.T) {
				m := tagMatch(t, 0, prog)
				tickTeams(t, m, 1, noInput)
				if got := m.Runtimes[0].Context.Ctrl; got != (c.want == "1") {
					t.Errorf("ctrl = %v, want %s: the ctrl written, not the header's %s", got, c.want, header)
				}
			})
		}
	}
}

// char.go:6661-6670, bytecode.go:4576-4583: in a hit pause a MUGEN character's change of state keeps the place of its controller
// as the change is made, before the new state runs, and the last change wins: the controller at that place is skipped in
// every state until the pause is over.
func TestTick_TheLastChangeInAHitPauseKeepsItsPlaceBeforeTheNewStateRuns(t *testing.T) {
	flagged := func(typ string, kv ...string) cns.Controller { return withFlag(ctrl(typ, kv...), "1") }
	set := func(slot string) cns.Controller { return flagged("VarSet", "v", slot, "value", "1") }
	states := state0(
		flagged("ChangeState", "value", "200", "continue", "1"), // place 1
		set("4"), // place 2: skipped, the last change was at place 2 of state 200
		set("5"), // place 3
	)
	states[200] = cns.StateDef{Number: 200, Type: cns.StateTypeStanding, Controllers: []cns.Controller{
		set("6"), // place 1: skipped, the change of state 0 was there
		flagged("ChangeState", "value", "300", "continue", "1"), // place 2
	}}
	states[300] = cns.StateDef{Number: 300, Type: cns.StateTypeStanding, Controllers: []cns.Controller{
		set("7"), // place 1
		set("8"), // place 2: skipped
	}}
	v := tickFrozenP1(t, states).Fighters[match.SideP1].Context.Vars
	if got := [5]int{int(v[4]), int(v[5]), int(v[6]), int(v[7]), int(v[8])}; got != [5]int{0, 1, 0, 1, 0} {
		t.Errorf("var(4..8) = %v, want [0 1 0 1 0]", got)
	}
}

// An error ends the outermost run like any other end: nothing of it is left for the next match, whose TagIn in a negative state
// (which runs no state at once) still waits for the entry of the state.
func TestTickTeams_AFailedRunLeavesNothingToTheNextMatchesTagIn(t *testing.T) {
	failing := map[string]FighterProgram{
		"cns": NewFighterProgram(state0(ctrl("ChangeState", "value", "NoSuchTrigger")), nil, cmd.CommandFile{}),
		"zss": zssProgram(t, "[Statedef 0; type: S;]\nchangeState{value: NoSuchTrigger}\n"),
	}
	tagIn := ctrlWith("TagIn", "Time = 0", map[string]string{"stateno": "7000", "ctrl": "0"})
	negatives := map[string]FighterProgram{}
	cnsTag := hurtProgramWith()
	cnsTag.States[-1] = cns.StateDef{Number: -1, Controllers: []cns.Controller{tagIn}}
	cnsTag.States[7000] = cns.StateDef{Number: 7000, Type: cns.StateTypeStanding, Ctrl: true, Written: map[string]string{"ctrl": "1"}, Controllers: []cns.Controller{recordVar("0", "var(0) + 1")}}
	negatives["cns"] = cnsTag
	zssTag := zssProgram(t, "[Statedef -1]\nif time = 0 {\n  tagIn{stateno: 7000; ctrl: 0}\n}\n[Statedef 0; type: S; ctrl: 1;]\n[Statedef 7000; type: S; ctrl: 1;]\nvar(0) := var(0) + 1;\n")
	zssTag.Animations = cnsTag.Animations
	negatives["zss"] = zssTag
	for dialect := range failing {
		t.Run(dialect, func(t *testing.T) {
			prog := failing[dialect]
			if _, err := tickP1Only(t, prog, newP1Runtime(t, prog)); err == nil {
				t.Fatal("the tick did not fail, want an error from the unknown trigger")
			}
			m := tagMatch(t, 0, negatives[dialect])
			tickTeams(t, m, 1, noInput)
			ctx := m.Runtimes[0].Context
			if ctx.Vars[0] != 1 || !ctx.Ctrl {
				t.Errorf("var(0), ctrl = %d, %v, want 1, true: state 7000 is entered once, after the negative state, and its header gives the control", ctx.Vars[0], ctx.Ctrl)
			}
		})
	}
}

// tagIn.Run changes the state of the partner it brings in, then gives its control (bytecode.go:5340-5356): when that partner is
// the runner itself, its state runs at once and partnerctrl wins over the header of the new state.
func TestTickTeams_ATagInWhoseNewPartnerIsTheRunnerGivesPartnerCtrlAfterTheHeader(t *testing.T) {
	prog := hurtProgramWith(ctrlWith("TagIn", "Time = 0", map[string]string{"redirectid": "partner, ID", "partner": "0", "partnerstateno": "7000", "partnerctrl": "0"}))
	prog.States[7000] = cns.StateDef{Number: 7000, Type: cns.StateTypeStanding, Ctrl: true, Written: map[string]string{"ctrl": "1"}}
	m := tagMatch(t, 0, prog)
	tickTeams(t, m, 1, noInput)
	if ctx := m.Runtimes[0].Context; ctx.StateNo != 7000 || ctx.Ctrl {
		t.Errorf("state %d, ctrl %v, want 7000, false: partnerctrl is given after the state ran", ctx.StateNo, ctx.Ctrl)
	}
}
