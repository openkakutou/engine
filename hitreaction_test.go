package engine

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// parseStatesFiles parses the given testdata .cns files in order into one
// state map; a later file's StateDef replaces an earlier one's of the same
// number.
func parseStatesFiles(t *testing.T, names ...string) map[int]cns.StateDef {
	t.Helper()
	out := make(map[int]cns.StateDef)
	for _, name := range names {
		f, err := os.Open(filepath.Join("testdata", name))
		if err != nil {
			t.Fatalf("open %s: %v", name, err)
		}
		states, err := cns.Parse(f)
		f.Close()
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		for _, s := range states {
			out[s.Number] = s
		}
	}
	return out
}

func loadFighterAnimations(t *testing.T) []air.Animation {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", "fighter.air"))
	if err != nil {
		t.Fatalf("open fighter.air: %v", err)
	}
	defer f.Close()
	anims, err := air.Parse(f)
	if err != nil {
		t.Fatalf("parse fighter.air: %v", err)
	}
	// A state's anim the character lacks changes nothing (char.go:5013-5016): the get-hit
	// states of these tests have theirs.
	for _, n := range []int{5000, 5010, 5020} {
		anims = append(anims, air.Animation{Number: n, Frames: []air.Frame{{Time: -1}}})
	}
	return anims
}

func combatHit(defender match.Side) combat.HitResult {
	return combat.HitResult{Hit: true, Defender: defender}
}

// countVarSet is a controller incrementing var(slot) on every tick it runs:
// the observable proof that a fighter's controllers ran (or did not).
func countVarSet(slot string) cns.Controller {
	return cns.Controller{
		Type:       "VarSet",
		Parameters: map[string]string{"v": slot, "value": "var(" + slot + ") + 1"},
	}
}

func withCounter(def cns.StateDef, slot string) cns.StateDef {
	def.Controllers = append([]cns.Controller{countVarSet(slot)}, def.Controllers...)
	return def
}

// hitScenario is P1 (in the real kfm state 200, its HitDef firing at Time 0,
// moving right at 3/tick) overlapping P2 (idle in state 0), so the hit lands
// on the very first Tick.
type hitScenario struct {
	t        *testing.T
	state    match.MatchState
	programs [2]FighterProgram
	runtimes [2]FighterRuntime
	tick     int
	last     TickResult
	in       [2]input.TickInput // fed to every step
}

func newHitScenario(t *testing.T, tweak func(attacker, defender map[int]cns.StateDef)) *hitScenario {
	t.Helper()
	attacker := parseStatesFiles(t, "fighter.cns", "kfm_hitdef.cns")
	defender := parseStatesFiles(t, "fighter.cns", "common1_gethit.cns")
	attacker[200] = withCounter(attacker[200], "0")
	defender[0] = withCounter(defender[0], "1")
	defender[5000] = withCounter(defender[5000], "1")
	if tweak != nil {
		tweak(attacker, defender)
	}
	anims := loadFighterAnimations(t)

	p1 := match.FighterState{Side: match.SideP1, Facing: match.FacingRight, Health: 1000, StateNo: 200, Position: match.Position{X: 0}, Velocity: match.Velocity{X: 3}}
	p2 := match.FighterState{Side: match.SideP2, Facing: match.FacingLeft, Health: 1000, Position: match.Position{X: 5}}
	ms, err := match.NewMatchState(1, 1000, p1, p2)
	if err != nil {
		t.Fatalf("NewMatchState: %v", err)
	}
	programs := [2]FighterProgram{match.SideP1: {States: attacker, Animations: anims}, match.SideP2: {States: defender, Animations: anims}}
	r1, err := programs[match.SideP1].NewRuntime(p1)
	if err != nil {
		t.Fatalf("NewRuntime(p1): %v", err)
	}
	r2, err := programs[match.SideP2].NewRuntime(p2)
	if err != nil {
		t.Fatalf("NewRuntime(p2): %v", err)
	}
	return &hitScenario{
		t:        t,
		state:    *ms,
		programs: programs,
		runtimes: [2]FighterRuntime{match.SideP1: r1, match.SideP2: r2},
	}
}

func (s *hitScenario) step() TickResult {
	s.t.Helper()
	s.tick++
	res, err := Tick(s.state, s.programs, s.runtimes, s.in, TickConfig{Bounds: testBounds(), Tick: s.tick, ComboWindow: 60})
	if err != nil {
		s.t.Fatalf("Tick %d: %v", s.tick, err)
	}
	s.state, s.runtimes, s.last = res.State, res.Fighters, res
	return res
}

func (s *hitScenario) ctx(side match.Side) evaluator.Context { return s.runtimes[side].Context }

func withPausetime(v string) func(a, d map[int]cns.StateDef) {
	return func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "pausetime", v)
	}
}

