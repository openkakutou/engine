package input

import "testing"

// ShiftInput moves each key held to the one the pair of its source says, drops one sent to none (below 0), leaves the keys
// no pair names; the directions are U, D, L, R and the buttons a b c x y z s d w m (v1.0.0, input.go:2767-2790).
func TestTickInput_Shifted_MovesDropsAndKeeps(t *testing.T) {
	held := TickInput{Up: true, Left: true, Buttons: map[string]bool{"a": true, "x": true, "m": true}}
	got := held.Shifted([][2]int{{0, 1}, {4, 5}, {7, -1}, {13, 3}})
	want := TickInput{Down: true, Left: true, Right: true, Buttons: map[string]bool{"b": true}}
	if got.Up != want.Up || got.Down != want.Down || got.Left != want.Left || got.Right != want.Right || len(got.Buttons) != 1 || !got.Buttons["b"] {
		t.Errorf("shifted keys %+v, want %+v", got, want)
	}
}

// A key held that is the destination of nothing and the source of nothing stays; an empty shift is the keys as they are.
func TestTickInput_Shifted_WithoutPairs_IsTheSameKeys(t *testing.T) {
	held := TickInput{Right: true, Buttons: map[string]bool{"c": true}}
	got := held.Shifted(nil)
	if !got.Right || !got.Buttons["c"] {
		t.Errorf("no pair: %+v, want the keys of %+v", got, held)
	}
}

// The keys given are not changed: the tick's keys are shared with the caller.
func TestTickInput_Shifted_LeavesTheMapItWasGiven(t *testing.T) {
	held := TickInput{Buttons: map[string]bool{"a": true}}
	_ = held.Shifted([][2]int{{4, 5}})
	if !held.Buttons["a"] || held.Buttons["b"] {
		t.Errorf("buttons %v after a shift, want a alone", held.Buttons)
	}
}

// Two keys crossed (a to b and b to a) swap: each key held goes where its own pair says, not where the other's key has
// already gone, so a held a is held as b, a held b as a, and both held stay both (input.go:2767-2790).
func TestTickInput_Shifted_TwoKeysCrossed_SwapThem(t *testing.T) {
	crossed := [][2]int{{4, 5}, {5, 4}, {0, 1}, {1, 0}}
	for _, c := range []struct {
		name string
		held TickInput
		want TickInput
	}{
		{"a alone", TickInput{Buttons: map[string]bool{"a": true}}, TickInput{Buttons: map[string]bool{"b": true}}},
		{"b alone", TickInput{Buttons: map[string]bool{"b": true}}, TickInput{Buttons: map[string]bool{"a": true}}},
		{"a and b", TickInput{Buttons: map[string]bool{"a": true, "b": true}}, TickInput{Buttons: map[string]bool{"a": true, "b": true}}},
		{"a and c", TickInput{Buttons: map[string]bool{"a": true, "c": true}}, TickInput{Buttons: map[string]bool{"b": true, "c": true}}},
		{"up alone", TickInput{Up: true}, TickInput{Down: true}},
		{"down alone", TickInput{Down: true}, TickInput{Up: true}},
	} {
		got := c.held.Shifted(crossed)
		if got.Up != c.want.Up || got.Down != c.want.Down || len(got.Buttons) != len(c.want.Buttons) {
			t.Errorf("%s: shifted keys %+v, want %+v", c.name, got, c.want)
			continue
		}
		for button := range c.want.Buttons {
			if !got.Buttons[button] {
				t.Errorf("%s: shifted keys %+v, want %+v", c.name, got, c.want)
			}
		}
	}
}
