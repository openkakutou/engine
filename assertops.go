package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// lastingFlags are the flags of the match that a pause keeps from a tick to the next.
var lastingFlags = evaluator.AssertFlagSet("nokoslow", "timerfreeze")

// specialFlagsKept is what a tick starts with of the flags of the match (v1.0.0, system.go:2857-2864).
func specialFlagsKept(state *match.TeamState) [2]uint64 {
	if pauseOf(state) == noPause {
		return [2]uint64{}
	}
	return [2]uint64{state.SpecialFlags[0] & lastingFlags[0], state.SpecialFlags[1] & lastingFlags[1]}
}
