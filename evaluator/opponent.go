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
	// OverKO is Context.OverKO: nobody has it for P2 any more.
	OverKO bool
	// Destroyed is a helper that ran DestroySelf this tick: Ikemen GO skips it in
	// numhelper and in helper(id) from then on (char.go:6168-6173, 5236-5239).
	Destroyed           bool
	StateType, MoveType byte
	// Physics, PrevStateType, PrevMoveType, PrevAnim, AirJumpCount and Texts are what the triggers of these names
	// and NumText read.
	Physics, PrevStateType, PrevMoveType byte
	PrevAnim                             int
	AirJumpCount                         int32
	Texts                                []Text
	// AttackMuls are its attack multipliers, for AttackMul.
	AttackMuls      AttackMuls
	GetHit          GetHit
	MoveContactTime int
	HitDefAttr      int32
	HitDefWritten   map[string]string
	HitDefGuardDist [2]float64
	// ScreenLeft, ScreenRight, Body and IkemenChar are what its edge
	// distances read.
	ScreenLeft, ScreenRight float64
	Body                    Body
	IkemenChar              bool
	// MugenVersion is its Context.MugenVersion.
	MugenVersion [2]int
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
	Sheet                            SpriteSheet
	SpriteRemaps                     *SpriteRemaps
	PalRemaps                        PalRemaps
	OwnStates                        StateLookup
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
	// MadeOrder is its Context.MadeOrder.
	MadeOrder int
	// MadeWith, PlayerType and KeyCtrl are its Context's.
	MadeWith   HelperParams
	PlayerType bool
	KeyCtrl    [3]bool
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
	// HitBy and UnhittableTime are what HitByAttr reads, MoveHit and CornerVelOff MoveHitVar.
	HitBy          [8]HitBySlot
	UnhittableTime int
	MoveHit        MoveHit
	CornerVelOff   float64
	// Vars, FVars and SysVars are what var(n), fvar(n) and sysvar(n) read
	// through a redirection (root,var(5) in a helper's states).
	Vars    [maxVars]int
	FVars   [maxFVars]float32
	SysVars [maxSysVars]int
	// Consts is the opponent's constants, for its size box and Const(...).
	Consts *Constants
	// Defence, SprPriority and LayerNo are the Context's.
	Defence              float64
	SprPriority, LayerNo int
	// Team is its place in its team (PlayerNo, TeamSize, partner(n) read
	// through a redirection).
	Team TeamInfo
	// LifeMax is its life max in this match, for LifeMax through a
	// redirection.
	LifeMax int
	// What follows is the Context fields of the same name, which its triggers read
	// (HitCount, NumExplod, SysFvar, IsAsserted, Map, NumTarget...).
	AILevel, CustomDefence, FallDefenceMul, SuperDefenceMul                                                                                                                              float64
	Asserted                                                                                                                                                                             AssertFlags
	ClsnConsts                                                                                                                                                                           *Constants
	ClsnOfMaker, ContactGuarded, CounterHit, DefenceMulOnHit, FirstAttack, HitOverridden, Ikemen100Bugs, NoRedLife                                                                       bool
	ComboCount, GuardCount, HitCount, HomeSide, MatchNo, MoveReversedTime, PauseTime, SuperTime, PauseTrigger, ReceivedDamage, ReceivedHits, RedLife, RunOrder, StateOwner, UniqHitCount int
	ExplodIDs                                                                                                                                                                            []int
	ExplodOwnPal                                                                                                                                                                         []bool
	ExplodSteps                                                                                                                                                                          []ExplodStep
	ExtraVars                                                                                                                                                                            map[extraVarKey]float64
	GameMode, Trans                                                                                                                                                                      string
	Maps                                                                                                                                                                                 map[string]Value
	Stun
	InputTimes     InputTimes
	Drawn          DrawnAnim
	DrawOffset     [2]float64
	AngleDraw      bool
	AngleDrawScale [2]float64

	Angle, AngleX, AngleY float64
	IkemenVersion         [3]uint16
	DisplayName           string
	BGPalFX               match.BGPalFX
	ModifiedExplods       []ExplodModification
	NewExplods            []ExplodSpawn
	PalRemapOps           []PalRemapOp
	Targets               []TargetRef
	TargetedBy            []TargetedBy
	ProjContact           ProjContact
	RemovedExplods        []ExplodRemoval
	Reversal              map[string]string
	RoundEnd              RoundEnd
	SysFVars              [maxSysFVars]float32
	TransAlpha            [2]int
}

