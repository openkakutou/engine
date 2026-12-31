package engine

import (
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/hitdetect"
	"github.com/openkakutou/engine/v2/match"
	"maps"
	"math"
)

// ProjectileStatus is a projectile's life stage, Ikemen GO's ProjActive,
// ProjHit and ProjRem.
type ProjectileStatus int

const (
	ProjectileActive ProjectileStatus = iota
	ProjectileHit
	ProjectileRemoved
	// ProjectileCancelled is Ikemen GO's ProjCancel: out of hits in trades
	// with other projectiles.
	ProjectileCancelled
)

// Projectile is a fighter's live projectile (Ikemen GO Projectile,
// char.go:2719-2937): where it is, which animation it plays, and the HitDef
// it lands. Velocities are in the content's units (x forward, y down).
type Projectile struct {
	ID       int
	Anim     int
	AnimTime int
	Position match.Position
	Facing   match.Facing
	Status   ProjectileStatus
	// ThrownFacing is its thrower's facing as it threw it, the way its remove velocity goes
	// (removefacing, v1.0.0, char.go:2655).
	ThrownFacing match.Facing
	// RemoveDone is set once a hit or removed projectile has switched to its
	// hit or remove animation and velocity.
	RemoveDone                   bool
	RemoveTime                   int
	HitAnim, RemAnim, CancelAnim int
	// Hits and Priority are what is left of projhits and projpriority for
	// trades with other projectiles.
	Hits, Priority int
	// Written are the numbers above as they were written, and how long it has lived: only ProjVar reads them.
	Written WrittenProjectile
	// EdgeBound, StageBound and HeightBound are how far it flies (see
	// evaluator.ProjectileSpawn), PauseMoveTime and SuperMoveTime what is left of its
	// moves through a pause.
	EdgeBound, StageBound        int
	HeightBound                  [2]int
	PauseMoveTime, SuperMoveTime int
	// held is a pause holding it this tick (pauseBool) and stopped the tick after a hit
	// pause, in which it does not move yet (freezeflag, char.go:2901, 3227-3231).
	held, stopped bool
	// MissTime is projmisstime; missLeft counts down the ticks after a hit
	// it cannot hit; HitPause is its own freeze after landing a hit.
	MissTime, missLeft, HitPause int
	// KeepsOnHit is projremove 0.
	KeepsOnHit                      bool
	Velocity, Accel, VelMul, RemVel [2]float64
	HitDef                          cns.Controller
	// HitDefIkemen is that the states that threw it are an Ikemen GO character's: its HitDef is read with that version
	// (Context.HitDefIkemen), not with the one its thrower runs as it lands.
	HitDefIkemen bool
	// AttackMuls are its thrower's attack multipliers as it threw it (parentAttackMul,
	// v1.0.0, char.go:2513).
	AttackMuls evaluator.AttackMuls
	// Side is the projectile's teamside, its thrower's unless the Projectile
	// gave one.
	Side match.Side
	// GuardDist is the projectile's guard.dist x reach and AffectTeam its
	// HitDef's affectteam, both read once as it is thrown for the guard
	// distance of the fighters (char.go:14426-14450).
	GuardDist  [2]float64
	AffectTeam int
	contact    bool
	// juggleSpent is that a hit has taken its air.juggle, which costs nothing from then
	// on (hitdef.air_juggle = 0, char.go:3200).
	juggleSpent bool
	// Scl is the localscl the projectile is written in, its thrower's when it was
	// thrown (char.go:2719-2723); 0, from a literal, reads 1. A consumer draws it
	// with this ratio, which is on the projectile it already reads.
	Scl float64
	// XScale and YScale are the thrower's size.xscale and size.yscale at the
	// throw, which scale its Clsn boxes (char.go:7923-7925); 0, from a literal,
	// reads 1.
	XScale, YScale float64
	// Scale is the size the projectile is drawn at on top of its ratio: its
	// projscale, times the thrower's size.xscale and size.yscale when the
	// thrower has size.proj.doscale (char.go:3283-3291, 7915-7919); 0, from a
	// literal, reads 1.
	Scale [2]float64
	// Angle is projangle, in degrees: how far the sprite is turned, the other way when it faces left.
	Angle float64
	// SprPriority is projsprpriority, 3 by default, and LayerNo projlayerno
	// (-1, 0 or 1), the thrower's layer by default: the order the game draws it
	// in (char.go:2739-2745, 3328).
	SprPriority, LayerNo int
	// Shadow is projshadow, black meaning none, and Reflection projreflection: below 0
	// (the default) a reflection when it has a shadow, 0 never, above 0 always
	// (char.go:3352-3385). The shadow's alpha is the stage's: none comes with it.
	Shadow     [3]int
	Reflection int
}

