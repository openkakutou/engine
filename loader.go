package engine

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/openkakutou/character"
	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/character/zss"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/statemachine"
)

// LoadFighterProgramFS assembles the state table of a loaded character the way
// Ikemen GO does and returns it as a FighterProgram: it compiles the state
// files in this order -- every "st" and "stN" .def entry (sorted: st, then
// st1, st2, ...), then the .cmd file (its Statedef -1/-2/-3 live there), then
// "stcommon" -- and the first definition of a state number wins, whichever
// the format (.cns or .zss), so a character's own states override its common
// file's (Ikemen GO src/compiler.go:8776-8798 for the order, :7538-7539 for
// "skip appending if already declared"; commit 54d4148a). A number defined
// twice inside one file is likewise first-wins (:7248).
//
// defName and searchDirs are slash-separated paths inside fsys (backslashes
// are accepted); a path leaving the root of fsys is not found. A state file is
// searched in the .def's folder first, then in each searchDir in order, case-insensitively: Ikemen GO's SearchFile/LoadFile
// (src/common.go ~720-775) look in the dirs given by the caller, and the
// compiler passes []string{def, "", sys.motif.Def, "data/"} (compiler.go:8793).
// The caller supplies the game's own folders (such as data/) as searchDirs;
// stcommon usually names the engine's own common1.cns, which a character
// folder does not hold. The first folder holding the file wins, as a whole:
// files are never merged across folders.
//
// .zss files are read and parsed here, from whichever folder holds them (the
// character.Character.Scripts only cover the .def's folder). A non-.zss entry
// that does not exist but has an "<entry>.zss" is loaded as that script
// (Ikemen GO stateCompile :7181). The .cmd file's states come from
// ch.Commands, already parsed by character.Load with cmd.Parse (which
// synthesizes a missing "[Statedef -1]" header, character ADR 026).
// ch.StateDefs (the .def's "cns" file) comes last, as a fallback: Ikemen GO
// reads "cns" for constants only, but MUGEN 1.0 characters commonly keep
// states there.
//
// missing lists the entries found in no folder, in load order: they are
// skipped, not an error, and the caller decides whether to report them. An
// unreadable file or one that fails to parse is an error naming it, and so is
// a trigger Ikemen GO's compiler rejects, as Ikemen GO refuses the character
// when it loads it (see refusedByIkemen); every loader below does the same.
//
// A negative state (-4 to -1) defined in several files keeps the controllers
// of all of them, in file order, when a .zss file defines it (:8034-8049);
// a .cns file's is dropped when an earlier file declared the number (:7538).
// A character flagged ikemenversion, and the common states, also keep those
// of every .cns file, in the order of the files with the .zss ones (:7111,
// :8034-8049); a state a file writes twice keeps its first (:6798-6834). The
// .def's cns file is only a fallback: Ikemen GO does not read it as a state file.
func LoadFighterProgramFS(fsys fs.FS, ch *character.Character, defName string, searchDirs ...string) (prog FighterProgram, missing []string, err error) {
	dirs := []string{path.Dir(slashed(defName))}
	for _, dir := range searchDirs {
		dirs = append(dirs, slashed(dir))
	}
	return refused(assembleFighterProgram(fsAccess{fsys}, ch, dirs, nil))
}

// LoadTagFighterProgramFS is LoadFighterProgramFS for a member of a Tag team:
// the program also holds what Ikemen GO's Tag mode needs of its common data,
// searched in the same folders (searchDirs: data/): the default switching
// states of data/tag.zss (loaded last, so a state of the character's own wins,
// as defaultConfig.ini's Common.States are compiled after the character's,
// compiler.go:8808-8817), the commands of data/common.cmd (TagShiftFwd and
// TagShiftBack, appended to the character's, compiler.go:8621-8634) and the
// constants of data/common.const (StateTag*, TagInTime..., under the
// character's own). The other team modes load none of them: tag.zss guards
// most of its code on the Tag team mode, but a loaded Statedef -2 costs every tick and
// common.const changes the constants a one-on-one baseline reads. v1.0.0 loads the whole
// Common.States list for every mode (defaultConfig.ini:18); the Statedef -4 of tag.zss, which
// decides when a fighter turns, is the one of it that acts outside a Tag match
// (data/tag.zss:225-236), and LoadActionFighterProgramFS loads it.
//
// shortcut: of Ikemen GO's Common.States only dizzy.zss, guardbreak.zss and tag.zss
// are loaded here (functions.zss, action.zss, system.zss... are not).
func LoadTagFighterProgramFS(fsys fs.FS, ch *character.Character, defName string, searchDirs ...string) (prog FighterProgram, missing []string, err error) {
	dirs := []string{path.Dir(slashed(defName))}
	for _, dir := range searchDirs {
		dirs = append(dirs, slashed(dir))
	}
	return refused(assembleFighterProgram(fsAccess{fsys}, ch, dirs, tagCommon))
}

