package engine

import (
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/openkakutou/character/cmd"
)

// markWrittenZeroTimes gives a negative Time to the commands of the command
// file that write "time = 0", and to the defaults that write "command.time =
// 0". character/cmd keeps that 0 and no time at all as the same 0, which the
// engine reads as the file's default window (15); Ikemen GO reads a written 0
// as its own, a window of one tick (is.ReadI32("time", &cm.maxtime),
// compiler.go:8737; "Using <= makes maxtime of 0 or 1 act the same",
// input.go:2698). The matcher takes a negative time for that window. The file
// is read again for it, with the sections cmd.Parse reads: the first [Defaults]
// and every section named command..., the first time of each counting.
// The commands are left as they are when the file's command sections are not
// the parsed commands one for one.
func markWrittenZeroTimes(files fileAccess, dirs []string, entry string, commands cmd.CommandFile) (cmd.CommandFile, error) {
	if entry == "" {
		return commands, nil
	}
	name, ok, err := searchFile(files, dirs, entry)
	if err != nil || !ok {
		return commands, err
	}
	f, err := files.open(name)
	if err != nil {
		// The caller read the commands already, or chose to have none: a host may
		// refuse to open a file it lists.
		return commands, nil
	}
	defer f.Close()
	source, err := io.ReadAll(f)
	if err != nil {
		return commands, err
	}
	zeroCommands, zeroDefault, count := writtenZeroTimes(string(source))
	if count != len(commands.Commands) {
		return commands, nil
	}
	marked := slices.Clone(commands.Commands)
	for _, i := range zeroCommands {
		marked[i].Time = -1
	}
	commands.Commands = marked
	if zeroDefault {
		commands.Defaults.Time = -1
	}
	return commands, nil
}

// writtenZeroTimes lists the commands (by their place among the command
// sections) whose first "time" is 0, whether the first [Defaults] section's
// first "command.time" is 0, and the number of command sections.
func writtenZeroTimes(source string) (commands []int, zeroDefault bool, count int) {
	const (
		none = iota
		inCommand
		inDefaults
	)
	section, seenDefaults, seenTime := none, false, false
	for _, line := range strings.Split(source, "\n") {
		if semicolon := strings.IndexByte(line, ';'); semicolon >= 0 {
			line = line[:semicolon]
		}
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			section, seenTime = none, false
			closing := strings.IndexByte(line, ']')
			if closing < 0 {
				continue
			}
			title := strings.ToLower(strings.TrimSpace(line[1:closing]))
			switch {
			case strings.HasPrefix(title, "command"):
				section = inCommand
				count++
			case title == "defaults" && !seenDefaults:
				section, seenDefaults = inDefaults, true
			}
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found || section == none {
			continue
		}
		key, value = strings.ToLower(strings.TrimSpace(key)), strings.TrimSpace(value)
		number, err := strconv.Atoi(value)
		if section == inCommand && key == "time" && !seenTime {
			seenTime = true
			if err == nil && number == 0 {
				commands = append(commands, count-1)
			}
		}
		if section == inDefaults && key == "command.time" && !seenTime {
			seenTime = true
			zeroDefault = err == nil && number == 0
		}
	}
	return commands, zeroDefault, count
}
