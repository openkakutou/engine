package differential

import (
	"path/filepath"
	"testing"

	"github.com/openkakutou/engine/v2/input"
)

func framesIn(states ...int) []Frame {
	var frames []Frame
	for _, state := range states {
		frames = append(frames, Frame{Tick: len(frames) + 1, RoundState: state})
	}
	return frames
}

func TestCheckLength_ATraceIsAsLongAsItsScriptUnlessTheRoundWasDecided(t *testing.T) {
	for _, tt := range []struct {
		name   string
		script int
		frames []Frame
		ok     bool
	}{
		{"as long", 4, framesIn(1, 2, 2, 2), true},
		{"cut in the fight", 5, framesIn(1, 2, 2, 2), false},
		{"longer than the script", 3, framesIn(1, 2, 2, 2), false},
		{"empty", 4, nil, false},
		{"the slow motion of a KO", 5 + 86, framesIn(1, 2, 3, 3, 3), true},
		{"cut after a KO, before the end", 6 + 86, framesIn(1, 2, 3, 3, 3), false},
		{"the match ended", 600, framesIn(1, 2, 3, 3, 4), true},
		{"two KOs, cut in the third round", 7 + 2*86, framesIn(2, 3, 4, 2, 3, 4, 2), true},
		{"two KOs, cut long before", 8 + 2*86, framesIn(2, 3, 4, 2, 3, 4, 2), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckLength(Match{Script: make([][MaxPlayers]input.TickInput, tt.script)}, tt.frames)
			if (err == nil) != tt.ok {
				t.Errorf("error = %v, want none: %v", err, tt.ok)
			}
		})
	}
}

// The recordings of the repository, those of the store included, that need no character to be read.
func TestCheckLength_NoCommittedRecordingIsCutShort(t *testing.T) {
	for _, pattern := range []string{"../testdata/differential/*/match.json", filepath.Join(storeDir, "*", matchFile)} {
		files, err := filepath.Glob(pattern)
		if err != nil || len(files) == 0 {
			t.Fatalf("%s: %v, %v", pattern, files, err)
		}
		for _, file := range files {
			dir := filepath.Dir(file)
			m, err := LoadMatch(dir)
			if err != nil {
				t.Fatal(err)
			}
			frames, err := matchTrace(dir)
			if err != nil {
				t.Errorf("%s: %v", dir, err)
				continue
			}
			err = CheckLength(m, frames)
			if err != nil {
				t.Errorf("%s: %v", dir, err)
			}
		}
	}
}
