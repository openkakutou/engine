package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// fourPushers is a match of two sides of two, all apart, maker the first.
func fourPushers(t *testing.T, maker FighterProgram) *TeamMatch {
	t.Helper()
	return newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {maker, at(-300, match.FacingRight)},
		1: {pushProgram(), at(300, match.FacingLeft)},
		2: {pushProgram(), at(-900, match.FacingRight)},
		3: {pushProgram(), at(900, match.FacingLeft)},
	})
}

// An explod without ownpal keeps the colours of the helper that made it as they were last shown once
// that helper is gone (v1.0.0, char.go:9255-9271, 12192-12200; match kage-shadows, ticks 600 to 618).
func TestTick_AnExplodKeepsTheColoursOfItsDestroyedMaker(t *testing.T) {
	for _, c := range []struct {
		name, ownpal, removetime string
		want                     int
		kept                     int
	}{
		{"own colours", "1", "6", 7, 1},
		{"colours of the player", "0", "6", 0, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			maker := pushProgram(ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "50", "ownpal": c.ownpal}))
			maker.States[50] = cns.StateDef{Number: 50, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeIdle, Controllers: []cns.Controller{
				ctrlWith("PalFX", "Time = 0", map[string]string{"time": "30", "add": "7, 7, 7"}),
				ctrlWith("Explod", "Time = 3", map[string]string{"id": "9", "anim": "0", "removetime": c.removetime}),
				ctrlWith("DestroySelf", "Time = 3", nil),
			}}
			m := fourPushers(t, maker)
			rt := &m.Runtimes[0]
			for tick := 1; len(rt.Explods) == 0; tick++ {
				if tick > 10 {
					t.Fatal("no explod")
				}
				tickTeams(t, m, tick, noInput)
			}
			holder := rt.Explods[0].PalFXOwner
			first, _ := rt.HeldColours(holder)
			tickTeams(t, m, 11, noInput)
			later, _ := rt.HeldColours(holder)
			if len(rt.Helpers) != 0 || first.Add[0] != c.want || later != first || len(rt.leftColours) != c.kept {
				t.Errorf("%d helpers, add %d then %d at the ages %d and %d, %d colours kept, want add %d", len(rt.Helpers), first.Add[0], later.Add[0], first.Age, later.Age, len(rt.leftColours), c.want)
			}
			if c.want != 0 && first.Age != 2 {
				t.Errorf("age %d, want the 2 of the tick before it was destroyed", first.Age)
			}
			for tick := 12; tick < 22; tick++ {
				tickTeams(t, m, tick, noInput)
			}
			if len(rt.Explods) != 0 || len(rt.leftColours) != 0 {
				t.Errorf("%d explods, %d colours left, want none", len(rt.Explods), len(rt.leftColours))
			}
		})
	}
}

// A RemapPal of the tick its helper is destroyed in reaches the explod the helper made (v1.0.0,
// bytecode.go:11268, char.go:7150-7153).
func TestTick_ARemapPalOfTheLastTickReachesTheExplod(t *testing.T) {
	maker := pushProgram(ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "50", "ownpal": "1"}))
	maker.States[50] = cns.StateDef{Number: 50, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeIdle, Controllers: []cns.Controller{
		ctrlWith("RemapPal", "Time = 1", map[string]string{"source": "1, 1", "dest": "1, 2"}),
		ctrlWith("Explod", "Time = 1", map[string]string{"id": "9", "anim": "0", "removetime": "9"}),
		ctrlWith("DestroySelf", "Time = 1", nil),
	}}
	m := fourPushers(t, maker)
	rt := &m.Runtimes[0]
	for tick := 1; tick <= 5; tick++ {
		tickTeams(t, m, tick, noInput)
	}
	if len(rt.Explods) != 1 || len(rt.Helpers) != 0 {
		t.Fatalf("%d explods, %d helpers, want 1 and 0", len(rt.Explods), len(rt.Helpers))
	}
	if _, remaps := rt.HeldColours(rt.Explods[0].PalFXOwner); len(remaps) != 1 {
		t.Errorf("remaps %v, want the one asked for", remaps)
	}
}

// A push goes down a chain of binds of both kinds, in run order (v1.0.0, char.go:14146-14157).
func TestRebindIfPushed_FollowsAChainOfBinds(t *testing.T) {
	bindOf := func(slot, serial int) evaluator.GetHit {
		var hit evaluator.GetHit
		hit.Bind = evaluator.TargetBind{Held: true, Time: 9, Slot: slot, Serial: serial, X: 10}
		return hit
	}
	chained := func() (*[match.MaxPlayers]FighterRuntime, *evaluator.Context) {
		runtimes := &[match.MaxPlayers]FighterRuntime{}
		pushed := &runtimes[0].Context
		pushed.Position.X, pushed.HeldPos.X, pushed.Pushed, pushed.Facing = 80, 80, true, match.FacingRight
		return runtimes, pushed
	}
	helperOn := evaluator.HelperBind{Time: 9, Root: true, Pos: [2]float64{5, 0}}

	runtimes, _ := chained()
	runtimes[0].Helpers = []Helper{{Serial: 1}}
	runtimes[0].Helpers[0].Context.Bind = helperOn
	runtimes[0].Helpers[0].Context.Facing = match.FacingRight
	runtimes[1].Context.GetHit = bindOf(0, 1)
	rebindIfPushed(runtimes, []actor{{0, 0}, {0, 1}, {1, 0}})
	if x := runtimes[1].Context.HeldPos.X; x != 95 {
		t.Errorf("held by the helper of the one pushed: drawn at %v, want 95", x)
	}

	runtimes, _ = chained()
	runtimes[1].Context.GetHit, runtimes[1].Context.Facing = bindOf(0, 0), match.FacingRight
	runtimes[1].Helpers = []Helper{{Serial: 1}}
	runtimes[1].Helpers[0].Context.Bind = helperOn
	rebindIfPushed(runtimes, []actor{{0, 0}, {1, 0}, {1, 1}})
	if x := runtimes[1].Helpers[0].Context.HeldPos.X; x != 95 || !runtimes[1].Context.Pushed {
		t.Errorf("helper of the one held by the one pushed: drawn at %v, want 95", x)
	}
}

// A helper bound to a player that a push has moved is drawn from where the push left the player, on
// every tick of it (match kage-shadows, ticks 830 to 843).
func TestTick_AHelperBoundToAPushedPlayerIsDrawnWithIt(t *testing.T) {
	maker := pushProgram(ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "50"}),
		ctrlWith("PosAdd", "1", map[string]string{"x": "4"}))
	maker.States[50] = cns.StateDef{Number: 50, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeIdle, Controllers: []cns.Controller{
		ctrlWith("BindToRoot", "1", map[string]string{"pos": "-100, 0"}),
	}}
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {maker, at(-60, match.FacingRight)},
		1: {pushProgram(), at(0, match.FacingLeft)},
		2: {pushProgram(), at(-900, match.FacingRight)},
		3: {pushProgram(), at(900, match.FacingLeft)},
	})
	pushed := 0
	for tick := 1; tick <= 30; tick++ {
		tickTeams(t, m, tick, noInput)
		root, helper := &m.Runtimes[0].Context, &m.Runtimes[0].Helpers[0].Context
		if !root.Pushed {
			continue
		}
		pushed++
		if helper.HeldPos.X != root.HeldPos.X-100 {
			t.Errorf("tick %d: the player drawn at %v, its helper at %v, want 100 behind", tick, root.HeldPos.X, helper.HeldPos.X)
		}
	}
	if pushed == 0 {
		t.Error("no push")
	}
}
