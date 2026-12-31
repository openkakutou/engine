//go:build !comparereadings

package engine

import "github.com/openkakutou/engine/v2/match"

// The comparison of readings through the copies of the fighters with readings on the fighters
// themselves is built only with the tag comparereadings (compare_readings.go, which goes away with
// backlog item 146). Without it these are empty and nothing is added to the tick.

func noteTick(*[match.MaxPlayers]FighterRuntime, *[match.MaxPlayers]match.Position) {}

func noteTurnStart(*turnHooks, int, int) {}

func noteTurnInTurnCtx() {}

func noteTurnEnd(*turnHooks) {}