// FighterCopies counts the copies of a fighter made for another to read: each Snapshot and each
// Context filled from an Opponent, 3 KB or more apiece. Unsynchronized, as the simulation is; the
// matches of samematch read it to check that a change does not make more of them (docs/tick-cost.md).
var FighterCopies int

// fillContext sets in c every field context carries; the others are left as
// they are, zero in a Context never written.
func (o *Opponent) fillContext(c *Context) {
	FighterCopies++
	c.FighterState = o.FighterState
	c.Time = o.Time
	c.Anim = o.Anim
	c.PrevStateNo = o.PrevStateNo
	c.Ctrl = o.Ctrl
	c.Standby = o.Standby
	c.OverKO = o.OverKO
	c.Destroyed = o.Destroyed
	c.StateType = o.StateType
	c.MoveType = o.MoveType
	c.Physics = o.Physics
	c.PrevStateType = o.PrevStateType
	c.PrevMoveType = o.PrevMoveType
	c.PrevAnim = o.PrevAnim
	c.AirJumpCount = o.AirJumpCount
	c.Texts = o.Texts
	c.AttackMuls = o.AttackMuls
	c.GetHit = o.GetHit
	c.MoveContactTime = o.MoveContactTime
	c.HitDefAttr, c.HitDefWritten, c.HitDefGuardDist = o.HitDefAttr, o.HitDefWritten, o.HitDefGuardDist
	c.InOpponentStates = o.InCustomState
	c.OutOfState = true
	c.InGuardDist = o.InGuardDist
	c.ReversalAttr = o.ReversalAttr
	c.HitBy, c.UnhittableTime = o.HitBy, o.UnhittableTime
	c.MoveHit, c.CornerVelOff = o.MoveHit, o.CornerVelOff
	c.Consts = o.Consts
	c.LocalScl = o.LocalScl
	c.ScreenLeft = o.ScreenLeft
	c.ScreenRight = o.ScreenRight
	c.Camera = o.Camera
	c.Body = o.Body
	c.IkemenChar = o.IkemenChar
	c.MugenVersion = o.MugenVersion
	c.NumProjectiles = o.NumProjectiles
	c.ProjectileIDs = o.ProjectileIDs
	c.ProjectileTotal = o.ProjectileTotal
	c.Name = o.Name
	c.AuthorName = o.AuthorName
	c.IsHelper = o.IsHelper
	c.HelperID, c.HelperSerial, c.MadeOrder = o.HelperID, o.HelperSerial, o.MadeOrder
	c.MadeWith, c.PlayerType, c.KeyCtrl = o.MadeWith, o.PlayerType, o.KeyCtrl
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
	c.OwnStates = o.OwnStates
	c.OpponentAnims = o.OpponentAnims
	c.Sheet = o.Sheet
	c.SpriteRemaps, c.PalRemaps = o.SpriteRemaps, o.PalRemaps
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
	c.RunOrder, c.Drawn, c.DrawOffset = o.RunOrder, o.Drawn, o.DrawOffset
	c.Angle, c.AngleX, c.AngleY = o.Angle, o.AngleX, o.AngleY
	c.AngleDraw, c.AngleDrawScale = o.AngleDraw, o.AngleDrawScale
	c.IkemenVersion, c.DisplayName = o.IkemenVersion, o.DisplayName
	c.HomeSide, c.MatchNo = o.HomeSide, o.MatchNo
	c.Defence, c.SprPriority, c.LayerNo = o.Defence, o.SprPriority, o.LayerNo
	c.Ikemen100Bugs = o.Ikemen100Bugs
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
	c.Stun, c.InputTimes, c.BGPalFX = o.Stun, o.InputTimes, o.BGPalFX
	c.SuperDefenceMul = o.SuperDefenceMul
	c.SysFVars = o.SysFVars
	c.Trans = o.Trans
	c.TransAlpha = o.TransAlpha
	c.UniqHitCount = o.UniqHitCount
	c.Targets, c.TargetedBy = o.Targets, o.TargetedBy
}

// redirectKinds are the redirection keywords.
var redirectKinds = map[string]bool{
	"p2": true, "enemy": true, "enemynear": true, "target": true,
	"root": true, "parent": true, "helper": true, "playerid": true,
	"player": true, "partner": true, "playerindex": true, "stateowner": true, "helperindex": true,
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
	// Context (see enterRedirect).
	assigns bool
	// reads is what inner reads of the enemies of the fighter it is redirected to.
	reads redirectedP2
}

