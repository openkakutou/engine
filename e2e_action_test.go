package engine

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// loadActionReferenceProgram is loadReferenceProgram for a fighter of a host that
// shows the action messages: the program also holds data/functions.zss,
// data/action.zss and data/common.const (testdata/reference stands for data/).
func loadActionReferenceProgram(t *testing.T, defPath string) FighterProgram {
	t.Helper()
	path := filepath.Join(referenceDir, defPath)
	prog, missing, err := LoadActionFighterProgram(loadChar(t, path), path, referenceDir)
	if err != nil {
		t.Fatalf("LoadActionFighterProgram(%s): %v", defPath, err)
	}
	if len(missing) != 0 {
		t.Fatalf("LoadActionFighterProgram(%s): files not found: %v", defPath, missing)
	}
	return prog
}

// actionMessage is a LifebarAction event with the tick it was reported on.
type actionMessage struct {
	tick  int
	owner int
	event evaluator.ControllerEvent
}

// playActionRound plays a round of two kfm in reach of each other, P1 pressing
// x (the standing light punch) every other tick once the fight has started,
// and returns the LifebarAction events with the tick they were reported on.
func playActionRound(t *testing.T, programs [2]FighterProgram, ticks int) []actionMessage {
	return playActionRoundWith(t, programs, ticks, func(sinceFight int) [2]bool {
		return [2]bool{sinceFight%2 == 1, false}
	})
}

// playActionRoundWith is playActionRound with its own presses: x says, for each
// fighter, whether it presses the punch button on the tick that is sinceFight
// ticks after the fight's start (1 for the first).
func playActionRoundWith(t *testing.T, programs [2]FighterProgram, ticks int, x func(sinceFight int) [2]bool) []actionMessage {
	t.Helper()
	starts := [2]match.FighterState{
		{Side: match.SideP1, Position: match.Position{X: -20}, Facing: match.FacingRight, Health: 1000},
		{Side: match.SideP2, Position: match.Position{X: 20}, Facing: match.FacingLeft, Health: 1000},
	}
	r, err := NewRoundRunner(programs, starts, 99*60, round.DefaultTimings, 7)
	if err != nil {
		t.Fatal(err)
	}
	cfg := TickConfig{Bounds: testBounds(), ComboWindow: 60}
	var seen []actionMessage
	sinceFight := 0
	for tick := 1; tick <= ticks; tick++ {
		var in [2]input.TickInput
		if r.Clock.State() == 2 {
			sinceFight++
			for i, pressed := range x(sinceFight) {
				if pressed {
					in[i] = input.TickInput{Buttons: map[string]bool{"x": true}}
				}
			}
		}
		if err := r.Step(in, cfg); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		for owner, events := range r.Last.Events {
			for _, e := range events {
				if e.Type == "LifebarAction" {
					seen = append(seen, actionMessage{tick: tick, owner: owner, event: e})
				}
			}
		}
	}
	return seen
}

// The first hit of a round shows "First attack" on the side of the one who
// landed it: data/action.zss:11-15 calls IkSys_FirstAttack (functions.zss:5-11)
// and reports lifebarAction{spr: const(MsgFirstAttack), 0; top: 1}, with
// MsgFirstAttack 401 (common.const:252). The message is reported once.
func TestE2E_ActionFirstAttackIsReportedOnceWithItsSideAndSprite(t *testing.T) {
	prog := loadActionReferenceProgram(t, kfmCnsDef)
	seen := playActionRound(t, [2]FighterProgram{prog, prog}, 400)
	var first []actionMessage
	for _, m := range seen {
		spr := m.event.Param("spr").Values
		if len(spr) == 2 && spr[0] == 401 {
			first = append(first, m)
		}
	}
	if len(first) != 1 {
		t.Fatalf("%d First attack messages, want 1 (all messages: %+v)", len(first), seen)
	}
	m := first[0]
	if m.owner != 0 {
		t.Errorf("reported by fighter %d, want 0 (P1 landed the first hit)", m.owner)
	}
	if got := m.event.Param("side").Values; len(got) != 1 || got[0] != 1 {
		t.Errorf("side = %v, want [1] (P1's side)", got)
	}
	if got := m.event.Param("spr").Values; got[1] != 0 {
		t.Errorf("sprite = %v, want 401, 0", got)
	}
	if got := m.event.Param("top").Values; len(got) != 1 || got[0] != 1 {
		t.Errorf("top = %v, want [1]", got)
	}
}

// A match whose host loads no action.zss reports no message.
func TestE2E_ActionNothingIsReportedWithoutAnActionFile(t *testing.T) {
	prog := loadReferenceProgram(t, kfmCnsDef)
	if seen := playActionRound(t, [2]FighterProgram{prog, prog}, 400); len(seen) != 0 {
		t.Fatalf("%d messages without action.zss: %+v", len(seen), seen)
	}
}

func messagesWithSprite(seen []actionMessage, sprite float64) []actionMessage {
	var found []actionMessage
	for _, m := range seen {
		spr := m.event.Param("spr").Values
		if len(spr) == 2 && spr[0] == sprite {
			found = append(found, m)
		}
	}
	return found
}

