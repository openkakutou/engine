package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// The extra buffer tick of a command completed in the hit pause belongs to a
// character that is neither an Ikemen GO one nor of Mugen 1.x ("In Winmugen,
// commands were buffered for one extra frame after hitpause", char.go:13977-13986).
func TestCommandExtraTime_IsOneInTheHitPauseOfAWinMugenCharacterOnly(t *testing.T) {
	cases := []struct {
		name     string
		hitPause int
		version  [2]int
		ikemen   bool
		want     int
	}{
		{"WinMugen in its hit pause", 3, [2]int{0, 5}, false, 1},
		{"WinMugen out of the hit pause", 0, [2]int{0, 5}, false, 0},
		{"Mugen 1.0 in its hit pause", 3, [2]int{1, 0}, false, 0},
		{"Mugen 1.1 in its hit pause", 3, [2]int{1, 1}, false, 0},
		{"Ikemen GO character in its hit pause", 3, [2]int{0, 5}, true, 0},
	}
	for _, c := range cases {
		ctx := evaluator.Context{MugenVersion: c.version, IkemenChar: c.ikemen}
		if got := commandExtraTime(c.hitPause, &ctx); got != c.want {
			t.Errorf("%s: extra time %d, want %d", c.name, got, c.want)
		}
	}
}
