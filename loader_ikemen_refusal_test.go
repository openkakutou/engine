package engine

import (
	"fmt"
	"strings"
	"testing"

	"github.com/openkakutou/character"
)

// stateWithTrigger is a .cns state file with one Null controller whose
// trigger1 line is trigger.
func stateWithTrigger(trigger string) string {
	return "[Statedef 100]\ntype = S\n\n[State 100, x]\ntype = Null\ntrigger1 = " + trigger + "\n"
}

func loadProgramOf(t *testing.T, name, stFile, content string) error {
	t.Helper()
	dir := t.TempDir()
	defPath := writeCharacter(t, dir, name, dupOwnCNS, "cns = "+name+".cns\nst = "+stFile, map[string]string{stFile: content})
	ch, err := character.Load(defPath)
	if err != nil {
		t.Fatalf("character.Load: %v", err)
	}
	_, _, err = LoadFighterProgram(ch, defPath)
	return err
}

// Ikemen GO compiles every trigger of every state when it loads a character
// (system.go:6511, compiler.go:7361 fullExpression) and refuses the character
// on the first one it rejects: a token left after the expression ("Invalid
// data: ]"), bytes that are no token (Shift-JIS ideographic spaces after a
// trigger) and a name outside its trigger table (Rand).
func TestLoadFighterProgram_TriggerIkemenRejects_RefusesTheCharacterNamingIt(t *testing.T) {
	cases := []struct{ name, trigger string }{
		{"stray bracket", "!NumPartner || (StateNo != [1251109,1251114])]"},
		{"ideographic spaces", "Var(59) != 1\x81@\x81@"},
		{"unknown function", "Rand(1,100) < 5"},
	}
	for _, tc := range cases {
		err := loadProgramOf(t, "bad", "bad_st.cns", stateWithTrigger(tc.trigger))
		if err == nil {
			t.Errorf("%s: LoadFighterProgram accepted trigger %q", tc.name, tc.trigger)
			continue
		}
		if !strings.Contains(err.Error(), "state 100") || !strings.Contains(err.Error(), fmt.Sprintf("%q", tc.trigger)) {
			t.Errorf("%s: error %q names neither state 100 nor the trigger", tc.name, err)
		}
	}
}

// A trigger of a later line the numbering skips is not compiled as a
// trigger Ikemen GO keeps: with no trigger2, trigger3 is dropped
// (compiler.go:7361-7365).
func TestLoadFighterProgram_TriggerIkemenCompilesOrSkips_LoadsTheCharacter(t *testing.T) {
	for name, content := range map[string]string{
		"animelem skipping to its equals":  stateWithTrigger("animelem[1,17] && anim=3600"),
		"Width edge with a trailing comma": "[Statedef 100]\ntype = S\n\n[State 100, x]\ntype = Width\ntrigger1 = 1\nedge = 32,\n",
		"trigger after a missing number":   stateWithTrigger("1") + "trigger3 = Rand(1,100)\n",
	} {
		if err := loadProgramOf(t, "ok", "ok_st.cns", content); err != nil {
			t.Errorf("%s: LoadFighterProgram refused: %v", name, err)
		}
	}
}

func TestLoadFighterProgram_ZssConditionIkemenRejects_RefusesTheCharacterNamingTheBlock(t *testing.T) {
	err := loadProgramOf(t, "zbad", "zbad_st.zss", "[Statedef 7; type: S;]\nif Rand(1,100) < 5 {\n\tnull{}\n}\n")
	if err == nil {
		t.Fatal("LoadFighterProgram accepted a .zss condition with Rand(1,100)")
	}
	if !strings.Contains(err.Error(), "Statedef 7") || !strings.Contains(err.Error(), "Rand(1,100)") {
		t.Errorf("error %q names neither the block nor the condition", err)
	}
	if err := loadProgramOf(t, "zok", "zok_st.zss", "[Statedef 7; type: S;]\nif Random < 500 {\n\tnull{}\n}\n"); err != nil {
		t.Errorf("a .zss condition on Random was refused: %v", err)
	}
}

