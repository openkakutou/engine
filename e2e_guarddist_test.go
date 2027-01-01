package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// Item 093, guard: a fighter is in guard distance when an attacker reached
// it in the last tick's hit detection (char.go:14152-14188, 14426-14450;
// reset at 12768), the guard starts from that flag (char.go:12306-12307,
// 12331-12336, 12546-12551), and the guard states end themselves and keep SCF_guard
// (char.go:12579-12583, 12895-12904). The fighters here have no collision
// box, so no hit lands: only the distance is under test.

// Ikemen GO's default reach of an attack, size.attack.dist.width.front, and
// of a projectile (evaluator/constants.go:168, 170).
const (
	attackerReach = 160
	projReach     = 90
)

func hitDefState(number int, movetype cns.MoveType, hitdef map[string]string, ctrls ...cns.Controller) cns.StateDef {
	def := cns.StateDef{Number: number, Type: cns.StateTypeStanding, MoveType: movetype}
	if hitdef != nil {
		def.Controllers = append(def.Controllers, ctrlWith("HitDef", "Time = 0", hitdef))
	}
	def.Controllers = append(def.Controllers, ctrls...)
	return def
}

// guardRig is P1 at x 0 facing right and P2 at p2X facing left, P2 with the
// walk, the guard start and the guard states 130 and 140 empty.
type guardRig struct {
	t        *testing.T
	state    match.MatchState
	programs [2]FighterProgram
	res      TickResult
	tick     int
}

func newGuardRig(t *testing.T, p1 map[int]cns.StateDef, p1Start int, p2X float64, p2Start int, p2Extra ...cns.StateDef) *guardRig {
	t.Helper()
	p1[0] = standing(0)
	p2 := map[int]cns.StateDef{
		0:   standing(0),
		20:  standing(20),
		120: standing(120),
		130: standing(130),
		140: {Number: 140, Type: cns.StateTypeStanding, Anim: 140},
	}
	for _, def := range p2Extra {
		p2[def.Number] = def
	}
	// Animation 5 is the turn animation (autoTurn): a runtime reads the animations of its program as it is built.
	anims := []air.Animation{{Number: 5, Frames: []air.Frame{{Time: 3}}}, {Number: 140, Frames: []air.Frame{{Time: 3}}}}
	f1 := match.FighterState{Side: match.SideP1, Facing: match.FacingRight, Health: 1000, StateNo: p1Start}
	f2 := match.FighterState{Side: match.SideP2, Facing: match.FacingLeft, Health: 1000, StateNo: p2Start, Position: match.Position{X: p2X}}
	ms, err := match.NewMatchState(1, 1000, f1, f2)
	if err != nil {
		t.Fatal(err)
	}
	programs := [2]FighterProgram{{States: p1}, {States: p2, Animations: anims}}
	r1, err := programs[match.SideP1].NewRuntime(f1)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := programs[match.SideP2].NewRuntime(f2)
	if err != nil {
		t.Fatal(err)
	}
	return &guardRig{
		t:        t,
		state:    *ms,
		programs: programs,
		res:      TickResult{Fighters: [2]FighterRuntime{r1, r2}},
	}
}

var holdBack = input.TickInput{Right: true} // back for P2, which faces left

func (g *guardRig) step(p2 input.TickInput) {
	g.t.Helper()
	g.tick++
	res, err := Tick(g.state, g.programs, g.res.Fighters, [2]input.TickInput{match.SideP2: p2}, TickConfig{Bounds: testBounds(), Tick: g.tick, ComboWindow: 60})
	if err != nil {
		g.t.Fatalf("tick %d: %v", g.tick, err)
	}
	g.state, g.res = res.State, res
}

func (g *guardRig) p2() evaluator.Context { return g.res.Fighters[match.SideP2].Context }

// inGuardDist is the InGuardDist trigger of P2 as its states read it.
func (g *guardRig) inGuardDist() bool {
	g.t.Helper()
	v, err := evaluator.Evaluate("InGuardDist", g.p2())
	if err != nil {
		g.t.Fatal(err)
	}
	return v.Bool()
}

// attackerStates: P1 stays in state 300 (movetype A) with a HitDef of attr
// S, NA and the given extra parameters.
func attackerStates(extra map[string]string) map[int]cns.StateDef {
	hitdef := map[string]string{"attr": "S, NA"}
	for k, v := range extra {
		hitdef[k] = v
	}
	return map[int]cns.StateDef{300: hitDefState(300, cns.MoveTypeAttack, hitdef)}
}

