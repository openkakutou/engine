package engine

import (
	"reflect"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// onePaletteSheet draws every sprite with the palette the last remap gives, (1, 1) before any.
type onePaletteSheet struct{}

func (onePaletteSheet) Sprite(int, int) (evaluator.Sprite, bool) {
	return evaluator.Sprite{Width: 30}, true
}

func (onePaletteSheet) DrawPal(remaps evaluator.PalRemaps, _, _ int) [2]int {
	if len(remaps) == 0 {
		return [2]int{1, 1}
	}
	return remaps[len(remaps)-1].Dest
}

func (s onePaletteSheet) FirstDrawPal(remaps evaluator.PalRemaps) [2]int {
	if len(remaps) == 0 {
		return [2]int{}
	}
	return s.DrawPal(remaps, 0, 0)
}

// A palette is read as the RemapPal before have left it, in the very tick they run (remapPal, v1.0.0, char.go:9377).
func TestTick_DrawPalReadsTheRemapsOfTheTick(t *testing.T) {
	prog := orderProgram(nil,
		varFrom("0", "!IsHelper && Time = 1", "DrawPal(Index)"),
		ctrlWith("RemapPal", "!IsHelper && Time = 1", map[string]string{"source": "1, 1", "dest": "1, 3"}),
		varFrom("1", "!IsHelper && Time = 1", "DrawPal(Index)"),
		ctrlWith("Explod", "!IsHelper && Time = 1", map[string]string{"anim": "101", "id": "7", "removetime": "-1"}),
		ctrlWith("Explod", "!IsHelper && Time = 1", map[string]string{"anim": "101", "id": "8", "removetime": "-1", "ownpal": "1"}),
		ctrlWith("Projectile", "!IsHelper && Time = 1", map[string]string{"projanim": "101", "projid": "7"}),
		ctrlWith("RemapPal", "!IsHelper && Time = 1", map[string]string{"source": "1, 1", "dest": "1, 4"}),
		varFrom("2", "!IsHelper && Time = 1", "ExplodVar(7, 0, DrawPal.Index)"),
		varFrom("3", "!IsHelper && Time = 1", "ExplodVar(8, 0, DrawPal.Index)"),
		varFrom("4", "!IsHelper && Time = 1", "ProjVar(7, 0, DrawPal.Index)"),
		ctrlWith("Helper", "!IsHelper && Time = 1", map[string]string{"id": "5", "stateno": "0"}),
		ctrlWith("Helper", "!IsHelper && Time = 1", map[string]string{"id": "6", "stateno": "0", "ownpal": "1"}),
		varFrom("0", "IsHelper && Time = 1", "DrawPal(Index)"),
		ctrlWith("RemapPal", "IsHelper(5) && Time = 1", map[string]string{"source": "1, 1", "dest": "1, 9"}),
		varFrom("1", "IsHelper && Time = 1", "DrawPal(Index)"),
		varFrom("2", "IsHelper && Time = 1", "Root, DrawPal(Index)"))
	prog.Sheet = onePaletteSheet{}
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 4)
	fighter := all[3].Fighters[match.SideP1]
	if got, want := [5]int(fighter.Context.Vars[:5]), [5]int{1, 3, 4, 3, 4}; got != want {
		t.Errorf("the player read %v, want %v", got, want)
	}
	if got, want := [3]int(fighter.Helpers[0].Context.Vars[:3]), [3]int{4, 9, 9}; got != want {
		t.Errorf("the helper that shares its palettes read %v, want %v", got, want)
	}
	if got, want := [3]int(fighter.Helpers[1].Context.Vars[:3]), [3]int{4, 4, 9}; got != want {
		t.Errorf("the helper with its own read %v, want %v", got, want)
	}
}

// The remaps the fighter of the turn has asked for count once whether its turn runs on its own runtime (its ops are
// in players) or on a copy of it (they are not). It passed before remapsAsLeft left the runner out of the runtimes it
// reads, RemapPal done twice giving the same list in the chains tried: it keeps the two readings equal.
func TestRemapsAsLeft_TheOpsOfTheFighterOfTheTurn_AreDoneOnce(t *testing.T) {
	ops := []evaluator.PalRemapOp{
		{Target: -1, Source: [2]int{1, 1}, Dest: [2]int{1, 2}},
		{Target: -1, Source: [2]int{1, 2}, Dest: [2]int{1, 3}},
		{Target: -1, Source: [2]int{1, 1}, Dest: [2]int{1, 4}},
	}
	var apart, inPlace [match.MaxPlayers]FighterRuntime
	runner := evaluator.Context{PalRemapOps: ops}
	inPlace[0].Context.PalRemapOps = ops
	got := remapsAsLeft(&inPlace, &inPlace[0].Context, 0, 0, len(ops))
	want := remapsAsLeft(&apart, &runner, 0, 0, len(ops))
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the runner's ops done on its own runtime: %v, on a copy: %v", got, want)
	}
	helper := Helper{Serial: 1}
	helper.Context.IsHelper, helper.Context.HelperSerial, helper.Context.PalRemapOps = true, 1, ops
	inPlace[0].Context.PalRemapOps, inPlace[0].Helpers = nil, []Helper{helper}
	got = remapsAsLeft(&inPlace, &inPlace[0].Helpers[0].Context, 0, 0, len(ops))
	if !reflect.DeepEqual(got, want) {
		t.Errorf("a helper's ops done on its own runtime: %v, on a copy: %v", got, want)
	}
}