// WrittenProjectile is what ProjVar reads of a projectile that nothing else does.
type WrittenProjectile struct {
	// Hits is the projhits it was thrown with (totalhits, v1.0.0, char.go:7619), Priority its projpriority, the points
	// it lost in trades not taken off.
	Hits, Priority int
	// Time is the ticks it has lived, those a pause or a hit pause held it left out (char.go:2848).
	Time int
}

// HasShadow is whether the projectile casts a shadow: its projshadow is not black.
func (p *Projectile) HasShadow() bool { return p.Shadow != [3]int{} }

// HasReflection is whether the projectile has a reflection (char.go:3371).
func (p *Projectile) HasReflection() bool {
	return p.Reflection > 0 || (p.Reflection < 0 && p.HasShadow())
}

// DrawScale is the size to draw the projectile's sprite at along x and y: its
// ratio (LocalScl) times Scale. A consumer that drew it at LocalScl alone
// draws at 1 what projscale makes bigger or smaller.
func (p *Projectile) DrawScale() [2]float64 {
	scl := p.LocalScl()
	return [2]float64{scl * orOne(p.Scale[0]), scl * orOne(p.Scale[1])}
}

// space is what brings the projectile's place and boxes to the common space.
func (p *Projectile) space() hitdetect.Space {
	scl := p.LocalScl()
	return hitdetect.Space{Pos: scl, Anim: scl, XScale: orOne(p.XScale), YScale: orOne(p.YScale)}
}

func orOne(v float64) float64 {
	if v == 0 {
		return 1
	}
	return v
}

// LocalScl is Scl, 1 when unset: the ratio a consumer draws it with.
func (p *Projectile) LocalScl() float64 {
	if p.Scl == 0 {
		return 1
	}
	return p.Scl
}

// spawnProjectiles turns the Projectile controllers the thrower (the player
// or one of its helpers, rt being its player) ran this tick into the player's projectiles, those it ran for another fighter
// too, which it finds through rt's hooks as the turn left them: a helper the turn made is not in its player's list yet.
// The ModifyProjectile controllers it ran change the live projectiles between the throws, in the order they ran.
func spawnProjectiles(thrower *evaluator.Context, rt *FighterRuntime, runtimes *[match.MaxPlayers]FighterRuntime) {
	throwProjectiles(thrower, rt, runtimes)
	for _, ref := range thrower.ThrowsFor {
		other := rt.hooks.fighterOf(runtimes, ref)
		if other != nil {
			throwProjectiles(&other.Context, &runtimes[ref.Slot], runtimes)
		}
	}
	thrower.ThrowsFor = nil
}

// throwProjectiles makes the projectiles of the controllers the thrower ran, for the player rt, and clears them.
func throwProjectiles(thrower *evaluator.Context, rt *FighterRuntime, runtimes *[match.MaxPlayers]FighterRuntime) {
	forEachThrow(thrower, func(s *evaluator.ProjectileSpawn) {
		rt.Projectiles = append(rt.Projectiles, thrownProjectile(s, thrower))
	}, func(change *evaluator.ProjectileChange) {
		changeProjectiles(change, thrower.Scl(), changedPlayer(change, rt, runtimes))
	})
	thrower.NewProjectiles, thrower.ProjectileChanges = nil, nil
}

// forEachThrow goes through the Projectile and the ModifyProjectile controllers the thrower ran, in the order they ran.
func forEachThrow(thrower *evaluator.Context, throw func(*evaluator.ProjectileSpawn), modify func(*evaluator.ProjectileChange)) {
	changes := thrower.ProjectileChanges
	for i := range thrower.NewProjectiles {
		for len(changes) > 0 && changes[0].Thrown == i {
			modify(&changes[0])
			changes = changes[1:]
		}
		throw(&thrower.NewProjectiles[i])
	}
	for i := range changes {
		modify(&changes[i])
	}
}