func setHitDefParam(states map[int]cns.StateDef, key, value string) {
	def := states[200]
	ctrls := make([]cns.Controller, len(def.Controllers))
	copy(ctrls, def.Controllers)
	for i := range ctrls {
		if ctrls[i].Type == "HitDef" {
			params := make(map[string]string, len(ctrls[i].Parameters))
			for k, v := range ctrls[i].Parameters {
				params[k] = v
			}
			if value == "" {
				delete(params, key)
			} else {
				params[key] = value
			}
			ctrls[i].Parameters = params
		}
	}
	def.Controllers = ctrls
	states[200] = def
}

// The attacker freezes for pausetime[0]; the defender shakes for pausetime[1]
// without freezing: its get-hit state runs and its Time advances (hitPause() is
// hitPauseTime only, char.go:9510, which the hit sets to 0 for the fighter hit,
// char.go:13141; the shake counts down in actionRun, char.go:12644-12650).
func TestTick_LandedHit_FreezesTheAttackerForTheKfmPauseTime_HoldingTimeAnimTimePositionAndControllers(t *testing.T) {
	s := newHitScenario(t, nil)

	s.step() // tick 1: the hit lands (pausetime = 8, 8)
	attackerX := s.state.Fighter(match.SideP1).Position.X
	if attackerX != 3 {
		t.Fatalf("landing tick: P1 X = %v, want 3 (physics still runs on the landing tick)", attackerX)
	}
	if got := s.ctx(match.SideP1).Vars[0]; got != 1 {
		t.Fatalf("landing tick: attacker var(0) = %d, want 1", got)
	}
	attackerTime, attackerAnimTime := s.ctx(match.SideP1).Time, s.ctx(match.SideP1).AnimElapsed
	defenderCounter := s.ctx(match.SideP2).Vars[1] // 1: its state-0 counter ran before the hit landed

	// Ticks 2..9 are the 8 frozen ticks of the attacker and the 8 shaking
	// ticks of the defender, whose state 5000 starts at tick 2.
	for tick := 2; tick <= 9; tick++ {
		s.step()
		a, d := s.ctx(match.SideP1), s.ctx(match.SideP2)
		if a.Vars[0] != 1 || d.Vars[1] != defenderCounter+tick-1 {
			t.Fatalf("tick %d: attacker var(0)=%d defender var(1)=%d, want 1 and %d (the attacker's controllers do not run frozen, the defender's do)", tick, a.Vars[0], d.Vars[1], defenderCounter+tick-1)
		}
		if a.Time != attackerTime || a.AnimElapsed != attackerAnimTime {
			t.Fatalf("tick %d: attacker Time/AnimTime = %d/%d, want held at %d/%d", tick, a.Time, a.AnimElapsed, attackerTime, attackerAnimTime)
		}
		if d.Time != tick-1 || d.AnimElapsed != tick-1 || d.StateNo != 5000 {
			t.Fatalf("tick %d: defender StateNo/Time/AnimTime = %d/%d/%d, want 5000/%d/%d (running)", tick, d.StateNo, d.Time, d.AnimElapsed, tick-1, tick-1)
		}
		if x := s.state.Fighter(match.SideP1).Position.X; x != attackerX {
			t.Fatalf("tick %d: attacker X = %v, want held at %v (physics skipped)", tick, x, attackerX)
		}
	}

	// Tick 10 is the first unfrozen tick of the attacker.
	s.step()
	if got := s.ctx(match.SideP1).Vars[0]; got != 2 {
		t.Errorf("tick 10: attacker var(0) = %d, want 2 (controllers run again)", got)
	}
	// The velocity 3 left the stand friction once (0.85, char.go:10121-10127)
	// before the freeze.
	if want := attackerX + float64(float32(3)*float32(0.85)); s.state.Fighter(match.SideP1).Position.X != want {
		t.Errorf("tick 10: attacker X = %v, want %v (physics runs again)", s.state.Fighter(match.SideP1).Position.X, want)
	}
	if got := s.ctx(match.SideP2).Vars[1]; got != defenderCounter+9 {
		t.Errorf("tick 10: defender var(1) = %d, want %d (5000's counter ran on each of the 8 shaking ticks and on tick 10 before its ChangeState)", got, defenderCounter+9)
	}
	if got := s.ctx(match.SideP2).StateNo; got != 5001 {
		t.Errorf("tick 10: defender StateNo = %d, want 5001 (HitShakeOver on the first tick after the shake)", got)
	}
}

