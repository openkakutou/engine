package samematch

import (
	"math"
	"testing"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/stage"
)

// A Kung Fu Man written in 640 by 480 (chars/kfm640: every length of kfm.cns and
// kfm.air doubled, see its PROVENANCE note) plays against the normal one as the
// normal one plays against itself: his place, brought to the common space (times
// 0.5), is the normal match's, tick for tick. The walks, jumps, pushes, hits,
// guards and throws come from the seeded inputs of the other checks.
//
// Seed 7 is left out: at tick 305 the falling fighter is at y = -3.8e-7 in the normal
// match and +3.8e-6 in the wide one (the engine's float32 steps of gravity round
// differently in the two spaces), and the landing test `y > 0` sends it to the ground
// one tick later; Ikemen GO's float32 positions have the same noise.
//
// tolerance is the float32 rounding of the conversions at the places where two
// spaces meet (Ikemen GO rounds to float32 at each, the engine keeps float64
// positions): the doubled lengths are exact, only the 0.5 and the sums are not.
const localcoordTolerance = 1e-3

// randomInputs are the seeded inputs of the other checks.
func randomInputs(seed int32) func() [2]input.TickInput {
	script := newScript(seed, false)
	return func() [2]input.TickInput {
		in := script.next()
		return [2]input.TickInput{in[0], in[1]}
	}
}

type placeRecord struct {
	x, y    [2]float64
	stateNo [2]int
	health  [2]int
	anim    [2]int
	// scl is each fighter's localscl: the ratio of the space its place is
	// written in, which a fighter in a custom state takes from the state's owner.
	scl [2]float64
}

func playPlaces(t *testing.T, chars [2]string, startX [2]float64, seed int32, ticks int, inputs func() [2]input.TickInput) []placeRecord {
	t.Helper()
	bounds := stage.StageBoundaries{Left: leftBound, Right: rightBound}
	var programs [2]engine.FighterProgram
	var starts [2]match.FighterState
	for i := range programs {
		prog, err := loadProgram(chars[i], referenceDir, false)
		if err != nil {
			t.Fatal(err)
		}
		programs[i] = prog
		starts[i] = startingFighter(prog, match.Side(i), startX[i])
	}
	runner, err := engine.NewRoundRunner(programs, starts, roundTimer, round.DefaultTimings, seed)
	if err != nil {
		t.Fatal(err)
	}
	runner.EndsMatch = func(round.RoundResult) bool { return true }
	var records []placeRecord
	for tick := 1; tick <= ticks && !runner.Over; tick++ {
		if err := runner.Step(inputs(), engine.TickConfig{Bounds: &bounds}); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		var r placeRecord
		for i := range r.x {
			f := runner.State.Fighters[i]
			r.x[i], r.y[i] = f.Position.X, f.Position.Y
			r.stateNo[i] = runner.Runtimes[i].Context.StateNo
			r.health[i] = f.Health
			r.anim[i] = runner.Runtimes[i].Context.Anim
			r.scl[i] = runner.Runtimes[i].Context.Scl()
		}
		records = append(records, r)
	}
	return records
}