// 100 ahead of an attacker whose reach is 160: in guard distance from the tick
// after the one the hit detection saw it, which is the first tick here.
func TestGuardDist_AttackerWithinItsReachPutsTheOpponentInGuardDistance(t *testing.T) {
	g := newGuardRig(t, attackerStates(nil), 300, 100, 0)
	g.step(input.TickInput{})
	if !g.inGuardDist() {
		t.Error("100 ahead of an attack of reach 160: want InGuardDist")
	}
}

// Distances are strict (char.go:14166: dist < front, dist > -back): 160
// ahead is out, 159 in, a guard.dist of 40 puts 100 out and 200 takes 190 in,
// and the back reach counts behind the attacker.
func TestGuardDist_ReachIsStrictAndGuardDistParamReplacesTheConstant(t *testing.T) {
	cases := []struct {
		name  string
		extra map[string]string
		p2X   float64
		want  bool
	}{
		{"exactly at the reach", nil, attackerReach, false},
		{"one inside the reach", nil, attackerReach - 1, true},
		{"guard.dist 40 front leaves 100 out", map[string]string{"guard.dist": "40, 0"}, 100, false},
		{"guard.dist 200 front takes 190 in", map[string]string{"guard.dist": "200, 0"}, 190, true},
		{"5 behind the attacker with a back reach of 10", map[string]string{"guard.dist": "60, 10"}, -5, true},
		{"15 behind the attacker with a back reach of 10", map[string]string{"guard.dist": "60, 10"}, -15, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newGuardRig(t, attackerStates(c.extra), 300, c.p2X, 0)
			g.step(input.TickInput{})
			if got := g.inGuardDist(); got != c.want {
				t.Errorf("InGuardDist = %v, want %v", got, c.want)
			}
		})
	}
}

// An attacker not in an attack move type (state 0 is movetype I) puts nobody
// in guard distance: char.go:14159 needs c.ss.moveType == MT_A.
func TestGuardDist_AttackerNotAttackingDoesNotCount(t *testing.T) {
	g := newGuardRig(t, map[int]cns.StateDef{}, 0, 100, 0)
	g.step(input.TickInput{})
	if g.inGuardDist() {
		t.Error("an idle opponent put the fighter in guard distance")
	}
}

// affectteam = F hits friends only, so the enemy is not in its guard distance
// (char.go:14152-14154).
func TestGuardDist_HitDefThatDoesNotAffectTheEnemyDoesNotCount(t *testing.T) {
	g := newGuardRig(t, attackerStates(map[string]string{"affectteam": "F"}), 300, 100, 0)
	g.step(input.TickInput{})
	if g.inGuardDist() {
		t.Error("a HitDef with affectteam F put the enemy in guard distance")
	}
}

// The reach goes back to size.attack.dist.width on a state change that keeps
// no HitDef (bytecode.go:5460-5467, char.go:14159): state 301 attacks without a
// HitDef of its own, and its reach is the constant 160, not the guard.dist 10
// of the state 300 HitDef before it.
func TestGuardDist_ReachIsTheConstantAfterAStateChange(t *testing.T) {
	p1 := attackerStates(map[string]string{"guard.dist": "10, 0"})
	def := p1[300]
	def.Controllers = append(def.Controllers, ctrlWith("ChangeState", "Time = 1", map[string]string{"value": "301"}))
	p1[300] = def
	p1[301] = hitDefState(301, cns.MoveTypeAttack, nil)
	g := newGuardRig(t, p1, 300, 100, 0)
	g.step(input.TickInput{})
	if g.inGuardDist() {
		t.Fatal("state 300, guard.dist 10: 100 ahead is out of its reach")
	}
	g.step(input.TickInput{}) // Time 1 of state 300: moves to 301
	g.step(input.TickInput{}) // first tick of 301, in the hit detection of which its reach is read
	if no := g.res.Fighters[match.SideP1].Context.StateNo; no != 301 {
		t.Fatalf("P1 state %d, want 301", no)
	}
	if !g.inGuardDist() {
		t.Error("state 301 without HitDef: the reach is the constant 160, 100 ahead is in")
	}
}

// A helper in an attack move type counts, with its own reach
// (char.go:14140-14188 runs for every char, helpers included).
func TestGuardDist_AttackingHelperPutsTheOpponentInGuardDistance(t *testing.T) {
	p1 := map[int]cns.StateDef{
		1000: hitDefState(1000, cns.MoveTypeAttack, map[string]string{"attr": "S, NA"}),
	}
	rig := newGuardRig(t, p1, 0, 100, 0)
	spawn := ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000", "pos": "0, 0"})
	def := rig.programs[match.SideP1].States[0]
	def.Controllers = append(def.Controllers, spawn)
	rig.programs[match.SideP1].States[0] = def
	rig.step(input.TickInput{}) // spawn, and the helper's state 1000 runs
	rig.step(input.TickInput{})
	if !rig.inGuardDist() {
		t.Error("an attacking helper 100 away did not put the fighter in guard distance")
	}
}

