package engine

import (
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// Item 109: a projectile joins its player's list the moment its controller
// runs, so NumProj and NumProjID count it in the rest of the tick, for the
// player, its helpers and whoever reads them through a redirection, and a
// player never has more than ProjectileMax = 256 (Ikemen GO spawnProjectile,
// char.go:7848-7859; numProj, numProjID, getMultipleProjs, char.go:6186-6210,
// 7958-7998: only the active projectiles its owner threw count, a helper's
// belonging to the player unless the helper owns them).

// throw is a Projectile controller of id 7.
func throw(triggers ...string) cns.Controller {
	return cns.Controller{Type: "Projectile", Triggers: triggers, Parameters: map[string]string{"projid": "7", "projanim": "100", "velocity": "1, 0"}}
}

func countProgram(states map[int]cns.StateDef) FighterProgram {
	return FighterProgram{Animations: []air.Animation{
		{Number: 0, Frames: []air.Frame{{Time: -1}}},
		{Number: 100, Frames: []air.Frame{{Time: -1, Clsn1: projBox}}},
	}}.WithStates(states)
}

func countMatch(t *testing.T, p1, p2 FighterProgram) (*match.MatchState, [2]FighterProgram, [2]FighterRuntime) {
	t.Helper()
	f1 := match.FighterState{Side: match.SideP1, Facing: match.FacingRight, Health: 1000}
	f2 := match.FighterState{Side: match.SideP2, Position: match.Position{X: 900}, Facing: match.FacingLeft, Health: 1000}
	progs := [2]FighterProgram{p1, p2}
	r1, err := p1.NewRuntime(f1)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := p2.NewRuntime(f2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := match.NewMatchState(1, 0, f1, f2)
	if err != nil {
		t.Fatal(err)
	}
	return state, progs, [2]FighterRuntime{r1, r2}
}

func idleProgram() FighterProgram {
	return countProgram(map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, Ctrl: true}})
}

func TestTick_AProjectileThrown_CountsInTheSameStateAndInTheStatesTheTickRunsNext(t *testing.T) {
	prog := countProgram(map[int]cns.StateDef{
		0: standing(0,
			throw("Time = 0"),
			recordVar("0", "NumProjID(7)"),
			recordVar("1", "NumProj"),
			recordVar("2", "NumProjID(8)"),
			changeTo("200", "Time = 0")),
		200: standing(200, recordVar("3", "NumProjID(7)"), recordVar("4", "NumProj")),
	})
	state, progs, rts := countMatch(t, prog, idleProgram())
	_, all := runProj(t, state, progs, rts, 1)
	v := all[0].Fighters[match.SideP1].Context.Vars
	if v[0] != 1 || v[1] != 1 || v[2] != 0 || v[3] != 1 || v[4] != 1 {
		t.Errorf("NumProjID(7), NumProj, NumProjID(8) after the throw = %d %d %d, in the next state %d %d, want 1 1 0, 1 1", v[0], v[1], v[2], v[3], v[4])
	}
}

