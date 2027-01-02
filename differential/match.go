package differential

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/round"
)

// Files of a match folder under testdata/differential.
const (
	matchFile    = "match.json"
	inputsFile   = "inputs.txt"
	traceFile    = "ikemen.jsonl"
	baselineFile = "baseline.json"
	// compressedSuffix ends the name of a trace kept compressed.
	compressedSuffix = ".gz"
)

// Timings are the round's announcement times, as a fight.def's [Round]
// section gives them; a zero value is Ikemen GO's default.
type Timings struct {
	StartWaitTime int `json:"startWaitTime"`
	CtrlTime      int `json:"ctrlTime"`
	OverWaitTime  int `json:"overWaitTime"`
	OverWinTime   int `json:"overWinTime"`
	OverTime      int `json:"overTime"`
	CallTime      int `json:"callTime"`
	// OverHitTime and OverForceWinTime are over.hittime (10) and
	// over.forcewintime (900), which the round clock reads as well.
	OverHitTime      int `json:"overHitTime"`
	OverForceWinTime int `json:"overForceWinTime"`
	// Slow is the [Round]'s slow.time, slow.fadetime and slow.speed, the KO slow motion
	// the round clock counts frames in. Absent is the nightly's (60, 45, 0.25);
	// {"time": 0} is none.
	Slow *SlowTimings `json:"slow"`
	// FadeOutTime is fadeout.time, the round's fade out (30 when absent, the nightly's; 0 is none).
	FadeOutTime *int `json:"fadeOutTime"`
}

// SlowTimings is a fight.def's KO slow motion; a value left out is Ikemen GO's default
// (fightscreen.go:3303-3305, 3424-3432): the fade time 75% of the time, the speed 0.25.
type SlowTimings struct {
	Time     int      `json:"time"`
	FadeTime *int     `json:"fadeTime"`
	Speed    *float64 `json:"speed"`
}

// round is the slow motion the clock counts frames in.
func (s *SlowTimings) round() round.Slow {
	if s == nil {
		return round.Slow{Time: 60, FadeTime: 45, Speed: 0.25}
	}
	out := round.Slow{Time: s.Time, FadeTime: s.Time * 3 / 4, Speed: 0.25}
	if s.FadeTime != nil {
		out.FadeTime = min(*s.FadeTime, s.Time)
	}
	if s.Speed != nil {
		out.Speed = min(max(*s.Speed, 0.01), 1)
	}
	return out
}

// round is the timings with Ikemen GO's defaults for the zero values.
func (t Timings) round() round.Timings {
	out := round.Timings{
		StartWaitTime: t.StartWaitTime, CtrlTime: t.CtrlTime,
		OverWaitTime: t.OverWaitTime, OverWinTime: t.OverWinTime, OverTime: t.OverTime, CallTime: t.CallTime,
		OverHitTime: t.OverHitTime, OverForceWinTime: t.OverForceWinTime,
	}
	out.Slow = t.Slow.round()
	out.FadeOut = 30
	if t.FadeOutTime != nil {
		out.FadeOut = *t.FadeOutTime
	}
	defaults := round.DefaultTimings
	if out.StartWaitTime == 0 {
		out.StartWaitTime = defaults.StartWaitTime
	}
	if out.CtrlTime == 0 {
		out.CtrlTime = defaults.CtrlTime
	}
	if out.OverWaitTime == 0 {
		out.OverWaitTime = defaults.OverWaitTime
	}
	if out.OverWinTime == 0 {
		out.OverWinTime = defaults.OverWinTime
	}
	if out.OverTime == 0 {
		out.OverTime = defaults.OverTime
	}
	if out.CallTime == 0 {
		out.CallTime = defaults.CallTime
	}
	return out
}

// Team modes of a side, as match.json names them.
const (
	tmodeSimul = "simul"
	tmodeTag   = "tag"
	tmodeTurns = "turns"
)

