package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// lifeless is a two against two whose P2 has no life, its program asserting flags at each tick when some are given.
func lifeless(t *testing.T, flag string) *TeamMatch {
	t.Helper()
	prog := hurtProgram()
	if flag != "" {
		prog = hurtProgramWith(ctrlWith("AssertSpecial", "1", map[string]string{"flag": flag}))
	}
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {hurtProgram(), at(0, match.FacingRight)}, 1: {prog, at(200, match.FacingLeft)},
		2: {hurtProgram(), at(-900, match.FacingRight)}, 3: {prog, at(900, match.FacingLeft)},
	})
	m.State.Fighters[1].Health, m.State.Fighters[3].Health = 0, 0
	return m
}

// A NoKO of the fighter, or the GlobalNoKO of anyone, leaves it alive without life, and the round goes on (v1.0.0,
// char.go:12221, system.go:3529; the match drill-alive, rounds 3 and 4).
func TestTick_NoKOKeepsTheRoundGoing(t *testing.T) {
	for _, tt := range []struct {
		flag string
		cfg  TickConfig
		ko   bool
	}{
		{"", TickConfig{}, true}, {"NoKO", TickConfig{}, false}, {"GlobalNoKO", TickConfig{}, false}, {"", TickConfig{Asserted: evaluator.AssertFlagSet("globalnoko")}, false},
	} {
		m := lifeless(t, tt.flag)
		tt.cfg.Bounds, tt.cfg.Tick, tt.cfg.ComboWindow = testBounds(), 1, 60
		res, err := TickTeams(m, noInput, tt.cfg)
		if err != nil {
			t.Fatal(err)
		}
		decided := res.Round.Outcome == round.OutcomeKO
		if ko := m.State.Fighters[1].KnockedOut; ko != tt.ko || decided != tt.ko {
			t.Errorf("flag %q, by the host %v: knocked out %v, round %+v, want %v", tt.flag, tt.cfg.Asserted, ko, res.Round, tt.ko)
		}
	}
}

// The flags a host asserts are everyone's once all have acted, and for the tick they are given only.
func TestTick_TheFlagsOfTheHostAreEveryones(t *testing.T) {
	m := lifeless(t, "")
	flags := evaluator.AssertFlagSet("nokosnd", "nokofall")
	res, err := TickTeams(m, noInput, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60, Asserted: flags})
	if err != nil {
		t.Fatal(err)
	}
	if !m.State.Fighters[1].KnockedOut || len(res.Sounds[1]) != 0 {
		t.Errorf("knocked out %v with the sounds %v, want a silent KO", m.State.Fighters[1].KnockedOut, res.Sounds[1])
	}
	for slot := range m.Runtimes {
		if m.State.IsPresent(slot) && !m.Runtimes[slot].Context.Asserted.Has("nokofall") {
			t.Errorf("slot %d does not hold the flag of the host", slot)
		}
	}
	tickTeams(t, m, 2, noInput)
	if m.Runtimes[0].Context.Asserted.Has("nokofall") {
		t.Error("the flag of the host outlives its tick")
	}
}

// Everyone acts before anyone is knocked out: one that a fighter kills after it acted falls in the same tick
// (actionFinish after the actions, v1.0.0, char.go:13386-13399; the match drill-alive, round 7), but not while a
// pause or a hit pause holds it (12220; rounds 1 and 2).
func TestTick_TheKOComesOnceAllHaveActedAndNothingHoldsTheFighter(t *testing.T) {
	for _, tt := range []struct {
		name  string
		hold  func(m *TeamMatch)
		first bool
	}{
		{"free", func(*TeamMatch) {}, true},
		{"in a pause", func(m *TeamMatch) { m.State.PauseTime = 5; m.Runtimes[0].PauseMoveTime = 5 }, false},
		{"in a hit pause", func(m *TeamMatch) { m.Runtimes[1].HitPause = 5 }, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m := lifeless(t, "")
			tt.hold(m)
			at := 0
			for tick := 1; tick < 12 && at == 0; tick++ {
				tickTeams(t, m, tick, noInput)
				if m.State.Fighters[1].KnockedOut {
					at = tick
				}
			}
			if at == 0 || (at == 1) != tt.first {
				t.Errorf("knocked out at tick %d, want the first: %v", at, tt.first)
			}
		})
	}
}

// Nothing takes the life of one that is alive once over.hittime has passed, a deadly hit included: it is not knocked
// out by it (lifeSet, v1.0.0, char.go:8738-8741).
func TestRoundRunner_ADeadlyHitAfterOverHitTimeKnocksNobodyOut(t *testing.T) {
	r := timerRunner(t, 60)
	for !r.Over {
		if err := r.Step([2]input.TickInput{}, TickConfig{Bounds: testBounds()}); err != nil {
			t.Fatal(err)
		}
		if r.Clock.Intro() == -14 {
			r.Runtimes[1].Context.MoveType, r.Runtimes[1].Context.PendingHitDamage = 'H', 2000
		}
		if c := &r.Runtimes[1].Context; c.KnockedOut || c.Health != 1000 {
			t.Fatalf("intro %d: life %d, knocked out %v, want 1000 and alive", r.Clock.Intro(), c.Health, c.KnockedOut)
		}
	}
}