// LoadTagFighterProgram is LoadTagFighterProgramFS over the disk, as
// LoadFighterProgram is LoadFighterProgramFS.
func LoadTagFighterProgram(ch *character.Character, defPath string, searchDirs ...string) (prog FighterProgram, missing []string, err error) {
	dirs := append([]string{filepath.Dir(defPath)}, searchDirs...)
	return refused(assembleFighterProgram(osAccess{}, ch, dirs, tagCommon))
}

// commonData is the part of Ikemen GO's common data (defaultConfig.ini
// [Common]) a team mode's fighters load on top of their character's files: a
// states file, loaded last, and data/common.const; commands says whether
// data/common.cmd is appended to the character's commands too.
type commonData struct {
	states   []string
	commands bool
}

// The common data of a Tag fighter and of a Turns fighter.
var (
	// Both hold data/dizzy.zss and data/guardbreak.zss too, whose Statedef alone take the flags of DizzySet and
	// GuardBreakSet off: without them a dizzy fighter would never have control again.
	tagCommon   = &commonData{states: []string{"dizzy.zss", "guardbreak.zss", "tag.zss"}, commands: true}
	turnsCommon = &commonData{states: []string{"dizzy.zss", "guardbreak.zss", "system.zss", "tag.zss"}}
	// actionCommon is data/functions.zss, data/action.zss, data/dizzy.zss, data/guardbreak.zss, data/score.zss and
	// data/tag.zss, in the order of defaultConfig.ini's Common.States (v1.0.0, resources/defaultConfig.ini:18): the
	// functions that find each message's condition, the Statedef -4 that reports the message, the states of a dizzy fighter
	// and of a broken guard, the Statedef that gives the points, and the Statedef -4 of tag.zss that keeps a fighter from
	// turning to a P2 that is not the leader of its team or that has just tagged in, in any mode (v1.0.0 loads it for every
	// character).
	actionCommon = &commonData{states: []string{"functions.zss", "action.zss", "dizzy.zss", "guardbreak.zss", "score.zss", "tag.zss"}, commands: true}
)

const (
	commonCmdFile   = "common.cmd"
	commonConstFile = "common.const"
)

// LoadTurnsFighterProgramFS is LoadFighterProgramFS for a fighter of a match
// with a Turns side, a member of it or one facing it: the program also holds Ikemen GO's data/system.zss, whose Statedef -4
// and +1 hold the life recovery of the member that won a round (system.zss:
// 63-89), loaded last as LoadTagFighterProgramFS loads tag.zss, and the
// constants of data/common.const.
//
// shortcut: of Ikemen GO's Common.States only dizzy.zss, guardbreak.zss, system.zss and tag.zss
// (which v1.0.0 loads for every mode) are loaded for a Turns fighter and none for the other modes, whose
// fighters stay as LoadFighterProgramFS makes them (a Statedef +1 loaded costs every tick, and
// system.zss only acts, for the engine's purposes, in Turns).
func LoadTurnsFighterProgramFS(fsys fs.FS, ch *character.Character, defName string, searchDirs ...string) (prog FighterProgram, missing []string, err error) {
	dirs := []string{path.Dir(slashed(defName))}
	for _, dir := range searchDirs {
		dirs = append(dirs, slashed(dir))
	}
	return refused(assembleFighterProgram(fsAccess{fsys}, ch, dirs, turnsCommon))
}

