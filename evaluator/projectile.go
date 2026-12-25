package evaluator

import (
	"slices"

	"github.com/openkakutou/engine/v2/match"
)

// ProjectileMax is how many projectiles a player has at most, helpers'
// included (Ikemen GO Config.ProjectileMax, defaultConfig.ini:118; the limit
// of spawnProjectile, char.go:7853).
const ProjectileMax = 256

// ProjectileRefused reports, and counts for the tick's warning, that the
// player already has ProjectileMax projectiles (spawnProjectile,
// char.go:7853-7857): a helper's count against its root's.
func (c *Context) ProjectileRefused() bool {
	total := c.ProjectileTotal
	if c.IsHelper {
		total = c.Root.ProjectileTotal
	}
	if total < ProjectileMax {
		return false
	}
	c.ProjectilesSkipped++
	return true
}

// ThrowProjectile counts a Projectile controller's projectile id the moment
// the controller runs, as Ikemen GO appends it to the player's list then
// (spawnProjectile, char.go:7848): NumProj and NumProjID count it from here
// on, for the player and, through Root and Parent, for its helpers. A helper's
// projectile belongs to its root (initFromChar, char.go:2766-2771).
func (c *Context) ThrowProjectile(id int) {
	if !c.IsHelper {
		c.NoteProjectile(id)
		return
	}
	c.Root.noteProjectile(id)
	if !c.Parent.IsHelper {
		c.Parent.noteProjectile(id)
	}
}

// NoteProjectile adds an active projectile id to the player's counts.
func (c *Context) NoteProjectile(id int) {
	c.ProjectileTotal++
	c.NumProjectiles++
	// Clipped: the list may be shared with the snapshots taken of it.
	c.ProjectileIDs = append(slices.Clip(c.ProjectileIDs), id)
}

func (o *Opponent) noteProjectile(id int) {
	o.ProjectileTotal++
	o.NumProjectiles++
	o.ProjectileIDs = append(slices.Clip(o.ProjectileIDs), id)
}

// ProjectileSpawn is a Projectile controller that ran: what the engine needs
// to create the projectile, its numbers evaluated when the controller ran
// (Ikemen GO projectileSub, compiler_functions.go:2404-2585). Velocities and
// offsets are in the content's units: x forward, y down.
type ProjectileSpawn struct {
	ID, Anim, HitAnim, RemAnim, CancelAnim int
	// Hits and Priority are projhits and projpriority (1 each): how many hits
	// it lands or trades it takes, and how many trades it wins first.
	Hits, Priority int
	// MissTime is projmisstime (0): the ticks after a hit it cannot hit.
	MissTime int
	// KeepsOnHit is projremove 0: out of hits, it stays active.
	KeepsOnHit bool
	// RemoveTime is projremovetime: -1 never, -2 when the animation ends.
	RemoveTime                      int
	Velocity, Accel, VelMul, RemVel [2]float64
	Offset                          [2]float64
	// From and FromFacing are where the thrower stood and which way it faced
	// as the controller ran: the projectile starts there, before the thrower
	// moves this tick (commitProjectile, char.go:7868-7875).
	From       match.Position
	FromFacing match.Facing
	// PosType is postype as written, lower-cased ("p1" by default); P2From, ScreenLeft
	// and ScreenRight are what it counts from, as the controller ran.
	PosType                 string
	P2From                  Opponent
	ScreenLeft, ScreenRight float64
	// Scale is projscale (1, 1): the projectile's own size, which a consumer
	// draws it with on top of its localcoord ratio (char.go:3283-3291).
	Scale [2]float64
	// SprPriority is projsprpriority (3) and LayerNo projlayerno clamped to
	// -1..1, the thrower's layer when not written (char.go:2739-2745,
	// bytecode.go:8875-8884).
	SprPriority, LayerNo int
	// Shadow is projshadow (r, g, b), 0 0 0 for none, and Reflection projreflection: -1
	// follows the shadow, 0 none, above 0 a reflection (char.go:3352-3385, 2757).
	Shadow     [3]int
	Reflection int
	// EdgeBound and StageBound are projedgebound and projstagebound, how far past the screen
	// and the stage it flies, and HeightBound projheightbound, the lowest and the highest y of
	// its flight, y down (char.go:2749-2751, bytecode.go:8886-8894).
	EdgeBound, StageBound int
	HeightBound           [2]int
	// PauseMoveTime and SuperMoveTime are the ticks it goes on through a Pause and a
	// SuperPause, the tick it is made counted, -1 for ever, 0 held (bytecode.go:8900-8909).
	PauseMoveTime, SuperMoveTime int
	// HitDef is the projectile's HitDef parameters, as written; the root package
	// evaluates their numbers as the controller's run ends (stateRuns.add).
	HitDef map[string]string
	// TeamSide is the projectile's teamside: its thrower's side unless the
	// controller gives one (bytecode.go:9559-9565).
	TeamSide match.Side
}

// ProjContact is when a player's projectiles with ID last hit and were last
// guarded, in GameTime ticks; 0 is never.
type ProjContact struct {
	ID                     int
	HitTick, Guard, Cancel int
}

// projTime is the ticks since the player's projectile id hit (guarded for
// "guarded", either for "contact", cancelled by another projectile for
// "cancel"), -1 when it never did (Ikemen GO projHitTime and siblings,
// char.go:6306-6330); the tick after the contact reads 0.
func projTime(ctx *Context, kind string, id int) int {
	lastTick, lastKind, lastID := 0, "", 0
	for _, c := range ctx.ProjContacts {
		events := [3]struct {
			kind string
			tick int
		}{{"hit", c.HitTick}, {"guarded", c.Guard}, {"cancel", c.Cancel}}
		for _, e := range events {
			if e.tick > lastTick {
				lastTick, lastKind, lastID = e.tick, e.kind, c.ID
			}
		}
	}
	// The player keeps one last contact: an id above 0 must be that projectile's,
	// and any id the kind of that contact (projTimeTrigger, char.go:6293-6304).
	if lastTick == 0 || id > 0 && id != lastID {
		return -1
	}
	if lastKind != kind && !(kind == "contact" && lastKind != "cancel") {
		return -1
	}
	return ctx.GameTime - lastTick - 1
}
