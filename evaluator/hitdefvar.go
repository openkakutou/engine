package evaluator

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/openkakutou/engine/v2/combat"
)

// hitDefRead is what a variable of HitDefVar is read from: the parameters of the fighter's HitDef and what the engine
// makes of them.
type hitDefRead struct {
	ctx     *Context
	params  combat.HitDefParams
	written map[string]string
}

// compileHitDefVar is HitDefVar(name): a setting of the last HitDef or ReversalDef the fighter ran, that of an empty one
// since it entered a state without hitdefpersist (v1.0.0, bytecode.go:4249-4359, char.go:685-1016). The flags of
// guardflag and hitflag are its second argument: the parser makes them of "= MA".
// shortcut: the height and the depth of guard.dist are those the HitDef writes, else the constants: neither an AttackDist
// nor an earlier HitDef of the same state is looked at, where v1.0.0 keeps theirs (char.go:760-762).
func compileHitDefVar(n callNode) code {
	if len(n.args) == 0 {
		return failing(fmt.Errorf("evaluator: HitDefVar() expects a variable name"))
	}
	name, ok := n.args[0].(identifierNode)
	if !ok {
		return failing(fmt.Errorf("evaluator: HitDefVar() expects a variable name"))
	}
	read := hitDefVariable(name.name, n)
	if read == nil {
		return failing(fmt.Errorf("evaluator: HitDefVar: unknown variable %q", name.name))
	}
	return reading(func(ctx *Context) Value {
		params := combat.ParseHitDefAt(ctx.HitDefWritten, ctx.OriginScl())
		params.Attr, _ = ParseAttr(ctx.HitDefWritten["attr"], true)
		params.IkemenStates = ctx.HitDefIkemen
		return read(&hitDefRead{ctx: ctx, params: params, written: ctx.HitDefWritten})
	})
}

// OriginScl is the ratio the defaults of a HitDef's lengths are divided by: the fighter's localscl, or 1 for a character
// that asks for MUGEN's default.legacyfallyvelyaccel (v1.0.0, char.go:687).
func (c *Context) OriginScl() float64 {
	if c.Consts.Lookup("default.legacyfallyvelyaccel").Float() == 1 {
		return 1
	}
	return c.Scl()
}

func hitDefVariable(name string, n callNode) func(h *hitDefRead) Value {
	if name == "guardflag" || name == "hitflag" {
		mask, ok := n.args[1].(numberNode)
		if !ok {
			return nil
		}
		return func(h *hitDefRead) Value {
			flags := h.params.HitFlag
			if name == "guardflag" {
				flags = h.params.GuardFlag
			}
			return boolValue(flags&int32(mask.value) != 0)
		}
	}
	if number := hitDefNumber(name); number != nil {
		return func(h *hitDefRead) Value { return intValue(float64(number(h))) }
	}
	length := hitDefLength(name)
	if length == nil {
		length = hitDefVelocity(name)
	}
	if length == nil {
		length = hitDefCornerPush(name)
	}
	if length == nil {
		return nil
	}
	return func(h *hitDefRead) Value {
		if h.written == nil && velocitiesOfAHit[name] {
			return undefined
		}
		return floatValue(h.ctx.toReader(length(h)))
	}
}

// guardPause is one of the two times of guard.pausetime, the mark of a number never written in an empty HitDef (IErr,
// v1.0.0, char.go:731).
func (h *hitDefRead) guardPause(i int) int {
	if h.written == nil {
		return math.MinInt32
	}
	return h.params.GuardPauseTime[i]
}

// hitDefNumber reads the variables that are whole numbers, nil for another.
func hitDefNumber(name string) func(h *hitDefRead) int {
	switch name {
	case "guard.pausetime":
		return func(h *hitDefRead) int { return h.guardPause(0) }
	case "guard.shaketime":
		return func(h *hitDefRead) int { return h.guardPause(1) }
	case "guard.sparkno":
		return func(h *hitDefRead) int { return h.sparkNo("guard.sparkno", "data.guard.sparkno") }
	case "guarddamage":
		return func(h *hitDefRead) int { return h.number("damage", 1, 0) }
	case "guardsound.group":
		return func(h *hitDefRead) int { return h.number("guardsound", 0, -1) }
	case "guardsound.number":
		return func(h *hitDefRead) int { return h.number("guardsound", 1, 0) }
	case "hitdamage":
		return func(h *hitDefRead) int { return h.number("damage", 0, 0) }
	case "hitsound.group":
		return func(h *hitDefRead) int { return h.number("hitsound", 0, -1) }
	case "hitsound.number":
		return func(h *hitDefRead) int { return h.number("hitsound", 1, 0) }
	case "id":
		return func(h *hitDefRead) int { return h.params.HitID }
	case "p1stateno":
		return func(h *hitDefRead) int { return h.params.P1StateNo }
	case "p2stateno":
		return func(h *hitDefRead) int { return h.params.P2StateNo }
	case "pausetime":
		return func(h *hitDefRead) int { return h.params.PauseTime[0] }
	case "priority":
		return func(h *hitDefRead) int { return h.number("priority", 0, 4) }
	case "shaketime":
		return func(h *hitDefRead) int { return h.params.PauseTime[1] }
	case "sparkno":
		return func(h *hitDefRead) int { return h.sparkNo("sparkno", "data.sparkno") }
	}
	return nil
}

