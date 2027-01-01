package engine

import (
	"strconv"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/statemachine"
)

// guards reports whether the defender guards an attack of params, Ikemen GO
// hitResultCheck (char.go:11466-11503): it can guard, is not already being
// hit by an unguarded hit, the attacker is not unguardable, the guardflag
// covers its stance, and it survives the guard damage.
func guards(attacker, defender *evaluator.Context, params combat.HitDefParams, guardDamage int) bool {
	if !defender.Guarding || attacker.Asserted.Has("unguardable") {
		return false
	}
	if defender.MoveType == 'H' && !defender.GetHit.Guarded {
		return false
	}
	covered := false
	switch defender.StateType {
	case 'S':
		covered = params.GuardFlag&combat.GuardHigh != 0
	case 'C':
		covered = params.GuardFlag&combat.GuardLow != 0
	case 'A':
		covered = params.GuardFlag&combat.GuardAir != 0
	}
	if !covered {
		return false
	}
	return defender.Health > guardChip(guardDamage, defender.Health, params) || defender.NoKO || defender.Asserted.Has("noguardko")
}

// guardChip is the guard damage a defender of life takes: with guard.kill 0
// it stops at life - 1 (computeDamage's kill flag, char.go:8907-8915).
func guardChip(guardDamage, life int, params combat.HitDefParams) int {
	if !params.GuardKill && guardDamage >= life {
		return max(life-1, 0)
	}
	return guardDamage
}

// projGuardDist is a projectile's guard.dist x reach, by default the
// size.proj.attack.dist.width constants (char.go:873-877, bytecode.go:9917-9928);
// none without a valid attr, which Ikemen GO's guard distance needs
// (char.go:14424).
func projGuardDist(hitDef cns.Controller, ctx *evaluator.Context) [2]float64 {
	if attr, err := evaluator.ParseAttr(hitDef.Parameters["attr"], true); err != nil || attr <= 0 {
		return [2]float64{}
	}
	reach := [2]float64{
		ctx.Consts.Lookup("size.proj.attack.dist.width.front").Number,
		ctx.Consts.Lookup("size.proj.attack.dist.width.back").Number,
	}
	return statemachine.OverrideGuardDist(reach, hitDef, ctx)
}

// hitSound is a HitDef's hitsound or guardsound, char.go:12100-12130: none
// by default; "S" reads the character's own sounds, no prefix or "F" the
// common sound file. It plays on the HitDef's hitsound.channel (guardsound.channel), by default the character's
// data.hitsound.channel, from the place of the char that is hit (v1.0.0, char.go:11546-11573).
func hitSound(hitDef cns.Controller, guarded bool, ctx *evaluator.Context, hit evaluator.TargetRef) (evaluator.SoundEvent, bool) {
	key := "hitsound"
	if guarded {
		key = "guardsound"
	}
	raw := strings.TrimSpace(hitDef.Parameters[key])
	if raw == "" {
		return evaluator.SoundEvent{}, false
	}
	common := true
	switch raw[0] {
	case 'S', 's':
		common, raw = false, raw[1:]
	case 'F', 'f':
		raw = raw[1:]
	}
	parts := evaluator.SplitList(raw)
	groupRaw, sampleRaw := parts[0], ""
	if len(parts) > 1 {
		sampleRaw = parts[1]
	}
	group, err := evaluator.EvaluateMut(strings.TrimSpace(groupRaw), ctx)
	if err != nil || group.Int() < 0 {
		return evaluator.SoundEvent{}, false
	}
	sample := 0
	if strings.TrimSpace(sampleRaw) != "" {
		v, err := evaluator.EvaluateMut(strings.TrimSpace(sampleRaw), ctx)
		if err != nil || v.Int() < 0 {
			return evaluator.SoundEvent{}, false
		}
		sample = v.Int()
	}
	channel := ctx.Consts.Lookup("data." + key + ".channel").Int()
	if expr, written := hitDef.Parameters[key+".channel"]; written {
		v, err := evaluator.EvaluateMut(expr, ctx)
		if err == nil {
			channel = v.Int()
		}
	}
	return evaluator.SoundEvent{Group: group.Int(), Sample: sample, Common: common, Channel: channel, From: ctx.HelperSerial,
		At: hit, AtOther: true, Mix: statemachine.DefaultMix()}, true
}

