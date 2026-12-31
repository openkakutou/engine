package evaluator

import "github.com/openkakutou/engine/v2/match"

// ExplodSpawn is an Explod controller that ran (Ikemen GO explod.Run,
// bytecode.go:6773-7074, defaults initFromChar char.go:1885-1930): what the
// engine needs to make the explod. Positions and velocities are in the
// content's units (x forward, y down).
type ExplodSpawn struct {
	ID, Anim int
	// Owner is the owner as the controller ran, which the explod is placed from
	// (explod.Run places it at once, char.go:7309-7324).
	Owner match.FighterState
	// P2 is the opponent as the controller ran, which a postype p2 binds to.
	P2 Placement
	// Common is an F anim, the common fightfx's, or with GoFx a GO one, that of data/gofx/gofx.def.
	Common, GoFx bool
	// PosType is postype as written, lower-cased ("p1" when not given, ""
	// for "none").
	PosType string
	// Space is the space parameter, "stage" or "screen"; "" when it is not
	// given or is none (Ikemen GO then takes it from the postype).
	Space           string
	Pos, Vel, Accel [2]float64
	// Scale is the drawing scale, 1,1 by default.
	Scale [2]float64
	// Angle is its angle parameter, in degrees counter-clockwise for one that faces right (anglerot, v1.0.0,
	// bytecode.go:6386).
	Angle float64
	// Trans is the trans type, lower-cased ("" for the animation's own
	// blend); Alpha its source and destination weights (0-255).
	Trans string
	Alpha [2]int
	// Shadow is the explod's shadow color (r, g, b, the Explod's `shadow`), 0 0 0 for
	// none, and Reflection its `reflection`: -1 follows the shadow, 0 none, above 0 a
	// reflection (char.go:2496-2535, 1920). ShadowSet is how many of the three Shadow
	// values a ModifyExplod wrote, SetReflection that it wrote reflection
	// (bytecode.go:7449-7470).
	Shadow          [3]int
	Reflection      int
	ShadowSet       int
	SetReflection   bool
	Facing, VFacing int
	BindTime        int
	// Bind is the fighter its bindid names, when it has one (HasBind) and it names somebody (BindExists).
	Bind                TargetRef
	HasBind, BindExists bool
	// BindID is the bindid, -1 for the fighter itself.
	BindID         int
	RemoveTime     int
	SprPriority    int
	OnTop          bool
	RemoveOnGetHit bool
	// SuperMoveTime and PauseMoveTime are supermovetime (or supermove, -1) and
	// pausemovetime: until what age the explod goes on in a SuperPause and in a Pause, for
	// ever with -1 or -2 (Explod.pauseStatus, v1.0.0, char.go:1911-1933).
	SuperMoveTime, PauseMoveTime int
	// HoldsInHitPause is ignorehitpause = 0: the hit pause of the fighter that made
	// the explod holds it too (Explod.pauseStatus, v1.0.0, char.go:1911-1933).
	HoldsInHitPause bool
	// OwnPal is the ownpal parameter, or an animation with a prefix other than
	// s (bytecode.go:6806-6820); PalFX is the explod's palfx parameters and
	// RemapPal its remappal, {-1, 0} when not written (char.go:1925).
	OwnPal bool
	PalFX  PalFX
	// PalFXOps are the palfx.* parameters the controller wrote, which a ModifyExplod
	// applies to each explod it reaches that has a palette of its own.
	PalFXOps []PalFXOp
	// PalFXOpsEach are the palfx.* parameters of a ModifyExplod, evaluated once for each
	// explod it reaches that has a palette of its own, in the order they were made, nil
	// for one without (bytecode.go:7710-7717).
	PalFXOpsEach [][]PalFXOp
	RemapPal     [2]int
	// LayerNo is -1, 0 or 1 (the fighter's own layer when not written, its
	// SprPriority controller's); Under is the under parameter.
	LayerNo int
	Under   bool
}

// Placement is what an explod placed on a fighter needs of it: how it stood, and the
// ratio of its space. Valid is false when there was no such fighter.
type Placement struct {
	Valid bool
	match.FighterState
	Scl float64
	// Slot is the fighter's player.
	Slot int
}

func (c *Context) placementOfP2() Placement {
	if c.p2Last() {
		return Placement{}
	}
	return placementOf(c.p2())
}

func placementOf(o *Opponent) Placement {
	if !o.Valid {
		return Placement{}
	}
	placement := Placement{Valid: true, FighterState: o.FighterState, Scl: o.Scl(), Slot: o.Team.Slot}
	// shortcut: what an Offset controller of the opponent moves it by is not known here; an explod with bind time
	// is put in its place at its first update.
	placement.Position = drawnAt(o.Position, o.Facing, o.Consts, [2]float64{})
	return placement
}

