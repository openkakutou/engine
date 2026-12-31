package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/input"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/statemachine"
)

// boundPair is an attacker at x 0 facing right with the defender, hit, as
// its target at x 50 facing left.
func boundPair() (attacker, defender evaluator.Context) {
	attacker.Targets, attacker.Facing = []evaluator.TargetRef{{Slot: 1}}, match.FacingRight
	defender.MoveType, defender.Facing = 'H', match.FacingLeft
	defender.Position = match.Position{X: 50, Y: 0}
	defender.TargetedBy = []evaluator.TargetedBy{{TargetRef: evaluator.TargetRef{Slot: 0}}}
	return attacker, defender
}

// runOps runs ctrls as the turn of attacker (slot 0) on its target defender (slot
// 1), the end of the binder's action included.
func runOps(t *testing.T, attacker, defender *evaluator.Context, ctrls ...cns.Controller) {
	t.Helper()
	state := match.TeamState{Present: 1<<0 | 1<<1}
	var runtimes [match.MaxPlayers]FighterRuntime
	attacker.P2Slot = 1
	runtimes[0] = FighterRuntime{Context: *attacker}
	runtimes[1].Context = *defender
	state.Fighters[1] = defender.FighterState
	hooks := &turnHooks{}
	ctx := &runtimes[0].Context
	hooks.forTurn(&runtimes, 0, FighterProgram{}, 0, 0, ctx)
	hooks.lendTargets(&runtimes[0], &runtimes)
	for _, c := range ctrls {
		if _, err := statemachine.ApplyController(c, ctx, nil); err != nil {
			t.Fatal(err)
		}
	}
	hooks.endTurn(ctx)
	hooks.endTargets(&state, &runtimes)
	updateBinding(&state, &runtimes, &runtimes[0], 0, 0)
	*attacker, *defender = runtimes[0].Context, runtimes[1].Context
}

// char.go:8618-8650: BindToTarget moves the fighter to its target plus pos,
// x toward the target's facing, and binds the target for time.
func TestBindToTarget_MovesTheFighterToItsTarget(t *testing.T) {
	a, d := boundPair()
	runOps(t, &a, &d, cns.Controller{Type: "BindToTarget", Parameters: map[string]string{"pos": "20, -10", "time": "5"}})
	if a.Position.X != 30 || a.Position.Y != 10 {
		t.Errorf("fighter at %v, want 30,10 (50 - 20 toward the target's left facing; 10 up)", a.Position)
	}
	if d.GetHit.Bind.Time != 5 || d.Position.X != 50 {
		t.Errorf("target bound %d at %v, want 5 ticks where it stands", d.GetHit.Bind.Time, d.Position)
	}
}

// HMF_H adds the target's size.head.pos; y not given leaves the height.
func TestBindToTarget_FromTheHeadAndOnlyX(t *testing.T) {
	a, d := boundPair()
	a.Position.Y = 7
	runOps(t, &a, &d, cns.Controller{Type: "BindToTarget", Parameters: map[string]string{"pos": "0, 0, Head"}})
	// Default size.head.pos -5,-90: x 50 - (-5), y 90 up.
	if a.Position.X != 55 || a.Position.Y != 90 {
		t.Errorf("from the head: %v, want 55,90", a.Position)
	}
	a, d = boundPair()
	a.Position.Y = 7
	runOps(t, &a, &d, cns.Controller{Type: "BindToTarget", Parameters: map[string]string{"pos": "10"}})
	if a.Position.X != 40 || a.Position.Y != 7 {
		t.Errorf("x only: %v, want 40,7", a.Position)
	}
	if d.GetHit.Bind.Time != 1 {
		t.Errorf("default time %d, want 1", d.GetHit.Bind.Time)
	}
}

func TestBindToTarget_NoTargetDoesNothing(t *testing.T) {
	a, d := boundPair()
	a.Targets = nil
	runOps(t, &a, &d, cns.Controller{Type: "BindToTarget", Parameters: map[string]string{"pos": "20, 0"}})
	if a.Position.X != 0 || d.GetHit.Bind.Time != 0 {
		t.Errorf("without a target: fighter %v, bind %d", a.Position, d.GetHit.Bind.Time)
	}
}

