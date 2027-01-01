package statemachine

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// Movement, animation, control, state-type and life controllers. Each is
// grounded in Ikemen GO's src/bytecode.go (the controller's Run method) and
// src/char.go (the Char method it calls), cited per handler below.
//
// Coordinate conventions, see .vibe/decisions/020: Ikemen GO stores X
// relative to the fighter's facing (positive is forward) and Y pointing
// down; the engine stores X in world space and Y pointing up
// (match.Position, physics.Step). Every handler converts at the boundary,
// so a content author's "VelSet y = -8" is an upward 8 here.

// DefaultMaxHealth is MUGEN's default [Data] life; a character's own life
// caps LifeAdd and LifeSet (MaxHealth).
const DefaultMaxHealth = 1000

// invisibleAnim is Ikemen GO's "no sprite" animation number, the only
// negative number ChangeAnim keeps (char.go changeAnim).
const invisibleAnim = -2

func init() {
	registerResolvedActing(ControllerTypeVelSet, applyVelSet)
	registerResolvedActing(ControllerTypeVelAdd, applyVelAdd)
	registerResolvedActing(ControllerTypeVelMul, applyVelMul)
	registerResolvedActing(ControllerTypePosSet, applyPosSet)
	registerResolvedActing(ControllerTypePosAdd, applyPosAdd)
	registerActing(ControllerTypeChangeAnim, applyChangeAnim)
	registerResolvedActing(ControllerTypeCtrlSet, applyCtrlSet)
	registerActing(ControllerTypeStateTypeSet, applyStateTypeSet)
	registerResolvedActing(ControllerTypeTurn, applyTurn)
	registerResolvedActing(ControllerTypeLifeAdd, applyLifeAdd)
	registerResolvedActing(ControllerTypeLifeSet, applyLifeSet)
	registerResolvedActing(ControllerTypeRedLifeAdd, applyRedLifeAdd)
	registerResolvedActing(ControllerTypeRedLifeSet, applyRedLifeSet)
	registerResolvedActing(ControllerTypeScoreAdd, applyScoreAdd)
	registerResolvedActing(ControllerTypeGravity, applyGravity)
	registerForMatch(ControllerTypeNull, applyNull)
	registerActing(ControllerTypePlayerPush, applyPlayerPush)
}

// worldX converts an Ikemen GO facing-relative X to the engine's world-space
// X (char.go addX: x*c.facing). Adding to zero normalizes a negative zero,
// which would otherwise serialize as "-0" in JSON.
func worldX(x float64, f match.Facing) float64 {
	if f == match.FacingLeft {
		return 0 - x
	}
	return 0 + x
}

// noNegativeZero returns v, with a negative zero turned into +0.
func noNegativeZero(v float64) float64 {
	return 0 + v
}

// evalOptional evaluates ctrl's parameter key as an expression, reporting
// ok false when the parameter is absent.
func evalOptional(ctrl cns.Controller, key string, ctx *evaluator.Context) (value float64, ok bool, err error) {
	raw, present := ctrl.Parameters[key]
	if !present {
		return 0, false, nil
	}
	v, err := evaluator.EvaluateMut(raw, ctx)
	if err != nil {
		return 0, false, fmt.Errorf("%s %s %q: %w", ctrl.Type, key, raw, err)
	}
	return v.Float(), true, nil
}

// evalPart evaluates part, one item of ctrl's list parameter key, with an
// error naming the controller and the parameter as evalOptional's does.
func evalPart(ctrl cns.Controller, key, part string, ctx *evaluator.Context) (evaluator.Value, error) {
	v, err := evaluator.EvaluateMut(part, ctx)
	if err != nil {
		return v, fmt.Errorf("%s %s %q: %w", ctrl.Type, key, part, err)
	}
	return v, nil
}

// evalRequired is evalOptional for a parameter the controller cannot run
// without (Ikemen GO's compiler marks it required).
func evalRequired(ctrl cns.Controller, key string, ctx *evaluator.Context) (float64, error) {
	value, ok, err := evalOptional(ctrl, key, ctx)
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, fmt.Errorf("%s is missing its required %q parameter", ctrl.Type, key)
	}
	return value, nil
}

// axes is a controller's optional "x" and "y" parameters, in Ikemen GO's
// units: an omitted axis is left untouched by the controller.
type axes struct {
	x, y       float64
	hasX, hasY bool
}

