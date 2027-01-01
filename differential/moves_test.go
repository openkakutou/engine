package differential

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/openkakutou/character"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/character/zss"
	"github.com/openkakutou/engine/v2"
)

func changeState(value string, triggers ...string) cns.Controller {
	return cns.Controller{Type: "ChangeState", Parameters: map[string]string{"value": value}, TriggerAll: triggers}
}

func attackState(controllers ...cns.Controller) cns.StateDef {
	return cns.StateDef{MoveType: "a", Controllers: controllers}
}

// Who enters each attack, told from the files alone.
func TestMovesOf_TellsWhoEntersEachAttack(t *testing.T) {
	states := map[int]cns.StateDef{
		-1: {Controllers: []cns.Controller{
			changeState("200", `command = "a"`, "statetype = S"),
			changeState("ifelse(var(1), 300, 310)", `command = "b"`),
			changeState("400", "AILevel > 0"),
			changeState("450", "!AILevel", `command = "c"`),
			changeState("9999", `command = "z"`),
		}},
		200: attackState(
			changeState("210", `command = "a"`),
			cns.Controller{Type: "Helper", Parameters: map[string]string{"stateno": "1000"}},
			cns.Controller{Type: "HitDef", Parameters: map[string]string{"p1stateno": "800", "p2stateno": "820"}},
		),
		210: attackState(), 300: attackState(), 310: attackState(), 400: attackState(changeState("410")), 410: attackState(), 450: attackState(),
		800: attackState(cns.Controller{Type: "TargetState", Parameters: map[string]string{"value": "830"}}),
		820: attackState(), 830: attackState(), 1000: attackState(changeState("1001")), 1001: attackState(), 1100: attackState(),
		220: {MoveType: "I"}, 5100: attackState(),
	}
	moves := movesOf(&character.Character{}, engine.FighterProgram{States: states})
	wantAttacks := []int{200, 210, 300, 310, 400, 410, 450, 800, 820, 830, 1000, 1001, 1100}
	if !slices.Equal(moves.Attacks, wantAttacks) {
		t.Errorf("attacks = %v, want %v", moves.Attacks, wantAttacks)
	}
	want := map[int]Access{
		200: AccessPlayer, 210: AccessPlayer, 300: AccessPlayer, 310: AccessPlayer, 450: AccessPlayer, 800: AccessPlayer,
		400: AccessComputer, 410: AccessComputer, 820: AccessVictim, 830: AccessVictim, 1000: AccessHelper, 1001: AccessHelper, 1100: AccessNone,
	}
	for state, access := range want {
		if moves.Access[state] != access {
			t.Errorf("state %d: %s, want %s", state, accessNames[moves.Access[state]], accessNames[access])
		}
	}
	follows := moves.leads[210]
	if len(follows) != 1 || !slices.Equal(follows[0].during, []stateRange{{200, 200}}) || !slices.Equal(follows[0].commands, []string{"a"}) {
		t.Errorf("ways into 210 = %+v, want the command a during 200", follows)
	}
}

func TestMovesOf_ReadsTheStatesOfAScript(t *testing.T) {
	script := zss.Script{Blocks: []zss.Block{
		{Kind: zss.BlockKindStatedef, Number: -1, Body: `if command = "x" { ChangeState{value: 200} }`},
		{Kind: zss.BlockKindStatedef, Number: 200, HeaderParams: map[string]string{"movetype": "A"}, Body: `Helper{id: 3; stateno: 1000}`},
		{Kind: zss.BlockKindStatedef, Number: 1000, HeaderParams: map[string]string{"movetype": "A"}},
	}}
	moves := movesOf(&character.Character{Scripts: []character.ScriptFile{{Script: script}}}, engine.FighterProgram{})
	if !slices.Equal(moves.Attacks, []int{200, 1000}) {
		t.Fatalf("attacks = %v, want 200 and 1000", moves.Attacks)
	}
	if moves.Access[200] != AccessPlayer || moves.Access[1000] != AccessHelper || !moves.commands["x"] {
		t.Errorf("access = %v, commands = %v", moves.Access, moves.commands)
	}
}

// The controllers of a later file's part of a negative state count as much as the first's: a character flagged ikemenversion
// that writes a -1 in its .cmd and another in a state file (compiler.go:8034-8049).
func TestMovesOf_ReadsTheLaterPartsOfANegativeState(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"c.def": "[Info]\nname = \"c\"\nikemenversion = 1.0\n\n[Files]\nsprite = kfm.sff\nanim = kfm.air\ncns = a.cns\nst = a.cns\nst1 = b.cns\n",
		"a.cns": "[Statedef -1]\n\n[State -1, a]\ntype = ChangeState\ntrigger1 = command = \"a\"\nvalue = 200\n\n[Statedef 200]\nmovetype = A\n[Statedef 300]\nmovetype = A\n",
		"b.cns": "[Statedef -1]\n\n[State -1, b]\ntype = ChangeState\ntrigger1 = command = \"b\"\nvalue = 300\n",
	}
	for _, name := range []string{"kfm.sff", "kfm.air"} {
		data, err := os.ReadFile(filepath.Join(referenceDir, "chars", "kfm", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ch, err := character.Load(filepath.Join(dir, "c.def"))
	if err != nil {
		t.Fatal(err)
	}
	prog, _, err := engine.LoadFighterProgram(ch, filepath.Join(dir, "c.def"))
	if err != nil {
		t.Fatal(err)
	}
	moves := movesOf(ch, prog)
	if moves.Access[300] != AccessPlayer || moves.Access[200] != AccessPlayer {
		t.Errorf("access of 200 and 300 = %v and %v, want the player's for both", moves.Access[200], moves.Access[300])
	}
}