// nightly4aa65050 is the one nightly a match of testdata is recorded on, as match.json names it.
const nightly4aa65050 = "nightly-4aa65050"

// MaxPlayers is how many players a match has: a team match is two against two.
const MaxPlayers = 4

// Match is one scripted match: who plays, where, and the inputs. P1 and P2
// are character .def paths relative to the reference folder
// (testdata/reference, standing for Ikemen GO's data/) when they start with
// "chars/", and to the chars folder of the player's collection when they do not
// (characterPath). A team match also
// has P3 (P1's partner), P4 (P2's partner) and the team mode of each side,
// TMode1 and TMode2: "simul", "tag" or "turns". P3X and P4X are the partners' start x
// positions as the stage gives them; the second member of a Turns side starts where the first did.
type Match struct {
	// RecordedOn is the program the match was recorded on when it is not v1.0.0: nightly4aa65050, which
	// has the five rules the engine corrects (docs/departures.md).
	RecordedOn string `json:"recordedOn"`
	// Mode is the game mode of Ikemen GO the match was recorded in, by the name setGameMode takes ("training"); empty is a
	// quick versus. The engine's own run plays none: only the games that play the mode read it.
	Mode   string `json:"mode"`
	P1     string `json:"p1"`
	P2     string `json:"p2"`
	P3     string `json:"p3"`
	P4     string `json:"p4"`
	TMode1 string `json:"tmode1"`
	TMode2 string `json:"tmode2"`
	// Stage is the stage .def as Ikemen GO names it (record.sh passes it to
	// -s and checks the bounds and start positions below against it).
	Stage      string  `json:"stage"`
	Seed       int32   `json:"seed"`
	P1X        float64 `json:"p1x"`
	P2X        float64 `json:"p2x"`
	P3X        float64 `json:"p3x"`
	P4X        float64 `json:"p4x"`
	LeftBound  int     `json:"leftbound"`
	RightBound int     `json:"rightbound"`
	Timings    Timings `json:"timings"`
	// AI is the level (1 to 8) of each one-on-one fighter driven by the real
	// program's computer (record.sh passes -p<n>.ai), 0 for a scripted one. The
	// engine plays it with Ikemen GO's button jamming and its cheated command,
	// both drawn from the match's seed (FighterRuntime.JamAI); the script's
	// keys for it are not read.
	AI [2]int `json:"ai"`
	// Rounds is how many rounds a side of a one-on-one match needs to win (0 and
	// 1: one): the engine goes on to the next round when one is over, the
	// fighters keeping their power. record.sh passes it as -rounds.
	Rounds int `json:"rounds"`
	// Time is the round's time in seconds (0: it never runs out within the script);
	// record.sh passes it as -time.
	Time int `json:"time"`
	// P1Life and P2Life are the life of each one-on-one fighter in round 1 only
	// (0: its character's own), as -p<n>.life gives it.
	P1Life int `json:"p1life"`
	P2Life int `json:"p2life"`
	// P1LifeMax and P2LifeMax are the most life of each one-on-one fighter, and what it
	// starts with (0: its character's own), as -p<n>.lifeMax gives it.
	P1LifeMax int `json:"p1lifeMax"`
	P2LifeMax int `json:"p2lifeMax"`
	// P1Power and P2Power are what each one-on-one fighter starts with (0: none), as
	// -p<n>.power gives it, brought down to its cap (system.go:4336).
	P1Power int `json:"p1power"`
	P2Power int `json:"p2power"`
	// MaxPower keeps the power of both fighters of a one-on-one match at its cap, as
	// Ikemen GO's -maxpowermode does (v1.0.0, main.lua:234, char.go:8802, system.go:4333).
	MaxPower bool `json:"maxPower"`

	// Score compares the points of each side (Detail.Score): the fighters load data/functions.zss, action.zss and
	// score.zss, whose bonuses the real program always gives. Only a one-on-one match can ask for it.
	Score bool `json:"score"`

	// Camera is what the camera reads of the stage; absent, it is stage0's.
	Camera *StageCamera `json:"camera"`
	// StageMusic is a stage that names a music: Ikemen GO draws one of the
	// match's random numbers when it starts it, before the first tick of each
	// round, whether the file is there or not (v1.0.0, music.go:390-466).
	StageMusic bool `json:"stageMusic"`

	// Collection is the root of the player's collection, where the characters
	// whose path does not start with "chars/" are (CollectionDir).
	Collection string `json:"-"`
	// Script is read from inputs.txt, not from match.json.
	Script [][MaxPlayers]input.TickInput `json:"-"`
	// Syncs are the "sync" lines of inputs.txt, as the number of frames before each.
	Syncs []int `json:"-"`
}

