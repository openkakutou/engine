package engine

import (
	"strings"
	"testing"

	"github.com/openkakutou/character"
)

// stateWithController is a .cns state file with one controller of type typ,
// its parameters the lines in params.
func stateWithController(typ, params string) string {
	return "[Statedef 100]\ntype = S\n\n[State 100, x]\ntype = " + typ + "\ntrigger1 = 1\n" + params
}

// Ikemen GO compiles the parameters of every controller when it loads a
// character: a variable controller that names no variable refuses it
// ("Variable or value parameter not specified", the nightly run of
// 2026-12-22, .vibe/decisions/043).
func TestLoadFighterProgram_VarSetNamingNoVariable_RefusesTheCharacterNamingIt(t *testing.T) {
	err := loadProgramOf(t, "bad", "bad_st.cns", stateWithController("VarSet", "persistent = 1\n"))
	if err == nil {
		t.Fatal("LoadFighterProgram accepted a VarSet with no variable")
	}
	for _, want := range []string{"Ikemen GO refuses this character", "state 100", "controller 0 (VarSet)", "Variable or value parameter not specified"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
}

func TestLoadFighterProgram_VariableControllersIkemenPlays_LoadTheCharacter(t *testing.T) {
	for name, content := range map[string]string{
		"var(N)":                  stateWithController("VarSet", "var(3) = 1\n"),
		"two variables":           stateWithController("VarSet", "var(3) = 1\nvar(4) = 2\n"),
		"a value without a name":  stateWithController("VarSet", "value = 1\n"),
		"blank redirectid":        stateWithController("VarSet", "redirectid =\nvar(3) = 1\n"),
		"VarRandom with a range":  stateWithController("VarRandom", "v = 3\nrange = 1, 5\n"),
		"VarRangeSet blank first": stateWithController("VarRangeSet", "value = 1\nfirst =\n"),
		// The library splits this line at its first "=": Ikemen GO plays it
		// (Tokinomiya Kamui and Zenia Valov of the collection).
		"index with a comparison": stateWithController("VarSet", "var(42+(var(42)>=1))=(enemynear,stateno)\n"),
		// A command name with a Shift-JIS "]" inside its quotes (Ken, Gouki).
		"string with a bracket": stateWithController("VarSet", "var(1) = ifelse(Command = \"\x93]\x90g1\", 0, ifelse(Command = \"\x93]\x90g2\", 1, 2))\n"),
	} {
		if err := loadProgramOf(t, "ok", "ok_st.cns", content); err != nil {
			t.Errorf("%s: LoadFighterProgram refused: %v", name, err)
		}
	}
}

func TestLoadFighterProgram_VarControllerExpressionIkemenRejects_RefusesTheCharacter(t *testing.T) {
	for name, params := range map[string]string{
		"VarSet unknown trigger":     "var(3) = Rand(1,100)\n",
		"VarRandom v missing":        "range = 5\n",
		"VarRangeSet value missing":  "first = 0\n",
		"VarSet two expressions":     "var(3) = 1, 2\n",
		"VarRandom range of three":   "v = 1\nrange = 1, 2, 3\n",
		"VarRangeSet unknown in end": "value = 1\nlast = Foo(1)\n",
	} {
		typ := strings.Fields(name)[0]
		if err := loadProgramOf(t, "bad", "bad_st.cns", stateWithController(typ, params)); err == nil {
			t.Errorf("%s: LoadFighterProgram accepted it", name)
		}
	}
}

// An expression this engine cannot parse is no refusal (decision 040): the
// error comes when the controller runs.
func TestLoadFighterProgram_UnparsableVarSetValue_LoadsTheCharacter(t *testing.T) {
	if err := loadProgramOf(t, "ok", "ok_st.cns", stateWithController("VarSet", "var(3) = 1 +\n")); err != nil {
		t.Errorf("LoadFighterProgram refused: %v", err)
	}
}

func TestLoadFighterProgramUnrefused_VarSetNamingNoVariable_LoadsTheCharacter(t *testing.T) {
	dir := t.TempDir()
	defPath := writeCharacter(t, dir, "bad", dupOwnCNS, "cns = bad.cns\nst = bad_st.cns", map[string]string{"bad_st.cns": stateWithController("VarSet", "persistent = 1\n")})
	ch, err := character.Load(defPath)
	if err != nil {
		t.Fatalf("character.Load: %v", err)
	}
	if _, _, err := LoadFighterProgramUnrefused(ch, defPath); err != nil {
		t.Errorf("LoadFighterProgramUnrefused refused: %v", err)
	}
}