// throwProjectile puts a projectile of the HitDef params in owner's runtime
// through the spawn the Projectile controller goes through, at the owner's
// position facing its way, its teamside side.
func throwProjectile(owner *FighterRuntime, side match.Side, params map[string]string) {
	owner.Context.ProjectileOps = []evaluator.ProjectileOp{{Owner: owner.Context.SelfSlot(), By: owner.Context.Ref(), Spawn: evaluator.ProjectileSpawn{
		ID: 1, Hits: 1, Priority: 1, RemoveTime: -1, VelMul: [2]float64{1, 1},
		HitDef: params, TeamSide: side,
	}}}
	spawnProjectiles(&owner.Context, owner, nil)
}

// A projectile counts with the projectile reach, 90 by default, strictly
// (char.go:14426-14450), and only while it has a hit left (char.go:14395-14397)
// and has an attr (char.go:14424).
func TestGuardDist_ProjectilePutsTheOpponentInGuardDistanceWithItsOwnReach(t *testing.T) {
	cases := []struct {
		name   string
		extra  map[string]string
		p2X    float64
		hits   int
		status ProjectileStatus
		want   bool
	}{
		{"89 ahead of a projectile of reach 90", nil, projReach - 1, 1, ProjectileActive, true},
		{"exactly at the reach", nil, projReach, 1, ProjectileActive, false},
		{"guard.dist 150 takes 140 in", map[string]string{"guard.dist": "150, 0"}, 140, 1, ProjectileActive, true},
		{"a projectile with no hit left does not count", nil, projReach - 1, 0, ProjectileActive, false},
		{"a projectile that hit, with no animation left, does not count", nil, projReach - 1, 1, ProjectileHit, false},
		{"a projectile without an attr has no guard reach", map[string]string{"attr": ""}, projReach - 1, 1, ProjectileActive, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newGuardRig(t, map[int]cns.StateDef{}, 0, c.p2X, 0)
			params := map[string]string{"attr": "S, SP"}
			for k, v := range c.extra {
				params[k] = v
			}
			throwProjectile(&g.res.Fighters[match.SideP1], match.SideP1, params)
			g.res.Fighters[match.SideP1].Projectiles[0].Hits = c.hits
			g.res.Fighters[match.SideP1].Projectiles[0].Status = c.status
			g.step(input.TickInput{})
			if got := g.inGuardDist(); got != c.want {
				t.Errorf("InGuardDist = %v, want %v", got, c.want)
			}
		})
	}
}

// A projectile's reach is what its HitDef says as it is thrown (the HitDef is
// read when the Projectile controller runs): the thrower's variable changing
// afterwards does not move it.
func TestGuardDist_ProjectileReachIsFixedWhenItIsThrown(t *testing.T) {
	g := newGuardRig(t, map[int]cns.StateDef{}, 0, 60, 0)
	owner := &g.res.Fighters[match.SideP1]
	owner.Context.Vars[0] = 100
	throwProjectile(owner, match.SideP1, map[string]string{"attr": "S, SP", "guard.dist": "var(0), 0"})
	owner.Context.Vars[0] = 0
	g.step(input.TickInput{})
	if !g.inGuardDist() {
		t.Error("60 ahead of a projectile thrown with a reach of 100: want InGuardDist, though var(0) is 0 now")
	}
}

// A projectile does not put its own thrower in guard distance even with
// affectteam B (char.go:14409-14412: the root of the same teamside is
// skipped), where an enemy's projectile of the same HitDef does, and so does
// a projectile of the thrower's own with another teamside, which is no skip.
func TestGuardDist_OwnProjectileDoesNotCountForItsThrower(t *testing.T) {
	cases := []struct {
		name  string
		owner match.Side
		side  match.Side
		want  bool
	}{
		{"thrown by the opponent", match.SideP1, match.SideP1, true},
		{"thrown by the fighter itself", match.SideP2, match.SideP2, false},
		{"thrown by the fighter with the opponent's teamside", match.SideP2, match.SideP1, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newGuardRig(t, map[int]cns.StateDef{}, 0, 50, 0)
			thrower := &g.res.Fighters[c.owner]
			throwProjectile(thrower, c.side, map[string]string{"attr": "S, SP", "affectteam": "B", "guard.dist": "90, 10"})
			g.step(input.TickInput{})
			if got := g.inGuardDist(); got != c.want {
				t.Errorf("InGuardDist = %v, want %v", got, c.want)
			}
		})
	}
}

