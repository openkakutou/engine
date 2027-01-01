package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// reversedAttacker is the attacker after the ReversalDef of params reverses its HitDef, prepare having
// changed it before; the attacker's space is of ratio 0.5 when wide.
func reversedAttacker(t *testing.T, params map[string]string, wide bool, prepare func(*evaluator.Context)) evaluator.Context {
	t.Helper()
	_, att := reversedWithPrepare(t, params, wide, prepare, nil)
	return att
}

// reversedWithPrepare is the reverser and the attacker after the reversal, with the reverser's HitDef as setReversalDef and
// reverserPrepare left it, its states given to it.
func reversedWithPrepare(t *testing.T, params map[string]string, wide bool, prepare func(*evaluator.Context), reverserPrepare func(*evaluator.Context)) (reverser, attacker evaluator.Context) {
	t.Helper()
	attr, err := evaluator.ParseAttr("SA, NA", false)
	if err != nil {
		t.Fatal(err)
	}
	hitAttr, err := evaluator.ParseAttr("S, NA", true)
	if err != nil {
		t.Fatal(err)
	}
	frame := air.Frame{Time: -1, Clsn1: []air.ClsnBox{{Left: -10, Top: -60, Right: 80, Bottom: 0}}}
	prog := FighterProgram{States: idleStates(), Animations: []air.Animation{{Number: 0, Frames: []air.Frame{frame}}}}
	attackerProg := prog
	if wide {
		attackerProg.Constants, err = evaluator.ParseConstantFilesAt(640, 480)
		if err != nil {
			t.Fatal(err)
		}
	}
	var runtimes [match.MaxPlayers]FighterRuntime
	runtimes[0], err = prog.NewRuntime(match.FighterState{Facing: match.FacingRight, Health: 1000})
	if err != nil {
		t.Fatal(err)
	}
	runtimes[1], err = attackerProg.NewRuntime(match.FighterState{Side: match.SideP2, Position: match.Position{X: 20}, Facing: match.FacingLeft, Health: 1000})
	if err != nil {
		t.Fatal(err)
	}
	setReversalDef(&runtimes[0].Context, attr, params)
	if reverserPrepare != nil {
		reverserPrepare(&runtimes[0].Context)
	}
	att := &runtimes[1]
	att.hitActive = true
	att.Context.MoveType = 'A'
	setHitDef(&att.Context, hitAttr, nil)
	if prepare != nil {
		prepare(&att.Context)
	}
	single := match.Team{Mode: match.TeamSingle, Size: 1}
	state, err := match.NewTeamState(1, 0, [2]match.Team{single, single}, runtimes[0].Context.FighterState, att.Context.FighterState)
	if err != nil {
		t.Fatal(err)
	}
	programs := [match.MaxPlayers]FighterProgram{prog, attackerProg}
	frames := [match.MaxPlayers]air.Frame{frame, frame}
	var sounds [match.MaxPlayers][]evaluator.SoundEvent
	phase := hitPhase{state: state, programs: &programs, runtimes: &runtimes, frames: &frames, sounds: &sounds, hitLists: &hitLists{}}
	phase.reverse(phase.char(evaluator.TargetRef{}), phase.char(evaluator.TargetRef{Slot: 1}))
	if att.Context.MoveReversedTime != 1 {
		t.Fatal("the attacker was not reversed")
	}
	return runtimes[0].Context, att.Context
}

