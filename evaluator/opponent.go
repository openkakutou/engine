package evaluator

import (
	"fmt"
	"github.com/openkakutou/character/air"
	"math"
	"strings"

	"github.com/openkakutou/engine/v2/match"
)

// Opponent is what a fighter's triggers can read of the opponent: a snapshot
// Tick takes before the fighter acts, copied into Context.P2. It is a value,
// not a pointer to the other fighter's Context: Context travels through
// indirect calls (the controller registry) that make anything it points to
// escape to the heap, which would cost an allocation per fighter per tick
// (decisions 009, 016).
//
// It is also what a redirection (p2, enemy, parent, root, helper(id)...)
// reads of the fighter it names.
type Opponent struct {
	// Valid reports that there is an opponent: false on the zero value, where
	// every opponent trigger reads 0, as Ikemen GO's undefined value does for a
	// nil p2() (char.go:9318-9321).
	Valid bool
	match.FighterState
	Time, Anim, PrevStateNo int
	Ctrl                    bool
	// Standby is its waiting out of the fight (Tag).
	Standby bool
	// Destroyed is a helper that ran DestroySelf this tick: Ikemen GO skips it in
	// numhelper and in helper(id) from then on (char.go:6168-6173, 5236-5239).
	Destroyed           bool
	StateType, MoveType byte
	GetHit              GetHit
	MoveContactTime     int
	HitDefAttr          int32
	// ScreenLeft, ScreenRight, WidthEdge and IkemenChar are what its edge
	// distances read.
	ScreenLeft, ScreenRight float64
	WidthEdge               [2]float64
	IkemenChar              bool
	// MugenVersion is its Context.MugenVersion.
	MugenVersion [2]int
	// WidthPlayer is the push width its Width controllers gave (Context.WidthPlayer),
	// which widens the size box its body distance reads.
	WidthPlayer [2]float64
	// Camera is the match camera, for the camera and view triggers read
	// through a redirection.
	Camera         Camera
	NumProjectiles int
	// ProjectileIDs and ProjectileTotal are the Context's own (see
	// Context.NumProjectiles), for NumProjID and ProjectileMax read through a
	// redirection.
	ProjectileIDs   []int
	ProjectileTotal int
	// Name and AuthorName are its character's, for P2Name and the
	// redirected name triggers.
	Name, AuthorName string
	// HitPauseTime, AnimElapsed, the animation tables and PalNo are what
	// HitPauseTime, AnimTime, AnimElemTime(n), AnimExist(n),
	// SelfAnimExist(n) and PalNo read.
	HitPauseTime, AnimElapsed, PalNo int
	Anims, OpponentAnims             map[int]air.Animation
	AnimFromOpponent                 bool
	// Helpers are its player's helpers, for a redirected NumHelper.
	Helpers []Opponent
	// ActiveCommands are the commands it reads true this tick (Context.ActiveCommands),
	// for command = "name" read through a redirection.
	ActiveCommands map[string]bool
	// ParentSnap and RootSnap are its parent and root as it saw them, for a helper
	// read through a redirection (Helper(id), ParentDist X); nil for a player. They
	// carry no Helpers: theirs are the helper's own.
	ParentSnap, RootSnap *Opponent
	// ParentIsOwner and RootIsOwner tell the helper's parent, or root, is the player whose
	// helper list it is in: read through helper(id) they are that player as it stands now
	// (ParentDist and the like read the parent live, bytecode.go:3386, char.go:5181).
	ParentIsOwner, RootIsOwner bool
	// IsHelper and HelperID tell a helper (parent, root and helper(id)
	// redirections read them).
	IsHelper bool
	HelperID int
	// HelperSerial is its Context.HelperSerial.
	HelperSerial int
	// TickStart is where it was when the tick began, which the turn toward the
	// opponent reads (Ikemen GO turns every fighter before any acts); HasTickStart
	// tells it was given, else the turn reads Position.
	TickStart    match.Position
	HasTickStart bool
	// LocalScl is its localscl (Context.LocalScl), 0 for its own character's.
	LocalScl float64
	// InCustomState is its being in another player's states (InCustomState).
	InCustomState bool
	// InGuardDist is its InGuardDist flag.
	InGuardDist bool
	// ReversalAttr is its armed ReversalDef's attr (ReversalDefAttr).
	ReversalAttr int32
	// Vars, FVars and SysVars are what var(n), fvar(n) and sysvar(n) read
	// through a redirection (root,var(5) in a helper's states).
	Vars    [maxVars]int
	FVars   [maxFVars]float32
	SysVars [maxSysVars]int
	// Consts is the opponent's constants, for its size box and Const(...).
	Consts *Constants
	// Team is its place in its team (PlayerNo, TeamSize, partner(n) read
	// through a redirection).
	Team TeamInfo
	// LifeMax is its life max in this match, for LifeMax through a
	// redirection.
	LifeMax int
	// What follows is the Context fields of the same name, which its triggers read
	// (HitCount, NumExplod, SysFvar, IsAsserted, Map, NumTarget...).
	AILevel, CustomDefence, FallDefenceMul, SuperDefenceMul                                                                                                           float64
	Asserted                                                                                                                                                          AssertFlags
	ClsnConsts                                                                                                                                                        *Constants
	ClsnOfMaker, ContactGuarded, CounterHit, DefenceMulOnHit, FirstAttack, HitOverridden, NoRedLife                                                                   bool
	ComboCount, GuardCount, HitCount, HomeSide, MoveReversedTime, PauseTime, SuperTime, PauseTrigger, ReceivedDamage, ReceivedHits, RedLife, StateOwner, UniqHitCount int
	ExplodIDs                                                                                                                                                         []int
	ExplodOwnPal                                                                                                                                                      []bool
	ExplodSteps                                                                                                                                                       []ExplodStep
	ExtraVars                                                                                                                                                         map[extraVarKey]float64
	GameMode, Trans                                                                                                                                                   string
	Maps                                                                                                                                                              map[string]Value
	ModifiedExplods                                                                                                                                                   []ExplodModification
	NewExplods                                                                                                                                                        []ExplodSpawn
	PalRemapOps                                                                                                                                                       []PalRemapOp
	Targets                                                                                                                                                           []TargetRef
	TargetedBy                                                                                                                                                        []TargetedBy
	ProjContact                                                                                                                                                       ProjContact
	RemovedExplods                                                                                                                                                    []ExplodRemoval
	Reversal                                                                                                                                                          map[string]string
	RoundEnd                                                                                                                                                          RoundEnd
	SysFVars                                                                                                                                                          [maxSysFVars]float32
	TransAlpha                                                                                                                                                        [2]int
}

