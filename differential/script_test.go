package differential

import (
	"strings"
	"testing"
)

func TestParseScript_ExpandsRunsIntoOneEntryPerFrame(t *testing.T) {
	src := "# walk then punch\n2 R -\n\n1 UR a  # jump forward\n"
	got, err := ParseScript(strings.NewReader(src))
	if err != nil {
		t.Fatalf("ParseScript: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d frames, want 3", len(got))
	}
	for i := 0; i < 2; i++ {
		if !got[i][0].Right || got[i][0].Up || got[i][1].Right {
			t.Errorf("frame %d = %+v, want P1 right only", i, got[i])
		}
	}
	p1, p2 := got[2][0], got[2][1]
	if !p1.Up || !p1.Right || p1.Down || p1.Left {
		t.Errorf("frame 2 P1 = %+v, want up+right", p1)
	}
	if !p2.Buttons["a"] || p2.Up || p2.Right {
		t.Errorf("frame 2 P2 = %+v, want button a only", p2)
	}
}

func TestParseScript_AcceptsSeveralButtonsAndAllDirections(t *testing.T) {
	got, err := ParseScript(strings.NewReader("1 UDLRabcxyzs -\n"))
	if err != nil {
		t.Fatalf("ParseScript: %v", err)
	}
	p1 := got[0][0]
	if !(p1.Up && p1.Down && p1.Left && p1.Right) {
		t.Errorf("directions = %+v, want all four", p1)
	}
	for _, b := range []string{"a", "b", "c", "x", "y", "z", "s"} {
		if !p1.Buttons[b] {
			t.Errorf("button %q not held", b)
		}
	}
	p2 := got[0][1]
	if p2.Up || p2.Down || p2.Left || p2.Right || len(p2.Buttons) != 0 {
		t.Errorf("P2 = %+v, want nothing held", p2)
	}
}

func TestParseScript_CommentsAndBlankLinesGiveNoFrames(t *testing.T) {
	got, err := ParseScript(strings.NewReader("# nothing\n\n   \n"))
	if err != nil {
		t.Fatalf("ParseScript: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %d frames, want 0", len(got))
	}
}

func TestParseScript_ReportsTheLineOfAnError(t *testing.T) {
	cases := map[string]string{
		"unknown letter":     "1 - -\n3 Q -\n",
		"zero count":         "0 R -\n",
		"negative count":     "-4 R -\n",
		"count not a number": "x R -\n",
		"missing field":      "1 R\n",
		"extra field":        "1 R - -\n",
		"dash with letters":  "1 -R -\n",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := ParseScript(strings.NewReader(src))
			if err == nil {
				t.Fatal("want an error")
			}
			line := "line 1"
			if name == "unknown letter" {
				line = "line 2"
			}
			if !strings.Contains(err.Error(), line) {
				t.Errorf("error %q does not name %s", err, line)
			}
		})
	}
}

func TestParseScript_FivePlayerFieldsGiveFourPlayers(t *testing.T) {
	got, err := ParseScript(strings.NewReader("2 R L a w\n1 - - - -\n"))
	if err != nil {
		t.Fatalf("ParseScript: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d frames, want 3", len(got))
	}
	if !got[0][0].Right || !got[0][1].Left || !got[0][2].Buttons["a"] || !got[0][3].Buttons["w"] {
		t.Errorf("frame 0 = %+v, want P1 R, P2 L, P3 a, P4 w", got[0])
	}
	if got[2][3].Buttons["w"] || got[2][2].Buttons["a"] {
		t.Errorf("frame 2 = %+v, want nothing held", got[2])
	}
}

func TestParseScript_TwoPlayerLineLeavesTheTeammatesAtRest(t *testing.T) {
	got, err := ParseScript(strings.NewReader("1 UR a\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, player := range []int{2, 3} {
		in := got[0][player]
		if in.Up || in.Down || in.Left || in.Right || len(in.Buttons) != 0 {
			t.Errorf("P%d = %+v, want nothing held", player+1, in)
		}
	}
}

func TestParseScript_RejectsAFourFieldLineAndNamesIt(t *testing.T) {
	_, err := ParseScript(strings.NewReader("1 - -\n1 - - - \n"))
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("error = %v, want one naming line 2", err)
	}
}

func TestParseScript_RejectsAnUnknownLetterOfAThirdPlayer(t *testing.T) {
	_, err := ParseScript(strings.NewReader("1 - - Q -\n"))
	if err == nil || !strings.Contains(err.Error(), "Q") {
		t.Errorf("error = %v, want one naming the letter Q", err)
	}
}

// A line "sync" is where a Turns match loads the next member: no frame, its place kept for the replay, whose
// sync chunk the real program looks for (v1.0.0, netplay.go:1102-1125).
func TestParseSyncedScript_KeepsThePlacesOfTheSyncLines(t *testing.T) {
	src := "2 R -\nsync\n1 x -\n"
	frames, syncs, err := parseSyncedScript(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(frames) != 3 || len(syncs) != 1 || syncs[0] != 2 {
		t.Fatalf("%d frames, syncs %v, want 3 and one at 2", len(frames), syncs)
	}
	plain, synced := EncodeReplay(frames, 7), EncodeReplay(frames, 7, syncs...)
	if got := strings.Count(string(synced), "IKRPLSYN"); got != 2 || len(synced) != len(plain)+16 {
		t.Errorf("%d sync chunks in %d bytes, want 2 in %d", got, len(synced), len(plain)+16)
	}
	if _, err := ParseScript(strings.NewReader(src)); err == nil {
		t.Error("ParseScript takes a sync line, which its result cannot tell")
	}
}