// thrownProjectile is the projectile of a Projectile controller, at the thrower's position as the controller ran plus
// offset, facing its way then, or from where postype puts it (commitProjectile, helperPos).
func thrownProjectile(s *evaluator.ProjectileSpawn, thrower *evaluator.Context) Projectile {
	pos, facing := spawnPlace(s.PosType, s.Offset, s.From, s.FromFacing, s.P2From, s.ScreenLeft, s.ScreenRight, thrower.Scl(), true)
	hitDef := cns.Controller{Type: "HitDef", Parameters: s.HitDef}
	_, xscale, yscale := thrower.ClsnScale()
	scale := s.Scale
	if thrower.Consts.Lookup("size.proj.doscale").Int() != 0 {
		scale = [2]float64{scale[0] * xscale, scale[1] * yscale}
	}
	thrown := Projectile{
		ID: s.ID, Anim: s.Anim, Position: pos, Facing: facing, ThrownFacing: s.FromFacing,
		RemoveTime: s.RemoveTime, HitAnim: s.HitAnim, RemAnim: s.RemAnim, CancelAnim: s.CancelAnim,
		EdgeBound: s.EdgeBound, StageBound: s.StageBound, HeightBound: s.HeightBound,
		PauseMoveTime: s.PauseMoveTime, SuperMoveTime: s.SuperMoveTime,
		Hits: s.Hits, Priority: s.Priority, MissTime: s.MissTime, KeepsOnHit: s.KeepsOnHit,
		Written:  WrittenProjectile{Hits: s.Hits, Priority: s.Priority},
		Velocity: s.Velocity, Accel: s.Accel, VelMul: s.VelMul, RemVel: s.RemVel,
		HitDef: hitDef, HitDefIkemen: s.HitDefIkemen, AttackMuls: s.AttackMuls, Side: s.TeamSide, GuardDist: projGuardDist(hitDef, thrower), AffectTeam: affectTeam(hitDef),
		Scl: thrower.Scl(), XScale: xscale, YScale: yscale, Scale: scale, Angle: s.Angle, SprPriority: s.SprPriority, LayerNo: s.LayerNo, Shadow: s.Shadow, Reflection: s.Reflection,
	}
	thrown.faceItsWay()
	return thrown
}

// changedPlayer is the player whose projectiles change is for, own being the one of who ran it.
func changedPlayer(change *evaluator.ProjectileChange, own *FighterRuntime, runtimes *[match.MaxPlayers]FighterRuntime) *FighterRuntime {
	if change.Slot < 0 {
		return own
	}
	return &runtimes[change.Slot]
}

// changeProjectiles gives the active projectiles of the player that change names the values it
// writes, brought from the localscl scl of who wrote them to the player's (getMultipleProjs,
// v1.0.0, char.go:7664; modifyProjectile.Run, bytecode.go).
func changeProjectiles(change *evaluator.ProjectileChange, scl float64, rt *FighterRuntime) {
	matches := 0
	for i := range rt.Projectiles {
		p := &rt.Projectiles[i]
		if p.Status != ProjectileActive || (change.ID >= 0 && p.ID != change.ID) {
			continue
		}
		if change.Index < 0 || matches == change.Index {
			p.take(change, scl/rt.Context.Scl(), &rt.Context)
		}
		matches++
	}
}

// take gives p the values change writes, those that are lengths times ratio.
func (p *Projectile) take(change *evaluator.ProjectileChange, ratio float64, thrower *evaluator.Context) {
	v := &change.Values
	scaled := func(pair [2]float64) [2]float64 { return [2]float64{pair[0] * ratio, pair[1] * ratio} }
	length := func(n int) int { return int(float64(n) * ratio) }
	for name := range change.Written {
		switch name {
		case "projid":
			p.ID = v.ID
		case "projremove":
			p.KeepsOnHit = v.KeepsOnHit
		case "projremovetime":
			p.RemoveTime = v.RemoveTime
		case "projshadow":
			p.Shadow = v.Shadow
		case "projreflection":
			p.Reflection = v.Reflection
		case "projmisstime":
			p.MissTime = v.MissTime
		case "projhits":
			p.Hits = v.Hits
		case "projpriority":
			p.Priority, p.Written.Priority = v.Priority, v.Priority
		case "projhitanim":
			p.HitAnim = v.HitAnim
		case "projremanim":
			p.RemAnim = max(v.RemAnim, -2)
		case "projcancelanim":
			p.CancelAnim = v.CancelAnim
		case "velocity":
			p.Velocity = scaled(v.Velocity)
		case "velmul":
			p.VelMul = v.VelMul
		case "remvelocity":
			p.RemVel = scaled(v.RemVel)
		case "accel":
			p.Accel = scaled(v.Accel)
		case "projscale":
			p.Scale = v.Scale
		case "projangle":
			p.Angle = v.Angle
		case "projsprpriority":
			p.SprPriority = v.SprPriority
		case "projlayerno":
			p.LayerNo = v.LayerNo
		case "projstagebound":
			p.StageBound = length(v.StageBound)
		case "projedgebound":
			p.EdgeBound = length(v.EdgeBound)
		case "projheightbound":
			p.HeightBound = [2]int{length(v.HeightBound[0]), length(v.HeightBound[1])}
		case "projanim":
			if p.Anim != v.Anim {
				p.Anim, p.AnimTime = v.Anim, 0
			}
		case "supermovetime":
			p.SuperMoveTime = v.SuperMoveTime
		case "pausemovetime":
			p.PauseMoveTime = v.PauseMoveTime
		case "teamside":
			p.Side = v.TeamSide
		}
	}
	if len(v.HitDef) == 0 {
		return
	}
	hitDef := maps.Clone(p.HitDef.Parameters)
	maps.Copy(hitDef, v.HitDef)
	p.HitDef = cns.Controller{Type: p.HitDef.Type, Parameters: hitDef}
	p.GuardDist, p.AffectTeam = projGuardDist(p.HitDef, thrower), affectTeam(p.HitDef)
}