func TestTargetBind_PutsTheTargetBeforeTheFighter(t *testing.T) {
	a, d := boundPair()
	runOps(t, &a, &d, cns.Controller{Type: "TargetBind", Parameters: map[string]string{"pos": "30, -20", "time": "3"}})
	if d.Position.X != 30 || d.Position.Y != 20 || d.GetHit.Bind.Time != 3 {
		t.Errorf("target at %v bound %d, want 30,20 for 3", d.Position, d.GetHit.Bind.Time)
	}
}

// updateBinding (char.go:10246-10257): a target that is bound takes its
// binder's velocity each tick, x as the binder moves in the world (the facings
// multiply out) and y as it is.
func TestTargetBind_GivesTheTargetTheVelocityOfTheFighter(t *testing.T) {
	a, d := boundPair()
	a.Velocity = match.Velocity{X: 2, Y: 11.12}
	d.Velocity = match.Velocity{X: -5, Y: 3}
	runOps(t, &a, &d, cns.Controller{Type: "TargetBind", Parameters: map[string]string{"pos": "30, -20"}})
	if d.Velocity.X != 2 || d.Velocity.Y != 11.12 {
		t.Errorf("target velocity = %v, want 2, 11.12 (the fighter's)", d.Velocity)
	}
}

// The target enters the state it is sent to in its own turn, after the binder's
// velocity was copied to it (stateChange2): a header velset the new state writes
// wins. Kira's throw sends its target into state 1441, velset = 0,0, in the tick it
// binds it: the target stays still in it that tick.
func TestTick_ATargetSentToAStateWhoseHeaderSetsTheVelocityKeepsItOverTheBinders(t *testing.T) {
	state, progs, rts := targetPair(t, []cns.Controller{
		ctrlWith("VelSet", "1", map[string]string{"x": "2", "y": "-11"}),
		ctrlWith("TargetState", "Time = 0", map[string]string{"value": "1441"}),
		ctrlWith("TargetBind", "1", map[string]string{"pos": "30, -20"}),
	}, nil)
	progs[0].States[1441] = cns.StateDef{Number: 1441, Type: cns.StateTypeAir, MoveType: "H", Written: map[string]string{"velset": "0,0"}}
	res, _ := runProj(t, state, progs, rts, 1)
	if d := res.Fighters[match.SideP2].Context; d.StateNo != 1441 || d.Velocity.X != 0 || d.Velocity.Y != 0 {
		t.Errorf("target in state %d with velocity %v, want 1441 and 0, 0 (the header's velset)", d.StateNo, d.Velocity)
	}
}

