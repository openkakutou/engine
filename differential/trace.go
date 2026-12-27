package differential

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// Fighter is one fighter's state after a frame, in Ikemen GO's conventions:
// y negative above the ground, vx forward-positive. The JSON names are the
// keys of the table differential/record/okdiff.lua builds.
type Fighter struct {
	StateNo     int     `json:"st"`
	Anim        int     `json:"an"`
	AnimElem    int     `json:"el"`
	X           float64 `json:"x"`
	Y           float64 `json:"y"`
	VelX        float64 `json:"vx"`
	VelY        float64 `json:"vy"`
	Life        int     `json:"life"`
	Power       int     `json:"pow"`
	Ctrl        bool    `json:"ctrl"`
	MoveType    string  `json:"mt"`
	StateType   string  `json:"sty"`
	MoveContact int     `json:"mc"`
	MoveHit     int     `json:"mh"`
	MoveGuarded int     `json:"mg"`
}

// Frame is the state of the match after one tick: Tick is Ikemen GO's
// gameTime (1 for the first tick), RoundState its roundState, P the fighters
// in player order, P1 first: two, or four in a team match.
type Frame struct {
	Tick       int       `json:"t"`
	RoundState int       `json:"rs"`
	P          []Fighter `json:"p"`
}

// dumpPrefix starts each line Ikemen GO's -debugdump prints.
const dumpPrefix = "IKEMEN_DUMP:"

// ParseStdout reads the frames out of Ikemen GO's standard output: the lines
// starting with "IKEMEN_DUMP:", everything else is ignored. The dump may
// hold keys Frame does not (the first spike printed the round time). A tick
// dumped again right after itself keeps its first dump: Ikemen GO dumps once
// per turn of its main loop and the KO slow motion runs several turns for one
// tick (round.slow_time, system.go:2985-2994), the later ones having already
// run the next action.
func ParseStdout(r io.Reader) ([]Frame, error) {
	var frames []Frame
	scanner := bufio.NewScanner(r)
	scanner.Buffer(nil, 1<<20)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		payload, ok := strings.CutPrefix(scanner.Text(), dumpPrefix)
		if !ok {
			continue
		}
		var frame Frame
		if err := json.Unmarshal([]byte(payload), &frame); err != nil {
			return nil, fmt.Errorf("stdout line %d: %w", lineNo, err)
		}
		repeated := len(frames) > 0 && frames[len(frames)-1].Tick == frame.Tick
		if repeated {
			continue
		}
		frames = append(frames, frame)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading stdout: %w", err)
	}
	if len(frames) == 0 {
		return nil, fmt.Errorf("no %s line in the output", dumpPrefix)
	}
	return frames, nil
}

// WriteTrace writes the frames as JSON Lines, one frame per line.
func WriteTrace(w io.Writer, frames []Frame) error {
	for _, frame := range frames {
		line, err := json.Marshal(frame)
		if err != nil {
			return fmt.Errorf("encoding frame %d: %w", frame.Tick, err)
		}
		line = append(line, '\n')
		if _, err := w.Write(line); err != nil {
			return fmt.Errorf("writing trace: %w", err)
		}
	}
	return nil
}

// WriteTraceFile writes the frames to path, compressed when its name ends in
// ".gz". The same frames give the same bytes.
func WriteTraceFile(path string, frames []Frame) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	if !strings.HasSuffix(path, compressedSuffix) {
		return WriteTrace(f, frames)
	}
	packed, err := gzip.NewWriterLevel(f, gzip.BestCompression)
	if err != nil {
		return err
	}
	if err := WriteTrace(packed, frames); err != nil {
		return err
	}
	return packed.Close()
}

// ReadTrace reads a trace written by WriteTrace; a blank line is skipped, an
// unknown field is an error.
func ReadTrace(r io.Reader) ([]Frame, error) {
	var frames []Frame
	scanner := bufio.NewScanner(r)
	scanner.Buffer(nil, 1<<20)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		decoder := json.NewDecoder(bytes.NewReader(line))
		decoder.DisallowUnknownFields()
		var frame Frame
		if err := decoder.Decode(&frame); err != nil {
			return nil, fmt.Errorf("trace line %d: %w", lineNo, err)
		}
		frames = append(frames, frame)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading trace: %w", err)
	}
	return frames, nil
}