func loadProgramFor(t *testing.T, content string) (FighterProgram, error) {
	t.Helper()
	dir := t.TempDir()
	defPath := writeCharacter(t, dir, "g", dupOwnCNS, "cns = g.cns\nst = g_st.cns", map[string]string{"g_st.cns": content})
	ch, err := character.Load(defPath)
	if err != nil {
		t.Fatalf("character.Load: %v", err)
	}
	prog, _, err := LoadFighterProgram(ch, defPath)
	return prog, err
}

// stateOf is a .cns state file with one Null controller made of lines.
func stateOf(lines string) string {
	return "[Statedef 100]\ntype = S\n\n[State 100, x]\ntype = Null\n" + lines
}

// A trigger read while a lower-numbered one is still missing has its error
// ignored (compiler.go:7350-7383), and the order of the lines is not kept: only
// triggerall and trigger1 are refused with certainty.
func TestLoadFighterProgram_TriggerAllOrTrigger1Rejected_RefusesWhateverTheLineOrder(t *testing.T) {
	for name, lines := range map[string]string{
		"triggerall":                   "triggerall = Rand(1,100) < 5\ntrigger1 = 1\n",
		"trigger1 after a later group": "trigger2 = 1\ntrigger1 = Rand(1,100) < 5\n",
	} {
		if _, err := loadProgramFor(t, stateOf(lines)); err == nil {
			t.Errorf("%s: LoadFighterProgram accepted a character Ikemen GO refuses", name)
		}
	}
}

func TestLoadFighterProgram_EmptyTriggerAllOrTrigger1_RefusesWithIkemenGOsMessage(t *testing.T) {
	for _, tc := range []struct{ lines, want string }{
		{"trigger1 =\n", "trigger1 cannot be empty"},
		{"triggerall =\ntrigger1 = 1\n", "triggerall cannot be empty"},
	} {
		_, err := loadProgramFor(t, stateOf(tc.lines))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: error %v, want one mentioning %q", tc.lines, err, tc.want)
		}
	}
}

// Ikemen GO plays a character whose trigger from group 2 on does not compile
// when the line comes before a lower group (the error is ignored and the line
// not kept); this engine cannot tell the line order, so it drops such a line
// and a group the drop empties ends the groups, as Ikemen GO's loop does.
func TestLoadFighterProgram_UncompilableTriggerOfLaterGroup_IsDroppedNotRefused(t *testing.T) {
	cases := []struct {
		name, lines string
		want        [][]string
	}{
		{"group of one line", "trigger2 = Rand(1,100) < 5\ntrigger1 = 1\n", [][]string{{"1"}}},
		{"one line of a group of two", "trigger1 = 1\ntrigger2 = Rand(1,100) < 5\ntrigger2 = Time = 1\n", [][]string{{"1"}, {"Time = 1"}}},
		{"group emptied, a later group cut", "trigger1 = 1\ntrigger2 = Rand(1,100) < 5\ntrigger3 = Time = 2\n", [][]string{{"1"}}},
	}
	for _, tc := range cases {
		prog, err := loadProgramFor(t, stateOf(tc.lines))
		if err != nil {
			t.Errorf("%s: LoadFighterProgram refused: %v", tc.name, err)
			continue
		}
		got := prog.States[100].Controllers[0].TriggerGroups
		if fmt.Sprint(got) != fmt.Sprint(tc.want) {
			t.Errorf("%s: TriggerGroups = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestLoadFighterProgram_EmptyTriggerOfLaterGroup_RefusesWithIkemenGOsMessage(t *testing.T) {
	_, err := loadProgramFor(t, stateOf("trigger1 = 1\ntrigger2 =\n"))
	if err == nil || !strings.Contains(err.Error(), "trigger2 cannot be empty") {
		t.Errorf("error %v, want one mentioning \"trigger2 cannot be empty\"", err)
	}
}