// updateProjectiles is Ikemen GO's Projectile.update (char.go:2804-2930):
// an active projectile past its remove time or its bounds is removed; a hit
// or removed one switches to its hit or remove animation (none: it goes at
// once) and its remove velocity, and goes when that animation ends; then
// every projectile moves and its velocity takes its acceleration. One a pause holds
// (pausedFor) or in a hit pause stands, whatever its status.
// shortcut: the depth bound is not read.
func updateProjectiles(state *match.TeamState, rt *FighterRuntime, prog FighterProgram, screen [2]float64, cfg TickConfig) {
	if len(rt.Projectiles) == 0 {
		return
	}
	anims := prog.animationTable()
	kept := rt.Projectiles[:0]
	for _, p := range rt.Projectiles {
		p.held = projectileHeld(state, &p)
		if p.held || p.HitPause > 0 {
			kept = append(kept, p)
			continue
		}
		if p.Status == ProjectileActive && projectileOut(p, animationLength(anims[p.Anim]), screen, cfg) {
			p.Status = ProjectileRemoved
		}
		if p.Status != ProjectileActive && !p.RemoveDone {
			next := p.RemAnim
			switch p.Status {
			case ProjectileHit:
				next = p.HitAnim
			case ProjectileCancelled:
				next = p.CancelAnim
			}
			if next == -1 {
				continue
			}
			if _, ok := anims[next]; ok && next != p.Anim {
				p.Anim, p.AnimTime = next, 0
			}
			p.RemoveDone = true
			p.Velocity, p.Accel, p.VelMul = p.RemVel, [2]float64{}, [2]float64{1, 1}
			if p.Facing != p.ThrownFacing {
				p.Velocity[0] = -p.Velocity[0]
			}
		}
		if p.Status != ProjectileActive {
			length := animationLength(anims[p.Anim])
			if length <= 0 || p.AnimTime >= length {
				continue
			}
		}
		if p.stopped {
			kept = append(kept, p)
			continue
		}
		p.Position.X = match.Float32(p.Position.X + p.Velocity[0]*facingSign(p.Facing))
		p.Position.Y = match.Float32(p.Position.Y - p.Velocity[1])
		for i := range p.Velocity {
			p.Velocity[i] = (p.Velocity[i] + p.Accel[i]) * p.VelMul[i]
		}
		p.faceItsWay()
		kept = append(kept, p)
	}
	rt.Projectiles = kept
}

// faceItsWay turns a projectile that flies backward: it faces the way it goes, as it is thrown
// (commitProjectile, v1.0.0, char.go:7638-7643; match ramlethal-ex-moves-4, tick 516) and after
// each move (char.go:2696-2700).
func (p *Projectile) faceItsWay() {
	if p.Velocity[0] >= 0 {
		return
	}
	p.Facing = p.Facing.Opposite()
	p.Velocity[0], p.Accel[0] = -p.Velocity[0], -p.Accel[0]
}

// projectileHeld reports a projectile the running pause holds: one without move time left
// for it, below -1 as well (pauseStatus, char.go:2791-2802).
func projectileHeld(state *match.TeamState, p *Projectile) bool {
	if state.SuperTime > 0 {
		return p.SuperMoveTime == 0 || p.SuperMoveTime < -1
	}
	if state.PauseTime > 0 {
		return p.PauseMoveTime == 0 || p.PauseMoveTime < -1
	}
	return false
}