// Felicia's helper state 60000: it throws while its root has no projectile
// 60000, then starts itself again under the same condition. With the count
// at 0 it ran 2500 times a tick and threw 2500 projectiles.
func TestTick_AHelperThrowingWhileItsRootHasNoneStopsAfterTheFirst(t *testing.T) {
	notYet := "root,NumProjID(7) = 0"
	prog := countProgram(map[int]cns.StateDef{
		0: standing(0, ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000"})),
		1000: standing(1000,
			throw(notYet),
			recordVar("0", "var(0) + 1"),
			changeTo("1000", notYet)),
	})
	state, progs, rts := countMatch(t, prog, idleProgram())
	_, all := runProj(t, state, progs, rts, 3)
	if n := len(all[0].Projectiles[match.SideP1]); n != 1 {
		t.Errorf("projectiles after tick 1 = %d, want 1", n)
	}
	if n := len(all[2].Projectiles[match.SideP1]); n != 1 {
		t.Errorf("projectiles after tick 3 = %d, want 1", n)
	}
	if runs := all[0].Helpers[match.SideP1][0].Context.Vars[0]; runs != 1 {
		t.Errorf("runs of the helper's state in tick 1 = %d, want 1 (the throw, and no restart now that it is counted)", runs)
	}
}

func TestTick_AHelpersProjectile_CountsForTheRootNotForTheHelper(t *testing.T) {
	prog := countProgram(map[int]cns.StateDef{
		0: standing(0,
			ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000"}),
			recordVar("0", "NumProjID(7)", "Time = 1")),
		1000: standing(1000,
			throw("Time = 0"),
			recordVar("1", "root,NumProjID(7)"),
			recordVar("2", "NumProjID(7)"),
			recordVar("3", "NumProj"),
			recordVar("4", "parent,NumProj")),
	})
	state, progs, rts := countMatch(t, prog, idleProgram())
	_, all := runProj(t, state, progs, rts, 2)
	h := all[0].Helpers[match.SideP1][0].Context.Vars
	if h[1] != 1 || h[2] != 0 || h[3] != 0 || h[4] != 1 {
		t.Errorf("helper reads root,NumProjID(7) %d, NumProjID(7) %d, NumProj %d, parent,NumProj %d, want 1 0 0 1", h[1], h[2], h[3], h[4])
	}
	if v := all[1].Fighters[match.SideP1].Context.Vars[0]; v != 1 {
		t.Errorf("the player's NumProjID(7) next tick = %d, want 1 (thrown by its helper)", v)
	}
}

func TestTick_AnEnemyReadsThePlayersProjectilesThrownEarlierInTheTick(t *testing.T) {
	p1 := countProgram(map[int]cns.StateDef{0: standing(0, throw("Time = 0"))})
	p2 := countProgram(map[int]cns.StateDef{0: standing(0, recordVar("0", "enemy,NumProjID(7)"), recordVar("1", "p2,NumProj"))})
	state, progs, rts := countMatch(t, p1, p2)
	_, all := runProj(t, state, progs, rts, 1)
	v := all[0].Fighters[match.SideP2].Context.Vars
	if v[0] != 1 || v[1] != 1 {
		t.Errorf("player 2 reads enemy,NumProjID(7) %d, p2,NumProj %d, want 1 1 (player 1 acts first)", v[0], v[1])
	}
}

// numProj counts the active projectiles of its owner only (getMultipleProjs,
// isActive): one that hit or was removed, and is only playing its last
// animation, does not.
func TestTick_ProjectilesThatHitOrWereRemoved_DoNotCount(t *testing.T) {
	prog := countProgram(map[int]cns.StateDef{
		0: standing(0, recordVar("0", "NumProj"), recordVar("1", "NumProjID(7)"), recordVar("2", "NumProjID(8)")),
	})
	state, progs, rts := countMatch(t, prog, idleProgram())
	rts[0].Projectiles = []Projectile{
		{ID: 7, Anim: 100, RemoveTime: -1, Hits: 1},
		{ID: 7, Anim: 100, RemoveTime: -1, Hits: 1, Status: ProjectileHit},
		{ID: 8, Anim: 100, RemoveTime: -1, Hits: 1, Status: ProjectileRemoved},
		{ID: 8, Anim: 100, RemoveTime: -1, Hits: 1, Status: ProjectileCancelled},
	}
	for i := range rts[0].Projectiles {
		rts[0].Projectiles[i].hitParams = &combat.HitDefParams{} // a projectile thrown has its HitDef
	}
	_, all := runProj(t, state, progs, rts, 1)
	v := all[0].Fighters[match.SideP1].Context.Vars
	if v[0] != 1 || v[1] != 1 || v[2] != 0 {
		t.Errorf("NumProj, NumProjID(7), NumProjID(8) = %d %d %d, want 1 1 0", v[0], v[1], v[2])
	}
}

// spawnProjectile (char.go:7853): a player's 257th projectile is not made,
// and the root says so.
func TestTick_AProjectileThrownPastProjectileMax_IsSkippedWithAWarning(t *testing.T) {
	prog := countProgram(map[int]cns.StateDef{
		0: standing(0, throw("Time = 0"), recordVar("0", "var(0) + 1"), changeTo("0", "var(0) < 300")),
	})
	state, progs, rts := countMatch(t, prog, idleProgram())
	_, all := runProj(t, state, progs, rts, 1)
	if n := len(all[0].Projectiles[match.SideP1]); n != 256 {
		t.Errorf("projectiles = %d, want 256", n)
	}
	if runs := all[0].Fighters[match.SideP1].Context.Vars[0]; runs != 300 {
		t.Errorf("runs = %d, want 300 (the skipped throws do not stop the state)", runs)
	}
	warned := 0
	for _, w := range all[0].Warnings[match.SideP1] {
		if strings.Contains(w, "Reached limit of 256 projectiles") {
			warned++
		}
	}
	if warned != 1 {
		t.Errorf("limit warnings = %v, want one for the tick", all[0].Warnings[match.SideP1])
	}
}

func TestTick_ProjectileMax_CountsTheProjectilesOfTheHelpersToo(t *testing.T) {
	prog := countProgram(map[int]cns.StateDef{
		0: standing(0,
			ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000"}),
			throw("Time = 0"), recordVar("0", "var(0) + 1"), changeTo("0", "var(0) < 200")),
		1000: standing(1000, throw("1"), recordVar("0", "var(0) + 1"), changeTo("1000", "var(0) < 100")),
	})
	state, progs, rts := countMatch(t, prog, idleProgram())
	_, all := runProj(t, state, progs, rts, 1)
	if n := len(all[0].Projectiles[match.SideP1]); n != 256 {
		t.Errorf("projectiles = %d, want 256 (200 of the player, 56 of the 100 of its helper)", n)
	}
}

// A throw that is skipped costs nothing: a tick with 2500 of them allocates
// no more than one with a few more than the limit.
func TestTick_SkippedProjectileThrows_DoNotAllocate(t *testing.T) {
	allocsFor := func(runs string) float64 {
		prog := countProgram(map[int]cns.StateDef{
			0: standing(0, throw("1"), recordVar("0", "var(0) + 1"), changeTo("0", "var(0) < "+runs)),
		})
		state, progs, rts := countMatch(t, prog, idleProgram())
		return testing.AllocsPerRun(5, func() {
			if _, err := Tick(*state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60}); err != nil {
				t.Fatal(err)
			}
		})
	}
	few, many := allocsFor("300"), allocsFor("2000")
	if many-few > 30 {
		t.Errorf("allocations for 2000 throws = %v, for 300 = %v: the throws past the limit allocate", many, few)
	}
}

