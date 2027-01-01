package engine

import (
	"github.com/openkakutou/engine/v2/input"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// Hit pauses count down once every char has acted (char.go:13213, Char.tick), so the char that acts first
// reads what is left of the other's, not what the other had when it last acted.
func TestTick_TheHitPauseOfAnotherCountsDownOnceEveryoneHasActed(t *testing.T) {
	reader := hurtProgramWith(ctrlWith("VarSet", "Time = 0", map[string]string{"var(1)": "p2,HitPauseTime"}),
		ctrlWith("VarSet", "Time = 1", map[string]string{"var(2)": "p2,HitPauseTime"}))
	state, progs, rts := projMatch(t, reader, 100)
	rts[1].HitPause, rts[1].Context.HitPauseTime = 3, 3
	res, _ := runProj(t, state, progs, rts, 2)
	p1 := res.Fighters[match.SideP1].Context
	if p1.Vars[1] != 3 || p1.Vars[2] != 2 {
		t.Errorf("P1 read a hit pause of %d then %d, want 3 then 2", p1.Vars[1], p1.Vars[2])
	}
}

// targetPair is P1, running controllers in state 0, with P2 as its target in a
// hit state; P2 runs victim in its state 0 and has a state 1 out of a hit state.
func targetPair(t *testing.T, controllers, victim []cns.Controller) (*match.MatchState, [2]FighterProgram, [2]FighterRuntime) {
	t.Helper()
	state, progs, rts := projMatch(t, hurtProgramWith(controllers...), 100)
	progs[1] = hurtProgramWith(victim...)
	progs[1].States[1] = cns.StateDef{Number: 1, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeIdle, Controllers: victim}
	progs[1].States[5150] = cns.StateDef{Number: 5150, Type: "L", MoveType: "H"}
	rt, err := progs[1].NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt
	rts[1].Context.MoveType = 'H'
	rts[0].Context.Targets = []evaluator.TargetRef{{Slot: 1}}
	rts[1].Context.TargetedBy = []evaluator.TargetedBy{{Juggle: 15}}
	return state, progs, rts
}

// A target that leaves its hit states is dropped once every char has acted (Char.update's exitTarget,
// char.go:12977-12979), not when its attacker's turn comes: the attacker that acts after it still has it.
func TestTick_ATargetThatLeavesItsHitStateStaysOneUntilEveryoneHasActed(t *testing.T) {
	state, progs, rts := targetPair(t, []cns.Controller{
		ctrlWith("VarSet", "Time = 1", map[string]string{"var(1)": "NumTarget"}),
		ctrlWith("VarSet", "Time = 2", map[string]string{"var(2)": "NumTarget"}),
	}, []cns.Controller{
		ctrlWith("AssertSpecial", "1", map[string]string{"flag": "runfirst"}),
		ctrlWith("ChangeState", "StateNo = 0 && Time = 1", map[string]string{"value": "1"}),
	})
	res, _ := runProj(t, state, progs, rts, 3)
	p1 := res.Fighters[match.SideP1].Context
	if p1.Vars[1] != 1 || p1.Vars[2] != 0 {
		t.Errorf("NumTarget %d in the tick the target left its hit state, %d in the next; want 1, 0", p1.Vars[1], p1.Vars[2])
	}
}

// A knocked out fighter is nobody's target once it lies in 5150 (char.go:12977).
func TestTick_AFighterInState5150IsNoTarget(t *testing.T) {
	state, progs, rts := targetPair(t, nil, []cns.Controller{ctrlWith("ChangeState", "1", map[string]string{"value": "5150"})})
	res, _ := runProj(t, state, progs, rts, 1)
	if len(res.Fighters[match.SideP1].Context.Targets) > 0 {
		t.Error("the fighter in 5150 is still a target")
	}
}

// A Target* controller acts when it runs (each targetX.Run, bytecode.go:9690-10080, 13444-13600, hitAdd.Run, 11608): the controllers after
// it in the turn read what it did.
func TestTick_TheControllersAfterATargetControllerReadWhatItDid(t *testing.T) {
	for _, c := range []struct {
		typ    string
		params map[string]string
		read   string
		want   int
	}{
		{"TargetLifeAdd", map[string]string{"value": "-50", "absolute": "1"}, "target,Life", 950},
		{"TargetPowerAdd", map[string]string{"value": "300"}, "p2,Power", 300},
		{"TargetVelSet", map[string]string{"x": "4"}, "target,Vel X", 4},
		{"TargetVelAdd", map[string]string{"y": "-6"}, "target,Vel Y", -6},
		{"TargetFacing", map[string]string{"value": "1"}, "target,Facing", 1},
		{"TargetFacing", map[string]string{"value": "0"}, "target,Facing", -1},
		{"TargetState", map[string]string{"value": "1"}, "target,StateNo", 1},
		{"TargetDrop", nil, "NumTarget", 0},
		{"TargetBind", map[string]string{"pos": "30, 0"}, "target,GetHitVar(isbound)", 1},
	} {
		state, progs, rts := targetPair(t, []cns.Controller{
			ctrlWith(c.typ, "1", c.params),
			ctrlWith("VarSet", "1", map[string]string{"var(1)": c.read}),
		}, nil)
		res, _ := runProj(t, state, progs, rts, 1)
		if got := res.Fighters[match.SideP1].Context.Vars[1]; got != c.want {
			t.Errorf("%s %v: %s reads %d after it, want %d", c.typ, c.params, c.read, got, c.want)
		}
	}
}

// TargetState changes the target's number and leaves the state to be entered when the target next acts
// (stateChange1 and stateChange2, char.go:6802-6989, 8739-8752): the next tick for one that has already acted.
func TestTick_ATargetStateOnATargetThatHasActedIsEnteredInTheNextTick(t *testing.T) {
	state, progs, rts := targetPair(t, []cns.Controller{
		ctrlWith("TargetState", "Time = 1", map[string]string{"value": "500"}),
	}, []cns.Controller{ctrlWith("AssertSpecial", "1", map[string]string{"flag": "runfirst"})})
	progs[0].States[500] = cns.StateDef{Number: 500, Type: cns.StateTypeAir, MoveType: "H", Anim: 600}
	progs[1].Animations = append(progs[1].Animations, air.Animation{Number: 600, Frames: []air.Frame{{Time: -1}}})
	rts[1].Context.Anims = nil // the table of the animations it had
	_, all := runProj(t, state, progs, rts, 3)
	sent, entered := all[1].Fighters[match.SideP2].Context, all[2].Fighters[match.SideP2].Context
	if sent.StateNo != 500 || sent.Anim != 0 || sent.StateType != 'S' || sent.Ctrl {
		t.Errorf("as it is sent: state %d anim %d type %c ctrl %v, want 500, 0, S, false", sent.StateNo, sent.Anim, sent.StateType, sent.Ctrl)
	}
	if entered.StateNo != 500 || entered.Anim != 600 || entered.StateType != 'A' {
		t.Errorf("a tick later: state %d anim %d type %c, want 500, 600, A", entered.StateNo, entered.Anim, entered.StateType)
	}
}

// TargetDrop's keepone draws where the controller runs, before the draws of the controllers after it
// (char.go:8838-8841).
func TestTick_TargetDropDrawsInTheOrderOfTheControllers(t *testing.T) {
	draw := func(first cns.Controller) int {
		state, progs, rts := targetPair(t, []cns.Controller{first, ctrlWith("VarSet", "1", map[string]string{"var(1)": "Random"})}, nil)
		rts[1].Context.GetHit.HitID = 7
		state.RandSeed = 4242
		res, _ := runProj(t, state, progs, rts, 1)
		return res.Fighters[match.SideP1].Context.Vars[1]
	}
	want := draw(ctrlWith("VarSet", "1", map[string]string{"var(2)": "Random"}))
	if got := draw(ctrlWith("TargetDrop", "1", map[string]string{"excludeid": "7"})); got != want {
		t.Errorf("Random after TargetDrop = %d, want the second draw, %d", got, want)
	}
}

// A bind holds its target from the binder for its whole time, each time the binder has acted, moved and been
// clamped (updateBinding, char.go:12736-12743), and lets it go after.
func TestTick_ATargetBindFollowsTheBinderForItsTime(t *testing.T) {
	state, progs, rts := targetPair(t, []cns.Controller{
		ctrlWith("PosAdd", "1", map[string]string{"x": "10"}),
		ctrlWith("TargetBind", "Time = 0", map[string]string{"pos": "30, -20", "time": "3"}),
	}, nil)
	_, all := runProj(t, state, progs, rts, 4)
	for i, want := range []float64{40, 50, 60, 60} {
		if got := all[i].State.Fighters[match.SideP2].Position; got.X != want || got.Y != 20 {
			t.Errorf("tick %d: target at %v, want %v, 20", i+1, got, want)
		}
	}
}

// getTarget and what acts on it are any char's (char.go:8561): a helper's controllers read their effect too,
// and the target goes on from it in the same tick.
func TestTick_AHelpersTargetControllersActWhenTheyRun(t *testing.T) {
	prog := spawnerProgram(nil)
	s := prog.States[1000]
	s.MoveType = cns.MoveTypeAttack
	s.Controllers = []cns.Controller{
		ctrlWith("VelSet", "1", map[string]string{"x": "2"}),
		ctrlWith("HitDef", "Time = 0", map[string]string{"attr": "S, NA", "damage": "0"}),
		ctrlWith("TargetLifeAdd", "NumTarget", map[string]string{"value": "-50", "absolute": "1"}),
		ctrlWith("VarSet", "NumTarget", map[string]string{"var(1)": "target,Life"}),
		ctrlWith("TargetDrop", "NumTarget", nil),
		ctrlWith("VarSet", "var(1)", map[string]string{"var(2)": "NumTarget + 10"}),
	}
	prog.States[1000] = s
	state, progs, rts := projMatch(t, prog, 40)
	_, all := runProj(t, state, progs, rts, 4)
	h := all[3].Helpers[match.SideP1][0].Context
	if h.Vars[1] != 950 || h.Vars[2] != 10 {
		t.Errorf("the helper read a life of %d and NumTarget + 10 of %d, want 950 and 10", h.Vars[1], h.Vars[2])
	}
}

// hitBinder is a P1 running controllers in state -2 and holding P2 as its target; P2, in a hit state, hits P1
// in tick 2, P1 standing in reach of its box whatever holds P2.
func hitBinder(t *testing.T, controllers ...cns.Controller) []TickResult {
	t.Helper()
	state, progs, rts := targetPair(t, nil, nil)
	progs[0].States[-2] = cns.StateDef{Number: -2, Controllers: controllers}
	progs[0].States[5000] = cns.StateDef{Number: 5000, Type: cns.StateTypeStanding, MoveType: "H"}
	progs[1] = timedHitProgram("Time = 1", map[string]string{"pausetime": "0, 0"})
	progs[1].States[5050] = cns.StateDef{Number: 5050, Type: cns.StateTypeAir, MoveType: "H"}
	state.Fighters[1].Position.X = 30
	rt, err := progs[1].NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt
	rts[1].Context.MoveType = 'H'
	_, all := runProj(t, state, progs, rts, 4)
	if all[0].Fighters[0].Context.StateNo != 0 || all[1].Fighters[0].Context.StateNo != 5000 {
		t.Fatalf("P1 in state %d then %d, want it hit into 5000 in tick 2", all[0].Fighters[0].Context.StateNo, all[1].Fighters[0].Context.StateNo)
	}
	return all
}

// A fighter bound to one that is hit goes to its own state 5050 as the tick ends, free (Char.tick,
// char.go:13071-13079).
func TestTick_AFighterBoundToOneThatIsHitGoesTo5050(t *testing.T) {
	all := hitBinder(t, ctrlWith("TargetBind", "Time = 0 && MoveType != H", map[string]string{"pos": "30, 0", "time": "9"}))
	p2 := all[1].Fighters[match.SideP2].Context
	if p2.StateNo != 5050 || p2.InOpponentStates || p2.GetHit.Bind.Held {
		t.Errorf("P2 in state %d (opponent's %v), held %v, want its own 5050 and free", p2.StateNo, p2.InOpponentStates, p2.GetHit.Bind.Held)
	}
}

// A TargetDrop sends the target it holds to 5050 when its fighter is still flagged as hit (CSF_gethit,
// char.go:8850-8854). A fighter that acts out of a hit pause has lost the flag (specialFlag = 0, 12350),
// so only one in its hit pause, its hit caught by a HitOverride keepstate, does it; recorded in
// testdata/differential/kfm-targets.
func TestTick_ATargetDroppedInTheHitPauseOfAFighterJustHitGoesTo5050(t *testing.T) {
	for _, c := range []struct {
		hitPause int
		hit      bool
		want     int
	}{{3, true, 5050}, {3, false, 0}, {0, true, 0}} {
		bind := withFlag(ctrlWith("TargetBind", "1", map[string]string{"pos": "30, 0"}), "1")
		drop := withFlag(ctrlWith("TargetDrop", "1", map[string]string{}), "1")
		state, progs, rts := targetPair(t, []cns.Controller{bind, drop}, nil)
		rts[0].HitPause, rts[0].gotHitTick = c.hitPause, c.hit
		res, _ := runProj(t, state, progs, rts, 1)
		if got := res.Fighters[match.SideP2].Context.StateNo; got != c.want {
			t.Errorf("hit pause %d, flagged %v: P2 in state %d, want %d", c.hitPause, c.hit, got, c.want)
		}
		if len(res.Fighters[match.SideP1].Context.Targets) > 0 {
			t.Errorf("hit pause %d, flagged %v: P1 still has its target", c.hitPause, c.hit)
		}
	}
}

// targetDrop asks the char that runs the controller whether it was hit (char.go:8629): a helper's TargetDrop
// does not send its target to 5050 because its player, in its hit pause, was just hit.
func TestTick_AHelpersTargetDropDoesNotReadThatItsPlayerWasHit(t *testing.T) {
	prog := spawnerProgram(nil)
	s := prog.States[1000]
	s.MoveType = cns.MoveTypeAttack
	s.Controllers = []cns.Controller{
		ctrlWith("VelSet", "1", map[string]string{"x": "2"}),
		ctrlWith("HitDef", "Time = 0", map[string]string{"attr": "S, NA", "damage": "0"}),
		ctrlWith("TargetBind", "Time = 1", map[string]string{"pos": "10, 0", "time": "9"}),
		ctrlWith("TargetDrop", "Time = 2", nil),
	}
	prog.States[1000] = s
	state, progs, rts := projMatch(t, prog, 40)
	all := runProjWith(t, state, progs, rts, make([]evaluator.Camera, 4), func(tick int, _ *match.MatchState, rts *[2]FighterRuntime) {
		if tick > 1 { // the player makes its helper in tick 1
			rts[0].HitPause, rts[0].gotHitTick = 3, true
		}
	})
	if !all[1].Fighters[match.SideP2].Context.GetHit.Bind.Held {
		t.Fatal("the helper never bound P2")
	}
	p2 := all[3].Fighters[match.SideP2].Context
	if p2.GetHit.Bind.Held || p2.StateNo == 5050 || p2.PrevStateNo == 5050 {
		t.Errorf("P2 in state %d from %d, held %v, want it free and never in 5050", p2.StateNo, p2.PrevStateNo, p2.GetHit.Bind.Held)
	}
}

// The id of the hit is forgotten with the hit: 0 once the fighter is out of its hit states (hitid >> 31,
// char.go:12675), -1 for a target dropped before anyone acts though it was never in one, its hit of a type
// (10398-10400): GetHitVar(chainid) and the ids of the Target* controllers read it.
func TestTick_TheHitIDIsForgottenWithTheHit(t *testing.T) {
	for _, c := range []struct {
		name     string
		hitType  int
		moveType byte
		want     int
	}{
		{"back to idle", 1, 'H', 0},
		{"dropped, hit of type high", 1, 'I', -1},
		{"dropped, hit of type none", 0, 'I', 0},
	} {
		state, progs, rts := targetPair(t, nil, []cns.Controller{ctrlWith("ChangeState", "StateNo = 0", map[string]string{"value": "1"})})
		rts[1].Context.GetHit.HitID, rts[1].Context.GetHit.Type = 7, c.hitType
		rts[1].Context.MoveType = c.moveType
		res, _ := runProj(t, state, progs, rts, 1)
		if got := res.Fighters[match.SideP2].Context.GetHit.HitID; got != c.want {
			t.Errorf("%s: hit id %d, want %d", c.name, got, c.want)
		}
	}
}

// A fighter bound to a helper that runs DestroySelf is freed at the end of the helper's turn, before
// the helper goes, and stays in its state (v1.0.0, char.go:9952-9956, 12182-12186; match
// ronald-moves-2, tick 479).
func TestTick_AFighterBoundToADestroyedHelperIsFreed(t *testing.T) {
	prog := spawnerProgram(nil)
	s := prog.States[1000]
	s.MoveType = cns.MoveTypeAttack
	s.Controllers = []cns.Controller{
		ctrlWith("VelSet", "1", map[string]string{"x": "2"}),
		ctrlWith("HitDef", "Time = 0", map[string]string{"attr": "S, NA", "damage": "0"}),
		ctrlWith("TargetBind", "NumTarget", map[string]string{"pos": "10, 0", "time": "9"}),
		ctrlWith("DestroySelf", "NumTarget && target,GetHitVar(isbound)", nil),
	}
	prog.States[1000] = s
	state, progs, rts := projMatch(t, prog, 40)
	res, _ := runProj(t, state, progs, rts, 4)
	p2 := res.Fighters[match.SideP2].Context
	if len(res.Helpers[match.SideP1]) != 0 || p2.StateNo != 5000 || p2.GetHit.Bind.Held {
		t.Errorf("%d helpers, P2 in state %d, bound %v, want none, 5000, free", len(res.Helpers[match.SideP1]), p2.StateNo, p2.GetHit.Bind.Held)
	}
}

// A fighter keeps every char it hit as a target (addTarget, char.go:10152), in the order it hit them: a Target*
// controller acts on all of them, or on the one of its index (getTarget, 8561-8586), and NumTarget counts them.
func TestTickTeams_AFighterHoldsEveryFighterItHit(t *testing.T) {
	attacker := timedHitProgram("Time = 0", map[string]string{"pausetime": "0, 0"},
		ctrlWith("TargetLifeAdd", "Time = 1", map[string]string{"value": "-100", "absolute": "1"}),
		ctrlWith("TargetLifeAdd", "Time = 1", map[string]string{"value": "-50", "absolute": "1", "index": "1"}),
		ctrlWith("VarSet", "Time = 1", map[string]string{"var(1)": "NumTarget"}),
		ctrlWith("TargetDrop", "Time = 1", map[string]string{"excludeid": "0"}),
		ctrlWith("VarSet", "Time = 1", map[string]string{"var(2)": "NumTarget + 10"}))
	m := friendlyFireMatch(t, attacker)
	for tick := 1; tick <= 2; tick++ {
		if _, err := TickTeams(m, &[match.MaxPlayers]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60}); err != nil {
			t.Fatal(err)
		}
	}
	vars := m.Runtimes[0].Context.Vars
	if vars[1] != 2 || vars[2] != 11 {
		t.Errorf("NumTarget %d, + 10 after a TargetDrop that keeps one %d, want 2 and 11", vars[1], vars[2])
	}
	a, b := m.Runtimes[1].Context.Health, m.Runtimes[3].Context.Health
	if a-b != 50 {
		t.Errorf("the two fighters hit have %d and %d of life, want 50 less for the second one", a, b)
	}
}