func wide640(t *testing.T) *evaluator.Constants {
	t.Helper()
	c, err := evaluator.ParseConstantFilesAt(640, 480)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// char.go:8608-8612: TargetBind's pos is in the attacker's space. An attacker of
// 640 (0.5) at x 100 with pos 20,-10 puts a 320-wide target at (50 + 10) = 60,
// and 5 high (10 own = 5 common).
func TestTargetBind_AttackerOf640_PlacesTheTargetInTheCommonSpace(t *testing.T) {
	a, d := boundPair()
	a.Consts = wide640(t)
	a.Position.X = 100
	runOps(t, &a, &d, cns.Controller{Type: "TargetBind", Parameters: map[string]string{"pos": "20, -10", "time": "5"}})
	if d.Position.X != 60 || d.Position.Y != 5 {
		t.Errorf("target at %v, want 60, 5", d.Position)
	}
}

// char.go:8750-8805: TargetVelSet x 4, y -6 from an attacker of 640 gives a 320-wide
// target 2 (toward its own facing, left: -2) and 3.
func TestTargetVelSet_AttackerOf640_ScalesTheSpeedToTheTargetsSpace(t *testing.T) {
	a, d := boundPair()
	a.Consts = wide640(t)
	runOps(t, &a, &d, cns.Controller{Type: "TargetVelSet", Parameters: map[string]string{"x": "4", "y": "-6"}})
	if d.Velocity.X != -2 || d.Velocity.Y != 3 {
		t.Errorf("target velocity %v, want -2, 3", d.Velocity)
	}
}

// char.go:8634-8637: BindToTarget from a fighter of 320 to a target of 640 at x
// 100 (50 common): the fighter goes to 50 plus pos x 20 toward the target's
// facing (left): 30.
func TestBindToTarget_TargetOf640_IsReadInTheFightersSpace(t *testing.T) {
	a, d := boundPair()
	d.Consts = wide640(t)
	d.Position.X = 100
	runOps(t, &a, &d, cns.Controller{Type: "BindToTarget", Parameters: map[string]string{"pos": "20, 0", "time": "5"}})
	if a.Position.X != 30 {
		t.Errorf("fighter at %v, want 30", a.Position.X)
	}
}

// The copy comes after the binder's whole action: a TargetVelSet that follows
// the TargetBind does not win (char.go:12736-12743).
func TestTargetBind_VelocityCopyComesAfterALaterTargetVelSet(t *testing.T) {
	a, d := boundPair()
	a.Velocity = match.Velocity{X: 2, Y: 11.12}
	runOps(t, &a, &d,
		cns.Controller{Type: "TargetBind", Parameters: map[string]string{"pos": "30, -20"}},
		cns.Controller{Type: "TargetVelSet", Parameters: map[string]string{"x": "9", "y": "-9"}})
	if d.Velocity.X != 2 || d.Velocity.Y != 11.12 {
		t.Errorf("target velocity = %v, want 2, 11.12 (the binder's)", d.Velocity)
	}
}

// lifeSet does nothing for a fighter alive in the round's no damage window,
// TargetLifeAdd included (char.go:8660-8662, 8961-8964).
func TestTargetLifeAdd_InTheNoDamageWindow_LeavesTheLifeOfTheFighterAlive(t *testing.T) {
	for _, window := range []bool{false, true} {
		a, d := boundPair()
		d.Health, d.RoundNoDamage = 1000, window
		runOps(t, &a, &d, cns.Controller{Type: "TargetLifeAdd", Parameters: map[string]string{"value": "-50"}})
		want := 950
		if window {
			want = 1000
		}
		if d.Health != want {
			t.Errorf("no damage window %v: life %d, want %d", window, d.Health, want)
		}
	}
}

// TargetState gives the target its state number at once: the controllers that
// follow in the same tick read it there. Recorded in Felicia (Special.st state 1601)
// against Kung Fu Man, tick 515: her ChangeState to 1610, whose trigger is
// Target(1600),StateNo = 1620, follows her TargetState 1620 in the same tick.
func TestTargetState_TheNextControllersOfTheTickReadTheTargetInItsNewState(t *testing.T) {
	a, d := boundPair()
	d.StateNo, d.Time, d.GetHit.HitID = 5010, 3, 1600
	runOps(t, &a, &d,
		cns.Controller{Type: "TargetState", Parameters: map[string]string{"value": "1620"}},
		cns.Controller{Type: "VarSet", Parameters: map[string]string{"var(1)": "Target(1600),StateNo"}},
		cns.Controller{Type: "VarSet", Parameters: map[string]string{"var(2)": "Target(1600),Time"}},
		cns.Controller{Type: "VarSet", Parameters: map[string]string{"var(3)": "Target(1600),PrevStateNo"}},
	)
	if a.Vars[1] != 1620 || a.Vars[2] != 0 || a.Vars[3] != 5010 {
		t.Errorf("state %d time %d previous %d, want 1620, 0, 5010", a.Vars[1], a.Vars[2], a.Vars[3])
	}
}

// TargetBind only sets where the target is held, and the target is placed once
// the binder has acted (setBindToId, bindPos; updateBinding at the end of
// actionRun, char.go:8604-8616, 10198-10260, 12736-12743): a BindToTarget
// after it in the same tick moves the binder to where the target stands and
// holds the target there instead (targetBind from bindToTarget, char.go:8651-
// 8656). Recorded in Felicia (Special.st state 1610) against Kung Fu Man, from
// tick 531: her TargetBind pos = 30,0 and BindToTarget pos = 5,-20 in a row
// left both where they were, the engine moved both 25 and 20 a tick.
func TestTargetBind_ABindToTargetAfterItHoldsTheTargetWhereItWasInsteadOfAt30(t *testing.T) {
	a, d := boundPair()
	runOps(t, &a, &d,
		cns.Controller{Type: "TargetBind", Parameters: map[string]string{"pos": "30, 0"}},
		cns.Controller{Type: "BindToTarget", Parameters: map[string]string{"pos": "5, -20", "time": "1"}},
	)
	if a.Position.X != 45 || a.Position.Y != 20 {
		t.Errorf("binder at %v, want 45,20 (the target's 50, less 5 in its facing; 20 up)", a.Position)
	}
	if d.Position.X != 50 || d.Position.Y != 0 {
		t.Errorf("target at %v, want 50,0: held 5 ahead and 20 below the binder, where it stood", d.Position)
	}
}

// A TargetDrop after a TargetBind of the batch, and a TargetBind of time 0,
// bind nothing: the drop clears the bind (targetDrop, char.go:8808-8838,
// gethitBindClear) and a time of 0 resets it (setBindTime, char.go:10192-10196).
func TestTargetBind_ADropAfterItAndATimeOfZeroBindNothing(t *testing.T) {
	for name, ctrls := range map[string][]cns.Controller{
		"a drop after the bind": {
			{Type: "TargetBind", Parameters: map[string]string{"pos": "30, 0"}},
			{Type: "TargetDrop"},
		},
		"a time of 0": {{Type: "TargetBind", Parameters: map[string]string{"pos": "30, 0", "time": "0"}}},
	} {
		a, d := boundPair()
		a.Velocity.X = 4
		runOps(t, &a, &d, ctrls...)
		if d.Position.X != 50 || d.Velocity.X != 0 || d.GetHit.Bind.Time != 0 {
			t.Errorf("%s: target at x %v with velocity %v, bound for %d; want 50, 0, 0", name, d.Position.X, d.Velocity.X, d.GetHit.Bind.Time)
		}
	}
}

// BindToTarget binds the target too, so it takes the binder's velocity
// (bindToTarget, char.go:8644-8647; updateBinding, 10246-10257).
func TestBindToTarget_TheTargetTakesTheBindersVelocity(t *testing.T) {
	a, d := boundPair()
	a.Velocity.X = 3
	runOps(t, &a, &d, cns.Controller{Type: "BindToTarget", Parameters: map[string]string{"pos": "5, -20", "time": "1"}})
	if d.Velocity.X != 3 {
		t.Errorf("the target's velocity is %v, want the binder's 3", d.Velocity.X)
	}
}

// The binder is clamped to the screen at the end of its action, before the
// target is placed from it (xScreenBound, char.go:12728, then updateBinding,
// 12736-12743): at the right edge (100) a binder that moved 20 from 99 holds
// its target 10 ahead of 100, not of 119.
func TestTick_ABoundTargetIsPlacedFromTheBinderClampedToTheScreen(t *testing.T) {
	binder := FighterProgram{States: map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{
		ctrlWith("PosAdd", "1", map[string]string{"x": "20"}),
		ctrlWith("TargetBind", "1", map[string]string{"pos": "10, 0"}),
	}}}, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}}}
	state, progs, rts := projMatch(t, binder, 150)
	progs[1] = hurtProgramWith(ctrlWith("ScreenBound", "1", map[string]string{"value": "0"}))
	rt2, err := progs[1].NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt2
	rts[0].Context.Position.X, state.Fighters[0].Position.X = 99, 99
	rts[0].Context.Targets, rts[1].Context.MoveType = []evaluator.TargetRef{{Slot: 1}}, 'H'
	res, err := Tick(*state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60, Screen: [2]float64{-100, 100}})
	if err != nil {
		t.Fatal(err)
	}
	if x := res.Fighters[match.SideP1].Context.Position.X; x != 100 {
		t.Fatalf("the binder is at %v, want 100 (clamped)", x)
	}
	if x := res.Fighters[match.SideP2].Context.Position.X; x != 110 {
		t.Errorf("the target is at %v, want 110 (10 from the clamped binder)", x)
	}
}

