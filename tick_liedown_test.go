package engine

import (
	"testing"

	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/zss"
	"github.com/openkakutou/engine/v2/input"
)

const lieDownZss = `
[StateDef 5110; type: L; movetype: H; physics: N; ctrl: 0;]
null{}

[StateDef 5120; type: S; physics: N; ctrl: 0;]
null{}
`

// lieDown steps a fighter lying in 5110 with 10 ticks to lie, a random seed
// of seed, over the inputs, and returns the ticks it still has to lie and the
// seed left.
func lieDown(t *testing.T, seed int32, inputs ...input.TickInput) (left int, seedLeft int32) {
	t.Helper()
	prog := NewFighterProgram(nil, nil, cmd.CommandFile{}).WithScripts([]zss.Script{mustScript(t, lieDownZss)})
	m := newE2EMatchAt(t, prog, 5110)
	m.runtimes[0].Context.GetHit.DownRecoverTime = 10
	m.runtimes[0].Context.GetHit.DownRecover = true
	m.state.RandSeed = seed
	for _, in := range inputs {
		if err := m.step(in); err != nil {
			t.Fatal(err)
		}
	}
	return m.runtimes[0].Context.GetHit.DownRecoverTime, m.state.RandSeed
}

// char.go:13231-13242: a key pressed (counter 1) while lying down shortens
// the time left by RandI(1, (time+1)/2); the time also counts down by one
// each tick lying in 5110 (char.go:12702), before that.
// The draw is Rand(1, 5) = 1 + Random() / (IMax/5 + 1), IMax/5 + 1 =
// 429496730: from seed 100000 Random() = 100000 * 16807 = 1680700000, so 3
// more; from seed 1 Random() = 16807, so none more.
func TestTick_LyingFighterShortensItsLieDownByPressingAKey(t *testing.T) {
	press := input.TickInput{Buttons: map[string]bool{"a": true}}
	for _, tc := range []struct {
		name     string
		seed     int32
		inputs   []input.TickInput
		wantLeft int
		wantSeed int32
	}{
		{"pressing after 3 more than the minimum", 100000, []input.TickInput{press}, 10 - 1 - 4, 1680700000},
		{"pressing, the minimum", 1, []input.TickInput{press}, 10 - 1 - 1, 16807},
		{"no key, no draw", 100000, []input.TickInput{{}}, 10 - 1, 100000},
		{"a held key is not a press", 100000, []input.TickInput{press, press}, 10 - 1 - 4 - 1, 1680700000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			left, seed := lieDown(t, tc.seed, tc.inputs...)
			if left != tc.wantLeft || seed != tc.wantSeed {
				t.Fatalf("time left %d, seed %d; want %d, %d", left, seed, tc.wantLeft, tc.wantSeed)
			}
		})
	}
}