func (redirectNode) isNode() {}

// hitDefAttrNode is "HitDefAttr = attr" or "HitDefAttr != attr", or the same comparison of another attr.
type hitDefAttrNode struct {
	attr int32
	not  bool
	of   attrSource
}

// attrSource is whose attr a hitDefAttrNode compares.
type attrSource int

const (
	attrOfHitDef      attrSource = iota // HitDefAttr
	attrOfReversalDef                   // Ikemen GO's ReversalDefAttr
	attrOfHitTaken                      // Ikemen GO's GetHitVar(attr)
)

func (hitDefAttrNode) isNode() {}

// compileRedirect reads n.inner on the fighter the redirection names. A
// redirection to a fighter that does not exist reads 0 (Ikemen GO's nil char,
// whose triggers are undefined, bytecode.go:2298-2308).
//
// Any trigger is read on the redirected fighter's snapshot: one the snapshot
// does not carry (its commands, its random draws) reads as a fighter with
// none would, rather than stopping the match.
func compileRedirect(n redirectNode) code {
	if n.namesPlayer() && n.arg == nil {
		return failing(fmt.Errorf("evaluator: %s needs an argument", n.kind))
	}
	return redirectTo(n, compile(withReadersArgs(n.inner)), n.p2Kind())
}

// redirectedP2 is where the P2 of a fighter read through a redirection comes from.
type redirectedP2 int

const (
	// noP2 leaves it without one: the expression does not read it.
	noP2 redirectedP2 = iota
	// readersP2 is the reader's own: its root, parent and helpers face the same opponent in a
	// one-on-one match.
	readersP2
	// ownP2 is the enemy nearest to it, looked for from it (p2, v1.0.0, char.go:5136-5146).
	ownP2
	// ownEnemy is the same, KO or not (enemyNear, char.go:14290-14293).
	ownEnemy
)

func (n redirectNode) p2Kind() redirectedP2 {
	if n.kind == "root" || n.kind == "parent" || n.kind == "helper" || n.kind == "helperindex" {
		return readersP2
	}
	return n.reads
}

// namesPlayer reports a redirection to a player by its number, id or index.
func (n redirectNode) namesPlayer() bool {
	return n.kind == "playerid" || n.kind == "player" || n.kind == "playerindex" || n.kind == "helperindex"
}

// redirectTo is inner evaluated on the fighter n names, undefined when there is
// none. p2 is the P2 that fighter has meanwhile.
func redirectTo(n redirectNode, inner code, p2 redirectedP2) code {
	index := constant(intValue(0))
	if n.arg != nil {
		index = compile(n.arg)
	}
	if index.read != nil && inner.onOpponent != nil {
		return reading(compared(n, index, func(ctx *Context) Value {
			target, self := redirectTarget(n, index.read(ctx).Int(), ctx)
			if self {
				return inner.read(ctx)
			}
			if target == nil {
				return undefined
			}
			return inner.onOpponent(target)
		}))
	}
	if index.read != nil && inner.read != nil {
		return reading(compared(n, index, func(ctx *Context) Value {
			target, self := redirectTarget(n, index.read(ctx).Int(), ctx)
			if self {
				return inner.read(ctx)
			}
			if target == nil {
				return undefined
			}
			v := inner.read(enterRedirect(target, ctx, p2))
			redirectDepth--
			return v
		}))
	}
	indexRun, innerRun := index.asRun(), inner.asRun()
	return running(func(ctx *Context) (Value, error) {
		idx, err := indexRun(ctx)
		if err != nil {
			return Value{}, err
		}
		target, self := redirectTarget(n, idx.Int(), ctx)
		if self {
			return innerRun(ctx)
		}
		if target == nil {
			return undefined, nil
		}
		redirected := enterRedirect(target, ctx, p2)
		v, err := innerRun(redirected)
		redirectDepth--
		redirected.RandSeed = 0
		if n.assigns {
			*redirected = Context{}
		}
		return v, err
	})
}

