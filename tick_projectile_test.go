package engine

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

var projBox = []air.ClsnBox{{Left: -5, Top: -50, Right: 5, Bottom: 0}}

// casterProgram's state 0 throws, on its first tick, a projectile with
// animation 100 (a hit box), the given extra parameters.
func casterProgram(params map[string]string) FighterProgram {
	p := map[string]string{"projanim": "100", "velocity": "4, 0", "attr": "S, SP", "damage": "40", "offset": "20, 0"}
	for k, v := range params {
		p[k] = v
	}
	states := map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{
		{Type: "Projectile", Triggers: []string{"Time = 0"}, Parameters: p},
	}}}
	return FighterProgram{States: states, Animations: []air.Animation{
		{Number: 0, Frames: []air.Frame{{Time: -1}}},
		{Number: 100, Frames: []air.Frame{{Time: -1, Clsn1: projBox}}},
	}}
}

func projMatch(t *testing.T, caster FighterProgram, defenderX float64) (*match.MatchState, [2]FighterProgram, [2]FighterRuntime) {
	t.Helper()
	p1 := match.FighterState{Side: match.SideP1, Position: match.Position{X: 0}, Facing: match.FacingRight, Health: 1000}
	p2 := match.FighterState{Side: match.SideP2, Position: match.Position{X: defenderX}, Facing: match.FacingLeft, Health: 1000}
	progs := [2]FighterProgram{caster, hurtProgram()}
	r1, err := progs[0].NewRuntime(p1)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := progs[1].NewRuntime(p2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := match.NewMatchState(1, 0, p1, p2)
	if err != nil {
		t.Fatal(err)
	}
	return state, progs, [2]FighterRuntime{r1, r2}
}

func runProj(t *testing.T, state *match.MatchState, progs [2]FighterProgram, rts [2]FighterRuntime, ticks int) (TickResult, []TickResult) {
	t.Helper()
	var all []TickResult
	var res TickResult
	s := *state
	for i := 1; i <= ticks; i++ {
		var err error
		res, err = Tick(s, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: i, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		s, rts = res.State, res.Fighters
		all = append(all, res)
	}
	return res, all
}

// char.go Projectile: spawned at the caster's position plus offset, facing
// its way, moving by velocity each tick.
func TestTick_AProjectileSpawnsAndMoves(t *testing.T) {
	state, progs, rts := projMatch(t, casterProgram(nil), 900)
	_, all := runProj(t, state, progs, rts, 3)
	views := all[2].Projectiles[match.SideP1]
	if len(views) != 1 {
		t.Fatalf("projectiles = %+v, want one", all[2].Projectiles)
	}
	v := views[0]
	if v.Anim != 100 || v.Facing != match.FacingRight || v.Position.X != 20+4*3 {
		t.Errorf("projectile = %+v, want anim 100 facing right at 32 (20, then 4 a tick from the spawn tick on, system.go charUpdate)", v)
	}
}

func TestTick_AProjectileHitsTheOpponentAndIsRemoved(t *testing.T) {
	state, progs, rts := projMatch(t, casterProgram(nil), 60)
	final, _ := runProj(t, state, progs, rts, 20)
	if h := final.State.Fighters[match.SideP2].Health; h != 960 {
		t.Errorf("defender life = %d, want 960 (damage 40)", h)
	}
	if n := len(final.Projectiles[match.SideP1]); n != 0 {
		t.Errorf("projectiles after the hit = %d, want 0 (projhitanim -1)", n)
	}
}

// A Projectile's HitDef numbers are expressions evaluated as the controller
// runs, in its thrower's context (compiled with the HitDef parameters,
// bytecode.go:8631-8650): Sagat (CVS2)'s damage reads its parent's variables.
func TestTick_AProjectileWithExpressionParameters_HitsWithTheirValues(t *testing.T) {
	prog := casterProgram(map[string]string{"damage": "20 + 2 * 10, 5 + 5", "pausetime": "2 + 2, 1 + 10"})
	state, progs, rts := projMatch(t, prog, 60)
	final, _ := runProj(t, state, progs, rts, 20)
	if h := final.State.Fighters[match.SideP2].Health; h != 960 {
		t.Errorf("defender life = %d, want 960 (damage 20 + 2 * 10)", h)
	}
}

func TestTick_AProjectileIsRemovedByItsRemoveTime(t *testing.T) {
	state, progs, rts := projMatch(t, casterProgram(map[string]string{"projremovetime": "3"}), 900)
	_, all := runProj(t, state, progs, rts, 6)
	if n := len(all[1].Projectiles[match.SideP1]); n != 1 {
		t.Errorf("tick 2: %d projectiles, want 1", n)
	}
	if n := len(all[5].Projectiles[match.SideP1]); n != 0 {
		t.Errorf("tick 6: %d projectiles, want 0 after projremovetime 3", n)
	}
}

func TestTick_AProjectileLeavingTheScreenIsRemoved(t *testing.T) {
	state, progs, rts := projMatch(t, casterProgram(map[string]string{"velocity": "100, 0"}), 900)
	final, _ := runProj(t, state, progs, rts, 30)
	if n := len(final.Projectiles[match.SideP1]); n != 0 {
		t.Errorf("%d projectiles after flying off for 30 ticks, want 0", n)
	}
}

// ProjHitTime(id) (char.go projHitTime) is -1 before the projectile with
// that id hits and counts from 0 the tick after; NumProjID counts them.
func TestTick_ProjHitTimeAndNumProjID(t *testing.T) {
	prog := casterProgram(map[string]string{"projid": "1000"})
	zero := prog.States[0]
	zero.Controllers = append(zero.Controllers,
		ctrlWith("VarSet", "1", map[string]string{"var(0)": "ProjHitTime(1000)"}),
		ctrlWith("VarSet", "1", map[string]string{"var(1)": "NumProjID(1000)"}))
	prog.States[0] = zero
	state, progs, rts := projMatch(t, prog, 60)
	_, all := runProj(t, state, progs, rts, 20)
	if v := all[1].Fighters[match.SideP1].Context.Vars[1]; v != 1 {
		t.Errorf("tick 2 NumProjID(1000) = %d, want 1", v)
	}
	// The life goes down on the tick after the hit (char.go:12612-12617).
	hitTick := -1
	for i, r := range all {
		if hitTick < 0 && r.State.Fighters[match.SideP2].Health < 1000 {
			hitTick = i - 1
		}
	}
	if hitTick < 0 {
		t.Fatal("the projectile never hit")
	}
	if v := all[hitTick].Fighters[match.SideP1].Context.Vars[0]; v != -1 {
		t.Errorf("on the hit tick ProjHitTime = %d, want -1 (read before the hit)", v)
	}
	if v := all[hitTick+1].Fighters[match.SideP1].Context.Vars[0]; v != 0 {
		t.Errorf("the tick after ProjHitTime = %d, want 0", v)
	}
	if v := all[hitTick+3].Fighters[match.SideP1].Context.Vars[0]; v != 2 {
		t.Errorf("three ticks after ProjHitTime = %d, want 2", v)
	}
}

// char.go:12194-12198, 14525-14535: a projectile's hit never turns its
// owner (p1facing is for the player's own HitDef) nor adds to its hit count.
func TestTick_AProjectilesHitLeavesItsOwnersFacingAndHitCount(t *testing.T) {
	state, progs, rts := projMatch(t, casterProgram(map[string]string{"p1facing": "-1"}), 60)
	final, _ := runProj(t, state, progs, rts, 20)
	if h := final.State.Fighters[match.SideP2].Health; h != 960 {
		t.Fatalf("defender life = %d, want 960 (the projectile hit)", h)
	}
	p := final.Fighters[match.SideP1].Context
	if p.Facing != match.FacingRight || p.HitCount != 0 {
		t.Errorf("owner facing %v hit count %d, want right, 0", p.Facing, p.HitCount)
	}
}

// char.go:14527-14533: a projectile freezes for pausetime on its hit, one
// tick less for a WinMUGEN character (no mugenversion 1.0 or 1.1); read at
// the end of the hit tick, which already counted one tick down.
func TestTick_AProjectilesHitPauseIsShorterForAWinMugenCharacter(t *testing.T) {
	for _, c := range []struct {
		version [2]uint16
		want    int
	}{{[2]uint16{1, 0}, 4}, {[2]uint16{0, 5}, 3}} {
		caster := casterProgram(map[string]string{"projhits": "2", "pausetime": "5, 5"})
		caster.MugenVersion = c.version
		state, progs, rts := projMatch(t, caster, 60)
		_, all := runProj(t, state, progs, rts, 20)
		got := -1
		for i, res := range all {
			// The life goes down on the tick after the hit (char.go:12612-12617).
			if res.State.Fighters[match.SideP2].Health < 1000 {
				got = all[i-1].Fighters[match.SideP1].Projectiles[0].HitPause
				break
			}
		}
		if got != c.want {
			t.Errorf("mugenversion %v: hit pause = %d, want %d", c.version, got, c.want)
		}
	}
}

// char.go:14531-14532: a guarded projectile freezes for guard.pausetime.
func TestProjectileHitPause_GuardedUsesGuardPauseTime(t *testing.T) {
	params := combat.HitDefParams{PauseTime: [2]int{5, 5}, GuardPauseTime: [2]int{2, 2}}
	if got := projectileHitPause(params, true, [2]int{1, 0}); got != 2 {
		t.Errorf("guarded = %d, want 2", got)
	}
	if got := projectileHitPause(params, false, [2]int{1, 0}); got != 5 {
		t.Errorf("hit = %d, want 5", got)
	}
	if got := projectileHitPause(combat.HitDefParams{}, false, [2]int{0, 5}); got != 0 {
		t.Errorf("WinMUGEN with no pause = %d, want 0, never negative", got)
	}
}

// char.go:2749-2750, 2821-2822: a projectile of a fighter 640 wide (localscl 0.5) goes
// when it is past the screen over its scale by 40 / 0.5 = 80: the screen -160..160
// is -320..320 in its space, so 400 stays and 401 is out.
func TestProjectileOut_ProjectileOf640_UsesItsOwnSpaceForTheScreenAndTheBound(t *testing.T) {
	cfg := TickConfig{}
	screen := [2]float64{-160, 160}
	if projectileOut(Projectile{RemoveTime: -1, Scl: 0.5, EdgeBound: 80, Position: match.Position{X: 399}}, -1, screen, cfg) {
		t.Error("x 399 (past -320..320 by 79): out, want kept")
	}
	if !projectileOut(Projectile{RemoveTime: -1, Scl: 0.5, EdgeBound: 80, Position: match.Position{X: 401}}, -1, screen, cfg) {
		t.Error("x 401 (past by 81): kept, want out")
	}
	if projectileOut(Projectile{RemoveTime: -1, EdgeBound: 40, Position: match.Position{X: 199}}, -1, screen, cfg) {
		t.Error("a projectile of 320 at x 199 (past by 39): out, want kept")
	}
}

// A projectile takes its thrower's size.xscale and size.yscale for its boxes at
// the throw (p.clsnScale = c.clsnScaleLocal(), char.go:7923-7925; used by
// projClsnCheckSingle, char.go:2998-2999).
func TestProjectile_Thrown_ScalesItsBoxesByTheThrowersSizeScales(t *testing.T) {
	consts, err := evaluator.ParseConstantFilesAt(320, 240, strings.NewReader("[Size]\nxscale = 2\nyscale = 3\n"))
	if err != nil {
		t.Fatal(err)
	}
	owner := &FighterRuntime{}
	owner.Context.Consts = consts
	throwProjectile(owner, match.SideP1, map[string]string{"attr": "S, NP"})
	space := owner.Projectiles[0].space()
	if space.XScale != 2 || space.YScale != 3 {
		t.Errorf("projectile scales = %v by %v, want 2 by 3 (its thrower's)", space.XScale, space.YScale)
	}
	plain := &FighterRuntime{}
	throwProjectile(plain, match.SideP1, map[string]string{"attr": "S, NP"})
	if space := plain.Projectiles[0].space(); space.XScale != 1 || space.YScale != 1 {
		t.Errorf("a thrower without constants: scales %v by %v, want 1 by 1", space.XScale, space.YScale)
	}
}

// A projectile's hit makes the one it hit a target of its owner (c.addTarget(getter.id),
// char.go:12159, which does not ask whether the hit is a projectile's): Sagat's
// hit-spark helper waits for `numtarget` after a Tiger Shot (tick 450 of the
// recording, numTarget 1 in the real program).
func TestTick_AProjectilesHitMakesTheDefenderATargetOfItsOwner(t *testing.T) {
	state, progs, rts := projMatch(t, casterProgram(nil), 40)
	_, all := runProj(t, state, progs, rts, 40)
	hit := false
	for _, r := range all {
		if r.Fighters[match.SideP2].Context.GetHit.Active {
			hit = len(r.Fighters[match.SideP1].Context.Targets) > 0
			break
		}
	}
	if !hit {
		t.Error("the owner has no target on the tick its projectile hit")
	}
}

// NumProj counts the projectiles the player has when it is read (the active ones of
// its list, an id of -1 once hit or removed, char.go numProj): at the end of a
// tick that threw one that was removed in the same tick (projremovetime 1) or
// that a hit took off, the count is the list's. Sagat's recording showed 2 where
// the real program had 1 (tick 448) and 2 where it had 0 after the hit (tick 450).
func TestTick_NumProjAtTheEndOfATickIsTheActiveProjectilesOfTheList(t *testing.T) {
	prog := casterProgram(map[string]string{"projremovetime": "1"})
	zero := prog.States[0]
	zero.Controllers[0].Triggers = []string{"1"}
	prog.States[0] = zero
	state, progs, rts := projMatch(t, prog, 40)
	_, all := runProj(t, state, progs, rts, 12)
	for i, r := range all {
		active := 0
		for _, p := range r.Fighters[match.SideP1].Projectiles {
			if p.Status == ProjectileActive {
				active++
			}
		}
		ctx := r.Fighters[match.SideP1].Context
		if ctx.NumProjectiles != active || len(ctx.ProjectileIDs) != active || ctx.ProjectileTotal != len(r.Fighters[match.SideP1].Projectiles) {
			t.Errorf("tick %d: NumProjectiles %d ids %d total %d, the list has %d active of %d", i+1, ctx.NumProjectiles, len(ctx.ProjectileIDs), ctx.ProjectileTotal, active, len(r.Fighters[match.SideP1].Projectiles))
		}
	}
}

// A projectile of postype front, back, left, right, p2 or none starts where
// helperPos puts it (commitProjectile, char.go:7877, 7249-7300), facing its
// thrower's way.
func TestTick_AProjectileOfAnotherPostypeStartsWhereHelperPosPutsIt(t *testing.T) {
	camera := []evaluator.Camera{{Pos: [2]float64{50}, Zoom: 1, GroundLevel: evaluator.DefaultGroundLevel}}
	left, right := camera[0].Left(), camera[0].Left()+evaluator.ScreenWidth
	for _, tc := range []struct {
		postype string
		x       float64
	}{
		{"back", left + 20}, {"front", right + 20}, {"left", left + 20}, {"right", right + 20}, {"p2", 900 + 20*-1}, {"none", 20},
	} {
		prog := spawnerProgram(nil)
		prog.States[0] = cns.StateDef{Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{
			ctrlWith("Projectile", "Time = 0", map[string]string{"projid": "1", "projanim": "101", "postype": tc.postype, "offset": "20, -30", "velocity": "0, 0", "projremovetime": "-1", "projedgebound": "1000"}),
		}}
		state, progs, rts := projMatch(t, prog, 900)
		all := runProjWith(t, state, progs, rts, camera, nil)
		ps := all[0].Projectiles[match.SideP1]
		if len(ps) != 1 || ps[0].Position.X != tc.x || ps[0].Position.Y != 30 {
			t.Errorf("%s: projectiles %+v, want one at %v,30", tc.postype, ps, tc.x)
		}
	}
}

// A Projectile reads its parameters in the order Ikemen GO's compiler writes them
// (compiler_functions.go:2404-2560): velocity, then the HitDef block (damage), then offset, then
// projanim, whatever order they are written in; each Random draws in that order.
func TestTick_AProjectilesParametersDrawInTheCompilersOrder(t *testing.T) {
	prog := casterProgram(map[string]string{
		"projanim": "100 + random%1", "offset": "random%1000, 0", "velocity": "random%1000, 0", "damage": "random%1000", "projremovetime": "-1",
	})
	state, progs, rts := projMatch(t, prog, 900)
	state.RandSeed = 12345
	_, all := runProj(t, state, progs, rts, 1)
	var draws [4]int
	seed := int32(12345)
	for i := range draws {
		w := seed / 127773
		seed = (seed-w*127773)*16807 - w*2836
		if seed <= 0 {
			seed += 2147483647
		}
		draws[i] = int(seed / (2147483647/1000 + 1))
	}
	ps := all[0].Projectiles[match.SideP1]
	if len(ps) != 1 {
		t.Fatalf("%d projectiles, want 1", len(ps))
	}
	if got := ps[0].Velocity[0]; got != float64(draws[0]) {
		t.Errorf("velocity x = %v, want the first draw %d", got, draws[0])
	}
	if got := ps[0].HitDef.Parameters["damage"]; got != strconv.Itoa(draws[1]) {
		t.Errorf("damage = %q, want the second draw %d", got, draws[1])
	}
}

// char.go:2816-2831: a projectile goes past the view by its projedgebound, past its remove time, at the end of
// its animation with a projremovetime of -2, or above projheightbound when it moves up.
func TestTick_AProjectileStaysWithinItsBounds(t *testing.T) {
	camera := evaluator.Camera{Zoom: 1, GroundLevel: 220} // the view is -160 to 160
	for _, c := range []struct {
		name   string
		params map[string]string
		last   int // the last tick of 40 it is seen in
	}{
		// It starts at 20 and moves 24 a tick from the first: 212 on tick 8.
		{"by default 40 past the view", map[string]string{"velocity": "24, 0"}, 8},
		{"100 past the view", map[string]string{"velocity": "24, 0", "projedgebound": "100"}, 11},
		{"by default 240 above the ground", map[string]string{"velocity": "0, -50"}, 5},
		{"100 above the ground", map[string]string{"velocity": "0, -50", "projheightbound": "-100, 1"}, 3},
		{"never above it while it stays there", map[string]string{"velocity": "0, 0", "offset": "20, -300"}, 40},
	} {
		state, progs, rts := projMatch(t, casterProgram(c.params), 900)
		s, last := *state, 0
		for i := 1; i <= 40; i++ {
			res, err := Tick(s, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Camera: camera, Tick: i, ComboWindow: 60})
			if err != nil {
				t.Fatal(err)
			}
			s, rts = res.State, res.Fighters
			if len(res.Projectiles[match.SideP1]) > 0 {
				last = i
			}
		}
		if last != c.last {
			t.Errorf("%s: last seen on tick %d, want %d", c.name, last, c.last)
		}
	}
}

// char.go:2791-2802, 8900-8909: a projectile with supermovetime goes on through a SuperPause, one without stands.
func TestTick_AProjectileWithSuperMoveTimeMovesInASuperPause(t *testing.T) {
	for _, c := range []struct {
		time  string
		moved float64
	}{{"", 0}, {"2", 8}, {"-1", 16}} {
		params := map[string]string{}
		if c.time != "" {
			params["supermovetime"] = c.time
		}
		state, progs, rts := projMatch(t, casterProgram(params), 900)
		first, _ := runProj(t, state, progs, rts, 1)
		s := first.State
		s.SuperTime = 100
		from := first.Fighters[0].Projectiles[0].Position.X
		res, _ := runProj(t, &s, progs, first.Fighters, 4)
		if got := res.Fighters[0].Projectiles[0].Position.X - from; got != c.moved {
			t.Errorf("supermovetime %q: moved %v in 4 ticks of a super pause, want %v", c.time, got, c.moved)
		}
	}
}

// char.go:2901, 3227-3231: a projectile that goes on after a hit stands one tick more than its hit pause.
func TestTick_AProjectileStandsATickAfterItsHitPause(t *testing.T) {
	state, progs, rts := projMatch(t, casterProgram(map[string]string{"projhits": "3", "projmisstime": "50", "velocity": "1, 0", "pausetime": "2, 2"}), 25)
	_, all := runProj(t, state, progs, rts, 6)
	var xs []float64
	for _, res := range all {
		xs = append(xs, res.Fighters[0].Projectiles[0].Position.X)
	}
	want := []float64{21, 21, 21, 22, 23, 24}
	if !slices.Equal(xs, want) {
		t.Errorf("x over the ticks %v, want %v (a hit on the first tick, its pause of 2, then one more)", xs, want)
	}
}

// char.go:12713-12715, 14529-14536: the time of a projectile's contact counts the actions of its player. The tick after
// it hits, the player reads 0, and the helper that acts after the player reads 1 through root: Ash's helper makes
// another one at 1.
func TestTick_AHelperReadsTheContactOfAProjectileOnceItsPlayerHasActed(t *testing.T) {
	note := func(trigger, v string) cns.Controller {
		return cns.Controller{Type: "VarAdd", Triggers: []string{trigger}, Parameters: map[string]string{v: "1"}}
	}
	prog := casterProgram(nil)
	for number, state := range prog.States {
		state.Controllers = append(slices.Clone(state.Controllers), note("ProjHitTime(0) = 0", "var(50)"),
			cns.Controller{Type: "Helper", Triggers: []string{"!NumHelper(9)"}, Parameters: map[string]string{"id": "9", "stateno": "1009"}})
		prog.States[number] = state
	}
	prog.States[1009] = standing(1009, note("root,ProjHitTime(0) = 0", "var(0)"), note("root,ProjHitTime(0) = 1", "var(1)"))
	state, progs, rts := projMatch(t, prog, 40)
	res, all := runProj(t, state, progs, rts, 30)
	hits := 0
	for _, r := range all {
		if r.Fighters[1].Context.GetHit.Active {
			hits++
		}
	}
	root := res.Fighters[0]
	if hits == 0 || root.Context.Vars[50] == 0 {
		t.Fatalf("hits %d, the player read 0 %d times", hits, root.Context.Vars[50])
	}
	if h := root.Helpers[0].Context; h.Vars[0] != 0 || h.Vars[1] == 0 {
		t.Errorf("the helper read 0 %d times and 1 %d times, want 0 and some", h.Vars[0], h.Vars[1])
	}
}

// projstagebound is counted from where the camera's view can go, not from the stage's leftbound
// and rightbound (v1.0.0, char.go:2595-2596): eko-vs-ruby of the collection finds the wall with it.
func TestProjectileOut_TheStageBoundIsCountedFromTheViewsLimits(t *testing.T) {
	cfg := TickConfig{Bounds: testBounds(), ViewLimits: [2]float64{-150, 150}}
	screen := [2]float64{-160, 160}
	right := Projectile{RemoveTime: -1, EdgeBound: 9999, StageBound: 10, Facing: match.FacingRight, Velocity: [2]float64{5, 0}}
	for _, c := range []struct {
		x    float64
		face match.Facing
		want bool
	}{{160, match.FacingRight, false}, {161, match.FacingRight, true}, {-161, match.FacingRight, false}, {-161, match.FacingLeft, true}} {
		p := right
		p.Position.X, p.Facing = c.x, c.face
		if got := projectileOut(p, -1, screen, cfg); got != c.want {
			t.Errorf("at %v facing %v: out = %v, want %v", c.x, c.face, got, c.want)
		}
	}
}

// A projectile keeps the attack multiplier its thrower had as it threw it: an AttackMulSet
// that runs while it flies changes nothing for it (v1.0.0, char.go:2513; match
// link-young-moves-2, tick 803).
func TestTick_AProjectileKeepsTheAttackMultiplierOfItsThrow(t *testing.T) {
	prog := casterProgram(nil)
	stand := prog.States[0]
	stand.Controllers = append([]cns.Controller{
		{Type: "AttackMulSet", Triggers: []string{"Time = 0"}, Parameters: map[string]string{"value": "0.5"}},
	}, stand.Controllers...)
	stand.Controllers = append(stand.Controllers,
		cns.Controller{Type: "AttackMulSet", Triggers: []string{"Time = 1"}, Parameters: map[string]string{"value": "2"}})
	prog.States[0] = stand
	state, progs, rts := projMatch(t, prog, 60)
	final, _ := runProj(t, state, progs, rts, 20)
	if h := final.State.Fighters[match.SideP2].Health; h != 980 {
		t.Errorf("defender life = %d, want 980 (damage 40 times 0.5)", h)
	}
}
