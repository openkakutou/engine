package engine

import (
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/match"
)

// allSlots has a bit set for every slot of the match.
const allSlots = 1<<match.MaxPlayers - 1

// isEnemy reports that other is an enemy of a fighter of teamside side (Ikemen GO isEnemyOf,
// char.go:5506-5526): it is not neutral and not on that teamside. A fighter's teamside is its
// FighterState.Side, which ModifyPlayer changes; a helper has its own. A player on standby (Tag) is nobody's enemy.
// shortcut: disabled players do not exist yet.
func isEnemy(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, side match.Side, other int) bool {
	otherSide := runtimes[other].Context.Side
	return otherSide >= 0 && otherSide != side && !state.IsStandby(other)
}

// isOfAnotherTeam reports that other has not the teamside of fighter, a neutral one included: what p2defmul is given
// to (setSuperPauseTime, v1.0.0, char.go:9200-9211), where an enemy is what isEnemy says.
func isOfAnotherTeam(runtimes *[match.MaxPlayers]FighterRuntime, fighter, other int) bool {
	return runtimes[other].Context.Side != runtimes[fighter].Context.Side
}

// fights reports that neither fighter is on standby: a standby one neither
// hits, is hit nor is pushed (char.go:10895, 14124, 14146, 14553, 14564).
func fights(state *match.TeamState, a, b int) bool {
	return !state.IsStandby(a) && !state.IsStandby(b)
}

// affectTeam is a HitDef's affectteam: E (enemies, the default) 1, B (both) 0,
// F (friends) -1 (compiler_functions.go:1787-1805).
func affectTeam(hitDef cns.Controller) int {
	raw := strings.TrimSpace(hitDef.Parameters["affectteam"])
	if raw == "" {
		return 1
	}
	switch raw[0] {
	case 'B', 'b':
		return 0
	case 'F', 'f':
		return -1
	}
	return 1
}

// affectsSide is HitDef.affectsTeamside (char.go:1114-1116): whether the
// HitDef, of teamside hitSide, can hit a fighter of teamside getter.
func affectsSide(hitDef cns.Controller, hitSide, getter match.Side) bool {
	return affectsTeam(affectTeam(hitDef), hitSide, getter)
}

// affectsTeam is affectsSide for an affectteam already read (see affectTeam).
func affectsTeam(affect int, hitSide, getter match.Side) bool {
	return affect == 0 || (getter != hitSide) == (affect > 0)
}
