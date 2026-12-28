package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// attackingPair is a phase where P1 and P2 attack each other with HitDefs of the parameters given, each reaching
// the other.
func attackingPair(t *testing.T, p1, p2 map[string]string) *hitPhase {
	t.Helper()
	box := []air.ClsnBox{{Left: -20, Top: -60, Right: 80, Bottom: 0}}
	frame := air.Frame{Time: -1, Clsn1: box, Clsn2: box}
	runtimes := &[match.MaxPlayers]FighterRuntime{}
	for i, params := range []map[string]string{p1, p2} {
		ctx := &runtimes[i].Context
		ctx.FighterState = match.FighterState{Side: match.Side(i), Position: match.Position{X: 30 * float64(i)}, Facing: match.FacingRight, Health: 1000}
		if i == 1 {
			ctx.Facing = match.FacingLeft
		}
		ctx.MoveType, ctx.StateType = 'A', 'S'
		if params["attr"] == "" {
			params["attr"] = "S, NA"
		}
		attr, err := evaluator.ParseAttr(params["attr"], true)
		if err != nil {
			t.Fatal(err)
		}
		ctx.HitDefAttr = attr
		runtimes[i].HitDef, runtimes[i].HitDefSide = cns.Controller{Type: "HitDef", Parameters: params}, match.Side(i)
	}
	phase := &hitPhase{state: &match.TeamState{RandSeed: 1234}, runtimes: runtimes, frames: &[match.MaxPlayers]air.Frame{frame, frame}, hitLists: &hitLists{chars: []evaluator.TargetRef{{}, {Slot: 1}}}}
	phase.begin()
	return phase
}

// hittableByChar (v1.0.0, char.go:10706-10788): of two HitDefs that reach each other the higher priority lands
// alone; with the same priority a Dodge lands nobody, a Miss loses to a Hit, two Misses land nobody, two Hits
// both land. The default is priority 4, Hit.
func TestBeats_FollowsThePriorities(t *testing.T) {
	for _, tc := range []struct {
		name         string
		a, b         string
		wantA, wantB bool
	}{
		{"higher priority wins (kfm 230 against 400)", "", "3", true, false},
		{"lower priority loses", "2, Hit", "5, Hit", false, true},
		{"same priority, both Hit, trade", "3", "3, Hit", true, true},
		{"Miss loses to Hit", "3, Miss", "3, Hit", false, true},
		{"Miss against Miss, nobody", "1, Miss", "1, Miss", false, false},
		{"Dodge, nobody", "3, Dodge", "3, Hit", false, false},
		{"priority decides before the type", "5, Miss", "4, Hit", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hitDef := func(priority string) map[string]string {
				if priority == "" {
					return map[string]string{}
				}
				return map[string]string{"priority": priority}
			}
			p := attackingPair(t, hitDef(tc.a), hitDef(tc.b))
			p1, p2 := p.char(evaluator.TargetRef{}), p.char(evaluator.TargetRef{Slot: 1})
			if gotA, gotB := p.beats(p1, p2), p.beats(p2, p1); gotA != tc.wantA || gotB != tc.wantB {
				t.Fatalf("%q lands %v, %q lands %v; want %v, %v", tc.a, gotA, tc.b, gotB, tc.wantA, tc.wantB)
			}
		})
	}
}

// Only a throw against a throw is drawn, once: the other lands when the first lost (v1.0.0, char.go:10773-10782).
func TestBeats_TwoThrowsAreDrawn(t *testing.T) {
	throw := func() map[string]string { return map[string]string{"attr": "S, NT", "p1stateno": "10"} }
	won := map[bool]int{}
	for seed := range int32(20) {
		p := attackingPair(t, throw(), throw())
		p.state.RandSeed = 1000 + 7919*seed
		p1, p2 := p.char(evaluator.TargetRef{}), p.char(evaluator.TargetRef{Slot: 1})
		first, second := p.beats(p2, p1), p.beats(p1, p2)
		if first == second && !second {
			t.Fatalf("seed %d: neither throw lands", seed)
		}
		won[first]++
	}
	if won[true] == 0 || won[false] == 0 {
		t.Errorf("the throw looked at first lands %d times and fails %d, want both", won[true], won[false])
	}
	before := attackingPair(t, throw(), map[string]string{})
	seed := before.state.RandSeed
	p1, p2 := before.char(evaluator.TargetRef{}), before.char(evaluator.TargetRef{Slot: 1})
	if !before.beats(p1, p2) || !before.beats(p2, p1) || before.state.RandSeed != seed {
		t.Error("a throw against a hit is drawn, want both let through: the first to land makes the other fail")
	}
}