// A Helper or a Projectile of postype p2 is made where P2 stood as its controller ran, not where a TargetBind of the
// same turn has put P2 by the time the turn ends (helperPos, v1.0.0, char.go:6915, 7584; commitProjectile, bc.go:8356).
func TestTick_AFighterOfPostypeP2IsMadeWhereP2StoodWhenTheControllerRan(t *testing.T) {
	bind := ctrlWith("TargetBind", "Time = 0", map[string]string{"pos": "30, 0", "time": "3"})
	for _, tt := range []struct {
		name  string
		spawn cns.Controller
		x     func(TickResult) float64
	}{
		{"helper", ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000", "postype": "p2", "pos": "0, 0"}),
			func(res TickResult) float64 { return res.Helpers[match.SideP1][0].Context.Position.X }},
		{"projectile", ctrlWith("Projectile", "Time = 0", map[string]string{"projanim": "100", "velocity": "0, 0", "attr": "S, SP", "postype": "p2", "offset": "0, 0"}),
			func(res TickResult) float64 { return res.Projectiles[match.SideP1][0].Position.X }},
	} {
		state, progs, rts := targetPair(t, []cns.Controller{tt.spawn, bind}, nil)
		progs[0].States[1000] = standing(1000)
		progs[0].Animations = append(progs[0].Animations, air.Animation{Number: 100, Frames: []air.Frame{{Time: -1, Clsn1: projBox}}})
		res, _ := runProj(t, state, progs, rts, 1)
		if got := res.Fighters[match.SideP2].Context.Position.X; got != 30 {
			t.Fatalf("%s: P2 is at %v after the bind, want 30: the test shows nothing", tt.name, got)
		}
		if got := tt.x(res); got != 100 {
			t.Errorf("%s: made at x %v, want 100 where P2 stood", tt.name, got)
		}
	}
}