// A helper's throw counts at once for everyone (spawnProjectile appends to the
// player's list, char.go:7848): the helpers of the side that acts after read
// it in the same tick, through p2, enemy and the like.
func throwerAndReaderPrograms() (thrower, reader FighterProgram) {
	thrower = countProgram(map[int]cns.StateDef{
		0:    standing(0, ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000"})),
		1000: standing(1000, throw("Time = 0")),
	})
	reader = countProgram(map[int]cns.StateDef{
		0: standing(0, ctrlWith("Helper", "Time = 0", map[string]string{"id": "6", "stateno": "1000"})),
		1000: standing(1000,
			recordVar("0", "enemy,NumProjID(7)"),
			recordVar("1", "p2,NumProj"),
			recordVar("2", "enemy,NumProj")),
	})
	return thrower, reader
}

func TestTick_TheHelpersOfTheSideActingAfter_SeeTheProjectilesAHelperThrewThisTick(t *testing.T) {
	thrower, reader := throwerAndReaderPrograms()
	state, progs, rts := countMatch(t, thrower, reader)
	_, all := runProj(t, state, progs, rts, 1)
	v := all[0].Helpers[match.SideP2][0].Context.Vars
	if v[0] != 1 || v[1] != 1 || v[2] != 1 {
		t.Errorf("the second side's helper reads enemy,NumProjID(7) %d, p2,NumProj %d, enemy,NumProj %d, want 1 1 1", v[0], v[1], v[2])
	}
}

func TestTickTeams_TheHelpersOfTheSideActingAfter_SeeTheProjectilesAHelperThrewThisTick(t *testing.T) {
	thrower, reader := throwerAndReaderPrograms()
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {thrower, at(0, match.FacingRight)},
		1: {reader, at(100, match.FacingLeft)},
		2: {idleProgram(), at(-300, match.FacingRight)},
		3: {idleProgram(), at(300, match.FacingLeft)},
	})
	teamTicks(t, m, 1)
	v := m.Runtimes[1].Helpers[0].Context.Vars
	if v[0] != 1 || v[1] != 1 || v[2] != 1 {
		t.Errorf("slot 1's helper reads enemy,NumProjID(7) %d, p2,NumProj %d, enemy,NumProj %d, want 1 1 1", v[0], v[1], v[2])
	}
}

