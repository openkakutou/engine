package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// The explod made by explodProgram(params), as it is after its first tick.
func firstExplod(t *testing.T, prog FighterProgram) Explod {
	t.Helper()
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 1)
	es := all[0].Explods[match.SideP1]
	if len(es) != 1 {
		t.Fatalf("explods = %d, want 1", len(es))
	}
	return es[0]
}

// Explod.initFromChar (char.go:1887-1925) and newPalFXDef (image.go:50-57):
// no own palette, the identity PalFX, no RemapPal ({-1, 0}), layer 0, over the
// fighter.
func TestTick_AnExplodWithNoColourParametersHasIkemenGOsDefaults(t *testing.T) {
	e := firstExplod(t, explodProgram(nil))
	if e.OwnPal || e.Under || e.LayerNo != 0 || e.RemapPal != [2]int{-1, 0} {
		t.Errorf("OwnPal %v, Under %v, LayerNo %d, RemapPal %v; want false, false, 0, [-1 0]", e.OwnPal, e.Under, e.LayerNo, e.RemapPal)
	}
	want := evaluator.PalFX{Color: 1, Mul: [3]int{256, 256, 256}}
	if e.PalFX != want || e.PalFX.Active() {
		t.Errorf("PalFX = %+v, want %+v, not active (time 0)", e.PalFX, want)
	}
	if e.PalFXOwner != 0 {
		t.Errorf("PalFXOwner = %d, want 0 (the player)", e.PalFXOwner)
	}
}

// palFX.runSub (bytecode.go:6528-6597): color over 256, hue over 512, a
// negative cycle time flips the side of the sin values, invertblend clamped to
// -1..2; ownpal and remappal read as written (bytecode.go:6813-6820).
func TestTick_AnExplodKeepsItsOwnPalAndPalFXParameters(t *testing.T) {
	e := firstExplod(t, explodProgram(map[string]string{
		"ownpal": "1", "remappal": "1, 2", "palfx.time": "20", "palfx.color": "10", "palfx.hue": "256",
		"palfx.add": "1, 2, 3", "palfx.mul": "128, 129, 130", "palfx.sinadd": "4, 5, 6, -30",
		"palfx.sinmul": "7, 8, 9, 12", "palfx.sincolor": "100, 40", "palfx.sinhue": "-50, 60",
		"palfx.invertall": "1", "palfx.invertblend": "5",
	}))
	want := evaluator.PalFX{
		Time: 20, Color: 0.0390625, Hue: 0.5, Add: [3]int{1, 2, 3}, Mul: [3]int{128, 129, 130},
		SinAdd: [3]int{-4, -5, -6}, SinMul: [3]int{7, 8, 9}, SinColor: 100, SinHue: -50,
		CycleTime: [4]int{30, 12, 40, 60}, InvertAll: true, InvertBlend: 2,
	}
	if !e.OwnPal || e.RemapPal != [2]int{1, 2} || e.PalFX != want {
		t.Errorf("OwnPal %v, RemapPal %v, PalFX %+v; want true, [1 2], %+v", e.OwnPal, e.RemapPal, e.PalFX, want)
	}
	if !e.PalFX.Active() {
		t.Error("PalFX not active with time 20 at its first tick")
	}
}

// An animation with a prefix other than s takes its own palette whatever
// ownpal says: explod_anim sets it, after ownpal has been read (bytecode.go
// 6806-6812; compiler_functions.go:1018, 1040).
func TestTick_AnFExplodHasItsOwnPalEvenWithOwnPal0ButAnSOneDoesNot(t *testing.T) {
	if e := firstExplod(t, explodProgram(map[string]string{"anim": "F60", "ownpal": "0"})); !e.OwnPal {
		t.Error("an F explod with ownpal = 0: OwnPal false, want true")
	}
	if e := firstExplod(t, explodProgram(map[string]string{"anim": "S100", "ownpal": "0"})); e.OwnPal {
		t.Error("an S explod with ownpal = 0: OwnPal true, want false")
	}
}