// TargetLifeAdd without kill takes what leaves 1 life, and receivedDmg counts that
// loss, not the value asked (computeDamage limits it to life - 1, char.go:8910-8914,
// then lifeAdd adds min(life, loss), 8953-8955).
func TestTargetLifeAdd_WithoutKill_CountsTheLifeTakenInReceivedDamage(t *testing.T) {
	a, d := boundPair()
	d.Health = 30
	runOps(t, &a, &d, cns.Controller{Type: "TargetLifeAdd", Parameters: map[string]string{"value": "-50", "kill": "0"}})
	if d.Health != 1 || d.ReceivedDamage != 29 {
		t.Errorf("life %d received damage %d, want 1 and 29", d.Health, d.ReceivedDamage)
	}
}

// TargetLifeAdd takes the red life too, default.lifetoredlifemul (0.75) of the life it
// took, unless redlife = 0; TargetRedLifeAdd moves only the red life (char.go:8652-8727).
func TestTargetLifeAdd_TakesTheRedLifeUnlessRedLifeIsZero(t *testing.T) {
	cases := []struct {
		name        string
		ctrl        cns.Controller
		wantLife    int
		wantRedLife int
	}{
		{"by default", cns.Controller{Type: "TargetLifeAdd", Parameters: map[string]string{"value": "-40", "absolute": "1"}}, 960, 970},
		{"redlife = 0", cns.Controller{Type: "TargetLifeAdd", Parameters: map[string]string{"value": "-40", "absolute": "1", "redlife": "0"}}, 960, 1000},
		{"TargetRedLifeAdd", cns.Controller{Type: "TargetRedLifeAdd", Parameters: map[string]string{"value": "-25", "absolute": "1"}}, 1000, 1000},
	}
	for _, c := range cases {
		a, d := boundPair()
		d.Health, d.LifeMax, d.RedLife = 1000, 1000, 1000
		runOps(t, &a, &d, c.ctrl)
		if d.Health != c.wantLife || d.RedLife != c.wantRedLife {
			t.Errorf("%s: life %d red life %d, want %d and %d", c.name, d.Health, d.RedLife, c.wantLife, c.wantRedLife)
		}
	}
	a, d := boundPair()
	d.Health, d.LifeMax, d.RedLife = 600, 1000, 900
	runOps(t, &a, &d, cns.Controller{Type: "TargetRedLifeAdd", Parameters: map[string]string{"value": "-25", "absolute": "1"}})
	if d.RedLife != 875 {
		t.Errorf("TargetRedLifeAdd -25 on 900: %d, want 875", d.RedLife)
	}
}