// IsTeam reports whether the match has partners: P3 and P4 play.
func (m Match) IsTeam() bool {
	return m.P3 != ""
}

// Characters are the .def paths of the players, P1 first: two for a
// one-on-one match, four for a team match.
func (m Match) Characters() []string {
	if m.IsTeam() {
		return []string{m.P1, m.P2, m.P3, m.P4}
	}
	return []string{m.P1, m.P2}
}

// StartXs are the start x positions of the players, in the order of
// Characters.
func (m Match) StartXs() []float64 {
	if m.IsTeam() {
		return []float64{m.P1X, m.P2X, m.P3X, m.P4X}
	}
	return []float64{m.P1X, m.P2X}
}

// TModes are the team modes of the two sides as match.json names them, ""
// for a one-on-one match.
func (m Match) TModes() [2]string {
	return [2]string{m.TMode1, m.TMode2}
}

// checkTeam checks that the keys of a team match come together: P3, P4 and a
// known team mode for each side, or none of them.
func (m Match) checkTeam(path string) error {
	if m.P3 == "" && m.P4 == "" && m.TMode1 == "" && m.TMode2 == "" {
		return nil
	}
	if m.P3 == "" || m.P4 == "" || m.TMode1 == "" || m.TMode2 == "" {
		return fmt.Errorf("%s: a team match needs p3, p4, tmode1 and tmode2 together", path)
	}
	for _, mode := range m.TModes() {
		if mode != tmodeSimul && mode != tmodeTag && mode != tmodeTurns {
			return fmt.Errorf("%s: team mode %q must be %q, %q or %q", path, mode, tmodeSimul, tmodeTag, tmodeTurns)
		}
	}
	return nil
}

// onV100 reports a match recorded on v1.0.0, the reference.
func (m Match) onV100() bool { return m.RecordedOn == "" }

// traceName is the file of the match's trace: one of the nightly bears its name.
func (m Match) traceName() string {
	if m.onV100() {
		return traceFile
	}
	return m.RecordedOn + ".jsonl"
}

// LoadMatch reads match.json and inputs.txt of a match folder.
func LoadMatch(dir string) (Match, error) {
	var m Match
	raw, err := os.ReadFile(filepath.Join(dir, matchFile))
	if err != nil {
		return m, fmt.Errorf("reading match: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&m); err != nil {
		return m, fmt.Errorf("parsing %s: %w", filepath.Join(dir, matchFile), err)
	}
	if m.P1 == "" || m.P2 == "" {
		return m, fmt.Errorf("%s: p1 and p2 are required", filepath.Join(dir, matchFile))
	}
	if !m.onV100() && m.RecordedOn != nightly4aa65050 {
		return m, fmt.Errorf("%s: recordedOn %q must be %q, or absent for v1.0.0", filepath.Join(dir, matchFile), m.RecordedOn, nightly4aa65050)
	}
	if err := m.checkTeam(filepath.Join(dir, matchFile)); err != nil {
		return m, err
	}
	if m.LeftBound >= m.RightBound {
		return m, fmt.Errorf("%s: leftbound %d must be below rightbound %d (the stage bounds)", filepath.Join(dir, matchFile), m.LeftBound, m.RightBound)
	}
	if m.Stage == "" {
		return m, fmt.Errorf("%s: stage is required", filepath.Join(dir, matchFile))
	}
	m.Collection = CollectionDir()
	m.Script, m.Syncs, err = readScript(filepath.Join(dir, inputsFile))
	return m, err
}

func readScript(path string) ([][MaxPlayers]input.TickInput, []int, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("reading inputs: %w", err)
	}
	defer f.Close()
	script, syncs, err := parseSyncedScript(f)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(script) == 0 {
		return nil, nil, fmt.Errorf("%s: the script has no frame", path)
	}
	return script, syncs, nil
}

