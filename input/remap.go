package input

import (
	"slices"
	"strings"

	"github.com/openkakutou/character/cmd"
)

// Remapped is file with its "[Remap]" section applied: every button its commands write is the one
// the section gives for it ("a = z": a command of a is made with z), whichever file each command
// comes from. Ikemen GO does it as it reads the commands (v1.0.0, compiler.go:8217-8268,
// input.go:2233-2262). A value that is no button changes nothing. The result has no Remap left,
// and file is not changed.
func Remapped(file cmd.CommandFile) cmd.CommandFile {
	to := make(map[rune]rune, len(file.Remap))
	for written, button := range file.Remap {
		button = strings.ToLower(button)
		if isButtonLetter(written) && isButtonLetter(button) && written != button {
			to[rune(written[0])] = rune(button[0])
		}
	}
	file.Remap = nil
	if len(to) == 0 {
		return file
	}
	file.Commands = slices.Clone(file.Commands)
	for i := range file.Commands {
		file.Commands[i].Input = strings.Map(func(key rune) rune {
			if button, ok := to[key]; ok {
				return button
			}
			return key
		}, file.Commands[i].Input)
	}
	return file
}

func isButtonLetter(s string) bool {
	return len(s) == 1 && strings.Contains(buttonLetters, s)
}