// TargetLifeAdd that heals raises the red life too, noredlifedamage or not; TargetRedLifeAdd divides
// by the final defence, DefenceMulSet's included (char.go:8660-8671, 8719-8727, 8897).
func TestTargetLifeAdd_AHealRaisesTheRedLifeAndTargetRedLifeAddUsesTheFinalDefence(t *testing.T) {
	a, d := boundPair()
	d.Health, d.LifeMax, d.RedLife = 500, 1000, 600
	_ = d.Asserted.Set("noredlifedamage", true)
	runOps(t, &a, &d, cns.Controller{Type: "TargetLifeAdd", Parameters: map[string]string{"value": "100", "absolute": "1"}})
	if d.Health != 600 || d.RedLife != 675 {
		t.Errorf("heal: life %d red life %d, want 600 and 675 (0.75 of the 100 healed, noredlifedamage ignored)", d.Health, d.RedLife)
	}
	a, d = boundPair()
	d.Health, d.LifeMax, d.RedLife = 500, 1000, 600
	d.CustomDefence = 2
	runOps(t, &a, &d, cns.Controller{Type: "TargetRedLifeAdd", Parameters: map[string]string{"value": "100"}})
	if d.RedLife != 650 {
		t.Errorf("TargetRedLifeAdd 100 against a defence of 2: red life %d, want 650", d.RedLife)
	}
}

// TargetLifeAdd scales its value like a damage: divided by the final defence (DefenceMulSet's
// included) and rounded, 1 at least for a loss, kept within the life max (char.go:8660, 8897, 8917).
func TestTargetLifeAdd_ScalesByTheFinalDefenceAndRounds(t *testing.T) {
	for _, c := range []struct {
		name   string
		params map[string]string
		life   int
		want   int
	}{
		{"-10 against a defence of 3", map[string]string{"value": "-10"}, 500, 497},
		{"a loss under 1 is 1", map[string]string{"value": "-1"}, 500, 499},
		{"absolute ignores the defence", map[string]string{"value": "-10", "absolute": "1"}, 500, 490},
		{"a heal is divided too and kept within the max", map[string]string{"value": "30"}, 995, 1000},
		{"no kill leaves one life", map[string]string{"value": "-9000", "kill": "0"}, 500, 1},
	} {
		a, d := boundPair()
		d.Health, d.LifeMax, d.RedLife, d.CustomDefence = c.life, 1000, c.life, 3
		runOps(t, &a, &d, cns.Controller{Type: "TargetLifeAdd", Parameters: c.params})
		if d.Health != c.want {
			t.Errorf("%s: life %d, want %d", c.name, d.Health, c.want)
		}
	}
}

