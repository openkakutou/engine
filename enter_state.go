package engine

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/statemachine"
)

// entryHeader is a Statedef header as enterState applies it.
type entryHeader struct {
	cns.StateDef
	// script reports a .zss header (zssexec.Header): every value field it
	// writes is in HeaderExprs, so an absent ctrl was omitted. A .cns
	// StateDef cannot tell an omitted ctrl from "ctrl = 0".
	script bool
}

// stateHeader returns the header of state number -- a .zss Statedef's
// header converted (zssexec.Header) -- and whether the program defines it in
// either format. A state the program does not define gets the header of
// Ikemen GO's empty state: state type, move type and physics "unchanged"
// (ST_U, MT_U, char.go:6884-6887) and nothing else written.
func (p FighterProgram) stateHeader(number int) (entryHeader, bool) {
	if def, ok := p.States[number]; ok {
		return entryHeader{StateDef: def}, true
	}
	def, ok := p.script.Header(number)
	if !ok {
		return entryHeader{StateDef: emptyStateDef(number)}, false
	}
	return entryHeader{StateDef: def, script: true}, true
}

// emptyStateDef is the header of the empty state a change to state number
// enters when the character lacks it. Written is non-nil and empty so no
// field (ctrl, anim) reads as written.
func emptyStateDef(number int) cns.StateDef {
	return cns.StateDef{
		Number:   number,
		Type:     "U",
		MoveType: "U",
		Physics:  "U",
		Written:  map[string]string{},
	}
}

// cutSoundsOfState ends the sounds the char asked to stop with its state (stoponchangestate; stateChange2, v1.0.0,
// char.go:6714-6720), those of this turn included.
func cutSoundsOfState(ctx *evaluator.Context) {
	ctx.SoundCuts.ChangedState = true
	ctx.TurnSounds = slices.DeleteFunc(ctx.TurnSounds, func(s evaluator.SoundEvent) bool { return s.Mix.StopOnChangeState })
}

// enterState applies the bookkeeping of entering the state def to ctx,
// whose StateNo is already the new state's, in Ikemen GO's order:
// stateChange1 restarted the persistent counters, StateBytecode.init
// sets the types (bytecode.go:17032-17076), then stateDef.Run runs the
// header fields that are written, each evaluated now (bytecode.go:5444-5512;
// compiler.go:7020-7130 makes all but the persist flags optional). It reports
// whether the header restarted the animation: without anim, the current one
// keeps running. Shared by tickFighter's state changes, NewRuntime and the
// get-hit entry.
func enterState(ctx *evaluator.Context, def entryHeader) (animRestarted bool, err error) {
	enterTypes(ctx, def)
	if err := enterPersistence(ctx, def); err != nil {
		return false, err
	}
	if err := enterSprPriority(ctx, def); err != nil {
		return false, err
	}
	if err := enterFaceP2(ctx, def); err != nil {
		return false, err
	}
	if err := enterJuggle(ctx, def); err != nil {
		return false, err
	}
	if err := enterVelSet(ctx, def); err != nil {
		return false, err
	}
	animRestarted, err = enterAnim(ctx, def)
	if err != nil {
		return false, err
	}
	if err := enterCtrlAndPower(ctx, def); err != nil {
		return false, err
	}
	return animRestarted, nil
}

// enterTypes restarts the time of the state and sets its physics, state type and move type.
func enterTypes(ctx *evaluator.Context, def entryHeader) {
	ctx.FollowStateOwner()
	cutSoundsOfState(ctx)
	ctx.Time = 0
	// An omitted physics is N (Ikemen GO newStateBytecode); U or an unknown
	// letter keeps the previous one (StateBytecode.init).
	if l := physicsLetter(def.Physics); strings.IndexByte("SCAN", l) >= 0 {
		ctx.Physics = l
	}
	// A state type or move type of U, or one that is not a known letter,
	// leaves the previous one in place (Ikemen GO bytecode.go
	// StateBytecode.init); an omitted one is S and I (newStateBytecode).
	if l := stanceLetter(def.Type); strings.IndexByte("SCAL", l) >= 0 {
		ctx.ChangeStateType(l)
	}
	if l := moveLetter(def.MoveType); strings.IndexByte("IAH", l) >= 0 {
		ctx.EnterMoveType(l)
	}
	ctx.KeepPrevMoveType = false
}

