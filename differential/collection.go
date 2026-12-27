package differential

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// CollectionEnv names the root of a player's collection (the folder that holds
// chars/ and stages/), where the characters the repository does not hold are.
const CollectionEnv = "OPENKAKUTOU_COLLECTION"

const (
	// charactersFolder is where Ikemen GO, the reference folder and a
	// collection have their characters.
	charactersFolder = "chars/"
	// checksumsFile lists the content of the collection a match was recorded on.
	checksumsFile = "content.sha256"
)

// unreadExtensions are the files of a character that play no part in a fight:
// pictures, sounds, colours, archives. Its other files are what its checksum is of.
var unreadExtensions = []string{
	".sff", ".snd", ".act", ".pal", ".png", ".jpg", ".jpeg", ".gif", ".bmp", ".pcx", ".ico", ".psd", ".webp",
	".mp3", ".ogg", ".wav", ".flac", ".mp4", ".mkv", ".webm", ".avi", ".db", ".exe", ".zip", ".rar", ".7z",
}

// CollectionDir is the root of the collection on this machine: OPENKAKUTOU_COLLECTION,
// else ~/workspace/ikemen-quick-versus; "" when neither can be told. It may not exist.
func CollectionDir() string {
	named := os.Getenv(CollectionEnv)
	if named != "" {
		return named
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "workspace", "ikemen-quick-versus")
}

// inReference reports a character of the repository's reference folder, as
// against one of the collection.
func inReference(def string) bool {
	return strings.HasPrefix(def, charactersFolder)
}

// characterPath is where a character of the match is on this machine.
func (m Match) characterPath(def, referenceDir string) (string, error) {
	if inReference(def) {
		return filepath.Join(referenceDir, def), nil
	}
	if m.Collection == "" {
		return "", fmt.Errorf("%s is a character of the collection, whose folder is not known: set %s", def, CollectionEnv)
	}
	return filepath.Join(m.Collection, charactersFolder, def), nil
}

// CollectionCharacters are the match's characters the repository does not
// hold, each once.
func (m Match) CollectionCharacters() []string {
	var defs []string
	for _, def := range m.Characters() {
		if !inReference(def) && !slices.Contains(defs, def) {
			defs = append(defs, def)
		}
	}
	return defs
}

// MissingCharacter is the first character of the match this machine does not
// have, "" when it has them all.
func (m Match) MissingCharacter(referenceDir string) string {
	for _, def := range m.Characters() {
		file, err := m.characterPath(def, referenceDir)
		if err != nil {
			return def
		}
		_, err = os.Stat(file)
		if err != nil {
			return def
		}
	}
	return ""
}

// characterChecksum is the SHA-256 of what a fight reads in the folder of a
// character: the name and the content of every file but unreadExtensions, in
// the order of the names.
func characterChecksum(def string) (string, error) {
	folder := filepath.Dir(def)
	sum := sha256.New()
	err := filepath.WalkDir(folder, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || slices.Contains(unreadExtensions, strings.ToLower(filepath.Ext(file))) {
			return nil
		}
		name, err := filepath.Rel(folder, file)
		if err != nil {
			return err
		}
		return addFile(sum, filepath.ToSlash(name), file)
	})
	if err != nil {
		return "", fmt.Errorf("checksum of %s: %w", folder, err)
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}

// addFile adds a file to sum: its name, its size, its content.
func addFile(sum io.Writer, name, file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	fmt.Fprintf(sum, "%s\x00%d\x00", name, len(data))
	_, err = sum.Write(data)
	return err
}

// WriteChecksums records in the match folder the checksum of each character of
// the collection it plays. A match with none has no file.
func WriteChecksums(dir string, m Match) error {
	var lines strings.Builder
	for _, def := range m.CollectionCharacters() {
		file, err := m.characterPath(def, "")
		if err != nil {
			return err
		}
		sum, err := characterChecksum(file)
		if err != nil {
			return err
		}
		fmt.Fprintf(&lines, "%s  %s\n", sum, def)
	}
	if lines.Len() == 0 {
		return nil
	}
	return os.WriteFile(filepath.Join(dir, checksumsFile), []byte(lines.String()), 0o644)
}

// changedCharacter is the first character of the match whose files are not
// those it was recorded with, "" when they all are. A character of the
// collection without a recorded checksum is an error.
func changedCharacter(dir string, m Match) (string, error) {
	defs := m.CollectionCharacters()
	if len(defs) == 0 {
		return "", nil
	}
	recorded, err := readChecksums(filepath.Join(dir, checksumsFile))
	if err != nil {
		return "", err
	}
	for _, def := range defs {
		want, known := recorded[def]
		if !known {
			return "", fmt.Errorf("%s has no checksum of %s", filepath.Join(dir, checksumsFile), def)
		}
		file, err := m.characterPath(def, "")
		if err != nil {
			return "", err
		}
		found, err := characterChecksum(file)
		if err != nil {
			return "", err
		}
		if found != want {
			return def, nil
		}
	}
	return "", nil
}

func readChecksums(file string) (map[string]string, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, fmt.Errorf("reading the checksums: %w", err)
	}
	defer f.Close()
	sums := map[string]string{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		sum, def, found := strings.Cut(scanner.Text(), "  ")
		if !found {
			return nil, fmt.Errorf("%s: %q is not a checksum and a path", file, scanner.Text())
		}
		sums[def] = sum
	}
	return sums, scanner.Err()
}

// InstallContent copies into an unpacked Ikemen GO what the match plays and
// the program does not have: the folder of each character of the collection,
// and of the stage when the collection has it. Then it silences every sound.
func InstallContent(m Match, ikemenDir string) error {
	err := installFolders(m, ikemenDir)
	if err != nil {
		return err
	}
	return silenceSounds(ikemenDir)
}

func installFolders(m Match, ikemenDir string) error {
	for _, def := range m.CollectionCharacters() {
		file, err := m.characterPath(def, "")
		if err != nil {
			return err
		}
		err = copyFolder(filepath.Dir(file), filepath.Join(ikemenDir, charactersFolder, path.Dir(def)))
		if err != nil {
			return err
		}
	}
	_, err := os.Stat(filepath.Join(ikemenDir, m.Stage))
	if err == nil || m.Collection == "" {
		return nil
	}
	source := filepath.Join(m.Collection, path.Dir(m.Stage))
	_, err = os.Stat(filepath.Join(m.Collection, m.Stage))
	if err != nil {
		return fmt.Errorf("the stage %s is neither in Ikemen GO nor in the collection: %w", m.Stage, err)
	}
	return copyFolder(source, filepath.Join(ikemenDir, path.Dir(m.Stage)))
}

// copyFolder copies a folder. A file that is there already must be the same: the folder of
// another match's copy is, another character or stage of the same name is not, and the
// program would play that one. Sounds, silenced by the match before, are not compared.
func copyFolder(from, to string) error {
	return filepath.WalkDir(from, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		name, err := filepath.Rel(from, file)
		if err != nil {
			return err
		}
		return copyFile(file, filepath.Join(to, name))
	})
}

func copyFile(from, to string) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	there, err := os.ReadFile(to)
	if err == nil {
		isSound := strings.EqualFold(filepath.Ext(to), soundExtension)
		if !isSound && !bytes.Equal(there, data) {
			return fmt.Errorf("%s is there already and is not %s: two characters or stages of the same name", to, from)
		}
		return nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	err = os.MkdirAll(filepath.Dir(to), 0o755)
	if err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o644)
}
