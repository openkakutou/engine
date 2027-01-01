package evaluator

import (
	"math"
	"strconv"
	"strings"

	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/match"
)

// HitDef is the one HitDef of a fighter, a ReversalDef included (v1.0.0 keeps both in c.hitdef, reversal_attr telling
// them apart): what its controller wrote, the parameters filled once as it ran, and what is worked out of them. It is
// built where the controller runs and kept in Context.HitDef; it is immutable by convention, a change makes a new one.
type HitDef struct {
	// Written are the parameters as the controller wrote them, their numbers evaluated, for what Params has no field
	// for (sparks, sounds...).
	Written map[string]string
	// Params are the parameters with everything left out filled in (combat.ResolveHitDef).
	Params combat.HitDefParams
	// Attr is the attr of the HitDef, 0 when it has none or an invalid one, negative once the HitDef is spent (SpendHitDef).
	Attr int32
	// ReversalAttr is the reversal.attr of a ReversalDef, 0 for a HitDef.
	ReversalAttr int32
	// HitOnce is that it hits one target once: the written hitonce, true by default for a throw (char.go:851-858).
	HitOnce bool
	// Side is the teamside it hits for, the fighter's own unless it writes one.
	Side match.Side
	// GuardDist is its guard.dist times the reach, front and back.
	GuardDist [2]float64
	// Owner is the slot whose states wrote it.
	Owner int
}

// FillInput is what the fill of a HitDef of attr takes of the fighter, as plain values: reversal is that it is a
// ReversalDef and ikemenStates that the states that run it are an Ikemen GO character's.
func (c *Context) FillInput(attr int32, reversal, ikemenStates bool) combat.FillInput {
	return combat.FillInput{
		OriginScl: c.OriginScl(), Attr: attr,
		Throw: IsThrow(attr), Air: IsAirAttack(attr), Reversal: reversal,
		IkemenStates: ikemenStates, Bugs: c.Ikemen100Bugs,
		Multipliers: combat.LifeMultipliers{
			AttackPower: c.LifeMultiplier(attr, "attack.lifetopowermul"),
			GetHitPower: c.LifeMultiplier(attr, "gethit.lifetopowermul"),
			RedLife:     c.LifeMultiplier(attr, "lifetoredlifemul"),
			DizzyPoints: c.LifeMultiplier(attr, "lifetodizzypointsmul"),
			GuardPoints: c.LifeMultiplier(attr, "lifetoguardpointsmul"),
		},
	}
}

// ArmedAttr is the attr of the fighter's HitDef, 0 without one (what the HitDefAttr trigger reads while the move type is A).
func (c *Context) ArmedAttr() int32 {
	if c.HitDef == nil {
		return 0
	}
	return c.HitDef.Attr
}

// ReversalAttr is the reversal.attr of the fighter's armed ReversalDef, 0 without one.
func (c *Context) ReversalAttr() int32 {
	if c.HitDef == nil {
		return 0
	}
	return c.HitDef.ReversalAttr
}

// HadReversalDef is that the fighter's HitDef is a ReversalDef, spent or not. A spent ordinary HitDef has a reversal.attr of
// exactly -1<<31 and is none (dropTargets and exitTarget, char.go:10089, 10127).
func (c *Context) HadReversalDef() bool {
	if c.HitDef == nil {
		return false
	}
	return c.HitDef.ReversalAttr != 0 && c.HitDef.ReversalAttr != math.MinInt32
}

// Reversal are the parameters of the fighter's armed ReversalDef as it wrote them, nil without one.
func (c *Context) Reversal() map[string]string {
	if c.ReversalAttr() <= 0 {
		return nil
	}
	return c.HitDef.Written
}

// GuardDist is the guard.dist x reach of the fighter's HitDef, front and back: that of the HitDef, or the default of its
// constants (size.attack.dist.width) without one.
func (c *Context) GuardDist() [2]float64 {
	if c.HitDef != nil {
		return c.HitDef.GuardDist
	}
	return [2]float64{
		c.Consts.Lookup("size.attack.dist.width.front").Number,
		c.Consts.Lookup("size.attack.dist.width.back").Number,
	}
}