// projectileOut reports a projectile past its remove time (its animation's end, for one of
// -2 or less, length being the animation's), the view or, moving outward, the stage or its
// height bounds (char.go:2816-2831). The screen and the stage are in the common space over
// its localscl, the bounds in its own.
func projectileOut(p Projectile, length int, screen [2]float64, cfg TickConfig) bool {
	if p.RemoveTime == 0 {
		return true
	}
	if p.RemoveTime <= -2 && length >= 0 && p.AnimTime >= length {
		return true
	}
	if cfg.Camera.Zoom > 0 {
		// The screen edges of a fighter are inside the view (screenleft, char.go:2821).
		screen = [2]float64{cfg.Camera.Left(), cfg.Camera.Left() + cfg.Camera.GameWidth()}
	}
	scl := p.LocalScl()
	x, edge := p.Position.X, float64(p.EdgeBound)
	if x < match.FromCommon(screen[0], scl)-edge || x > match.FromCommon(screen[1], scl)+edge {
		return true
	}
	y := -p.Position.Y
	if p.Velocity[1] > 0 && y > float64(p.HeightBound[1]) {
		return true
	}
	if p.Velocity[1] < 0 && y < float64(p.HeightBound[0]) {
		return true
	}
	limits, limited := flightLimits(cfg)
	if !limited {
		return false
	}
	dir, stage := p.Velocity[0]*facingSign(p.Facing), float64(p.StageBound)
	if dir < 0 && x < match.FromCommon(limits[0], scl)-stage {
		return true
	}
	return dir > 0 && x > match.FromCommon(limits[1], scl)+stage
}

// flightLimits is what projstagebound is counted from: the limits of the camera's view (v1.0.0,
// char.go:2595-2596), or the stage's for a caller that gives none.
func flightLimits(cfg TickConfig) (limits [2]float64, ok bool) {
	if cfg.ViewLimits[0] < cfg.ViewLimits[1] {
		return cfg.ViewLimits, true
	}
	if cfg.Bounds == nil {
		return limits, false
	}
	return cfg.limits(), true
}

// tickProjectiles is Ikemen GO's Projectile.tick (char.go:3182-3215): a
// projectile that hit this tick loses a hit and starts its miss time, and
// out of hits (unless projremove 0) becomes a hit projectile; while in its
// hit pause it holds, else the remove and miss times count down and the
// animation advances.
func tickProjectiles(rt *FighterRuntime) {
	for i := range rt.Projectiles {
		p := &rt.Projectiles[i]
		if p.contact {
			p.contact, p.juggleSpent = false, true
			p.missLeft = max(p.MissTime, 0)
			p.Hits--
			if p.Hits <= 0 && !p.KeepsOnHit {
				p.Status = ProjectileHit
			}
		}
		if p.held {
			continue
		}
		p.stopped = p.HitPause > 0
		if p.stopped {
			p.HitPause--
			if p.HitPause == 0 {
				p.AnimTime++ // the animation goes on a tick before it does (char.go:3249, 3273)
			}
			continue
		}
		if p.SuperMoveTime > 0 {
			p.SuperMoveTime--
		}
		if p.PauseMoveTime > 0 {
			p.PauseMoveTime--
		}
		if p.RemoveTime > 0 {
			p.RemoveTime--
		}
		if p.missLeft > 0 {
			p.missLeft--
		}
		p.Written.Time++
		p.AnimTime++
	}
}

// projectileHitPause is how long a projectile freezes on its hit
// (char.go:14527-14533): pausetime, guard.pausetime when guarded, a WinMUGEN
// character's (mugenversion major 0) one tick shorter.
func projectileHitPause(params combat.HitDefParams, guarded bool, mugenVersion [2]int) int {
	pause := params.PauseTime[0]
	if guarded {
		pause = params.GuardPauseTime[0]
	}
	if mugenVersion[0] == 0 {
		pause--
	}
	return max(pause, 0)
}