// v1.0.0, char.go:13571-13616: the reversed attacker reads, of the hits it took before, their damage, hits and
// falls (selectiveReset, 1138-1195), and of the ReversalDef its id, its attr and its fall; there is no
// knock-back, no hit time and nothing of the older hit's.
func TestReverse_TheAttackerHasTheGetHitVariablesOfTheReversalDef(t *testing.T) {
	c := reversedAttacker(t, map[string]string{
		"attr": "S, NT", "id": "42", "fall": "1", "fall.xvelocity": "3", "fall.yvelocity": "-6", "fall.recover": "0",
		"fall.recovertime": "20", "fall.damage": "70", "fall.kill": "0", "fall.animtype": "Up", "down.recover": "0", "down.recovertime": "11",
		"fall.envshake.time": "8", "fall.envshake.ampl": "-5", "fall.envshake.freq": "90", "fall.envshake.phase": "30",
	}, false, func(ctx *evaluator.Context) {
		ctx.GetHit = evaluator.GetHit{
			Active: true, Guarded: true, HitTime: 9, HitShakeTime: 4, SlideTime: 5, CtrlTime: 6, Xvel: 7, Yvel: 8, Yaccel: 2, Type: 1, GroundType: 1, AirType: 2,
			Damage: 33, HitCount: 3, FallCount: 2, FallTime: 12, XOff: 1.5, HitID: 7, StrikerSlot: 3, ByProjectile: true,
		}
	})
	attr, err := evaluator.ParseAttr("S, NT", true)
	if err != nil {
		t.Fatal(err)
	}
	want := evaluator.GetHit{
		Active: true, HitTime: -1, Yaccel: 0.35, Attr: attr, HitID: 42, HasStriker: true, TeamSide: 2,
		Fall: true, AnimType: 4, FallXvel: 3, HasFallXvel: true, FallYvel: -6, FallRecoverTime: 20, FallDamage: 70, DownRecoverTime: 11,
		FallEnvShake: evaluator.EnvShake{Time: 8, Freq: 90, Ampl: -5, Phase: 30, PhaseWritten: true},
		Damage:       33, HitCount: 3, FallCount: 2, XOff: 1.5,
	}
	if c.GetHit != want {
		t.Errorf("get-hit variables\n%+v, want\n%+v", c.GetHit, want)
	}
}

// The fall flag is air.fall's in the air and fall's on the ground, and stays when it was set
// (char.go:13582-13592).
func TestReverse_TheFallFlagOfTheAttacker(t *testing.T) {
	for _, tc := range []struct {
		name   string
		params map[string]string
		state  byte
		falls  bool
		want   bool
	}{
		{"fall, on the ground", map[string]string{"fall": "1", "air.fall": "0"}, 'S', false, true},
		{"fall, in the air", map[string]string{"fall": "1", "air.fall": "0"}, 'A', false, false},
		{"air.fall, in the air", map[string]string{"air.fall": "1"}, 'A', false, true},
		{"air.fall, on the ground", map[string]string{"air.fall": "1"}, 'S', false, false},
		{"already falling", map[string]string{}, 'S', true, true},
	} {
		c := reversedAttacker(t, tc.params, false, func(ctx *evaluator.Context) {
			ctx.StateType, ctx.GetHit.Fall = tc.state, tc.falls
		})
		if c.GetHit.Fall != tc.want {
			t.Errorf("%s: fall %v, want %v", tc.name, c.GetHit.Fall, tc.want)
		}
	}
}

// The lengths of the fall are in the attacker's space (scaleratio, char.go:13562, 13596-13606), and a
// down.recovertime not written is the attacker's liedown.time (13610-13614).
func TestReverse_TheFallIsInTheAttackersSpace(t *testing.T) {
	c := reversedAttacker(t, map[string]string{"fall.xvelocity": "3", "fall.yvelocity": "-6", "fall.envshake.time": "8", "fall.envshake.ampl": "-5"}, true, nil)
	g := c.GetHit
	if g.FallXvel != 6 || g.FallYvel != -12 || g.FallEnvShake.Ampl != -10 {
		t.Errorf("fall velocity %v, %v and shake %v, want 6, -12 and -10", g.FallXvel, g.FallYvel, g.FallEnvShake.Ampl)
	}
	if want := c.Consts.Lookup("data.liedown.time").Int(); g.DownRecoverTime != want {
		t.Errorf("down recover time %d, want %d", g.DownRecoverTime, want)
	}
}

// Sent into the reverser's states (p2stateno), the attacker is in their space before the fall is given (the change
// of localscl of stateChange1, v1.0.0, char.go:10969-10976, before scaleratio, 13556): its lengths are the
// ReversalDef's own.
func TestReverse_TheFallOfAnAttackerSentIntoAStateIsInThatSpace(t *testing.T) {
	c := reversedAttacker(t, map[string]string{"p2stateno": "0", "fall.xvelocity": "3", "fall.yvelocity": "-6", "fall.envshake.time": "8", "fall.envshake.ampl": "-5"}, true, nil)
	g := c.GetHit
	if c.Scl() != 1 {
		t.Fatalf("space %v, want the reverser's, 1", c.Scl())
	}
	if g.FallXvel != 3 || g.FallYvel != -6 || g.FallEnvShake.Ampl != -5 || g.Yaccel != 0.35 {
		t.Errorf("fall velocity %v, %v, shake %v, yaccel %v, want 3, -6, -5 and 0.35", g.FallXvel, g.FallYvel, g.FallEnvShake.Ampl, g.Yaccel)
	}
}