// LoadTurnsFighterProgram is LoadTurnsFighterProgramFS over the disk, as
// LoadFighterProgram is LoadFighterProgramFS.
func LoadTurnsFighterProgram(ch *character.Character, defPath string, searchDirs ...string) (prog FighterProgram, missing []string, err error) {
	dirs := append([]string{filepath.Dir(defPath)}, searchDirs...)
	return refused(assembleFighterProgram(osAccess{}, ch, dirs, turnsCommon))
}

// LoadActionFighterProgramFS is LoadFighterProgramFS for a host that shows the
// lifebar's action messages ("First attack", "Counter hit"...): the program
// also holds Ikemen GO's data/functions.zss, data/action.zss, data/score.zss and data/tag.zss, searched in the
// same folders (searchDirs: data/) and loaded last, and the constants of
// data/common.const (Msg*, State*, Default.Enable.Score). The Statedef -4 of action.zss reports each
// message as a "LifebarAction" event (see evaluator.ControllerEvent), that of score.zss gives the points of the
// hits, the combos and the wins (match.TeamState.Score). A
// file that is not found is named in missing and nothing is reported for it;
// the other loaders load none of them, so a match whose host does not ask for
// the messages is not changed.
func LoadActionFighterProgramFS(fsys fs.FS, ch *character.Character, defName string, searchDirs ...string) (prog FighterProgram, missing []string, err error) {
	return LoadModeFighterProgramFS(fsys, ch, defName, nil, searchDirs...)
}

// LoadModeFighterProgramFS is LoadActionFighterProgramFS for a host whose mode has rules of its own in common states files:
// modeStates are the names of those files, searched in the same folders and loaded after tag.zss, in the order of
// Ikemen GO's Common.States (defaultConfig.ini:18). A file not found is named in missing. The files are the host's:
// the engine does not know what mode they serve.
func LoadModeFighterProgramFS(fsys fs.FS, ch *character.Character, defName string, modeStates []string, searchDirs ...string) (prog FighterProgram, missing []string, err error) {
	dirs := []string{path.Dir(slashed(defName))}
	for _, dir := range searchDirs {
		dirs = append(dirs, slashed(dir))
	}
	common := &commonData{states: slices.Concat(actionCommon.states, modeStates), commands: actionCommon.commands}
	return refused(assembleFighterProgram(fsAccess{fsys}, ch, dirs, common))
}

// LoadActionFighterProgram is LoadActionFighterProgramFS over the disk, as
// LoadFighterProgram is LoadFighterProgramFS.
func LoadActionFighterProgram(ch *character.Character, defPath string, searchDirs ...string) (prog FighterProgram, missing []string, err error) {
	dirs := append([]string{filepath.Dir(defPath)}, searchDirs...)
	return refused(assembleFighterProgram(osAccess{}, ch, dirs, actionCommon))
}

// LoadFighterProgram is LoadFighterProgramFS over the disk: defPath and
// searchDirs are OS paths, used as the caller wrote them (relative ones are
// resolved by the OS from the working directory), and its errors name files
// with those paths.
func LoadFighterProgram(ch *character.Character, defPath string, searchDirs ...string) (prog FighterProgram, missing []string, err error) {
	dirs := append([]string{filepath.Dir(defPath)}, searchDirs...)
	return refused(assembleFighterProgram(osAccess{}, ch, dirs, nil))
}

// fileAccess is what the search needs of a file tree, so that one resolution
// logic serves both an fs.FS (path semantics, a path leaving the root is not
// found) and the OS (the caller's own paths, joined with filepath.Join).
type fileAccess interface {
	// join appends one path component to dir; false when the result is not
	// a name this tree can hold.
	join(dir, component string) (string, bool)
	// exists reports whether name exists; an error other than a missing
	// file (a permission error) is returned.
	exists(name string) (bool, error)
	// readDir lists the entry names of the directory name.
	readDir(name string) ([]string, error)
	open(name string) (io.ReadCloser, error)
}

type fsAccess struct{ fsys fs.FS }

