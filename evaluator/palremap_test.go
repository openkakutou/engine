package evaluator

import (
	"math/rand"
	"slices"
	"testing"
)

// remapSheet is a made-up palette list: what a host knows of the sheet and the
// engine does not. palTable is Ikemen GO's PalTable ((group, item) to the
// index of the palette), depth the number of colours of each palette, dups the
// palettes that hold the same data as a palette (SFF v2, duplicatePals),
// sprite0 and sprite9000 the palette sprites 0,0 and 9000,0 use, and base the
// palette map before any remap (the PaletteList's own).
type remapSheet struct {
	palTable   map[[2]int]int
	depth      []int
	dups       map[int][]int
	v1         bool
	sprite0    int
	sprite9000 int
	base       []int
}

// testSheet: four palettes, three of 256 colours (1,1 1,2 1,3) and one of 16
// (2,1). Item 1,4 and 3,1 are in no palette.
func testSheet() remapSheet {
	return remapSheet{
		palTable: map[[2]int]int{{1, 1}: 0, {1, 2}: 1, {1, 3}: 2, {2, 1}: 3},
		depth:    []int{256, 256, 256, 16},
		dups:     map[int][]int{},
		base:     []int{0, 1, 2, 3},
	}
}

// resolve plays the list in the order it is given, on the palette map a
// fighter has before it remaps (none: nil), and returns the map the fighter is
// drawn with: nil is the PaletteList's own (base). It is Ikemen GO's
// Char.remapPal and forceRemapPal (char.go:9606-9733) on the sheet, in the
// words of that code.
func (s remapSheet) resolve(list PalRemaps) []int {
	var table []int
	for _, r := range list {
		table = s.remapPal(table, r.Source, r.Dest)
	}
	return table
}

func (s remapSheet) remapPal(table []int, src, dst [2]int) []int {
	// char.go:9608-9611: clear all remaps.
	if src[0] == -1 && dst[0] == -1 {
		return nil
	}
	// char.go:9614-9616
	if dst[0] == -1 {
		dst = src
	}
	// char.go:9619-9622
	if src[0] == -1 {
		return s.forceRemapPal(table, dst)
	}
	// char.go:9625-9628
	if src[0] < 0 || src[1] < 0 || dst[0] < 0 || dst[1] < 0 {
		return table
	}
	// char.go:9632-9644: both palettes must exist.
	si, ok := s.palTable[src]
	if !ok {
		return table
	}
	di, ok := s.palTable[dst]
	if !ok {
		return table
	}
	// char.go:9660-9664: the colour counts must match.
	if s.depth[si] != s.depth[di] {
		return table
	}
	// char.go:9666-9668
	if table == nil {
		table = slices.Clone(s.base)
	}
	// char.go:9671-9692
	table[si] = di
	for _, duplicate := range s.dups[si] {
		table[duplicate] = di
	}
	if src == [2]int{1, 1} && s.v1 {
		table[s.sprite0] = di
		table[s.sprite9000] = di
	}
	return table
}

func (s remapSheet) forceRemapPal(table []int, dst [2]int) []int {
	// char.go:9697-9700
	if dst[0] < 0 || dst[1] < 0 {
		return table
	}
	// char.go:9704-9708
	di, ok := s.palTable[dst]
	if !ok {
		return table
	}
	// char.go:9715-9730: a table of its own, the identity, then every palette
	// of the colour count of the destination goes to it.
	forced := make([]int, len(s.base))
	for i := range forced {
		forced[i] = i
		if s.depth[i] == s.depth[di] {
			forced[i] = di
		}
	}
	return forced
}

// A source and a dest named: the later remap of the same source wins, one
// lookup, not a chain: 1,1 to 1,2 then 1,2 to 1,3 draws a sprite of 1,1 with
// 1,2 (char.go:9671-9674 sets paletteMap[source] only; image.go:577-579).
func TestPalRemaps_AChainIsOneLookupAndNotTransitive(t *testing.T) {
	var list PalRemaps
	list = list.AfterRemapPal([2]int{1, 1}, [2]int{1, 2})
	list = list.AfterRemapPal([2]int{1, 2}, [2]int{1, 3})
	got := testSheet().resolve(list)
	want := []int{1, 2, 2, 3}
	if !slices.Equal(got, want) {
		t.Errorf("palette map = %v, want %v (0 draws 1, 1 draws 2: not 0 drawing 2)", got, want)
	}
}