// bytecode.go:6900-6923: layerno is -1, 0 or 1; ontop is layer 1 with
// sprpriority 0 (and not ontop is layer 0); under as written.
func TestTick_AnExplodsLayerAndUnderAreReadAsIkemenGODoes(t *testing.T) {
	cases := []struct {
		name   string
		params map[string]string
		layer  int
		prio   int
		under  bool
	}{
		{"layerno 5 is 1", map[string]string{"layerno": "5"}, 1, 0, false},
		{"layerno -3 is -1", map[string]string{"layerno": "-3", "sprpriority": "4"}, -1, 4, false},
		{"ontop is layer 1 and priority 0", map[string]string{"ontop": "1", "sprpriority": "4"}, 1, 0, false},
		{"ontop 0 is layer 0", map[string]string{"ontop": "0", "sprpriority": "4"}, 0, 4, false},
		{"layerno after ontop wins", map[string]string{"ontop": "1", "layerno": "-1"}, -1, 0, false},
		{"under", map[string]string{"under": "1"}, 0, 0, true},
	}
	for _, c := range cases {
		e := firstExplod(t, explodProgram(c.params))
		if e.LayerNo != c.layer || e.SprPriority != c.prio || e.Under != c.under {
			t.Errorf("%s: LayerNo %d, SprPriority %d, Under %v; want %d, %d, %v", c.name, e.LayerNo, e.SprPriority, e.Under, c.layer, c.prio, c.under)
		}
	}
}

// Explod.initFromChar copies the fighter's layerNo (char.go:1892), which a
// SprPriority controller sets (bytecode.go:10303-10323), the controller before
// the Explod in the tick included.
func TestTick_AnExplodWithoutLayernoTakesTheFightersLayer(t *testing.T) {
	prog := orderProgram(nil,
		ctrlWith("SprPriority", "Time = 0", map[string]string{"value": "2", "layerno": "1"}),
		lastingExplod("Time = 0", "1"))
	e := firstExplod(t, prog)
	if e.LayerNo != 1 {
		t.Errorf("LayerNo = %d, want 1 from the SprPriority that ran before", e.LayerNo)
	}
}