// The attacker's pause and the defender's shake last each its own time; the
// defender's state 5000 runs through its shake (char.go:12644-12650).
func TestTick_LandedHit_PausesTheAttackerAndShakesTheDefenderEachForItsOwnTime(t *testing.T) {
	s := newHitScenario(t, withPausetime("3, 6"))

	s.step() // tick 1: hit lands
	for tick := 2; tick <= 4; tick++ {
		s.step()
		if got := s.ctx(match.SideP1).Vars[0]; got != 1 {
			t.Fatalf("tick %d: attacker var(0) = %d, want 1 (frozen 3 ticks)", tick, got)
		}
	}
	s.step() // tick 5
	if got := s.ctx(match.SideP1).Vars[0]; got != 2 {
		t.Errorf("tick 5: attacker var(0) = %d, want 2 (attacker's pause is 3 ticks, not the defender's 6)", got)
	}
	if got := s.ctx(match.SideP2).StateNo; got != 5000 {
		t.Errorf("tick 5: defender StateNo = %d, want still 5000 (shaking 6 ticks)", got)
	}
	s.step() // tick 6
	s.step() // tick 7: last frozen tick for the defender
	if got := s.ctx(match.SideP2).StateNo; got != 5000 {
		t.Errorf("tick 7: defender StateNo = %d, want still 5000", got)
	}
	if got := s.ctx(match.SideP2).Vars[1]; got != 7 {
		t.Errorf("tick 7: defender var(1) = %d, want 7 (the pre-hit tick and the 6 shaking ticks ran)", got)
	}
	s.step() // tick 8
	if got := s.ctx(match.SideP2).StateNo; got != 5001 {
		t.Errorf("tick 8: defender StateNo = %d, want 5001", got)
	}
}

// An attacker of a Mugen before 1.0 (Aino's mugenversion 04,14,2002 reads 0.5)
// freezes one tick less than its pausetime: the hit pause is pausetime plus 1
// only for an Ikemen GO character or one of Mugen 1.x (hpFix, char.go:14266,
// 14348). The recorded match of Aino has its contact counter grow again on the
// 10th tick after a hit of pausetime 10, where kfm's grows on the 11th.
func TestTick_LandedHit_FreezesAWinMugenAttackerOneTickLess(t *testing.T) {
	cases := []struct {
		name       string
		version    [2]int
		ikemen     bool
		wantFrozen int
	}{
		{"Mugen 1.0", [2]int{1, 0}, false, 3},
		{"WinMugen", [2]int{0, 5}, false, 2},
		{"Ikemen GO character without mugenversion", [2]int{0, 5}, true, 3},
	}
	for _, c := range cases {
		s := newHitScenario(t, withPausetime("3, 6"))
		s.runtimes[match.SideP1].Context.MugenVersion = c.version
		s.runtimes[match.SideP1].Context.IkemenChar = c.ikemen
		s.step() // tick 1: the hit lands
		for tick := 2; tick <= 1+c.wantFrozen; tick++ {
			s.step()
			if got := s.ctx(match.SideP1).Vars[0]; got != 1 {
				t.Fatalf("%s tick %d: attacker var(0) = %d, want 1 (frozen %d ticks)", c.name, tick, got, c.wantFrozen)
			}
		}
		s.step()
		if got := s.ctx(match.SideP1).Vars[0]; got != 2 {
			t.Errorf("%s tick %d: attacker var(0) = %d, want 2 (unfrozen after %d ticks)", c.name, c.wantFrozen+2, got, c.wantFrozen)
		}
	}
}