// A PosAdd on a fighter a bind holds adds to the bind's offset for the tick (posAdd.Run: bindPosAdd, v1.0.0,
// bytecode.go:5822-5856, char.go:9989-10006): the binder's turn puts the target at its place plus that offset, and
// the target's own move ends it (posUpdate, char.go:9866).
func TestTick_APosAddOnAFighterAnotherBindsAddsToTheOffsetOfTheBind(t *testing.T) {
	state, progs, rts := targetPair(t, []cns.Controller{
		ctrlWith("TargetBind", "Time = 0", map[string]string{"pos": "30, 0", "time": "5"}),
		ctrlWith("PosAdd", "Time = 1", map[string]string{"x": "10", "redirectid": "enemynear, ID"}),
	}, nil)
	_, all := runProj(t, state, progs, rts, 3)
	for i, want := range []float64{30, 40, 30} {
		if got := all[i].State.Fighters[match.SideP2].Position.X; got != want {
			t.Errorf("tick %d: target at x %v, want %v", i+1, got, want)
		}
	}
}

// The same for a helper a BindToRoot holds: a PosAdd that its root gives it, after the helper has moved (an attacking helper acts
// before the players), adds to the offset of the bind for that tick only.
func TestTick_APosAddOnAHelperTheRootBindsAddsToTheOffsetOfTheBind(t *testing.T) {
	prog := spawnerProgram(nil, ctrlWith("PosAdd", "Time = 3", map[string]string{"x": "10", "redirectid": "helper(5), ID"}))
	helper := prog.States[1000]
	helper.MoveType = cns.MoveTypeAttack
	helper.Controllers = []cns.Controller{ctrlWith("BindToRoot", "1", map[string]string{"time": "9", "pos": "30, 0"})}
	prog.States[1000] = helper
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 6)
	for i, want := range []float64{30, 40, 30, 30} {
		tick := i + 3
		h, root := all[tick-1].Helpers[match.SideP1][0].Context, all[tick-1].State.Fighters[match.SideP1]
		if got := h.Position.X - root.Position.X; got != want {
			t.Errorf("tick %d: helper %v from its root, want %v", tick, got, want)
		}
	}
}

