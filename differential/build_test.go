package differential

import (
	"io"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/input"
)

// The matches built for Kung Fu Man are played by the engine as they were written, and show most
// of his attacks.
func TestBuildMatches_ShowTheMovesOfACharacter(t *testing.T) {
	if testing.Short() {
		t.Skip("plays a few hundred attempts")
	}
	store := t.TempDir()
	dirs, err := BuildMatches(BuildOptions{Dir: store, Name: "kfm", P1: "chars/kfm/kfm.def", P2: "chars/kfm/kfm.def", ReferenceDir: referenceDir, Seed: 1, Matches: 4, Ticks: 3600}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) == 0 {
		t.Fatal("no match was made")
	}
	for _, dir := range dirs {
		m, err := LoadMatch(dir)
		if err != nil {
			t.Fatal(err)
		}
		frames, err := RunEngine(m, referenceDir)
		if err != nil {
			t.Fatal(err)
		}
		if len(frames) != len(m.Script) {
			t.Errorf("%s: %d frames for a script of %d: the match ends early", dir, len(frames), len(m.Script))
		}
		if err := WriteTraceFile(filepath.Join(dir, traceFile), frames); err != nil {
			t.Fatal(err)
		}
	}
	coverage, err := MeasureCoverage([]string{store}, referenceDir)
	if err != nil {
		t.Fatal(err)
	}
	const leastEntered, leastTouching = 32, 25
	count := coverage.Characters["chars/kfm/kfm.def"].Count(Usual)
	if count.Entered < leastEntered || count.Touched < leastTouching {
		t.Errorf("%+v, want at least %d entered and %d touching", count, leastEntered, leastTouching)
	}
	for _, situation := range []string{"standing fighter hit", "crouching fighter hit", "fighter hit in the air", "guarded standing", "guarded crouching"} {
		if len(coverage.Situations[situation]) == 0 {
			t.Errorf("no %s", situation)
		}
	}
}

func TestBuildMatches_FailsForACharacterThatIsNotThere(t *testing.T) {
	_, err := BuildMatches(BuildOptions{Dir: t.TempDir(), Name: "x", P1: "chars/nobody/nobody.def", P2: "chars/kfm/kfm.def", ReferenceDir: referenceDir}, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "nobody") {
		t.Errorf("error = %v, want one naming the character", err)
	}
}

func TestScriptText_IsReadBackAsWritten(t *testing.T) {
	right := input.TickInput{Right: true, Buttons: map[string]bool{"a": true, "b": false}}
	script := []scriptFrame{{}, {}, {inputs: [2]input.TickInput{right, {Down: true}}, note: "a move"}, {inputs: [2]input.TickInput{right, {Down: true}}}}
	text := scriptText(script)
	if !strings.Contains(text, "# tick 3: a move\n2 Ra D\n") {
		t.Errorf("script:\n%s", text)
	}
	frames, err := ParseScript(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	if len(frames) != 4 || !frames[2][0].Right || !frames[2][0].Buttons["a"] || !frames[3][1].Down {
		t.Errorf("read back as %+v", frames)
	}
}

// A match played on from a copy goes as it would have, and leaves the first one as it was.
func TestCopyOf_IsPlayedOnApart(t *testing.T) {
	b := &builder{options: BuildOptions{P1: "chars/kfm/kfm.def", P2: "chars/kfm/kfm.def", ReferenceDir: referenceDir, Seed: 1}, log: io.Discard, done: map[showing]bool{}}
	if err := b.load(); err != nil {
		t.Fatal(err)
	}
	start, err := b.begin(b.match)
	if err != nil {
		t.Fatal(err)
	}
	palm := attempt{distance: near, links: []link{{command: "~D, DF, F, x"}}}
	before := start.duel.frame()
	play := func() []scriptFrame {
		copied := start.copyOf()
		if err := copied.make(palm); err != nil {
			t.Fatal(err)
		}
		return copied.script
	}
	first, second := play(), play()
	if !reflect.DeepEqual(first, second) {
		t.Errorf("two copies went %d and %d ticks, want the same", len(first), len(second))
	}
	if !reflect.DeepEqual(before, start.duel.frame()) {
		t.Error("the match copied from has changed")
	}
}