// context is the opponent as the Context an expression redirected to it
// reads. Fields the snapshot does not carry are zero.
func (o *Opponent) context() Context {
	var c Context
	o.fillContext(&c)
	return c
}

// fillContext sets in c every field context carries; the others are left as
// they are, zero in a Context never written.
func (o *Opponent) fillContext(c *Context) {
	c.FighterState = o.FighterState
	c.Time = o.Time
	c.Anim = o.Anim
	c.PrevStateNo = o.PrevStateNo
	c.Ctrl = o.Ctrl
	c.Standby = o.Standby
	c.Destroyed = o.Destroyed
	c.StateType = o.StateType
	c.MoveType = o.MoveType
	c.GetHit = o.GetHit
	c.MoveContactTime = o.MoveContactTime
	c.HitDefAttr = o.HitDefAttr
	c.InOpponentStates = o.InCustomState
	c.InGuardDist = o.InGuardDist
	c.ReversalAttr = o.ReversalAttr
	c.Consts = o.Consts
	c.LocalScl = o.LocalScl
	c.ScreenLeft = o.ScreenLeft
	c.ScreenRight = o.ScreenRight
	c.Camera = o.Camera
	c.WidthEdge = o.WidthEdge
	c.WidthPlayer = o.WidthPlayer
	c.IkemenChar = o.IkemenChar
	c.MugenVersion = o.MugenVersion
	c.NumProjectiles = o.NumProjectiles
	c.ProjectileIDs = o.ProjectileIDs
	c.ProjectileTotal = o.ProjectileTotal
	c.Name = o.Name
	c.AuthorName = o.AuthorName
	c.IsHelper = o.IsHelper
	c.HelperID, c.HelperSerial = o.HelperID, o.HelperSerial
	c.Helpers = o.Helpers
	// A scratch Context is refilled: what an earlier redirection left stays no longer.
	if o.ParentSnap != nil {
		c.Parent = *o.ParentSnap
		c.Parent.Helpers = o.Helpers
	} else if c.Parent.Valid {
		c.Parent = Opponent{}
	}
	if o.RootSnap != nil {
		c.Root = *o.RootSnap
		c.Root.Helpers = o.Helpers
	} else if c.Root.Valid {
		c.Root = Opponent{}
	}
	c.HitPauseTime = o.HitPauseTime
	c.ActiveCommands = o.ActiveCommands
	c.AnimElapsed = o.AnimElapsed
	c.Anims = o.Anims
	c.OpponentAnims = o.OpponentAnims
	c.AnimFromOpponent = o.AnimFromOpponent
	c.PalNo = o.PalNo
	c.Vars = o.Vars
	c.FVars = o.FVars
	c.SysVars = o.SysVars
	c.Team = o.Team
	c.LifeMax = o.LifeMax
	c.AILevel = o.AILevel
	c.Asserted = o.Asserted
	c.ClsnConsts = o.ClsnConsts
	c.ClsnOfMaker = o.ClsnOfMaker
	c.ComboCount = o.ComboCount
	c.ContactGuarded = o.ContactGuarded
	c.CounterHit = o.CounterHit
	c.CustomDefence = o.CustomDefence
	c.DefenceMulOnHit = o.DefenceMulOnHit
	c.ExplodIDs = o.ExplodIDs
	c.ExplodOwnPal = o.ExplodOwnPal
	c.ExplodSteps = o.ExplodSteps
	c.ExtraVars = o.ExtraVars
	c.FallDefenceMul = o.FallDefenceMul
	c.FirstAttack = o.FirstAttack
	c.GameMode = o.GameMode
	c.GuardCount = o.GuardCount
	c.HitCount = o.HitCount
	c.HitOverridden = o.HitOverridden
	c.HomeSide = o.HomeSide
	c.Maps = o.Maps
	c.ModifiedExplods = o.ModifiedExplods
	c.MoveReversedTime = o.MoveReversedTime
	c.NewExplods = o.NewExplods
	c.NoRedLife = o.NoRedLife
	c.PalRemapOps = o.PalRemapOps
	c.PauseTime = o.PauseTime
	c.SuperTime = o.SuperTime
	c.PauseTrigger = o.PauseTrigger
	c.ProjContact = o.ProjContact
	c.ReceivedDamage = o.ReceivedDamage
	c.ReceivedHits = o.ReceivedHits
	c.RedLife = o.RedLife
	c.RemovedExplods = o.RemovedExplods
	c.Reversal = o.Reversal
	c.RoundEnd = o.RoundEnd
	c.StateOwner = o.StateOwner
	c.SuperDefenceMul = o.SuperDefenceMul
	c.SysFVars = o.SysFVars
	c.Trans = o.Trans
	c.TransAlpha = o.TransAlpha
	c.UniqHitCount = o.UniqHitCount
	c.Targets, c.TargetedBy = o.Targets, o.TargetedBy
}