// Holding forward in guard distance walks (char.go:12332: Fb is true, the
// back side of the comparison false).
func TestGuardStart_ForwardInGuardDistanceStillWalks(t *testing.T) {
	g := newGuardRig(t, attackerStates(nil), 300, 100, 0)
	g.step(input.TickInput{})
	g.step(input.TickInput{Left: true})
	if no := g.p2().StateNo; no != 20 {
		t.Errorf("forward in guard distance: state %d, want 20", no)
	}
}

// Back is not a walk in guard distance: the walk comparison drops it
// (char.go:12332), and the guard entry after the states starts the guard on
// the very tick back is first held (char.go:12546-12551, SCF_guard being
// computed just before at 12535-12543).
func TestGuardStart_FirstBackInGuardDistanceStartsTheGuardThatTick(t *testing.T) {
	g := newGuardRig(t, attackerStates(nil), 300, 100, 0)
	g.step(input.TickInput{}) // the flag is set at the end of this tick
	g.step(holdBack)
	if no := g.p2().StateNo; no != 120 {
		t.Errorf("first tick of back in guard distance: state %d, want 120 (not the walk 20)", no)
	}
}

// Out of guard distance back walks as before.
func TestGuardStart_BackOutOfGuardDistanceWalks(t *testing.T) {
	g := newGuardRig(t, attackerStates(nil), 300, attackerReach+40, 0)
	g.step(input.TickInput{})
	g.step(holdBack)
	if no := g.p2().StateNo; no != 20 {
		t.Errorf("back 200 ahead of an attack of reach 160: state %d, want 20", no)
	}
}

// The walk reads nostandguard as it was two ticks before (prevNoStandGuard,
// captured at char.go:12419 after the walk is decided, char.go:12332): a
// fighter that asserts it on its first tick only still cannot walk back in
// guard distance on the second tick (the engine would walk on the flag of
// the tick before), and walks back on the third, when the flag of the first
// is the one it reads. State 20 sets var(2), which shows it was entered; the
// guard after the states (nostandguard no longer asserted) follows either
// way.
func TestGuardStart_BackWalksOnNoStandGuardOfTwoTicksBefore(t *testing.T) {
	assertOnce := ctrlWith("AssertSpecial", "Time = 0", map[string]string{"flag": "nostandguard"})
	walked := ctrlWith("VarSet", "1", map[string]string{"var(2)": "1"})
	cases := []struct {
		name       string
		backOnTick int
		want       int
	}{
		{"back on the tick after it asserted does not walk", 2, 0},
		{"back two ticks after it asserted walks", 3, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newGuardRig(t, attackerStates(nil), 300, 100, 0, standing(0, assertOnce), standing(20, walked))
			for tick := 1; tick < c.backOnTick; tick++ {
				g.step(input.TickInput{})
			}
			g.step(holdBack)
			if got := g.p2().Vars[2]; got != c.want {
				t.Errorf("var(2) = %d, want %d (1: state 20 was entered)", got, c.want)
			}
		})
	}
}

// The guard entry after the states turns a MUGEN character toward the
// opponent behind it as any change of state with control does
// (changeStateEx, char.go:6731-6735): P2, in a state of its own so that the
// main loop's turn (states 0, 11, 20, 52) does not take it, faces away from
// P1 and holds back, which is toward P1's side, so it guards turned around,
// its turn animation 5 showing (autoTurn, char.go:6731-6745) though its
// program was not built by NewFighterProgram.
func TestGuardStart_GuardEntryTurnsTowardAnOpponentBehind(t *testing.T) {
	g := newGuardRig(t, attackerStates(nil), 300, 100, 1, standing(1))
	g.res.Fighters[match.SideP2].Context.Facing = match.FacingRight
	g.state.Fighters[match.SideP2].Facing = match.FacingRight
	g.step(input.TickInput{})
	g.step(input.TickInput{Left: true}) // back for a fighter facing right
	ctx := g.p2()
	if ctx.StateNo != 120 || ctx.Facing != match.FacingLeft || ctx.Anim != 5 {
		t.Errorf("state %d facing %v anim %d, want 120, facing left and the turn animation 5", ctx.StateNo, ctx.Facing, ctx.Anim)
	}
}