// strike lands hitDef from the attacker (from is how it is seen: the
// fighter or its projectile) on the defender: guard or hit, damage, combo,
// spark and sound. It reports the hit, whether it was guarded and the parsed
// HitDef.
func strike(runtimes *[match.MaxPlayers]FighterRuntime, attacker int, getter hitGetter, hitDef cns.Controller, from *evaluator.Context, projectile bool, clock comboClock, hitSounds *[match.MaxPlayers][]evaluator.SoundEvent) (combat.HitResult, bool, combat.HitDefParams) {
	rt := &runtimes[attacker]
	defender := &getter.rt.Context
	owner := from
	if projectile {
		// shortcut: a helper with ownprojectile owns its own (char.go:2539-2543).
		owner = &rt.Context
	}
	params := parseHitDef(hitDef, from)
	multiplier := damageMultiplier(from, defender)
	damage := combat.DamageParams{Damage: hitDef.Parameters["damage"], Multiplier: multiplier, ZeroMultiplier: multiplier == 0}
	_, guardDamage := combat.Damages(damage)
	damage.Guarded = guards(from, defender, params, guardDamage)
	// The hit result is negative when its type is none for the defender's stance
	// (Ikemen GO v1.0.0, char.go:10883-10894): -1 for a hit, -2 for a guarded one.
	typeNone := hitTypeNone(params, defender.StateType)
	// A HitOverride catching the attack may make the hit miss; with
	// forceair it puts the defender in the air when the hit was not guarded and
	// turns the sign of a result by the air and ground types; with forceguard it
	// makes a positive result a guard, a plain hit without it (v1.0.0, char.go:10902-10966).
	override, _, caught := catchingOverride(getter.rt, params, from, projectile)
	misses := caught && params.MissesOverride(projectile)
	noteOverridden(owner, getter.rt, caught && !misses)
	if misses {
		return combat.HitResult{}, false, params
	}
	if caught {
		if override.ForceAir {
			if !typeNone && params.AirType == 0 {
				typeNone = true
			} else if typeNone && params.GroundType == 0 && params.AirType != 0 {
				typeNone = false
			}
			if !damage.Guarded {
				defender.ChangeStateType('A')
			}
		}
		if !typeNone {
			damage.Guarded = override.ForceGuard
		}
	}
	// What is left of the life once the earlier hits of this tick are taken.
	lifeBefore := max(defender.Health-defender.PendingHitDamage, 0)
	// A hit of type none takes no life, gives no power, counts for no combo and,
	// guarded, no guard damage either (the damage, power and combos of
	// char.go:11660-12060 are for a positive result); it shows its spark, or its
	// guard spark when guarded, and plays its sound (char.go:12099-12130).
	spark := hitSpark(from, defender, hitDef.Parameters, damage.Guarded, projectile)
	if !projectile {
		noteSpark(from, spark, from.Position, from.Facing)
	}
	if typeNone {
		rt.Context.Events = append(rt.Context.Events, placeSpark(spark, owner, from.Scl()))
		if snd, ok := hitSound(hitDef, damage.Guarded, from, getter.ref); ok {
			hitSounds[attacker] = append(hitSounds[attacker], snd)
		}
		return combat.HitResult{Hit: true, HealthAfter: lifeBefore, TypeNone: true}, damage.Guarded, params
	}
	life, newCombo, hit := combat.ApplyHit(lifeBefore, damage, rt.Combo, clock.tick, clock.window)
	if damage.Guarded {
		life = lifeBefore - guardChip(guardDamage, lifeBefore, params)
	}
	// Without kill the hit leaves one life (computeDamage, char.go:8907-8915).
	if !damage.Guarded && !params.Kill && life <= 0 && lifeBefore > 0 {
		life = 1
		hit.HealthAfter, hit.Damage = life, lifeBefore-life
	}
	defender.PendingHitDamage += lifeBefore - life
	noteRedLife(defender, from, &params, hitDef.Parameters, redLifeMultiplier(from, defender), damage.Guarded, lifeBefore)
	noteStunPoints(defender, from, &params, hitDef.Parameters, damage.Guarded)
	// The default power follows the HitDef's damage as written, not the one
	// the defence scales (char.go:1013-1044 reads hd.hitdamage).
	writtenDamage, _ := combat.Damages(combat.DamageParams{Damage: hitDef.Parameters["damage"]})
	before := rt.Context.PendingHitPower
	noteHitPower(&rt.Context, getter, &params, writtenDamage, damage.Guarded)
	owner.MoveHit.Power += rt.Context.PendingHitPower - before
	if !damage.Guarded {
		rt.Combo = newCombo
	}
	rt.Context.Events = append(rt.Context.Events, placeSpark(spark, owner, from.Scl()))
	if !damage.Guarded {
		defender.SoundCuts.GotHit = true
	}
	if snd, ok := hitSound(hitDef, damage.Guarded, from, getter.ref); ok {
		hitSounds[attacker] = append(hitSounds[attacker], snd)
	}
	return hit, damage.Guarded, params
}

