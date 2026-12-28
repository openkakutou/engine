package differential

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	soundExtension = ".snd"
	soundSignature = "ElecbyteSnd\x00"
	// soundHeaderSize is where the first sound of a file written here is.
	soundHeaderSize = 512
)

// silentWave is a tenth of a second without a sound, 8 bits at 8000 Hz: long enough to be
// still playing when the recorder reads the tick it was asked for in.
var silentWave = func() []byte {
	const rate, samples = 8000, 800
	var wave bytes.Buffer
	wave.WriteString("RIFF")
	write := func(values ...any) {
		for _, value := range values {
			binary.Write(&wave, binary.LittleEndian, value)
		}
	}
	write(uint32(36 + samples))
	wave.WriteString("WAVEfmt ")
	write(uint32(16), uint16(1), uint16(1), uint32(rate), uint32(rate), uint16(1), uint16(8))
	wave.WriteString("data")
	write(uint32(samples))
	wave.Write(bytes.Repeat([]byte{128}, samples))
	return wave.Bytes()
}()

// silenceSounds replaces each sound of an unpacked Ikemen GO by silentWave, under the same
// numbers: playing the real ones while each tick is read makes the program skip frames.
func silenceSounds(ikemenDir string) error {
	return filepath.WalkDir(ikemenDir, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.EqualFold(filepath.Ext(file), soundExtension) {
			return err
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		silent, err := silentSounds(data)
		if err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		return os.WriteFile(file, silent, 0o644)
	})
}

// silentSounds is a .snd with the sounds of data, all silent, read as LoadSndFiltered does
// (v1.0.0, sound.go:810-880). A file that is not a .snd is left as it is, for the program to refuse.
func silentSounds(data []byte) ([]byte, error) {
	if len(data) < soundHeaderSize || !bytes.HasPrefix(data, []byte(soundSignature)) {
		return data, nil
	}
	const countAt, firstAt, entrySize = 16, 20, 16
	count := binary.LittleEndian.Uint32(data[countAt:])
	at := binary.LittleEndian.Uint32(data[firstAt:])
	silent := bytes.Clone(data[:soundHeaderSize])
	binary.LittleEndian.PutUint32(silent[firstAt:], soundHeaderSize)
	for i := range count {
		if uint64(at)+entrySize > uint64(len(data)) {
			return nil, fmt.Errorf("sound %d of %d is outside the file", i, count)
		}
		entry := data[at : at+entrySize]
		next := uint32(len(silent) + entrySize + len(silentWave))
		silent = binary.LittleEndian.AppendUint32(silent, next)
		silent = binary.LittleEndian.AppendUint32(silent, uint32(len(silentWave)))
		silent = append(silent, entry[8:entrySize]...)
		silent = append(silent, silentWave...)
		at = binary.LittleEndian.Uint32(entry)
	}
	return silent, nil
}