// The get-hit state is chosen on the landing tick (the number and the control
// change then, char.go:13131-13197) and entered, its animation set, on the next
// (stateChange2, char.go:6704-6706). The attacker is a MUGEN character, so the
// hit time is one more than ground.hittime or air.hittime (char.go:11811-11813).
func TestTick_LandedHit_ChoosesTheGetHitStateMatchingTheDefendersStanceOnTheLandingTick(t *testing.T) {
	cases := []struct {
		name        string
		stateType   cns.StateType
		wantState   int
		wantHitTime int
		// wantPrev is the state the defender left: 0, or 12 for a crouching one
		// that is not holding down (its own crouch-to-stand, before the hit).
		wantPrev int
	}{
		{"standing defender goes to 5000 with ground.hittime", cns.StateTypeStanding, 5000, 12, 0},
		{"crouching defender goes to 5010 with ground.hittime", cns.StateTypeCrouching, 5010, 12, 12},
		{"airborne defender goes to 5020 with air.hittime", cns.StateTypeAir, 5020, 16, 0},
		{"lowercase type = s is standing", cns.StateType("s"), 5000, 12, 0},
		{"lowercase type = c is crouching", cns.StateType("c"), 5010, 12, 12},
		{"lowercase type = a is airborne, with air.hittime", cns.StateType("a"), 5020, 16, 0},
		{"omitted type line defaults to standing (MUGEN: omitted = S)", cns.StateType(""), 5000, 12, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
				def := d[0]
				def.Type = c.stateType
				def.Ctrl = true
				d[0] = def
			})
			animBefore := s.ctx(match.SideP2).Anim
			s.step()
			d := s.ctx(match.SideP2)
			if d.StateNo != c.wantState {
				t.Errorf("defender StateNo = %d, want %d", d.StateNo, c.wantState)
			}
			if got := s.state.Fighter(match.SideP2).StateNo; got != c.wantState {
				t.Errorf("MatchState defender StateNo = %d, want %d", got, c.wantState)
			}
			if d.Time != 0 || d.PrevStateNo != c.wantPrev || d.Anim != animBefore {
				t.Errorf("defender Time/PrevStateNo/Anim = %d/%d/%d, want 0, the state it left (%d) and its animation %d (not entered yet)", d.Time, d.PrevStateNo, d.Anim, c.wantPrev, animBefore)
			}
			if d.Ctrl {
				t.Errorf("defender Ctrl = true, want false (get-hit StateDef has no ctrl)")
			}
			if d.GetHit.HitTime != c.wantHitTime {
				t.Errorf("GetHit.HitTime = %d, want %d", d.GetHit.HitTime, c.wantHitTime)
			}
			s.step()
			d = s.ctx(match.SideP2)
			if d.Anim != c.wantState || d.Time != 1 || d.AnimElapsed != 1 {
				t.Errorf("next tick: defender Anim/Time/AnimTime = %d/%d/%d, want %d/1/1 (state entered, its StateDef anim)", d.Anim, d.Time, d.AnimElapsed, c.wantState)
			}
		})
	}
}

func TestTick_LandedHit_RecordsTheKfmGetHitVars(t *testing.T) {
	s := newHitScenario(t, nil)
	s.step()
	want := evaluator.GetHit{Active: true, HitShakeTime: 8, HitTime: 12, SlideTime: 5, AnimType: 0, GroundType: 1, AirType: 1, Type: 1,
		Yaccel: 0.35, FallYvel: -4.5, FallEnvShake: evaluator.EnvShake{Freq: 60, Ampl: -4}, FallKill: true, DownRecoverTime: 60, DownRecover: true, FallRecover: true, FallRecoverTime: 4, CtrlTime: 11,
		HitCount: 1, Damage: 23, Attr: sNA(t), HasStriker: true, TeamSide: 2} // P1's HitDef: ghv.teamside 0, plus 2
	if got := s.ctx(match.SideP2).GetHit; got != want {
		t.Errorf("defender GetHit = %+v, want %+v", got, want)
	}
}

func TestTick_GetHitState_ReturnsToStandingOnceHitOver_AfterGroundHitTimePlusOneUnfrozenTicks(t *testing.T) {
	s := newHitScenario(t, nil)
	s.step() // tick 1: lands
	for tick := 2; tick <= 9; tick++ {
		s.step() // frozen
	}
	// ground.hittime = 11: hittime counts 11,10,...,0 on unfrozen ticks
	// 10..21 (it reads 0 while still "not over"), and is -1 (HitOver) at the
	// start of tick 22.
	for tick := 10; tick <= 21; tick++ {
		s.step()
		if got := s.ctx(match.SideP2).StateNo; got != 5001 {
			t.Fatalf("tick %d: defender StateNo = %d, want 5001", tick, got)
		}
	}
	s.step() // tick 22
	d := s.ctx(match.SideP2)
	if d.StateNo != 0 {
		t.Errorf("tick 22: defender StateNo = %d, want 0 (HitOver)", d.StateNo)
	}
	if !d.Ctrl {
		t.Errorf("tick 22: defender Ctrl = false, want true (state 0 declares ctrl = 1)")
	}
	if d.GetHit.HitTime != -1 {
		t.Errorf("tick 22: GetHit.HitTime = %d, want -1 (the countdown stops at -1)", d.GetHit.HitTime)
	}
	s.step()
	if got := s.ctx(match.SideP2).GetHit.HitTime; got != -1 {
		t.Errorf("tick 23: GetHit.HitTime = %d, want it to stay -1", got)
	}
}

