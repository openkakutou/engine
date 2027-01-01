package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/openkakutou/character"
	"github.com/openkakutou/engine/v2/match"
)

const dupOwnCNS = "[Statedef 0]\nanim = 1\n\n[Statedef 5]\nanim = 5\n"
const dupStCNS = "[Statedef 0]\nanim = 7\n\n[Statedef 9]\nanim = 9\n\n[Statedef 9]\nanim = 99\n"
const dupCommonCNS = "[Statedef 0]\nanim = 8\n\n[Statedef 5000]\nanim = 50\n"

func TestLoadFighterProgram_DuplicateStateNumbers_FirstFileInReferenceOrderWins(t *testing.T) {
	dir := t.TempDir()
	defPath := writeCharacter(t, dir, "dup", dupOwnCNS, "cns = dup.cns\nst = dup_st.cns\nstcommon = dup_common.cns",
		map[string]string{"dup_st.cns": dupStCNS, "dup_common.cns": dupCommonCNS})
	ch, err := character.Load(defPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	prog, _, err := LoadFighterProgram(ch, defPath)
	if err != nil {
		t.Fatalf("LoadFighterProgram: %v", err)
	}
	table := prog.States
	// st file beats stcommon and the cns file for state 0; within one file
	// the first definition of state 9 wins (the second is skipped).
	want := map[int]int{0: 7, 5: 5, 9: 9, 5000: 50}
	if len(table) != len(want) {
		t.Errorf("table has %d states, want %d", len(table), len(want))
	}
	for number, anim := range want {
		if got := table[number].Anim; got != anim {
			t.Errorf("state %d Anim = %d, want %d", number, got, anim)
		}
	}
}

func TestLoadFighterProgram_MissingStcommonFile_IsIgnored(t *testing.T) {
	dir := t.TempDir()
	defPath := writeCharacter(t, dir, "nocommon", dupOwnCNS, "cns = nocommon.cns\nstcommon = common1.cns", nil)
	ch, err := character.Load(defPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	prog, _, err := LoadFighterProgram(ch, defPath)
	if err != nil {
		t.Fatalf("LoadFighterProgram: %v", err)
	}
	table := prog.States
	if len(table) != 2 {
		t.Errorf("table has %d states, want 2 (the cns file's)", len(table))
	}
}

func TestLoadFighterProgram_UnparsableStateFile_ReturnsError(t *testing.T) {
	dir := t.TempDir()
	defPath := writeCharacter(t, dir, "bad", dupOwnCNS, "cns = bad.cns\nst = bad_st.zss", map[string]string{"bad_st.zss": "[Statedef 1; type: S\n"})
	ch, err := character.Load(defPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if _, _, err := LoadFighterProgram(ch, defPath); err == nil {
		t.Fatal("LoadFighterProgram returned nil error for an unparsable state file")
	}
}

const cmdWithoutStatedefCMD = `[Command]
name = "QCF_a"
command = ~D, DF, F, a
time = 15

[State -1, Fireball]
type = ChangeState
value = 200
trigger1 = Command = "QCF_a"
`

func TestLoadFighterProgram_CmdFileWithoutStatedefMinusOne_HasState(t *testing.T) {
	dir := t.TempDir()
	defPath := writeCharacter(t, dir, "nohdr", dupOwnCNS, "cns = nohdr.cns\ncmd = nohdr.cmd",
		map[string]string{"nohdr.cmd": cmdWithoutStatedefCMD})
	ch, err := character.Load(defPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	prog, _, err := LoadFighterProgram(ch, defPath)
	if err != nil {
		t.Fatalf("LoadFighterProgram: %v", err)
	}
	table := prog.States
	def, ok := table[-1]
	if !ok || len(def.Controllers) != 1 || def.Controllers[0].Type != "ChangeState" {
		t.Errorf("state -1 = %+v (present %v), want one ChangeState controller", def, ok)
	}
}

const zssFirstSt = "[Statedef 9; type: S;]\nnull{}\n\n[Statedef 30; type: S;]\nnull{}\n"
const cnsAfterZss = "[Statedef 0]\nanim = 1\n\n[Statedef 9]\nanim = 99\n\n[Statedef 7]\nanim = 7\n"

func TestLoadFighterProgram_ZssFileBeforeCnsFile_ZssWinsTheSharedStateNumber(t *testing.T) {
	// Ikemen GO compiles st, stN, cmd, stcommon in that order whatever the
	// format and keeps the first definition (src/compiler.go:8776-8798,
	// :7538-7539), so .cns state 9 loses to the earlier .zss one and 7 stays.
	dir := t.TempDir()
	defPath := writeCharacter(t, dir, "mix", cnsAfterZss, "cns = mix.cns\nst = mix_st.zss", map[string]string{"mix_st.zss": zssFirstSt})
	ch, err := character.Load(defPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	prog, _, err := LoadFighterProgram(ch, defPath)
	if err != nil {
		t.Fatalf("LoadFighterProgram: %v", err)
	}
	if _, ok := prog.States[9]; ok {
		t.Error(".cns state 9 is in the table, want the earlier .zss one to win")
	}
	if prog.States[7].Anim != 7 || prog.States[0].Anim != 1 {
		t.Errorf("states 7, 0 Anim = %d, %d, want 7, 1 (the .cns states nobody else defines)", prog.States[7].Anim, prog.States[0].Anim)
	}
	rt, err := prog.NewRuntime(match.FighterState{StateNo: 30})
	if err != nil || rt.Context.StateNo != 30 {
		t.Errorf("NewRuntime(30) = %+v, %v, want the .zss state 30 to exist", rt.Context.StateNo, err)
	}
}

func TestLoadFighterProgram_StcommonFallsBackToItsZssFile(t *testing.T) {
	// A "stcommon = common1.cns" with no such file but a "common1.cns.zss"
	// next to the character is loaded as .zss (Ikemen GO stateCompile, :7181).
	dir := t.TempDir()
	defPath := writeCharacter(t, dir, "fb", dupOwnCNS, "cns = fb.cns\nstcommon = common1.cns", map[string]string{"common1.cns.zss": "[Statedef 5000; type: S;]\nnull{}\n"})
	ch, err := character.Load(defPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	prog, _, err := LoadFighterProgram(ch, defPath)
	if err != nil {
		t.Fatalf("LoadFighterProgram: %v", err)
	}
	if _, err := prog.NewRuntime(match.FighterState{StateNo: 5000}); err != nil {
		t.Errorf("state 5000 of the fallback .zss is missing: %v", err)
	}
}

func TestLoadFighterProgram_UnreadableZssFile_ReturnsErrorNamingIt(t *testing.T) {
	dir := t.TempDir()
	defPath := writeCharacter(t, dir, "bz", dupOwnCNS, "cns = bz.cns\nst = bz_st.zss", map[string]string{"bz_st.zss": "[Statedef 5\nnull{}\n"})
	ch, err := character.Load(defPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	_, _, err = LoadFighterProgram(ch, defPath)
	if err == nil || !strings.Contains(err.Error(), "bz_st.zss") {
		t.Errorf("err = %v, want one naming bz_st.zss", err)
	}
}

func TestLoadFighterProgram_MissingZssStcommonFile_IsIgnoredLikeAMissingCnsOne(t *testing.T) {
	// kfm_zss.def says "stcommon = common1.cns.zss", a file of Ikemen GO's
	// data/ folder: character.Load records it as unreadable, the harness
	// skips it as it skips a missing common1.cns.
	dir := t.TempDir()
	defPath := writeCharacter(t, dir, "nz", dupOwnCNS, "cns = nz.cns\nstcommon = common1.cns.zss", nil)
	ch, err := character.Load(defPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	prog, _, err := LoadFighterProgram(ch, defPath)
	if err != nil {
		t.Fatalf("LoadFighterProgram returned %v, want the missing common file ignored", err)
	}
	if len(prog.States) != 2 {
		t.Errorf("table has %d states, want 2 (the cns file's)", len(prog.States))
	}
}

// writeCharacter writes a minimal character into dir: base.def with the given
// [Files] lines, base.cns (when cnsSource is set), the reference kfm's sprite
// and animation files, and every extra file (name -> content).
func writeCharacter(t *testing.T, dir, base, cnsSource, filesLines string, extra map[string]string) string {
	t.Helper()
	src := filepath.Join(referenceDir, "chars", "kfm")
	write := func(name string, content []byte) {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o644); err != nil {
			t.Fatalf("test setup: writing %s: %v", name, err)
		}
	}
	for _, name := range []string{"kfm.sff", "kfm.air"} {
		data, err := os.ReadFile(filepath.Join(src, name))
		if err != nil {
			t.Fatalf("test setup: %v", err)
		}
		write(name, data)
	}
	write(base+".def", []byte("[Info]\nname = \""+base+"\"\n\n[Files]\nsprite = kfm.sff\nanim = kfm.air\n"+filesLines+"\n"))
	if cnsSource != "" {
		write(base+".cns", []byte(cnsSource))
	}
	for name, content := range extra {
		write(name, []byte(content))
	}
	return filepath.Join(dir, base+".def")
}

// "[Statedef const(name)]" takes the number of the constant of that name in the
// character's [Constants] section; a missing name or a constant that is not an
// integer refuses the character (scanStateDef, compiler.go:7759-7792). "+1" is state
// -10.
func TestLoadFighterProgram_AStatedefNumberedByAConstant(t *testing.T) {
	cns := "[Constants]\nMyState = 1234\nHalf = 1.5\n\n[Statedef 0]\nanim = 1\n\n[Statedef const(MyState)]\nanim = 7\n\n[Statedef +1]\nanim = 8\n"
	dir := t.TempDir()
	defPath := writeCharacter(t, dir, "const", cns, "cns = const.cns\nst = const.cns", nil)
	ch, err := character.Load(defPath)
	if err != nil {
		t.Fatal(err)
	}
	prog, _, err := LoadFighterProgram(ch, defPath)
	if err != nil {
		t.Fatal(err)
	}
	if !prog.hasState(1234) || !prog.hasState(-10) {
		t.Errorf("states 1234 and -10 present: %v and %v, want both", prog.hasState(1234), prog.hasState(-10))
	}
	if prog.States[1234].Anim != 7 || prog.States[0].Anim != 1 {
		t.Errorf("state 1234 anim %d, state 0 anim %d, want 7 and 1 (it did not take state 0's place)", prog.States[1234].Anim, prog.States[0].Anim)
	}
	for name, want := range map[string]string{"Missing": "StateDef constant not found: missing", "Half": "StateDef constant is not an integer: half"} {
		bad := "[Constants]\nHalf = 1.5\n\n[Statedef 0]\nanim = 1\n\n[Statedef const(" + name + ")]\nanim = 7\n"
		defPath := writeCharacter(t, t.TempDir(), "bad", bad, "cns = bad.cns\nst = bad.cns", nil)
		ch, err := character.Load(defPath)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := LoadFighterProgram(ch, defPath); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error = %v, want it to contain %q", name, err, want)
		}
	}
}

const negativeA = "[Statedef -2]\n\n[State -2, a]\ntype = VarSet\ntrigger1 = 1\nv = 1\nvalue = 1\n"
const negativeB = "[Statedef -2]\n\n[State -2, b]\ntype = VarSet\ntrigger1 = 1\nv = 2\nvalue = 2\n"

func negativeStateControllers(t *testing.T, ikemen bool, cnsSource, filesLines string) int {
	t.Helper()
	dir := t.TempDir()
	defPath := writeCharacter(t, dir, "neg", cnsSource, filesLines, map[string]string{"neg_a.cns": negativeA, "neg_b.cns": negativeB, "neg_twice.cns": negativeA + "\n" + negativeB})
	if ikemen {
		def, err := os.ReadFile(defPath)
		if err != nil {
			t.Fatal(err)
		}
		def = []byte(strings.Replace(string(def), "[Info]\n", "[Info]\nikemenversion = 1.0\n", 1))
		if err := os.WriteFile(defPath, def, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ch, err := character.Load(defPath)
	if err != nil {
		t.Fatalf("character.Load: %v", err)
	}
	prog, _, err := LoadFighterProgram(ch, defPath)
	if err != nil {
		t.Fatalf("LoadFighterProgram: %v", err)
	}
	return negativeControllers(prog, -2)
}

// negativeControllers is the number of .cns controllers the program runs in the negative state number.
func negativeControllers(prog FighterProgram, number int) int {
	total := len(prog.States[number].Controllers)
	for _, part := range prog.negative[number] {
		total += len(part.extra.Controllers)
	}
	return total
}

// A negative .cns state defined in several files of a character flagged ikemenversion keeps the controllers of all of
// them in file order, as Ikemen GO does (compiler.go:7111, 8034-8049, v1.0.0); a MUGEN character keeps the first
// file's (:7538). The match probe-target, whose -2 of the fighter is in a second file.
func TestLoadFighterProgram_ANegativeStateInTwoFilesKeepsBothOnlyForAnIkemenCharacter(t *testing.T) {
	for _, c := range []struct {
		ikemen bool
		want   int
	}{{true, 2}, {false, 1}} {
		if got := negativeStateControllers(t, c.ikemen, "", "st = neg_a.cns\nst1 = neg_b.cns"); got != c.want {
			t.Errorf("ikemen character %v: %d controllers in -2, want %d", c.ikemen, got, c.want)
		}
	}
}

// The file of the .def's cns key is a state file of its own only when no other holds the states: it is not added a
// second time to the one the st key names.
func TestLoadFighterProgram_TheCnsFileAlsoNamedInStIsNotAppendedToItself(t *testing.T) {
	if got := negativeStateControllers(t, true, negativeA, "cns = neg.cns\nst = neg.cns"); got != 1 {
		t.Errorf("%d controllers in -2, want 1", got)
	}
}

// A negative state written twice in one file keeps the first and skips the second (existInThisFile, compiler.go:6798-6834),
// the character flagged ikemenversion too: it appends across files only. The match probe-target, tick 190.
func TestLoadFighterProgram_ANegativeStateTwiceInOneFileKeepsTheFirst(t *testing.T) {
	if got := negativeStateControllers(t, true, "", "st = neg_twice.cns\nst1 = neg_b.cns"); got != 2 {
		t.Errorf("%d controllers in -2, want 2: the first of neg_twice.cns and the one of neg_b.cns", got)
	}
}

// The refusal of a controller in a later file's part of a negative state names its place in the state, the controllers of
// the earlier parts counted: here the second, of -2's two.
func TestLoadFighterProgram_ARefusalInALaterPartOfANegativeStateNamesTheControllerInTheWholeState(t *testing.T) {
	dir := t.TempDir()
	bad := "[Statedef -2]\n\n[State -2, bad]\ntype = Null\ntrigger1 = Rand(1,100) < 5\n"
	defPath := writeCharacter(t, dir, "neg", "", "st = neg_a.cns\nst1 = neg_bad.cns", map[string]string{"neg_a.cns": negativeA, "neg_bad.cns": bad})
	def, err := os.ReadFile(defPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(defPath, []byte(strings.Replace(string(def), "[Info]\n", "[Info]\nikemenversion = 1.0\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	ch, err := character.Load(defPath)
	if err != nil {
		t.Fatalf("character.Load: %v", err)
	}
	_, _, err = LoadFighterProgram(ch, defPath)
	if err == nil || !strings.Contains(err.Error(), "state -2 controller 1 ") {
		t.Errorf("error %v, want one naming state -2 controller 1", err)
	}
}