// enterRedirect is the Context an expression redirected to target reads:
// target as the fighter it is, the match's own state, which reads the same
// from every fighter (the round, the game time, the round state and clock),
// and the players, for the redirections it makes in turn. The caller takes one
// off redirectDepth when the expression is done.
//
// Built from nothing a Context of several kilobytes is most of the cost of
// evaluating a redirection (Felicia's search helper evaluates dozens per run
// of its state, hundreds of runs per tick), so each depth has a Context that is
// only refilled: fillContext sets every field a snapshot carries, the rest stay
// zero because only := and Random write a Context, and the caller clears what
// they wrote.
func enterRedirect(target *Opponent, ctx *Context, p2 redirectedP2) *Context {
	if redirectDepth == len(redirectContexts) {
		redirectContexts = append(redirectContexts, &redirectContext{})
	}
	if ctx.ReaderScl == 0 {
		redirectRunner = ctx
	}
	level := redirectContexts[redirectDepth]
	redirectDepth++
	redirected := &level.Context
	target.fillContext(redirected)
	redirected.Round, redirected.RoundStart, redirected.GameTime, redirected.Players = ctx.Round, ctx.RoundStart, ctx.GameTime, ctx.Players
	redirected.Score, redirected.ScoreBefore = ctx.Score, ctx.ScoreBefore
	redirected.RoundState, redirected.RoundTimer, redirected.RoundTimerMax = ctx.RoundState, ctx.RoundTimer, ctx.RoundTimerMax
	redirected.MatchInfo, redirected.SpecialFlags = ctx.MatchInfo, ctx.SpecialFlags
	redirected.ReaderScl, redirected.ReaderHitID = ctx.readerScl(), ctx.playerHitID()
	redirected.ReaderIsIkemen = ctx.readerIsIkemen()
	switch {
	case p2 == readersP2:
		redirected.P2 = ctx.CurrentP2()
	case p2 != noP2:
		redirected.P2 = enemyOf(redirected, ctx, p2 == ownP2)
	case level.hasP2:
		redirected.P2 = Opponent{}
	}
	level.hasP2 = p2 != noP2
	return redirected
}

// redirectRunner is the fighter whose expression the redirections in progress are part of.
var redirectRunner *Context

// runner is the fighter whose expression is being read, itself or the one that redirected to this Context: the only one
// that sees every other.
func (c *Context) runner() *Context {
	if c.ReaderScl != 0 {
		return redirectRunner
	}
	return c
}

// enemyOf is the enemy nearest to redirected, a fighter reader looks at: the player of the reader itself
// in a one-on-one match seen from the other side. With standing one that is KO does not count, as for
// the P2; none without such an enemy.
func enemyOf(redirected, reader *Context, standing bool) Opponent {
	if len(reader.Players) == 0 {
		if redirected.Side == reader.Side {
			return reader.P2
		}
		return playerOf(reader, standing)
	}
	slots, count := redirected.sortedEnemies(standing)
	if count == 0 {
		return Opponent{}
	}
	if slots[0] == reader.selfSlot() {
		return playerOf(reader, standing)
	}
	return reader.Players[slots[0]]
}

// playerOf is the player of the reader, its root for a helper, as it stands now; with standing, none
// once it is KO, which leaves it out of the P2 of its enemies.
func playerOf(reader *Context, standing bool) Opponent {
	player := reader.Root
	if !reader.IsHelper {
		player = reader.Snapshot()
	}
	if standing && player.OverKO {
		return Opponent{}
	}
	return player
}

// playerHitID is the id of the hit the fighter, or a helper's player, last took.
func (c *Context) playerHitID() int {
	if c.IsHelper {
		return c.Root.GetHit.HitID
	}
	return c.GetHit.HitID
}

// redirectContext is the Context the redirections of one nesting level read
// ("Enemy(Root,Var(1)),Facing" has two), hasP2 whether its P2 is set.
type redirectContext struct {
	Context
	hasP2 bool
}

// redirectContexts are those of each level, redirectDepth the next free one.
// Unsynchronized: the simulation is single-threaded.
var (
	redirectContexts []*redirectContext
	redirectDepth    int
)