// hitSpark is the spark a landed (or guarded) hit shows, Ikemen GO hitspark
// (v1.0.0, char.go:11468-11525), reported as a HitSpark event: anim is sparkno (or
// guard.sparkno) as written, else the attacker's data.sparkno (data.guard.
// sparkno). Its place is in world space (Y up): x is the edge of the target, as wide as its body is
// then, less sparkxy's x toward the target: its front when the two face each other, its back when they
// face the same way; y is the attacker's height plus sparkxy's y. The spark of a projectile
// (attacker is then the projectile's place) is sparkxy from the projectile. sparkscale is sparkscale (guard.sparkscale when guarded), 1, 1 without,
// which the consumer draws the spark at on top of the attacker's ratio.
func hitSpark(attacker, defender *evaluator.Context, params map[string]string, guarded, projectile bool) evaluator.ControllerEvent {
	anim := strings.TrimSpace(params["sparkno"])
	if anim == "" {
		anim = strconv.Itoa(attacker.Consts.Lookup("data.sparkno").Int())
	}
	if guarded {
		anim = strings.TrimSpace(params["guard.sparkno"])
		if anim == "" {
			anim = strconv.Itoa(attacker.Consts.Lookup("data.guard.sparkno").Int())
		}
	}
	offset := sparkXY(params, attacker)
	defFacing, attFacing := facingSign(defender.Facing), facingSign(attacker.Facing)
	front, back := defender.Body.Widths(defender.Consts, defender.Scl())
	edge := -back
	if attacker.Facing != defender.Facing {
		edge = front
	}
	// The spark is the attacker's: its place is worked out in the common space
	// and given in the attacker's (char.go:11343-11375).
	attScl, defScl := attacker.Scl(), defender.Scl()
	x := match.ToCommon(defender.Position.X, defScl) + match.ToCommon(edge*defFacing, defScl) - match.ToCommon(offset[0]*attFacing, attScl)
	x = match.FromCommon(x, attScl)
	if projectile {
		x = attacker.Position.X + offset[0]*attFacing
	}
	y := attacker.Position.Y - offset[1]
	scaleKey := "sparkscale"
	if guarded {
		scaleKey = "guard.sparkscale"
	}
	scale := [2]float64{1, 1}
	for i, part := range evaluator.SplitList(params[scaleKey]) {
		if i > 1 {
			break
		}
		if v, err := evaluator.EvaluateMut(part, attacker); err == nil {
			scale[i] = v.Float()
		}
	}
	return evaluator.ControllerEvent{Type: "HitSpark", Params: []evaluator.EventParam{
		{Name: "anim", Raw: anim},
		{Name: "x", Values: []float64{x}},
		{Name: "y", Values: []float64{y}},
		{Name: "sparkscale", Values: scale[:]},
	}}
}

// noteSpark keeps for MoveHitVar where the spark of ctx's hit is, from a char that stands at at and faces facing, before
// placeSpark (mhv.sparkxy, v1.0.0, char.go:11468-11510).
func noteSpark(ctx *evaluator.Context, spark evaluator.ControllerEvent, at match.Position, facing match.Facing) {
	x, y := spark.Param("x").Values[0], spark.Param("y").Values[0]
	ctx.MoveHit.Spark = [2]float64{(x - at.X) * facingSign(facing), at.Y - y}
}

// placeSpark moves a spark of the space of ratio scl from where the char it is placed on stands to where that char is
// drawn, and has it face as that char does: a spark is an explod bound to it for a tick (Explod.setPos and update,
// v1.0.0, char.go:1768-1777, 1990). The two places are apart by the drawing offset, and by the tick's movement when
// the char was pushed in the tick before. A host adds nothing to the event's place.
// shortcut: a char held inside the screen after its hit does not take the spark along.
func placeSpark(spark evaluator.ControllerEvent, on *evaluator.Context, scl float64) evaluator.ControllerEvent {
	shown := shownPlace(on)
	x, y := spark.Param("x").Values, spark.Param("y").Values
	x[0] += match.Rescale(shown.X-on.Position.X, on.Scl(), scl)
	y[0] += match.Rescale(shown.Y-on.Position.Y, on.Scl(), scl)
	spark.Params = append(spark.Params, evaluator.EventParam{Name: "facing", Values: []float64{facingSign(on.Facing)}})
	return spark
}

// sparkXY is the sparkxy of a HitDef.
func sparkXY(params map[string]string, ctx *evaluator.Context) (offset [2]float64) {
	for i, part := range evaluator.SplitList(params["sparkxy"]) {
		if i > 1 {
			break
		}
		if v, err := evaluator.EvaluateMut(part, ctx); err == nil {
			offset[i] = v.Float()
		}
	}
	return offset
}