// A target held in a hit pause that a TargetState sends to a state has its number changed at once
// and its header (animation, velocity) run when it next acts (stateChange1 and stateChange2,
// char.go:6802-6853, 6943-6989). Scan 2 p08: the target kept its velocity through 41 ticks of pause.
func TestTick_ATargetStateOnATargetInAHitPauseEntersTheHeaderLater(t *testing.T) {
	states := map[int]cns.StateDef{
		0:   {Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{ctrlWith("TargetState", "Time = 0", map[string]string{"value": "500"})}},
		500: {Number: 500, Type: cns.StateTypeStanding, Anim: 600},
	}
	prog := FighterProgram{States: states, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}, {Number: 600, Frames: []air.Frame{{Time: -1}}}}}
	state, progs, rts := projMatch(t, prog, 20)
	rts[0].Context.Targets, rts[1].Context.MoveType = []evaluator.TargetRef{{Slot: 1}}, 'H'
	rts[1].HitPause = 5
	_, all := runProj(t, state, progs, rts, 1)
	d := all[0].Fighters[match.SideP2].Context
	if d.StateNo != 500 || !d.StateEntryPending {
		t.Errorf("target in hit pause: state %d, entry pending %v, want state 500 not yet entered", d.StateNo, d.StateEntryPending)
	}
	rts[1].HitPause = 0
	_, all = runProj(t, state, progs, rts, 1)
	d = all[0].Fighters[match.SideP2].Context
	if d.StateNo != 500 || d.StateEntryPending {
		t.Errorf("target not in hit pause: state %d, entry pending %v, want state 500 entered", d.StateNo, d.StateEntryPending)
	}
}

// TargetLifeAdd without kill leaves the target one life, and heals one with none to 1 when the owner of
// its state is a MUGEN character (computeDamage, char.go:8909-8914).
func TestTargetLifeAdd_WithoutKillOnATargetWithNoLife(t *testing.T) {
	for _, ikemen := range []bool{false, true} {
		a, d := boundPair()
		d.Health, d.LifeMax, d.RedLife = 0, 1000, 0
		d.IkemenChar = ikemen
		runOps(t, &a, &d, cns.Controller{Type: "TargetLifeAdd", Parameters: map[string]string{"value": "-10", "absolute": "1", "kill": "0"}})
		want := 1
		if ikemen {
			want = 0
		}
		if d.Health != want {
			t.Errorf("Ikemen state owner %v: life %d, want %d", ikemen, d.Health, want)
		}
	}
}

// A TargetLifeAdd of 0 does nothing: computeDamage returns 0 at once (char.go:8892), so a dead target
// is not healed to 1 by the MUGEN-owner rule.
func TestTargetLifeAdd_OfZeroLeavesADeadTarget(t *testing.T) {
	a, d := boundPair()
	d.Health, d.LifeMax, d.RedLife = 0, 1000, 0
	runOps(t, &a, &d, cns.Controller{Type: "TargetLifeAdd", Parameters: map[string]string{"value": "0", "absolute": "1", "kill": "0"}})
	if d.Health != 0 {
		t.Errorf("life %d, want 0", d.Health)
	}
}

// TargetDrop keeps the targets of the hit id excludeid and, with keepone, picks one of them at random --
// a draw even when only one is left -- where every other drops (targetDrop, char.go:8820-8858): Fire
// Ken's state 1530 drops "all but 1530" and keeps its victim held.
func TestTick_TargetDropKeepsTheTargetOfTheExcludedHitIDAndDrawsOnce(t *testing.T) {
	for _, c := range []struct {
		name      string
		params    map[string]string
		hitID     int
		keeps     bool
		wantDrawn bool
	}{
		{"its hit id, keepone", map[string]string{"excludeid": "1530", "keepone": "1"}, 1530, true, true},
		{"its hit id, keepone defaults to 1", map[string]string{"excludeid": "1530"}, 1530, true, true},
		{"its hit id, no keepone", map[string]string{"excludeid": "1530", "keepone": "0"}, 1530, true, false},
		{"another hit id", map[string]string{"excludeid": "1530", "keepone": "1"}, 7, false, false},
		{"no excludeid drops all", map[string]string{"keepone": "1"}, 1530, false, false},
	} {
		prog := FighterProgram{States: map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{ctrlWith("TargetDrop", "Time = 0", c.params)}}}}
		state, progs, rts := projMatch(t, prog, 20)
		state.RandSeed = 4242
		rts[0].Context.Targets, rts[1].Context.MoveType = []evaluator.TargetRef{{Slot: 1}}, 'H'
		rts[1].Context.GetHit.HitID = c.hitID
		res, _ := runProj(t, state, progs, rts, 1)
		if got := len(res.Fighters[match.SideP1].Context.Targets) > 0; got != c.keeps {
			t.Errorf("%s: HasTarget %v, want %v", c.name, got, c.keeps)
		}
		if drawn := res.State.RandSeed != 4242; drawn != c.wantDrawn {
			t.Errorf("%s: random drawn %v, want %v", c.name, drawn, c.wantDrawn)
		}
	}
}