func evalAxes(c *ResolvedController, ctx *evaluator.Context) (axes, error) {
	var a axes
	var err error
	if a.x, a.hasX, err = c.evalParam(posSetX, ctx); err != nil {
		return axes{}, err
	}
	if a.y, a.hasY, err = c.evalParam(posSetY, ctx); err != nil {
		return axes{}, err
	}
	return a, nil
}

// worldY converts an Ikemen GO Y (down is positive) to the engine's Y (up
// is positive). Written as a subtraction from zero so a zero input stays
// +0 instead of becoming -0, which would serialize as "-0" in JSON.
func worldY(y float64) float64 {
	return 0 - y
}

// applyVelSet sets the velocity of on on each given axis (velSet.Run, bytecode.go:5858-5880): the value of the runner, in
// the space of on, along the facing of on.
func applyVelSet(c *ResolvedController, runner, on *evaluator.Context) error {
	a, err := evalAxes(c, runner)
	if err != nil {
		return err
	}
	scale := spaceScale(runner, on)
	if a.hasX {
		on.Velocity.X = match.Float32(worldX(match.ToCommon(a.x, scale), on.Facing))
	}
	if a.hasY {
		on.Velocity.Y = match.Float32(worldY(match.ToCommon(a.y, scale)))
	}
	return nil
}

// applyVelAdd adds to the velocity of on on each given axis (velAdd.Run, bytecode.go:5882-5904), as velSet gives it.
func applyVelAdd(c *ResolvedController, runner, on *evaluator.Context) error {
	a, err := evalAxes(c, runner)
	if err != nil {
		return err
	}
	scale := spaceScale(runner, on)
	if a.hasX {
		on.Velocity.X = match.Float32(on.Velocity.X + worldX(match.ToCommon(a.x, scale), on.Facing))
	}
	if a.hasY {
		on.Velocity.Y = match.Float32(on.Velocity.Y - match.ToCommon(a.y, scale))
	}
	return nil
}

// applyVelMul multiplies the velocity on each given axis. Ikemen GO
// bytecode.go velMul.Run: crun.vel[0|1] *= value. A factor is
// direction-free, so the world-space X needs no facing conversion.
func applyVelMul(c *ResolvedController, runner, on *evaluator.Context) error {
	a, err := evalAxes(c, runner)
	if err != nil {
		return err
	}
	if a.hasX {
		on.Velocity.X = noNegativeZero(match.Float32(on.Velocity.X * a.x))
	}
	if a.hasY {
		on.Velocity.Y = noNegativeZero(match.Float32(on.Velocity.Y * a.y))
	}
	return nil
}

// applyPosSet moves on to the given coordinates (posSet.Run, bytecode.go:5786-5820): x is the camera in the space of on
// plus the value of the runner in it, y the value plus the ground level; the engine's ground is Y = 0 (see
// .vibe/decisions/020), and the camera is the one the caller gave.
// A fighter a bind holds keeps what it is given as the offset of the bind (bindPosAdd).
func applyPosSet(c *ResolvedController, runner, on *evaluator.Context) error {
	a, err := evalAxes(c, runner)
	if err != nil {
		return err
	}
	scale := spaceScale(runner, on)
	if a.hasX {
		on.Position.X = match.Float32(noNegativeZero(match.ToCommon(a.x, scale) + on.CameraPosX()))
		movedX(on)
		if on.IsBound() {
			on.BindPosAdd[0] = match.ToCommon(a.x, scale) + on.CameraPosX()
		}
	}
	if a.hasY {
		// The place is counted from the ground level a GroundLevelOffset gave (bytecode.go:5803).
		y := match.ToCommon(a.y, scale) + on.GroundLevelOffset
		on.Position.Y = match.Float32(worldY(y))
		movedY(on)
		if on.IsBound() {
			on.BindPosAdd[1] = y
		}
	}
	return nil
}

// applyPosAdd moves on by the given offsets (posAdd.Run, bytecode.go:5822-5856), x along its facing (addX).
func applyPosAdd(c *ResolvedController, runner, on *evaluator.Context) error {
	a, err := evalAxes(c, runner)
	if err != nil {
		return err
	}
	scale := spaceScale(runner, on)
	if a.hasX {
		on.Position.X = match.Float32(on.Position.X + worldX(match.ToCommon(a.x, scale), on.Facing))
		movedX(on)
		if on.IsBound() {
			on.BindPosAdd[0] = match.ToCommon(a.x, scale)
		}
	}
	if a.hasY {
		on.Position.Y = match.Float32(on.Position.Y - match.ToCommon(a.y, scale))
		movedY(on)
		if on.IsBound() {
			on.BindPosAdd[1] = match.ToCommon(a.y, scale)
		}
	}
	return nil
}