// redirectTarget is the fighter a redirection of the given index names, nil for
// none. self is a player, playerid or playerindex that names the fighter itself,
// which reads its own Context.
//
// With one opponent, p2 and enemy(0) and enemyNear(0) are it, enemy(n)
// and enemyNear(n) for n > 0 do not exist (char.go:5428-5462), and target(id)
// is it while it is a target (see Context.target); in a team match the enemies
// and partners come from Players (see Context.nthEnemy, nthNearest, partner).
func redirectTarget(n redirectNode, index int, ctx *Context) (target *Opponent, self bool) {
	switch n.kind {
	case "playerid", "player", "playerindex":
		return playerRedirectTarget(n.kind, index, ctx)
	case "stateowner":
		return ctx.stateOwner()
	case "helperindex":
		return ctx.descendant(index)
	case "enemy":
		if len(ctx.Players) > 0 {
			return ctx.nthEnemy(index), false
		}
		if index != 0 {
			return nil, false
		}
	case "enemynear":
		if len(ctx.Players) > 0 {
			return ctx.nthNearest(index, false), false
		}
		if index != 0 {
			return nil, false
		}
	case "target":
		if n.arg == nil {
			index = -1
		}
		return ctx.target(index), false
	case "partner":
		return ctx.partner(index), false
	case "parent":
		return ifValid(&ctx.Parent), false
	case "root":
		return ifValid(&ctx.Root), false
	case "helper":
		// helper(id) is the first of the fighter's helpers with that id, helper
		// the first of them (char.go:5383-5410).
		for i := range ctx.Helpers {
			h := &ctx.Helpers[i]
			if !h.Destroyed && (n.arg == nil || index <= 0 || h.HelperID == index) {
				return ctx.helperWithLiveParent(h), false
			}
		}
		return nil, false
	}
	if n.kind == "p2" && ctx.P2Last {
		return nil, false
	}
	return ifValid(&ctx.P2), false
}

// CurrentP2 is the fighter's P2, not valid when it has none (p2, v1.0.0, char.go:5178-5188).
func (c *Context) CurrentP2() Opponent {
	if c.P2Last {
		return Opponent{}
	}
	return c.P2
}

func (c *Context) hasP2() bool { return c.P2.Valid && !c.P2Last }

func ifValid(o *Opponent) *Opponent {
	if !o.Valid {
		return nil
	}
	return o
}

// playerRedirectTarget is player(n) (the player of that number, char.go:
// 5496-5503), playerid(id) (system.go:1732-1749) and playerindex(i)
// (system.go:1760-1780): the fighter itself (self), its root for a helper, or
// another player, nil for any other. playerid also names a helper, of any player.
func playerRedirectTarget(kind string, value int, ctx *Context) (target *Opponent, self bool) {
	found := false
	switch kind {
	case "player":
		target, self, found = ctx.rootAt(value - 1)
	case "playerindex":
		target, self, found = ctx.playerIndex(value)
	default:
		slot, ok := slotOfID(value, ctx.presentSlots(), ctx.Team.Joined)
		if !ok {
			return ctx.helperOfID(value)
		}
		target, self, found = ctx.rootAt(slot)
	}
	if !found {
		return nil, false
	}
	if self && ctx.IsHelper {
		return &ctx.Root, false
	}
	return target, self
}

// target is the fighter's first target whose last hit carried HitDef id, any when id is
// negative (targetTrigger, char.go:5359-5382), whatever it does in the tick: the engine
// drops those that left their hit states (char.go:10386-10438). It is nil when there is none.
func (c *Context) target(id int) *Opponent {
	for _, ref := range c.Targets {
		target := c.charOf(ref)
		if target != nil && (id < 0 || target.GetHit.HitID == id) {
			return target
		}
	}
	return nil
}

// charOf is the char a TargetRef names as the fighter reads it, nil for none. In a
// one-on-one match the other player is its P2.
func (c *Context) charOf(ref TargetRef) *Opponent {
	player, helpers := &c.P2, c.P2.Helpers
	switch {
	case len(c.Players) > 0:
		player, helpers = &c.Players[ref.Slot], c.Players[ref.Slot].Helpers
	case ref.Slot == int(c.Side):
		player, helpers = &c.Root, c.Helpers
	}
	if ref.Serial == 0 {
		return ifValid(player)
	}
	for i := range helpers {
		h := &helpers[i]
		if h.HelperSerial == ref.Serial && !h.Destroyed {
			return h
		}
	}
	return nil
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
	d := match.ToCommon(otherX, otherScl) - DistancePlace(ctx, binderSeen(ctx)).X
	d = match.FromCommon(d, ctx.Scl())
	if math.Abs(d) < distSnap {
		return 0
	}
	return d
}

