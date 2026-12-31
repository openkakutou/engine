package engine

import (
	"reflect"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// checkHelperLinks reports each link of the helpers of rt that does not point into its current list: the list, the
// root, and the parent, which is the helper with the serial that made it, nothing once it is gone.
func checkHelperLinks(t *testing.T, rt *FighterRuntime) {
	t.Helper()
	if len(rt.Context.Helpers) != len(rt.Helpers) {
		t.Fatalf("the player lists %d helpers, it holds %d", len(rt.Context.Helpers), len(rt.Helpers))
	}
	for i := range rt.Helpers {
		h := &rt.Helpers[i]
		if rt.Context.Helpers[i] != &h.Context {
			t.Errorf("player: helper %d of the list is not the one in the runtime", i)
		}
		if len(h.Context.Helpers) != len(rt.Helpers) || h.Context.Helpers[i] != &h.Context {
			t.Errorf("helper %d: its list of helpers is not the player's", i)
		}
		if h.Context.Root != &rt.Context {
			t.Errorf("helper %d: its root is not the player", i)
		}
		var parent *evaluator.Context
		if h.Parent == 0 {
			parent = &rt.Context
		} else if found := findHelper(rt.Helpers, h.Parent); found != nil {
			parent = &found.Context
		}
		if h.Context.Parent != parent {
			t.Errorf("helper %d (serial %d): its parent is %p, want %p", i, h.Serial, h.Context.Parent, parent)
		}
	}
}

// madeHelpers is a player with helpers of serials 1 to n, each the child of the one before, linked.
func madeHelpers(n int) *FighterRuntime {
	rt := &FighterRuntime{}
	for serial := 1; serial <= n; serial++ {
		rt.Helpers = append(rt.Helpers, Helper{Serial: serial, Parent: serial - 1})
	}
	linkHelpers(rt, nil)
	return rt
}

// The helpers that ran DestroySelf leave the list and the ones left are linked again by the call that took them off:
// they moved down the list, and the child of the one gone has no parent.
func TestDropDestroyedHelpers_LinksTheOnesLeftToTheNewList(t *testing.T) {
	rt := madeHelpers(3)
	rt.Helpers[0].Context.Destroyed = true
	dropDestroyedHelpers(rt, 0, nil, nil)
	if len(rt.Helpers) != 2 {
		t.Fatalf("%d helpers left, want 2", len(rt.Helpers))
	}
	checkHelperLinks(t, rt)
	if rt.Helpers[0].Context.Parent != nil {
		t.Error("the child of the helper that is gone has a parent")
	}
	if rt.Helpers[1].Context.Parent != &rt.Helpers[0].Context {
		t.Error("the grandchild does not have the child as its parent")
	}
}

// Nothing is linked again when no helper left.
func TestDropDestroyedHelpers_LeavesTheLinksWhenNoneLeft(t *testing.T) {
	rt := madeHelpers(2)
	before := rt.Context.Helpers
	dropDestroyedHelpers(rt, 0, nil, nil)
	if len(before) != 2 || &rt.Context.Helpers[0] != &before[0] {
		t.Error("the list of helpers was made again though none left")
	}
	checkHelperLinks(t, rt)
}

// A turn that makes more helpers than the list has room for moves the older ones: they are linked again with the new.
func TestTakeBatch_LinksTheOlderHelpersAfterTheListGrew(t *testing.T) {
	rt := madeHelpers(2)
	rt.Helpers = rt.Helpers[:2:2]
	batch := helperBatch{nextHelper: 3}
	for serial := 3; serial <= 8; serial++ {
		batch.helpers = append(batch.helpers, Helper{Serial: serial, Parent: 1})
	}
	batch.takeBatch(rt)
	if len(rt.Helpers) != 8 {
		t.Fatalf("%d helpers, want 8", len(rt.Helpers))
	}
	checkHelperLinks(t, rt)
}

// What a tick hands back is linked again by Link, for a host that reads one fighter through another between two ticks.
func TestTickResult_Link_LetsAHostReadThroughTheRedirections(t *testing.T) {
	state, progs, rts := projMatch(t, spawnerProgram(nil), 300)
	rts[match.SideP1].Context.Vars[8] = 9
	res, _ := runProj(t, state, progs, rts, 1)
	reader := res.Fighters[match.SideP1].Context
	if _, err := evaluator.Evaluate("P2, Life", reader); err != nil {
		t.Fatal(err)
	}
	if v, _ := evaluator.Evaluate("P2, Life", reader); v.Int() != 0 {
		t.Fatalf("P2, Life reads %d on a match that holds no link, want undefined (0): the test shows nothing", v.Int())
	}
	res.Link()
	reader = res.Fighters[match.SideP1].Context
	for expr, want := range map[string]int{"P2, Life": 1000, "P2, StateNo": 0, "helper(5), Root, Var(8)": 9, "helper(5), Root, Life": 1000} {
		v, err := evaluator.Evaluate(expr, reader)
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		if v.Int() != want {
			t.Errorf("%s = %d, want %d", expr, v.Int(), want)
		}
	}
}

// Link of a team match links its helpers and its players too.
func TestTeamMatch_Link_LetsAHostReadHelpersParentsAndPlayers(t *testing.T) {
	m := lifeless(t, "")
	m.Programs[0] = spawnerProgram(nil)
	m.Runtimes[0].Context.Vars[8] = 9
	m.State.Fighters[1].Health, m.State.Fighters[3].Health = 700, 800
	tickTeams(t, m, 1, noInput)
	m.Link()
	reader := m.Runtimes[0].Context
	for expr, want := range map[string]int{"helper(5), Parent, Var(8)": 9, "helper(5), Root, Var(8)": 9, "P2, Life": 700, "Player(4), Life": 800} {
		v, err := evaluator.Evaluate(expr, reader)
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		if v.Int() != want {
			t.Errorf("%s = %d, want %d", expr, v.Int(), want)
		}
	}
}

// A match kept from a tick plays the same whenever it is ticked again from a copy of it, and what it holds is not touched
// by the ticks of other matches in between: the helpers that were made and the ones that were destroyed leave nothing in
// what the next tick works on.
func TestTick_AKeptMatchTickedTwiceFromCopiesGivesTheSameMatch(t *testing.T) {
	state, progs, rts := projMatch(t, spawnerProgram(nil), 300)
	other, otherProgs, otherRuntimes := projMatch(t, spawnerProgram(map[string]string{"id": "9"}), 500)
	cfg := TickConfig{Bounds: testBounds(), ComboWindow: 60}
	kept := TickResult{State: *state, Fighters: rts}
	for tick := 1; tick <= 6; tick++ {
		cfg.Tick = tick
		first, err := Tick(kept.State, progs, kept.Fighters, [2]input.TickInput{}, cfg)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Tick(*other, otherProgs, otherRuntimes, [2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
		again, err := Tick(kept.State, progs, kept.Fighters, [2]input.TickInput{}, cfg)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(first, again) {
			t.Fatalf("tick %d: the same match ticked twice from the same copy gives two results", tick)
		}
		kept = first
	}
}
