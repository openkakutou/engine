package engine

import (
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/hitdetect"
	"github.com/openkakutou/engine/v2/match"
	"math"
	"slices"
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
	// RemoveDone is set once a hit or removed projectile has switched to its
	// hit or remove animation and velocity.
	RemoveDone                   bool
	RemoveTime                   int
	HitAnim, RemAnim, CancelAnim int
	// Hits and Priority are what is left of projhits and projpriority for
	// trades with other projectiles.
	Hits, Priority int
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
	// Side is the projectile's teamside, its thrower's unless the Projectile
	// gave one.
	Side match.Side
	// GuardDist is the projectile's guard.dist x reach and AffectTeam its
	// HitDef's affectteam, both read once as it is thrown for the guard
	// distance of the fighters (char.go:14426-14450).
	GuardDist  [2]float64
	AffectTeam int
	contact    bool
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
// or one of its helpers) ran this tick into the player's projectiles, at the
// thrower's position as the controller ran plus offset, facing its way then, or
// from where postype puts it (commitProjectile, helperPos).
func spawnProjectiles(thrower *evaluator.Context, rt *FighterRuntime) {
	for _, s := range thrower.NewProjectiles {
		pos, facing := spawnPlace(s.PosType, s.Offset, s.From, s.FromFacing, s.P2From, s.ScreenLeft, s.ScreenRight, thrower.Scl(), true)
		hitDef := cns.Controller{Type: "HitDef", Parameters: s.HitDef}
		_, xscale, yscale := thrower.ClsnScale()
		scale := s.Scale
		if thrower.Consts.Lookup("size.proj.doscale").Int() != 0 {
			scale = [2]float64{scale[0] * xscale, scale[1] * yscale}
		}
		rt.Projectiles = append(rt.Projectiles, Projectile{
			ID: s.ID, Anim: s.Anim, Position: pos, Facing: facing,
			RemoveTime: s.RemoveTime, HitAnim: s.HitAnim, RemAnim: s.RemAnim, CancelAnim: s.CancelAnim,
			EdgeBound: s.EdgeBound, StageBound: s.StageBound, HeightBound: s.HeightBound,
			PauseMoveTime: s.PauseMoveTime, SuperMoveTime: s.SuperMoveTime,
			Hits: s.Hits, Priority: s.Priority, MissTime: s.MissTime, KeepsOnHit: s.KeepsOnHit,
			Velocity: s.Velocity, Accel: s.Accel, VelMul: s.VelMul, RemVel: s.RemVel,
			HitDef: hitDef, Side: s.TeamSide, GuardDist: projGuardDist(hitDef, thrower), AffectTeam: affectTeam(hitDef),
			Scl: thrower.Scl(), XScale: xscale, YScale: yscale, Scale: scale, SprPriority: s.SprPriority, LayerNo: s.LayerNo, Shadow: s.Shadow, Reflection: s.Reflection,
		})
		// A helper's throw was counted for its root's snapshot as it ran; the
		// player's own Context takes it now, for the helpers that run next.
		if thrower.IsHelper {
			rt.Context.NoteProjectile(s.ID)
		}
	}
	thrower.NewProjectiles = nil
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
		if p.Velocity[0] < 0 {
			p.Facing = p.Facing.Opposite()
			p.Velocity[0], p.Accel[0] = -p.Velocity[0], -p.Accel[0]
		}
		kept = append(kept, p)
	}
	rt.Projectiles = kept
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
	if cfg.Bounds == nil {
		return false
	}
	dir, stage := p.Velocity[0]*facingSign(p.Facing), float64(p.StageBound)
	if dir < 0 && x < match.FromCommon(float64(cfg.Bounds.Left), scl)-stage {
		return true
	}
	return dir > 0 && x > match.FromCommon(float64(cfg.Bounds.Right), scl)+stage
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
			p.contact = false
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
		p.AnimTime++
	}
}