// A hit on a fighter that is attacking is a counter hit (char.go:12075-12077,
// moveCountered = |mctime| while it holds): P2 punches first, P1 punches two
// ticks later and is hit in the middle of its own punch. data/action.zss:16-20
// reports MsgCounterHit (402) for P2's side the tick after the hit, and the
// first attack, which Ikemen GO's update sets one tick later, follows.
func TestE2E_ActionCounterHitIsReportedForTheSideThatLandedIt(t *testing.T) {
	prog := loadActionReferenceProgram(t, kfmCnsDef)
	seen := playActionRoundWith(t, [2]FighterProgram{prog, prog}, 330, func(sinceFight int) [2]bool {
		return [2]bool{sinceFight == 3, sinceFight == 1}
	})
	counter := messagesWithSprite(seen, 402)
	if len(counter) != 1 {
		t.Fatalf("%d Counter hit messages, want 1 (all: %+v)", len(counter), seen)
	}
	if counter[0].owner != 1 || !slices.Equal(counter[0].event.Param("side").Values, []float64{2}) {
		t.Errorf("Counter hit for fighter %d on side %v, want P2's (1, side 2)", counter[0].owner, counter[0].event.Param("side").Values)
	}
	first := messagesWithSprite(seen, 401)
	if len(first) != 1 {
		t.Fatalf("%d First attack messages, want 1", len(first))
	}
	if first[0].tick != counter[0].tick+1 {
		t.Errorf("First attack at tick %d, want the tick after the counter hit's %d", first[0].tick, counter[0].tick)
	}
}

// A hit on a fighter that is not attacking is no counter hit.
func TestE2E_ActionPlainHitIsNoCounterHit(t *testing.T) {
	prog := loadActionReferenceProgram(t, kfmCnsDef)
	seen := playActionRound(t, [2]FighterProgram{prog, prog}, 330)
	if got := messagesWithSprite(seen, 402); len(got) != 0 {
		t.Errorf("Counter hit messages on a hit on an idle fighter: %+v", got)
	}
}

// A fighter at a quarter of its life or less shows "Danger", once (action.zss:
// 52-56, functions.zss:85-92: life > 0 and life / lifeMax <= 0.25 the first
// tick), with timeMul 2 so that it stays twice as long, on its own side.
func TestE2E_ActionDangerIsReportedOnceWithItsTimeMultiplier(t *testing.T) {
	prog := loadActionReferenceProgram(t, kfmCnsDef)
	starts := [2]match.FighterState{
		{Side: match.SideP1, Position: match.Position{X: -70}, Facing: match.FacingRight, Health: 1000},
		{Side: match.SideP2, Position: match.Position{X: 70}, Facing: match.FacingLeft, Health: 1000},
	}
	r, err := NewRoundRunner([2]FighterProgram{prog, prog}, starts, 99*60, round.DefaultTimings, 7)
	if err != nil {
		t.Fatal(err)
	}
	cfg := TickConfig{Bounds: testBounds(), ComboWindow: 60}
	lifeAt := func(life int) {
		r.State.Fighters[1].Health, r.Runtimes[1].Context.Health = life, life
	}
	var danger []actionMessage
	fightTicks := 0
	for tick := 1; tick <= 400; tick++ {
		if r.Clock.State() == 2 {
			fightTicks++
		}
		switch fightTicks {
		case 5:
			lifeAt(251)
		case 20:
			lifeAt(250)
		}
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatal(err)
		}
		for owner, events := range r.Last.Events {
			for _, e := range events {
				if e.Type == "LifebarAction" && slices.Equal(e.Param("spr").Values, []float64{405, 0}) {
					danger = append(danger, actionMessage{tick: fightTicks, owner: owner, event: e})
				}
			}
		}
	}
	if len(danger) != 1 {
		t.Fatalf("%d Danger messages, want 1: %+v", len(danger), danger)
	}
	if danger[0].owner != 1 || !slices.Equal(danger[0].event.Param("side").Values, []float64{2}) {
		t.Errorf("Danger for fighter %d on side %v, want P2's", danger[0].owner, danger[0].event.Param("side").Values)
	}
	if !slices.Equal(danger[0].event.Param("timemul").Values, []float64{2}) {
		t.Errorf("timemul = %v, want [2]", danger[0].event.Param("timemul").Values)
	}
	if danger[0].tick < 20 || danger[0].tick > 22 {
		t.Errorf("Danger on fight tick %d, want the tick after life fell to 250 of 1000 (20-22)", danger[0].tick)
	}
}

// The points of data/score.zss, read as Ikemen GO v1.0.0 ships it: 1500 for the first attack and, for each hit of kfm's
// light punch, 8 times its damage rounded to the hundred (23 gives 200, the 7 left give 100); 15000 for a win without a
// scratch (WinPerfect); then, once the round is over, 10000 for the life left times 5 for a round won that fast.
func TestE2E_TheHitsAndTheWinGiveTheirPoints(t *testing.T) {
	program := loadActionReferenceProgram(t, "chars/kfm/kfm.def")
	starts := [2]match.FighterState{
		{Side: match.SideP1, Position: match.Position{X: -20}, Facing: match.FacingRight, Health: 1000},
		{Side: match.SideP2, Position: match.Position{X: 20}, Facing: match.FacingLeft, Health: 30},
	}
	r, err := NewRoundRunner([2]FighterProgram{program, program}, starts, 99*60, round.DefaultTimings, 7)
	if err != nil {
		t.Fatal(err)
	}
	var scores [][2]float32
	for tick := 1; tick <= 1500 && !r.Over; tick++ {
		var in [2]input.TickInput
		if r.Clock.State() == 2 && tick%2 == 1 {
			in[0] = input.TickInput{Buttons: map[string]bool{"x": true}}
		}
		if err := r.Step(in, TickConfig{Bounds: testBounds(), ComboWindow: 60}); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		if len(scores) == 0 || r.State.Score != scores[len(scores)-1] {
			scores = append(scores, r.State.Score)
		}
	}
	want := [][2]float32{{}, {1700, 0}, {16800, 0}, {66800, 0}}
	if !slices.Equal(scores, want) {
		t.Errorf("the scores follow each other as %v, want %v", scores, want)
	}
}