// A fighter keeps its targets while it holds a ReversalDef, spent or not; one without a HitDef, with an ordinary one or
// with a spent ordinary one (reversal_attr of exactly -1<<31) loses them (dropTargets and exitTarget, char.go:10089, 10127).
func TestTick_AReversalDefSpentOrNotKeepsItsTargets(t *testing.T) {
	const minInt32 = -1 << 31
	for _, c := range []struct {
		name         string
		reversalAttr int32
		wantKept     bool
	}{
		{"no ReversalDef", 0, false},
		{"spent ordinary HitDef", minInt32, false},
		{"armed ReversalDef", 1 << 5, true},
		{"spent ReversalDef", 1<<5 | minInt32, true},
	} {
		// dropTargets: the target is in no hit state when the tick starts.
		state, progs, rts := targetPair(t, nil, nil)
		rts[0].Context.HitDef = &evaluator.HitDef{ReversalAttr: c.reversalAttr}
		rts[1].Context.MoveType = 'I'
		res, _ := runProj(t, state, progs, rts, 1)
		if kept := len(res.Fighters[match.SideP1].Context.Targets) > 0; kept != c.wantKept {
			t.Errorf("%s, target in no hit state: kept %v, want %v", c.name, kept, c.wantKept)
		}
		// exitTarget: the target leaves its hit state in this tick.
		state, progs, rts = targetPair(t, nil, []cns.Controller{ctrlWith("ChangeState", "1", map[string]string{"value": "1"})})
		rts[0].Context.HitDef = &evaluator.HitDef{ReversalAttr: c.reversalAttr}
		res, _ = runProj(t, state, progs, rts, 1)
		if kept := len(res.Fighters[match.SideP1].Context.Targets) > 0; kept != c.wantKept {
			t.Errorf("%s, target leaving its hit state: kept %v, want %v", c.name, kept, c.wantKept)
		}
	}
}