// movedX is what a fighter does when it is put at a place on x: the place it is drawn at and that the camera follows is
// that one at once, whether it has acted or not (setPosX with all, char.go:7467-7483).
func movedX(on *evaluator.Context) {
	on.PosMoved[0] = true
	on.InterPos.X, on.HeldPos.X = on.Position.X, on.Position.X
	on.ChooseP2()
}

// movedY is movedX on y.
func movedY(on *evaluator.Context) {
	on.PosMoved[1] = true
	on.InterPos.Y, on.HeldPos.Y = on.Position.Y, on.Position.Y
}

// applyChangeAnim switches the fighter on to animation "value" and restarts it, of the player animplayerno names and
// with the sprites of the one spriteplayerno names, or readplayerid for both when neither is given; a player that is
// not there is the fighter itself (changeAnim.Run, bytecode.go:5480-5527, char.go:4690-4716). The parameters are read in
// the order the compiler writes them, the value last (compiler_functions.go:580-611).
func applyChangeAnim(ctrl cns.Controller, runner, on *evaluator.Context) error {
	animNo, _, err := evalOptional(ctrl, "animplayerno", runner)
	if err != nil {
		return err
	}
	spriteNo, _, err := evalOptional(ctrl, "spriteplayerno", runner)
	if err != nil {
		return err
	}
	readSlot, hasRead, found, err := readPlayerSlot(ctrl, runner)
	if err != nil || !found {
		return err
	}
	animSlot, spriteSlot := int(animNo)-1, int(spriteNo)-1
	if hasRead && animSlot < 0 && spriteSlot < 0 {
		animSlot, spriteSlot = readSlot, readSlot
	}
	source := on.AnimSourceOf(presentOrOwn(runner, on, animSlot, "animPlayerNo"), presentOrOwn(runner, on, spriteSlot, "spritePlayerNo"))
	return changeAnim(ctrl, runner, on, source)
}

// applyChangeAnim2 is ChangeAnim with the animation of the owner of the states of the fighter on, or of readplayerid,
// and the fighter's own sprites; it reads no animplayerno or spriteplayerno (changeAnim2.Run, bytecode.go:5529-5570).
func applyChangeAnim2(ctrl cns.Controller, runner, on *evaluator.Context) error {
	owner := on.SelfSlot()
	if on.InOpponentStates {
		owner = on.StateOwner
	}
	readSlot, hasRead, found, err := readPlayerSlot(ctrl, runner)
	if err != nil || !found {
		return err
	}
	if hasRead {
		owner = readSlot
	}
	source := on.AnimSourceOf(owner, on.SelfSlot())
	return changeAnim(ctrl, runner, on, source)
}

// readPlayerSlot is the slot of the player readplayerid names, the player that has that id or the player of the helper
// that has it. found is false when nobody has it: the controller stops there and does nothing (bytecode.go:5519-5523).
func readPlayerSlot(ctrl cns.Controller, runner *evaluator.Context) (slot int, has, found bool, err error) {
	id, has, err := evalOptional(ctrl, "readplayerid", runner)
	if err != nil || !has {
		return 0, false, true, err
	}
	ref, ok := runner.RefOfID(int(id))
	return ref.Slot, true, ok, nil
}

// presentOrOwn is slot when a player is in it, else the fighter's own: a negative slot says none, another warns (changeAnim,
// v1.0.0, char.go:4698-4712).
func presentOrOwn(runner, on *evaluator.Context, slot int, name string) int {
	if slot < 0 {
		return on.SelfSlot()
	}
	if !on.HasPlayer(slot) {
		runner.Warnings = append(runner.Warnings, fmt.Sprintf("Invalid %s: %d", name, slot+1))
		return on.SelfSlot()
	}
	return slot
}

