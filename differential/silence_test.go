package differential

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// soundFile is a .snd of the sounds given, each holding its content.
func soundFile(sounds map[soundID]string, order []soundID) []byte {
	file := make([]byte, 24)
	copy(file, soundSignature)
	binary.LittleEndian.PutUint32(file[16:], uint32(len(order)))
	binary.LittleEndian.PutUint32(file[20:], soundHeaderSize)
	file = append(file, make([]byte, soundHeaderSize-len(file))...)
	for _, id := range order {
		content := sounds[id]
		file = binary.LittleEndian.AppendUint32(file, uint32(len(file)+16+len(content)))
		file = binary.LittleEndian.AppendUint32(file, uint32(len(content)))
		file = binary.LittleEndian.AppendUint32(file, uint32(id.group))
		file = binary.LittleEndian.AppendUint32(file, uint32(id.number))
		file = append(file, content...)
	}
	return file
}

func TestSilentSounds_KeepsTheNumbersAndEmptiesTheSounds(t *testing.T) {
	order := []soundID{{5, 0}, {200, 3}}
	wave := string(silentWave)
	got, err := silentSounds(soundFile(map[soundID]string{{5, 0}: "a real sound", {200, 3}: "another"}, order))
	if err != nil {
		t.Fatal(err)
	}
	want := soundFile(map[soundID]string{{5, 0}: wave, {200, 3}: wave}, order)
	if !bytes.Equal(got, want) {
		t.Errorf("silent file of %d bytes, want %d with the same two numbers", len(got), len(want))
	}
}

func TestSilentSounds_RefusesASoundOutsideTheFile(t *testing.T) {
	file := soundFile(map[soundID]string{{1, 1}: "one"}, []soundID{{1, 1}})
	binary.LittleEndian.PutUint32(file[16:], 2)
	if _, err := silentSounds(file); err == nil {
		t.Error("a file that tells more sounds than it holds must fail")
	}
}

func TestSilenceSounds_LeavesTheOtherFiles(t *testing.T) {
	root := collectionWith(t, map[string]string{"chars/a/a.SND": string(soundFile(map[soundID]string{{1, 1}: "one"}, []soundID{{1, 1}})), "chars/a/a.cns": "states"})
	if err := silenceSounds(root); err != nil {
		t.Fatal(err)
	}
	states, _ := os.ReadFile(filepath.Join(root, "chars/a/a.cns"))
	sounds, _ := os.ReadFile(filepath.Join(root, "chars/a/a.SND"))
	if string(states) != "states" || !bytes.Contains(sounds, silentWave) {
		t.Errorf("states %q, sounds silenced %v", states, bytes.Contains(sounds, silentWave))
	}
}