// TargetLifeAdd changes the life of a target that acted before; not of one alive after over.hittime.
func TestTargetLifeAdd_LeavesTheLifeOfTheAliveAfterOverHitTime(t *testing.T) {
	for _, tt := range []struct{ held, knockedOut bool }{{true, false}, {true, true}, {false, false}} {
		target := evaluator.Context{RoundNoDamage: tt.held, FighterState: match.FighterState{Health: 100, KnockedOut: tt.knockedOut}}
		targetLifeAdd(&evaluator.Context{}, &target, evaluator.TargetOp{Value: -40, Kill: true, Absolute: true})
		want := 60
		if tt.held && !tt.knockedOut {
			want = 100
		}
		if target.Health != want {
			t.Errorf("no damage %v, knocked out %v: life %d, want %d", tt.held, tt.knockedOut, target.Health, want)
		}
	}
}

// Revive is for a host that heals a fighter by hand.
func TestRevive_PutsAFighterBackOnItsFeet(t *testing.T) {
	prog := hurtProgram()
	prog.States[5030], prog.States[5120], prog.States[5150] = standing(5030), standing(5120), standing(5150)
	for _, tt := range []struct {
		name  string
		state int
		ready func(c *evaluator.Context)
		want  int
		ctrl  bool
	}{
		{"about to fall", 0, func(c *evaluator.Context) { c.Health = 0; knockOutLifeless(c) }, 0, true},
		{"lying", 5150, func(c *evaluator.Context) { c.Health, c.KnockedOut, c.OverKO, c.Ctrl = 0, true, true, false }, 5120, false},
		{"falling", 5030, func(c *evaluator.Context) { c.Health, c.KnockedOut, c.Ctrl = 0, true, false }, 5030, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rt, err := prog.NewRuntime(match.FighterState{StateNo: tt.state, Health: 1000})
			if err != nil {
				t.Fatal(err)
			}
			tt.ready(&rt.Context)
			fs := rt.Context.FighterState
			prog.Revive(&rt, &fs, 700)
			c := &rt.Context
			if fs.Health != 700 || c.Health != 700 || fs.KnockedOut || c.KnockedOut || c.OverKO {
				t.Errorf("life %d and %d, knocked out %v and %v, over KO %v", fs.Health, c.Health, fs.KnockedOut, c.KnockedOut, c.OverKO)
			}
			if c.StateNo != tt.want || fs.StateNo != tt.want || c.Ctrl != tt.ctrl {
				t.Errorf("state %d and %d, control %v, want %d and %v", c.StateNo, fs.StateNo, c.Ctrl, tt.want, tt.ctrl)
			}
		})
	}
}

// NoKO of a MUGEN character spares everyone, as MUGEN's does; in the states of an Ikemen GO one, the fighter alone
// (assertSpecial.Run, v1.0.0, bytecode.go:5059-5077; the matches saitama-by-boyboyz-vs-emolga, tick 1296, and
// akainu-vs-saitama-by-boyboyz of the store).
func TestTick_NoKOOfAMugenCharacterSparesItsEnemy(t *testing.T) {
	for _, ikemen := range []bool{false, true} {
		m := lifeless(t, "")
		asserting := hurtProgramWith(ctrlWith("AssertSpecial", "1", map[string]string{"flag": "NoKO"}))
		m.Programs[0] = asserting
		m.Runtimes[0].Context.IkemenChar = ikemen
		tickTeams(t, m, 1, noInput)
		if ko := m.State.Fighters[1].KnockedOut; ko != ikemen {
			t.Errorf("Ikemen GO character %v: its enemy knocked out %v, want %v", ikemen, ko, ikemen)
		}
	}
}

// A KO asks for sound 11,0 of the one knocked out, once, unless someone has nokosnd (actionFinish, v1.0.0,
// char.go:12221-12231; the match chaka-moves-ko, tick 1058).
func TestTick_AKOAsksForItsSound(t *testing.T) {
	for flag, want := range map[string]int{"": 1, "nokosnd": 0, "noko": 0} {
		m := lifeless(t, flag)
		asked := 0
		for tick := 1; tick <= 3; tick++ {
			res, err := TickTeams(m, noInput, TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60})
			if err != nil {
				t.Fatal(err)
			}
			for _, sound := range res.Sounds[1] {
				if sound.Group == 11 && sound.Sample == 0 && !sound.Common {
					asked++
				}
			}
		}
		if asked != want {
			t.Errorf("flag %q: asked %d times, want %d", flag, asked, want)
		}
	}
}

// A flag of the match asserted by a fighter counts for the tick it acts in; one that a pause holds has it no more,
// though it keeps it as its own (v1.0.0, system.go:2857-2864).
func TestGlobalAsserted_StopsWhileAPauseHoldsTheFighter(t *testing.T) {
	m := lifeless(t, "nobardisplay")
	m.State.Fighters[1].Health, m.State.Fighters[3].Health = 1000, 1000
	tickTeams(t, m, 1, noInput)
	if !GlobalAsserted(&m.Runtimes[1], "nobardisplay") || GlobalAsserted(&m.Runtimes[0], "nobardisplay") {
		t.Fatal("want the flag of player 2, not of player 1")
	}
	m.State.PauseTime = 5
	tickTeams(t, m, 2, noInput)
	held := &m.Runtimes[1]
	if GlobalAsserted(held, "nobardisplay") || !held.Context.Asserted.Has("nobardisplay") {
		t.Errorf("in a pause: asserted %v, its own flag %v, want it kept as its own only", GlobalAsserted(held, "nobardisplay"), held.Context.Asserted.Has("nobardisplay"))
	}
}