// changeAnim switches the fighter on to animation "value" of the characters source names, and restarts it. elem and
// elemtime are read before the value, as the compiler writes them (compiler_functions.go:580-611). Ikemen GO
// bytecode.go changeAnim.Run calls char.go changeAnim (a negative number other than -2 becomes 0) and
// then, when "elem" or "elemtime" was given, setAnimElem: the triggers read after it in the tick see the element it
// moved to.
func changeAnim(ctrl cns.Controller, runner, on *evaluator.Context, source evaluator.AnimSource) error {
	elem, hasElem, err := evalOptional(ctrl, "elem", runner)
	if err != nil {
		return err
	}
	elemTime, hasElemTime, err := evalOptional(ctrl, "elemtime", runner)
	if err != nil {
		return err
	}
	value, err := evalRequired(ctrl, "value", runner)
	if err != nil {
		return err
	}

	anim := int(value)
	if anim < 0 && anim != invisibleAnim {
		anim = 0
	}
	// A missing animation changes nothing (changeAnimEx, char.go:4648-4661).
	// The element still moves in the animation that plays (bytecode.go:5503-5507).
	if on.AnimDefined(anim, source) {
		on.ChangeAnim(anim, source)
	}
	if hasElem || hasElemTime {
		on.SetAnimElem(int(elem), int(elemTime))
	}
	if on != runner {
		on.FrameChanged = true
	}
	return nil
}

// applyCtrlSet gives or takes the fighter's control. Ikemen GO bytecode.go
// ctrlSet.Run: setSCF(SCF_ctrl, value).
func applyCtrlSet(c *ResolvedController, runner, on *evaluator.Context) error {
	value, err := c.evalRequired(valueParamValue, runner)
	if err != nil {
		return err
	}
	on.Ctrl = value != 0
	return nil
}

// applyStateTypeSet changes the state type and move type. Ikemen GO
// bytecode.go stateTypeSet.Run converts each parameter by its first letter,
// case-insensitively (stateTypeValue, moveTypeValue, physicsTypeValue) and
// treats U as "unchanged". It is also the only controller that sets the
// move type: Ikemen GO has no MoveTypeSet. The physics type sets
// Context.Physics, which decides whether Tick applies gravity (see
// .vibe/decisions/020).
func applyStateTypeSet(ctrl cns.Controller, _, on *evaluator.Context) error {
	// value stands for statetype when that is not given (compiler_functions.go:3651-3662).
	raw, ok := ctrl.Parameters["statetype"]
	if !ok {
		raw, ok = ctrl.Parameters["value"]
	}
	if ok {
		letter, err := typeLetter(ctrl, "statetype", raw, "SCALU")
		if err != nil {
			return err
		}
		if letter != 'U' {
			on.ChangeStateType(letter)
		}
	}
	if raw, ok := ctrl.Parameters["movetype"]; ok {
		letter, err := typeLetter(ctrl, "movetype", raw, "IAHU")
		if err != nil {
			return err
		}
		if letter != 'U' {
			on.ChangeMoveType(letter)
		}
	}
	if raw, ok := ctrl.Parameters["physics"]; ok {
		letter, err := typeLetter(ctrl, "physics", raw, "SCANU")
		if err != nil {
			return err
		}
		if letter != 'U' {
			on.Physics = letter
		}
	}
	return nil
}

// typeLetter reads raw's first letter, upper-cased, accepting it when it is
// one of allowed. Surrounding quotes (a .zss string) are ignored.
func typeLetter(ctrl cns.Controller, key, raw, allowed string) (byte, error) {
	s := strings.Trim(strings.TrimSpace(raw), `"`)
	if s == "" || !strings.Contains(allowed, strings.ToUpper(s[:1])) {
		return 0, fmt.Errorf("%s %s %q must start with one of %s", ctrl.Type, key, raw, allowed)
	}
	return strings.ToUpper(s[:1])[0], nil
}

// applyTurn flips the facing. Ikemen GO bytecode.go turn.Run calls
// char.go setFacing(-facing), which also negates its facing-relative vel[0]
// so the world-space velocity is unchanged -- already the case here, where
// Velocity.X is stored in world space.
func applyTurn(_ *ResolvedController, _, on *evaluator.Context) error {
	if on.Facing == match.FacingRight {
		on.Facing = match.FacingLeft
		return nil
	}
	on.Facing = match.FacingRight
	return nil
}