// DistancePlace is where the distances of a fighter are counted from, in the common space, y up: its place or, for
// one of a MUGEN character's states that a bind holds, the place its binder will give it (distX and distY, v1.0.0,
// char.go:8977-9012; the match riesz-maab-moves-1, tick 790).
func DistancePlace(ctx *Context, binder Placement) match.Position {
	place := match.Position{X: match.ToCommon(ctx.Position.X, ctx.Scl()), Y: match.ToCommon(ctx.Position.Y, ctx.Scl())}
	if !binder.Valid || ctx.RunsIkemenStates() {
		return place
	}
	var offset match.Position
	switch {
	case ctx.GetHit.Bind.Held:
		offset = match.Position{X: ctx.GetHit.Bind.X, Y: ctx.GetHit.Bind.Y}
	case ctx.Bind.Time != 0:
		offset = match.Position{X: match.ToCommon(ctx.Bind.Pos[0], ctx.Scl()), Y: -match.ToCommon(ctx.Bind.Pos[1], ctx.Scl())}
	default:
		return place
	}
	return match.Position{
		X: match.ToCommon(binder.Position.X, binder.Scl) + facingSign(binder.Facing)*offset.X,
		Y: match.ToCommon(binder.Position.Y, binder.Scl) + offset.Y,
	}
}

// binderSeen is what a fighter, or one read through a redirection, reads of the one that binds it.
func binderSeen(ctx *Context) Placement {
	bind := &ctx.GetHit.Bind
	var binder *Opponent
	switch {
	case bind.Held:
		binder = ctx.charOf(TargetRef{Slot: bind.Slot, Serial: bind.Serial})
	case ctx.Bind.Time == 0:
		return Placement{}
	case ctx.Bind.Root:
		binder = &ctx.Root
	default:
		binder = &ctx.Parent
	}
	if binder == nil {
		return Placement{}
	}
	return placementOf(binder)
}

// distY is Char.distY (char.go:9223-9235): the content's Y points down and the
// engine's up, so each Position.Y is negated.
func distY(ctx *Context) float64 {
	return distYTo(ctx, &ctx.P2)
}

func distYTo(ctx *Context, other *Opponent) float64 {
	d := DistancePlace(ctx, binderSeen(ctx)).Y - match.ToCommon(other.Position.Y, other.Scl())
	return match.FromCommon(d, ctx.Scl())
}

// bodyDistX is Char.p2BodyDistX over bodyDistX (v1.0.0, char.go:9021-9052, 9125-9135),
// in the fighter's facing: the gap between the two size boxes. The fighter's
// reference edge is always its front, the opponent's is its front or back
// depending on which side of the fighter it stands and which way it faces.
func bodyDistX(ctx *Context) float64 {
	dist := distX(ctx)
	facing, oppFacing := facingSign(ctx.Facing), facingSign(ctx.P2.Facing)
	front, _ := ctx.Body.Widths(ctx.Consts, ctx.Scl())
	oppFront, oppBack := ctx.P2.Body.Widths(ctx.P2.Consts, ctx.P2.Scl())
	var oppEdge float64
	if (dist*facing >= 0) == (facing != oppFacing) {
		oppEdge = oppFront * oppFacing
	} else {
		oppEdge = -oppBack * oppFacing
	}
	// The opponent's box is in its space: char.go:9041-9048.
	oppEdge = match.FromCommon(match.ToCommon(oppEdge, ctx.P2.Scl()), ctx.Scl())
	return facing * (dist - front*facing + oppEdge)
}

// bodyDistY is the gap between the two size boxes up and down, 0 when they face each other, positive when the
// opponent is below, in the space of the fighter that reads it (v1.0.0, char.go:9052-9072).
func bodyDistY(ctx *Context) float64 {
	above, below := ctx.Body.Heights(ctx.Consts, ctx.Scl())
	oppAbove, oppBelow := ctx.P2.Body.Heights(ctx.P2.Consts, ctx.P2.Scl())
	top, bottom := match.ToCommon(ctx.Position.Y+above, ctx.Scl()), match.ToCommon(ctx.Position.Y-below, ctx.Scl())
	oppTop, oppBottom := match.ToCommon(ctx.P2.Position.Y+oppAbove, ctx.P2.Scl()), match.ToCommon(ctx.P2.Position.Y-oppBelow, ctx.P2.Scl())
	switch {
	case bottom > oppTop:
		return match.FromCommon(bottom-oppTop, ctx.Scl())
	case top < oppBottom:
		return match.FromCommon(top-oppBottom, ctx.Scl())
	}
	return 0
}

