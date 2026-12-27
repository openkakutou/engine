package differential

import (
	"fmt"
	"path/filepath"
)

// slowMotionFrames is how many frames more than ticks the KO slow motion takes at most: the
// 60 ticks of slow.time (docs/differential.md, the KO slow motion).
const slowMotionFrames = 86

// matchTrace is the trace of a match folder.
func matchTrace(dir string) ([]Frame, error) {
	return readTraceFile(filepath.Join(dir, traceFile))
}

// CheckLength reports a trace that stops before its script without a cause: Ikemen GO reads
// one line of the script a frame, so a trace has as many frames but for the slow motion of each
// KO, unless the match ended first, which leaves it in RoundState 4.
func CheckLength(m Match, frames []Frame) error {
	if len(frames) == 0 {
		return fmt.Errorf("the trace has no frame")
	}
	missing := len(m.Script) - len(frames)
	if missing < 0 {
		return fmt.Errorf("the trace has %d frames, the script %d", len(frames), len(m.Script))
	}
	decided, before := 0, 0
	for _, frame := range frames {
		if frame.RoundState == 3 && before != 3 {
			decided++
		}
		before = frame.RoundState
	}
	ended := decided > 0 && before == 4
	if ended || missing <= decided*slowMotionFrames {
		return nil
	}
	return fmt.Errorf("the trace stops at frame %d of the script's %d, in RoundState %d: no KO, time over nor end of the match explains it", len(frames), len(m.Script), before)
}