// A guard state keeps SCF_guard whatever is held (char.go:12895-12904): in
// 130, hands off, the fighter still guards; in state 0 it does not.
func TestGuardState_KeepsGuardingWithNothingHeld(t *testing.T) {
	g := newGuardRig(t, map[int]cns.StateDef{}, 0, 100, 130)
	g.step(input.TickInput{})
	if !g.p2().Guarding {
		t.Error("in guard state 130 with nothing held: want Guarding")
	}
	g = newGuardRig(t, map[int]cns.StateDef{}, 0, 100, 0)
	g.step(input.TickInput{})
	if g.p2().Guarding {
		t.Error("in state 0 with nothing held: want no Guarding")
	}
}

// State 140 ends by itself once its animation (3 ticks) is over
// (char.go:12579-12583): the check comes before the tick's Time step, so it
// leaves at the fourth tick, to 0 standing, 11 crouching or 51 in the air.
func TestGuardEnd_State140GoesBackToStandingByItself(t *testing.T) {
	cases := []struct {
		name string
		typ  cns.StateType
		want int
	}{
		{"standing", cns.StateTypeStanding, 0},
		{"crouching", cns.StateTypeCrouching, 11},
		{"in the air", cns.StateTypeAir, 51},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			end := cns.StateDef{Number: 140, Type: c.typ, Anim: 140}
			extra := []cns.StateDef{end, standing(11), standing(51)}
			g := newGuardRig(t, map[int]cns.StateDef{}, 0, 100, 140, extra...)
			g.res.Fighters[match.SideP2].Context.Ctrl = false // state 140 gives none
			for tick := 1; tick <= 3; tick++ {
				g.step(input.TickInput{})
				if no := g.p2().StateNo; no != 140 {
					t.Fatalf("tick %d: state %d, want 140 until its animation is over", tick, no)
				}
			}
			g.step(input.TickInput{})
			if no := g.p2().StateNo; no != c.want {
				t.Errorf("tick 4: state %d, want %d", no, c.want)
			}
		})
	}
}

// The reach of a HitDef is measured to the fighters that HitDef can hit, by
// its own teamside (char.go:14152-14154 reads c.hitdef.affectsTeamside, hit
// detection the same one): teamside 2 makes the HitDef P2's, whose enemy is
// P1, not P2; with affectteam F it hits its own side, P2.
func TestGuardDist_HitDefTeamsideDecidesWhoIsInItsReach(t *testing.T) {
	cases := []struct {
		name  string
		extra map[string]string
		want  bool
	}{
		{"teamside 2 does not reach the enemy", map[string]string{"teamside": "2"}, false},
		{"teamside 2 with affectteam F reaches P2", map[string]string{"teamside": "2", "affectteam": "F"}, true},
		{"teamside 1 with affectteam F does not reach P2", map[string]string{"teamside": "1", "affectteam": "F"}, false},
		{"teamside 1 reaches the enemy", map[string]string{"teamside": "1"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newGuardRig(t, attackerStates(c.extra), 300, 100, 0)
			g.step(input.TickInput{})
			if got := g.inGuardDist(); got != c.want {
				t.Errorf("InGuardDist = %v, want %v", got, c.want)
			}
		})
	}
}

// link sets the links of the fighters a tick handed back, which an expression with a redirection reads through.
func (g *guardRig) link() { g.res.Link() }

// A helper is a getter like a player (char.go:14140-14183 loops over every
// char): its own InGuardDist, and the one the root, parent and helper
// redirections read, follow the attack that reaches it.
func TestGuardDist_HelperInGuardDistanceReadThroughItselfAndTheRedirections(t *testing.T) {
	p2 := map[int]cns.StateDef{
		0: standing(0,
			ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000", "pos": "0, 0"}),
			ctrlWith("VarSet", "1", map[string]string{"var(1)": "helper(5),InGuardDist"})),
		1000: standing(1000),
	}
	g := newGuardRig(t, attackerStates(nil), 300, 100, 0)
	g.programs[match.SideP2].States[0] = p2[0]
	g.programs[match.SideP2].States[1000] = p2[1000]
	g.step(input.TickInput{}) // the helper is spawned, and the attack reaches it and its player
	g.step(input.TickInput{}) // P2 reads the helper's flag of the tick before
	g.link()
	helper := &g.res.Fighters[match.SideP2].Helpers[0]
	if !helper.Context.InGuardDist {
		t.Error("helper 100 ahead of an attack of reach 160: want its InGuardDist")
	}
	if got := g.p2().Vars[1]; got != 1 {
		t.Errorf("helper(5),InGuardDist read by its player = %d, want 1", got)
	}
	for _, redirect := range []string{"root,InGuardDist", "parent,InGuardDist"} {
		v, err := evaluator.Evaluate(redirect, helper.Context)
		if err != nil {
			t.Fatal(err)
		}
		if !v.Bool() {
			t.Errorf("%s read by the helper = false, want true: its player is in guard distance", redirect)
		}
	}
}

