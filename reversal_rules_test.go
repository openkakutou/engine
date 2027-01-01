package engine

import (
	"slices"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// reverserWith is a fighter whose state 0 gives a ReversalDef of these parameters over the usual ones.
func reverserWith(params map[string]string) FighterProgram {
	all := map[string]string{"reversal.attr": "SCA, AA, AT", "pausetime": "5,5"}
	for name, value := range params {
		all[name] = value
	}
	prog := withHurtBox(wideHitProgram())
	def := prog.States[0]
	def.Controllers = []cns.Controller{ctrlWith("ReversalDef", "Time = 0", all)}
	prog.States[0] = def
	prog.States[900] = standing(900)
	return prog
}

func strikerWith(params map[string]string) FighterProgram {
	return withHurtBox(timedHitProgram("Time = 0", params))
}

// reversedBy has a ReversalDef of the player of side reverser meet the attacks of the two fighters of the other
// side in one tick: it returns the match after it.
func reversedBy(t *testing.T, reverser match.Side, params map[string]string) *TeamMatch {
	t.Helper()
	slot, other := int(reverser), 1-int(reverser)
	facing, against := match.FacingRight, match.FacingLeft
	if reverser == match.SideP2 {
		facing, against = against, facing
	}
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		slot:      {reverserWith(params), at(20*float64(slot), facing)},
		other:     {strikerWith(nil), at(20*float64(other), against)},
		other + 2: {strikerWith(nil), at(20*float64(other), against)},
		slot + 2:  {hurtProgram(), at(900, facing)},
	})
	tickTeams(t, m, 1, noInput)
	return m
}

func moveReversed(m *TeamMatch, slot int) bool { return m.Runtimes[slot].Context.MoveReversedTime > 0 }

// A ReversalDef reverses each attacker it touches, its p1stateno waiting to be entered or not: the state is one of
// its own fighter's, whatever the side (hitdef.statePN, v1.0.0, char.go:841, 10820, 10831; the match
// drill-reversal-rules).
func TestReverse_TwoAttackersInATickWhateverTheSideAndTheP1StateNo(t *testing.T) {
	for _, params := range []map[string]string{nil, {"p1stateno": "900"}} {
		for _, side := range []match.Side{match.SideP1, match.SideP2} {
			m := reversedBy(t, side, params)
			first, second := moveReversed(m, 1-int(side)), moveReversed(m, 3-int(side))
			if !first || !second {
				t.Errorf("side %d, %v: attackers reversed %v and %v, want both", side, params, first, second)
			}
		}
	}
}

// One of hitonce 1, which a throw is by default, reverses the first one only and is spent (v1.0.0, char.go:844-850,
// 13517, 13641-13643).
func TestReverse_HitOnceReversesOneAttacker(t *testing.T) {
	for _, params := range []map[string]string{{"hitonce": "1"}, {"attr": "S, NT"}} {
		m := reversedBy(t, match.SideP1, params)
		if !moveReversed(m, 1) || moveReversed(m, 3) {
			t.Errorf("%v: attackers reversed %v and %v, want the first only", params, moveReversed(m, 1), moveReversed(m, 3))
		}
		if targets := m.Runtimes[0].Context.Targets; !slices.Equal(targets, []evaluator.TargetRef{{Slot: 1}}) {
			t.Errorf("%v: targets %v, want P2 only", params, targets)
		}
	}
}

// Its affectteam looks at its own teamside, not at its fighter's (v1.0.0, char.go:13452).
func TestReverse_AffectsTheEnemiesOfItsTeamSide(t *testing.T) {
	m := reversedBy(t, match.SideP1, map[string]string{"teamside": "2"})
	if moveReversed(m, 1) || moveReversed(m, 3) {
		t.Error("a ReversalDef of the attackers' side reversed them")
	}
}

// Two ReversalDefs meet when one has an attr of its own, which the other can reverse; with both, the first looked at
// gives way (hittableByChar, v1.0.0, char.go:10740-10747).
func TestReverse_TwoReversalDefsThatMeet(t *testing.T) {
	attr := map[string]string{"attr": "S, NA"}
	for _, tt := range []struct {
		name   string
		p1, p2 map[string]string
		want   [2]bool
	}{
		{"neither has an attr", nil, nil, [2]bool{false, false}},
		{"P1's has one", attr, nil, [2]bool{true, false}},
		{"P2's has one", nil, attr, [2]bool{false, true}},
		{"both have one", attr, attr, [2]bool{false, true}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m := newTeamMatch(t, simul2v2, map[int]teamSlot{
				0: {reverserWith(tt.p1), at(0, match.FacingRight)}, 1: {reverserWith(tt.p2), at(20, match.FacingLeft)},
				2: {hurtProgram(), at(-900, match.FacingRight)}, 3: {hurtProgram(), at(900, match.FacingLeft)},
			})
			tickTeams(t, m, 1, noInput)
			if got := [2]bool{moveReversed(m, 0), moveReversed(m, 1)}; got != tt.want {
				t.Errorf("reversed = %v, want %v", got, tt.want)
			}
		})
	}
}

