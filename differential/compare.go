package differential

import (
	"fmt"
	"math"
	"reflect"
)

// floatTolerance is how far apart two floats may be and still be equal:
// Ikemen GO stores float32.
const floatTolerance = 1e-3

// Divergence is the first field that differs between the two traces. Side is
// "P1" to "P4", or "" for a field of the round. Field is the JSON name of the
// field, "frame" for a frame one trace lacks, "t" for frames of different
// ticks, "h[1].x" for the second helper, and so on for what a Detail holds.
type Divergence struct {
	Tick           int
	Side           string
	Field          string
	Ikemen, Engine any
}

// Result is the outcome of a comparison: how many frames the longer trace
// has, how many are identical before the first divergence (the headline),
// how many are identical over the whole match, in any position, and the
// first divergence (nil when none).
type Result struct {
	Frames          int
	IdenticalFrames int
	MatchingFrames  int
	First           *Divergence
}

// Compare walks both traces in tick order. A frame missing from either side
// is a difference. The first difference ends IdenticalFrames; the walk goes
// on to count the MatchingFrames.
func Compare(ikemen, engine []Frame) Result {
	res := Result{Frames: max(len(ikemen), len(engine))}
	for i := 0; i < res.Frames; i++ {
		div := compareFrame(ikemen, engine, i)
		if div != nil {
			if res.First == nil {
				res.First = div
			}
			continue
		}
		res.MatchingFrames++
		if res.First == nil {
			res.IdenticalFrames++
		}
	}
	return res
}

func compareFrame(ikemen, engine []Frame, i int) *Divergence {
	if i >= len(ikemen) {
		return &Divergence{Tick: engine[i].Tick, Field: "frame", Ikemen: "missing", Engine: "present"}
	}
	if i >= len(engine) {
		return &Divergence{Tick: ikemen[i].Tick, Field: "frame", Ikemen: "present", Engine: "missing"}
	}
	ik, en := ikemen[i], engine[i]
	if ik.Tick != en.Tick {
		return &Divergence{Tick: ik.Tick, Field: "t", Ikemen: ik.Tick, Engine: en.Tick}
	}
	if ik.RoundState != en.RoundState {
		return &Divergence{Tick: ik.Tick, Field: "rs", Ikemen: ik.RoundState, Engine: en.RoundState}
	}
	if len(ik.P) != len(en.P) {
		return &Divergence{Tick: ik.Tick, Field: "p", Ikemen: len(ik.P), Engine: len(en.P)}
	}
	for player := range ik.P {
		field, a, b, differs := firstFieldDifference(ik.P[player], en.P[player])
		if differs {
			return &Divergence{Tick: ik.Tick, Side: fmt.Sprintf("P%d", player+1), Field: field, Ikemen: a, Engine: b}
		}
	}
	if ik.Detail == nil || en.Detail == nil {
		return nil // a trace recorded before the details were read
	}
	difference, differs := firstDetailDifference(ik.Detail, en.Detail)
	if differs {
		difference.Tick = ik.Tick
		return &difference
	}
	return nil
}

// firstFieldDifference finds the first field of a and b, in declaration
// order, that is not equal: floats within floatTolerance, the rest exactly.
func firstFieldDifference(a, b any) (field string, av, bv any, differs bool) {
	va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
	typ := va.Type()
	for i := 0; i < typ.NumField(); i++ {
		x, y := va.Field(i).Interface(), vb.Field(i).Interface()
		if !equalValues(x, y) {
			return typ.Field(i).Tag.Get("json"), x, y, true
		}
	}
	return "", nil, nil, false
}

func equalValues(x, y any) bool {
	fx, isFloat := x.(float64)
	if !isFloat {
		return x == y
	}
	return math.Abs(fx-y.(float64)) <= floatTolerance
}

// String is the report line of a comparison.
func (r Result) String() string {
	if r.First == nil {
		return fmt.Sprintf("%d frames identical", r.Frames)
	}
	d := r.First
	where := d.Side
	if where == "" {
		where = "round"
	}
	return fmt.Sprintf("%d of %d frames identical before the first divergence, %d of %d matching overall; first divergence at tick %d, %s %s: ikemen %v, engine %v",
		r.IdenticalFrames, r.Frames, r.MatchingFrames, r.Frames, d.Tick, where, d.Field, d.Ikemen, d.Engine)
}