// The opponent redirection carries it too: P2 in guard distance reads true
// from P1 through p2,InGuardDist.
func TestGuardDist_ReadThroughTheOpponentRedirection(t *testing.T) {
	g := newGuardRig(t, attackerStates(nil), 300, 100, 0)
	g.step(input.TickInput{})
	g.step(input.TickInput{})
	g.link()
	v, err := evaluator.Evaluate("p2,InGuardDist", g.res.Fighters[match.SideP1].Context)
	if err != nil {
		t.Fatal(err)
	}
	if !v.Bool() {
		t.Error("p2,InGuardDist read by P1 = false, want true")
	}
}

// The guard does not start (char.go:12306, 12548) for a fighter whose control
// is off even though it may guard (state 52 does, char.go:12537), nor with
// nohardcodedkeys asserted (char.go:12304, 12549).
func TestGuardStart_NoGuardWithoutControlOrWithNoHardcodedKeys(t *testing.T) {
	noKeys := ctrlWith("AssertSpecial", "1", map[string]string{"flag": "nohardcodedkeys"})
	cases := []struct {
		name  string
		start int
		extra []cns.StateDef
	}{
		{"state 52 without control", 52, []cns.StateDef{{Number: 52, Type: cns.StateTypeStanding}}},
		{"nohardcodedkeys asserted", 0, []cns.StateDef{standing(0, noKeys)}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newGuardRig(t, attackerStates(nil), 300, 100, c.start, c.extra...)
			g.res.Fighters[match.SideP2].Context.Ctrl = c.start == 0
			g.step(input.TickInput{})
			g.step(holdBack)
			if no := g.p2().StateNo; no != c.start {
				t.Errorf("state %d, want %d: no guard entry", no, c.start)
			}
		})
	}
}

// The engine moves a helper from its player's keys as it does the player, when it has keyctrl and
// the computer does not play it (actionPrepare, v1.0.0, char.go:11740): held back within the
// guard distance, it starts to guard.
func TestGuardStart_AHelperNeedsKeyCtrl(t *testing.T) {
	for _, c := range []struct {
		keyCtrl string
		aiLevel float64
		want    int
	}{{"0", 0, 1000}, {"1", 0, 120}, {"1", 4, 1000}} {
		spawn := ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000", "pos": "0, 0", "keyctrl": c.keyCtrl})
		g := newGuardRig(t, attackerStates(nil), 300, 100, 0, standing(0, spawn), standing(1000))
		g.res.Fighters[match.SideP2].Context.AILevel = c.aiLevel
		g.step(input.TickInput{})
		g.step(holdBack)
		g.step(holdBack)
		if no := g.res.Fighters[match.SideP2].Helpers[0].Context.StateNo; no != c.want {
			t.Errorf("keyctrl %s, computer level %v: helper in state %d, want %d", c.keyCtrl, c.aiLevel, no, c.want)
		}
	}
}

// Every char's basic action is made before any of them acts (v1.0.0, char.go:13385-13387): the
// player, which acts before its helper, reads the crouch its helper goes into this tick
// (devo-vs-athena-cvs of the collection, tick 1293).
func TestBasicActions_ThePlayerSeesThoseOfItsHelperBeforeItActs(t *testing.T) {
	spawn := ctrlWith("Helper", "Time = 0 && !NumHelper(5)", map[string]string{"id": "5", "stateno": "1000", "pos": "0, 0", "keyctrl": "1"})
	see := ctrlWith("VarSet", "1", map[string]string{"v": "3", "value": "helper(5), stateno"})
	g := newGuardRig(t, attackerStates(nil), 300, 100, 0, standing(0, spawn), standing(-2, see), standing(1000))
	g.step(input.TickInput{})
	g.step(input.TickInput{Down: true})
	if got := g.res.Fighters[match.SideP2].Context.Vars[3]; got != 10 {
		t.Errorf("the player read its helper in state %d, want 10", got)
	}
}