// redirectKinds are the redirection keywords the parser knows, true for those
// the engine answers. stateowner parses and then fails with "not supported
// yet": the context does not carry who owns the state being run, and reading
// 0 would be wrong.
var redirectKinds = map[string]bool{
	"p2": true, "enemy": true, "enemynear": true, "target": true,
	"root": true, "parent": true, "helper": true, "playerid": true,
	"player": true, "partner": true, "playerindex": true, "stateowner": false,
}

// IsRedirect reports whether word (any case) is a redirection keyword, which
// takes the comma after it (and after its "(index)") as its own.
func IsRedirect(word string) bool {
	_, ok := redirectKinds[strings.ToLower(word)]
	return ok
}

// redirectNode is "p2, trigger", "enemy(n), trigger", "enemyNear(n), trigger"
// or "target(id), trigger": the inner trigger read on another fighter. kind is
// lower-case, arg the optional index (nil when absent).
type redirectNode struct {
	kind  string
	arg   node
	inner node
	// assigns reports a := inside inner, which writes the redirected
	// Context (see evalRedirect).
	assigns bool
}

func (redirectNode) isNode() {}

// hitDefAttrNode is "HitDefAttr = attr" or "HitDefAttr != attr"; reversal
// makes it Ikemen GO's "ReversalDefAttr = attr".
type hitDefAttrNode struct {
	attr     int32
	not      bool
	reversal bool
}