func (a fsAccess) join(dir, component string) (string, bool) {
	name := path.Join(dir, component)
	return name, fs.ValidPath(name)
}

func (a fsAccess) exists(name string) (bool, error) {
	_, err := fs.Stat(a.fsys, name)
	return existence(err)
}

// existence is a stat's err as exists reports it: a missing file is false
// with no error.
func existence(err error) (bool, error) {
	if err == nil {
		return true, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, err
}

func (a fsAccess) readDir(name string) ([]string, error) {
	entries, err := fs.ReadDir(a.fsys, name)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names, nil
}

func (a fsAccess) open(name string) (io.ReadCloser, error) {
	return a.fsys.Open(name)
}

type osAccess struct{}

func (osAccess) join(dir, component string) (string, bool) {
	return filepath.Join(dir, component), true
}

func (osAccess) exists(name string) (bool, error) {
	_, err := os.Stat(name)
	return existence(err)
}

func (osAccess) readDir(name string) ([]string, error) {
	entries, err := os.ReadDir(name)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names, nil
}

func (osAccess) open(name string) (io.ReadCloser, error) {
	return os.Open(name)
}

// assembleFighterProgram is the one implementation behind both loaders; dirs is
// the .def's folder followed by the search folders. The program it returns has
// its .cns states not yet resolved (WithStates): each loader does it once, last.
func assembleFighterProgram(files fileAccess, ch *character.Character, dirs []string, common *commonData) (prog FighterProgram, missing []string, err error) {
	entries := append([]string{}, ch.StateFiles...)
	entries = append(entries, ch.CommandFile, ch.StateCommonFile)

	var stateFiles []StateFile
	for _, entry := range entries {
		if entry == "" {
			continue
		}
		if entry == ch.CommandFile {
			stateFiles = append(stateFiles, StateFile{States: ch.Commands.States})
			continue
		}
		file, found, err := loadStateFile(files, dirs, entry)
		if err != nil {
			return FighterProgram{}, nil, err
		}
		if !found {
			missing = append(missing, entry)
			continue
		}
		stateFiles = append(stateFiles, file)
	}
	// A negative state of a later file adds to that of an earlier one for a character flagged ikemenversion (negoverride,
	// compiler.go:8347-8363). The .def's cns file, which Ikemen GO does not read as a state file, is only a fallback.
	ikemenVersion := parseIkemenVersion(ch.IkemenVersion)
	for i := range stateFiles {
		stateFiles[i].appendNegatives = ikemenVersion[0] != 0 || ikemenVersion[1] != 0
	}
	stateFiles = append(stateFiles, StateFile{States: ch.StateDefs})
	commands := ch.Commands
	commonConst := ""
	if common != nil {
		for _, name := range common.states {
			commonStates, found, err := loadStateFile(files, dirs, name)
			if err != nil {
				return FighterProgram{}, nil, err
			}
			if found {
				commonStates.appendNegatives = true
				stateFiles = append(stateFiles, commonStates)
			} else {
				missing = append(missing, name)
			}
		}
		if common.commands {
			var commonFound bool
			commands, commonFound, err = withCommonCommands(files, dirs, commands)
			if err != nil {
				return FighterProgram{}, nil, err
			}
			if !commonFound {
				missing = append(missing, commonCmdFile)
			}
		}
		commonConst = commonConstFile
	}
	var commonCommands []cmd.Command
	if common == nil || !common.commands {
		commonCommands, err = commonCommandsOf(files, dirs)
		if err != nil {
			return FighterProgram{}, nil, err
		}
	}
	width, height := localcoordOf(ch)
	constants, found, err := loadConstants(files, dirs, ch.ConstantsFile, commonConst, width, height)
	if err != nil {
		return FighterProgram{}, nil, err
	}
	if commonConst != "" && !found[0] {
		missing = append(missing, commonConstFile)
	}
	if ch.ConstantsFile != "" && !found[1] {
		missing = append(missing, ch.ConstantsFile)
	}
	if err := resolveConstantStates(stateFiles, constants); err != nil {
		return FighterProgram{}, nil, fmt.Errorf("Ikemen GO refuses this character: %w", err)
	}
	prog = newFighterProgramFromFiles(stateFiles, ch.Animations, commands, constants)
	prog.IkemenVersion = ikemenVersion
	prog.MugenVersion = parseMugenVersion(ch.MugenVersion)
	prog.Name, prog.Author, prog.DisplayName = ch.Name, ch.Author, ch.DisplayName
	prog = prog.WithCommonCommands(commonCommands)
	prog.LocalcoordWidth, prog.LocalcoordHeight = width, height
	return prog, missing, nil
}

// localcoordOf is the width and height of the space the character is written
// in, its [Info] localcoord: 320 by 240 for a width or height of 0 or less,
// which Ikemen GO would divide by.
func localcoordOf(ch *character.Character) (width, height int) {
	if ch.LocalCoordWidth <= 0 || ch.LocalCoordHeight <= 0 {
		return evaluator.DefaultLocalcoordWidth, evaluator.DefaultLocalcoordHeight
	}
	return ch.LocalCoordWidth, ch.LocalCoordHeight
}

// refused is what a loader returns: the program assembleFighterProgram built,
// or the error that Ikemen GO refuses it with (see refusedByIkemen).
func refused(prog FighterProgram, missing []string, err error) (FighterProgram, []string, error) {
	if err != nil {
		return FighterProgram{}, nil, err
	}
	prog, err = refusedByIkemen(prog)
	if err != nil {
		return FighterProgram{}, nil, err
	}
	return prog, missing, nil
}

// LoadFighterProgramUnrefused is LoadFighterProgram without Ikemen GO's
// refusal of a character with a trigger it does not compile, for a tool that
// audits the content Ikemen GO refuses too (the conformance report).
func LoadFighterProgramUnrefused(ch *character.Character, defPath string, searchDirs ...string) (prog FighterProgram, missing []string, err error) {
	dirs := append([]string{filepath.Dir(defPath)}, searchDirs...)
	prog, missing, err = assembleFighterProgram(osAccess{}, ch, dirs, nil)
	if err != nil {
		return FighterProgram{}, nil, err
	}
	return prog.WithStates(prog.States), missing, nil
}

// refusedByIkemen returns the first trigger Ikemen GO's compiler rejects, as
// an error: Ikemen GO compiles every trigger of every state when it loads a
// character (system.go:6511 Compile, compiler.go:7361 fullExpression) and
// refuses the character on the first one that does not compile -- a token
// left after the expression ("Invalid data: ]"), bytes that are no token, a
// name outside its trigger table, an empty line (compiler.go:6349). A .zss
// condition is checked the same way (the .zss compiler is the stricter of the
// two). The states are taken in number order, then the .zss blocks in file
// order.
//
// The lines of a block are read in file order (replayTriggerLines): a trigger
// read while a lower-numbered one is still missing has its error ignored and
// is not kept (compiler.go:7350-7383).
// shortcut: the controller parameters of the types outside the table and a
// state hidden by an earlier file's state of the same number are not checked.
func refusedByIkemen(prog FighterProgram) (FighterProgram, error) {
	memo := evaluator.NewParseMemo()
	// A controller is named by its place in the whole state, the controllers of the earlier parts of a negative state counted.
	before := map[int]int{}
	prog, err := prog.mapCnsStates(func(number int, def cns.StateDef) (cns.StateDef, error) {
		first := before[number]
		before[number] += len(def.Controllers)
		return withCompiledTriggers(number, first, def, memo)
	}, memo)
	if err != nil {
		return FighterProgram{}, err
	}
	before = map[int]int{}
	for part := range prog.cnsParts() {
		first := before[part.number]
		before[part.number] += len(part.def.Controllers)
		if i, err := part.compiled.Refusal(memo); err != nil {
			return FighterProgram{}, fmt.Errorf("Ikemen GO refuses this character: state %d controller %d (%s): %w", part.number, first+i, part.def.Controllers[i].Type, err)
		}
	}
	for _, c := range prog.script.Controllers() {
		if err := statemachine.ZSSRefusal(c.Ctrl); err != nil {
			return FighterProgram{}, fmt.Errorf("Ikemen GO refuses this character: %s: controller %s: %w", c.Block, c.Ctrl.Type, err)
		}
	}
	for _, expr := range prog.script.Expressions() {
		if err := evaluator.IkemenRefusal(expr.Text, true); err != nil {
			return FighterProgram{}, fmt.Errorf("Ikemen GO refuses this character: %s: expression %q: %w", expr.Block, expr.Text, err)
		}
	}
	return prog, nil
}

// withCompiledTriggers is state with each controller as Ikemen GO keeps it (compiledTriggers), or the error that refuses
// the character, which names the controller by its place in the state: first is the number of those before this part.
func withCompiledTriggers(number, first int, state cns.StateDef, memo *evaluator.ParseMemo) (cns.StateDef, error) {
	state.Controllers = slices.Clone(state.Controllers)
	for i, ctrl := range state.Controllers {
		kept, err := compiledTriggers(ctrl, memo)
		if err != nil {
			return cns.StateDef{}, fmt.Errorf("Ikemen GO refuses this character: state %d controller %d (%s): %w", number, first+i, ctrl.Type, err)
		}
		state.Controllers[i] = kept
	}
	return state, nil
}

// compiledTriggers returns ctrl as Ikemen GO keeps it (see refusedByIkemen), or
// the error that refuses it. It reads the lines of the block one after the
// other, in file order (cns.Controller.TriggerLines), as stateCompileCNS does
// (compiler.go:7350-7440 @ 54d4148a):
//   - an empty line refuses the character wherever it stands;
//   - a triggerall or trigger1 line that does not compile refuses it;
//   - a trigger<N> line (N > 1) that does not compile refuses it too, unless a
//     group below N has no kept line yet: its error is then ignored, the line is
//     dropped and does not fill its group;
//   - a line that compiles while a lower group is missing is kept;
//   - the groups from the first one with no kept line on are never evaluated;
//   - a block with no kept trigger1 is refused ("Missing trigger1").
func compiledTriggers(ctrl cns.Controller, memo *evaluator.ParseMemo) (cns.Controller, error) {
	var all []string
	var groups [][]string
	for _, line := range ctrl.TriggerLines {
		name := "triggerall"
		if line.Group > 0 {
			name = "trigger" + strconv.Itoa(line.Group)
		}
		err := refusedTrigger(name, line.Text, memo)
		if strings.TrimSpace(line.Text) == "" {
			return ctrl, err
		}
		if line.Group == 0 {
			if err != nil {
				return ctrl, err
			}
			all = append(all, line.Text)
			continue
		}
		if err != nil {
			if lowerGroupMissing(groups, line.Group) {
				continue
			}
			return ctrl, err
		}
		for len(groups) < line.Group {
			groups = append(groups, nil)
		}
		groups[line.Group-1] = append(groups[line.Group-1], line.Text)
	}
	if len(groups) == 0 || len(groups[0]) == 0 {
		return ctrl, fmt.Errorf("Missing trigger1")
	}
	kept := 0
	for kept < len(groups) && len(groups[kept]) > 0 {
		kept++
	}
	ctrl.TriggerAll = all
	ctrl.TriggerGroups = groups[:kept]
	return ctrl, nil
}

// lowerGroupMissing reports a group below group with no kept line.
func lowerGroupMissing(groups [][]string, group int) bool {
	for i := 0; i < group-1; i++ {
		if i >= len(groups) || len(groups[i]) == 0 {
			return true
		}
	}
	return false
}

// refusedTrigger returns why Ikemen GO's compiler rejects the line of the
// trigger called name, or nil.
func refusedTrigger(name, line string, memo *evaluator.ParseMemo) error {
	if strings.TrimSpace(line) == "" {
		return fmt.Errorf("%s cannot be empty", name)
	}
	if err := memo.Refusal(line); err != nil {
		return fmt.Errorf("trigger %q: %w", line, err)
	}
	return nil
}

// loadConstants reads the character's constants file, the .def's "cns"
// entry, searched in the same folders as a state file (Ikemen GO
// src/char.go:4403 LoadFile dirs {def, "", "data/"}), over the common
// constants file when common names one that is found (commonFound). It
// returns nil when the entry is empty or found in no folder, there is no
// common file and the character is 320 wide, and the character keeps Ikemen
// GO's defaults; the defaults it leaves out are scaled to its width and height.
func loadConstants(files fileAccess, dirs []string, entry, common string, width, height int) (constants *evaluator.Constants, found [2]bool, err error) {
	var readers []io.Reader
	if common != "" {
		name, ok, err := searchFile(files, dirs, common)
		if err != nil {
			return nil, found, fmt.Errorf("constants file %q: %w", common, err)
		}
		if ok {
			f, err := files.open(name)
			if err != nil {
				return nil, found, fmt.Errorf("opening constants file %q: %w", common, err)
			}
			defer f.Close()
			readers, found[0] = append(readers, f), true
		}
	}
	if entry != "" {
		name, ok, err := searchFile(files, dirs, slashed(entry))
		if err != nil {
			return nil, found, fmt.Errorf("constants file %q: %w", entry, err)
		}
		if ok {
			f, err := files.open(name)
			if err != nil {
				return nil, found, fmt.Errorf("opening constants file %q: %w", entry, err)
			}
			defer f.Close()
			readers, found[1] = append(readers, f), true
		}
	}
	if len(readers) == 0 && width == evaluator.DefaultLocalcoordWidth {
		return nil, found, nil
	}
	constants, err = evaluator.ParseConstantFilesAt(width, height, readers...)
	if err != nil {
		return nil, found, fmt.Errorf("constants files of %q: %w", entry, err)
	}
	return constants, found, nil
}

// withCommonCommands appends the commands of data/common.cmd to the
// character's, as Ikemen GO appends its text to the character's .cmd
// (compiler.go:8621-8634); found is false when no folder holds the file.
func withCommonCommands(files fileAccess, dirs []string, commands cmd.CommandFile) (cmd.CommandFile, bool, error) {
	name, ok, err := searchFile(files, dirs, commonCmdFile)
	if err != nil {
		return commands, false, fmt.Errorf("command file %q: %w", commonCmdFile, err)
	}
	if !ok {
		return commands, false, nil
	}
	f, err := files.open(name)
	if err != nil {
		return commands, false, fmt.Errorf("opening command file %q: %w", commonCmdFile, err)
	}
	defer f.Close()
	common, err := cmd.Parse(f)
	if err != nil {
		return commands, false, fmt.Errorf("parsing command file %q: %w", name, err)
	}
	commands.Commands = append(slices.Clone(commands.Commands), common.Commands...)
	return commands, true, nil
}

// commonCommandsOf are the commands of data/common.cmd in file order, none when no folder holds the file.
func commonCommandsOf(files fileAccess, dirs []string) ([]cmd.Command, error) {
	common, found, err := withCommonCommands(files, dirs, cmd.CommandFile{})
	if err != nil || !found {
		return nil, err
	}
	return common.Commands, nil
}

// loadStateFile finds entry in dirs, falling back to "<entry>.zss", and
// parses it by its extension.
func loadStateFile(files fileAccess, dirs []string, entry string) (StateFile, bool, error) {
	relPath := slashed(entry)
	name, ok, err := searchFile(files, dirs, relPath)
	if err == nil && !ok && !strings.EqualFold(filepath.Ext(relPath), ".zss") {
		name, ok, err = searchFile(files, dirs, relPath+".zss")
	}
	if err != nil {
		return StateFile{}, false, fmt.Errorf("state file %q: %w", entry, err)
	}
	if !ok {
		return StateFile{}, false, nil
	}
	f, err := files.open(name)
	if err != nil {
		return StateFile{}, false, fmt.Errorf("opening state file %q: %w", entry, err)
	}
	defer f.Close()
	if strings.EqualFold(filepath.Ext(name), ".zss") {
		script, err := zss.Parse(f)
		if err != nil {
			return StateFile{}, false, fmt.Errorf("state script %q: %w", name, err)
		}
		return StateFile{Script: &script}, true, nil
	}
	defs, err := cns.Parse(f)
	if err != nil {
		return StateFile{}, false, fmt.Errorf("parsing state file %q: %w", entry, err)
	}
	return StateFile{States: defs}, true, nil
}

// slashed turns the backslashes of a name written for Windows into slashes.
func slashed(name string) string {
	return strings.ReplaceAll(name, "\\", "/")
}

// searchFile returns the first dir's match for relPath, in dirs order; an
// error when a folder or file cannot be read.
func searchFile(files fileAccess, dirs []string, relPath string) (string, bool, error) {
	for _, dir := range dirs {
		name, ok, err := resolveCaseInsensitive(files, dir, relPath)
		if err != nil {
			return "", false, err
		}
		if ok {
			return name, true, nil
		}
	}
	return "", false, nil
}

// resolveCaseInsensitive resolves relPath under base one component at a time,
// matching each component case-insensitively when no exact match exists, as
// real .def files are written for case-insensitive Windows filesystems. It
// reports false when a component has no match, an error when a folder or a
// file on the way cannot be read.
func resolveCaseInsensitive(files fileAccess, base, relPath string) (string, bool, error) {
	current := base
	for _, component := range strings.Split(relPath, "/") {
		if component == "" || component == "." {
			continue
		}
		candidate, ok := files.join(current, component)
		if !ok {
			return "", false, nil
		}
		found, err := files.exists(candidate)
		if err != nil {
			return "", false, err
		}
		if found {
			current = candidate
			continue
		}
		names, err := files.readDir(current)
		if errors.Is(err, fs.ErrNotExist) {
			return "", false, nil
		}
		if err != nil {
			return "", false, err
		}
		match := ""
		for _, name := range names {
			if strings.EqualFold(name, component) {
				match = name
				break
			}
		}
		if match == "" {
			return "", false, nil
		}
		current, ok = files.join(current, match)
		if !ok {
			return "", false, nil
		}
	}
	return current, true, nil
}

// parseIkemenVersion is Ikemen GO's ParseIkemenVersion (common.go:931-945):
// up to three dot-separated numbers, stopping at the first that is not one.
func parseIkemenVersion(raw string) [3]uint16 {
	var ver [3]uint16
	for i, part := range strings.Split(raw, ".") {
		if i >= len(ver) {
			break
		}
		v, err := strconv.ParseUint(strings.TrimSpace(part), 10, 16)
		if err != nil {
			break
		}
		ver[i] = uint16(v)
	}
	return ver
}

// parseMugenVersion is Ikemen GO's ParseMugenVersion (common.go:947-965):
// two dot-separated numbers, kept only for MUGEN 1.0 and 1.1; anything else,
// an absent or unreadable version included, is WinMUGEN's 0.5.
func parseMugenVersion(raw string) [2]uint16 {
	winMugen := [2]uint16{0, 5}
	var ver [2]uint16
	for i, part := range strings.Split(raw, ".") {
		if i >= len(ver) {
			break
		}
		v, err := strconv.ParseUint(strings.TrimSpace(part), 10, 16)
		if err != nil {
			return winMugen
		}
		ver[i] = uint16(v)
	}
	if ver == [2]uint16{1, 0} || ver == [2]uint16{1, 1} {
		return ver
	}
	return winMugen
}

// resolveConstantStates gives the "[Statedef const(name)]" states the number of the
// constant the character's [Constants] section holds under that name; the library
// leaves it 0. A name the section lacks, or a constant that is not an integer,
// refuses the character (scanStateDef, compiler.go:7759-7792; the "+1" header is
// state -10, which the library gives).
func resolveConstantStates(files []StateFile, constants *evaluator.Constants) error {
	for _, file := range files {
		for i, def := range file.States {
			name, ok := def.ConstantName()
			if !ok {
				continue
			}
			v, found := constants.Custom(name)
			switch {
			case !found:
				return fmt.Errorf("StateDef constant not found: %s", name)
			case v.Kind != evaluator.KindInt:
				return fmt.Errorf("StateDef constant is not an integer: %s", name)
			}
			file.States[i].Number = v.Int()
		}
	}
	return nil
}
