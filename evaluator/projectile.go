package evaluator

import (
	"slices"

	"github.com/openkakutou/engine/v2/match"
)

// ProjectileMax is how many projectiles a player has at most, helpers'
// included (Ikemen GO Config.ProjectileMax, defaultConfig.ini:118; the limit
// of spawnProjectile, char.go:7853).
const ProjectileMax = 256

// HelperMax is how many helpers a player has at most (HelperMax, defaultConfig.ini).
const HelperMax = 56

// ProjectileRefused reports, and counts for the tick's warning, that the
// player already has ProjectileMax projectiles (spawnProjectile,
// char.go:7853-7857): a helper's count against its root's.
func (c *Context) ProjectileRefused() bool {
	total := c.ProjectileTotal
	if c.IsHelper && c.Root != nil {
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
// projectile belongs to its root (initFromChar, char.go:2766-2771), which it
// counts at once.
func (c *Context) ThrowProjectile(id int) {
	if !c.IsHelper {
		c.NoteProjectile(id)
		return
	}
	if c.Root != nil {
		c.Root.NoteProjectile(id)
	}
}

// NoteProjectile adds an active projectile id to the player's counts.
func (c *Context) NoteProjectile(id int) {
	c.ProjectileTotal++
	c.NumProjectiles++
	c.ProjectileIDs = append(slices.Clip(c.ProjectileIDs), id)
}

// AttackMuls is what an AttackMulSet left of a fighter's attack (Ikemen GO's attackMul). A
// projectile keeps those its thrower had as it threw it (parentAttackMul, v1.0.0,
// char.go:2513).
type AttackMuls struct {
	// AttackMul multiplies the damage, while HasAttackMul (attackMul[0], 1 otherwise).
	AttackMul    float64
	HasAttackMul bool
	// AttackMulRedLife multiplies the red life a hit takes, while HasAttackMulRedLife
	// (attackMul[1]).
	AttackMulRedLife    float64
	HasAttackMulRedLife bool
	// AttackMulDizzyPoints and AttackMulGuardPoints multiply the points a hit and a guard take, while their Has
	// (attackMul[2] and [3]).
	AttackMulDizzyPoints, AttackMulGuardPoints       float64
	HasAttackMulDizzyPoints, HasAttackMulGuardPoints bool
}

// ProjectileSpawn is a Projectile controller that ran: what the engine needs
// to create the projectile, its numbers evaluated when the controller ran
// (Ikemen GO projectileSub, compiler_functions.go:2404-2585). Velocities and
// offsets are in the content's units: x forward, y down.
type ProjectileSpawn struct {
	ID, Anim, HitAnim, RemAnim, CancelAnim int
	// AttackMuls are its thrower's as the controller ran.
	AttackMuls AttackMuls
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
	P2From                  P2Place
	ScreenLeft, ScreenRight float64
	// Scale is projscale (1, 1): the projectile's own size, which a consumer
	// draws it with on top of its localcoord ratio (char.go:3283-3291).
	Scale [2]float64
	// Angle is projangle (0), in degrees: how far the sprite is turned.
	Angle float64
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
	// HitDefIkemen is that the states that threw it are an Ikemen GO character's (Context.RunsIkemenStates when it was thrown): its HitDef keeps it.
	HitDefIkemen bool
	// StatesOf is the player number of the character whose code ran the controller (the runner's CodeOwnerSlot, not the
	// states its thrower runs: hd.statePN = sys.workingState.playerNo, v1.0.0, char.go:835), 0 when it is its thrower's own.
	StatesOf int
	// TeamSide is the projectile's teamside: its thrower's side unless the
	// controller gives one (bytecode.go:9559-9565).
	TeamSide match.Side
}

// ProjectileOp is a Projectile or a ModifyProjectile controller a fighter ran in its turn, for the projectiles of the
// player Owner, in the order the controllers ran: the engine does them in that order at the end of the turn, a change
// acting on the projectiles as the throws before it have left them (bytecode.go:8433 onwards). The two kinds share Spawn: the
// projectile a Projectile throws, or the values a ModifyProjectile writes.
type ProjectileOp struct {
	// Owner is the slot of the player whose projectiles it is for.
	Owner int
	// Changes says that it is a ModifyProjectile.
	Changes bool
	// By is the fighter the Projectile controller ran on, whose place and scale the projectile takes.
	By    TargetRef
	Spawn ProjectileSpawn
	// ID is the projid a change applies to, any for one below 0, and Index the one of them to change, every one for one
	// below 0; Written are the parameters it writes, lower-cased, the parameters of its HitDef in Spawn.HitDef.
	ID, Index int
	Written   map[string]bool
}

// ProjContact is the last contact of a player's projectiles, one for all of them (pctype, pcid
// and pctime, char.go:3813-3814). The zero value is none.
type ProjContact struct {
	Kind ProjContactKind
	ID   int
	// Time is the actions the player has ended since, a hit pause's included, a pause's not
	// (char.go:12713-12715): whoever reads it after the player has acted reads one more.
	Time int
}

// ProjContactKind is what the projectile did.
type ProjContactKind uint8

const (
	ProjContactNone ProjContactKind = iota
	ProjContactHit
	ProjContactGuarded
	ProjContactCancel
)

// projTime is the ticks since the player's projectile id hit (guarded for
// "guarded", either for "contact", cancelled by another projectile for
// "cancel"), -1 when it is not the player's last contact, any id for 0 or less
// (projTimeTrigger, char.go:6293-6330).
func projTime(ctx *Context, kind string, id int) int {
	last := ctx.ProjContact
	if last.Kind == ProjContactNone || id > 0 && id != last.ID {
		return -1
	}
	matches := false
	switch kind {
	case "hit":
		matches = last.Kind == ProjContactHit
	case "guarded":
		matches = last.Kind == ProjContactGuarded
	case "cancel":
		matches = last.Kind == ProjContactCancel
	case "contact":
		matches = last.Kind != ProjContactCancel
	}
	if !matches {
		return -1
	}
	return last.Time
}