func (hitDefAttrNode) isNode() {}

// evalRedirect reads n.inner on the fighter the redirection names. A
// redirection to a fighter that does not exist reads 0 (Ikemen GO's nil char,
// whose triggers are undefined, bytecode.go:2298-2308).
//
// Any trigger is read on the redirected fighter's snapshot: one the snapshot
// does not carry (its commands, its random draws) reads as a fighter with
// none would, rather than stopping the match.
func evalRedirect(n redirectNode, ctx *Context) (Value, error) {
	if n.kind == "playerid" || n.kind == "player" || n.kind == "playerindex" {
		return evalPlayerRedirect(n, ctx)
	}
	target, found, err := redirectTarget(n, ctx)
	if err != nil || !found {
		return intValue(0), err
	}
	if n.assigns || redirectDepth == len(redirectScratch) {
		redirected := redirectedTo(target, ctx)
		// The fighter's own side (its root, parent or helpers) faces the same
		// opponent in a one-on-one match.
		if n.kind == "root" || n.kind == "parent" || n.kind == "helper" {
			redirected.P2 = ctx.P2
		}
		return evalNode(n.inner, &redirected)
	}
	// Built from nothing a Context of several kilobytes is most of the cost
	// of evaluating a redirection (Felicia's search helper evaluates dozens
	// per run of its state, hundreds of runs per tick), so a redirection
	// that writes nothing reads a Context of its own depth that is only
	// refilled: fillContext sets every field context carries, the rest stay
	// zero because only := and Random write a Context (Random into RandSeed,
	// put back to 0 below) and a redirection with := does not come here.
	scratch := &redirectScratch[redirectDepth]
	target.fillContext(scratch)
	scratch.Round, scratch.GameTime, scratch.Players = ctx.Round, ctx.GameTime, ctx.Players
	scratch.RoundState, scratch.RoundTimer, scratch.RoundTimerMax = ctx.RoundState, ctx.RoundTimer, ctx.RoundTimerMax
	scratch.ReaderScl, scratch.ReaderHitID = ctx.readerScl(), ctx.playerHitID()
	// The fighter's own side (its root, parent or helpers) faces the same
	// opponent in a one-on-one match.
	if n.kind == "root" || n.kind == "parent" || n.kind == "helper" {
		scratch.P2 = ctx.P2
		redirectP2Set[redirectDepth] = true
	} else if redirectP2Set[redirectDepth] {
		scratch.P2 = Opponent{}
		redirectP2Set[redirectDepth] = false
	}
	redirectDepth++
	v, err := evalNode(n.inner, scratch)
	redirectDepth--
	scratch.RandSeed = 0
	return v, err
}

// redirectScratch holds the Contexts redirections read, one per nesting level
// ("Enemy(Root,Var(1)),Facing" has two); redirectDepth is the next free one,
// redirectP2Set whether a level's P2 is set. A level deeper than these is
// built the long way. Unsynchronized: the simulation is single-threaded.
var (
	redirectScratch [4]Context
	redirectDepth   int
	redirectP2Set   [4]bool
)

// redirectedTo is the Context an expression redirected to target reads:
// target as the fighter it is, the match's own state, which reads the same
// from every fighter (the round, the game time, the round state and clock),
// and the players, for the redirections it makes in turn.
func redirectedTo(target Opponent, ctx *Context) Context {
	redirected := target.context()
	redirected.Round, redirected.GameTime, redirected.Players = ctx.Round, ctx.GameTime, ctx.Players
	redirected.RoundState, redirected.RoundTimer, redirected.RoundTimerMax = ctx.RoundState, ctx.RoundTimer, ctx.RoundTimerMax
	redirected.ReaderScl, redirected.ReaderHitID = ctx.readerScl(), ctx.playerHitID()
	return redirected
}

