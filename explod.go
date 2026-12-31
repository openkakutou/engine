package engine

import (
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// explodMax is Ikemen GO's default ExplodMax (defaultConfig.ini): past it an
// Explod controller makes nothing (char.go:7309-7315).
const explodMax = 512

// LocalScl is Scl, 1 when unset: the ratio a consumer draws it with.
func (e *Explod) LocalScl() float64 {
	if e.Scl == 0 {
		return 1
	}
	return e.Scl
}

// Explod is a live explod (Ikemen GO Explod, char.go:1876-2330): an
// animation of its owner's (or, Common, of the common fightfx, with GoFx of data/gofx) at a position,
// Time ticks old. Owner is the serial of the helper that made it, 0 for the
// player.
//
// Its place is Ikemen GO's three parts (char.go:2268-2272): Moved (pos), which
// its velocity and a bind move, Anchor (offset), where its postype puts it, and
// Rel (relativePos), the pos parameter. Position is their sum in the explod's
// Space: the stage's (x from its centre, y up from the ground) or the screen's
// (x from the screen's centre, y up from the ground line of the camera the
// caller gave), whatever the camera does. An explod from a left or right edge
// in the stage has its Rel x over the camera's zoom (char.go:2250-2258); the
// Position of the tick is worked out with the camera the tick began with, and
// PlacedAt gives it for the camera after the caller's step of that tick, which
// Ikemen GO uses (system.go:2961-2977).
type Explod struct {
	// Scl is the localscl the explod is written in, its owner's when it was made
	// (char.go:1967-1992); a consumer draws it with this ratio. 0 reads 1.
	Scl                      float64
	ID, Anim, AnimTime, Time int
	Common, GoFx             bool
	Position                 match.Position
	// Facing is the way it is drawn: BaseFacing times RelFacing (trueFacing,
	// char.go:2613-2620).
	Facing match.Facing
	// BaseFacing is Ikemen GO's facing: the owner's for p1, p2 and back (p2's
	// own for p2), right for the others; the velocity moves the explod by it
	// alone (char.go:2313). RelFacing is the facing parameter's sign
	// (relativef).
	BaseFacing, RelFacing match.Facing
	// VFlip is a negative vfacing: drawn upside down.
	VFlip       bool
	SprPriority int
	OnTop       bool
	Owner       int
	// BindTime is how long a p1 explod follows its owner's interPos, -1 for ever.
	BindTime, RemoveTime int
	// Rel is Ikemen GO's relativePos: the pos parameter, its x already times the
	// facing of the fighter a p1, p2 or back explod was placed on.
	Rel, Vel, Accel [2]float64
	// Moved is the position the velocity and a bind give, Anchor the one the
	// postype gives, both y up (Anchor y of an explod from the screen's edge
	// is the ground line, from where Rel y counts down).
	Moved, Anchor match.Position
	// bound is the fighter it follows while it has bind time: the one a p1 or p2 postype placed it on, or the
	// one its bindid names; nobody without either.
	bound evaluator.TargetRef
	// isBoundTo tells that bound is somebody.
	isBoundTo bool
	// bindID is the bindid as written (hasBindID), which ExplodVar reads even when it names nobody.
	bindID    int
	hasBindID bool
	// PosType is the postype, front and back already turned into the left or
	// right edge they stand for (Ikemen GO setPos, char.go:2012-2042).
	PosType string
	// Space is the space the explod is in, "stage" or "screen" (Ikemen GO
	// Explod.space, char.go:1996-2003): its space parameter, or by its postype
	// the screen's for an explod placed from a screen edge and the stage's for
	// the others.
	Space          string
	RemoveOnGetHit bool
	// SuperMoveTime and PauseMoveTime are the ages until which it goes on in a SuperPause
	// and in a Pause, -1 or -2 for ever.
	SuperMoveTime, PauseMoveTime int
	// HoldsInHitPause has the hit pause of its owner hold it (ignorehitpause = 0).
	HoldsInHitPause bool
	// Scale is its drawing scale.
	Scale [2]float64
	// Angle is its angle parameter in degrees; see DrawnAngle.
	Angle float64
	// Trans and Alpha are its trans type ("" for its animation's blend) and
	// alpha.
	Trans string
	Alpha [2]int
	// Shadow is the shadow's color (r, g, b), black meaning none, and Reflection whether
	// it has a reflection: below 0 when it has a shadow, 0 never, above 0 always
	// (char.go:2496-2535). Its shadow is drawn at ShadowAlpha.
	Shadow     [3]int
	Reflection int
	// OwnPal tells the explod has a palette of its own, with PalFX as its colour
	// effect (Age counts the ticks it has run) and RemapPal as its palette remap
	// ({-1, 0}, or any negative number, for none); the game draws it with them.
	// Without OwnPal it follows the PalFX of the fighter PalFXOwner names: 0 for
	// the player, else the Serial of the helper whose Context.PalFX it is, the
	// one that made the explod or the one it shares (char.go:1893, 7221-7230).
	OwnPal     bool
	PalFX      evaluator.PalFX
	RemapPal   [2]int
	PalFXOwner int
	// PalRemaps is the explod's palette remaps when it has OwnPal: a copy of its
	// maker's when it was made, then its remappal forced (char.go:7433-7446); a
	// common fightfx explod has none. Without OwnPal it is empty and the explod
	// is drawn with the PalRemaps of the fighter PalFXOwner names.
	PalRemaps evaluator.PalRemaps
	// LayerNo is the explod's layer, -1, 0 or 1, drawn in that order before
	// SprPriority; Under draws it under its owner (char.go:2464, bytecode.go
	// 6900-6923).
	LayerNo int
	Under   bool
	// followed is an explod the tick's update put on its fighter, which followBounds puts there
	// again once the tick has moved everyone.
	followed bool
	// aged is set on an explod whose Time already counts this tick's update: one
	// made in the tick (it is counted from 1) or one updateExplods stepped. Ikemen GO
	// modifies, then updates, so a ModifyExplod's relative times read the time before
	// that update (char.go:7158-7560, 2147-2154).
	aged bool
	// movedBefore and bindBefore are Moved and BindTime as the tick's update found them, and next the place that
	// update gives it when nothing binds it (Ikemen GO's pos, bindtime and newPos): a ModifyExplod changes them, and
	// the update is made again after it.
	movedBefore, next match.Position
	bindBefore        int
	// unstarted is an explod made while something held it: its first update is still to come, so
	// its time is 0. stalled is one a pause or its owner's hit pause has just held: Ikemen GO
	// forgets the step it had prepared (v1.0.0, char.go:2149-2154).
	unstarted, stalled bool
}

// PlacedAt is the explod's Position with camera as the camera: the same
// Moved, Anchor and Rel, the zoom taken from camera.
func (e Explod) PlacedAt(camera evaluator.Camera) match.Position {
	e.place(camera.OrDefault(0, 0))
	return e.Position
}

// place sets Position from Moved, Anchor and Rel (char.go:2250-2272).
func (e *Explod) place(camera evaluator.Camera) {
	relX := e.Rel[0]
	if e.Space == "stage" && (e.PosType == "left" || e.PosType == "right") {
		relX = edgeRelX(e.PosType == "right", relX, camera)
	}
	if e.Space == "screen" && e.PosType != "p1" && e.PosType != "p2" {
		// Counted from the top of the screen, wherever its ground is now: the
		// offset's y stays 0 (setPos, char.go:1981-2039).
		e.Anchor.Y = match.FromCommon(camera.GroundLevel, e.LocalScl())
	}
	e.Position = match.Position{X: e.Moved.X + e.Anchor.X + relX, Y: e.Moved.Y + e.Anchor.Y - e.Rel[1]}
	e.Facing = e.BaseFacing
	if e.RelFacing == match.FacingLeft {
		e.Facing = e.BaseFacing.Opposite()
	}
}

// updateExplods is Ikemen GO's Explod.update (char.go:2135-2310) for every
// live explod: removed past its remove time or, at -2, its animation's end,
// or when its owner is hit with removeongethit; while bound it follows its
// owner, then it moves by its velocity, which grows by its acceleration.
// shownBefore is the part of the movement the frames of the tick before its last one showed, 0 for
// a tick of one frame: only the last frame looks whether something holds the explod, which keeps
// that part of its step and loses the rest (v1.0.0, char.go:1976-1978, 2003-2007, 2164-2168;
// match popeye-moves-ko, tick 2893).
// shortcut: friction is not modelled; a bound explod held so stands where its fighter is at the
// end of the tick before.
func updateExplods(rt *FighterRuntime, runtimes *[match.MaxPlayers]FighterRuntime, prog FighterProgram, pause pauseKind, camera evaluator.Camera, shownBefore float32) {
	anims := prog.animationTable()
	kept := rt.Explods[:0]
	for i := range rt.Explods {
		e := &rt.Explods[i]
		e.aged, e.followed = false, false
		e.movedBefore, e.next, e.bindBefore = e.Moved, e.Moved, e.BindTime
		if !e.unstarted && !e.stalled {
			e.next.X += e.Vel[0] * facingSign(e.BaseFacing)
			e.next.Y -= e.Vel[1]
		}
		owner := explodOwner(rt, e.Owner)
		// An explod whose animation is missing (one a ModifyExplod gave it) is removed at
		// its next update (char.go:2136-2139, 2070-2078).
		if !e.Common && len(anims) > 0 {
			if _, present := anims[e.Anim]; !present {
				continue
			}
		}
		// Removal comes before the pause (char.go:2149-2168).
		if e.RemoveTime >= 0 && e.Time >= e.RemoveTime {
			continue
		}
		if e.RemoveTime <= -2 && explodAnimEnded(e, anims, prog) {
			continue
		}
		// A pause holds every explod but those that move in it; the camera's
		// scale reaches them all (char.go:2252-2271).
		if heldExplod(e, e.Time, owner, pause) {
			if shownBefore > 0 && !e.keepsPlace(rt) {
				e.Moved.X += (e.next.X - e.Moved.X) * float64(shownBefore)
				e.Moved.Y += (e.next.Y - e.Moved.Y) * float64(shownBefore)
			}
			e.stalled = !e.unstarted
			e.place(camera)
			kept = append(kept, *e)
			continue
		}
		bindOrMove(e, rt, runtimes, camera)
		e.Time++
		if !e.unstarted {
			// The velocity grows while the explod is bound too (char.go:2117-2123).
			e.Vel[0] += e.Accel[0]
			e.Vel[1] += e.Accel[1]
			e.AnimTime++
		}
		e.unstarted, e.stalled = false, false
		e.aged = true
		// Its PalFX steps with its time (char.go:2304-2306).
		e.PalFX.Age++
		kept = append(kept, *e)
	}
	rt.Explods = kept
}

// pauseKind is the pause the match is in: a SuperPause goes before a Pause.
type pauseKind int

const (
	noPause pauseKind = iota
	inPause
	inSuperPause
)

func pauseOf(state *match.TeamState) pauseKind {
	if state.SuperTime > 0 {
		return inSuperPause
	}
	if state.PauseTime > 0 {
		return inPause
	}
	return noPause
}

// heldExplod is Explod.pauseStatus (v1.0.0, char.go:1911-1933): a pause holds the explods past
// their move time in it, a hit pause of the owner those with ignorehitpause = 0. age is the time
// of the explod before the update.
func heldExplod(e *Explod, age int, owner *evaluator.Context, pause pauseKind) bool {
	moveTime := -1
	switch pause {
	case inPause:
		moveTime = e.PauseMoveTime
	case inSuperPause:
		moveTime = e.SuperMoveTime
	}
	if (moveTime >= 0 && age >= moveTime) || moveTime < -2 {
		return true
	}
	return heldByHitPause(e, owner)
}

// heldByHitPause reports an explod with ignorehitpause = 0 whose owner did not act in the
// tick for its hit pause: the owner's acttmp is then odd and negative, and it is set before the
// tick's hits (Explod.pauseStatus, v1.0.0, char.go:1925-1931, 12189). An owner that is gone holds
// nothing.
func heldByHitPause(e *Explod, owner *evaluator.Context) bool {
	return e.HoldsInHitPause && owner != nil && owner.HitPauseTime > 0
}

// keepsPlace reports an explod with bind time, which its velocity does not move: it is where the
// fighter it is bound to is, or where it was made when it is bound to nobody. One of a MUGEN 1.1
// character on the screen that no fighter placed there is never held (Explod.update, v1.0.0, char.go:1983-2002).
func (e *Explod) keepsPlace(rt *FighterRuntime) bool {
	isMugen11 := rt.Context.MugenVersion == [2]int{1, 1}
	return e.BindTime != 0 && (e.Space != "screen" || e.isOnFighter() || !isMugen11)
}

// isOnFighter is a postype p1 or p2.
func (e *Explod) isOnFighter() bool { return e.PosType == "p1" || e.PosType == "p2" }

// bindTo is the bindid of an Explod or a ModifyExplod, exists telling whether it names somebody. It changes
// nothing for one that a fighter placed on the screen (setBind, v1.0.0, char.go:1759-1764).
func (e *Explod) bindTo(fighter evaluator.TargetRef, exists bool, id int) {
	if e.Space == "screen" && e.isOnFighter() {
		return
	}
	e.bound, e.isBoundTo = fighter, exists
	e.bindID, e.hasBindID = id, true
}

// boundFighter is the fighter a bound explod follows, nil for nobody or one that is gone. rt is
// its player's, runtimes those of the match.
func boundFighter(rt *FighterRuntime, runtimes *[match.MaxPlayers]FighterRuntime, e *Explod) *evaluator.Context {
	if !e.isBoundTo {
		return nil
	}
	player := rt
	isOwn := e.bound.Slot == rt.Context.SelfSlot()
	if !isOwn {
		player = &runtimes[e.bound.Slot]
	}
	return explodOwner(player, e.bound.Serial)
}

// follow puts a bound explod where a fighter is drawn; one that is gone leaves it where it is
// (v1.0.0, char.go:1986-2002).
func follow(e *Explod, fighter *evaluator.Context) {
	if fighter == nil {
		return
	}
	place := shownPlace(fighter)
	e.Moved = match.Position{
		X: match.FromCommon(match.ToCommon(place.X, fighter.Scl()), e.LocalScl()),
		Y: match.FromCommon(match.ToCommon(place.Y, fighter.Scl()), e.LocalScl()),
	}
}

// shownPlace is where a fighter is drawn in the tick, once the bodies have been pushed.
func shownPlace(fighter *evaluator.Context) match.Position {
	place := fighter.InterPos
	if fighter.Pushed {
		// The push sets the place it is drawn at too (setPosX with all, v1.0.0, char.go:14110).
		place.X = fighter.Position.X
	}
	return fighter.DrawnAt(place)
}

// followBounds puts the explods bound in the tick on their fighters again, once the bodies have been pushed
// and the fighters held on the screen: Ikemen GO updates the explods last (explodUpdate after globalCollision,
// the camera and xScreenBound, v1.0.0, system.go:2888-2919).
func followBounds(runtimes *[match.MaxPlayers]FighterRuntime, live []int, camera evaluator.Camera) {
	for _, i := range live {
		rt := &runtimes[i]
		for j := range rt.Explods {
			e := &rt.Explods[j]
			if e.followed {
				follow(e, boundFighter(rt, runtimes, e))
				e.place(camera)
			}
		}
	}
}

// explodAnimEnded reports the explod's animation played through once: its
// owner's, or that of a common file, by the length the host gave.
func explodAnimEnded(e *Explod, anims map[int]air.Animation, prog FighterProgram) bool {
	// The animation has had one tick of Action in the tick the explod is made, which
	// AnimTime does not count (the picture drawn is the one before the update).
	played := e.AnimTime + 1
	if e.unstarted {
		// Held since it was made: its animation has not moved yet (kenshiro-moves-1, tick 3296).
		played = 0
	}
	if !e.Common {
		return animationEnded(anims[e.Anim], played)
	}
	lengths := prog.CommonAnimLengths
	if e.GoFx {
		lengths = prog.GoFxAnimLengths
	}
	length := lengths[e.Anim]
	return length > 0 && played >= length
}

// animationEnded reports an animation played through once (Ikemen GO's
// loopend): never for one holding a frame forever; at once for one of no time or none
// (Animation.Action, anim.go:928-931, 960-967).
func animationEnded(anim air.Animation, animTime int) bool {
	length := animationLength(anim)
	return length != -1 && animTime >= length
}

// explodOwner is the context of the fighter with that serial: the player
// for 0, else one of its helpers; nil once that helper is gone.
func explodOwner(rt *FighterRuntime, serial int) *evaluator.Context {
	if serial == 0 {
		return &rt.Context
	}
	if h := findHelper(rt.Helpers, serial); h != nil {
		return &h.Context
	}
	return nil
}

// removeExplodsOnGetHit takes away the explods of a player that got hit this tick and were made
// to go with its hit (removeongethit), unless it is in a guard state: they are removed
// as the tick's explods update, after the hit detection, which sets CSF_gethit
// (char.go:2160-2166, 11958, 14966). An explod made in a get-hit state of an earlier tick stays.
func removeExplodsOnGetHit(rt *FighterRuntime) {
	if inGuardState(rt.Context.StateNo) {
		return
	}
	kept := rt.Explods[:0]
	for i := range rt.Explods {
		e := &rt.Explods[i]
		if e.Owner == 0 && e.RemoveOnGetHit {
			continue
		}
		kept = append(kept, *e)
	}
	rt.Explods = kept
}

// explodAt is a p1 explod's place: the fighter plus rel, x toward its
// facing, y up for a negative rel y (char.go:1961-1980).
func explodAt(pos match.Position, facing match.Facing, rel [2]float64) match.Position {
	return match.Position{X: pos.X + rel[0]*facingSign(facing), Y: pos.Y - rel[1]}
}

// edgeRelX is the x of the pos of an explod in the stage placed from the left
// or right screen edge: over the camera's scale, plus the screen's width for the
// right edge (char.go:2250-2258).
func edgeRelX(right bool, rel float64, camera evaluator.Camera) float64 {
	if right {
		return (rel + evaluator.ScreenWidth) / camera.Zoom
	}
	return rel / camera.Zoom
}

// spawnExplods turns the Explod, ModifyExplod and RemoveExplod controllers the
// owner ran this tick into explods, in the order they ran, as Ikemen GO runs
// each at once (explod.Run, char.go:7309-7324; removeExplod, char.go:7468-7490;
// modifyExplod.Run, bytecode.go:7158-7560): a removed explod made again and
// modified in one tick is the new one, modified. Placement (setPos,
// char.go:1960-2043): p1 at the owner, p2 at the opponent, left and right at
// the screen edges, front and back at the edge the owner faces or not, none at
// the stage position itself. In screen space (see Explod.Space) x counts from
// the screen's centre and y from the camera's ground line; in stage space an
// explod from an edge starts from the camera's left edge (char.go:1984-2003).
// shortcut: a stage explod placed from an edge
// keeps the left edge it was made at while the camera moves, as Ikemen GO's
// offset does; the explod's interpolation, friction and shake are not modelled.
func spawnExplods(rt *FighterRuntime, runtimes *[match.MaxPlayers]FighterRuntime, serial int, ctx *evaluator.Context, holder int, camera evaluator.Camera, pause pauseKind) {
	made, removed, modified, remapped := 0, 0, 0, 0
	for _, step := range ctx.ExplodSteps {
		switch step {
		case evaluator.ExplodStepMake:
			makeExplod(rt, runtimes, serial, holder, ctx.NewExplods[made], ctx, camera, pause)
			made++
		case evaluator.ExplodStepRemove:
			removeExplods(rt, serial, ctx.RemovedExplods[removed])
			removed++
		case evaluator.ExplodStepModify:
			modifyExplods(rt, runtimes, serial, &ctx.ModifiedExplods[modified], ctx, camera)
			modified++
		case evaluator.ExplodStepRemap:
			remapPalFX(rt, runtimes, holder, ctx.PalRemapOps[remapped])
			remapped++
		}
	}
	ctx.SpendExplodSteps()
}

// matchesExplod is Ikemen GO's matchId (char.go:2043-2045): an explod of the
// owner with an id of 0 or more, that id or any for a negative one. The
// SuperPause's effect keeps the id -1 and is no one's to count, remove or
// modify.
func matchesExplod(e *Explod, owner, id int) bool {
	return e.ID >= 0 && e.Owner == owner && (id < 0 || e.ID == id)
}

// newExplod is an explod as Ikemen GO's initFromChar leaves it (char.go:1885-1930):
// no id, its own tick of age already counted, an identity PalFX and no remap.
// What the controller that makes it asks for is set after.
func newExplod(owner int) Explod {
	return Explod{Time: 1, ID: -1, Reflection: -1, Owner: owner, Scale: [2]float64{1, 1}, BaseFacing: match.FacingRight, RelFacing: match.FacingRight,
		PalFX: evaluator.NewPalFX(0), RemapPal: [2]int{-1, 0}}
}

// removeExplods drops the owner's explods with the removal's id (every one for
// -1), or the one of them its index names.
func removeExplods(rt *FighterRuntime, serial int, r evaluator.ExplodRemoval) {
	kept := rt.Explods[:0]
	matching := 0
	for i := range rt.Explods {
		if matchesExplod(&rt.Explods[i], serial, r.ID) {
			removed := r.Index < 0 || r.Index == matching
			matching++
			if removed {
				continue
			}
		}
		kept = append(kept, rt.Explods[i])
	}
	rt.Explods = kept
}

// modifyExplods gives the owner's explods the modification's id (every one for
// a negative id), or the one of them its index names, its parameters.
func modifyExplods(rt *FighterRuntime, runtimes *[match.MaxPlayers]FighterRuntime, serial int, m *evaluator.ExplodModification, owner *evaluator.Context, camera evaluator.Camera) {
	matching, reached := 0, 0
	for i := range rt.Explods {
		e := &rt.Explods[i]
		if matchesExplod(e, serial, m.ID) {
			chosen := m.Index < 0 || m.Index == matching
			matching++
			if !chosen {
				continue
			}
			var ops []evaluator.PalFXOp
			if reached < len(m.PalFXOpsEach) {
				ops = m.PalFXOpsEach[reached]
			}
			reached++
			// Ikemen GO modifies before the tick's update: the place and the bind time it changes are those that
			// update has not read yet (bytecode.go:6588-7196, char.go:1980-2006).
			if e.aged {
				e.Moved, e.BindTime = e.movedBefore, e.bindBefore
			}
			modifyExplod(e, m, ops, owner, camera)
			if e.aged {
				e.movedBefore, e.bindBefore = e.Moved, e.BindTime
				bindOrMove(e, rt, runtimes, camera)
			}
		}
	}
}

// makerRemaps is the remaps of the PalFX the fighter with holder as PalFXOwner
// is drawn with, which an explod or helper with ownpal starts from a copy of.
func makerRemaps(rt *FighterRuntime, holder int) evaluator.PalRemaps {
	remaps := palRemapsOf(rt, holder)
	if remaps == nil {
		return nil
	}
	return *remaps
}

// palRemapsOf is the remaps of the PalFX the fighter with that serial holds: the
// player's (0) or one of its helpers', destroyed or not; nil when it left none.
func palRemapsOf(rt *FighterRuntime, holder int) *evaluator.PalRemaps {
	if holder == 0 {
		return &rt.Context.PalRemaps
	}
	if h := findHelper(rt.Helpers, holder); h != nil {
		return &h.Context.PalRemaps
	}
	for i := range rt.leftColours {
		if rt.leftColours[i].serial == holder {
			return &rt.leftColours[i].remaps
		}
	}
	return nil
}

// remapPalFX applies a RemapPal that ran (remapPal.Run, bytecode.go:12060-12085)
// to the PalFX it is for: the one of the fighter that ran it, the player's or the
// helper it shares (getPalfx, char.go:9484-9500), or the one of the player or helper a
// redirectid named.
func remapPalFX(rt *FighterRuntime, runtimes *[match.MaxPlayers]FighterRuntime, holder int, op evaluator.PalRemapOp) {
	remaps := palRemapsOf(rt, holder)
	if op.Target >= 0 {
		remaps = redirectedRemaps(&runtimes[op.Target], op.Serial)
	}
	if remaps == nil {
		return
	}
	*remaps = remaps.AfterRemapPal(op.Source, op.Dest)
}

// redirectedRemaps are the remaps of the PalFX a player or, with its serial, a helper of its is drawn with; nil for
// a helper that is gone.
func redirectedRemaps(rt *FighterRuntime, serial int) *evaluator.PalRemaps {
	if serial == 0 {
		return &rt.Context.PalRemaps
	}
	h := findHelper(rt.Helpers, serial)
	if h == nil {
		return nil
	}
	return palRemapsOf(rt, h.PalFXOwner)
}

// makeExplod appends the explod an Explod controller of the owner asked for,
// unless the player has ExplodMax of them.
func makeExplod(rt *FighterRuntime, runtimes *[match.MaxPlayers]FighterRuntime, serial, holder int, s evaluator.ExplodSpawn, ctx *evaluator.Context, camera evaluator.Camera, pause pauseKind) {
	if len(rt.Explods) >= explodMax {
		return
	}
	e := placedExplod(serial, s, ctx, camera)
	e.PalFXOwner = holder
	if s.OwnPal && !s.Common {
		e.PalRemaps = makerRemaps(rt, holder).AfterForce(s.RemapPal)
	}
	// Ikemen GO updates an explod in the tick it is made (char.go:2147-2154), so it lives removetime ticks.
	e.aged, e.Time = true, 1
	e.movedBefore, e.next, e.bindBefore = e.Moved, e.Moved, e.BindTime
	if heldExplod(&e, 0, ctx, pause) {
		// Its first update waits for the end of the pause (char.go:1981-1992, 2099-2107).
		e.unstarted, e.aged, e.Time = true, false, 0
	} else {
		bindOrMove(&e, rt, runtimes, camera)
	}
	rt.Explods = append(rt.Explods, e)
}

// placedExplod is the explod an Explod controller of the owner asked for, in its place, before its first update.
func placedExplod(serial int, s evaluator.ExplodSpawn, ctx *evaluator.Context, camera evaluator.Camera) Explod {
	e := newExplod(serial)
	e.Time = 0
	e.ID, e.Anim, e.Common, e.GoFx, e.BindTime, e.RemoveTime = s.ID, s.Anim, s.Common, s.GoFx, s.BindTime, s.RemoveTime
	e.Rel, e.Vel, e.Accel, e.PosType, e.RemoveOnGetHit = s.Pos, s.Vel, s.Accel, s.PosType, s.RemoveOnGetHit
	e.Shadow, e.Reflection = s.Shadow, s.Reflection
	e.SprPriority, e.OnTop, e.VFlip = s.SprPriority, s.OnTop, s.VFacing < 0
	e.SuperMoveTime, e.PauseMoveTime = s.SuperMoveTime, s.PauseMoveTime
	e.Scale, e.Angle, e.Trans, e.Alpha, e.Space, e.Scl = s.Scale, s.Angle, s.Trans, s.Alpha, s.Space, ctx.Scl()
	e.OwnPal, e.PalFX, e.RemapPal, e.LayerNo, e.Under = s.OwnPal, s.PalFX, s.RemapPal, s.LayerNo, s.Under
	e.HoldsInHitPause = s.HoldsInHitPause
	if s.Facing < 0 {
		e.RelFacing = match.FacingLeft
	}
	if s.HasBind {
		e.bindTo(s.Bind, s.BindExists, s.BindID)
	}
	setPos(&e, s.Owner, ctx.SelfSlot(), ctx.Scl(), s.P2, camera)
	return e
}

// bindOrMove is the place the tick's update gives an explod that nothing holds: on the fighter it is bound to, or
// moved by its velocity; it counts one tick of its bindtime (v1.0.0, char.go:1980-2006, 2099-2107).
func bindOrMove(e *Explod, rt *FighterRuntime, runtimes *[match.MaxPlayers]FighterRuntime, camera evaluator.Camera) {
	e.followed = e.keepsPlace(rt)
	if e.followed {
		follow(e, boundFighter(rt, runtimes, e))
	} else {
		e.Moved = e.next
	}
	e.place(camera)
	if e.BindTime > 0 {
		e.BindTime--
	}
}

// setPos is Ikemen GO's Explod.setPos (char.go:1960-2043) for the explod of
// owner: it sets what the postype and space decide, and the Position.
func setPos(e *Explod, owner match.FighterState, ownerSlot int, ownerScl float64, opponent evaluator.Placement, camera evaluator.Camera) {
	if e.Space == "" {
		e.Space = spaceOfPosType(e.PosType)
	}
	switch e.PosType {
	case "p1":
		placeOnFighter(e, owner, ownerScl, camera)
		e.bound, e.isBoundTo = evaluator.TargetRef{Slot: ownerSlot, Serial: e.Owner}, true
	case "p2":
		if opponent.Valid {
			placeOnFighter(e, opponent.FighterState, opponent.Scl, camera)
			e.bound, e.isBoundTo = evaluator.TargetRef{Slot: opponent.Slot}, true
		}
	case "front", "back", "left", "right":
		if e.PosType == "back" {
			e.BaseFacing = owner.Facing
		}
		right := edgeIsRight(e.PosType, owner.Facing)
		if right && e.PosType == "back" {
			e.Rel[0] = -e.Rel[0]
		}
		e.PosType = "left"
		if right {
			e.PosType = "right"
		}
		e.Anchor.X = match.FromCommon(camera.Left(), e.LocalScl())
		e.Anchor.Y = 0
		if e.Space == "screen" {
			e.Anchor = match.Position{X: match.FromCommon(-evaluator.ScreenWidth/2, e.LocalScl()), Y: match.FromCommon(camera.GroundLevel, e.LocalScl())}
			if right {
				e.Anchor.X = match.FromCommon(evaluator.ScreenWidth/2, e.LocalScl())
			}
		}
	default:
		if e.Space == "screen" {
			e.Anchor = match.Position{X: match.FromCommon(-evaluator.ScreenWidth/2, e.LocalScl()), Y: match.FromCommon(camera.GroundLevel, e.LocalScl())}
		}
	}
	e.place(camera)
}

// placeOnFighter is setPos's pPos (char.go:1961-1981): the explod takes the
// fighter's facing, its pos x turns with it, and it stands where the fighter
// does: its Moved in the stage, its Anchor on the screen.
func placeOnFighter(e *Explod, fighter match.FighterState, fighterScl float64, camera evaluator.Camera) {
	fighter.Position = match.Position{X: match.Rescale(fighter.Position.X, fighterScl, e.LocalScl()), Y: match.Rescale(fighter.Position.Y, fighterScl, e.LocalScl())}
	e.BaseFacing = fighter.Facing
	e.Rel[0] *= facingSign(fighter.Facing)
	if e.Space == "screen" {
		e.Anchor = fighter.Position
		return
	}
	e.Moved, e.next = fighter.Position, fighter.Position
}

// spaceOfPosType is the space of an explod that has no space parameter: the
// screen's for one placed from a screen edge, the stage's for the others
// (char.go:1996-2003).
func spaceOfPosType(posType string) string {
	switch posType {
	case "left", "right", "front", "back":
		return "screen"
	}
	return "stage"
}

// edgeIsRight reports whether an explod of postype left, right, front or back,
// made by a fighter facing facing, is placed from the screen's right edge:
// front is the edge the fighter faces and back the one behind it
// (char.go:2012-2042).
func edgeIsRight(posType string, facing match.Facing) bool {
	switch posType {
	case "right":
		return true
	case "front":
		return facing == match.FacingRight
	case "back":
		return facing == match.FacingLeft
	}
	return false
}

// modifyExplod gives e the parameters a ModifyExplod wrote, in Ikemen GO's
// order (bytecode.go:7741-7782): a MUGEN character's postype first clears the
// explod's place, velocity and bind and gives the space and facing back their
// defaults, then the parameters are written, then a postype places the explod
// again.
func modifyExplod(e *Explod, m *evaluator.ExplodModification, palFXOps []evaluator.PalFXOp, owner *evaluator.Context, camera evaluator.Camera) {
	modifyExplodPalette(e, m, palFXOps)
	modifyExplodPlace(e, m)
	modifyExplodLook(e, m)
	modifyExplodHold(e, m)
	if m.SetPosType {
		setPos(e, m.Owner, owner.SelfSlot(), owner.Scl(), m.P2, camera)
	} else {
		e.place(camera)
	}
}

// modifyExplodPalette gives e the shadow, reflection and palette parameters a ModifyExplod wrote.
func modifyExplodPalette(e *Explod, m *evaluator.ExplodModification, palFXOps []evaluator.PalFXOp) {
	// Only an explod with a palette of its own takes a new remap or palfx parameters;
	// the remap comes before any parameter (bytecode.go:7710-7717, 7733-7735).
	for i := 0; i < m.ShadowSet; i++ {
		e.Shadow[i] = m.Shadow[i]
	}
	if m.SetReflection {
		e.Reflection = m.Reflection
	}
	if e.OwnPal && m.SetRemapPal {
		e.PalRemaps = e.PalRemaps.AfterRemapPal([2]int{1, 1}, m.RemapPal)
	}
	if e.OwnPal {
		for _, op := range palFXOps {
			evaluator.ApplyPalFXOp(&e.PalFX, op)
		}
	}
}

// modifyExplodPlace gives e the parameters of where it is, how it moves and what it is bound to.
func modifyExplodPlace(e *Explod, m *evaluator.ExplodModification) {
	if m.ResetPlacement {
		e.Moved, e.Anchor, e.Rel, e.Vel, e.Accel = match.Position{}, match.Position{}, [2]float64{}, [2]float64{}, [2]float64{}
		// It is bound to nobody until its postype binds it again (bindId = -2).
		e.next, e.isBoundTo, e.hasBindID = match.Position{}, false, false
		if e.BindTime == 0 {
			e.BindTime = 1
		}
		e.Space = ""
		if e.Facing == match.FacingRight {
			// One that so faces left is not turned by the facing written with the postype
			// (v1.0.0, bytecode.go:6652-6690; match majin-vegeta-z2-moves-ko, tick 1075).
			e.RelFacing, e.Facing = match.FacingRight, e.BaseFacing
		}
	}
	if m.SetSpace {
		e.Space = m.Space
	}
	if m.SetPosType {
		e.PosType = m.PosType
	}
	if m.SetPos {
		e.Rel = m.Pos
	}
	// A zero offset leaves the place as it is, a position of -0 included.
	if m.PosOffset != ([2]float64{}) {
		e.Rel[0] += m.PosOffset[0]
		e.Rel[1] += m.PosOffset[1]
	}
	if m.SetVel {
		e.Vel = m.Vel
	}
	if m.SetAccel {
		e.Accel = m.Accel
	}
	// A MUGEN character cannot turn an explod that faces left
	// (bytecode.go:7237-7241).
	if m.SetFacing && (m.Relative || e.Facing == match.FacingRight) {
		e.RelFacing = match.FacingRight
		if m.Facing < 0 {
			e.RelFacing = match.FacingLeft
		}
	}
	// An upside-down explod cannot be turned back by a MUGEN character
	// (bytecode.go:7251-7256).
	if m.SetVFacing && (m.Relative || !e.VFlip) {
		e.VFlip = m.VFacing < 0
	}
	if m.HasBind {
		e.bindTo(m.Bind, m.BindExists, m.BindID)
	}
	if m.SetBindTime {
		e.BindTime = relativeTime(e, m.BindTime, m.Relative)
		if !m.KeepsStep {
			e.next = e.Moved // setAllPos: the step it had prepared is forgotten
		}
	}
}

// modifyExplodLook gives e the parameters of how it is drawn. They write fields of their own, so that their
// order, and that of modifyExplodHold's, changes nothing: relativeTime reads the age of e, which none writes.
func modifyExplodLook(e *Explod, m *evaluator.ExplodModification) {
	if m.SetSprPriority {
		e.SprPriority = m.SprPriority
	}
	// ontop puts the explod on layer 1 over every priority; not ontop only
	// takes back what ontop did (bytecode.go:7428-7440).
	if m.SetOnTop && m.OnTop {
		e.OnTop, e.LayerNo, e.SprPriority = true, 1, 0
	}
	if m.SetOnTop && !m.OnTop && e.OnTop {
		e.OnTop, e.LayerNo = false, 0
	}
	// under only ever turns on (bytecode.go:7441-7448).
	if m.SetUnder && m.Under {
		e.Under = true
	}
	if m.SetLayerNo {
		e.LayerNo = m.LayerNo
	}
	if m.SetScale {
		e.Scale = m.Scale
	}
	if m.SetAngle {
		e.Angle = m.Angle
	}
	if m.SetTrans {
		e.Trans, e.Alpha = m.Trans, m.Alpha
	}
	if m.SetAnim {
		e.Anim, e.Common, e.GoFx, e.AnimTime = m.Anim, m.Common, m.GoFx, 0
	}
}

// modifyExplodHold gives e the parameters of how long it lasts and what removes or holds it in a pause or a hit.
func modifyExplodHold(e *Explod, m *evaluator.ExplodModification) {
	if m.SetRemoveTime {
		e.RemoveTime = relativeTime(e, m.RemoveTime, m.Relative)
	}
	if m.SetRemoveOnGetHit {
		e.RemoveOnGetHit = m.RemoveOnGetHit
	}
	if m.SetSuperMoveTime {
		e.SuperMoveTime = relativeTime(e, m.SuperMoveTime, m.Relative)
	}
	if m.SetPauseMoveTime {
		e.PauseMoveTime = relativeTime(e, m.PauseMoveTime, m.Relative)
	}
	if m.SetHoldsInHitPause {
		e.HoldsInHitPause = m.HoldsInHitPause
	}
}

// DrawnAngle is the turn it is drawn with, in degrees counter-clockwise: the other way for one that faces left or is
// upside down, not for one that is both (Explod.cueDraw, v1.0.0, char.go:2193-2200).
func (e *Explod) DrawnAngle() float64 {
	if (e.Facing == match.FacingLeft) != e.VFlip {
		return -e.Angle
	}
	return e.Angle
}

// relativeTime is a modified bindtime or removetime: from the explod's age
// for an Ikemen GO character's positive one.
func relativeTime(e *Explod, t int, relative bool) int {
	if relative && t > 0 {
		if e.aged {
			return e.Time - 1 + t
		}
		return e.Time + t
	}
	return t
}

// explodIDs are owner's explods' ids, for NumExplod.
func explodIDs(explods []Explod, owner int) []int {
	var ids []int
	for i := range explods {
		e := &explods[i]
		if e.Owner == owner && e.ID >= 0 {
			ids = append(ids, e.ID)
		}
	}
	return ids
}

// explodOwnPals is explodIDs' list of whether each explod has a palette of its own.
func explodOwnPals(explods []Explod, owner int) []bool {
	var own []bool
	for i := range explods {
		e := &explods[i]
		if e.Owner == owner && e.ID >= 0 {
			own = append(own, e.OwnPal)
		}
	}
	return own
}

// tickExplods updates the player's live explods, then makes those the player
// and its helpers asked for this tick, and leaves each its explod ids.
//
// The update comes first although Ikemen GO updates after the action
// (system.go:2923, 2977): an explod is drawn from what it was before that update
// (the sprite is chosen before the animation steps, char.go:2263 and 2329, and
// the new position is only applied later, 2316), so the engine's explod at the end
// of tick t is the picture of tick t. Recorded on pictures: a Kung Fu Man explod
// with a velocity of 10 and one-tick frames, 5 ticks, Ikemen GO against the game
// with this order: identical; with the update after the action: one tick ahead.
// That holds for the movement and the animation only: the removal and the bind
// are made inside the same update, after the controllers, and the picture shows
// them, which removeEndedExplods and the bindtime of modifyExplod give back
// (shots of a removetime lowered by ModifyExplod, a removetime 0 and a bindtime 0).
func tickExplods(rt *FighterRuntime, runtimes *[match.MaxPlayers]FighterRuntime, prog FighterProgram, camera evaluator.Camera, pause pauseKind, shownBefore float32) {
	// Nothing to do allocates nothing: most ticks of most characters.
	if len(rt.Explods) == 0 && len(rt.Context.NewExplods) == 0 && len(rt.Context.RemovedExplods) == 0 && len(rt.Context.ModifiedExplods) == 0 && len(rt.Context.PalRemapOps) == 0 && len(rt.Helpers) == 0 && len(rt.departed) == 0 {
		rt.Context.ExplodIDs, rt.Context.ExplodOwnPal = nil, nil
		return
	}
	updateExplods(rt, runtimes, prog, pause, camera, shownBefore)
	spawnExplods(rt, runtimes, 0, &rt.Context, 0, camera, pause)
	for i := range rt.Helpers {
		h := &rt.Helpers[i]
		spawnExplods(rt, runtimes, h.Serial, &h.Context, h.PalFXOwner, camera, pause)
	}
	for i := range rt.departed {
		h := &rt.departed[i]
		spawnExplods(rt, runtimes, h.Serial, &h.Context, h.PalFXOwner, camera, pause)
	}
	rt.departed = nil
	removeEndedExplods(rt, prog.animationTable())
	rt.Context.ExplodIDs, rt.Context.ExplodOwnPal = explodIDs(rt.Explods, 0), explodOwnPals(rt.Explods, 0)
	for i := range rt.Helpers {
		rt.Helpers[i].Context.ExplodIDs, rt.Helpers[i].Context.ExplodOwnPal = explodIDs(rt.Explods, rt.Helpers[i].Serial), explodOwnPals(rt.Explods, rt.Helpers[i].Serial)
	}
}

// removeEndedExplods drops the explods the tick's controllers left past their
// remove time: Ikemen GO's update removes an explod whose time (before its own
// step) has reached it (char.go:2150-2154), after the Explod and ModifyExplod of
// the tick, so a ModifyExplod below the time, or removetime 0 on a new explod,
// takes it away in the tick, never drawn. An explod that did not step (a pause)
// is left to its next update.
func removeEndedExplods(rt *FighterRuntime, anims map[int]air.Animation) {
	kept := rt.Explods[:0]
	for i := range rt.Explods {
		e := &rt.Explods[i]
		// One whose animation is missing (made so, or changed so by a ModifyExplod) goes in the
		// tick it is made: its update finds no animation (char.go:2136-2139).
		if _, present := anims[e.Anim]; !e.Common && len(anims) > 0 && !present {
			continue
		}
		timeBefore := e.Time
		if e.aged {
			timeBefore--
		}
		if e.RemoveTime >= 0 && timeBefore >= e.RemoveTime {
			continue
		}
		kept = append(kept, *e)
	}
	rt.Explods = kept
}

// HasShadow is whether the explod casts a shadow: its shadow color is not black
// (char.go:2497-2500).
func (e Explod) HasShadow() bool { return e.Shadow != [3]int{} }

// HasReflection is whether the explod has a reflection: one below 0 follows the
// shadow, one above 0 is always there (char.go:2519).
func (e Explod) HasReflection() bool {
	return e.Reflection > 0 || (e.Reflection < 0 && e.HasShadow())
}

// ShadowAlpha is the alpha its shadow is drawn at when its Trans is set: 255 less the
// destination alpha of it, 256 when that is more than 255 (char.go:2501-2504). With
// no Trans (fromFrame true) the shadow list takes it from the blend of the frame the
// explod shows, 255 less evaluator.FrameDstAlpha of it (anim.go:1726-1730), which only
// the host knows: it holds the explod's animation.
func (e Explod) ShadowAlpha() (alpha int, fromFrame bool) {
	if e.Trans == "" {
		return 0, true
	}
	alpha = 255 - e.Alpha[1]
	if alpha < 0 {
		return 256, false
	}
	return alpha, false
}