// hitDefLength reads the variables that are lengths or speeds, nil for another.
func hitDefLength(name string) func(h *hitDefRead) float64 {
	switch name {
	case "guard.dist.width.front":
		return func(h *hitDefRead) float64 { return h.ctx.HitDefGuardDist[0] }
	case "guard.dist.width.back":
		return func(h *hitDefRead) float64 { return h.ctx.HitDefGuardDist[1] }
	case "guard.dist.height.top":
		return func(h *hitDefRead) float64 { return h.reach("height", 0, "top") }
	case "guard.dist.height.bottom":
		return func(h *hitDefRead) float64 { return h.reach("height", 1, "bottom") }
	case "guard.dist.depth.top":
		return func(h *hitDefRead) float64 { return h.reach("depth", 0, "top") }
	case "guard.dist.depth.bottom":
		return func(h *hitDefRead) float64 { return h.reach("depth", 1, "bottom") }
	case "sparkx":
		return func(h *hitDefRead) float64 { return h.length("sparkxy", 0, 0) }
	case "sparky":
		return func(h *hitDefRead) float64 { return h.length("sparkxy", 1, 0) }
	case "xaccel", "zaccel", "fall.zvelocity":
		return func(h *hitDefRead) float64 { return h.length(name, 0, 0) }
	case "yaccel":
		return func(h *hitDefRead) float64 { return h.params.YAccel }
	case "fall.xvelocity":
		return func(h *hitDefRead) float64 {
			if !h.params.HasFallXVelocity {
				return math.NaN()
			}
			return h.params.FallXVelocity
		}
	case "fall.yvelocity":
		return func(h *hitDefRead) float64 { return h.params.FallYVelocity }
	}
	return nil
}

// velocitiesOfAHit are those an empty HitDef has none of, which a HitDef that runs fills (v1.0.0, char.go:739-741).
var velocitiesOfAHit = map[string]bool{
	"down.velocity.x": true, "down.velocity.y": true, "down.velocity.z": true, "guard.velocity.x": true, "guard.velocity.z": true,
	"airguard.velocity.x": true, "airguard.velocity.y": true, "airguard.velocity.z": true,
}

// hitDefVelocity reads the x, y and z of the velocities a hit gives, nil for another variable.
func hitDefVelocity(name string) func(h *hitDefRead) float64 {
	switch name {
	case "ground.velocity.x":
		return func(h *hitDefRead) float64 { return h.params.GroundVelocityX }
	case "ground.velocity.y":
		return func(h *hitDefRead) float64 { return h.params.GroundVelocityY }
	case "ground.velocity.z":
		return func(h *hitDefRead) float64 { return h.length("ground.velocity", 2, 0) }
	case "air.velocity.x":
		return func(h *hitDefRead) float64 { return h.params.AirVelocityX }
	case "air.velocity.y":
		return func(h *hitDefRead) float64 { return h.params.AirVelocityY }
	case "air.velocity.z":
		return func(h *hitDefRead) float64 { return h.length("air.velocity", 2, 0) }
	case "down.velocity.x":
		return func(h *hitDefRead) float64 { return h.params.DownVelocityX }
	case "down.velocity.y":
		return func(h *hitDefRead) float64 { return h.params.DownVelocityY }
	case "down.velocity.z":
		return func(h *hitDefRead) float64 { return h.length("down.velocity", 2, h.length("air.velocity", 2, 0)) }
	case "guard.velocity.x":
		return func(h *hitDefRead) float64 { return h.params.GuardVelocityX }
	case "guard.velocity.y":
		return func(h *hitDefRead) float64 { return h.length("guard.velocity", 1, 0) }
	case "guard.velocity.z":
		return func(h *hitDefRead) float64 {
			return h.length("guard.velocity", 2, h.length("ground.velocity", 2, 0))
		}
	case "airguard.velocity.x":
		return func(h *hitDefRead) float64 { return h.params.AirGuardVelocityX }
	case "airguard.velocity.y":
		return func(h *hitDefRead) float64 { return h.params.AirGuardVelocityY }
	case "airguard.velocity.z":
		return func(h *hitDefRead) float64 {
			return h.length("airguard.velocity", 2, h.length("air.velocity", 2, 0)*1.5)
		}
	}
	return nil
}

// hitDefCornerPush reads the .cornerpush.veloff of the five groups, nil for another variable.
func hitDefCornerPush(name string) func(h *hitDefRead) float64 {
	groups := []string{"ground", "air", "down", "guard", "airguard"}
	for i, group := range groups {
		if name != group+".cornerpush.veloff" {
			continue
		}
		return func(h *hitDefRead) float64 {
			if len(h.written) == 0 {
				return math.NaN() // no HitDef has given its defaults
			}
			off, _ := h.params.CornerPush(IsAirAttack(h.params.Attr))
			return off[i]
		}
	}
	return nil
}

// part is the value i of a parameter that lists several, without the prefix of a sound; written is false for one left out.
func (h *hitDefRead) part(key string, i int) (v float64, written bool) {
	parts := SplitList(h.written[key])
	if i >= len(parts) {
		return 0, false
	}
	raw := strings.TrimLeft(strings.TrimSpace(parts[i]), "SsFf")
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	return v, err == nil
}

func (h *hitDefRead) number(key string, i, def int) int {
	v, written := h.part(key, i)
	if !written {
		return def
	}
	return int(v)
}

func (h *hitDefRead) length(key string, i int, def float64) float64 {
	v, written := h.part(key, i)
	if !written {
		return def
	}
	return v
}

func (h *hitDefRead) sparkNo(key, constant string) int {
	return h.number(key, 0, h.ctx.Consts.Lookup(constant).Int())
}

// reach is a guard.dist.height or .depth, a negative one being that of the constants; of the two only the first may be
// written, the second being then 0 (v1.0.0, bytecode.go:7781-7804).
func (h *hitDefRead) reach(axis string, i int, side string) float64 {
	key := "guard.dist." + axis
	def := h.ctx.Consts.Lookup("size.attack.dist." + axis + "." + side).Number
	if h.written[key] == "" {
		return def
	}
	v := h.length(key, i, 0)
	if v < 0 {
		return def
	}
	return v
}