// Target controllers act on the targets with their id and index: a hit id that is not the target's, or
// an index past the first, leaves it alone (getTarget, char.go:8561-8586).
func TestTick_TargetControllersChooseTheirTargetByIDAndIndex(t *testing.T) {
	for _, c := range []struct {
		name   string
		params map[string]string
		want   bool
	}{
		{"no id", map[string]string{"value": "500"}, true},
		{"its id", map[string]string{"value": "500", "id": "7"}, true},
		{"another id", map[string]string{"value": "500", "id": "8"}, false},
		{"index 0", map[string]string{"value": "500", "index": "0"}, true},
		{"index 1", map[string]string{"value": "500", "index": "1"}, false},
	} {
		states := map[int]cns.StateDef{
			0:   {Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{ctrlWith("TargetState", "Time = 0", c.params)}},
			500: {Number: 500, Type: cns.StateTypeStanding},
		}
		state, progs, rts := projMatch(t, FighterProgram{States: states}, 20)
		rts[0].Context.Targets, rts[1].Context.MoveType = []evaluator.TargetRef{{Slot: 1}}, 'H'
		rts[1].Context.GetHit.HitID = 7
		res, _ := runProj(t, state, progs, rts, 1)
		if got := res.Fighters[match.SideP2].Context.StateNo == 500; got != c.want {
			t.Errorf("%s: target sent %v, want %v", c.name, got, c.want)
		}
	}
}

// char.go:8830-8855, 8116: a TargetDrop frees a target from its bind whoever of those that hold it bound it. Slot 0
// binds slot 1 for 50 ticks, slot 2 drops it at tick 4; so does a TargetDrop that excludes another hit id.
func TestTickTeams_ATargetDropFreesATargetAnotherFighterBound(t *testing.T) {
	for _, exclude := range []string{"-1", "77"} {
		m := newTeamMatch(t, simul2v2, map[int]teamSlot{
			0: {timedHitProgram("Time = 0", nil, ctrlWith("TargetBind", "Time = 1", map[string]string{"time": "50", "pos": "60, 0"})), at(0, match.FacingRight)},
			1: {hurtProgram(), at(20, match.FacingLeft)},
			2: {timedHitProgram("Time = 0", nil, ctrlWith("TargetDrop", "Time = 4", map[string]string{"excludeid": exclude})), at(-10, match.FacingRight)},
			3: {hurtProgram(), at(900, match.FacingLeft)},
		})
		m.Programs[1].States[5000] = cns.StateDef{Number: 5000, Type: cns.StateTypeStanding, MoveType: "H"}
		for tick, want := range []bool{false, true, true, true, false, false} {
			tickTeams(t, m, tick+1, noInput)
			if got := m.Runtimes[1].Context.GetHit.Bind.Held; got != want {
				t.Errorf("excludeid %s, tick %d: slot 1 bound %v, want %v", exclude, tick+1, got, want)
			}
		}
	}
}

