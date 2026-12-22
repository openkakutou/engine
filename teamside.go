package engine

import (
	"strconv"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/statemachine"
)

// allSlots has a bit set for every slot of the match.
const allSlots = 1<<match.MaxPlayers - 1

// isEnemy reports that other is an enemy of fighter (Ikemen GO isEnemyOf,
// char.go:5506-5526): it is not neutral and not on the fighter's teamside. A
// fighter's teamside is its FighterState.Side, which ModifyPlayer changes.
// A player on standby (Tag) is nobody's enemy.
// shortcut: disabled players do not exist yet.
func isEnemy(state *match.TeamState, fighter, other int) bool {
	side := state.Fighters[other].Side
	return side >= 0 && side != state.Fighters[fighter].Side && !state.IsStandby(other)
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

// hitDefSide is the teamside of a HitDef the fighter runs: the fighter's own
// unless the HitDef gives one (char.go:751-752, bytecode.go:8262-8270).
func hitDefSide(hitDef cns.Controller, ctx *evaluator.Context) match.Side {
	raw, ok := hitDef.Parameters["teamside"]
	if !ok {
		return ctx.Side
	}
	side, valid, err := statemachine.TeamSideParam(raw, ctx)
	if err != nil || !valid {
		return ctx.Side
	}
	return side
}

// hitOnce is a HitDef's hitonce: its value, true by default for a throw
// (char.go:904-913).
func hitOnce(hitDef cns.Controller) bool {
	if raw, ok := hitDef.Parameters["hitonce"]; ok {
		n, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
		return err == nil && n > 0
	}
	attr, err := evaluator.ParseAttr(hitDef.Parameters["attr"], true)
	return err == nil && evaluator.IsThrow(attr)
}

// spendHitDef is the slots a HitDef has hit once it has hit slot bit: it
// remembers that one, and a HitOnce HitDef is spent on every slot
// (char.go:11193-11195, 14363-14365).
// shortcut: the fighter hit is the first in slot order, where Ikemen GO takes
// the first of its distance-sorted candidates.
func spendHitDef(hitDef cns.Controller, hits, bit uint8) uint8 {
	if hitOnce(hitDef) {
		return allSlots
	}
	return hits | bit
}