// compileP2Distance is "P2Dist X/Y" and "P2BodyDist X/Y". P2BodyDist Y is
// P2Dist Y in the states of a MUGEN character, the gap between the size boxes in those
// of an Ikemen GO one (v1.0.0, char.go:9137-9145).
// shortcut: Ikemen GO truncates P2Dist X/Y and P2BodyDist X to an integer
// for a WinMUGEN character (mugenversion major != 1, char.go:9324-9361);
// character does not expose mugenversion yet. Upgrade when it does.
func compileP2Distance(n componentNode) code {
	if n.axis == 'z' {
		return failing(fmt.Errorf("evaluator: %s Z is not supported: fighters have no depth", n.name))
	}
	distance := func(ctx *Context) float64 {
		return legacyWholeDistance(ctx, ctx.toReader(facingSign(ctx.Facing)*distX(ctx)))
	}
	switch {
	case n.axis == 'y':
		distance = func(ctx *Context) float64 {
			if n.name == "p2bodydist" && ctx.readerIsIkemen() {
				return ctx.toReader(bodyDistY(ctx))
			}
			return legacyWholeDistance(ctx, ctx.toReader(distY(ctx)))
		}
	case n.name == "p2bodydist":
		distance = func(ctx *Context) float64 { return cutBeforeMugen1(ctx, ctx.toReader(bodyDistX(ctx))) }
	}
	return reading(func(ctx *Context) Value {
		if !ctx.hasP2() {
			return undefined
		}
		return floatValue(distance(ctx))
	})
}

// legacyWholeDistance is rdDistX and rdDistY's rounding (char.go:9318-9343):
// before Mugen 1.0 the distance is cut to a whole number toward zero, unless
// the character is an Ikemen GO one. The version is that of the states' owner.
func legacyWholeDistance(ctx *Context, dist float64) float64 {
	if ctx.RunsIkemenStates() {
		return dist
	}
	return cutBeforeMugen1(ctx, dist)
}

// cutBeforeMugen1 cuts dist to a whole number toward zero for a character
// whose mugenversion is not 1.x (p2BodyDistX, char.go:9354-9366, which does it
// to an Ikemen GO character without one as well).
func cutBeforeMugen1(ctx *Context, dist float64) float64 {
	if ctx.StatesMugenVersion()[0] == 1 {
		return dist
	}
	// Ikemen GO's distance is a float32: one the engine's float64 leaves a
	// hair under a whole number is that number there.
	return math.Trunc(float64(float32(dist)))
}

// helperWithLiveParent is h as the fighter whose helper it is reads its parent and root:
// the fighter itself, as it stands now, when that is the parent or the root; a parent or
// root that was destroyed is undefined (char.go:5181).
// The result is only valid until the next call.
func (c *Context) helperWithLiveParent(h *Opponent) *Opponent {
	var live *Opponent
	if h.ParentIsOwner || h.RootIsOwner {
		live = c.ownerOfHelpers()
	}
	parentGone := h.ParentSnap != nil && h.ParentSnap.Destroyed
	if live == nil && !parentGone {
		return h
	}
	readHelper = *h
	if live != nil && h.ParentIsOwner {
		readHelper.ParentSnap = live
	}
	if live != nil && h.RootIsOwner {
		readHelper.RootSnap = live
	}
	if readHelper.ParentSnap != nil && readHelper.ParentSnap.Destroyed {
		readHelper.ParentSnap = nil
	}
	return &readHelper
}

// ownerOfHelpers is the player whose helpers the fighter reads, as it stands now:
// the fighter itself, or, when it is another helper, the root it holds, which is the
// player; nil when it holds none. It is a copy, never a pointer into c: readHelper, which
// stays from one evaluation to the next, points to it and would keep c.
func (c *Context) ownerOfHelpers() *Opponent {
	if !c.IsHelper {
		liveOwner = c.Snapshot()
		return &liveOwner
	}
	if !c.Root.Valid {
		return nil
	}
	liveOwner = c.Root
	return &liveOwner
}

// readHelper is the helper a redirection reads and liveOwner the player whose helper
// it is, when they are not read where they stand.
var readHelper, liveOwner Opponent

