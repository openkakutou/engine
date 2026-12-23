package differential

import (
	"bytes"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
)

const stdoutFixture = "../testdata/differential/fixtures/ikemen-stdout-kfm.txt"

func TestParseStdout_RealIkemenOutput(t *testing.T) {
	f, err := os.Open(stdoutFixture)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	frames, err := ParseStdout(f)
	if err != nil {
		t.Fatalf("ParseStdout: %v", err)
	}
	if len(frames) != 504 {
		t.Fatalf("got %d frames, want 504 (the fixture has 504 IKEMEN_DUMP lines)", len(frames))
	}
	for i, fr := range frames {
		if fr.Tick != i+1 {
			t.Fatalf("frame %d has tick %d, want %d", i, fr.Tick, i+1)
		}
	}
	// Values read off the fixture's lines: the intro, and kfm walking right.
	first := frames[0]
	if first.RoundState != 0 || first.P[0].StateNo != 191 || first.P[0].Anim != 190 || first.P[1].X != 70 || first.P[0].MoveType != "I" || first.P[0].StateType != "S" || first.P[0].Ctrl {
		t.Errorf("frame 1 = %+v, want the intro in state 191, anim 190", first)
	}
	walk := frames[301] // t=302
	p1 := walk.P[0]
	if walk.RoundState != 2 || p1.StateNo != 20 || p1.Anim != 20 || p1.AnimElem != 1 || !p1.Ctrl || p1.Life != 1000 {
		t.Errorf("frame 302 P1 = %+v, want state 20 anim 20 element 1 in control", p1)
	}
	if math.Abs(p1.VelX-2.04) > 1e-5 || math.Abs(p1.X+65.2) > 1e-5 {
		t.Errorf("frame 302 P1 vx, x = %v, %v, want 2.04, -65.2", p1.VelX, p1.X)
	}
	last := frames[503].P[1]
	if last.Life != 974 || last.Power != 15 {
		t.Errorf("frame 504 P2 life, power = %d, %d, want 974, 15", last.Life, last.Power)
	}
}

func TestParseStdout_IgnoresEveryLineWithoutThePrefix(t *testing.T) {
	src := "Check A\nnot IKEMEN_DUMP: at the start\nIKEMEN_DUMP:{\"t\":7,\"rs\":2,\"p\":[{\"st\":5},{\"x\":1.5}]}\n\n"
	frames, err := ParseStdout(strings.NewReader(src))
	if err != nil {
		t.Fatalf("ParseStdout: %v", err)
	}
	if len(frames) != 1 || frames[0].Tick != 7 || frames[0].P[0].StateNo != 5 || frames[0].P[1].X != 1.5 {
		t.Errorf("frames = %+v, want the one dump line", frames)
	}
}

func TestParseStdout_NoDumpLineIsAnError(t *testing.T) {
	if _, err := ParseStdout(strings.NewReader("Check A\nCheck B\n")); err == nil {
		t.Error("want an error when the output holds no IKEMEN_DUMP line")
	}
}

func TestParseStdout_MalformedDumpNamesItsLine(t *testing.T) {
	_, err := ParseStdout(strings.NewReader("hello\nIKEMEN_DUMP:{oops\n"))
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("error = %v, want one naming line 2", err)
	}
}

func TestTraceJSONLines_RoundTrip(t *testing.T) {
	in := []Frame{
		{Tick: 1, RoundState: 0, P: []Fighter{{StateNo: 191, X: -70, MoveType: "I", StateType: "S"}, {X: 70, Ctrl: true}}},
		{Tick: 2, RoundState: 2, P: []Fighter{{VelY: -1.5, Life: 974, MoveGuarded: 3}, {}}},
		{Tick: 3, RoundState: 2, P: []Fighter{{}, {}, {Life: 800, X: -95}, {Anim: 5, X: 95}}},
	}
	var buf bytes.Buffer
	if err := WriteTrace(&buf, in); err != nil {
		t.Fatalf("WriteTrace: %v", err)
	}
	if n := strings.Count(buf.String(), "\n"); n != 3 {
		t.Errorf("wrote %d lines, want 3", n)
	}
	out, err := ReadTrace(&buf)
	if err != nil {
		t.Fatalf("ReadTrace: %v", err)
	}
	if !reflect.DeepEqual(out, in) {
		t.Errorf("read back %+v, want %+v", out, in)
	}
}

func TestReadTrace_RejectsMalformedAndUnknownFields(t *testing.T) {
	for name, src := range map[string]string{
		"not json":      "{\"t\":1}\nnope\n",
		"unknown field": "{\"t\":1,\"zz\":2}\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := ReadTrace(strings.NewReader(src)); err == nil {
				t.Error("want an error")
			}
		})
	}
}

func TestReadTrace_NamesTheLineOfAnError(t *testing.T) {
	_, err := ReadTrace(strings.NewReader("{\"t\":1}\n\n{bad\n"))
	if err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Errorf("error = %v, want one naming line 3", err)
	}
}

// Ikemen GO dumps once per turn of its main loop, and the KO slow motion runs
// several turns for one tick (round.slow_time, system.go:2985-2994): the tick
// then appears again with the same value of gameTime. Only the first dump of a
// tick is the tick's, the state the engine reports for it; a later one has
// already run the next action.
func TestParseStdout_KeepsTheFirstDumpOfATickTheSlowMotionRepeats(t *testing.T) {
	src := `IKEMEN_DUMP:{"t":5,"rs":2,"p":[]}
IKEMEN_DUMP:{"t":6,"rs":3,"p":[{"st":2}]}
IKEMEN_DUMP:{"t":6,"rs":3,"p":[{"st":3}]}
IKEMEN_DUMP:{"t":6,"rs":3,"p":[{"st":3}]}
IKEMEN_DUMP:{"t":7,"rs":3,"p":[{"st":3}]}
`
	frames, err := ParseStdout(strings.NewReader(src))
	if err != nil {
		t.Fatalf("ParseStdout: %v", err)
	}
	var ticks []int
	for _, f := range frames {
		ticks = append(ticks, f.Tick)
	}
	if len(ticks) != 3 || ticks[0] != 5 || ticks[1] != 6 || ticks[2] != 7 {
		t.Fatalf("ticks = %v, want [5 6 7]", ticks)
	}
	if st := frames[1].P[0].StateNo; st != 2 {
		t.Errorf("tick 6 kept the dump with state %d, want the first, 2", st)
	}
}
