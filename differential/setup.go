package differential

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/openkakutou/engine/v2/round"
)

// Setup is what the recorder passes to Ikemen GO for a match: the paths of
// both characters and of the stage, relative to its folder.
type Setup struct {
	P1, P2, Stage string
}

// CheckSetup checks the Ikemen GO folder against the match before a
// recording: the stage's bounds and start positions, and the fight.def's
// [Round] timings, must be the ones the engine run uses. A timing the
// fight.def leaves out is Ikemen GO's default, and a 0 in match.json stands
// for that default too.
func CheckSetup(m Match, ikemenDir string) (Setup, error) {
	setup := Setup{P1: m.P1, P2: m.P2, Stage: m.Stage}
	for _, def := range []string{m.P1, m.P2} {
		if !strings.HasPrefix(def, "chars/") {
			return setup, fmt.Errorf("character %q must be under chars/", def)
		}
	}
	if err := checkStage(m, filepath.Join(ikemenDir, m.Stage)); err != nil {
		return setup, err
	}
	if err := checkRoundTimings(m, filepath.Join(ikemenDir, "data", "fight.def")); err != nil {
		return setup, err
	}
	return setup, nil
}

func checkStage(m Match, path string) error {
	values, err := readDefSection(path, "PlayerInfo")
	if err != nil {
		return err
	}
	wanted := []struct {
		key   string
		value float64
	}{
		{"leftbound", float64(m.LeftBound)},
		{"rightbound", float64(m.RightBound)},
		{"p1startx", m.P1X},
		{"p2startx", m.P2X},
	}
	for _, w := range wanted {
		text, ok := values[w.key]
		if !ok {
			return fmt.Errorf("%s: [PlayerInfo] has no %s", path, w.key)
		}
		found, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return fmt.Errorf("%s: %s = %q is not a number", path, w.key, text)
		}
		if found != w.value {
			return fmt.Errorf("%s: %s = %v, match.json has %v", path, w.key, found, w.value)
		}
	}
	return nil
}

func checkRoundTimings(m Match, path string) error {
	values, err := readDefSection(path, "Round")
	if err != nil {
		return err
	}
	defaults := round.DefaultTimings
	timings := m.Timings.round()
	wanted := []struct {
		key             string
		value, fallback int
	}{
		{"start.waittime", timings.StartWaitTime, defaults.StartWaitTime},
		{"ctrl.time", timings.CtrlTime, defaults.CtrlTime},
		{"over.waittime", timings.OverWaitTime, defaults.OverWaitTime},
		{"over.wintime", timings.OverWinTime, defaults.OverWinTime},
		{"over.time", timings.OverTime, defaults.OverTime},
	}
	for _, w := range wanted {
		found := w.fallback
		if text, ok := values[w.key]; ok {
			found, err = strconv.Atoi(text)
			if err != nil {
				return fmt.Errorf("%s: %s = %q is not a whole number", path, w.key, text)
			}
		}
		if found != w.value {
			return fmt.Errorf("%s: [Round] %s = %d (Ikemen GO's value), match.json has %d", path, w.key, found, w.value)
		}
	}
	return nil
}

// readDefSection reads the "key = value" lines of one section of an Ikemen
// GO .def file: keys lower-cased, comments (";") cut. A section is looked up
// by name without case.
func readDefSection(path, section string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	defer f.Close()
	values := map[string]string{}
	inSection := false
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line, _, _ := strings.Cut(scanner.Text(), ";")
		line = strings.TrimSpace(line)
		if name, ok := strings.CutPrefix(line, "["); ok {
			name, _, _ = strings.Cut(name, "]")
			inSection = strings.EqualFold(strings.TrimSpace(name), section)
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if inSection && ok {
			values[strings.ToLower(strings.TrimSpace(key))] = strings.TrimSpace(value)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return values, nil
}
