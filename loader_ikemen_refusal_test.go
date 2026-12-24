package engine

import (
	"fmt"
	"strings"
	"testing"

	"github.com/openkakutou/character"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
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

// Ikemen GO reads the lines in file order (compiler.go:7350-7440): a trigger
// from group 2 on that does not compile is ignored, and not kept, while a lower
// group has no line yet, and refuses the character otherwise. Each case ran in
// the nightly (.vibe/decisions/044): a faulty trigger2 before trigger1 plays,
// after it is refused, and so on.
func TestLoadFighterProgram_UncompilableTriggerOfLaterGroup_FollowsTheOrderOfTheLines(t *testing.T) {
	const bad = "Rand(1,100) < 5"
	played := []struct {
		name, lines string
		want        [][]string
	}{
		{"trigger2 before trigger1", "trigger2 = " + bad + "\ntrigger1 = 1\n", [][]string{{"1"}}},
		{"trigger2 before trigger1, trigger3 after", "trigger2 = " + bad + "\ntrigger1 = 1\ntrigger3 = " + bad + "\n", [][]string{{"1"}}},
		{"trigger3 with no trigger2", "trigger1 = 1\ntrigger3 = " + bad + "\n", [][]string{{"1"}}},
		{"a good trigger3 with no trigger2 is not evaluated", "trigger1 = 1\ntrigger3 = Time = 2\n", [][]string{{"1"}}},
		{"a good trigger2 before trigger1", "trigger2 = Time = 1\ntrigger1 = 1\n", [][]string{{"1"}, {"Time = 1"}}},
		{"a faulty line then a good one of the group", "trigger2 = " + bad + "\ntrigger1 = 1\ntrigger2 = Time = 1\n", [][]string{{"1"}, {"Time = 1"}}},
	}
	for _, tc := range played {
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
	// "trigger1 time = 0": Ikemen GO ends the name at the first space and reads
	// trigger1 = 0 (the nightly plays it: Bowser, Mai, Ragna, Ruby, Kuroko, Natsu
	// and nine more of the collection), which the library keeps as a parameter.
	if _, err := loadProgramFor(t, stateOf("trigger1 time = 0\n")); err != nil {
		t.Errorf("a trigger1 followed by a word: LoadFighterProgram refused: %v", err)
	}
	for name, lines := range map[string]string{
		"trigger2 after trigger1":                         "trigger1 = 1\ntrigger2 = " + bad + "\n",
		"trigger2 after a good trigger2":                  "trigger1 = 1\ntrigger2 = 1\ntrigger2 = " + bad + "\n",
		"trigger3 after trigger2 refilled":                "trigger2 = " + bad + "\ntrigger1 = 1\ntrigger2 = 1\ntrigger3 = " + bad + "\n",
		"after a constant false trigger1":                 "trigger1 = 0\ntrigger2 = " + bad + "\n",
		"trigger3 after a constant false trigger2":        "trigger1 = 1\ntrigger2 = 0\ntrigger3 = " + bad + "\n",
		"triggerall after trigger1":                       "trigger1 = 1\ntriggerall = " + bad + "\n",
		"trigger3 after trigger1 and a lone bad trigger2": "trigger3 = " + bad + "\ntrigger1 = 1\ntrigger2 = " + bad + "\n",
		"no trigger1 but a faulty trigger2":               "trigger2 = " + bad + "\n",
		"no trigger1":                                     "trigger2 = 1\n",
		"only triggerall":                                 "triggerall = 1\n",
		"no trigger":                                      "",
	} {
		if _, err := loadProgramFor(t, stateOf(lines)); err == nil {
			t.Errorf("%s: LoadFighterProgram accepted a character Ikemen GO refuses", name)
		}
	}
}

func TestLoadFighterProgram_EmptyTriggerOfLaterGroup_RefusesWithIkemenGOsMessage(t *testing.T) {
	_, err := loadProgramFor(t, stateOf("trigger1 = 1\ntrigger2 =\n"))
	if err == nil || !strings.Contains(err.Error(), "trigger2 cannot be empty") {
		t.Errorf("error %v, want one mentioning \"trigger2 cannot be empty\"", err)
	}
}

// What the kept groups play follows the lines Ikemen GO keeps: a faulty
// trigger2 read before trigger1 leaves no group 2, so a trigger3 is never
// evaluated, and a good trigger2 read after it is group 2.
func TestLoadFighterProgram_KeptGroups_AreWhatTheControllerRuns(t *testing.T) {
	const bad = "Rand(1,100) < 5"
	for _, tc := range []struct {
		name, lines string
		runs        bool
	}{
		{"group 1 true", "trigger1 = 1\n", true},
		{"group 2 true after a faulty one was ignored", "trigger2 = " + bad + "\ntrigger1 = 0\ntrigger2 = 1\n", true},
		{"a faulty trigger2 alone leaves no group 2", "trigger2 = " + bad + "\ntrigger1 = 0\ntrigger3 = 1\n", false},
		{"trigger3 with no trigger2 is never evaluated", "trigger1 = 0\ntrigger3 = 1\n", false},
	} {
		prog, err := loadProgramFor(t, "[Statedef 100]\ntype = S\n\n[State 100, x]\ntype = VarSet\nvar(0) = 1\n"+tc.lines)
		if err != nil {
			t.Errorf("%s: LoadFighterProgram refused: %v", tc.name, err)
			continue
		}
		ctx := evaluator.Context{FighterState: match.FighterState{StateNo: 100}}
		if _, err := prog.stepIn(&ctx, 100, false); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got := ctx.Vars[0] == 1; got != tc.runs {
			t.Errorf("%s: the controller ran = %v, want %v", tc.name, got, tc.runs)
		}
	}
}

// A .zss VarSet or VarAdd with a `value` and no variable number (v, fv, sysv, sysfv) is refused when
// the character loads, where a .cns only warns (varSetOlderSub,
// compiler_functions.go:2718-2722, c.zssMode).
func TestLoadFighterProgram_ZSSVarSetWithAValueAndNoVariableRefusesTheCharacter(t *testing.T) {
	body := "[StateDef 100; type: S;]\n\nVarSet {\n\tvalue: 5;\n}\n"
	err := loadProgramOf(t, "bad", "bad_st.zss", body)
	if err == nil || !strings.Contains(err.Error(), "VarSet does not specify variable number") || !strings.Contains(err.Error(), "Statedef 100") {
		t.Errorf("error = %v, want the character refused with VarSet's message, naming the state", err)
	}
	ok := "[StateDef 100; type: S;]\n\nVarSet {\n\tv: 1;\n\tvalue: 3;\n}\n"
	if err := loadProgramOf(t, "good", "good_st.zss", ok); err != nil {
		t.Errorf("a VarSet with a variable only was refused: %v", err)
	}
}