func TestTick_LandedHit_WithNoHitDefParameters_UsesTheDocumentedDefaults(t *testing.T) {
	strip := func(a, d map[int]cns.StateDef) {
		for _, k := range []string{"pausetime", "ground.hittime", "ground.slidetime", "air.hittime", "animtype", "ground.type", "air.type"} {
			setHitDefParam(a, k, "")
		}
	}
	s := newHitScenario(t, strip)
	s.step()
	want := evaluator.GetHit{Active: true, HitShakeTime: 0, HitTime: 0, SlideTime: 0, AnimType: 0, GroundType: 1, AirType: 1, Type: 1,
		Yaccel: 0.35, FallYvel: -4.5, FallEnvShake: evaluator.EnvShake{Freq: 60, Ampl: -4}, FallKill: true, DownRecoverTime: 60, DownRecover: true, FallRecover: true, FallRecoverTime: 4,
		HitCount: 1, Damage: 23, Attr: sNA(t), HasStriker: true, TeamSide: 2}
	if got := s.ctx(match.SideP2).GetHit; got != want {
		t.Errorf("defender GetHit = %+v, want %+v", got, want)
	}
	s.step()
	if got := s.ctx(match.SideP1).Vars[0]; got != 2 {
		t.Errorf("tick 2: attacker var(0) = %d, want 2 (pausetime default 0 = no freeze)", got)
	}
	if got := s.ctx(match.SideP2).StateNo; got != 5001 {
		t.Errorf("tick 2: defender StateNo = %d, want 5001 (no shake)", got)
	}

	air := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		strip(a, d)
		def := d[0]
		def.Type = cns.StateTypeAir
		d[0] = def
	})
	air.step()
	// air.hittime defaults to 20, and a MUGEN attacker's hit lasts one tick
	// more (char.go:11811-11813).
	if got := air.ctx(match.SideP2).GetHit.HitTime; got != 21 {
		t.Errorf("airborne defender default hittime = %d, want 21 (air.hittime default 20, plus one)", got)
	}
}

// bytecode.go:8631-8650: a HitDef's parameters are evaluated when it runs,
// in the attacker's context (item 065).
func TestTick_LandedHit_ExpressionHitDefValuesAreEvaluatedWhenItRuns(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "pausetime", "var(0), 8")
		setHitDefParam(a, "ground.hittime", "11 + 1")
		setHitDefParam(a, "damage", "floor(10 * 2.5), 3")
	})
	s.step()
	got := s.ctx(match.SideP2).GetHit
	if got.HitShakeTime != 8 || got.HitTime != 13 {
		t.Errorf("GetHit = %+v, want HitShakeTime 8 and HitTime 13 (11 + 1, plus one for a MUGEN attacker, char.go:11811-11813)", got)
	}
	s.step()
	if life := s.state.Fighters[match.SideP2].Health; life != 1000-25 {
		t.Errorf("defender life = %d, want 975 (floor(10 * 2.5), taken in its next action, char.go:12612-12617)", life)
	}
	if v := s.ctx(match.SideP1).Vars[0]; v != 1 {
		t.Errorf("attacker var(0) = %d, want 1 (pausetime var(0) = 1 when the HitDef ran: frozen on tick 2)", v)
	}
}

// A defender whose get-hit state is empty or missing shakes without freezing:
// the state it enters (5000 without one, 5080 for a lying fighter, 5020 for any
// other stance, char.go:13174-13200) runs nothing. A defender whose first state is of type U keeps the type S the
// character starts with, so the other stance is tested with an airborne one.
func TestTick_LandedHit_WithoutTheGetHitState_ShakesTheDefenderAndDoesNotFail(t *testing.T) {
	cases := []struct {
		name      string
		stateType cns.StateType
		drop      bool
		want      int
	}{
		{"character with no 5000 state", cns.StateTypeStanding, true, 5000},
		{"liedown defender", cns.StateTypeLiedown, false, 5080},
		{"airborne defender", cns.StateTypeAir, false, 5020},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
				def := d[0]
				def.Type = c.stateType
				d[0] = def
				if c.drop {
					delete(d, 5000)
				}
				// D lets the HitDef hit a lying defender (char.go:11100-11103).
				setHitDefParam(a, "hitflag", "MAFD")
			})
			s.step()
			d := s.ctx(match.SideP2)
			// Without the state the defender enters it empty, as Ikemen GO
			// (char.go:6639-6647).
			want := c.want
			if d.StateNo != want || !d.GetHit.Active || d.GetHit.HitShakeTime != 8 {
				t.Fatalf("defender StateNo=%d GetHit=%+v, want state %d with the get-hit vars applied", d.StateNo, d.GetHit, want)
			}
			counter := d.Vars[1]
			for tick := 2; tick <= 10; tick++ {
				s.step()
				// The shake does not freeze it (hitPause() is hitPauseTime
				// only, char.go:9510): the empty state it entered runs nothing.
				if got := s.ctx(match.SideP2).Vars[1]; got != counter {
					t.Fatalf("tick %d: defender var(1) = %d, want %d", tick, got, counter)
				}
			}
		})
	}
}

// ticksAllocs measures Tick's allocations per call on the same inputs.
func ticksAllocs(s *hitScenario) float64 {
	tick := 1
	return testing.AllocsPerRun(100, func() {
		cfg := TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60}
		if _, err := Tick(s.state, s.programs, s.runtimes, [2]input.TickInput{}, cfg); err != nil {
			s.t.Fatalf("Tick: %v", err)
		}
		tick++
	})
}