// playerHitID is the id of the hit the fighter, or a helper's player, last took.
func (c *Context) playerHitID() int {
	if c.IsHelper {
		return c.Root.GetHit.HitID
	}
	return c.GetHit.HitID
}

// evalPlayerRedirect is player(n) (the player of that number, char.go:
// 5496-5503), playerid(id) (system.go:1732-1749) and playerindex(i)
// (system.go:1760-1780): the fighter itself, its root for a helper, or
// another player, nothing for any other.
// shortcut: helpers have no id of their own yet.
func evalPlayerRedirect(n redirectNode, ctx *Context) (Value, error) {
	if n.arg == nil {
		return intValue(0), fmt.Errorf("evaluator: %s needs an argument", n.kind)
	}
	v, err := evalNode(n.arg, ctx)
	if err != nil {
		return Value{}, err
	}
	target, self, found := playerRedirectTarget(n.kind, v.Int(), ctx)
	if !found {
		return intValue(0), nil
	}
	if self && !ctx.IsHelper {
		return evalNode(n.inner, ctx)
	}
	if self {
		target = ctx.Root
	}
	redirected := redirectedTo(target, ctx)
	return evalNode(n.inner, &redirected)
}

// playerRedirectTarget is the player a player, playerid or playerindex
// redirection of value names; self when it is the fighter's own.
func playerRedirectTarget(kind string, value int, ctx *Context) (target Opponent, self, found bool) {
	switch kind {
	case "player":
		return ctx.rootAt(value - 1)
	case "playerindex":
		return ctx.playerIndex(value)
	}
	slot, ok := slotOfID(value, ctx.presentSlots())
	if !ok {
		return Opponent{}, false, false
	}
	return ctx.rootAt(slot)
}

// redirectTarget is the Opponent a redirection reads, found false when there is
// none. With one opponent, p2 and enemy(0) and enemyNear(0) are it, enemy(n)
// and enemyNear(n) for n > 0 do not exist (char.go:5428-5462), and target(id)
// is it while it is a target (see isTarget); in a team match the enemies and
// partners come from Players (see Context.nthEnemy, nthNearest, partner). It
// returns the snapshot by value: a pointer into ctx would make ctx escape to
// the heap.
func redirectTarget(n redirectNode, ctx *Context) (target Opponent, found bool, err error) {
	index := 0
	if n.arg != nil {
		v, err := evalNode(n.arg, ctx)
		if err != nil {
			return Opponent{}, false, err
		}
		index = v.Int()
	}
	switch n.kind {
	case "p2":
		found = ctx.P2.Valid
	case "enemy":
		if len(ctx.Players) > 0 {
			target, found = ctx.nthEnemy(index)
			return target, found, nil
		}
		found = ctx.P2.Valid && index == 0
	case "enemynear":
		if len(ctx.Players) > 0 {
			target, found = ctx.nthNearest(index, false)
			return target, found, nil
		}
		found = ctx.P2.Valid && index == 0
	case "target":
		if n.arg == nil {
			index = -1
		}
		target, found = ctx.target(index)
		return target, found, nil
	case "partner":
		target, found = ctx.partner(index)
		return target, found, nil
	case "parent":
		return ctx.Parent, ctx.Parent.Valid, nil
	case "root":
		return ctx.Root, ctx.Root.Valid, nil
	case "helper":
		// helper(id) is the first of the fighter's helpers with that id, helper
		// the first of them (char.go:5383-5410).
		for _, h := range ctx.Helpers {
			if !h.Destroyed && (n.arg == nil || index <= 0 || h.HelperID == index) {
				return ctx.helperWithLiveParent(h), true, nil
			}
		}
		return Opponent{}, false, nil
	}
	return ctx.P2, found, nil
}