// bytecode.go dest -1 with a source: dest = source, the source is reset to
// itself (char.go:9614-9616).
func TestPalRemaps_DestMinusOneResetsTheSourceToItself(t *testing.T) {
	var list PalRemaps
	list = list.AfterRemapPal([2]int{1, 1}, [2]int{1, 3})
	list = list.AfterRemapPal([2]int{1, 2}, [2]int{1, 3})
	list = list.AfterRemapPal([2]int{1, 1}, [2]int{-1, 0})
	got := testSheet().resolve(list)
	want := []int{0, 2, 2, 3}
	if !slices.Equal(got, want) {
		t.Errorf("palette map = %v, want %v (1,1 back to itself, 1,2 still to 1,3)", got, want)
	}
}

// Source -1 with a dest: every palette of the colour count of the dest goes to
// it, the others stay, and what was remapped before is forgotten
// (forceRemapPal, char.go:9715-9730).
func TestPalRemaps_SourceMinusOneRemapsEveryPaletteOfTheSameColourCount(t *testing.T) {
	var list PalRemaps
	list = list.AfterRemapPal([2]int{1, 1}, [2]int{1, 2})
	list = list.AfterRemapPal([2]int{-1, 0}, [2]int{1, 3})
	got := testSheet().resolve(list)
	want := []int{2, 2, 2, 3}
	if !slices.Equal(got, want) {
		t.Errorf("palette map = %v, want %v (the 256 colour palettes to 1,3, the 16 colour one alone, the earlier remap gone)", got, want)
	}
	if len(list) != 2 {
		t.Errorf("list = %v: the earlier remap may only be dropped when the sheet is known", list)
	}
}

// The force starts from the identity, not from the palette list's own map
// (char.go:9715-9718): an SFF v1 sheet whose palette 0 is redirected loses it.
func TestPalRemaps_ASourceMinusOneRemapDropsTheSheetsOwnRedirect(t *testing.T) {
	s := testSheet()
	s.base = []int{1, 1, 2, 3}
	// A remap that does something else keeps the redirect (char.go:9666-9668).
	kept := s.resolve(PalRemaps(nil).AfterRemapPal([2]int{1, 3}, [2]int{1, 2}))
	if want := []int{1, 1, 1, 3}; !slices.Equal(kept, want) {
		t.Errorf("a remap of 1,3 gives %v, want %v (the redirect of 0 to 1 kept)", kept, want)
	}
	forced := s.resolve(PalRemaps(nil).AfterRemapPal([2]int{-1, 0}, [2]int{1, 1}))
	if want := []int{0, 0, 0, 3}; !slices.Equal(forced, want) {
		t.Errorf("a forced remap gives %v, want %v", forced, want)
	}
}

// Both -1 clears every remap (char.go:9608-9611): the fighter is drawn with
// the palette list's own map again.
func TestPalRemaps_BothMinusOneClearsEverything(t *testing.T) {
	var list PalRemaps
	list = list.AfterRemapPal([2]int{1, 1}, [2]int{1, 2})
	list = list.AfterRemapPal([2]int{-1, 0}, [2]int{1, 3})
	list = list.AfterRemapPal([2]int{-1, 0}, [2]int{-1, 0})
	if len(list) != 0 {
		t.Errorf("list = %v, want empty", list)
	}
	if got := testSheet().resolve(list); got != nil {
		t.Errorf("palette map = %v, want none (nil)", got)
	}
	// Written with other items, still both groups at -1.
	list = PalRemaps(nil).AfterRemapPal([2]int{1, 1}, [2]int{1, 2}).AfterRemapPal([2]int{-1, 7}, [2]int{-1, 9})
	if len(list) != 0 {
		t.Errorf("list = %v after a clear with items 7 and 9, want empty", list)
	}
}

// A remap whose numbers are invalid changes nothing (char.go:9625-9628,
// 9697-9700), whatever the sheet.
func TestPalRemaps_InvalidNumbersChangeNothing(t *testing.T) {
	base := PalRemaps(nil).AfterRemapPal([2]int{1, 1}, [2]int{1, 2})
	cases := []struct {
		name     string
		src, dst [2]int
	}{
		{"negative source item", [2]int{1, -1}, [2]int{1, 2}},
		{"negative dest item", [2]int{1, 1}, [2]int{1, -2}},
		{"source group below -1", [2]int{-2, 1}, [2]int{1, 2}},
		{"dest group below -1", [2]int{1, 1}, [2]int{-3, 2}},
		{"force with a negative item", [2]int{-1, 0}, [2]int{1, -1}},
		{"force with a negative group", [2]int{-1, 0}, [2]int{-4, 1}},
		{"dest -1 and a negative source item", [2]int{1, -1}, [2]int{-1, 0}},
	}
	for _, c := range cases {
		got := base.AfterRemapPal(c.src, c.dst)
		if !slices.Equal(got, base) {
			t.Errorf("%s: list = %v, want %v", c.name, got, base)
		}
	}
}

