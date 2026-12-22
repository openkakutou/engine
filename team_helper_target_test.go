package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// helperHitMatch is a 2v2 where slot 0 spawns a helper that hits slot 3 and
// then runs the given Target* controllers on it; slot 1, the nearer enemy and
// slot 0's P2, has no hurt box.
func helperHitMatch(t *testing.T, targetControllers ...cns.Controller) *TeamMatch {
	t.Helper()
	spawner := bodyProgram()
	spawner.States[0] = cns.StateDef{Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{
		ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000", "pos": "30, 0"}),
	}}
	spawner.States[1000] = cns.StateDef{Number: 1000, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeAttack, Anim: 100,
		Controllers: append([]cns.Controller{
			ctrlWith("HitDef", "Time = 0", map[string]string{"attr": "S, NA", "damage": "30"}),
		}, targetControllers...)}
	spawner.Animations = append(spawner.Animations, air.Animation{Number: 100, Frames: []air.Frame{
		{Time: -1, Clsn1: []air.ClsnBox{{Left: -60, Top: -50, Right: 60, Bottom: 0}}},
	}})
	noBody := FighterProgram{States: idleStates()}
	return newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {spawner, at(0, match.FacingRight)},
		1: {noBody, at(10, match.FacingLeft)},
		2: {bodyProgram(), at(-400, match.FacingRight)},
		3: {hurtProgram(), at(50, match.FacingLeft)},
	})
}

// teamTicks runs the match for n ticks and returns the last result.
func teamTicks(t *testing.T, m *TeamMatch, n int) TeamTickResult {
	t.Helper()
	var res TeamTickResult
	for tick := 1; tick <= n; tick++ {
		res = tickTeams(t, m, tick, &[match.MaxPlayers]input.TickInput{})
	}
	return res
}

// With PowerShare a helper's TargetPowerAdd reaches the enemy team's power,
// as a player's does (settlePower after applyTargetOps, tick.go), and stays
// there the tick after. The power a hit gives is the same without the
// controller.
func TestTickTeams_PowerShare_AHelpersTargetPowerAddLandsOnTheEnemyTeamPower(t *testing.T) {
	base := teamTicks(t, helperHitMatch(t), 3)
	res := teamTicks(t, helperHitMatch(t, ctrlWith("TargetPowerAdd", "NumTarget && Time = 1", map[string]string{"value": "100"})), 3)
	for _, slot := range []int{1, 3} {
		if got, want := res.State.Fighters[slot].Power, base.State.Fighters[slot].Power+100; got != want {
			t.Errorf("slot %d power = %d, want %d (the hit's, plus the helper's 100)", slot, got, want)
		}
	}
}

// A helper's TargetLifeAdd takes life from the enemy it hit, not from its
// player's P2 (getTarget, char.go:8561-8586).
func TestTickTeams_AHelpersTargetLifeAddActsOnTheEnemyItHitNotTheP2(t *testing.T) {
	m := helperHitMatch(t, ctrlWith("TargetLifeAdd", "NumTarget", map[string]string{"value": "-5"}))
	res := teamTicks(t, m, 2)
	if got := res.State.Fighters[3].Health; got != 965 {
		t.Errorf("slot 3 health = %d, want 965 (the hit's 30 and the helper's -5)", got)
	}
	if got := res.State.Fighters[1].Health; got != 1000 {
		t.Errorf("slot 1 health = %d, want 1000: the P2 is not the helper's target", got)
	}
}