// target is the fighter's first target whose last hit carried HitDef id, any when id is
// negative (targetTrigger, char.go:5359-5382), whatever it does in the tick: the engine
// drops those that left their hit states (char.go:10386-10438).
func (c *Context) target(id int) (Opponent, bool) {
	for _, ref := range c.Targets {
		target, ok := c.charOf(ref)
		if ok && (id < 0 || target.GetHit.HitID == id) {
			return target, true
		}
	}
	return Opponent{}, false
}

// charOf is the char a TargetRef names as the fighter reads it. In a one-on-one match the
// other player is its P2.
func (c *Context) charOf(ref TargetRef) (Opponent, bool) {
	player, helpers := c.P2, c.P2.Helpers
	switch {
	case len(c.Players) > 0:
		player, helpers = c.Players[ref.Slot], c.Players[ref.Slot].Helpers
	case ref.Slot == int(c.Side):
		player, helpers = c.Root, c.Helpers
	}
	if ref.Serial == 0 {
		return player, player.Valid
	}
	for _, h := range helpers {
		if h.HelperSerial == ref.Serial && !h.Destroyed {
			return h, true
		}
	}
	return Opponent{}, false
}

// facingSign is the multiplier of a facing-relative X: 1 facing right, -1 left.
func facingSign(f match.Facing) float64 {
	if f == match.FacingRight {
		return 1
	}
	return -1
}

// distSnap is Ikemen GO's snap of a tiny X distance to 0 (char.go:9217).
const distSnap = 0.0001

// distX is Char.distX (char.go:9200-9221): the opponent's X minus the
// fighter's, snapped to 0 when negligible.
func distX(ctx *Context) float64 {
	return distXTo(ctx, &ctx.P2)
}

// DistX is the opponent's distance on X in the fighter's space, not turned to
// its facing: Ikemen GO's distX (char.go:9200-9221).
func DistX(ctx *Context) float64 { return legacyWholeDistance(ctx, distX(ctx)) }

// distXTo is distX to another fighter: both positions in the common space,
// the difference in the reader's (char.go:9200-9221).
func distXTo(ctx *Context, other *Opponent) float64 {
	return distXAt(ctx, other.Position.X, other.Scl())
}

// DistXAtTickStart is DistX with the opponent where the tick began, as the turn
// toward it reads it (Ikemen GO's commandUpdate runs before any fighter acts).
func DistXAtTickStart(ctx *Context) float64 {
	if ctx.P2.HasTickStart {
		return legacyWholeDistance(ctx, distXAt(ctx, ctx.P2.TickStart.X, ctx.P2.Scl()))
	}
	return DistX(ctx)
}

func distXAt(ctx *Context, otherX, otherScl float64) float64 {
	d := match.ToCommon(otherX, otherScl) - match.ToCommon(ctx.Position.X, ctx.Scl())
	d = match.FromCommon(d, ctx.Scl())
	if math.Abs(d) < distSnap {
		return 0
	}
	return d
}

// distY is Char.distY (char.go:9223-9235): the content's Y points down and the
// engine's up, so each Position.Y is negated.
func distY(ctx *Context) float64 {
	return distYTo(ctx, &ctx.P2)
}

func distYTo(ctx *Context, other *Opponent) float64 {
	d := match.ToCommon(ctx.Position.Y, ctx.Scl()) - match.ToCommon(other.Position.Y, other.Scl())
	return match.FromCommon(d, ctx.Scl())
}

// sizeFrontBack is a fighter's size box edges, front and back as positive
// widths: the air box in state type A, the stand box otherwise (Ikemen GO's
// baseSizeBox, char.go:10484-10495), widened by what its Width controllers
// gave this tick: widthPlayer is added to the front and to the back
// (sizeToBox, char.go:10503-10522).
//
// shortcut: the crouch and down boxes (crouch.sizebox, down.sizebox) are not
// read by Constants, so C and L use the stand box. Ikemen GO's defaults give
// all of C and L the stand box too.
func sizeFrontBack(consts *Constants, stateType byte, widthPlayer [2]float64) (front, back float64) {
	if stateType == 'A' {
		front = consts.Lookup("size.air.front").Number
		back = consts.Lookup("size.air.back").Number
	} else {
		front = consts.Lookup("size.ground.front").Number
		back = consts.Lookup("size.ground.back").Number
	}
	return front + widthPlayer[0], back + widthPlayer[1]
}