// A palette the sheet lacks, another colour count: the host skips the entry
// and the remaps before it stay (char.go:9632-9644, 9660-9664).
func TestPalRemaps_AMissingOrOtherDepthPaletteLeavesTheEarlierRemapAlone(t *testing.T) {
	list := PalRemaps(nil).AfterRemapPal([2]int{1, 1}, [2]int{1, 2})
	list = list.AfterRemapPal([2]int{1, 1}, [2]int{1, 4}) // 1,4 is in no palette
	list = list.AfterRemapPal([2]int{1, 2}, [2]int{9, 9}) // neither is 9,9
	list = list.AfterRemapPal([2]int{1, 3}, [2]int{2, 1}) // 16 colours, not 256
	list = list.AfterRemapPal([2]int{-1, 0}, [2]int{3, 1})
	want := []int{0, 1, 2, 3}
	got := testSheet().resolve(list[:len(list)-1])
	if want = []int{1, 1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("palette map = %v, want %v (only 1,1 to 1,2 is in force)", got, want)
	}
	if len(list) != 5 {
		t.Errorf("list has %d entries, want 5: the engine cannot tell which are missing", len(list))
	}
	// A force to a palette that is missing keeps the earlier remap too.
	if got := testSheet().resolve(list); !slices.Equal(got, want) {
		t.Errorf("after a force to 3,1 (missing): palette map = %v, want %v", got, want)
	}
}

// An SFF v1 sheet: a remap of 1,1 also remaps the palettes of sprites 0,0 and
// 9000,0; an SFF v2 duplicate follows its palette (char.go:9674-9690).
func TestPalRemaps_TheSheetAddsWhatARemapOf11AndADuplicateDraw(t *testing.T) {
	s := testSheet()
	s.v1, s.sprite0, s.sprite9000 = true, 2, 3
	list := PalRemaps(nil).AfterRemapPal([2]int{1, 1}, [2]int{1, 2})
	if got, want := s.resolve(list), []int{1, 1, 1, 1}; !slices.Equal(got, want) {
		t.Errorf("SFF v1: palette map = %v, want %v", got, want)
	}
	s.v1, s.dups = false, map[int][]int{0: {3}}
	if got, want := s.resolve(list), []int{1, 1, 2, 1}; !slices.Equal(got, want) {
		t.Errorf("SFF v2 with a duplicate of 0: palette map = %v, want %v", got, want)
	}
}

// The same request again, in a row or not, is kept once, at its latest place:
// a character that remaps at every tick (Dark Phoenix, item 123) does not
// grow its state.
func TestPalRemaps_ARepeatedRequestIsKeptOnceAtItsLatestPlace(t *testing.T) {
	a := PalRemap{Source: [2]int{1, 1}, Dest: [2]int{1, 2}}
	b := PalRemap{Source: [2]int{1, 2}, Dest: [2]int{1, 3}}
	var list PalRemaps
	for range 50 {
		list = list.AfterRemapPal(a.Source, a.Dest)
		list = list.AfterRemapPal(b.Source, b.Dest)
	}
	if want := (PalRemaps{a, b}); !slices.Equal(list, want) {
		t.Errorf("list = %v, want %v", list, want)
	}
	list = list.AfterRemapPal(a.Source, a.Dest)
	if want := (PalRemaps{b, a}); !slices.Equal(list, want) {
		t.Errorf("list = %v, want %v (a asked again, so it comes last)", list, want)
	}
}

// The list does not grow past MaxPalRemaps: the oldest request goes.
// shortcut of the engine (documented in docs/palremap.md).
func TestPalRemaps_TheListIsBounded(t *testing.T) {
	var list PalRemaps
	for i := range 3 * MaxPalRemaps {
		list = list.AfterRemapPal([2]int{1, i}, [2]int{1, i + 1000})
	}
	if len(list) != MaxPalRemaps {
		t.Fatalf("list has %d entries, want %d", len(list), MaxPalRemaps)
	}
	last := 3*MaxPalRemaps - 1
	if got := list[len(list)-1]; got.Source != [2]int{1, last} {
		t.Errorf("the last request is %v, want the latest (source 1,%d)", got, last)
	}
	if got := list[0]; got.Source != [2]int{1, last - MaxPalRemaps + 1} {
		t.Errorf("the first request is %v, want the oldest kept (source 1,%d)", got, last-MaxPalRemaps+1)
	}
}

