// Package differential compares the engine with Ikemen GO frame by frame.
// Both play the same input script from the same seed; Ikemen GO's side is a
// trace recorded once (differential/record) and committed, the engine's side
// is run on every test. See docs/differential.md.
package differential

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/openkakutou/engine/v2/input"
)

// ParseScript reads an input script: one line per run, "<frames> <p1> <p2>"
// or, for a team match, "<frames> <p1> <p2> <p3> <p4>" (a two-player line
// leaves P3 and P4 at rest), each player field "-" (nothing) or the letters of the held directions
// (U D L R, absolute screen directions) and buttons (a b c x y z s). "#"
// starts a comment. The result has one entry per frame.
func ParseScript(r io.Reader) ([][MaxPlayers]input.TickInput, error) {
	frames, syncs, err := parseSyncedScript(r)
	if err == nil && len(syncs) != 0 {
		return nil, fmt.Errorf("a %q line is for a match folder only", syncLine)
	}
	return frames, err
}

// syncLine is the line of a script where the real program loads the next member of a Turns side:
// it draws its random numbers from the match's seed again and reads the frames that follow
// (ReplayFile.Synchronize, v1.0.0, netplay.go:1102-1160).
const syncLine = "sync"

// parseSyncedScript is ParseScript with the places of the sync lines: how many frames come before each.
func parseSyncedScript(r io.Reader) (frames [][MaxPlayers]input.TickInput, syncs []int, err error) {
	scanner := bufio.NewScanner(r)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		line, _, _ := strings.Cut(scanner.Text(), "#")
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) == 1 && fields[0] == syncLine {
			syncs = append(syncs, len(frames))
			continue
		}
		run, err := parseRun(fields)
		if err != nil {
			return nil, nil, fmt.Errorf("script line %d: %w", lineNo, err)
		}
		count, _ := strconv.Atoi(fields[0])
		for i := 0; i < count; i++ {
			frames = append(frames, run)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, nil, fmt.Errorf("reading script: %w", err)
	}
	return frames, syncs, nil
}

// parseRun reads the inputs of the players of one line's fields.
func parseRun(fields []string) ([MaxPlayers]input.TickInput, error) {
	var run [MaxPlayers]input.TickInput
	if len(fields) != 3 && len(fields) != 1+MaxPlayers {
		return run, fmt.Errorf("want <frames> <p1> <p2> [<p3> <p4>], got %d fields", len(fields))
	}
	count, err := strconv.Atoi(fields[0])
	if err != nil {
		return run, fmt.Errorf("frame count %q is not a number", fields[0])
	}
	if count <= 0 {
		return run, fmt.Errorf("frame count %d must be positive", count)
	}
	for player, token := range fields[1:] {
		run[player], err = parsePlayer(token)
		if err != nil {
			return run, err
		}
	}
	return run, nil
}

// parsePlayer reads one player field: "-" or direction and button letters.
func parsePlayer(token string) (input.TickInput, error) {
	var in input.TickInput
	if token == "-" {
		return in, nil
	}
	for _, letter := range token {
		switch letter {
		case 'U':
			in.Up = true
		case 'D':
			in.Down = true
		case 'L':
			in.Left = true
		case 'R':
			in.Right = true
		default:
			button := string(letter)
			if _, ok := buttonBits[button]; !ok {
				return in, fmt.Errorf("unknown input letter %q in %q", letter, token)
			}
			if in.Buttons == nil {
				in.Buttons = map[string]bool{}
			}
			in.Buttons[button] = true
		}
	}
	return in, nil
}
