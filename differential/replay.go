package differential

import (
	"bytes"
	"encoding/binary"
	"slices"

	"github.com/openkakutou/engine/v2/input"
)

// Ikemen GO's input bits (src/input.go:361-374): the directions, then the
// buttons.
const (
	bitUp    uint16 = 1
	bitDown  uint16 = 2
	bitLeft  uint16 = 4
	bitRight uint16 = 8
)

var buttonBits = map[string]uint16{
	"a": 16, "b": 32, "c": 64, "x": 128, "y": 256, "z": 512, "s": 1024, "w": 4096,
}

// replayHeader is the config chunk's JSON: replay format 2, sync version 1.
const replayHeader = `{"format_version":2,"sync_version":1}`

// replayControllers is how many controllers a replay frame holds (Ikemen GO
// REPLAY_NUM_INPUTS); controller i is player i+1, P1 to P4 scripted, the
// others stay at rest.
const replayControllers = 8

// EncodeReplay writes the script as an Ikemen GO .replay file
// (src/netplay.go:1030-1100): a config chunk, a sync chunk holding the random
// seed, then per frame each controller's input bits (u16, little endian) and
// six axis bytes. Ikemen GO reads replay frame i for its gameTime i+1. syncs are
// the places of the script's other sync chunks (Match.Syncs).
func EncodeReplay(script [][MaxPlayers]input.TickInput, seed int32, syncs ...int) []byte {
	var buf bytes.Buffer
	buf.WriteString("IKRPLCFG")
	buf.Write(binary.LittleEndian.AppendUint16(nil, 2))
	buf.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(replayHeader))))
	buf.WriteString(replayHeader)
	writeSync(&buf, seed)
	for i, frame := range script {
		if slices.Contains(syncs, i) {
			writeSync(&buf, seed)
		}
		for controller := 0; controller < replayControllers; controller++ {
			var bits uint16
			if controller < len(frame) {
				bits = inputBits(frame[controller])
			}
			buf.Write(binary.LittleEndian.AppendUint16(nil, bits))
			buf.Write(make([]byte, 6)) // axes
		}
	}
	return buf.Bytes()
}

func writeSync(buf *bytes.Buffer, seed int32) {
	buf.WriteString("IKRPLSYN")
	buf.Write(binary.LittleEndian.AppendUint32(nil, uint32(seed)))
	buf.Write(binary.LittleEndian.AppendUint32(nil, 0)) // pmTime
}

func inputBits(in input.TickInput) uint16 {
	var bits uint16
	if in.Up {
		bits |= bitUp
	}
	if in.Down {
		bits |= bitDown
	}
	if in.Left {
		bits |= bitLeft
	}
	if in.Right {
		bits |= bitRight
	}
	for button, bit := range buttonBits {
		if in.Buttons[button] {
			bits |= bit
		}
	}
	return bits
}