// enterPersistence clears what the state does not keep: the contact counter, the hit count and the HitDef.
func enterPersistence(ctx *evaluator.Context, def entryHeader) error {
	// Entering a state clears the contact counter unless movehitpersist,
	// and its HitDef unless hitdefpersist (bytecode.go:5456-5463): attr 0
	// never matches HitDefAttr (char.go:5829-5830).
	persist, err := headerBool(ctx, def, "movehitpersist", def.MoveHitPersist)
	if err != nil {
		return err
	}
	if !persist {
		ctx.MoveContactTime, ctx.MoveReversedTime = 0, 0
		ctx.CounterHit = false
	}
	// and the hit count unless hitcountpersist (bytecode.go:5452-5455).
	if persist, err = headerBool(ctx, def, "hitcountpersist", def.HitCountPersist); err != nil {
		return err
	}
	if !persist {
		ctx.HitCount, ctx.UniqHitCount, ctx.GuardCount = 0, 0, 0
	}
	if persist, err = headerBool(ctx, def, "hitdefpersist", def.HitDefPersist); err != nil {
		return err
	}
	if !persist {
		ctx.HitDefAttr, ctx.HitDefWritten = 0, nil
		ctx.DisarmReversal()
		ctx.HitDefGuardDist = statemachine.DefaultGuardDist(ctx)
	}
	return nil
}

// enterSprPriority sets the sprite priority the header writes.
func enterSprPriority(ctx *evaluator.Context, def entryHeader) error {
	// sprpriority, on layer 0 (bytecode.go:5469-5471); an omitted one leaves both.
	priority, hasPriority, err := headerExpr(ctx, def, "sprpriority")
	if err != nil {
		return err
	}
	sprPriority := priority.Int()
	if !hasPriority && cnsWrote(def, "sprpriority", def.SprPriority != 0) {
		sprPriority, hasPriority = def.SprPriority, true
	}
	if hasPriority {
		ctx.SprPriority, ctx.LayerNo = sprPriority, 0
	}
	return nil
}

// enterFaceP2 turns the fighter toward an opponent behind it when the header says facep2.
func enterFaceP2(ctx *evaluator.Context, def entryHeader) error {
	// facep2 turns toward an opponent behind (bytecode.go:5487-5490,
	// shouldFaceP2 char.go:6775-6800); P2Dist X reads 0 without one.
	faceP2, err := headerBool(ctx, def, "facep2", def.FaceP2)
	if err != nil {
		return err
	}
	if !faceP2 {
		return nil
	}
	behind, err := evaluator.EvaluateMut("p2dist x < 0", ctx)
	if err != nil {
		return err
	}
	if behind.Bool() && ctx.Facing == match.FacingRight {
		ctx.Facing = match.FacingLeft
	} else if behind.Bool() {
		ctx.Facing = match.FacingRight
	}
	return nil
}

// enterJuggle sets the juggle points the attack of the state costs.
func enterJuggle(ctx *evaluator.Context, def entryHeader) error {
	// The juggle points its attack costs: none out of an attack, else what the state asks,
	// else those of the state before (StateBytecode.init, bytecode.go:17077-17085, 5476-5477).
	if ctx.MoveType != 'A' {
		ctx.Juggle = 0
	}
	juggle, hasJuggle, err := headerExpr(ctx, def, "juggle")
	if err != nil {
		return err
	}
	if hasJuggle {
		ctx.Juggle = juggle.Int()
	}
	if !hasJuggle && cnsWrote(def, "juggle", def.Juggle != 0) {
		ctx.Juggle = def.Juggle
	}
	return nil
}

// enterVelSet sets the velocity the header writes.
func enterVelSet(ctx *evaluator.Context, def entryHeader) error {
	// velset: facing-relative X, Y down in Ikemen GO (bytecode.go:5493-5500).
	// Only a .zss header carries it (zssexec.Header): character's .cns
	// StateDef drops the field.
	x, hasX, err := headerVelSet(ctx, def, "velset.x", 0)
	if err != nil {
		return err
	}
	if hasX {
		ctx.Velocity.X = 0 + x.Float()
	}
	if hasX && ctx.Facing == match.FacingLeft {
		ctx.Velocity.X = 0 - x.Float()
	}
	y, hasY, err := headerVelSet(ctx, def, "velset.y", 1)
	if err != nil {
		return err
	}
	if hasY {
		ctx.Velocity.Y = 0 - y.Float()
	}
	return nil
}

// enterAnim changes the animation the header writes, and reports whether it did.
func enterAnim(ctx *evaluator.Context, def entryHeader) (animRestarted bool, err error) {
	// anim: -1 means no change, an omitted one keeps the current animation
	// (bytecode.go:5501-5507). cns.StateDef.Anim 0 stands for omitted.
	anim, hasAnim, err := headerExpr(ctx, def, "anim")
	if err != nil {
		return false, err
	}
	animNo := anim.Int()
	if !hasAnim && cnsWrote(def, "anim", def.Anim != 0) {
		animNo, hasAnim = def.Anim, true
	}
	// The state's anim is the fighter's own animation, even after a ChangeAnim2 took the
	// opponent's (bytecode.go:5490, changeAnimEx's animPlayerNo, char.go:5031).
	if hasAnim && animNo != -1 && ctx.AnimDefined(animNo, false) {
		ctx.ChangeAnim(animNo, false)
		animRestarted = true
	}
	return animRestarted, nil
}