// So does a helper that attacks, and acts before an idle enemy whose keys move it (drill-prepared, tick 232).
func TestBasicActions_AHelperSeesThoseOfTheEnemyBeforeItActs(t *testing.T) {
	prog := spawnerProgram(nil)
	helper := prog.States[1000]
	helper.MoveType = cns.MoveTypeAttack
	helper.Controllers = []cns.Controller{ctrlWith("VarSet", "1", map[string]string{"v": "3", "value": "EnemyNear, StateNo"})}
	prog.States[1000] = helper
	state, progs, rts := projMatch(t, prog, 900)
	progs[1].States[20] = cns.StateDef{Number: 20, Type: cns.StateTypeStanding, Ctrl: true}
	last := TickResult{State: *state, Fighters: rts}
	for tick := 1; tick <= 3; tick++ {
		res, err := Tick(last.State, progs, last.Fighters, [2]input.TickInput{1: {Left: tick == 3}}, TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		last = res
	}
	if got := last.Helpers[0][0].Context.Vars[3]; got != 20 || last.State.Fighters[1].StateNo != 20 {
		t.Errorf("the helper read the enemy in state %d, it is in %d, want 20", got, last.State.Fighters[1].StateNo)
	}
}

// A HitDef without guard.dist keeps the reach an AttackDist gave (v1.0.0, char.go:760,
// bytecode.go:10986-10991; lee-rekka-vs-lilith of the collection, tick 627).
func TestGuardDist_AHitDefKeepsTheReachOfAnAttackDist(t *testing.T) {
	states := attackerStates(nil)
	attack := states[300]
	attack.Controllers = append([]cns.Controller{ctrlWith("AttackDist", "1", map[string]string{"value": "50"})}, attack.Controllers...)
	states[300] = attack
	g := newGuardRig(t, states, 300, 100, 0)
	g.step(input.TickInput{})
	if g.inGuardDist() {
		t.Error("100 ahead of an attack whose AttackDist is 50: in guard distance")
	}
}

// Of an AttackDist and a HitDef's guard.dist in one tick, the last to run decides (v1.0.0,
// bytecode.go:10986-10991; drill-prepared, tick 676).
func TestGuardDist_TheLastOfAHitDefAndAnAttackDistDecides(t *testing.T) {
	near := ctrlWith("AttackDist", "1", map[string]string{"value": "50"})
	for _, nearLast := range []bool{false, true} {
		states := attackerStates(map[string]string{"guard.dist": "200"})
		attack := states[300]
		attack.Controllers = append([]cns.Controller{near}, attack.Controllers...)
		if nearLast {
			attack.Controllers = append(attack.Controllers[1:], near)
		}
		states[300] = attack
		g := newGuardRig(t, states, 300, 100, 0)
		g.step(input.TickInput{})
		if g.inGuardDist() == nearLast {
			t.Errorf("AttackDist of 50 last %v: in guard distance %v at 100", nearLast, g.inGuardDist())
		}
	}
}

// Two fighters a hair apart are at one place, 0 from each other, out of a reach with nothing behind
// (v1.0.0, char.go:8993-8997, 13466; luigi-vs-cavendish of the collection, tick 647).
func TestGuardDist_AHairApartIsAtOnePlace(t *testing.T) {
	g := newGuardRig(t, attackerStates(nil), 300, 100, 0)
	attacker := &g.res.Fighters[match.SideP1]
	attacker.Context.MoveType = 'A'
	attacker.Context.SetGuardDist([2]float64{160, 0})
	team := match.TeamState{}
	team.Fighters[0], team.Fighters[1] = g.state.Fighters[0], g.state.Fighters[1]
	var runtimes [match.MaxPlayers]FighterRuntime
	runtimes[0], runtimes[1] = g.res.Fighters[0], g.res.Fighters[1]
	for _, c := range []struct {
		apart float64
		want  bool
	}{{0.00001, false}, {0.01, true}} {
		getter := guardGetter{slot: 1, self: &runtimes[1], side: match.SideP2, x: runtimes[0].Context.Position.X + c.apart}
		if got := inGuardDist(&team, &runtimes, []int{0, 1}, getter); got != c.want {
			t.Errorf("%v ahead: within = %v, want %v", c.apart, got, c.want)
		}
	}
}

// A projectile that is over counts as long as its last animation plays, when it has a hit left
// (v1.0.0, char.go:13680-13741; green-arrow-vs-donovan of the collection, tick 929).
func TestGuardDist_AProjectilePlayingItsLastAnimationCounts(t *testing.T) {
	g := newGuardRig(t, map[int]cns.StateDef{}, 0, projReach-1, 0)
	g.programs[match.SideP1].Animations = append(g.programs[match.SideP1].Animations, air.Animation{Number: 77, Frames: []air.Frame{{Time: 20}}})
	g.programs[match.SideP1].animIndex = nil
	throwProjectile(&g.res.Fighters[match.SideP1], match.SideP1, map[string]string{"attr": "S, SP"})
	proj := &g.res.Fighters[match.SideP1].Projectiles[0]
	proj.Status, proj.Anim, proj.RemoveDone = ProjectileRemoved, 77, true
	g.step(input.TickInput{})
	if !g.inGuardDist() {
		t.Error("out of guard distance, want in it while the projectile's last animation plays")
	}
}

// A fighter on standby is in nobody's guard distance, and one on standby
// reaches nobody (char.go:14123-14126, 14144-14146).
func TestGuardDist_StandbyFightersNeitherReachNorAreReached(t *testing.T) {
	cases := []struct {
		name    string
		standby int
		slot    int
		want    bool
	}{
		{"enemy on standby", 1, 1, false},
		{"enemy beside it", 1, 3, true},
		{"attacker on standby", 0, 1, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := standbyMatch(t, hitProgram(), c.standby)
			tickTeams(t, m, 1, noInput)
			if got := m.Runtimes[c.slot].Context.InGuardDist; got != c.want {
				t.Errorf("slot %d InGuardDist = %v, want %v", c.slot, got, c.want)
			}
		})
	}
}