// targetStateRun is a match where P1, which has P2 for its target, runs state 9410 of P2's character; that state and
// P1's -2 both send the target to state 9411, which both characters have. P2 is in its own state 0 unless
// the caller changes it.
func targetStateRun(t *testing.T, own []cns.Controller, opponents []cns.Controller) (*match.MatchState, [2]FighterProgram, [2]FighterRuntime) {
	t.Helper()
	state, progs, rts := targetPair(t, nil, nil)
	progs[0].States[9411] = standing(9411)
	progs[1].States[9411] = standing(9411)
	progs[0].States[-2] = cns.StateDef{Number: -2, Controllers: own}
	progs[1].States[9410] = standing(9410, opponents...)
	state.Fighters[match.SideP1].StateNo, rts[0].Context.StateNo = 9410, 9410
	rts[0].Context.InOpponentStates, rts[0].Context.StateOwner = true, 1
	return state, progs, rts
}

func sendTargetTo9411() cns.Controller {
	return ctrlWith("TargetState", "1", map[string]string{"value": "9411"})
}

// TargetState run from a state of the other character sends the target into the states of that character
// (ss.sb.playerNo, v1.0.0, char.go:8516-8526): here P2's own. The match probe-target, tick 184.
func TestTick_ATargetStateRunInAStateOfTheTargetsCharacterSendsItIntoItsOwn(t *testing.T) {
	state, progs, rts := targetStateRun(t, nil, []cns.Controller{sendTargetTo9411()})
	res, _ := runProj(t, state, progs, rts, 1)
	target := res.Fighters[match.SideP2].Context
	if target.StateNo != 9411 || target.InOpponentStates {
		t.Errorf("target in state %d, in another's states %v, want 9411 in its own", target.StateNo, target.InOpponentStates)
	}
}