// HitAdd (v1.0.0, char.go:7521-7553) gives its hits to the first target or, for a fighter without a target, to the
// players of the other side that are being hit, and to the combo of its own side.
func TestHitAdd_CountsForTheHitsReceivedAndForTheCombo(t *testing.T) {
	hitAdd := cns.Controller{Type: "HitAdd", Parameters: map[string]string{"value": "2"}}
	for _, tt := range []struct {
		name             string
		target           bool
		moveType         byte
		received         int
		wants, wantCombo int
	}{
		{name: "a target", target: true, moveType: 'H', received: 1, wants: 3, wantCombo: 2},
		{name: "no target, an enemy in a hit state", moveType: 'H', wants: 2, wantCombo: 2},
		{name: "no target, an enemy hit before", moveType: 'I', received: 1, wants: 3, wantCombo: 2},
		{name: "no target, an enemy never hit", moveType: 'I'},
	} {
		a, d := boundPair()
		if !tt.target {
			a.Targets, d.TargetedBy = nil, nil
		}
		d.MoveType, d.ReceivedHits, d.Side = tt.moveType, tt.received, match.SideP2
		a.P2 = d.Snapshot()
		runOps(t, &a, &d, hitAdd)
		if d.ReceivedHits != tt.wants || a.ComboCount != tt.wantCombo || a.P2.ReceivedHits != tt.wants {
			t.Errorf("%s: received %d (read as %d), combo %d, want %d and %d", tt.name, d.ReceivedHits, a.P2.ReceivedHits, a.ComboCount, tt.wants, tt.wantCombo)
		}
	}
}

// A Target* controller changes the target where it stands, as v1.0.0's do on the *Char: the runtime of
// the match has the change while the turn lasts, and the attacker reads it in its copies of the target.
func TestTargetVelSet_ChangesTheTargetAtOnceInTheTurn(t *testing.T) {
	a, d := boundPair()
	a.P2Slot = 1
	a.P2 = snapshotOf(d.FighterState, &d)
	var runtimes [match.MaxPlayers]FighterRuntime
	runtimes[0] = FighterRuntime{Context: a}
	runtimes[1].Context = d
	hooks := &turnHooks{}
	ctx := &runtimes[0].Context
	hooks.forTurn(&runtimes, 0, FighterProgram{}, 0, 0, ctx)
	hooks.lendTargets(&runtimes[0], &runtimes)
	if _, err := statemachine.ApplyController(cns.Controller{Type: "TargetVelSet", Parameters: map[string]string{"x": "4", "y": "-6"}}, ctx, nil); err != nil {
		t.Fatal(err)
	}
	if got := runtimes[1].Context.Velocity; got.X != -4 || got.Y != 6 {
		t.Errorf("the target of the match has velocity %v in the turn, want -4,6", got)
	}
	if got := ctx.P2.Velocity; got.X != -4 || got.Y != 6 {
		t.Errorf("the attacker reads %v of its target, want -4,6", got)
	}
}

// A helper that is a target of another player's turn is changed in the list of helpers of its player, and what the
// attacker reads of it is shown too.
func TestTargetVelSet_ChangesAHelperOfAnotherPlayerWhereItStands(t *testing.T) {
	var runtimes [match.MaxPlayers]FighterRuntime
	runtimes[0].Context.Targets = []evaluator.TargetRef{{Slot: 1, Serial: 7}}
	runtimes[0].Context.Facing = match.FacingRight
	runtimes[0].Context.P2Slot = 1
	helper := Helper{Serial: 7}
	helper.Context.IsHelper, helper.Context.HelperSerial = true, 7
	helper.Context.Facing = match.FacingRight
	runtimes[1].Helpers = []Helper{helper}
	runtimes[0].Context.P2.Helpers = []evaluator.Opponent{snapshotOf(helper.Context.FighterState, &helper.Context)}
	runtimes[0].Context.P2.Helpers[0].HelperSerial = 7
	hooks := &turnHooks{}
	ctx := &runtimes[0].Context
	hooks.forTurn(&runtimes, 0, FighterProgram{}, 0, 0, ctx)
	hooks.lendTargets(&runtimes[0], &runtimes)
	if _, err := statemachine.ApplyController(cns.Controller{Type: "TargetVelSet", Parameters: map[string]string{"x": "4"}}, ctx, nil); err != nil {
		t.Fatal(err)
	}
	if got := runtimes[1].Helpers[0].Context.Velocity.X; got != 4 {
		t.Errorf("the helper in its player's list has x velocity %v in the turn, want 4", got)
	}
	if got := ctx.P2.Helpers[0].Velocity.X; got != 4 {
		t.Errorf("the attacker reads x velocity %v of the helper, want 4", got)
	}
	hooks.endTurn(ctx)
	hooks.endTargets(&match.TeamState{}, &runtimes)
	if len(hooks.targets) != 0 {
		t.Errorf("%d targets are still held once the turn is over", len(hooks.targets))
	}
}
