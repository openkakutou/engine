package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/statemachine"
)

// boundPair is an attacker at x 0 facing right with the defender, hit, as
// its target at x 50 facing left.
func boundPair() (attacker, defender evaluator.Context) {
	attacker.HasTarget, attacker.Facing = true, match.FacingRight
	defender.MoveType, defender.Facing = 'H', match.FacingLeft
	defender.Position = match.Position{X: 50, Y: 0}
	return attacker, defender
}

func runOps(t *testing.T, attacker, defender *evaluator.Context, ctrls ...cns.Controller) {
	t.Helper()
	for _, c := range ctrls {
		if _, err := statemachine.ApplyController(c, attacker, nil); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := applyTargetOps(attacker, defender, FighterProgram{}, 0); err != nil {
		t.Fatal(err)
	}
}

// char.go:8618-8650: BindToTarget moves the fighter to its target plus pos,
// x toward the target's facing, and binds the target for time.
func TestBindToTarget_MovesTheFighterToItsTarget(t *testing.T) {
	a, d := boundPair()
	runOps(t, &a, &d, cns.Controller{Type: "BindToTarget", Parameters: map[string]string{"pos": "20, -10", "time": "5"}})
	if a.Position.X != 30 || a.Position.Y != 10 {
		t.Errorf("fighter at %v, want 30,10 (50 - 20 toward the target's left facing; 10 up)", a.Position)
	}
	if d.GetHit.BindTime != 5 || d.Position.X != 50 {
		t.Errorf("target bound %d at %v, want 5 ticks where it stands", d.GetHit.BindTime, d.Position)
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
	if d.GetHit.BindTime != 1 {
		t.Errorf("default time %d, want 1", d.GetHit.BindTime)
	}
}

func TestBindToTarget_NoTargetDoesNothing(t *testing.T) {
	a, d := boundPair()
	a.HasTarget = false
	runOps(t, &a, &d, cns.Controller{Type: "BindToTarget", Parameters: map[string]string{"pos": "20, 0"}})
	if a.Position.X != 0 || d.GetHit.BindTime != 0 {
		t.Errorf("without a target: fighter %v, bind %d", a.Position, d.GetHit.BindTime)
	}
}

func TestTargetBind_PutsTheTargetBeforeTheFighter(t *testing.T) {
	a, d := boundPair()
	runOps(t, &a, &d, cns.Controller{Type: "TargetBind", Parameters: map[string]string{"pos": "30, -20", "time": "3"}})
	if d.Position.X != 30 || d.Position.Y != 20 || d.GetHit.BindTime != 3 {
		t.Errorf("target at %v bound %d, want 30,20 for 3", d.Position, d.GetHit.BindTime)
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

// The target's own state entry comes after the binder's copy in Ikemen GO (its
// stateChange2 at the target's turn): a header velset the new state writes
// wins, an axis it leaves alone keeps the copy. Kira's throw sends its target
// into state 1441, velset = 0,0, in the tick it binds it: the target stays
// still in it that tick.
func TestTargetBind_AfterATargetStateWhoseHeaderSetsTheVelocity_LeavesTheTargetItsVelocity(t *testing.T) {
	a, d := boundPair()
	a.Velocity = match.Velocity{X: 2, Y: 11.12}
	prog := FighterProgram{States: map[int]cns.StateDef{
		1441: {Number: 1441, Type: cns.StateTypeAir, MoveType: "H", Written: map[string]string{"velset": "0,0"}},
	}}
	for _, c := range []cns.Controller{
		{Type: "TargetState", Parameters: map[string]string{"value": "1441"}},
		{Type: "TargetBind", Parameters: map[string]string{"pos": "30, -20"}},
	} {
		if _, err := statemachine.ApplyController(c, &a, nil); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := applyTargetOps(&a, &d, prog, 0); err != nil {
		t.Fatal(err)
	}
	if d.StateNo != 1441 || d.Velocity.X != 0 || d.Velocity.Y != 0 {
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