// applyLifeAdd adds "value" to the health of the fighter on. Ikemen GO bytecode.go
// lifeAdd.Run calls char.go lifeAdd: "kill" defaults to true and, when
// false, damage that would reach 0 leaves 1; the result is clamped to
// [0, max] by lifeSet. Unless "absolute", the value is divided by the
// final defence of on, a loss of less than 1 then counting 1
// (char.go:8698-8708); a healing is always absolute when the fighter that runs the
// controller is a MUGEN character's (bytecode.go:10096-10101).
// A fighter already at 0 health stays there: Ikemen GO keeps its KO flag
// through lifeAdd, while the engine reads KO from health alone, so adding
// life to a KO'd fighter must not revive it (see .vibe/decisions/020).
func applyLifeAdd(c *ResolvedController, runner, on *evaluator.Context) error {
	value, err := c.evalRequired(lifeAddValue, runner)
	if err != nil {
		return err
	}
	kill, hasKill, err := c.evalParam(lifeAddKill, runner)
	if err != nil {
		return err
	}
	canKill := !hasKill || kill != 0
	absolute, _, err := c.evalParam(lifeAddAbsolute, runner)
	if err != nil {
		return err
	}

	if int(value) == 0 {
		return nil
	}
	add := float64(int(value))
	addLife(on, add, absolute == 0 && (runner.RunsIkemenStates() || add < 0), canKill)
	return nil
}

// addLife is lifeAdd (char.go:8922-8960): add over the final defence when
// scaled, a loss of 1 at least, rounded, one life left without canKill.
func addLife(ctx *evaluator.Context, add float64, scaled, canKill bool) {
	defence := ctx.FinalDefence()
	if scaled && defence != 0 {
		add /= defence
	}
	if add > -1 && add < 0 {
		add = -1
	}
	change := int(math.Round(add))
	if change < 0 {
		ctx.ReceivedDamage += min(ctx.Health, -change)
	}
	health := ctx.Health + change
	if !canKill && health <= 0 {
		// In the states of an Ikemen GO character one without life already has none still (v1.0.0, char.go:8721-8727).
		if ctx.Health > 0 || !ctx.RunsIkemenStates() {
			health = 1
		} else {
			health = 0
		}
	}
	SetLife(ctx, health)
}

// applyLifeSet sets the fighter's health, clamped to [0, max]. Ikemen GO
// bytecode.go lifeSet.Run calls char.go lifeSet: Clamp(life, 0, lifeMax).
// A knocked out fighter gets the life and stays knocked out, as in applyLifeAdd (v1.0.0, char.go:8738-8743).
func applyLifeSet(c *ResolvedController, runner, on *evaluator.Context) error {
	value, err := c.evalRequired(valueParamValue, runner)
	if err != nil {
		return err
	}
	SetLife(on, int(value))
	return nil
}

// SetLife is lifeSet (char.go:8738-8743), the one place that writes a fighter's life
// in a turn: nothing changes for a fighter that is alive in the time of the round
// where no damage is taken, otherwise the life is clamped within 0 and the
// character's life.
func SetLife(ctx *evaluator.Context, life int) {
	if ctx.RoundNoDamage && !ctx.KnockedOut {
		return
	}
	ctx.Health = clampHealth(life, ctx)
}

// clampHealth keeps health within 0 and the character's life (lifeMax,
// its [Data] life, char.go:4615-4630).
func clampHealth(health int, ctx *evaluator.Context) int {
	health = min(max(health, 0), MaxHealth(ctx))
	if health == 0 {
		ctx.RedLife = 0 // a fighter with no life has no red life (char.go:8997)
	}
	return health
}

// MaxHealth is the fighter's life: its life max in the match when the engine
// gives one (Context.LifeMax), else its [Data] life constant (1000 by
// default).
func MaxHealth(ctx *evaluator.Context) int {
	if ctx.LifeMax > 0 {
		return ctx.LifeMax
	}
	return ctx.Consts.Lookup("data.life").Int()
}

// applyGravity accelerates the fighter downward by its gravity.
// Ikemen GO bytecode.go gravity.Run calls char.go gravity: vel[1] += yaccel
// (Y down there, so the engine subtracts, as physics.Step does).
func applyGravity(_ *ResolvedController, _, on *evaluator.Context) error {
	on.Velocity.Y = match.Float32(on.Velocity.Y - on.Gravity())
	return nil
}

// applyNull does nothing, like Ikemen GO's Null controller.
func applyNull(_ cns.Controller, ctx *evaluator.Context) error {
	return nil
}