// A target hit again adds nothing to the lists of who holds whom.
func TestApplyHitReaction_AllocatesNothingOnALandedHit(t *testing.T) {
	s := newHitScenario(t, nil)
	s.runtimes[match.SideP1].Context.Targets = []evaluator.TargetRef{{Slot: 1}}
	s.runtimes[match.SideP2].Context.TargetedBy = []evaluator.TargetedBy{{Juggle: 15}}
	params := combat.ParseHitDef(s.programs[match.SideP1].States[200].Controllers[len(s.programs[match.SideP1].States[200].Controllers)-1].Parameters)
	hit := combatHit(match.SideP2)
	var progs [match.MaxPlayers]FighterProgram
	copy(progs[:], s.programs[:])
	teamState := teamStateOf(s.state)
	var rts [match.MaxPlayers]FighterRuntime // kept by Tick (tickMemory)
	allocs := testing.AllocsPerRun(100, func() {
		clear(rts[:])
		copy(rts[:], s.runtimes[:])
		applyHitReaction(&teamState, &progs, &rts, striker{slot: int(match.SideP1), rt: &rts[match.SideP1]}, hitGetter{ref: evaluator.TargetRef{Slot: 1}, rt: &rts[1]}, params, hit, false)
	})
	if allocs != 0 {
		t.Errorf("applyHitReaction allocated %v times on a landed hit, want 0", allocs)
	}
	clear(rts[:])
	copy(rts[:], s.runtimes[:])
	applyHitReaction(&teamState, &progs, &rts, striker{slot: int(match.SideP1), rt: &rts[match.SideP1]}, hitGetter{ref: evaluator.TargetRef{Slot: 1}, rt: &rts[1]}, params, hit, false)
	if rts[match.SideP2].Context.StateNo != 5000 {
		t.Fatalf("test setup: the measured call did not enter the get-hit state (StateNo %d)", rts[match.SideP2].Context.StateNo)
	}
}

func TestTick_FrozenTicks_AddNoAllocationBeyondAnIdleTick(t *testing.T) {
	frozen := newHitScenario(t, nil)
	frozen.step() // the hit lands; the runtimes now held are both frozen

	// The idle baseline: the same fighters, but P2 out of range so nothing
	// lands and nobody is frozen. Its allocations are input.Step's
	// per-fighter maps plus whatever the controllers cost.
	idle := newHitScenario(t, nil)
	idle.state.Fighters[match.SideP2].Position.X = 500
	idle.step()
	if idle.ctx(match.SideP2).GetHit.Active || idle.runtimes[match.SideP1].HitPause != 0 {
		t.Fatalf("test setup: the idle scenario's hit landed")
	}

	frozenAllocs, idleAllocs := ticksAllocs(frozen), ticksAllocs(idle)
	if frozenAllocs > idleAllocs {
		t.Errorf("frozen tick allocated %v times, idle tick %v: freezing must add nothing", frozenAllocs, idleAllocs)
	}
}

func TestTick_AHitDefThatFiresWithoutLanding_FreezesNobodyAndChangesNoState(t *testing.T) {
	s := newHitScenario(t, nil)
	s.state.Fighters[match.SideP2].Position.X = 500 // far out of the attack's reach

	s.step() // tick 1: P1's HitDef fires at Time 0, but reaches nothing
	if got := s.runtimes[match.SideP1].HitPause; got != 0 {
		t.Errorf("attacker HitPause = %d, want 0 (nothing landed)", got)
	}
	// Nothing is recorded but the idle reset of the down recover time to the
	// character's data.liedown.time, 60 (char.go:12681), and the gravity a fighter
	// never hit starts with (char.go:1216, 3903), as well as the fall.yvelocity (v1.0.0, char.go:1141).
	if got := s.ctx(match.SideP2).GetHit; got != (evaluator.GetHit{DownRecoverTime: 60, Yaccel: 0.35, FallYvel: -4.5, HitID: -1, HitTime: -1}) {
		t.Errorf("defender GetHit = %+v, want only the down recover time 60, the yaccel 0.35, the fall.yvelocity -4.5, no hit id and a hit time of -1", got)
	}
	if a, d := s.ctx(match.SideP1).StateNo, s.ctx(match.SideP2).StateNo; a != 200 || d != 0 {
		t.Errorf("StateNo attacker/defender = %d/%d, want 200/0 (unchanged)", a, d)
	}
	s.step() // tick 2: every controller runs again
	if got := s.ctx(match.SideP1).Vars[0]; got != 2 {
		t.Errorf("tick 2: attacker var(0) = %d, want 2 (controllers ran)", got)
	}
	if got := s.ctx(match.SideP2).Vars[1]; got != 2 {
		t.Errorf("tick 2: defender var(1) = %d, want 2 (controllers ran)", got)
	}
}