// enterCtrlAndPower sets the control the header writes, and gives the power it adds.
func enterCtrlAndPower(ctx *evaluator.Context, def entryHeader) error {
	// ctrl (bytecode.go:5508-5510): an omitted one leaves Ctrl unchanged.
	ctrl, hasCtrl, err := headerExpr(ctx, def, "ctrl")
	if err != nil {
		return err
	}
	if hasCtrl {
		ctx.Ctrl = ctrl.Bool()
	}
	if !hasCtrl && !def.script && cnsWrote(def, "ctrl", true) {
		ctx.Ctrl = def.Ctrl
	}

	// poweradd (bytecode.go:5511-5512), clamped as the PowerAdd controller.
	power, hasPower, err := headerExpr(ctx, def, "poweradd")
	if err != nil {
		return err
	}
	add := def.PowerAdd
	if hasPower {
		add = power.Int()
	}
	owner := ctx.Player()
	owner.Power = owner.ClampPower(owner.Power + add)
	return nil
}

// headerExpr evaluates the header field name when it is written as an
// expression (cns.StateDef.HeaderExprs; every written value field of a .zss
// header), reporting ok false when it is not.
func headerExpr(ctx *evaluator.Context, def entryHeader, name string) (v evaluator.Value, ok bool, err error) {
	raw, ok := def.HeaderExprs[name]
	if !ok {
		return evaluator.Value{}, false, nil
	}
	v, err = evaluator.EvaluateMut(raw, ctx)
	if err != nil {
		return evaluator.Value{}, false, fmt.Errorf("state %d header %s %q: %w", def.Number, name, raw, err)
	}
	return v, true, nil
}

// cnsWrote reports whether a .cns header writes field, from the written
// fields character records (cns.StateDef.Written): an omitted field keeps
// the fighter's current value (Ikemen GO bytecode.go:5444-5512). A StateDef
// built without them (Written nil, e.g. by hand) falls back to fallback.
func cnsWrote(def entryHeader, field string, fallback bool) bool {
	if def.Written == nil {
		return fallback
	}
	_, ok := def.Written[field]
	return ok
}

// headerVelSet is one component of the header's velset: a .zss header's
// expression under name, or the index-th comma-separated part of a .cns
// header's written "velset = x, y" (Ikemen GO compiler.go, commit 54d4148a),
// evaluated on entry.
func headerVelSet(ctx *evaluator.Context, def entryHeader, name string, index int) (v evaluator.Value, ok bool, err error) {
	if def.script {
		return headerExpr(ctx, def, name)
	}
	raw, ok := def.Written["velset"]
	if !ok {
		return evaluator.Value{}, false, nil
	}
	// x, y and an Ikemen GO z the engine does not read ("velset = 0,0,0").
	parts := evaluator.SplitList(raw)
	if index >= len(parts) {
		return evaluator.Value{}, false, nil
	}
	part := parts[index]
	if part == "" {
		return evaluator.Value{}, false, nil
	}
	v, err = evaluator.EvaluateMut(part, ctx)
	if err != nil {
		return evaluator.Value{}, false, fmt.Errorf("state %d header velset %q: %w", def.Number, raw, err)
	}
	return v, true, nil
}

// headerBool is a boolean header field: its expression when written as one,
// else the literal value.
func headerBool(ctx *evaluator.Context, def entryHeader, name string, literal bool) (bool, error) {
	v, ok, err := headerExpr(ctx, def, name)
	if err != nil || !ok {
		return literal, err
	}
	return v.Bool(), nil
}

// moveLetter is a StateDef's move type as an upper-case letter: its first
// character, case-insensitive, and 'I' when the line was omitted.
func moveLetter(t cns.MoveType) byte {
	if t == "" {
		return 'I'
	}
	c := t[0]
	if c >= 'a' && c <= 'z' {
		c -= 'a' - 'A'
	}
	return c
}

// physicsLetter is a StateDef's physics type as an upper-case letter: its
// first character, case-insensitive, and 'N' when the line was omitted.
func physicsLetter(t cns.PhysicsType) byte {
	if t == "" {
		return 'N'
	}
	c := t[0]
	if c >= 'a' && c <= 'z' {
		c -= 'a' - 'A'
	}
	return c
}

// stanceLetter is a StateDef's type as an upper-case letter: its first
// character, case-insensitive, and 'S' when the type line was omitted (the
// MUGEN 1.1 cns doc: "If this line is omitted, it assumes the type is S").
func stanceLetter(t cns.StateType) byte {
	if t == "" {
		return 'S'
	}
	c := t[0]
	if c >= 'a' && c <= 'z' {
		c -= 'a' - 'A'
	}
	return c
}
