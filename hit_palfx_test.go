package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// sanjiPalFX is the palfx.* of Sanji's kick (state 1210), shortened to 3 ticks.
var sanjiPalFX = map[string]string{"palfx.time": "3", "palfx.color": "0", "palfx.add": "100, 0, -180", "palfx.sinadd": "40, 20, 20, 15", "pausetime": "8, 8"}

// colouredBy plays a hit with those params on a defender whose PalFX is before, and gives the defender's PalFX
// after each of the ticks from the hit's.
func colouredBy(s *hitScenario, before evaluator.PalFX, ticks int) []evaluator.PalFX {
	s.runtimes[match.SideP2].Context.PalFX = before
	var after []evaluator.PalFX
	for range ticks {
		s.step()
		after = append(after, s.ctx(match.SideP2).PalFX)
	}
	return after
}

// A HitDef's palfx.* is put on the fighter it hits (char.go:12230-12233), the parameters it does not write being
// a HitDef's own defaults (mul 255, char.go:881-883). The hit comes after the tick's step of the effect
// (actionFinish, char.go:12758): it shows for palfx.time ticks from the next one, through the hit pause.
func TestHit_PutsItsPalFXOnTheFighterItHits(t *testing.T) {
	after := colouredBy(colourHitScenario(t, sanjiPalFX, false), evaluator.PalFX{}, 5)
	for i, active := range []bool{false, true, true, true, false} {
		if after[i].Active() != active {
			t.Errorf("tick %d from the hit: active %v (age %d), want %v", i, after[i].Active(), after[i].Age, active)
		}
	}
	want := evaluator.PalFX{Time: 3, Add: [3]int{100, 0, -180}, Mul: [3]int{255, 255, 255}, SinAdd: [3]int{40, 20, 20}, CycleTime: [4]int{15}}
	if after[1] != want {
		t.Errorf("the first tick it shows: %+v, want %+v", after[1], want)
	}
}

// Only a hit that is not guarded, not caught by a HitOverride and has a palfx.time over 0 changes the effect; a
// hit of type none does too (char.go:12186-12193, 12230).
func TestHit_LeavesThePalFXWhenGuardedCaughtOrWithoutTime(t *testing.T) {
	before := evaluator.PalFX{Time: 100, Color: 1, Mul: [3]int{256, 256, 256}}
	with := func(key, value string) map[string]string {
		params := map[string]string{key: value}
		for k, v := range sanjiPalFX {
			if _, set := params[k]; !set {
				params[k] = v
			}
		}
		return params
	}
	attr, err := evaluator.ParseAttr("SCA, AA", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name            string
		params          map[string]string
		guards, caught  bool
		wantTimeAfterIt int
	}{
		{"a plain hit", sanjiPalFX, false, false, 3},
		{"type none", with("ground.type", "None"), false, false, 3},
		{"guarded", sanjiPalFX, true, false, 100},
		{"caught", sanjiPalFX, false, true, 100},
		{"no time", with("palfx.time", "0"), false, false, 100},
		{"for ever", with("palfx.time", "-1"), false, false, 100},
	} {
		s := colourHitScenario(t, c.params, c.guards)
		if c.caught {
			s.runtimes[match.SideP2].Context.HitOverrides[0] = evaluator.HitOverride{Attr: attr, Time: -1, StateNo: 0, KeepState: true}
		}
		if got := colouredBy(s, before, 1)[0].Time; got != c.wantTimeAfterIt {
			t.Errorf("%s: PalFX time %d, want %d", c.name, got, c.wantTimeAfterIt)
		}
	}
}

func TestProjectileHit_PutsItsPalFXOnTheFighterItHits(t *testing.T) {
	state, progs, rts := projMatch(t, casterProgram(map[string]string{"palfx.time": "50", "palfx.add": "1, 2, 3"}), 30)
	res, _ := runProj(t, state, progs, rts, 4)
	if pf := res.Fighters[1].Context.PalFX; pf.Time != 50 || pf.Add != [3]int{1, 2, 3} {
		t.Errorf("PalFX %+v, want 50 ticks adding 1, 2, 3", pf)
	}
	if pf := res.Fighters[0].Context.PalFX; pf.Time != 0 {
		t.Errorf("the thrower's PalFX %+v, want none", pf)
	}
}

// A ReversalDef is a HitDef whose hit result is -1: its palfx.* and its sprpriorities are given too
// (char.go:11637-11640, 12193, 12230).
func TestReversal_PutsItsPalFXAndSprPrioritiesOnTheFighters(t *testing.T) {
	stance := reversalDef("Time = 0")
	for k, v := range map[string]string{"palfx.time": "50", "palfx.add": "1, 2, 3", "p1sprpriority": "3", "p2sprpriority": "-1"} {
		stance.Parameters[k] = v
	}
	a, d := reversedPair(t, stance)
	if d.PalFX.Time != 50 || d.PalFX.Add != [3]int{1, 2, 3} {
		t.Errorf("the reversed attacker's PalFX %+v, want 50 ticks adding 1, 2, 3", d.PalFX)
	}
	if a.SprPriority != 3 || d.SprPriority != -1 {
		t.Errorf("SprPriority %d and %d, want 3 and -1", a.SprPriority, d.SprPriority)
	}
}
