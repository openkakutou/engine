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
//
// Detail is what else was in the match; nil in a trace recorded before it was read.
type Frame struct {
	Tick       int       `json:"t"`
	RoundState int       `json:"rs"`
	P          []Fighter `json:"p"`
	Detail     *Detail   `json:"d,omitempty"`
}

// Detail is what the fighters made and still have after a tick, and the sounds of
// that tick. What Ikemen GO does not let be read is not in it: an explod without an
// id, and a projectile that is over (docs/differential.md, What a trace holds).
type Detail struct {
	Helpers     []Helper     `json:"h"`
	Projectiles []Projectile `json:"pr"`
	Explods     []Explod     `json:"ex"`
	Sounds      []Sound      `json:"snd"`
	// Score is the points of the round of each side; nil in a trace recorded before it was read, and for the engine
	// in a match whose bonuses it does not load (Match.Score).
	Score *[2]float64 `json:"sc,omitempty"`
}

// Sound is a sound asked for in the tick, of a character or of the common ones. The first of
// a player and its helpers has the Channel -1, then comes that of each channel, 0 or more, of
// the player: Ikemen GO shows no others.
type Sound struct {
	P       int `json:"p"`
	Channel int `json:"c"`
	Group   int `json:"g"`
	Number  int `json:"n"`
}

// Helper is one helper: P its player, 1 for P1, ID its helper id. The rest is as in Fighter.
type Helper struct {
	P         int     `json:"p"`
	ID        int     `json:"id"`
	StateNo   int     `json:"st"`
	Anim      int     `json:"an"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	VelX      float64 `json:"vx"`
	VelY      float64 `json:"vy"`
	Life      int     `json:"life"`
	MoveType  string  `json:"mt"`
	StateType string  `json:"sty"`
}

// Projectile is one projectile that can still hit: P its player, Owner who threw it,
// 0 for the player and n for its nth helper. Its place and speed are in the space of
// who threw it.
type Projectile struct {
	P      int     `json:"p"`
	Owner  int     `json:"o"`
	ID     int     `json:"id"`
	Anim   int     `json:"an"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	VelX   float64 `json:"vx"`
	VelY   float64 `json:"vy"`
	Facing int     `json:"f"`
	Hits   int     `json:"hits"`
}

// Explod is one explod that has an id, its player and owner told as a projectile's.
// Its place is in the space of who made it: that of the stage, or of the screen.
type Explod struct {
	P      int     `json:"p"`
	Owner  int     `json:"o"`
	ID     int     `json:"id"`
	Anim   int     `json:"an"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Facing int     `json:"f"`
	Time   int     `json:"time"`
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
	scanner.Buffer(nil, 1<<22)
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
	scanner.Buffer(nil, 1<<22)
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