// Snapshot is the fighter as another reads it through a redirection: every field
// fillContext carries, as it stands now (the reverse of fillContext).
func (c *Context) Snapshot() Opponent {
	FighterCopies++
	return Opponent{
		Valid: true, FighterState: c.FighterState, Time: c.Time, Anim: c.Anim, PrevStateNo: c.PrevStateNo,
		Ctrl: c.Ctrl, Standby: c.Standby, OverKO: c.OverKO, Destroyed: c.Destroyed, StateType: c.StateType, MoveType: c.MoveType,
		Physics: c.Physics, PrevStateType: c.PrevStateType, PrevMoveType: c.PrevMoveType, PrevAnim: c.PrevAnim,
		Defence: c.Defence, SprPriority: c.SprPriority, LayerNo: c.LayerNo,
		AirJumpCount: c.AirJumpCount, Texts: c.Texts, AttackMuls: c.AttackMuls,
		GetHit: c.GetHit, MoveContactTime: c.MoveContactTime, HitDefAttr: c.HitDefAttr, HitDefWritten: c.HitDefWritten, HitDefGuardDist: c.HitDefGuardDist,
		ScreenLeft: c.ScreenLeft, ScreenRight: c.ScreenRight, Body: c.Body, IkemenChar: c.IkemenChar, MugenVersion: c.MugenVersion,
		Camera: c.Camera, NumProjectiles: c.NumProjectiles,
		ProjectileIDs: c.ProjectileIDs, ProjectileTotal: c.ProjectileTotal, Name: c.Name, AuthorName: c.AuthorName,
		HitPauseTime: c.HitPauseTime, AnimElapsed: c.AnimElapsed, PalNo: c.PalNo, Anims: c.Anims, OwnStates: c.OwnStates, OpponentAnims: c.OpponentAnims, Sheet: c.Sheet, SpriteRemaps: c.SpriteRemaps, PalRemaps: c.PalRemaps,
		AnimFromOpponent: c.AnimFromOpponent, Helpers: c.Helpers, ActiveCommands: c.ActiveCommands,
		IsHelper: c.IsHelper, HelperID: c.HelperID, HelperSerial: c.HelperSerial, MadeOrder: c.MadeOrder, MadeWith: c.MadeWith, PlayerType: c.PlayerType, KeyCtrl: c.KeyCtrl, LocalScl: c.LocalScl, InCustomState: c.InOpponentStates,
		InGuardDist: c.InGuardDist, ReversalAttr: c.ReversalAttr, HitBy: c.HitBy, UnhittableTime: c.UnhittableTime, MoveHit: c.MoveHit, CornerVelOff: c.CornerVelOff, Vars: c.Vars, FVars: c.FVars, SysVars: c.SysVars,
		Consts: c.Consts, Team: c.Team, LifeMax: c.LifeMax,
		AILevel: c.AILevel, Asserted: c.Asserted, ClsnConsts: c.ClsnConsts, ClsnOfMaker: c.ClsnOfMaker, ComboCount: c.ComboCount,
		ContactGuarded: c.ContactGuarded, CounterHit: c.CounterHit, CustomDefence: c.CustomDefence, DefenceMulOnHit: c.DefenceMulOnHit,
		ExplodIDs: c.ExplodIDs, ExplodOwnPal: c.ExplodOwnPal, ExplodSteps: c.ExplodSteps, ExtraVars: c.ExtraVars, FallDefenceMul: c.FallDefenceMul,
		FirstAttack: c.FirstAttack, GameMode: c.GameMode, GuardCount: c.GuardCount, HitCount: c.HitCount, HitOverridden: c.HitOverridden, RunOrder: c.RunOrder, Drawn: c.Drawn, DrawOffset: c.DrawOffset,
		Angle: c.Angle, AngleX: c.AngleX, AngleY: c.AngleY, AngleDraw: c.AngleDraw, AngleDrawScale: c.AngleDrawScale, IkemenVersion: c.IkemenVersion, DisplayName: c.DisplayName,
		HomeSide: c.HomeSide, Ikemen100Bugs: c.Ikemen100Bugs, Maps: c.Maps, MatchNo: c.MatchNo, ModifiedExplods: c.ModifiedExplods, MoveReversedTime: c.MoveReversedTime,
		NewExplods: c.NewExplods, NoRedLife: c.NoRedLife, PalRemapOps: c.PalRemapOps, PauseTime: c.PauseTime, SuperTime: c.SuperTime,
		PauseTrigger: c.PauseTrigger, ProjContact: c.ProjContact, ReceivedDamage: c.ReceivedDamage, ReceivedHits: c.ReceivedHits,
		RedLife: c.RedLife, RemovedExplods: c.RemovedExplods, Reversal: c.Reversal, RoundEnd: c.RoundEnd, StateOwner: c.StateOwner,
		SuperDefenceMul: c.SuperDefenceMul, SysFVars: c.SysFVars, Trans: c.Trans, TransAlpha: c.TransAlpha, UniqHitCount: c.UniqHitCount,
		Stun: c.Stun, InputTimes: c.InputTimes, BGPalFX: c.BGPalFX,
		Targets: c.Targets, TargetedBy: c.TargetedBy,
	}
}