// Two spaces (char.go:14160-14166): an attacker of 320 reaches 160 in front of
// it; a defender of 640 (localscl 0.5) at x 300 is at 150 in the common space
// (in guard distance, though 300 > 160 in its own numbers), at x 340 it is at 170
// (out of it).
func TestGuardDist_DefenderOf640_IsMeasuredInTheAttackersSpace(t *testing.T) {
	wide, err := evaluator.ParseConstantFilesAt(640, 480)
	if err != nil {
		t.Fatal(err)
	}
	for x, want := range map[float64]bool{300: true, 340: false} {
		g := newGuardRig(t, attackerStates(nil), 300, x, 0)
		g.res.Fighters[match.SideP2].Context.Consts = wide
		g.step(input.TickInput{})
		if got := g.inGuardDist(); got != want {
			t.Errorf("defender of 640 at x %v: InGuardDist = %v, want %v", x, got, want)
		}
	}
}

// A helper without keyctrl guards with the keys of its player (c.cmd, v1.0.0, char.go:11960-11969, 12524-12536; the
// match probe-triggers, tick 794), a pause or not, but not in its first action.
func TestGuarding_AHelperGuardsWithTheKeysOfItsPlayer(t *testing.T) {
	for _, keyCtrl := range []string{"0", "1"} {
		spawn := ctrlWith("Helper", "!NumHelper(5)", map[string]string{"id": "5", "stateno": "1000", "pos": "0, 0", "keyctrl": keyCtrl})
		g := newGuardRig(t, map[int]cns.StateDef{300: standing(300)}, 300, 100, 0, standing(-2, spawn), standing(1000))
		guards := func(p2 input.TickInput) bool {
			g.step(p2)
			return g.res.Fighters[match.SideP2].Helpers[0].Context.Guarding
		}
		if guards(holdBack) {
			t.Errorf("keyctrl %s: it guards in its first action", keyCtrl)
		}
		if !guards(holdBack) {
			t.Errorf("keyctrl %s: it does not guard with back held", keyCtrl)
		}
		if guards(input.TickInput{}) {
			t.Errorf("keyctrl %s: it guards with no key held", keyCtrl)
		}
		g.state.PauseTime = 5
		if !guards(holdBack) {
			t.Errorf("keyctrl %s: it does not guard in a pause", keyCtrl)
		}
	}
}

// A HitDef that is spent measures its reach to the fighters it could hit by its own teamside and affectteam, as an armed one
// does: v1.0.0 tests no attr there (char.go:13450-13452).
func TestGuardDist_ASpentHitDefStillFollowsItsTeamsideAndAffectteam(t *testing.T) {
	cases := []struct {
		name  string
		extra map[string]string
		want  bool
	}{
		{"enemy by default", nil, true},
		{"affectteam F does not reach the enemy", map[string]string{"affectteam": "F"}, false},
		{"teamside 2 does not reach P2", map[string]string{"teamside": "2"}, false},
		{"teamside 2 with affectteam F reaches P2", map[string]string{"teamside": "2", "affectteam": "F"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			extra := map[string]string{"hitonce": "1"}
			for k, v := range c.extra {
				extra[k] = v
			}
			g := newGuardRig(t, attackerStates(extra), 300, 100, 0)
			g.step(input.TickInput{})
			attacker := &g.res.Fighters[match.SideP1]
			attacker.spendHitDef(evaluator.TargetRef{Slot: 1})
			attacker.Context.SpendHitDef()
			if attacker.Context.HitDef.Attr >= 0 {
				t.Fatalf("HitDef attr %d, want it spent", attacker.Context.HitDef.Attr)
			}
			g.step(input.TickInput{})
			if got := g.inGuardDist(); got != c.want {
				t.Errorf("InGuardDist = %v, want %v", got, c.want)
			}
		})
	}
}