// Baseline is the pair of figures a match must keep: the frames identical
// before the first divergence, and the frames identical over the whole match.
type Baseline struct {
	IdenticalFrames int `json:"identicalFrames"`
	MatchingFrames  int `json:"matchingFrames"`
}

// ReadBaseline reads a match's baseline.json; ok is false when the file does
// not exist.
func ReadBaseline(dir string) (b Baseline, ok bool, err error) {
	path := filepath.Join(dir, baselineFile)
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return b, false, nil
	}
	if err != nil {
		return b, false, fmt.Errorf("reading baseline: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&b); err != nil {
		return Baseline{}, false, fmt.Errorf("parsing %s: %w", path, err)
	}
	return b, true, nil
}

// WriteBaseline records the figures a match must keep.
func WriteBaseline(dir string, b Baseline) error {
	raw, err := json.Marshal(b)
	if err != nil {
		return fmt.Errorf("encoding baseline: %w", err)
	}
	path := filepath.Join(dir, baselineFile)
	if err := os.WriteFile(path, append(raw, '\n'), 0o644); err != nil {
		return fmt.Errorf("writing baseline: %w", err)
	}
	return nil
}

// CheckBaseline fails when either figure of res differs from the baseline, a
// rise as well as a fall: the baseline moves with the change that moves it.
func CheckBaseline(dir string, res Result, b Baseline) error {
	if res.IdenticalFrames == b.IdenticalFrames && res.MatchingFrames == b.MatchingFrames {
		return nil
	}
	return fmt.Errorf("identical frames %d (baseline %d), matching frames %d (baseline %d): if the change is meant, record it with go run ./cmd/ikemen-trace compare -update-baseline %s",
		res.IdenticalFrames, b.IdenticalFrames, res.MatchingFrames, b.MatchingFrames, dir)
}

// CompareMatch runs the engine on a match folder and compares it with the
// folder's recorded Ikemen GO trace. A folder without trace gives an error
// that satisfies errors.Is(err, fs.ErrNotExist).
func CompareMatch(dir, referenceDir string) (Result, error) {
	m, err := LoadMatch(dir)
	if err != nil {
		return Result{}, err
	}
	ikemen, err := readTraceFile(filepath.Join(dir, m.traceName()))
	if err != nil {
		return Result{}, err
	}
	engine, err := RunEngine(m, referenceDir)
	if err != nil {
		return Result{}, fmt.Errorf("running the engine on %s: %w", dir, err)
	}
	return Compare(ikemen, engine), nil
}

// readTraceFile reads a trace, or its compressed form (path + ".gz") when the
// folder holds that one.
func readTraceFile(path string) ([]Frame, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return readCompressedTrace(path + compressedSuffix)
	}
	if err != nil {
		return nil, fmt.Errorf("opening trace: %w", err)
	}
	defer f.Close()
	return framesOf(f, path)
}

func readCompressedTrace(path string) ([]Frame, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening trace: %w", err)
	}
	defer f.Close()
	plain, err := gzip.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return framesOf(plain, path)
}

// framesOf is the frames of the trace r, path naming it in an error.
func framesOf(r io.Reader, path string) ([]Frame, error) {
	frames, err := ReadTrace(r)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return frames, nil
}