// armed reports that the fighter has a HitDef that can hit: one with an attr, which is not a ReversalDef.
func (rt *FighterRuntime) armed() bool {
	return rt.Context.ArmedAttr() > 0 && rt.Context.ReversalAttr() <= 0
}

// armedHitDef is the HitDef that can hit as the controller the hit reads, an empty one without it.
func (rt *FighterRuntime) armedHitDef() cns.Controller {
	if !rt.armed() {
		return cns.Controller{}
	}
	return cns.Controller{Type: statemachine.ControllerTypeHitDef, Parameters: rt.Context.HitDef.Written}
}

// hitDefSide is the teamside of the fighter's HitDef, its own without one.
func (rt *FighterRuntime) hitDefSide() match.Side {
	if rt.Context.HitDef == nil {
		return rt.Context.Side
	}
	return rt.Context.HitDef.Side
}

// hitDefAffects is that the fighter's HitDef, spent or not, can hit a fighter of teamside getter: v1.0.0 tests no attr
// there (char.go:13451-13452, 13776-13777). A fighter with no HitDef hits the enemy side, that of its own.
func (rt *FighterRuntime) hitDefAffects(getter match.Side) bool {
	hitDef := rt.Context.HitDef
	if hitDef == nil {
		return affectsTeam(1, rt.Context.Side, getter)
	}
	written := cns.Controller{Parameters: hitDef.Written}
	return affectsTeam(affectTeam(written), hitDef.Side, getter)
}

// hitOnce is the hitonce of the fighter's HitDef.
func (rt *FighterRuntime) hitOnce() bool {
	return rt.Context.HitDef != nil && rt.Context.HitDef.HitOnce
}

// hitDefReady reports whether the fighter's HitDef can hit this tick: armed,
// not spent on a HitOnce hit, and the fighter attacking as the hits began (hitActive,
// char.go:12984, 11168-11171).
func hitDefReady(rt *FighterRuntime) bool {
	return rt.armed() && rt.Context.HitDefHits != allSlots && rt.hitActive
}

// attackOver100 is [Data] attack over 100, times an AttackMulSet's multiplier when it has one, in
// float32 as Ikemen GO (v1.0.0, char.go:11360).
func attackOver100(attacker *evaluator.Context, hasMul bool, mul float64) float64 {
	attack := float32(attacker.Consts.Lookup("data.attack").Number) / 100
	if hasMul {
		attack *= float32(mul)
	}
	return float64(attack)
}

// redLifeMultiplier is damageMultiplier for the red life: AttackMulSet's redlife, not its
// damage (attackMul[1], bytecode.go:11828-11831), over the defender's final defence.
func redLifeMultiplier(attacker, defender *evaluator.Context) float64 {
	attack := attackOver100(attacker, attacker.HasAttackMulRedLife, attacker.AttackMulRedLife)
	defence := defender.FinalDefence()
	if defence == 0 {
		return attack
	}
	return attack / defence
}

// damageMultiplier is the attacker's attack over the defender's final
// defence, Ikemen GO's atkmul / finalDefense (char.go:8897, 12997-13001):
// [Data] attack and defence over 100, the defence times its DefenceMulSet
// multiplier unless that waits for a hit and the defender is not in one.
func damageMultiplier(attacker, defender *evaluator.Context) float64 {
	attack := attackOver100(attacker, attacker.HasAttackMul, attacker.AttackMul)
	defence := defender.FinalDefence()
	if defence == 0 {
		return attack
	}
	return attack / defence
}

// countDownHitOverride counts each HitOverride slot down a tick when the fighter
// is outside its hit pause, before anyone acts (actionPrepare,
// char.go:12375-12381): a slot of time 1 written by a controller stays through
// that tick's hit detection and is gone when the fighter next acts (-1 is for
// ever).
func countDownHitOverride(ctx *evaluator.Context) {
	for i := range ctx.HitOverrides {
		if ctx.HitOverrides[i].Time > 0 {
			ctx.HitOverrides[i].Time--
		}
	}
}

// countDownHitBy counts each active HitBy slot down a tick, clearing it at 0
// (Ikemen GO char.go:12365-12371, before anyone acts, outside the
// hit pause).
func countDownHitBy(ctx *evaluator.Context) {
	for i := range ctx.HitBy {
		if ctx.HitBy[i].Time <= 0 {
			continue
		}
		ctx.HitBy[i].Time--
		if ctx.HitBy[i].Time == 0 {
			ctx.HitBy[i] = evaluator.HitBySlot{}
		}
	}
}
