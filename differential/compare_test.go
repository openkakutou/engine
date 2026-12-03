package differential

import (
	"strings"
	"testing"
)

func frames(n int) []Frame {
	out := make([]Frame, n)
	for i := range out {
		out[i] = Frame{Tick: i + 1, RoundState: 2, P: []Fighter{{X: -70, Life: 1000}, {X: 70, Life: 1000}}}
	}
	return out
}

func TestCompare_IdenticalTraces(t *testing.T) {
	res := Compare(frames(5), frames(5))
	if res.Frames != 5 || res.IdenticalFrames != 5 || res.MatchingFrames != 5 || res.First != nil {
		t.Errorf("result = %+v, want 5 frames all identical", res)
	}
	if !strings.Contains(res.String(), "5 frames identical") {
		t.Errorf("report %q does not say all frames are identical", res.String())
	}
}

func TestCompare_ReportsTheFirstDivergence(t *testing.T) {
	ik, en := frames(10), frames(10)
	en[3].P[1].VelX = 2.5
	en[6].P[0].Life = 900 // later, not reported
	res := Compare(ik, en)
	want := Divergence{Tick: 4, Side: "P2", Field: "vx", Ikemen: 0.0, Engine: 2.5}
	if res.IdenticalFrames != 3 || res.MatchingFrames != 8 || res.First == nil || *res.First != want {
		t.Errorf("result = %+v first %+v, want 3 identical then %+v", res, res.First, want)
	}
	report := res.String()
	for _, part := range []string{"3 of 10", "8 of 10 matching", "tick 4", "P2", "vx", "ikemen 0", "engine 2.5"} {
		if !strings.Contains(report, part) {
			t.Errorf("report %q lacks %q", report, part)
		}
	}
}

// Frames that match after the first divergence count in MatchingFrames, not
// in IdenticalFrames; a missing frame never matches.
func TestCompare_MatchingFramesCountsEveryEqualFrameAnywhere(t *testing.T) {
	ik, en := frames(6), frames(4)
	en[0].P[0].Life = 1 // frame 1 differs
	// frames 2-4 equal, frames 5-6 missing from the engine.
	res := Compare(ik, en)
	if res.IdenticalFrames != 0 || res.MatchingFrames != 3 || res.Frames != 6 {
		t.Errorf("result = %+v, want 0 identical, 3 matching of 6", res)
	}
}

func TestCompare_FloatsEqualWithinAThousandth(t *testing.T) {
	ik, en := frames(2), frames(2)
	en[0].P[0].X += 0.0009
	en[1].P[0].X += 0.0011
	res := Compare(ik, en)
	if res.IdenticalFrames != 1 || res.First == nil || res.First.Tick != 2 || res.First.Field != "x" {
		t.Errorf("result = %+v, want frame 1 identical and frame 2 diverging on x", res)
	}
}

func TestCompare_RoundStateDivergenceHasNoSide(t *testing.T) {
	ik, en := frames(3), frames(3)
	en[1].RoundState = 1
	res := Compare(ik, en)
	if res.First == nil || res.First.Side != "" || res.First.Field != "rs" || res.IdenticalFrames != 1 {
		t.Errorf("result = %+v first %+v, want a rs divergence at frame 2", res, res.First)
	}
}

func TestCompare_StringsAndBoolsExactly(t *testing.T) {
	ik, en := frames(2), frames(2)
	en[1].P[0].MoveType = "A"
	if res := Compare(ik, en); res.First == nil || res.First.Field != "mt" {
		t.Errorf("first = %+v, want mt", res.First)
	}
	en = frames(2)
	en[0].P[1].Ctrl = true
	if res := Compare(ik, en); res.First == nil || res.First.Field != "ctrl" || res.IdenticalFrames != 0 {
		t.Errorf("first = %+v, want ctrl at frame 1", res.First)
	}
}

func TestCompare_MissingFrameIsADivergence(t *testing.T) {
	short := Compare(frames(5), frames(3))
	if short.IdenticalFrames != 3 || short.Frames != 5 || short.First == nil || short.First.Tick != 4 || short.First.Field != "frame" {
		t.Errorf("engine short: %+v first %+v", short, short.First)
	}
	long := Compare(frames(3), frames(5))
	if long.IdenticalFrames != 3 || long.Frames != 5 || long.First == nil || long.First.Tick != 4 || long.First.Field != "frame" {
		t.Errorf("ikemen short: %+v first %+v", long, long.First)
	}
}

func TestCompare_MismatchedTicksAreADivergence(t *testing.T) {
	ik, en := frames(3), frames(3)
	en[2].Tick = 9
	res := Compare(ik, en)
	if res.IdenticalFrames != 2 || res.First == nil || res.First.Field != "t" {
		t.Errorf("result = %+v first %+v, want t divergence at frame 3", res, res.First)
	}
}

func TestCompare_NothingToCompare(t *testing.T) {
	res := Compare(nil, nil)
	if res.Frames != 0 || res.IdenticalFrames != 0 || res.First != nil {
		t.Errorf("result = %+v, want all zero", res)
	}
}

func teamFrames(n int) []Frame {
	out := frames(n)
	for i := range out {
		out[i].P = append(out[i].P, Fighter{X: -95, Life: 1000}, Fighter{X: 95, Life: 1000})
	}
	return out
}

func TestCompare_ReportsTheFirstDivergenceOfAPartner(t *testing.T) {
	ik, en := teamFrames(6), teamFrames(6)
	en[2].P[3].Life = 900
	res := Compare(ik, en)
	want := Divergence{Tick: 3, Side: "P4", Field: "life", Ikemen: 1000, Engine: 900}
	if res.First == nil || *res.First != want || res.IdenticalFrames != 2 || res.MatchingFrames != 5 {
		t.Errorf("result = %+v first %+v, want 2 identical then %+v", res, res.First, want)
	}
}

func TestCompare_DifferentNumbersOfFightersIsADivergenceOfTheFrame(t *testing.T) {
	res := Compare(teamFrames(3), frames(3))
	want := Divergence{Tick: 1, Field: "p", Ikemen: 4, Engine: 2}
	if res.First == nil || *res.First != want || res.MatchingFrames != 0 {
		t.Errorf("result = %+v first %+v, want no matching frame and %+v", res, res.First, want)
	}
}