// modifyExplod.Run (bytecode.go:7412-7447): sprpriority, ontop, under (only
// when true) and layerno, in that order.
func TestTick_ModifyExplodChangesLayerOntopAndUnder(t *testing.T) {
	prog := orderProgram(nil,
		lastingExplod("Time = 0", "1"),
		ctrlWith("ModifyExplod", "Time = 1", map[string]string{"id": "1", "ontop": "1", "under": "1"}),
		ctrlWith("ModifyExplod", "Time = 2", map[string]string{"id": "1", "ontop": "0", "under": "0"}),
		ctrlWith("ModifyExplod", "Time = 3", map[string]string{"id": "1", "layerno": "-4"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 4)
	got := func(tick int) Explod { return all[tick-1].Explods[match.SideP1][0] }
	if e := got(2); !e.OnTop || e.LayerNo != 1 || e.SprPriority != 0 || !e.Under {
		t.Errorf("tick 2: OnTop %v, LayerNo %d, SprPriority %d, Under %v; want true, 1, 0, true", e.OnTop, e.LayerNo, e.SprPriority, e.Under)
	}
	if e := got(3); e.OnTop || e.LayerNo != 0 || !e.Under {
		t.Errorf("tick 3: OnTop %v, LayerNo %d, Under %v; want false, 0, true (under 0 changes nothing)", e.OnTop, e.LayerNo, e.Under)
	}
	if e := got(4); e.LayerNo != -1 {
		t.Errorf("tick 4: LayerNo = %d, want -1", e.LayerNo)
	}
}

// palFX.Run (bytecode.go:6599-6630): the PalFX controller of a player sets its
// PalFX, afresh each time; image.go:353-356 and 287-290 step it at the end of
// every tick: it shows for time ticks.
func TestTick_APlayersPalFXIsKeptAndAgesEachTick(t *testing.T) {
	prog := orderProgram(nil,
		ctrlWith("PalFX", "Time = 0", map[string]string{"time": "2", "color": "10", "add": "10, 20, 30"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 3)
	want := evaluator.PalFX{Time: 2, Color: 0.0390625, Add: [3]int{10, 20, 30}, Mul: [3]int{256, 256, 256}}
	for i, active := range []bool{true, true, false} {
		pf := all[i].Fighters[match.SideP1].Context.PalFX
		if pf.Age != i || pf.Active() != active {
			t.Errorf("tick %d: Age %d, Active %v; want %d, %v", i+1, pf.Age, pf.Active(), i, active)
		}
		pf.Age = 0
		if pf != want {
			t.Errorf("tick %d: PalFX = %+v, want %+v", i+1, pf, want)
		}
	}
}

// bytecode.go:6615-6619: a MUGEN 1.1 character's PalFX starts with invertblend
// -2 when it does not write one.
func TestTick_AMugen11CharactersPalFXDefaultsToInvertblendMinus2(t *testing.T) {
	prog := orderProgram(nil, ctrlWith("PalFX", "Time = 0", map[string]string{"time": "5"}))
	state, progs, rts := projMatch(t, prog, 900)
	rts[0].Context.MugenVersion = [2]int{1, 1}
	_, all := runProj(t, state, progs, rts, 1)
	if got := all[0].Fighters[match.SideP1].Context.PalFX.InvertBlend; got != -2 {
		t.Errorf("InvertBlend = %d, want -2", got)
	}
}

// helperProgram is spawnerProgram with a helper written with params, whose
// state 1000 runs a PalFX and makes an Explod each tick it is at time 0.
func helperProgram(params map[string]string) FighterProgram {
	prog := spawnerProgram(params)
	h := prog.States[1000]
	h.Controllers = append(h.Controllers,
		ctrlWith("PalFX", "1", map[string]string{"time": "5", "color": "10"}),
		lastingExplod("Time = 0", "8"))
	prog.States[1000] = h
	return prog
}

// helper.Run reads ownpal (bytecode.go:6189-6190, false by default,
// char.go:7189) and remappal ({-1, 0} by default, bytecode.go:6172); a helper
// with ownpal gets a PalFX of its own, the others share the one of the
// character that made them (helperInit, char.go:7221-7230), so a PalFX
// controller of theirs does nothing (palFX.Run, bytecode.go:6605-6607).
func TestTick_AHelperWithOwnPalHasItsOwnPalFXAndOneWithoutDoesNot(t *testing.T) {
	state, progs, rts := projMatch(t, helperProgram(map[string]string{"ownpal": "1", "remappal": "3, 4"}), 900)
	_, all := runProj(t, state, progs, rts, 1)
	h := all[0].Helpers[match.SideP1][0]
	if !h.OwnPal || h.RemapPal != [2]int{3, 4} || h.PalFXOwner != h.Serial {
		t.Errorf("OwnPal %v, RemapPal %v, PalFXOwner %d; want true, [3 4], its own serial %d", h.OwnPal, h.RemapPal, h.PalFXOwner, h.Serial)
	}
	if pf := h.Context.PalFX; pf.Time != 5 || pf.Color != 0.0390625 || !pf.Active() {
		t.Errorf("the helper's PalFX = %+v, want time 5, color 10/256, active", pf)
	}
	if pf := all[0].Fighters[match.SideP1].Context.PalFX; pf.Active() {
		t.Errorf("the player's PalFX = %+v, want none: the helper's own is not the player's", pf)
	}

	state, progs, rts = projMatch(t, helperProgram(nil), 900)
	_, all = runProj(t, state, progs, rts, 1)
	h = all[0].Helpers[match.SideP1][0]
	if h.OwnPal || h.RemapPal != [2]int{-1, 0} || h.PalFXOwner != 0 {
		t.Errorf("OwnPal %v, RemapPal %v, PalFXOwner %d; want false, [-1 0], 0 (the player's)", h.OwnPal, h.RemapPal, h.PalFXOwner)
	}
	if pf := h.Context.PalFX; pf.Active() {
		t.Errorf("a helper without ownpal ran a PalFX: %+v, want it ignored", pf)
	}
}

// An explod without ownpal follows the PalFX of the character that made it
// (initFromChar, char.go:1893), which is that character's own or the one it
// shares: Ash's gauge "0" follows the helper's PalFX.
func TestTick_AnExplodWithoutOwnPalFollowsThePalFXOfItsMakersHolder(t *testing.T) {
	state, progs, rts := projMatch(t, helperProgram(map[string]string{"ownpal": "1"}), 900)
	_, all := runProj(t, state, progs, rts, 1)
	h := all[0].Helpers[match.SideP1][0]
	es := all[0].Explods[match.SideP1]
	if len(es) != 1 || es[0].Owner != h.Serial || es[0].PalFXOwner != h.Serial {
		t.Errorf("explods = %+v, want one of the ownpal helper, following its PalFX (serial %d)", es, h.Serial)
	}

	state, progs, rts = projMatch(t, helperProgram(nil), 900)
	_, all = runProj(t, state, progs, rts, 1)
	es = all[0].Explods[match.SideP1]
	if len(es) != 1 || es[0].Owner == 0 || es[0].PalFXOwner != 0 {
		t.Errorf("explods = %+v, want one of the helper, following the player's PalFX (0)", es)
	}
}

// Projectile defaults (char.go:2727-2745): sprpriority 3, layer of the
// thrower; projsprpriority and projlayerno (bytecode.go:8875-8884) as written,
// the layer clamped to -1..1.
func TestTick_AProjectileHasItsSprPriorityAndLayer(t *testing.T) {
	state, progs, rts := projMatch(t, casterProgram(nil), 900)
	_, all := runProj(t, state, progs, rts, 1)
	p := all[0].Projectiles[match.SideP1][0]
	if p.SprPriority != 3 || p.LayerNo != 0 {
		t.Errorf("SprPriority %d, LayerNo %d; want 3, 0", p.SprPriority, p.LayerNo)
	}
	state, progs, rts = projMatch(t, casterProgram(map[string]string{"projsprpriority": "-7", "projlayerno": "-2"}), 900)
	_, all = runProj(t, state, progs, rts, 1)
	p = all[0].Projectiles[match.SideP1][0]
	if p.SprPriority != -7 || p.LayerNo != -1 {
		t.Errorf("SprPriority %d, LayerNo %d; want -7, -1", p.SprPriority, p.LayerNo)
	}
}

// A projectile takes the thrower's layer when it writes none
// (char.go:2739).
func TestTick_AProjectileWithoutProjlayernoTakesTheThrowersLayer(t *testing.T) {
	prog := casterProgram(nil)
	zero := prog.States[0]
	zero.Controllers = append([]cns.Controller{
		ctrlWith("SprPriority", "Time = 0", map[string]string{"value": "1", "layerno": "1"}),
	}, zero.Controllers...)
	prog.States[0] = zero
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 1)
	if p := all[0].Projectiles[match.SideP1][0]; p.LayerNo != 1 {
		t.Errorf("LayerNo = %d, want 1", p.LayerNo)
	}
}

// A ModifyExplod's remappal and palfx.* parameters reach an explod that has its
// own palette (bytecode.go:7207-7213, 7710-7735): the remap, as remapPal(palfx,
// {1,1}, rp) makes it, and each parameter written onto the explod's PalFX. One
// without its own palette is left alone. Collection: 2 of the 3 characters that
// ModifyExplod from a .zss write them.
func TestTick_ModifyExplodRemapsAndColoursTheExplodWithItsOwnPalette(t *testing.T) {
	modify := ctrlWith("ModifyExplod", "Time = 1", map[string]string{"id": "3", "remappal": "2, 1", "palfx.time": "20", "palfx.add": "1, 2, 3", "palfx.sinadd": "4, 5, 6, -30"})
	for _, own := range []string{"1", "0"} {
		prog := explodProgram(map[string]string{"anim": "101", "removetime": "-1", "id": "3", "bindtime": "0", "ownpal": own}, modify)
		state, progs, rts := projMatch(t, prog, 900)
		_, all := runProj(t, state, progs, rts, 3)
		e := all[2].Explods[match.SideP1][0]
		wantRemap := evaluator.PalRemaps{{Source: [2]int{1, 1}, Dest: [2]int{2, 1}}}
		if own == "1" {
			if len(e.PalRemaps) != 1 || e.PalRemaps[0] != wantRemap[0] {
				t.Errorf("own palette: remaps %v, want %v", e.PalRemaps, wantRemap)
			}
			if e.PalFX.Time != 20 || e.PalFX.Add != [3]int{1, 2, 3} || e.PalFX.SinAdd != [3]int{-4, -5, -6} || e.PalFX.CycleTime[0] != 30 {
				t.Errorf("own palette: PalFX time %d add %v sinadd %v cycle %d, want 20, [1 2 3], [-4 -5 -6] (turned over by the negative cycle), 30", e.PalFX.Time, e.PalFX.Add, e.PalFX.SinAdd, e.PalFX.CycleTime[0])
			}
		} else if len(e.PalRemaps) != 0 || e.PalFX.Time != 0 {
			t.Errorf("no own palette: remaps %v PalFX time %d, want them untouched", e.PalRemaps, e.PalFX.Time)
		}
	}
}

// A ModifyExplod's palfx parameters are evaluated once for each explod it reaches
// that has a palette of its own, and not at all when there is none (bytecode.go:
// 7710-7717): an assignment in one counts its explods.
func TestTick_ModifyExplodEvaluatesItsPalFXOnceForEachExplodWithItsOwnPalette(t *testing.T) {
	for _, tc := range []struct {
		name string
		own  []string
		want int
	}{{"two with a palette", []string{"1", "1", "0"}, 2}, {"none with one", []string{"0", "0"}, 0}} {
		var controllers []cns.Controller
		for _, own := range tc.own {
			controllers = append(controllers, ctrlWith("Explod", "Time = 0", map[string]string{"anim": "101", "removetime": "-1", "id": "3", "bindtime": "0", "ownpal": own}))
		}
		controllers = append(controllers, ctrlWith("ModifyExplod", "Time = 1", map[string]string{"id": "3", "palfx.time": "(var(5) := var(5) + 1) + 10"}))
		prog := orderProgram(nil, controllers...)
		state, progs, rts := projMatch(t, prog, 900)
		_, all := runProj(t, state, progs, rts, 3)
		if got := all[2].Fighters[match.SideP1].Context.Vars[5]; got != tc.want {
			t.Errorf("%s: var(5) = %d, want %d evaluations", tc.name, got, tc.want)
		}
	}
}
