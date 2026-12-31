package engine

import (
	"math"

	"github.com/openkakutou/engine/v2/match"
)

// hits is the sixth step of a tick: the projectiles move, the blows land, and the hit pauses they give run.
func (r *tickRun) hits() error {
	r.readyHits()
	if err := r.landHits(); err != nil {
		return err
	}
	r.holdHitPauses()
	return nil
}

// readyHits reads what the camera follows, clears the flags of the hits and moves the projectiles.
func (r *tickRun) readyHits() {
	state, programs, runtimes, live := r.state, r.programs, r.runtimes, r.live
	// What the camera follows is read before the hits (track, char.go:12815-12873, in charUpdate).
	if r.cfg.FollowCamera != nil {
		r.targets = cameraTargets(runtimes, live)
	}
	for _, i := range live {
		runtimes[i].gotHitTick = false // char.go:14963-14968
		for h := range runtimes[i].Helpers {
			runtimes[i].Helpers[h].gotHitTick = false
		}
	}
	// A pause holds the projectiles without move time left for it, which still hit and
	// trade: their collisions read no pause (globalCollision, system.go:2726-2734).
	for _, i := range live {
		updateProjectiles(state, &runtimes[i], programs[i], r.screen, r.cfg)
	}
	setGuardDist(state, runtimes, live)
	tradeProjectiles(programs, runtimes, live)
}

// landHits resolves the blows of the fighters and of their projectiles.
func (r *tickRun) landHits() error {
	tickWork.phase.begin()
	if err := tickWork.phase.hits(); err != nil {
		return err
	}
	return tickWork.phase.projectileHits()
}

// holdHitPauses frees the fighters that were hit, and counts the hit pauses down.
func (r *tickRun) holdHitPauses() {
	runtimes, live := r.runtimes, r.live
	// A fighter that is hit has no hit pause, in a trade either, whichever
	// hit landed first (char.go:13141, 14346).
	for _, i := range live {
		dropHitPauseOfTheHit(&runtimes[i])
		for h := range runtimes[i].Helpers {
			dropHitPauseOfTheHit(&runtimes[i].Helpers[h].FighterRuntime)
		}
	}
	countDownHitPauses(runtimes, live)
}

// guardGetter is who an attack's guard distance is measured to: a player
// (slot, its standby read from the match) or one of its helpers (slot -1).
type guardGetter struct {
	slot int
	self *FighterRuntime
	side match.Side
	x    float64
}

// inGuardDist reports that an attack is within guard distance of the getter,
// a player or a helper (char.go:14140-14183 runs for each of them): a fighter
// or helper attacking (its HitDef's guard.dist, the size.attack.dist.width
// constants without one) or a projectile, whose HitDef can hit the getter. A
// getter on standby is in nobody's; neither is one an attacker on standby
// reaches. Ikemen GO decides it in hit detection for the next tick
// (char.go:14152-14188, 14426-14450; reset at 12768).
// shortcut: the y and z guard distances are not checked.
func inGuardDist(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, live []int, getter guardGetter) bool {
	if getter.slot >= 0 && state.IsStandby(getter.slot) {
		return false
	}
	// The distance is the attacker's, in its own space (char.go:14160, 14421).
	getterScl := getter.self.Context.Scl()
	distance := func(from match.Position, fromScl float64, facing match.Facing) float64 {
		gap := match.ToCommon(getter.x, getterScl) - match.ToCommon(from.X, fromScl)
		return match.FromCommon(gap, fromScl) * facingSign(facing)
	}
	within := func(d float64, dist [2]float64) bool { return d < dist[0] && d > -dist[1] }
	attacks := func(rt *FighterRuntime) bool {
		if rt == getter.self || rt.Context.MoveType != 'A' {
			return false
		}
		// Whom the HitDef can hit follows its own teamside (char.go:14152).
		hitSide := rt.Context.Side
		if rt.HitDef.Type != "" {
			hitSide = rt.HitDefSide
		}
		if !affectsSide(rt.HitDef, hitSide, getter.side) {
			return false
		}
		d := distance(rt.Context.Position, rt.Context.Scl(), rt.Context.Facing)
		// Two fighters at one place are 0 apart, which no reach takes in when it has nothing
		// behind (distX, v1.0.0, char.go:8993-8997, 13466).
		if math.Abs(d) < samePlace {
			d = 0
		}
		return within(d, rt.Context.HitDefGuardDist)
	}
	for _, i := range live {
		if !state.IsStandby(i) && attacks(&runtimes[i]) {
			return true
		}
		for h := range runtimes[i].Helpers {
			if attacks(&runtimes[i].Helpers[h].FighterRuntime) {
				return true
			}
		}
		for p := range runtimes[i].Projectiles {
			proj := &runtimes[i].Projectiles[p]
			// One that is over but has hits left counts while its last animation plays, as it can
			// hit (v1.0.0, char.go:13680-13741).
			if proj.Hits <= 0 {
				continue
			}
			// A player's own projectile of its own teamside does not count
			// (char.go:14409-14412).
			if i == getter.slot && proj.Side == getter.side {
				continue
			}
			if affectsTeam(proj.AffectTeam, proj.Side, getter.side) && within(distance(proj.Position, proj.LocalScl(), proj.Facing), proj.GuardDist) {
				return true
			}
		}
	}
	return false
}

// setGuardDist is the guard distance flag of the last hit detection of every
// player and helper.
func setGuardDist(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	for _, i := range live {
		rt := &runtimes[i]
		rt.Context.InGuardDist = inGuardDist(state, runtimes, live, guardGetter{slot: i, self: rt, side: rt.Context.Side, x: rt.Context.Position.X})
		for h := range rt.Helpers {
			helper := &rt.Helpers[h].FighterRuntime
			helper.Context.InGuardDist = inGuardDist(state, runtimes, live, guardGetter{slot: -1, self: helper, side: helper.Context.Side, x: helper.Context.Position.X})
		}
	}
}

// dropHitPauseOfTheHit takes the hit pause off a char hit in the tick.
func dropHitPauseOfTheHit(rt *FighterRuntime) {
	if !rt.gotHit {
		return
	}
	rt.gotHit, rt.HitPause = false, 0
	// (v1.0.0, char.go:12627-12630)
	ctx := &rt.Context
	if ctx.StateType == 'L' && ctx.Position.Y == 0 && ctx.GetHit.Yvel != 0 {
		rt.downHitOffset = true
	}
}

// countDownHitPauses takes a tick off the hit pause of every player and helper
// no pause holds, once everyone has acted and the hits are resolved (Char.tick,
// char.go:13211-13213): all the turns of a tick read the same value.
func countDownHitPauses(runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	for _, i := range live {
		countDownHitPause(&runtimes[i])
		for h := range runtimes[i].Helpers {
			countDownHitPause(&runtimes[i].Helpers[h].FighterRuntime)
		}
	}
}

func countDownHitPause(rt *FighterRuntime) {
	if rt.HitPause > 0 && !rt.heldByPause {
		rt.HitPause--
		if rt.HitPause == 0 && rt.Context.HitStateChange != 0 {
			// The counters a change of state carried are zeroed now (v1.0.0, char.go:12643-12655).
			rt.Context.ResetCounters()
		}
	}
	rt.Context.HitPauseTime = rt.HitPause
}