// The list is never changed in place: a copy of the state kept before (a
// snapshot, a rollback) keeps what it had, and a request that changes nothing
// allocates nothing.
func TestPalRemaps_ARequestNeverChangesTheListItWasMadeFrom(t *testing.T) {
	list := PalRemaps(nil).AfterRemapPal([2]int{1, 1}, [2]int{1, 2})
	list = list.AfterRemapPal([2]int{1, 2}, [2]int{1, 3})
	kept := slices.Clone(list)
	snapshot := list
	_ = list.AfterRemapPal([2]int{1, 1}, [2]int{1, 2}) // moves 1,1 last: a new list
	_ = list.AfterRemapPal([2]int{1, 3}, [2]int{1, 1})
	_ = list.AfterRemapPal([2]int{-1, 0}, [2]int{-1, 0})
	if !slices.Equal(snapshot, kept) {
		t.Errorf("the list before is %v, was %v", snapshot, kept)
	}
	repeat := list[len(list)-1]
	allocs := testing.AllocsPerRun(100, func() {
		_ = list.AfterRemapPal(repeat.Source, repeat.Dest)
		_ = list.AfterRemapPal([2]int{1, -1}, [2]int{1, 2})
	})
	if allocs != 0 {
		t.Errorf("a repeated or invalid request allocates %v times, want 0", allocs)
	}
	var none PalRemaps
	if got := none.AfterRemapPal([2]int{-1, 0}, [2]int{-1, 0}); got != nil {
		t.Errorf("a clear of an empty list = %v, want nil", got)
	}
}

// The proof the list is enough: for any sequence of requests, what a host
// resolves from the list the engine keeps is what Ikemen GO has after running
// every request, on sheets where some palettes are missing, of another colour
// count, remapped twice, forced and cleared.
func TestPalRemaps_TheKeptListResolvesAsEveryRequestPlayedInIkemenGOs(t *testing.T) {
	sources := [][2]int{{1, 1}, {1, 2}, {1, 3}, {2, 1}, {1, 9}, {-1, 0}, {-1, 4}}
	dests := [][2]int{{1, 1}, {1, 2}, {1, 3}, {2, 1}, {1, 9}, {-1, 0}, {1, -1}}
	sheets := []remapSheet{testSheet(), func() remapSheet {
		s := testSheet()
		s.v1, s.sprite0, s.sprite9000, s.base = true, 3, 2, []int{2, 1, 2, 3}
		s.dups = map[int][]int{1: {3}}
		return s
	}()}
	rng := rand.New(rand.NewSource(7))
	for run := 0; run < 400; run++ {
		var list PalRemaps
		var played PalRemaps // every request as it was asked
		for n := rng.Intn(60); n >= 0; n-- {
			src, dst := sources[rng.Intn(len(sources))], dests[rng.Intn(len(dests))]
			list = list.AfterRemapPal(src, dst)
			played = append(played, PalRemap{Source: src, Dest: dst})
		}
		for i, s := range sheets {
			got, want := s.resolve(list), s.resolve(played)
			if !slices.Equal(got, want) {
				t.Fatalf("run %d, sheet %d: kept list %v resolves to %v, every request played gives %v (requests %v)", run, i, list, got, want, played)
			}
		}
	}
}

// A force at spawn (helperInit, bytecode explod with ownpal) starts from what
// the maker has and is a force of its dest only: a dest that is not valid adds
// nothing, and -1, 0 (remappal not written) is not a clear.
func TestPalRemaps_AForceAtSpawnAddsADestOnly(t *testing.T) {
	maker := PalRemaps(nil).AfterRemapPal([2]int{1, 1}, [2]int{1, 2})
	if got := maker.AfterForce([2]int{-1, 0}); !slices.Equal(got, maker) {
		t.Errorf("remappal not written: list = %v, want the maker's %v", got, maker)
	}
	if got := maker.AfterForce([2]int{1, -1}); !slices.Equal(got, maker) {
		t.Errorf("remappal 1,-1: list = %v, want the maker's %v", got, maker)
	}
	got := maker.AfterForce([2]int{1, 3})
	want := PalRemaps{{Source: [2]int{1, 1}, Dest: [2]int{1, 2}}, {Source: [2]int{-1, 0}, Dest: [2]int{1, 3}}}
	if !slices.Equal(got, want) {
		t.Errorf("remappal 1,3: list = %v, want %v", got, want)
	}
	if len(maker) != 1 {
		t.Errorf("the maker's list changed: %v", maker)
	}
}