// DrawnAt is where a fighter at pos is drawn, its boxes and the explods placed on it with it: moved by its
// size.draw.offset, x toward its facing, and by what its Offset controller gave it this tick (offsetX and offsetY,
// v1.0.0, char.go:10141-10147; explods: 1773, 1990, the match lee-rekka-moves-1, tick 454).
func (c *Context) DrawnAt(pos match.Position) match.Position {
	return drawnAt(pos, c.Facing, c.Consts, c.DrawOffset)
}

func drawnAt(pos match.Position, facing match.Facing, consts *Constants, offset [2]float64) match.Position {
	x := consts.Lookup("size.draw.offset.x").Float()*facingSign(facing) + offset[0]
	y := consts.Lookup("size.draw.offset.y").Float() + offset[1]
	if x == 0 && y == 0 {
		return pos
	}
	return match.Position{X: pos.X + x, Y: pos.Y - y}.Float32()
}

// ExplodRemoval is a RemoveExplod that ran: the fighter's explods with that
// id, every one for -1.
type ExplodRemoval struct {
	ID int
	// Index is the only explod of that id removed, as ExplodModification.Index (Char.removeExplod, v1.0.0, char.go:7175-7199).
	Index int
}

// ExplodModification is a ModifyExplod that ran (bytecode.go modifyExplod.Run,
// 7158-7560): the fighter's explods with ID (every one for -1) take the
// parameters it wrote. Set* tells which.
type ExplodModification struct {
	ExplodSpawn
	// Index is the only explod of that id it reaches, counted from 0 in the order they were made; every one
	// when it is negative (getMultipleExplods, v1.0.0, char.go:7029-7059).
	Index int
	// KeepsStep is an ExplodBindTime: unlike a ModifyExplod's bindtime it does not make the explod
	// lose the step it was about to take (explodBindTime, v1.0.0, char.go:7165-7172; match
	// majin-vegeta-z2-moves-1, tick 2120).
	KeepsStep                                                   bool
	SetPosType, SetFacing, SetVFacing, SetPos, SetVel, SetAccel bool
	SetBindTime, SetRemoveTime, SetSprPriority, SetOnTop        bool
	SetRemoveOnGetHit, SetAnim, SetScale, SetAngle              bool
	SetSuperMoveTime, SetPauseMoveTime                          bool
	SetTrans, SetHoldsInHitPause                                bool
	// SetRemapPal is remappal written: a ModifyExplod remaps the palette of the explods
	// it reaches that have their own (bytecode.go:7207-7213, 7710-7717).
	SetRemapPal bool
	// SetSpace is a space the character may change; ResetPlacement is a MUGEN
	// character's postype, which clears the explod's place, velocity and space
	// before the modification (bytecode.go:7741-7782).
	SetSpace, ResetPlacement bool
	// SetLayerNo and SetUnder tell that layerno and under were written.
	SetLayerNo, SetUnder bool
	// Relative makes bindtime and removetime count from the explod's age
	// (an Ikemen GO character).
	Relative bool
	// PosOffset is the random draw of the controller's random parameter, added
	// to each modified explod's position after pos (bytecode.go:7276-7297).
	PosOffset [2]float64
}

// ExplodStep is which of a fighter's queues (three of explods, one of palette
// remaps) the next controller that ran belongs to, so the engine can replay them in the order they ran.
type ExplodStep uint8

const (
	// ExplodStepMake is the next of NewExplods.
	ExplodStepMake ExplodStep = iota
	// ExplodStepRemove is the next of RemovedExplods.
	ExplodStepRemove
	// ExplodStepModify is the next of ModifiedExplods.
	ExplodStepModify
	// ExplodStepRemap is the next of PalRemapOps.
	ExplodStepRemap
)

