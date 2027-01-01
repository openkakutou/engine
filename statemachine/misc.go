package statemachine

import (
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

func init() {
	registerResolvedActing("VarRandom", applyVarRandom)
	registerResolvedActing("PowerSet", applyPowerSet)
	registerActing("AttackMulSet", applyAttackMulSet)
	registerActing("MoveHitReset", applyMoveHitReset)
	registerActing("RemapSprite", applyRemapSprite)
	registerActing("HitAdd", applyHitAdd)
	registerActing("AttackDist", applyAttackDist)
	registerActing("Offset", applyOffset)
	registerActing("ExplodBindTime", applyExplodBindTime)
}

// applyVarRandom is varRandom.Run (bytecode.go:11373-11402): var(v) of the fighter on gets a random
// integer of range (0 to 1000; one value is 0 to it), drawn from the seed of the match, the runner's.
func applyVarRandom(c *ResolvedController, runner, on *evaluator.Context) error {
	v, _, err := c.evalParam(varRandomV, runner)
	if err != nil {
		return err
	}
	lo, hi := int32(0), int32(1000)
	rng := c.param(varRandomRange)
	if rng.present {
		var bounds [2]int32
		evaluated := 0
		for i := range rng.parts {
			if rng.parts[i].raw == "" {
				break
			}
			b, err := c.evalPart(rng, i, runner)
			if err != nil {
				return err
			}
			bounds[i] = int32(b.Int())
			evaluated++
		}
		switch evaluated {
		case 1:
			hi = bounds[0]
		case 2:
			lo, hi = bounds[0], bounds[1]
		}
	}
	// RandI draws before varSet checks the index (bytecode.go varRandom.Run);
	// AssignVar sets nothing for a negative one.
	drawn := evaluator.RandomRange(runner, lo, hi)
	_, err = on.AssignVar("var", int(v), evaluator.IntValue(int(drawn)))
	return err
}

// applyPowerSet is powerSet.Run (bytecode.go:10162-10186): the power of the player of the fighter on, a helper's own, is
// value, kept within 0 and the player's maximum (powerOwner, v1.0.0, char.go:8819-8821).
func applyPowerSet(c *ResolvedController, runner, on *evaluator.Context) error {
	v, ok, err := c.evalParam(valueParamValue, runner)
	if err != nil || !ok {
		return err
	}
	owner := on.Player()
	owner.Power = owner.ClampPower(int(v))
	return nil
}

// applyAttackMulSet is attackMulSet.Run (v1.0.0, bytecode.go:11822-11845): value multiplies all the fighter's hits
// take; damage, redlife, dizzypoints and guardpoints each their own, after it.
func applyAttackMulSet(ctrl cns.Controller, runner, on *evaluator.Context) error {
	for _, key := range [...]string{"value", "damage", "redlife", "dizzypoints", "guardpoints"} {
		v, ok, err := evalOptional(ctrl, key, runner)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		all := key == "value"
		if all || key == "damage" {
			on.AttackMul, on.HasAttackMul = v, true
		}
		if all || key == "redlife" {
			on.AttackMulRedLife, on.HasAttackMulRedLife = v, true
		}
		if all || key == "dizzypoints" {
			on.AttackMulDizzyPoints, on.HasAttackMulDizzyPoints = v, true
		}
		if all || key == "guardpoints" {
			on.AttackMulGuardPoints, on.HasAttackMulGuardPoints = v, true
		}
	}
	return nil
}

// applyMoveHitReset is moveHitReset.Run (clearMoveHit, char.go:4993): the
// move's contact is forgotten.
func applyMoveHitReset(_ cns.Controller, _, on *evaluator.Context) error {
	on.MoveContactTime, on.ContactGuarded = 0, false
	return nil
}

// applyHitAdd is hitAdd (v1.0.0, char.go:7521-7553): value adds to the hit counts of the fighter on and to the hits its
// target has received, not to its GetHitVar(hitcount).
func applyHitAdd(ctrl cns.Controller, runner, on *evaluator.Context) error {
	v, ok, err := evalOptional(ctrl, "value", runner)
	if err != nil || !ok || int(v) == 0 {
		return err
	}
	on.HitCount += int(v)
	on.UniqHitCount += int(v)
	if runner.ActOnTarget != nil {
		runner.ActOnTarget(runner, on, evaluator.TargetOp{Kind: "hitadd", Value: int(v)})
	}
	return nil
}

// applyRemapSprite is remapSprite.Run (v1.0.0, bytecode.go:12527-12566): reset forgets the remaps of the fighter on, then
// preset adds those of a [RemapPreset] section of its constants file, then source and dest add one: the sprite dest is
// shown wherever the animation names source.
func applyRemapSprite(ctrl cns.Controller, runner, on *evaluator.Context) error {
	reset, _, err := evalOptional(ctrl, "reset", runner)
	if err != nil {
		return err
	}
	if reset != 0 {
		on.SpriteRemaps = nil
	}
	preset := strings.Trim(strings.TrimSpace(ctrl.Parameters["preset"]), `"`)
	on.SpriteRemaps = on.SpriteRemaps.WithAll(on.Consts.RemapPreset(preset))
	source, err := spriteParam(ctrl, "source", runner)
	if err != nil {
		return err
	}
	dest, err := spriteParam(ctrl, "dest", runner)
	if err != nil {
		return err
	}
	on.SpriteRemaps = on.SpriteRemaps.With(source, dest)
	return nil
}

// spriteParam is the sprite (group, image) a parameter names, -1 for a number it does not write.
func spriteParam(ctrl cns.Controller, name string, ctx *evaluator.Context) ([2]int, error) {
	sprite := [2]int{-1, -1}
	raw, written := ctrl.Parameters[name]
	if !written {
		return sprite, nil
	}
	parts := evaluator.SplitList(raw)
	for i, part := range parts[:min(len(parts), len(sprite))] {
		v, err := evalPart(ctrl, name, part, ctx)
		if err != nil {
			return sprite, err
		}
		sprite[i] = v.Int()
	}
	return sprite, nil
}

// applyAttackDist is attackDist.Run: value, or width, sets the current HitDef's guard.dist reach of on, front and back,
// never below 0, in its space (v1.0.0, compiler_functions.go:3892-3899, bytecode.go:10977-11012; the match buu-vs-kfm of
// the store, tick 454).
// shortcut: height and depth are not read.
func applyAttackDist(ctrl cns.Controller, runner, on *evaluator.Context) error {
	scale := spaceScale(runner, on)
	reach := on.GuardDist()
	for _, key := range [...]string{"value", "width"} {
		raw, ok := ctrl.Parameters[key]
		if !ok {
			continue
		}
		for i, part := range evaluator.SplitList(raw) {
			if i > 1 || part == "" {
				break
			}
			v, err := evalPart(ctrl, key, part, runner)
			if err != nil {
				return err
			}
			reach[i] = max(match.ToCommon(v.Float(), scale), 0)
		}
	}
	on.SetGuardDist(reach)
	return nil
}

// applyOffset is offset.Run (bytecode.go:11632-11650): x and y offset the drawing of on this tick, the runner's
// value in the space of on.
func applyOffset(ctrl cns.Controller, runner, on *evaluator.Context) error {
	scale := spaceScale(runner, on)
	for i, key := range [...]string{"x", "y"} {
		v, ok, err := evalOptional(ctrl, key, runner)
		if err != nil {
			return err
		}
		if ok {
			on.DrawOffset[i] = match.ToCommon(v, scale)
		}
	}
	return nil
}

// applyExplodBindTime is explodBindTime.Run (bytecode.go:11558): the explods of on with id
// (every one for -1) take bindtime time (0), a ModifyExplod of it alone.
func applyExplodBindTime(ctrl cns.Controller, runner, on *evaluator.Context) error {
	m := evaluator.ExplodModification{SetBindTime: true, KeepsStep: true}
	m.ID, m.Index = -1, -1
	id, ok, err := evalOptional(ctrl, "id", runner)
	if err != nil {
		return err
	}
	if ok {
		m.ID = int(id)
	}
	t, _, err := evalOptional(ctrl, "time", runner)
	if err != nil {
		return err
	}
	m.BindTime = int(t)
	on.QueueExplodModification(m)
	return nil
}