// The attack that a reversal, a fighter lying down or a fighter that no longer attacks has does not answer.
func TestBeats_WhatIsNoAttackLosesToAny(t *testing.T) {
	for name, change := range map[string]func(*FighterRuntime){
		"lying down":            func(rt *FighterRuntime) { rt.Context.StateType = 'L' },
		"no longer attacking":   func(rt *FighterRuntime) { rt.hitActive = false },
		"reversed in the tick":  func(rt *FighterRuntime) { rt.Context.MoveReversedTime, rt.HitDefHits = 1, allSlots },
		"spent before it":       func(rt *FighterRuntime) { rt.hitBefore = allSlots },
		"its HitDef has hit it": func(rt *FighterRuntime) { rt.hitBefore = 1 },
	} {
		p := attackingPair(t, map[string]string{"priority": "1, Hit"}, map[string]string{"priority": "7, Hit"})
		change(&p.runtimes[1])
		if !p.beats(p.char(evaluator.TargetRef{}), p.char(evaluator.TargetRef{Slot: 1})) {
			t.Errorf("%s: a higher priority still wins", name)
		}
	}
}

// Two attacks of one priority trade when one has a p1stateno (nightly 4aa65050, char.go:11778), whichever is looked at
// first; never by v1.0.0's bugs, with a throw, or against an attack that does not reach back.
func TestTrades_AP1StateNoAgainstAnAttackOfItsPriority(t *testing.T) {
	for _, tc := range []struct {
		name   string
		p1, p2 map[string]string
		change func(p *hitPhase)
		want   bool
	}{
		{"p1stateno against a plain hit", map[string]string{"p1stateno": "10"}, map[string]string{}, nil, true},
		{"plain hit against a p1stateno", map[string]string{}, map[string]string{"p1stateno": "10"}, nil, true},
		{"two plain hits need no trade", map[string]string{}, map[string]string{}, nil, false},
		{"a higher priority wins", map[string]string{"p1stateno": "10", "priority": "5"}, map[string]string{}, nil, false},
		{"a Miss loses", map[string]string{"p1stateno": "10"}, map[string]string{"priority": "4, Miss"}, nil, false},
		{"a throw is drawn", map[string]string{"p1stateno": "10"}, map[string]string{"attr": "S, NT"}, nil, false},
		{"v1.0.0's bugs", map[string]string{"p1stateno": "10"}, map[string]string{}, func(p *hitPhase) {
			p.runtimes[0].Context.Ikemen100Bugs, p.runtimes[1].Context.Ikemen100Bugs = true, true
		}, false},
		{"the other cannot hit back", map[string]string{"p1stateno": "10"}, map[string]string{}, func(p *hitPhase) {
			p.runtimes[0].Context.UnhittableTime = 1
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := attackingPair(t, tc.p1, tc.p2)
			if tc.change != nil {
				tc.change(p)
			}
			p1, p2 := p.char(evaluator.TargetRef{}), p.char(evaluator.TargetRef{Slot: 1})
			if got := p.trades(p1, p2); got != tc.want {
				t.Errorf("trades = %v, want %v", got, tc.want)
			}
			if got := len(p.traded) == 1; got != tc.want {
				t.Errorf("the pair is noted: %v, want %v", got, tc.want)
			}
		})
	}
}

// The first hit of a trade leaves the other to land: it is no longer decided from what has changed since.
func TestTrades_ThePairIsDecidedOnce(t *testing.T) {
	p := attackingPair(t, map[string]string{"p1stateno": "10"}, map[string]string{})
	p1, p2 := p.char(evaluator.TargetRef{}), p.char(evaluator.TargetRef{Slot: 1})
	if !p.trades(p1, p2) {
		t.Fatal("no trade")
	}
	p1.rt.gotHitTick, p1.rt.HitDefHits = true, 1<<1
	if !p.trades(p2, p1) {
		t.Error("the second look at the pair does not find the trade")
	}
	if p.refuses(p1, p2, p1.rt.hitParams(), true) {
		t.Error("an attack with a p1stateno of a fighter already hit is refused in a trade")
	}
	if !p.refuses(p1, p2, p1.rt.hitParams(), false) {
		t.Error("an attack with a p1stateno of a fighter already hit lands out of a trade")
	}
}