// bodyDistX is Char.p2BodyDistX over bodyDistX (char.go:9244-9276, 9354-9363),
// in the fighter's facing: the gap between the two size boxes. The fighter's
// reference edge is always its front, the opponent's is its front or back
// depending on which side of the fighter it stands and which way it faces.
func bodyDistX(ctx *Context) float64 {
	dist := distX(ctx)
	facing, oppFacing := facingSign(ctx.Facing), facingSign(ctx.P2.Facing)
	front, _ := sizeFrontBack(ctx.Consts, ctx.StateType, ctx.WidthPlayer)
	oppFront, oppBack := sizeFrontBack(ctx.P2.Consts, ctx.P2.StateType, ctx.P2.WidthPlayer)
	var oppEdge float64
	if (dist*facing >= 0) == (facing != oppFacing) {
		oppEdge = oppFront * oppFacing
	} else {
		oppEdge = -oppBack * oppFacing
	}
	// The opponent's box is in its space: char.go:9263-9272.
	oppEdge = match.FromCommon(match.ToCommon(oppEdge, ctx.P2.Scl()), ctx.Scl())
	return facing * (dist - front*facing + oppEdge)
}

// evalP2Distance evaluates "P2Dist X/Y" and "P2BodyDist X/Y". P2BodyDist Y is
// P2Dist Y: Ikemen GO answers with the size boxes' vertical gap only for an
// Ikemen GO character (char.go:9366-9372), and a character's version is not
// read here; kfm and every MUGEN character take the P2Dist Y branch.
// shortcut: Ikemen GO truncates P2Dist X/Y and P2BodyDist X to an integer
// for a WinMUGEN character (mugenversion major != 1, char.go:9324-9361);
// character does not expose mugenversion yet. Upgrade when it does.
func evalP2Distance(n componentNode, ctx *Context) (Value, error) {
	if n.axis == 'z' {
		return Value{}, fmt.Errorf("evaluator: %s Z is not supported: fighters have no depth", n.name)
	}
	if !ctx.P2.Valid {
		return floatValue(0), nil
	}
	switch {
	case n.axis == 'y':
		return floatValue(legacyWholeDistance(ctx, ctx.toReader(distY(ctx)))), nil
	case n.name == "p2bodydist":
		return floatValue(cutBeforeMugen1(ctx, ctx.toReader(bodyDistX(ctx)))), nil
	}
	return floatValue(legacyWholeDistance(ctx, ctx.toReader(facingSign(ctx.Facing)*distX(ctx)))), nil
}

// legacyWholeDistance is rdDistX and rdDistY's rounding (char.go:9318-9343):
// before Mugen 1.0 the distance is cut to a whole number toward zero, unless
// the character is an Ikemen GO one.
// shortcut: the version read is the fighter's own; in a state of the
// opponent's the owner's counts (stWgi), as TurnOnChange has for IkemenChar.
func legacyWholeDistance(ctx *Context, dist float64) float64 {
	if ctx.IkemenChar {
		return dist
	}
	return cutBeforeMugen1(ctx, dist)
}

// cutBeforeMugen1 cuts dist to a whole number toward zero for a character
// whose mugenversion is not 1.x (p2BodyDistX, char.go:9354-9366, which does it
// to an Ikemen GO character without one as well).
func cutBeforeMugen1(ctx *Context, dist float64) float64 {
	if ctx.MugenVersion[0] == 1 {
		return dist
	}
	// Ikemen GO's distance is a float32: one the engine's float64 leaves a
	// hair under a whole number is that number there.
	return math.Trunc(float64(float32(dist)))
}

// helperWithLiveParent is h as the fighter whose helper it is reads its parent and root:
// the fighter itself, as it stands now, when that is the parent or the root; a parent or
// root that was destroyed is undefined (char.go:5181).
func (c *Context) helperWithLiveParent(h Opponent) Opponent {
	if h.ParentIsOwner || h.RootIsOwner {
		// The player whose helper it is: the reader itself, or, when the reader is another
		// helper, the root it holds, which is the player.
		var live Opponent
		known := false
		if !c.IsHelper {
			live, known = c.Snapshot(), true
		} else if c.Root.Valid {
			live, known = c.Root, true
		}
		if known {
			if h.ParentIsOwner {
				h.ParentSnap = &live
			}
			if h.RootIsOwner {
				h.RootSnap = &live
			}
		}
	}
	if h.ParentSnap != nil && h.ParentSnap.Destroyed {
		h.ParentSnap = nil
	}
	return h
}