// QueueExplod records an Explod that ran. The fighter's ExplodIDs take it at
// once, as Ikemen GO's explod.Run appends it to the list NumExplod counts
// (char.go:7310-7324, 6015-6024).
// shortcut: past ExplodMax the engine makes none, while ExplodIDs counts it
// until the tick ends; upgrade when a character fills the 512.
func (c *Context) QueueExplod(s ExplodSpawn) {
	s.Owner, s.P2 = c.FighterState, c.placementOfP2()
	s.Owner.Position = c.DrawnAt(c.Position)
	if c.NewExplods == nil {
		c.NewExplods = spareSpawns.take()
	}
	c.NewExplods = append(c.NewExplods, s)
	c.ExplodSteps = append(c.ExplodSteps, ExplodStepMake)
	// One that was given no id, a dust, is counted by nothing (Explod.matchId, v1.0.0, char.go:1849-1851).
	if s.ID < 0 {
		return
	}
	// Full slice expression: a copy of the Context from the tick before shares
	// the array, and must not see this id.
	c.ExplodIDs = append(c.ExplodIDs[:len(c.ExplodIDs):len(c.ExplodIDs)], s.ID)
	c.ExplodOwnPal = append(c.ExplodOwnPal[:len(c.ExplodOwnPal):len(c.ExplodOwnPal)], s.OwnPal)
}

// QueueExplodRemoval records a RemoveExplod that ran; the fighter's ExplodIDs
// lose the explods it removes at once (removeExplod prunes right away, char.go:7468-7490).
func (c *Context) QueueExplodRemoval(r ExplodRemoval) {
	c.RemovedExplods = append(c.RemovedExplods, r)
	c.ExplodSteps = append(c.ExplodSteps, ExplodStepRemove)
	var kept []int
	var keptOwn []bool
	matching := 0
	for i, id := range c.ExplodIDs {
		if r.ID < 0 || id == r.ID {
			removed := r.Index < 0 || r.Index == matching
			matching++
			if removed {
				continue
			}
		}
		kept = append(kept, id)
		keptOwn = append(keptOwn, c.ownPalAt(i))
	}
	c.ExplodIDs, c.ExplodOwnPal = kept, keptOwn
}

// QueueExplodModification records a ModifyExplod that ran.
func (c *Context) QueueExplodModification(m ExplodModification) {
	m.Owner, m.P2 = c.FighterState, c.placementOfP2()
	m.Owner.Position = c.DrawnAt(c.Position)
	if c.ModifiedExplods == nil {
		c.ModifiedExplods = spareModifications.take()
	}
	c.ModifiedExplods = append(c.ModifiedExplods, m)
	c.ExplodSteps = append(c.ExplodSteps, ExplodStepModify)
}

// spareQueues are the arrays of queues already spent, for the next ones: Ash makes
// and modifies dozens of explods a tick, from several fighters. Unsynchronized:
// single-threaded engine.
type spareQueues[T any] struct{ arrays [][]T }

// take is an empty queue, nil when there is no array to give it.
func (q *spareQueues[T]) take() []T {
	last := len(q.arrays) - 1
	if last < 0 {
		return nil
	}
	spare := q.arrays[last]
	q.arrays = q.arrays[:last]
	return spare
}

// give takes back the array of a queue nobody reads any more.
func (q *spareQueues[T]) give(queue []T) {
	if cap(queue) == 0 {
		return
	}
	clear(queue)
	q.arrays = append(q.arrays, queue[:0])
}

var (
	spareSpawns        spareQueues[ExplodSpawn]
	spareModifications spareQueues[ExplodModification]
)

// SpendExplodSteps empties the queues of explods and palette remaps, once the
// engine has done what they ask.
func (c *Context) SpendExplodSteps() {
	spareSpawns.give(c.NewExplods)
	spareModifications.give(c.ModifiedExplods)
	c.NewExplods, c.RemovedExplods, c.ModifiedExplods, c.ExplodSteps, c.PalRemapOps = nil, nil, nil, nil, nil
}

// ownPalAt is whether the i-th of ExplodIDs has a palette of its own.
func (c *Context) ownPalAt(i int) bool { return i < len(c.ExplodOwnPal) && c.ExplodOwnPal[i] }

// ExplodsWithOwnPal lists, for the explods a ModifyExplod of that id (every one for
// a negative id) and index (see ExplodModification.Index) reaches, in the order they
// were made, whether each has a palette of its own.
func (c *Context) ExplodsWithOwnPal(id, index int) []bool {
	var out []bool
	matching := 0
	for i, other := range c.ExplodIDs {
		if id >= 0 && other != id {
			continue
		}
		if index < 0 || matching == index {
			out = append(out, c.ownPalAt(i))
		}
		matching++
	}
	return out
}

// HasExplod reports whether the fighter has an explod with that id (any
// explod for a negative one) and that index (see ExplodModification.Index): the
// ones it had, plus those made this tick, less those removed.
func (c *Context) HasExplod(id, index int) bool {
	matching := 0
	for _, other := range c.ExplodIDs {
		if id >= 0 && other != id {
			continue
		}
		if matching >= index {
			return true
		}
		matching++
	}
	return false
}