// hitWithProjectiles lands attacker's active projectiles whose hit boxes
// touch the defender's hurt boxes, each like a HitDef, the first one
// touching only: a defender is hit once a tick. The defender is knocked
// away along the projectile's facing; the owner's contact counters are not
// modelled (shortcut).
func hitWithProjectiles(state *match.TeamState, programs *[match.MaxPlayers]FighterProgram, runtimes *[match.MaxPlayers]FighterRuntime, attacker, defenderSlot int, defFrameClsn2 []air.ClsnBox, cfg TickConfig, hitSounds *[match.MaxPlayers][]evaluator.SoundEvent) error {
	rt := &runtimes[attacker]
	if len(rt.Projectiles) == 0 {
		return nil
	}
	defender := &runtimes[defenderSlot].Context
	anims := programs[attacker].animationTable()
	for i := range rt.Projectiles {
		p := &rt.Projectiles[i]
		// A projectile out of hits, in its hit pause or its miss time cannot
		// hit (char.go:14396, 14511).
		if p.Status != ProjectileActive || p.Hits <= 0 || p.HitPause > 0 || p.missLeft > 0 {
			continue
		}
		frame := currentFrame(anims[p.Anim], p.AnimTime)
		if !hitBoxesTouch(p.Position, p.Facing, frame.Clsn1, p.space(), defender, defFrameClsn2) {
			continue
		}
		attr, err := evaluator.ParseAttr(p.HitDef.Parameters["attr"], true)
		if err != nil || !evaluator.HittableBy(defender.HitBy, attr) {
			continue
		}
		if !affectsSide(p.HitDef, p.Side, state.Fighters[defenderSlot].Side) {
			continue
		}
		from := rt.Context
		from.Position, from.Facing, from.LocalScl = p.Position, p.Facing, p.LocalScl()
		hit, guarded, params := strike(state, runtimes, attacker, defenderSlot, p.HitDef, &from, true, cfg, hitSounds)
		if !hit.Hit {
			continue
		}
		p.contact = true
		p.HitPause = projectileHitPause(params, guarded, rt.Context.MugenVersion)
		rt.Context.ProjContacts = recordProjContact(rt.Context.ProjContacts, p.ID, cfg.Tick, guarded)
		return applyHitReaction(state, programs, runtimes, striker{slot: attacker, rt: rt, projectile: p}, defenderSlot, params, hit, guarded)
	}
	return nil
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
func strike(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, attacker, defenderSlot int, hitDef cns.Controller, from *evaluator.Context, projectile bool, cfg TickConfig, hitSounds *[match.MaxPlayers][]evaluator.SoundEvent) (combat.HitResult, bool, combat.HitDefParams) {
	rt := &runtimes[attacker]
	defender := &runtimes[defenderSlot].Context
	params := combat.ParseHitDefAt(hitDef.Parameters, originLs(from))
	params.Attr, _ = evaluator.ParseAttr(hitDef.Parameters["attr"], true)
	// hitflag decides whether the defender's stance and hit state can be hit
	// at all (char.go:11100-11118).
	// A fighter already hit this tick looks like one at rest to the next hit (its
	// hittmp is -1, char.go:14339-14341), and a throw's victim takes no other
	// hit (char.go:11458-11461).
	tmp := hitTmp(defender)
	if runtimes[defenderSlot].gotHit {
		tmp = runtimes[defenderSlot].startHitTmp
		if tmp == 0 {
			tmp = -1
		}
		if evaluator.IsThrow(defender.GetHit.Attr) {
			return combat.HitResult{}, false, params
		}
	}
	if !combat.HitFlagAllows(params.HitFlag, defender.StateType, tmp) {
		return combat.HitResult{}, false, params
	}
	// The match state holds the defender's life: an earlier strike of this
	// tick may have lowered it, so the guard is judged on that one value.
	defender.Health = state.Fighters[defenderSlot].Health
	multiplier := damageMultiplier(from, defender)
	damage := combat.DamageParams{Damage: hitDef.Parameters["damage"], Multiplier: multiplier, ZeroMultiplier: multiplier == 0}
	_, guardDamage := combat.Damages(damage)
	damage.Guarded = guards(from, defender, params, guardDamage)
	// The hit result is negative when its type is none for the defender's stance
	// (char.go:11507-11516): -1 for a hit, -2 for a guarded one.
	typeNone := hitTypeNone(params, defender.StateType)
	// A HitOverride catching the attack makes the hit miss with missonoverride; with
	// forceair it puts the defender in the air when the hit was not guarded and
	// turns the sign of a result by the air and ground types; with forceguard it
	// makes a positive result a guard, a plain hit without it (char.go:11526-11589).
	if override, _, caught := catchingOverride(defender, params, from, projectile); caught {
		if params.MissOnOverride {
			return combat.HitResult{}, false, params
		}
		if override.ForceAir {
			if !typeNone && params.AirType == 0 {
				typeNone = true
			} else if typeNone && params.GroundType == 0 && params.AirType != 0 {
				typeNone = false
			}
			if !damage.Guarded {
				defender.StateType = 'A'
			}
		}
		if !typeNone {
			damage.Guarded = override.ForceGuard
		}
	}
	// What is left of the life once the earlier hits of this tick are taken.
	lifeBefore := max(state.Fighters[defenderSlot].Health-defender.PendingHitDamage, 0)
	// A hit of type none takes no life, gives no power, counts for no combo and,
	// guarded, no guard damage either (the damage, power and combos of
	// char.go:11660-12060 are for a positive result); it shows its spark, or its
	// guard spark when guarded, and plays its sound (char.go:12099-12130).
	if typeNone {
		rt.Context.Events = append(rt.Context.Events, hitSpark(from, defender, hitDef.Parameters, damage.Guarded))
		key := "hitsound"
		if damage.Guarded {
			key = "guardsound"
		}
		if snd, ok := hitSound(hitDef.Parameters[key], from); ok {
			hitSounds[attacker] = append(hitSounds[attacker], snd)
		}
		return combat.HitResult{Hit: true, HealthAfter: lifeBefore, TypeNone: true}, damage.Guarded, params
	}
	life, newCombo, hit := combat.ApplyHit(lifeBefore, damage, rt.Combo, cfg.Tick, cfg.ComboWindow)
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
	// Each life loss is received once, whatever the hit then does (char.go:8954).
	defender.ReceivedDamage += lifeBefore - life
	// The default power follows the HitDef's damage as written, not the one
	// the defence scales (char.go:1013-1044 reads hd.hitdamage).
	writtenDamage, _ := combat.Damages(combat.DamageParams{Damage: hitDef.Parameters["damage"]})
	noteHitPower(&rt.Context, defender, &params, writtenDamage, damage.Guarded)
	if !damage.Guarded {
		rt.Combo = newCombo
	}
	rt.Context.Events = append(rt.Context.Events, hitSpark(from, defender, hitDef.Parameters, damage.Guarded))
	key := "hitsound"
	if damage.Guarded {
		key = "guardsound"
	}
	if snd, ok := hitSound(hitDef.Parameters[key], from); ok {
		hitSounds[attacker] = append(hitSounds[attacker], snd)
	}
	return hit, damage.Guarded, params
}

// noteHitPower notes the power a landed hit gives its attacker and its
// defender, to be added in their next action (char.go:12058-12071):
// getpower and givepower, by default the HitDef's hitDamage times the
// lifetopowermul constants of the attacker (char.go:1013-1044), the super ones
// for a hyper.
func noteHitPower(attacker, defender *evaluator.Context, params *combat.HitDefParams, hitDamage int, guarded bool) {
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
	defender.PendingHitPower += givenPower[i]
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
	return hitdetect.BoxesOverlapIn(pos, facing, clsn1, space, defender.Position, defender.Facing, clsn2, spaceOf(defender))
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

// recordProjContact is contacts with projectile id's hit (or guard) at tick,
// in a fresh slice: the one handed in belongs to the tick before.
func recordProjContact(contacts []evaluator.ProjContact, id, tick int, guarded bool) []evaluator.ProjContact {
	out, i := withProjContact(contacts, id)
	if guarded {
		out[i].Guard = tick
	} else {
		out[i].HitTick = tick
	}
	return out
}

// hitTmp is Ikemen GO's hittmp for a defender (char.go:12950): 0 when not
// hit, 1 when hit, 2 when hit and falling.
func hitTmp(c *evaluator.Context) int {
	if c.MoveType != 'H' {
		return 0
	}
	if c.GetHit.Fall {
		return 2
	}
	return 1
}

// tradeProjectiles makes the two players' active projectiles whose hurt
// boxes (Clsn2) touch trade hits (Ikemen GO Projectile.tradeDetection and
// cancelHits, char.go:2949-2966, 3080-3180): each loses a priority point
// while it has more than the other, else a hit; out of hits it is cancelled,
// which its owner's ProjCancelTime reads. A player's projectiles never trade
// with each other, nor one with a negative id.
// shortcut: the surviving projectile's hit pause and the team checks of
// affectteam are not applied; only enemies trade.
func tradeProjectiles(programs *[match.MaxPlayers]FighterProgram, runtimes *[match.MaxPlayers]FighterRuntime, slotA, slotB, tick int) {
	a, b := &runtimes[slotA], &runtimes[slotB]
	if len(a.Projectiles) == 0 || len(b.Projectiles) == 0 {
		return
	}
	animsA, animsB := programs[slotA].animationTable(), programs[slotB].animationTable()
	for i := range a.Projectiles {
		p := &a.Projectiles[i]
		for j := range b.Projectiles {
			q := &b.Projectiles[j]
			if !canTrade(p) || !canTrade(q) {
				continue
			}
			pBoxes := currentFrame(animsA[p.Anim], p.AnimTime).Clsn2
			qBoxes := currentFrame(animsB[q.Anim], q.AnimTime).Clsn2
			if !hitdetect.BoxesOverlapIn(p.Position, p.Facing, pBoxes, p.space(), q.Position, q.Facing, qBoxes, q.space()) {
				continue
			}
			cancelHits(p, q, &a.Context, tick)
			cancelHits(q, p, &b.Context, tick)
		}
	}
}

// canTrade reports a projectile still able to trade.
func canTrade(p *Projectile) bool {
	return p.Status == ProjectileActive && p.ID >= 0 && p.Hits > 0
}

// cancelHits is p's side of a trade with opp: a priority point while p has
// more, else a hit; out of hits p is cancelled and its owner's contact
// recorded.
func cancelHits(p, opp *Projectile, owner *evaluator.Context, tick int) {
	if p.Priority > opp.Priority {
		p.Priority--
	} else {
		p.Hits--
	}
	if p.Hits <= 0 {
		p.Status = ProjectileCancelled
		owner.ProjContacts = recordProjCancel(owner.ProjContacts, p.ID, tick)
	}
}

// recordProjCancel is contacts with projectile id's cancel at tick, in a
// fresh slice.
func recordProjCancel(contacts []evaluator.ProjContact, id, tick int) []evaluator.ProjContact {
	out, i := withProjContact(contacts, id)
	out[i].Cancel = tick
	return out
}

// withProjContact is a fresh copy of contacts holding an entry for id, and
// that entry's index.
func withProjContact(contacts []evaluator.ProjContact, id int) ([]evaluator.ProjContact, int) {
	out := slices.Clone(contacts)
	i := slices.IndexFunc(out, func(c evaluator.ProjContact) bool { return c.ID == id })
	if i < 0 {
		out = append(out, evaluator.ProjContact{ID: id})
		i = len(out) - 1
	}
	return out, i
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