// reportUnsupported records that a controller of type t (lower-cased) fired
// without an implementation, once per type.
func reportUnsupported(ctx *evaluator.Context, t string) {
	if t == hitDefKey || slices.Contains(ctx.Unsupported, t) {
		return
	}
	ctx.Unsupported = append(ctx.Unsupported, t)
}

// TakeUnsupported returns the types reported on ctx (nil when none) and
// empties ctx.Unsupported while keeping its backing array for reuse.
func TakeUnsupported(ctx *evaluator.Context) []string {
	reported := ctx.Unsupported
	ctx.Unsupported = reported[:0]
	if len(reported) == 0 {
		return nil
	}
	return reported
}

var hitDefKey = strings.ToLower(ControllerTypeHitDef)

// lowerTypes memoizes strings.ToLower by the controller type as written, so
// dispatching a controller every tick does not allocate a lower-cased copy
// (the same per-tick reparse-avoidance convention as playSndValueCache). It
// only grows by the distinct spellings of controller types in loaded
// characters. Unsynchronized for the same single-threaded reason.
var lowerTypes = make(map[string]string)

func lowerType(controllerType string) string {
	if lowered, ok := lowerTypes[controllerType]; ok {
		return lowered
	}
	lowered := strings.ToLower(controllerType)
	lowerTypes[controllerType] = lowered
	return lowered
}

// applyPlayerPush sets the push properties of on for the current tick (playerPush.Run, bytecode.go:10612-10640): value
// sets the playerpush flag, priority the push priority, affectteam E/F/B gives 1/-1/0; its compiler asks for at least
// one parameter (compiler_functions.go:3546-3590). The start of the tick resets the three (startOver).
func applyPlayerPush(ctrl cns.Controller, runner, on *evaluator.Context) error {
	value, hasValue, err := evalOptional(ctrl, "value", runner)
	if err != nil {
		return err
	}
	priority, hasPriority, err := evalOptional(ctrl, "priority", runner)
	if err != nil {
		return err
	}
	raw, hasTeam := ctrl.Parameters["affectteam"]
	if !hasValue && !hasPriority && !hasTeam {
		return fmt.Errorf("%s needs at least one of value, priority, affectteam", ctrl.Type)
	}
	if hasTeam {
		letter, err := typeLetter(ctrl, "affectteam", raw, "EFB")
		if err != nil {
			return err
		}
		switch letter {
		case 'E':
			on.PushAffectTeam = 1
		case 'F':
			on.PushAffectTeam = -1
		default:
			on.PushAffectTeam = 0
		}
	}
	if hasValue {
		on.PlayerPush = value != 0
	}
	if hasPriority {
		on.PushPriority = int(priority)
	}
	return nil
}

// applyRedLifeAdd adds "value" to the red life of the fighter on, divided by its final defence unless
// "absolute", rounded, and kept between the life and the life max (redLifeAdd,
// char.go:9082-9092; bytecode.go:13278-13295).
func applyRedLifeAdd(c *ResolvedController, runner, on *evaluator.Context) error {
	value, err := c.evalRequired(redLifeAddValue, runner)
	if err != nil {
		return err
	}
	absolute, _, err := c.evalParam(lifeAddAbsolute, runner)
	if err != nil {
		return err
	}
	if int(value) == 0 {
		return nil
	}
	add := float64(int(value))
	if defence := on.FinalDefence(); absolute == 0 && defence != 0 {
		add /= defence
	}
	SetRedLifeTo(on, on.RedLife+int(math.Round(add)))
	return nil
}

// applyRedLifeSet sets the red life (redLifeSet, char.go:9094-9110).
func applyRedLifeSet(c *ResolvedController, runner, on *evaluator.Context) error {
	value, err := c.evalRequired(valueParamValue, runner)
	if err != nil {
		return err
	}
	SetRedLifeTo(on, int(value))
	return nil
}

// SetRedLifeTo sets a fighter's red life to value, kept between its life and its life
// max (redLifeSet, char.go:9094-9110): a fighter without life has none, and none
// changes while the round forbids damage or the red life is off.
func SetRedLifeTo(ctx *evaluator.Context, value int) {
	if ctx.KnockedOut {
		ctx.RedLife = 0
		return
	}
	if ctx.NoRedLife || ctx.RoundNoDamage {
		return
	}
	ctx.RedLife = min(max(value, ctx.Health), MaxHealth(ctx))
}