// The contact of an attack that hits, then is reversed in the same tick, is the reversal: MoveContact reads 0
// (mctype, v1.0.0, char.go:5639-5669, 13560; the match zenia-valov-vs-kfm of the store, tick 688).
func TestReverse_AnAttackThatHitBeforeInTheTickHasNoContact(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {hurtProgram(), at(0, match.FacingRight)}, 1: {strikerWith(nil), at(20, match.FacingLeft)},
		2: {reverserWith(nil), at(0, match.FacingRight)}, 3: {hurtProgram(), at(900, match.FacingLeft)},
	})
	attacker := &m.Runtimes[1].Context
	tickTeams(t, m, 1, noInput)
	if attacker.MoveReversedTime != 1 || attacker.MoveContactTime != 0 {
		t.Errorf("MoveReversed %d, MoveContact %d, want 1 and 0", attacker.MoveReversedTime, attacker.MoveContactTime)
	}
}

// Its spark is on the edge of the reverser that faces the attacker, sparkxy backwards from the attacker, at the
// height of the attacker (hitspark(getter, c), v1.0.0, char.go:11468-11515, 11540-11542).
func TestReversalSpark_IsOnTheReverser(t *testing.T) {
	reverser := FighterRuntime{Context: evaluator.Context{FighterState: match.FighterState{Position: match.Position{X: 10, Y: 3}, Facing: match.FacingRight}}}
	attacker := FighterRuntime{Context: evaluator.Context{FighterState: match.FighterState{Position: match.Position{X: 60, Y: 40}, Facing: match.FacingLeft}, InterPos: match.Position{X: 60, Y: 40}}}
	setHitDef(&attacker.Context, 1, map[string]string{"sparkxy": "7, -5"})
	front, _ := reverser.Context.Body.Widths(reverser.Context.Consts, 1)
	event := reversalSpark(&reverser.Context, &attacker, map[string]string{"sparkxy": "-10, -60"})
	x, y := event.Params[1].Values[0], event.Params[2].Values[0]
	if wantX, wantY := 10+front-10, 40.0+60+5; x != wantX || y != wantY {
		t.Errorf("spark at %v, %v, want %v, %v", x, y, wantX, wantY)
	}
}

// A reversal counts as a hit of the reverser's side, as the hit of a HitDef does (hitResultCheck, v1.0.0,
// char.go:11447-11453): its numhits are added to the combo of its side and to the hits its attacker received, unless
// its type is none.
func TestReverse_CountsAsAHit_UnlessItsTypeIsNone(t *testing.T) {
	for name, c := range map[string]struct {
		params map[string]string
		hits   int
	}{
		"of the default type": {hits: 1},
		"of numhits 3":        {params: map[string]string{"numhits": "3"}, hits: 3},
		"of type none":        {params: map[string]string{"ground.type": "None", "air.type": "None"}, hits: 0},
	} {
		t.Run(name, func(t *testing.T) {
			m := reversedBy(t, match.SideP1, c.params)
			// Two attackers of the other side are reversed, each reversal a hit.
			if got := m.Runtimes[0].Context.ComboCount; got != 2*c.hits {
				t.Errorf("combo of the reverser's side %d, want %d", got, 2*c.hits)
			}
			if got := m.Runtimes[1].Context.ReceivedHits; got != c.hits {
				t.Errorf("hits received by a reversed attacker %d, want %d", got, c.hits)
			}
		})
	}
}

// A ReversalDef that reverses another one takes the sparkxy of the ReversalDef of its attacker, as the HitDef of every
// fighter is stored in one place in v1.0.0 (char.go:11498-11501).
func TestReversalSpark_OfAReversalDefReversingAReversalDefReadsItsSparkxy(t *testing.T) {
	reverser := FighterRuntime{Context: evaluator.Context{FighterState: match.FighterState{Position: match.Position{X: 10, Y: 3}, Facing: match.FacingRight}}}
	attacker := FighterRuntime{Context: evaluator.Context{FighterState: match.FighterState{Position: match.Position{X: 60, Y: 40}, Facing: match.FacingLeft}, InterPos: match.Position{X: 60, Y: 40}}}
	attr, err := evaluator.ParseAttr("SCA, NA", false)
	if err != nil {
		t.Fatal(err)
	}
	setReversalDef(&attacker.Context, attr, map[string]string{"attr": "S, NA", "sparkxy": "7, -5"})
	attacker.reversalStood = true
	event := reversalSpark(&reverser.Context, &attacker, map[string]string{"sparkxy": "-10, -60"})
	if y, want := event.Params[2].Values[0], 40.0+60+5; y != want {
		t.Errorf("spark at y %v, want %v", y, want)
	}
}
