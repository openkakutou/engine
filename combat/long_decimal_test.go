package combat

import "testing"

// Donkey Kong's "pausetime = 12+time/20.0" is evaluated to a number of many digits, cut to its whole part as evalI
// does (the match donkey-kong-sd-vs-kfm of the store, tick 301).
func TestParseHitDef_ALongDecimalIsCutToItsWholePart(t *testing.T) {
	got := ParseHitDefAt(map[string]string{"pausetime": "13.199999809265137, -2.5999999046325684", "ground.hittime": "7.833333492279053"}, 1)
	if got.PauseTime != [2]int{13, 0} || got.GroundHitTime != 7 {
		t.Errorf("pausetime = %v, ground.hittime = %d, want [13 0] and 7", got.PauseTime, got.GroundHitTime)
	}
}
