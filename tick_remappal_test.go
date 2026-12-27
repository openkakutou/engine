package engine

import (
	"slices"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

func pr(sg, si, dg, di int) evaluator.PalRemap {
	return evaluator.PalRemap{Source: [2]int{sg, si}, Dest: [2]int{dg, di}}
}

// remapPal.Run (bytecode.go:12060-12085) runs crun.remapPal on the palfx of the
// fighter (char.go:9606-9740): its requests are kept, in order, in palette
// numbers, and the event is still reported.
func TestTick_RemapPalIsKeptAsTheFightersRemapsInTheOrderAsked(t *testing.T) {
	prog := orderProgram(nil,
		ctrlWith("RemapPal", "Time = 0", map[string]string{"source": "1, 1", "dest": "1, 2"}),
		ctrlWith("RemapPal", "Time = 0", map[string]string{"source": "1, 2", "dest": "1, 3"}),
		ctrlWith("RemapPal", "Time = 0", map[string]string{"source": "1, 1", "dest": "-1"}),
		ctrlWith("RemapPal", "Time = 0", map[string]string{"source": "-1", "dest": "1, 3"}),
		ctrlWith("RemapPal", "Time = 0", map[string]string{"source": "1, -4", "dest": "1, 3"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 1)
	c := all[0].Fighters[match.SideP1].Context
	want := evaluator.PalRemaps{pr(1, 1, 1, 2), pr(1, 2, 1, 3), pr(1, 1, 1, 1), pr(-1, 0, 1, 3)}
	if !slices.Equal(c.PalRemaps, want) {
		t.Errorf("PalRemaps = %v, want %v (dest -1 is the source itself, the invalid one is dropped)", c.PalRemaps, want)
	}
	events := 0
	for _, e := range c.Events {
		if e.Type == "RemapPal" {
			events++
		}
	}
	if events != 5 {
		t.Errorf("RemapPal events = %d, want the 5 of the controllers kept for existing hosts", events)
	}
}

// Both -1 clears (char.go:9608-9611); the next tick keeps what a tick before had.
func TestTick_RemapPalWithSourceAndDestMinusOneClearsTheRemaps(t *testing.T) {
	prog := orderProgram(nil,
		ctrlWith("RemapPal", "Time = 0", map[string]string{"source": "1, 1", "dest": "1, 2"}),
		ctrlWith("RemapPal", "Time = 2", map[string]string{"source": "-1", "dest": "-1"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 3)
	for i, wantLen := range []int{1, 1, 0} {
		if got := all[i].Fighters[match.SideP1].Context.PalRemaps; len(got) != wantLen {
			t.Errorf("tick %d: PalRemaps = %v, want %d entries", i+1, got, wantLen)
		}
	}
}

// remapPal.Run reads redirectid (bytecode.go:12053): crun is the player it
// names, whose palfx changes, not the fighter that ran the controller.
func TestTick_RemapPalWithRedirectidRemapsTheOtherPlayer(t *testing.T) {
	prog := orderProgram(nil, ctrlWith("RemapPal", "Time = 0", map[string]string{"redirectid": "57", "source": "1, 1", "dest": "1, 2"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 1)
	if got := all[0].Fighters[match.SideP1].Context.PalRemaps; len(got) != 0 {
		t.Errorf("the player that ran it has %v, want none", got)
	}
	want := evaluator.PalRemaps{pr(1, 1, 1, 2)}
	if got := all[0].Fighters[match.SideP2].Context.PalRemaps; !slices.Equal(got, want) {
		t.Errorf("player 2 has %v, want %v", got, want)
	}
}

// An id no player has is not found (getRedirectedChar): nothing is remapped.
func TestTick_RemapPalWithAnUnknownRedirectidRemapsNobody(t *testing.T) {
	prog := orderProgram(nil, ctrlWith("RemapPal", "Time = 0", map[string]string{"redirectid": "9999", "source": "1, 1", "dest": "1, 2"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 1)
	for side := range all[0].Fighters {
		if got := all[0].Fighters[side].Context.PalRemaps; len(got) != 0 {
			t.Errorf("side %d has %v, want none", side, got)
		}
	}
}

// helperProgramWith is spawnerProgram with a RemapPal in the helper's state
// 1000, and the player's own remap before the Helper controller.
func helperRemapProgram(helper map[string]string, helperRemap map[string]string) FighterProgram {
	prog := spawnerProgram(helper)
	h := prog.States[1000]
	if helperRemap != nil {
		h.Controllers = append(h.Controllers, ctrlWith("RemapPal", "Time = 0", helperRemap))
	}
	prog.States[1000] = h
	z := prog.States[0]
	z.Controllers = append([]cns.Controller{ctrlWith("RemapPal", "Time = 0", map[string]string{"source": "1, 1", "dest": "1, 2"})}, z.Controllers...)
	prog.States[0] = z
	return prog
}

// A helper without ownpal has its parent's palfx (helperInit, char.go:7229):
// its RemapPal remaps the palfx it shares, the player's.
func TestTick_AHelperWithoutOwnPalRemapsItsMakersPalFX(t *testing.T) {
	prog := helperRemapProgram(nil, map[string]string{"source": "1, 3", "dest": "1, 2"})
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 2)
	want := evaluator.PalRemaps{pr(1, 1, 1, 2), pr(1, 3, 1, 2)}
	if got := all[1].Fighters[match.SideP1].Context.PalRemaps; !slices.Equal(got, want) {
		t.Errorf("the player's remaps = %v, want %v", got, want)
	}
	if h := all[1].Helpers[match.SideP1][0]; len(h.Context.PalRemaps) != 0 {
		t.Errorf("the helper holds %v itself, want none: it shares the player's", h.Context.PalRemaps)
	}
}

// A helper with ownpal starts from a copy of its parent's table and forces its
// remappal (helperInit, char.go:7222-7227): its own RemapPal then changes its
// own palfx only.
func TestTick_AHelperWithOwnPalStartsFromItsMakersRemapsAndKeepsItsOwn(t *testing.T) {
	prog := helperRemapProgram(map[string]string{"ownpal": "1", "remappal": "1, 3"}, map[string]string{"source": "1, 3", "dest": "1, 2"})
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 2)
	// The player's RemapPal runs before its Helper controller in state 0: the
	// helper starts from it.
	h := all[1].Helpers[match.SideP1][0]
	want := evaluator.PalRemaps{pr(1, 1, 1, 2), pr(-1, 0, 1, 3), pr(1, 3, 1, 2)}
	if !slices.Equal(h.Context.PalRemaps, want) {
		t.Errorf("the helper's remaps = %v, want %v", h.Context.PalRemaps, want)
	}
	if got, want := all[1].Fighters[match.SideP1].Context.PalRemaps, (evaluator.PalRemaps{pr(1, 1, 1, 2)}); !slices.Equal(got, want) {
		t.Errorf("the player's remaps = %v, want %v: the helper's own are not shared", got, want)
	}
}

// A helper with ownpal and no remappal (-1, 0) forces nothing: it has its
// maker's table (forceRemapPal returns for a negative dest, char.go:9697-9700).
func TestTick_AHelperWithOwnPalAndNoRemappalHasItsMakersRemaps(t *testing.T) {
	prog := helperRemapProgram(map[string]string{"ownpal": "1"}, nil)
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 2)
	h := all[1].Helpers[match.SideP1][0]
	if want := (evaluator.PalRemaps{pr(1, 1, 1, 2)}); !slices.Equal(h.Context.PalRemaps, want) {
		t.Errorf("the helper's remaps = %v, want %v", h.Context.PalRemaps, want)
	}
}

// An explod with ownpal is made with a copy of its maker's table, then its
// remappal forced (char.go:7433-7446): later remaps of the maker do not reach
// it, and one made before the maker remapped has none of them.
func TestTick_AnOwnPalExplodStartsFromItsMakersRemapsAndKeepsThem(t *testing.T) {
	prog := orderProgram(nil,
		ctrlWith("Explod", "Time = 0", map[string]string{"anim": "101", "removetime": "-1", "id": "1", "bindtime": "0", "ownpal": "1", "remappal": "1, 3"}),
		ctrlWith("RemapPal", "Time = 0", map[string]string{"source": "1, 1", "dest": "1, 2"}),
		ctrlWith("Explod", "Time = 1", map[string]string{"anim": "101", "removetime": "-1", "id": "2", "bindtime": "0", "ownpal": "1", "remappal": "1, 3"}),
		ctrlWith("Explod", "Time = 1", map[string]string{"anim": "101", "removetime": "-1", "id": "3", "bindtime": "0"}),
		ctrlWith("RemapPal", "Time = 1", map[string]string{"source": "1, 2", "dest": "1, 3"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 3)
	byID := map[int]Explod{}
	for _, e := range all[2].Explods[match.SideP1] {
		byID[e.ID] = e
	}
	if want := (evaluator.PalRemaps{pr(-1, 0, 1, 3)}); !slices.Equal(byID[1].PalRemaps, want) {
		t.Errorf("explod 1 (made before the remap of its maker) has %v, want %v", byID[1].PalRemaps, want)
	}
	if want := (evaluator.PalRemaps{pr(1, 1, 1, 2), pr(-1, 0, 1, 3)}); !slices.Equal(byID[2].PalRemaps, want) {
		t.Errorf("explod 2 has %v, want %v: its maker's remap in force, then its remappal", byID[2].PalRemaps, want)
	}
	if byID[3].OwnPal || len(byID[3].PalRemaps) != 0 {
		t.Errorf("explod 3 (no ownpal) has OwnPal %v and %v: it follows its maker's palfx (PalFXOwner %d)", byID[3].OwnPal, byID[3].PalRemaps, byID[3].PalFXOwner)
	}
	if want := (evaluator.PalRemaps{pr(1, 1, 1, 2), pr(1, 2, 1, 3)}); !slices.Equal(all[2].Fighters[match.SideP1].Context.PalRemaps, want) {
		t.Errorf("the maker has %v, want %v", all[2].Fighters[match.SideP1].Context.PalRemaps, want)
	}
}

// A common fightfx explod has no remap, whatever its maker has
// (char.go:7441-7442).
func TestTick_ACommonExplodHasNoRemapsWhateverItsMakerHas(t *testing.T) {
	prog := orderProgram(nil,
		ctrlWith("RemapPal", "Time = 0", map[string]string{"source": "1, 1", "dest": "1, 2"}),
		ctrlWith("Explod", "Time = 1", map[string]string{"anim": "F101", "removetime": "-1", "id": "1", "bindtime": "0"}))
	state, progs, rts := projMatch(t, prog, 900)
	rts[0].Context.CommonAnims = map[int]bool{101: true}
	_, all := runProj(t, state, progs, rts, 2)
	es := all[1].Explods[match.SideP1]
	if len(es) != 1 || !es[0].Common || len(es[0].PalRemaps) != 0 {
		t.Errorf("explods = %+v, want one common explod without remaps", es)
	}
}

// What the next tick is given stays as it was: Tick works on copies, so a
// snapshot kept before a tick (rollback) holds the remaps it had.
func TestTick_AStateThatRemapsEveryTickKeepsTheListBoundedAndTheSnapshotIntact(t *testing.T) {
	prog := orderProgram(nil,
		ctrlWith("RemapPal", "1", map[string]string{"source": "1, 1", "dest": "1, 2"}),
		ctrlWith("RemapPal", "1", map[string]string{"source": "1, 2", "dest": "1, 3"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 200)
	want := evaluator.PalRemaps{pr(1, 1, 1, 2), pr(1, 2, 1, 3)}
	for i, res := range all {
		if got := res.Fighters[match.SideP1].Context.PalRemaps; !slices.Equal(got, want) {
			t.Fatalf("tick %d: PalRemaps = %v, want %v", i+1, got, want)
		}
	}
	before := all[100].Fighters
	snapshot := slices.Clone(before[match.SideP1].Context.PalRemaps)
	prog.States[0] = orderProgram(nil, ctrlWith("RemapPal", "1", map[string]string{"source": "-1", "dest": "1, 3"})).States[0]
	_, err := Tick(all[100].State, progs, before, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 102, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	if got := before[match.SideP1].Context.PalRemaps; !slices.Equal(got, snapshot) {
		t.Errorf("the fighters handed to Tick now hold %v, want %v", got, snapshot)
	}
}

// A character that never remaps keeps no list and Tick builds none.
func TestTick_ACharacterThatNeverRemapsHasNoRemaps(t *testing.T) {
	state, progs, rts := projMatch(t, orderProgram(nil), 900)
	_, all := runProj(t, state, progs, rts, 3)
	for side := range all[2].Fighters {
		if got := all[2].Fighters[side].Context.PalRemaps; got != nil {
			t.Errorf("side %d has %#v, want nil", side, got)
		}
	}
}

// A new round keeps the fighter's palfx remaps (char.go:4056-4062: "Keep the
// same PalFX after round 1 so that remaps can persist"), its colour effect is
// cleared.
func TestTeamRunner_NextRoundKeepsTheRemapsOfAFighterThatStays(t *testing.T) {
	r := simulRunner(t, 600)
	r.stepUntil(t, 100, func() bool { return r.Clock.State() == 2 })
	want := evaluator.PalRemaps{pr(1, 1, 1, 2)}
	r.Match.Runtimes[0].Context.PalRemaps = want
	r.Match.Runtimes[0].Context.PalFX = evaluator.PalFX{Time: 9, Color: 0.5}
	r.Match.State.Fighters[1].Health, r.Match.State.Fighters[1].KnockedOut = 0, true
	r.Match.Runtimes[1].Context.Health, r.Match.Runtimes[1].Context.KnockedOut = 0, true
	r.Match.State.Fighters[3].Health, r.Match.State.Fighters[3].KnockedOut = 0, true
	r.Match.Runtimes[3].Context.Health, r.Match.Runtimes[3].Context.KnockedOut = 0, true
	r.stepUntil(t, 300, func() bool { return r.Over })
	if err := r.NextRound(); err != nil {
		t.Fatal(err)
	}
	if got := r.Match.Runtimes[0].Context.PalRemaps; !slices.Equal(got, want) {
		t.Errorf("slot 0 remaps after a new round = %v, want %v", got, want)
	}
	if got := r.Match.Runtimes[0].Context.PalFX; got.Time != 0 {
		t.Errorf("slot 0 PalFX after a new round = %+v, want it cleared", got)
	}
	if got := r.Match.Runtimes[2].Context.PalRemaps; got != nil {
		t.Errorf("slot 2 remaps = %v, want none", got)
	}
}