// noteHitPower notes the power a landed hit gives its attacker and its
// defender, to be added in their next action (char.go:12058-12071):
// getpower and givepower, by default the HitDef's hitDamage times the
// lifetopowermul constants of the attacker (char.go:1013-1044), the super ones
// for a hyper.
func noteHitPower(attacker *evaluator.Context, getter hitGetter, params *combat.HitDefParams, hitDamage int, guarded bool) {
	getHitMul := "default.gethit.lifetopowermul"
	if evaluator.IsHyper(params.Attr) {
		getHitMul = "super.gethit.lifetopowermul"
	}
	getPower := hitGetPower(attacker, params, hitDamage)
	givenPower := params.GivePower
	if !params.HasGivePower {
		givenPower = defaultPower(attacker, getHitMul, hitDamage)
	}
	i := 0
	if guarded {
		i = 1
	}
	attacker.PendingHitPower += getPower[i]
	if getter.isPlayerType() { // char.go:12060-12070
		getter.rt.Context.PendingHitPower += givenPower[i]
	}
}

// hitGetPower is the power {on hit, on guard} a HitDef or a ReversalDef gives
// its owner: getpower, by default the damage's share (hitgetpower,
// char.go:1013-1044), the super constants for a hyper.
func hitGetPower(owner *evaluator.Context, params *combat.HitDefParams, hitDamage int) [2]int {
	if params.HasGetPower {
		return params.GetPower
	}
	attackMul := "default.attack.lifetopowermul"
	if evaluator.IsHyper(params.Attr) {
		attackMul = "super.attack.lifetopowermul"
	}
	return defaultPower(owner, attackMul, hitDamage)
}

// defaultPower is the power {on hit, on guard} the damage gives by a
// constant, in float32 as Ikemen GO computes it.
func defaultPower(attacker *evaluator.Context, constant string, hitDamage int) [2]int {
	onHit := int(float32(attacker.Consts.Lookup(constant).Number) * float32(hitDamage))
	return [2]int{onHit, combat.HalfPower(onHit)}
}

// animationLength is the ticks anim plays before it ends, Ikemen GO's
// totaltime (anim.go:440-460): -1 when its last frame holds forever; a
// forever frame before the last restarts the count, its -1 included.
func animationLength(anim air.Animation) int {
	if len(anim.Frames) == 0 {
		return 0
	}
	if anim.Frames[len(anim.Frames)-1].Time == -1 {
		return -1
	}
	total := 0
	for _, f := range anim.Frames {
		if f.Time == -1 {
			total = 0
		}
		total += f.Time
	}
	return total
}

// hitBoxesTouch reports whether hit boxes at pos, facing touch the
// defender's hurt boxes.
func hitBoxesTouch(pos match.Position, facing match.Facing, clsn1 []air.ClsnBox, space hitdetect.Space, defender *evaluator.Context, clsn2 []air.ClsnBox) bool {
	return hitdetect.BoxesOverlapIn(pos, facing, clsn1, space, defender.DrawnAt(defender.Position), defender.Facing, clsn2, spaceOf(defender))
}

// activeProjectileIDs are the ids of the projectiles still active, the ones
// NumProj and NumProjID count (getMultipleProjs, char.go:7958-7998: a hit,
// removed or cancelled one only plays its last animation), nil for none.
func activeProjectileIDs(projectiles []Projectile) []int {
	var ids []int
	for _, p := range projectiles {
		if p.Status == ProjectileActive {
			ids = append(ids, p.ID)
		}
	}
	return ids
}

// tradeProjectiles makes the active projectiles whose hurt boxes (Clsn2) touch trade hits, each pair once, those
// of one player too (Projectile.tradeDetection and cancelHits, v1.0.0, char.go:2721-2824): each loses a priority
// point while it has more than the other, else a hit; out of hits it is cancelled, which its owner's
// ProjCancelTime reads, and one that has some left stops for its pausetime. Two of one side leave each other
// alone when both hit enemies only, two of different sides when both hit friends only.
func tradeProjectiles(programs *[match.MaxPlayers]FighterProgram, runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	for at, slot := range live {
		projectiles := runtimes[slot].Projectiles
		withItself := tradesWithItself(projectiles)
		for i := range projectiles {
			if projectiles[i].Status != ProjectileActive {
				continue
			}
			if withItself {
				tradeWith(programs, runtimes, slot, i, slot, i+1)
			}
			for _, other := range live[at+1:] {
				tradeWith(programs, runtimes, slot, i, other, 0)
			}
		}
	}
}