// The frozen fighter is the attacker: the defender's shake freezes nothing
// (char.go:9510, 13141).
func TestTick_InputKeepsBeingReadWhileFrozen_AndTheComboSurvivesTheFreeze(t *testing.T) {
	s := newHitScenario(t, nil)
	s.programs[match.SideP1].Commands = cmd.CommandFile{
		Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1},
		Commands: []cmd.Command{{Name: "atk", Input: "a"}},
	}
	s.step() // tick 1: the hit lands
	if got := s.runtimes[match.SideP1].Combo.Count; got != 1 {
		t.Fatalf("after the landing tick: combo count = %d, want 1", got)
	}

	s.in[match.SideP1] = input.TickInput{Buttons: map[string]bool{"a": true}}
	s.step() // tick 2: frozen, the button is held
	if s.ctx(match.SideP1).Vars[0] != 1 {
		t.Fatalf("tick 2: attacker controllers ran while frozen")
	}
	if !s.ctx(match.SideP1).ActiveCommands["atk"] {
		t.Errorf("tick 2 (frozen): command atk not active, want it recognised from the held button")
	}
	s.in[match.SideP1] = input.TickInput{}
	s.step() // tick 3: frozen, released
	s.step() // tick 4: frozen, the buffer is not used up in the pause (input.go:2557-2559)
	if !s.ctx(match.SideP1).ActiveCommands["atk"] {
		t.Errorf("tick 4 (frozen): command atk lapsed in the pause, want it kept until the pause is over")
	}
	if got := s.runtimes[match.SideP1].Combo.Count; got != 1 {
		t.Errorf("combo count after frozen ticks = %d, want 1 (freeze must not reset it)", got)
	}
}

func TestTick_GroundSlideTime_DrivesAGetHitStateControllerThroughGetHitVar(t *testing.T) {
	// common1_gethit.cns state 5001 sets var(5) once Time >= GetHitVar(slidetime),
	// as Ikemen's IkSys_GetHitKnockedBack applies its velocity multiplier.
	for _, slide := range []string{"5", "2"} {
		t.Run("ground.slidetime = "+slide, func(t *testing.T) {
			want, _ := strconv.Atoi(slide)
			s := newHitScenario(t, func(a, d map[int]cns.StateDef) { setHitDefParam(a, "ground.slidetime", slide) })
			s.step() // tick 1: lands
			for tick := 2; tick <= 10; tick++ {
				s.step() // frozen (2..9), then the 5000 -> 5001 change on tick 10
			}
			// 5001's controllers first run on tick 10, the change tick, with
			// Time = 0 (item 064), so the marker is set on the tick where
			// Time = slidetime.
			for n := 1; n <= want+1; n++ {
				s.step() // tick 10 + n sees Time = n
				flipped := s.ctx(match.SideP2).Vars[5] == 1
				if flipped != (n >= want) {
					t.Fatalf("Time %d (slidetime %d): marker var(5) set = %v, want %v", n, want, flipped, n >= want)
				}
			}
		})
	}
}

// Both fighters are in state 200 and land a HitDef the same tick, with
// different pause times (tradeScenario). Each is the other's defender: it gets
// its own shake and get-hit state, and no hit pause, a fighter that is hit
// having its hitPauseTime set to 0 (char.go:13141), whichever hit landed
// first.
func TestTick_Trade_EachFighterShakesForItsOwnTimeAndNeitherIsPaused(t *testing.T) {
	s := tradeScenario(t, "3, 6", "7, 2")
	s.step()
	p1, p2 := s.runtimes[match.SideP1], s.runtimes[match.SideP2]
	if p1.HitPause != 0 || p1.Context.GetHit.HitShakeTime != 2 || p1.Context.StateNo != 5000 {
		t.Errorf("P1 HitPause/HitShakeTime/StateNo = %d/%d/%d, want 0/2/5000", p1.HitPause, p1.Context.GetHit.HitShakeTime, p1.Context.StateNo)
	}
	if p2.HitPause != 0 || p2.Context.GetHit.HitShakeTime != 6 || p2.Context.StateNo != 5000 {
		t.Errorf("P2 HitPause/HitShakeTime/StateNo = %d/%d/%d, want 0/6/5000", p2.HitPause, p2.Context.GetHit.HitShakeTime, p2.Context.StateNo)
	}
}