// The -2 of the fighter runs in its own states even while it is in another's, and a TargetState there sends the target
// into the fighter's (char.go:8518-8520). The match probe-target, tick 276.
func TestTick_ATargetStateRunFromMinus2InAnothersStateSendsTheTargetIntoTheFightersOwn(t *testing.T) {
	state, progs, rts := targetStateRun(t, []cns.Controller{sendTargetTo9411()}, nil)
	res, _ := runProj(t, state, progs, rts, 1)
	target := res.Fighters[match.SideP2].Context
	if target.StateNo != 9411 || !target.InOpponentStates || target.StateOwner != 0 {
		t.Errorf("target in state %d, in another's states %v of slot %d, want 9411 in those of slot 0", target.StateNo, target.InOpponentStates, target.StateOwner)
	}
}

// A TargetState with a redirectid takes the states of the fighter it names, not those of the fighter that runs it
// (c is the redirected character, bytecode.go TargetState, crun): P1 sends P2's target, P1 itself, into the states of P2,
// which is in P1's: P1's own.
func TestTick_ATargetStateWithARedirectidSendsTheTargetIntoTheStatesTheFighterNamedIsIn(t *testing.T) {
	state, progs, rts := targetStateRun(t, nil, nil)
	state.Fighters[match.SideP1].StateNo, rts[0].Context.StateNo, rts[0].Context.InOpponentStates = 0, 0, false
	rts[0].Context.MoveType, rts[0].Context.TargetedBy = 'H', []evaluator.TargetedBy{{Juggle: 15}}
	rts[1].Context.Targets = []evaluator.TargetRef{{Slot: 0}}
	rts[1].Context.InOpponentStates, rts[1].Context.StateOwner = true, 0
	progs[0].States[0] = standing(0, ctrlWith("TargetState", "1", map[string]string{"value": "9411", "redirectid": "enemynear, ID"}))
	res, _ := runProj(t, state, progs, rts, 1)
	target := res.Fighters[match.SideP1].Context
	if target.StateNo != 9411 || target.InOpponentStates {
		t.Errorf("target in state %d, in another's states %v, want 9411 in its own", target.StateNo, target.InOpponentStates)
	}
}

