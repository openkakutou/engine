package differential

import (
	"bufio"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/openkakutou/engine/v2/round"
)

// Setup is what the recorder passes to Ikemen GO for a match: the paths of
// the characters (P1 to P4, "" for a player the match lacks) and of the
// stage, relative to its folder, and the -tmode1 and -tmode2 numbers (0 in a
// one-on-one match).
type Setup struct {
	Players [MaxPlayers]string
	Stage   string
	TMode   [2]int
}

// ikemenTModes are the numbers Ikemen GO's -tmode1 and -tmode2 take
// (external/script/main.lua:1100-1103, TM_Simul, TM_Turns and TM_Tag, system.go:208-216).
var ikemenTModes = map[string]int{tmodeSimul: 1, tmodeTurns: 2, tmodeTag: 3}

// CheckSetup checks the Ikemen GO folder against the match before a
// recording: the stage's bounds and start positions, and the fight.def's
// [Round] timings, must be the ones the engine run uses. A timing the
// fight.def leaves out is Ikemen GO's default, and a 0 in match.json stands
// for that default too.
func CheckSetup(m Match, ikemenDir string) (Setup, error) {
	setup := Setup{Stage: m.Stage}
	for player, def := range m.Characters() {
		if !filepath.IsLocal(def) {
			return setup, fmt.Errorf("character %q leaves the characters' folder", def)
		}
		setup.Players[player] = charactersFolder + def
		if inReference(def) {
			setup.Players[player] = def
		}
	}
	for side, mode := range m.TModes() {
		setup.TMode[side] = ikemenTModes[mode]
	}
	if err := checkStage(m, filepath.Join(ikemenDir, m.Stage)); err != nil {
		return setup, err
	}
	if err := checkRoundTimings(m, filepath.Join(ikemenDir, "data", "fight.def")); err != nil {
		return setup, err
	}
	return setup, nil
}

// defaultPartnerSpacing is Ikemen GO's stage default for a partner's distance
// from the player before it (src/stage.go:1162).
const defaultPartnerSpacing = 25

// stageValueWanted is a [PlayerInfo] key and the value match.json has for it.
type stageValueWanted struct {
	key   string
	value float64
}

func checkStage(m Match, path string) error {
	values, err := readDefSection(path, "PlayerInfo")
	if err != nil {
		return err
	}
	wanted := []stageValueWanted{
		{"leftbound", float64(m.LeftBound)},
		{"rightbound", float64(m.RightBound)},
	}
	for player, x := range m.StartXs() {
		wanted = append(wanted, stageValueWanted{fmt.Sprintf("p%dstartx", player+1), x})
	}
	if err := checkValues(values, wanted, path); err != nil {
		return err
	}
	return checkCamera(m, path)
}

// checkValues checks the numbers of a section against those wanted.
func checkValues(values map[string]string, wanted []stageValueWanted, path string) error {
	for _, w := range wanted {
		found, err := stageValue(values, w.key, path)
		if err != nil {
			return err
		}
		if found != w.value {
			return fmt.Errorf("%s: %s = %v, match.json has %v", path, w.key, found, w.value)
		}
	}
	return nil
}

// checkCamera checks the camera of match.json, or stage0's when it gives none,
// against the stage. The keys a stage leaves out have Ikemen GO's defaults.
func checkCamera(m Match, path string) error {
	camera := matchCamera{stage: m.Camera}
	want := camera.bounds()
	sections := []struct {
		name     string
		defaults map[string]string
		wanted   []stageValueWanted
	}{
		{"Camera", map[string]string{"boundleft": "0", "boundright": "0", "tension": "50",
			"boundhigh": "0", "boundlow": "0", "verticalfollow": "0.2", "floortension": "0"}, []stageValueWanted{
			{"boundleft", float64(want.BoundLeft)}, {"boundright", float64(want.BoundRight)}, {"tension", float64(want.Tension)},
			{"boundhigh", float64(want.BoundHigh)}, {"boundlow", float64(want.BoundLow)}, {"verticalfollow", roundedFloat32(want.VerticalFollow)},
			{"floortension", float64(want.FloorTension)}}},
		{"StageInfo", map[string]string{"zoffset": "0"}, []stageValueWanted{{"zoffset", float64(want.GroundLevel)}}},
		{"Bound", map[string]string{"screenleft": "15", "screenright": "15"}, []stageValueWanted{
			{"screenleft", float64(want.ScreenMargin)}, {"screenright", float64(want.ScreenMargin)}}},
	}
	for _, section := range sections {
		values, err := readDefSection(path, section.name)
		if err != nil {
			return err
		}
		maps.Copy(section.defaults, values)
		if err := checkValues(section.defaults, section.wanted, path); err != nil {
			return err
		}
	}
	return nil
}

// roundedFloat32 is v as it is written: 0.2, not the 0.20000000298 of a float32.
func roundedFloat32(v float32) float64 {
	return math.Round(float64(v)*1e6) / 1e6
}

// stageValue reads a number of [PlayerInfo]. A partner's start x that the
// stage leaves out is the one of the player before it on its side plus or
// minus partnerspacing, away from the other side (src/stage.go:1348-1352).
func stageValue(values map[string]string, key, path string) (float64, error) {
	text, ok := values[key]
	if !ok {
		return partnerDefault(values, key, path)
	}
	found, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, fmt.Errorf("%s: %s = %q is not a number", path, key, text)
	}
	return found, nil
}

func partnerDefault(values map[string]string, key, path string) (float64, error) {
	var before string
	var direction float64
	switch key {
	case "p3startx":
		before, direction = "p1startx", -1
	case "p4startx":
		before, direction = "p2startx", 1
	default:
		return 0, fmt.Errorf("%s: [PlayerInfo] has no %s", path, key)
	}
	start, err := stageValue(values, before, path)
	if err != nil {
		return 0, err
	}
	spacing := float64(defaultPartnerSpacing)
	if text, ok := values["partnerspacing"]; ok {
		spacing, err = strconv.ParseFloat(text, 64)
		if err != nil {
			return 0, fmt.Errorf("%s: partnerspacing = %q is not a number", path, text)
		}
	}
	return start + direction*spacing, nil
}

// ikemenDefaultTimings are the values Ikemen GO's code gives a [Round] key the
// fight.def leaves out (fightscreen.go:3301-3312, commit 54d4148a).
var ikemenDefaultTimings = round.Timings{StartWaitTime: 30, CtrlTime: 30, OverWaitTime: 45, OverWinTime: 45, OverTime: 210, CallTime: 60, OverHitTime: 10, OverForceWinTime: 900}

func checkRoundTimings(m Match, path string) error {
	values, err := readDefSection(path, "Round")
	if err != nil {
		return err
	}
	defaults := ikemenDefaultTimings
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
		{"callfight.time", timings.CallTime, defaults.CallTime},
		{"over.hittime", orDefault(timings.OverHitTime, defaults.OverHitTime), defaults.OverHitTime},
		{"over.forcewintime", orDefault(timings.OverForceWinTime, defaults.OverForceWinTime), defaults.OverForceWinTime},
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

// orDefault is value, or def when value is 0 (a timing match.json leaves out).
func orDefault(value, def int) int {
	if value == 0 {
		return def
	}
	return value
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