func TestTick_LandedHit_WithKfmTwoValueDamage_TakesTheHitDamageOffTheDefender(t *testing.T) {
	s := newHitScenario(t, nil) // kfm_hitdef.cns: "damage = 23, 0"

	s.step()
	res := s.step() // the damage is taken in the defender's next action (char.go:12612-12617)

	if got := res.State.Fighter(match.SideP2).Health; got != 1000-23 {
		t.Fatalf("defender health = %d, want %d (kfm HitDef damage = 23, 0)", got, 1000-23)
	}
}

// char.go:11100-11103: a HitDef whose hitflag lacks A cannot hit a fighter
// in the air; with A it does.
func TestTick_HitFlagDecidesWhoCanBeHit(t *testing.T) {
	for flag, wantHit := range map[string]bool{"M": false, "MA": true} {
		s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
			def := d[0]
			def.Type = cns.StateTypeAir
			d[0] = def
			setHitDefParam(a, "hitflag", flag)
		})
		s.step()
		if hit := s.ctx(match.SideP2).GetHit.Active; hit != wantHit {
			t.Errorf("hitflag %s on an airborne defender: hit %v, want %v", flag, hit, wantHit)
		}
	}
}

// char.go:11540-11600 and 13205-13212: a HitOverride matching the hit sends
// the defender to its own state instead of 5000. That state is not a hit
// state (13205-13211 only changes the state number), and the damage is taken
// only in a hit state (char.go:12612-12614), so the caught hit costs no life;
// an attack the HitOverride does not match is a plain hit into 5000.
func TestTick_HitOverrideCatchesTheHit(t *testing.T) {
	for attr, want := range map[string]struct{ state, life int }{"SCA, AA": {777, 1000}, "SCA, AP": {5000, 977}} {
		s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
			def := d[0]
			def.Controllers = append([]cns.Controller{{Type: "HitOverride", Triggers: []string{"1"}, Parameters: map[string]string{"attr": attr, "stateno": "777", "time": "-1"}}}, def.Controllers...)
			d[0] = def
			d[777] = cns.StateDef{Number: 777, Type: cns.StateTypeStanding}
		})
		s.step()
		d := s.ctx(match.SideP2)
		if d.StateNo != want.state {
			t.Errorf("HitOverride %s: defender state %d, want %d", attr, d.StateNo, want.state)
		}
		s.step() // the damage is taken in the defender's next action
		if life := s.state.Fighters[match.SideP2].Health; life != want.life {
			t.Errorf("HitOverride %s: defender life %d, want %d", attr, life, want.life)
		}
	}
}

// A hit from behind swaps the low and high hit types (GetHitVar(groundtype) and
// (airtype) read 2 for 1 and 1 for 2), the trip type staying: Ikemen GO flips
// them when the fighter hit and the attacker face the same way (char.go:12178-12184).
func TestTick_LandedHit_FromBehind_SwapsLowAndHighHitTypes(t *testing.T) {
	cases := []struct {
		name        string
		defender    match.Facing
		ground, air string
		wantGround  int
		wantAir     int
	}{
		{"low from behind becomes high", match.FacingRight, "Low", "Low", 1, 1},
		{"high from behind becomes low", match.FacingRight, "High", "High", 2, 2},
		{"trip from behind stays trip", match.FacingRight, "Trip", "Trip", 3, 3},
		{"low from the front stays low", match.FacingLeft, "Low", "Low", 2, 2},
		{"air type alone is swapped", match.FacingRight, "High", "Low", 2, 1},
	}
	for _, c := range cases {
		s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
			setHitDefParam(a, "ground.type", c.ground)
			setHitDefParam(a, "air.type", c.air)
		})
		s.state.Fighters[match.SideP2].Facing = c.defender
		s.runtimes[match.SideP2].Context.Facing = c.defender
		s.runtimes[match.SideP2].Context.Ctrl = false // a fighter with control would turn toward the attacker first
		s.step()
		got := s.ctx(match.SideP2).GetHit
		if got.GroundType != c.wantGround || got.AirType != c.wantAir {
			t.Errorf("%s: groundtype %d airtype %d, want %d and %d", c.name, got.GroundType, got.AirType, c.wantGround, c.wantAir)
		}
	}
}

// A fall without a vertical speed gets -0.001 of the attacker's space, as its other speeds are (v1.0.0,
// char.go:11166-11169; the match ash-xiii-moves-2, tick 1982, whose attacker is 854 wide).
func TestGetHitFor_TheLeastFallIsInTheAttackersSpace(t *testing.T) {
	params := combat.ParseHitDef(map[string]string{"fall": "1", "ground.velocity": "-5, 0"})
	defender := evaluator.Context{StateType: 'S'}
	if got := getHitFor(params, &defender, true, match.FacingRight, 0.5, 1).Yvel; !approx(got, -0.0005) {
		t.Errorf("yvel = %v, want -0.0005", got)
	}
}