// inAnothersStates is a match where P1 runs state 9413 of P2's character, a standing one, with control, and where only
// P2's character has the states 10 and 52, which set var(0) to 9.
func inAnothersStates(t *testing.T) (*match.MatchState, [2]FighterProgram, [2]FighterRuntime) {
	t.Helper()
	state, progs, rts := projMatch(t, hurtProgram(), 100)
	progs[1].States[9413] = cns.StateDef{Number: 9413, Type: cns.StateTypeStanding, Physics: cns.PhysicsNone, Ctrl: true}
	progs[1].States[10] = varSetState(10, 0, "9")
	progs[1].States[52] = varSetState(52, 0, "9")
	state.Fighters[match.SideP1].StateNo = 9413
	rts[0].Context.StateNo, rts[0].Context.Ctrl = 9413, true
	rts[0].Context.InOpponentStates, rts[0].Context.StateOwner = true, 1
	return state, progs, rts
}

// A fighter that the basic actions move from its keys while it runs another character's states changes to the state of
// that character, whose states it is in (changeState, char.go:6758-6760, 11745-11779). The match probe-target.
func TestTick_ABasicActionOfAFighterInAnothersStatesEntersTheStateOfThatCharacter(t *testing.T) {
	state, progs, rts := inAnothersStates(t)
	res, err := Tick(*state, progs, rts, [2]input.TickInput{{Down: true}, {}}, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	got := res.Fighters[match.SideP1].Context
	if got.StateNo != 10 || got.Vars[0] != 9 || len(got.Warnings) != 0 {
		t.Errorf("state %d, var(0) %d, warnings %v; want 10, 9 and none", got.StateNo, got.Vars[0], got.Warnings)
	}
}

// The landing enters 52 of the character whose states the fighter is in (changeState, char.go:12030-12036). The match
// probe-target, tick 858.
func TestTick_ALandingOfAFighterInAnothersStatesEntersTheState52OfThatCharacter(t *testing.T) {
	state, progs, rts := inAnothersStates(t)
	progs[1].States[9413] = cns.StateDef{Number: 9413, Type: cns.StateTypeAir, Physics: cns.PhysicsAir, Ctrl: false}
	state.Fighters[match.SideP1].Velocity.Y = -3
	rts[0].Context.Physics, rts[0].Context.Velocity.Y, rts[0].Context.StateType = 'A', -3, 'A'
	res, _ := runProj(t, state, progs, rts, 1)
	got := res.Fighters[match.SideP1].Context
	if got.StateNo != 52 || got.Vars[0] != 9 || len(got.Warnings) != 0 {
		t.Errorf("state %d, var(0) %d, warnings %v; want 52, 9 and none", got.StateNo, got.Vars[0], got.Warnings)
	}
}

// The guard entry of a fighter in another's states, made after its states ran, enters the 120 of that character too
// (changeState, char.go:11976).
func TestTick_TheGuardEntryOfAFighterInAnothersStatesEntersTheState120OfThatCharacter(t *testing.T) {
	state, progs, rts := inAnothersStates(t)
	progs[1].States[120] = varSetState(120, 0, "9")
	rts[0].Context.InGuardDist = true
	res, err := Tick(*state, progs, rts, [2]input.TickInput{{Left: true}, {}}, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	got := res.Fighters[match.SideP1].Context
	if got.StateNo != 120 || got.Vars[0] != 9 || len(got.Warnings) != 0 {
		t.Errorf("state %d, var(0) %d, warnings %v; want 120, 9 and none", got.StateNo, got.Vars[0], got.Warnings)
	}
}