// Snapshot is the fighter as another reads it through a redirection: every field
// fillContext carries, as it stands now (the reverse of fillContext).
func (c *Context) Snapshot() Opponent {
	return Opponent{
		Valid: true, FighterState: c.FighterState, Time: c.Time, Anim: c.Anim, PrevStateNo: c.PrevStateNo,
		Ctrl: c.Ctrl, Standby: c.Standby, Destroyed: c.Destroyed, StateType: c.StateType, MoveType: c.MoveType,
		GetHit: c.GetHit, MoveContactTime: c.MoveContactTime, HitDefAttr: c.HitDefAttr,
		ScreenLeft: c.ScreenLeft, ScreenRight: c.ScreenRight, WidthEdge: c.WidthEdge, IkemenChar: c.IkemenChar, MugenVersion: c.MugenVersion,
		WidthPlayer: c.WidthPlayer, Camera: c.Camera, NumProjectiles: c.NumProjectiles,
		ProjectileIDs: c.ProjectileIDs, ProjectileTotal: c.ProjectileTotal, Name: c.Name, AuthorName: c.AuthorName,
		HitPauseTime: c.HitPauseTime, AnimElapsed: c.AnimElapsed, PalNo: c.PalNo, Anims: c.Anims, OpponentAnims: c.OpponentAnims,
		AnimFromOpponent: c.AnimFromOpponent, Helpers: c.Helpers, ActiveCommands: c.ActiveCommands,
		IsHelper: c.IsHelper, HelperID: c.HelperID, HelperSerial: c.HelperSerial, LocalScl: c.LocalScl, InCustomState: c.InOpponentStates,
		InGuardDist: c.InGuardDist, ReversalAttr: c.ReversalAttr, Vars: c.Vars, FVars: c.FVars, SysVars: c.SysVars,
		Consts: c.Consts, Team: c.Team, LifeMax: c.LifeMax,
		AILevel: c.AILevel, Asserted: c.Asserted, ClsnConsts: c.ClsnConsts, ClsnOfMaker: c.ClsnOfMaker, ComboCount: c.ComboCount,
		ContactGuarded: c.ContactGuarded, CounterHit: c.CounterHit, CustomDefence: c.CustomDefence, DefenceMulOnHit: c.DefenceMulOnHit,
		ExplodIDs: c.ExplodIDs, ExplodOwnPal: c.ExplodOwnPal, ExplodSteps: c.ExplodSteps, ExtraVars: c.ExtraVars, FallDefenceMul: c.FallDefenceMul,
		FirstAttack: c.FirstAttack, GameMode: c.GameMode, GuardCount: c.GuardCount, HitCount: c.HitCount, HitOverridden: c.HitOverridden,
		HomeSide: c.HomeSide, Maps: c.Maps, ModifiedExplods: c.ModifiedExplods, MoveReversedTime: c.MoveReversedTime,
		NewExplods: c.NewExplods, NoRedLife: c.NoRedLife, PalRemapOps: c.PalRemapOps, PauseTime: c.PauseTime, SuperTime: c.SuperTime,
		PauseTrigger: c.PauseTrigger, ProjContact: c.ProjContact, ReceivedDamage: c.ReceivedDamage, ReceivedHits: c.ReceivedHits,
		RedLife: c.RedLife, RemovedExplods: c.RemovedExplods, Reversal: c.Reversal, RoundEnd: c.RoundEnd, StateOwner: c.StateOwner,
		SuperDefenceMul: c.SuperDefenceMul, SysFVars: c.SysFVars, Trans: c.Trans, TransAlpha: c.TransAlpha, UniqHitCount: c.UniqHitCount,
		Targets: c.Targets, TargetedBy: c.TargetedBy,
	}
}