// tradeWith trades the projectile i of slot with those of other, from its projectile first on. One that this very
// turn has cancelled goes on, until it is below 0 hits.
func tradeWith(programs *[match.MaxPlayers]FighterProgram, runtimes *[match.MaxPlayers]FighterRuntime, slot, i, other, first int) {
	p := &runtimes[slot].Projectiles[i]
	opponents := runtimes[other].Projectiles
	for j := first; j < len(opponents) && p.Hits >= 0; j++ {
		q := &opponents[j]
		if q.Status != ProjectileActive || q.Hits < 0 || q.ID < 0 || leaveEachOther(p, q) {
			continue
		}
		pBoxes := currentFrame(programs[slot].animationTable()[p.Anim], p.AnimTime).Clsn2
		qBoxes := currentFrame(programs[other].animationTable()[q.Anim], q.AnimTime).Clsn2
		if !hitdetect.BoxesOverlapIn(p.Position, p.Facing, pBoxes, p.space(), q.Position, q.Facing, qBoxes, q.space()) {
			continue
		}
		cancelHits(p, q, &runtimes[slot].Context)
		cancelHits(q, p, &runtimes[other].Context)
	}
}

// tradesWithItself reports a player with two projectiles that may trade with each other, which most have not:
// it saves looking at every pair of a character that throws hundreds.
func tradesWithItself(projectiles []Projectile) bool {
	if len(projectiles) < 2 {
		return false
	}
	for i := range projectiles {
		if affectTeam(projectiles[i].HitDef) <= 0 || projectiles[i].Side != projectiles[0].Side {
			return true
		}
	}
	return false
}

// leaveEachOther is the teamside check of a trade.
func leaveEachOther(p, q *Projectile) bool {
	first, second := affectTeam(p.HitDef), affectTeam(q.HitDef)
	if first == 0 || second == 0 || first != second {
		return false
	}
	return (first > 0) == (p.Side == q.Side)
}

// cancelHits is p's side of a trade with opp.
func cancelHits(p, opp *Projectile, owner *evaluator.Context) {
	if p.Priority > opp.Priority {
		p.Priority--
	} else {
		p.Hits--
	}
	if p.Hits <= 0 {
		p.Status, p.HitPause = ProjectileCancelled, 0
		owner.ProjContact = evaluator.ProjContact{Kind: evaluator.ProjContactCancel, ID: p.ID}
		return
	}
	p.HitPause = max(combat.ParseHitDefAt(p.HitDef.Parameters, 1).PauseTime[0], 0)
}

// noteRedLife notes the red life a landed hit takes off the defender, to be taken with
// its damage in its next action (char.go:11978-11998, 12618-12623): redlife, by default
// the written damage times lifetoredlifemul of the attacker (the super one for a
// hyper, char.go:1020-1040), scaled by the attacker's attack and the defender's
// defence like damage, a loss under 1 counting 1 and no more than the life left.
func noteRedLife(defender, attacker *evaluator.Context, params *combat.HitDefParams, written map[string]string, multiplier float64, guarded bool, lifeBefore int) {
	if defender.NoRedLife || defender.Asserted.Has("noredlifedamage") {
		return
	}
	hitDamage, guardDamage := combat.Damages(combat.DamageParams{Damage: written["damage"]})
	mul := "default.lifetoredlifemul"
	if evaluator.IsHyper(params.Attr) {
		mul = "super.lifetoredlifemul"
	}
	factor := float32(attacker.Consts.Lookup(mul).Number)
	red := [2]int{int(factor * float32(hitDamage)), int(factor * float32(guardDamage))}
	for i := range red {
		if params.HasRedLife[i] {
			red[i] = params.RedLife[i]
		}
	}
	chosen := red[0]
	if guarded {
		chosen = red[1]
	}
	// computeDamage (char.go:8889-8917): nothing for a multiplier of 0.
	scaled := float64(chosen) * multiplier
	if scaled > 0 && scaled < 1 {
		scaled = 1
	}
	scaled = min(scaled, float64(lifeBefore))
	defender.PendingRedLife += int(math.Round(scaled))
}