// SetGuardDist makes the reach of the fighter's HitDef reach, in a new HitDef value (an AttackDist writes it, bytecode.go:10977-11012).
// A fighter with none gets an empty one, its parameters as HitDefVar reads those of no HitDef. A reach the fighter has
// already changes nothing, and costs no copy of the HitDef.
func (c *Context) SetGuardDist(reach [2]float64) {
	if c.GuardDist() == reach {
		return
	}
	next := HitDef{Params: combat.ParseHitDefAt(nil, c.OriginScl()), Side: c.Side}
	if c.HitDef != nil {
		next = *c.HitDef
	}
	next.GuardDist = reach
	c.HitDef = &next
}

// SpendHitDef is what the end of a tick does (Char.tick, v1.0.0, char.go:12537-12546) to the HitDef of a fighter that made contact
// in it: one of hitonce, or one that was reversed, is spent, its attr and its reversal.attr made negative, with the state
// type of the fighter as it is then for the attr (updateStateType, char.go:1018-1022). A negative attr is no valid one (an
// attr <= 0 hits nobody and is not reversed, char.go:10606, 10636; ModifyHitDef and ModifyReversalDef refuse it, bytecode.go:
// 8373, 8403), but the HitDefAttr trigger still reads it.
//
// Without a contact, the mark a projectile of the fighter left as it touched while the fighter lay down (LyingTouch) takes
// the state type of the attr to the fighter's at that moment, with no rule of updateStateType's: L is none of S, C and A.
// A contact that spends nothing leaves the mark for a later tick (char.go:12537-12546).
func (c *Context) SpendHitDef() {
	if !c.HitDefContact {
		c.markLyingTouch()
		return
	}
	c.HitDefContact = false
	if c.HitDef == nil || !(c.HitDef.HitOnce || c.MoveReversedTime != 0) {
		return
	}
	next := *c.HitDef
	next.Attr = WithStateType(next.Attr, c.StateType) | -1<<31
	next.ReversalAttr |= -1 << 31
	c.HitDef = &next
	c.LyingTouch = false
}

// markLyingTouch applies and clears LyingTouch (char.go:12542-12545).
// shortcut: a fighter with no HitDef gets no attr here. In v1.0.0 its attr becomes its state type alone, which touches
// nobody: an attack no HitDef set asks for no kind of box (p2clsncheck -1, char.go:789). It only sorts the fighter before
// those without an attack (getPr, char.go:14167-14197), and two fighters are pushed the same (the game's probe-unarmed);
// upgrade if a match of more fighters shows a difference.
func (c *Context) markLyingTouch() {
	if !c.LyingTouch {
		return
	}
	c.LyingTouch = false
	if c.HitDef == nil {
		return
	}
	attr := WithStateType(c.HitDef.Attr, c.StateType)
	if attr == c.HitDef.Attr {
		return
	}
	next := *c.HitDef
	next.Attr = attr
	c.HitDef = &next
}

// LoseHitFlag makes the hitflag of the fighter's HitDef none, as a ReversalDef does to the HitDef it reverses (v1.0.0,
// char.go:13559): it no longer cancels projectiles.
func (c *Context) LoseHitFlag() {
	if c.HitDef == nil {
		return
	}
	next := *c.HitDef
	next.Params.HitFlag = 0
	c.HitDef = &next
}

// ReversalSpent is that the fighter's ReversalDef reverses nobody any more: it is spent, or it has reversed one of hitonce
// or was reversed itself in this tick and the end of the tick has not spent it yet.
func (c *Context) ReversalSpent() bool {
	if c.HitDef == nil || c.HitDef.ReversalAttr == 0 {
		return false
	}
	return c.HitDef.ReversalAttr < 0 || c.HitDefContact && (c.HitDef.HitOnce || c.MoveReversedTime == 1)
}

// LifeMultiplier is the constant of the fighter that turns life into something else: super.<name> for a hyper attr,
// else default.<name>.
func (c *Context) LifeMultiplier(attr int32, name string) float64 {
	if IsHyper(attr) {
		return c.Consts.Lookup("super." + name).Number
	}
	return c.Consts.Lookup("default." + name).Number
}

// HitOnceOf is the hitonce of a HitDef that writes written: a number other than 0 is true, 0 or anything else false,
// and one not written true for a throw (hitDef_hitonce reads it as a boolean, bytecode.go:7620; char.go:851-858).
func HitOnceOf(written map[string]string, throw bool) bool {
	raw := strings.TrimSpace(written["hitonce"])
	if raw == "" {
		return throw
	}
	n, err := strconv.ParseFloat(raw, 64)
	return err == nil && n != 0
}
