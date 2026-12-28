package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// char.go:11684-11931: the HitDef's speeds and accelerations are in the
// attacker's space, the defender's get-hit variables in its own: times
// attacker.localscl / defender.localscl. A 320-wide attacker (1) against a
// 640-wide defender (0.5) doubles them: ground velocity x -4 facing right gives
// 4 -> 8, y -6 -> -12, yaccel 0.5 -> 1, fall.yvelocity -4.5 -> -9,
// fall.xvelocity -1.5 -> -3.
func TestGetHitFor_AttackerOf320AgainstDefenderOf640_DoublesTheSpeeds(t *testing.T) {
	params := combat.HitDefParams{GroundVelocityX: -4, GroundVelocityY: -6, YAccel: 0.5, FallYVelocity: -4.5, FallXVelocity: -1.5, HasFallXVelocity: true}
	defender := &evaluator.Context{StateType: 'S'}
	g := getHitFor(params, defender, false, match.FacingRight, 1, 0.5)
	if g.Xvel != 8 || g.Yvel != -12 || g.Yaccel != 1 || g.FallYvel != -9 || g.FallXvel != -3 {
		t.Errorf("get hit = xvel %v yvel %v yaccel %v fall yvel %v fall xvel %v, want 8 -12 1 -9 -3", g.Xvel, g.Yvel, g.Yaccel, g.FallYvel, g.FallXvel)
	}
}

// The same hit from an attacker of 640 (0.5) on a defender of 320 (1) halves
// them, in the air too.
func TestGetHitFor_AttackerOf640AgainstDefenderOf320_HalvesTheSpeeds(t *testing.T) {
	params := combat.HitDefParams{AirVelocityX: -4, AirVelocityY: -6}
	defender := &evaluator.Context{StateType: 'A'}
	g := getHitFor(params, defender, false, match.FacingRight, 0.5, 1)
	if g.Xvel != 2 || g.Yvel != -3 {
		t.Errorf("get hit = xvel %v yvel %v, want 2 -3", g.Xvel, g.Yvel)
	}
}

// A guarded hit: guard.velocity -6 from a 640 attacker onto a 320 defender, 3.
func TestGuardReaction_AttackerOf640AgainstDefenderOf320_HalvesTheGuardVelocity(t *testing.T) {
	ctx := &evaluator.Context{StateType: 'S'}
	guardReaction(ctx, FighterProgram{}, combat.HitDefParams{GuardVelocityX: -6, GuardHitTime: 10, GuardSlideTime: 10, GuardCtrlTime: 10}, match.FacingRight, false, 0.5, 1)
	if ctx.GetHit.Xvel != 3 {
		t.Errorf("guard xvel = %v, want 3", ctx.GetHit.Xvel)
	}
}

// char.go:11343-11375: a spark on a defender of 640 (localscl 0.5) at x 100 facing
// left, hit by an attacker of 320 facing right with sparkxy 10,-20: the defender's
// front edge is 32 * -1 = -32 own = -16 common, its position 50 common, so
// 50 - 16 - 10 = 24 in the attacker's space; y is the attacker's 0 + 20.
func TestHitSpark_AttackerOf320OnDefenderOf640_IsPlacedInTheCommonSpace(t *testing.T) {
	wide, err := evaluator.ParseConstantFilesAt(640, 480)
	if err != nil {
		t.Fatal(err)
	}
	attacker := &evaluator.Context{FighterState: match.FighterState{Facing: match.FacingRight}}
	defender := &evaluator.Context{FighterState: match.FighterState{Position: match.Position{X: 100}, Facing: match.FacingLeft}, Consts: wide}
	event := hitSpark(attacker, defender, map[string]string{"sparkxy": "10,-20"}, false, false)
	var x, y float64
	for _, p := range event.Params {
		switch p.Name {
		case "x":
			x = p.Values[0]
		case "y":
			y = p.Values[0]
		}
	}
	if x != 24 || y != 20 {
		t.Errorf("spark at %v, %v, want 24, 20", x, y)
	}
}

// Sent into a state of the attacker (p2stateno), the fighter hit is in its space before the get-hit variables are
// given (v1.0.0, char.go:10969-10976, before scaleratio, 11053): the shake of its fall and the move a snap asks
// for are in the attacker's lengths.
func TestTick_AHitThatSendsIntoAState_GivesItsLengthsInThatSpace(t *testing.T) {
	attacker := timedHitProgram("Time = 0", map[string]string{"p2stateno": "0", "snap": "30, 0", "fall.envshake.time": "8", "fall.envshake.ampl": "-5"})
	wide, err := evaluator.ParseConstantFilesAt(640, 480)
	if err != nil {
		t.Fatal(err)
	}
	victim := pushProgram()
	victim.Constants = wide
	state, progs, rts := projMatch(t, attacker, 20)
	state.Fighters[1].Position.X = 40 // 20 in the common space
	progs[1] = victim
	rts[1], err = victim.NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	res, _ := runProj(t, state, progs, rts, 1)
	c := res.Fighters[1].Context
	if c.Scl() != 1 || !c.InOpponentStates {
		t.Fatalf("space %v, in the attacker's states %v: the hit did not send it there", c.Scl(), c.InOpponentStates)
	}
	if got := c.GetHit.FallEnvShake.Ampl; got != -5 {
		t.Errorf("fall shake %v, want -5", got)
	}
	if want := 30 - c.Position.X; c.GetHit.XOff != want {
		t.Errorf("snap moves it by %v, want %v", c.GetHit.XOff, want)
	}
}

// Without a guard.hittime a guard holds for the ground.hittime; in v1.0.0 for the ground.slidetime when the attacker
// is a MUGEN character (char.go:878-884), whose guard slides for the ground.slidetime either way.
func TestSetGuardTimes_TheDefaults(t *testing.T) {
	const unwritten = -1
	for _, tc := range []struct {
		name                   string
		attacker               evaluator.Context
		hitTime, slideTime     int
		wantHitTime, wantSlide int
	}{
		{"MUGEN attacker", evaluator.Context{}, unwritten, unwritten, 12, 7},
		{"MUGEN attacker, v1.0.0's bugs", evaluator.Context{Ikemen100Bugs: true}, unwritten, unwritten, 7, 7},
		{"MUGEN attacker, slidetime written", evaluator.Context{}, unwritten, 3, 12, 3},
		{"MUGEN attacker, hittime written", evaluator.Context{}, 20, unwritten, 20, unwritten},
		{"Ikemen GO attacker", evaluator.Context{IkemenChar: true}, unwritten, unwritten, 12, unwritten},
		{"Ikemen GO attacker, v1.0.0's bugs", evaluator.Context{IkemenChar: true, Ikemen100Bugs: true}, unwritten, unwritten, 12, unwritten},
	} {
		t.Run(tc.name, func(t *testing.T) {
			params := combat.HitDefParams{GuardHitTime: tc.hitTime, GuardSlideTime: tc.slideTime, GroundSlideTime: 7, GroundHitTime: 12}
			setGuardTimes(&params, &tc.attacker)
			if params.GuardHitTime != tc.wantHitTime || params.GuardSlideTime != tc.wantSlide {
				t.Errorf("guard.hittime %d, guard.slidetime %d; want %d, %d (-1: the guard.hittime)", params.GuardHitTime, params.GuardSlideTime, tc.wantHitTime, tc.wantSlide)
			}
		})
	}
}