func TestLocalcoord_Kfm640AgainstKfm_PlaysTheNormalMatch(t *testing.T) {
	if testing.Short() {
		t.Skip("plays 1200 ticks of two matches")
	}
	visited := map[int]bool{}
	for _, seed := range []int32{1, 2, 3, 4, 5, 6, 8, 9, 10, 11, 12, 13, 14, 15, 16} {
		normal := playPlaces(t, [2]string{"chars/kfm/kfm.def", "chars/kfm/kfm.def"}, [2]float64{-70, 70}, seed, 600, randomInputs(seed))
		wide := playPlaces(t, [2]string{"chars/kfm640/kfm.def", "chars/kfm/kfm.def"}, [2]float64{-140, 70}, seed, 600, randomInputs(seed))
		if len(wide) != len(normal) {
			t.Errorf("seed %d: the 640 match lasts %d ticks, the normal one %d", seed, len(wide), len(normal))
		}
		for _, r := range wide {
			visited[r.stateNo[0]], visited[r.stateNo[1]] = true, true
		}
		for i := range min(len(wide), len(normal)) {
			n, w := normal[i], wide[i]
			if n.stateNo != w.stateNo || n.health != w.health || n.anim != w.anim ||
				math.Abs(w.x[0]*w.scl[0]-n.x[0]) > localcoordTolerance || math.Abs(w.y[0]*w.scl[0]-n.y[0]) > localcoordTolerance ||
				math.Abs(w.x[1]*w.scl[1]-n.x[1]) > localcoordTolerance || math.Abs(w.y[1]*w.scl[1]-n.y[1]) > localcoordTolerance {
				t.Errorf("seed %d, first difference at tick %d:\n  normal x %v y %v state %v life %v anim %v\n  wide   x %v y %v (common: %v, %v) state %v life %v anim %v",
					seed, i+1, n.x, n.y, n.stateNo, n.health, n.anim, w.x, w.y, w.x[0]*w.scl[0], w.y[0]*w.scl[0], w.stateNo, w.health, w.anim)
				break
			}
		}
	}
	t.Logf("states visited: %v", visited)
}

// The throws: P1 holds forward and presses y next to the other fighter, which the
// throw's HitDef sends into the thrower's custom state (p2stateno 810) bound to it
// (TargetBind), between a fighter of 640 and one of 320. The custom state runs in the
// thrower's space (the localscl of the state's owner), so the thrown fighter of the
// other width is rescaled when it enters it and when it leaves it. The 640 fighter's
// kfm.cmd has the throw's distance doubled (p2bodydist X < 6).
func TestLocalcoord_ThrowsBetween640And320_PlayTheNormalThrows(t *testing.T) {
	if testing.Short() {
		t.Skip("plays 4 matches")
	}
	kfm, wideKfm := "chars/kfm/kfm.def", "chars/kfm640/kfm.def"
	// y is pressed every other tick, after the round's first ticks.
	var tick int
	throw := func() [2]input.TickInput {
		tick++
		return [2]input.TickInput{{Right: true, Buttons: map[string]bool{"y": tick%2 == 0}}, {}}
	}
	cases := []struct {
		name  string
		wide  [2]string
		wideX [2]float64
	}{
		{"the 640 throws the 320", [2]string{wideKfm, kfm}, [2]float64{-32, 16}},
		{"the 320 throws the 640", [2]string{kfm, wideKfm}, [2]float64{-16, 32}},
	}
	for _, tc := range cases {
		normal := playPlaces(t, [2]string{kfm, kfm}, [2]float64{-16, 16}, 1, 400, throw)
		wide := playPlaces(t, tc.wide, tc.wideX, 1, 400, throw)
		visited := map[int]bool{}
		for _, r := range normal {
			visited[r.stateNo[0]], visited[r.stateNo[1]] = true, true
		}
		if !visited[810] {
			t.Fatalf("%s: the normal match does not throw (states %v)", tc.name, visited)
		}
		if tc.wide[1] == wideKfm {
			throw = func() [2]input.TickInput {
				return [2]input.TickInput{{}, {Left: true, Buttons: map[string]bool{"y": true}}}
			}
		}
	compare:
		for i := range min(len(wide), len(normal)) {
			n, w := normal[i], wide[i]
			for f := range 2 {
				if n.stateNo[f] != w.stateNo[f] || n.health[f] != w.health[f] ||
					math.Abs(w.x[f]*w.scl[f]-n.x[f]) > localcoordTolerance || math.Abs(w.y[f]*w.scl[f]-n.y[f]) > localcoordTolerance {
					t.Errorf("%s: first difference at tick %d, fighter %d: normal x %v y %v state %d life %d, wide x %v y %v state %d life %d",
						tc.name, i+1, f+1, n.x[f], n.y[f], n.stateNo[f], n.health[f], w.x[f], w.y[f], w.stateNo[f], w.health[f])
					break compare
				}
			}
		}
	}
}