// A helper that throws and destroys itself in the same turn leaves its projectile to the player: the helper that acts
// after it counts it at once, and the list keeps the order of the throws, the player's first.
func TestTick_AProjectileOfAHelperThatDestroysItself_IsCountedForTheNextHelperAndKeepsItsPlace(t *testing.T) {
	throwing := func(id string) cns.Controller {
		return cns.Controller{Type: "Projectile", Triggers: []string{"Time = 0"}, Parameters: map[string]string{"projid": id, "projanim": "100", "velocity": "1, 0"}}
	}
	prog := countProgram(map[int]cns.StateDef{
		0: standing(0,
			ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000"}),
			ctrlWith("Helper", "Time = 0", map[string]string{"id": "6", "stateno": "1100"}),
			throwing("3")),
		1000: standing(1000, throwing("7"), ctrlWith("DestroySelf", "1", nil)),
		1100: standing(1100,
			recordVar("1", "root, NumProj"), recordVar("2", "root, NumProjID(7)"), recordVar("3", "NumProj"),
			throwing("8"), recordVar("4", "root, NumProjID(8)")),
	})
	state, progs, rts := countMatch(t, prog, idleProgram())
	last, _ := runProj(t, state, progs, rts, 1)
	var second *evaluator.Context
	for _, h := range last.Helpers[match.SideP1] {
		if h.Context.HelperID == 6 {
			second = &h.Context
		}
	}
	if second == nil {
		t.Fatalf("helpers = %d, want the second one", len(last.Helpers[match.SideP1]))
	}
	if v := second.Vars; v[1] != 2 || v[2] != 1 || v[3] != 0 || v[4] != 1 {
		t.Errorf("the second helper reads root,NumProj %d, root,NumProjID(7) %d, NumProj %d, root,NumProjID(8) %d, want 2 1 0 1", v[1], v[2], v[3], v[4])
	}
	var ids []int
	for _, p := range last.Projectiles[match.SideP1] {
		ids = append(ids, p.ID)
	}
	if !slices.Equal(ids, []int{3, 7, 8}) {
		t.Errorf("projectiles %v, want the player's 3, then 7 and 8 in the order the helpers threw them", ids)
	}
	if root := last.Fighters[match.SideP1].Context; root.NumProjectiles != 3 || root.ProjectileTotal != 3 {
		t.Errorf("the player counts %d projectiles, %d in all, want 3 and 3", root.NumProjectiles, root.ProjectileTotal)
	}
}

// A refusal in the state 52 the landing runs is reported in the tick it
// happens in.
func TestTick_AProjectileRefusedInTheLandingState_IsWarnedOfInThatTick(t *testing.T) {
	states := landingStates()
	states[52] = cns.StateDef{Number: 52, Type: cns.StateTypeStanding, Physics: cns.PhysicsStanding, Controllers: []cns.Controller{
		throw("1"), recordVar("0", "var(0) + 1"), changeTo("52", "var(0) < 300"),
	}}
	res := tickWithP1Program(t, FighterProgram{States: states}, match.FighterState{Position: match.Position{Y: 1}, Velocity: match.Velocity{Y: -2}, Health: 1000}, 0.5)
	if n := len(res.Projectiles[match.SideP1]); n != 256 {
		t.Fatalf("projectiles = %d, want 256 (thrown in the landing state)", n)
	}
	for _, w := range res.Warnings[match.SideP1] {
		if strings.Contains(w, "Reached limit of 256 projectiles") {
			return
		}
	}
	t.Errorf("warnings = %v, want the projectile limit", res.Warnings[match.SideP1])
}
