package statemachine

import (
	"fmt"
	"maps"
	"strconv"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// hitDefNumbers are the HitDef parameters whose values are numbers, which
// Ikemen GO evaluates as expressions when the HitDef runs (hitDef.runSub,
// bytecode.go:8631-8650). Words (attr, hitflag, animtype, priority...) and
// the prefixed sparkno and hitsound are read elsewhere.
var hitDefNumbers = map[string]bool{
	"damage": true, "pausetime": true, "guard.pausetime": true,
	"ground.velocity": true, "air.velocity": true, "guard.velocity": true, "airguard.velocity": true, "down.velocity": true,
	"ground.hittime": true, "ground.slidetime": true, "air.hittime": true, "down.hittime": true,
	"guard.hittime": true, "guard.slidetime": true, "guard.ctrltime": true, "airguard.ctrltime": true,
	"yaccel": true, "fall": true, "air.fall": true, "down.bounce": true,
	"fall.yvelocity": true, "fall.xvelocity": true, "fall.recover": true, "fall.recovertime": true,
	"fall.damage": true, "fall.kill": true, "down.recovertime": true, "down.recover": true,
	"fall.envshake.time": true, "fall.envshake.freq": true, "fall.envshake.ampl": true, "fall.envshake.phase": true,
	"envshake.time": true, "envshake.freq": true, "envshake.ampl": true, "envshake.phase": true,
	"id": true, "chainid": true, "nochainid": true, "guard.dist": true,
	"givepower": true, "getpower": true, "p1stateno": true, "p2stateno": true,
	"kill": true, "guard.kill": true, "numhits": true, "hitonce": true, "air.juggle": true,
	"p1sprpriority": true, "p2sprpriority": true, "p1facing": true, "p2facing": true,
	"p1getp2facing": true, "p2getp1facing": true, "forcestand": true, "forcenofall": true,
	"ground.cornerpush.veloff": true, "air.cornerpush.veloff": true, "down.cornerpush.veloff": true,
	"guard.cornerpush.veloff": true, "airguard.cornerpush.veloff": true,
	"mindist": true, "maxdist": true, "snap": true, "teamside": true,
	// Ikemen GO evaluates these too, and a Random in one draws (hitDefSub, compiler_functions.go:1756-2330).
	"sparkxy": true, "sparkangle": true, "guard.sparkangle": true, "sparkscale": true, "guard.sparkscale": true, "hitsound.channel": true, "guardsound.channel": true, "missonoverride": true, "p2getp1state": true, "forcecrouch": true, "fall.zvelocity": true, "air.cornerpush.velmul": true, "down.cornerpush.velmul": true, "ground.cornerpush.velmul": true, "guard.cornerpush.velmul": true, "airguard.cornerpush.velmul": true, "guard.dist.width": true, "guard.dist.height": true, "guard.dist.depth": true, "xaccel": true, "zaccel": true, "envshake.mul": true, "envshake.dir": true, "envshake.diradd": true, "envshake.decay": true, "fall.envshake.mul": true, "fall.envshake.dir": true, "dizzypoints": true, "guardpoints": true, "redlife": true, "score": true, "attack.depth": true, "unhittabletime": true, "stand.friction": true, "crouch.friction": true, "ignorereversaldef": true, "keepstate": true, "sprpriority": true,
	"palfx.time": true, "palfx.color": true, "palfx.hue": true, "palfx.add": true, "palfx.mul": true, "palfx.sinadd": true, "palfx.sinmul": true, "palfx.sincolor": true, "palfx.sinhue": true, "palfx.invertall": true, "palfx.invertblend": true,
}

// ResolveHitDef is hitDef with its number parameters evaluated in the
// fighter's context, as when it runs (item 065): each value becomes the
// literal list the combat package reads. A HitDef written in literals is
// returned as is, allocating nothing; a part that does not evaluate is kept
// as written (its default then applies).
func ResolveHitDef(hitDef cns.Controller, ctx *evaluator.Context) cns.Controller {
	resolved, _ := resolveHitDef(hitDef, ctx)
	return resolved
}

// resolveHitDef is ResolveHitDef; in a .zss a value that reads a local and does not
// evaluate is an error, naming it (a local exists only while its block runs).
func resolveHitDef(hitDef cns.Controller, ctx *evaluator.Context) (cns.Controller, error) {
	resolved := hitDef.Parameters
	cloned := false
	// In the order Ikemen GO's compiler reads them, which is the order its HitDef
	// evaluates them in: the Random they draw follows it, not the file's or a map's.
	for _, key := range hitDefEvalOrder {
		raw, ok := hitDef.Parameters[key]
		if !ok {
			continue
		}
		var value string
		switch {
		case key == "sparkno" || key == "guard.sparkno":
			var changed bool
			if value, changed = resolveSparkNo(raw, ctx); !changed {
				continue
			}
		case key == "hitsound" || key == "guardsound":
			var changed bool
			if value, changed = resolveSoundNo(raw, ctx); !changed {
				continue
			}
		case key == "priority":
			// priority = value, type: the value is an expression, the type a word.
			parts := evaluator.SplitList(raw)
			if len(parts) == 0 || isLiteral(strings.TrimSpace(parts[0])) {
				continue
			}
			v, err := evalHitDefPart(strings.TrimSpace(parts[0]), ctx)
			if err != nil {
				continue
			}
			// The list is shared by every reader of the text: it is not written to.
			value = strings.Join(append([]string{strconv.Itoa(v.Int())}, parts[1:]...), ",")
		case hitDefNumbers[key]:
			parts := evaluator.SplitList(raw)
			if allLiterals(parts) {
				continue
			}
			values := make([]string, len(parts))
			for i, part := range parts {
				values[i] = part
				if isLiteral(part) {
					continue
				}
				v, err := evalHitDefPart(part, ctx)
				if err != nil {
					if ctx.ZSS && strings.Contains(part, "$") {
						return hitDef, fmt.Errorf("parameter %q value %q: %w", key, part, err)
					}
					continue
				}
				values[i] = strconv.FormatFloat(v.Number, 'f', -1, 64)
			}
			value = strings.Join(values, ",")
		default:
			continue
		}
		if !cloned {
			resolved, cloned = maps.Clone(hitDef.Parameters), true
		}
		resolved[key] = value
	}
	hitDef.Parameters = resolved
	return hitDef, nil
}

// hitDefEvalOrder is the HitDef's parameters in the order Ikemen GO's compiler adds
// them, which is the order the HitDef evaluates them in (hitDefSub,
// compiler_functions.go:1756-2330, commit 54d4148a).
// shortcut: a palfx.sin* reads its cycle time first, and twice, in Ikemen GO
// (bytecode.go:6544-6591): a Random in the cycle time draws once here, in its place.
var hitDefEvalOrder = []string{"attr", "guardflag", "hitflag", "ground.type", "air.type", "animtype", "air.animtype", "fall.animtype", "affectteam", "teamside", "id", "chainid", "nochainid", "kill", "guard.kill", "fall.kill", "keepstate", "hitonce", "air.juggle", "getpower", "damage", "givepower", "numhits", "hitsound", "hitsound.channel", "guardsound", "guardsound.channel", "priority", "p1stateno", "p2stateno", "p2getp1state", "missonoverride", "p1sprpriority", "sprpriority", "p2sprpriority", "forcestand", "forcecrouch", "forcenofall", "fall.damage", "fall.xvelocity", "fall.yvelocity", "fall.zvelocity", "fall.recover", "fall.recovertime", "sparkno", "sparkangle", "guard.sparkno", "guard.sparkangle", "sparkxy", "down.hittime", "p1facing", "p1getp2facing", "mindist", "maxdist", "snap", "p2facing", "air.hittime", "fall", "air.fall", "air.cornerpush.velmul", "air.cornerpush.veloff", "down.bounce", "down.velocity", "down.cornerpush.velmul", "down.cornerpush.veloff", "ground.hittime", "guard.hittime", "guard.dist", "guard.dist.width", "guard.dist.height", "guard.dist.depth", "pausetime", "guard.pausetime", "air.velocity", "airguard.velocity", "ground.slidetime", "guard.slidetime", "guard.ctrltime", "airguard.ctrltime", "ground.velocity", "guard.velocity", "ground.cornerpush.velmul", "ground.cornerpush.veloff", "guard.cornerpush.velmul", "guard.cornerpush.veloff", "airguard.cornerpush.velmul", "airguard.cornerpush.veloff", "xaccel", "yaccel", "zaccel", "palfx.time", "palfx.color", "palfx.hue", "palfx.add", "palfx.mul", "palfx.sinadd", "palfx.sinmul", "palfx.sincolor", "palfx.sinhue", "palfx.invertall", "palfx.invertblend", "envshake.time", "envshake.ampl", "envshake.freq", "envshake.phase", "envshake.mul", "envshake.dir", "envshake.diradd", "envshake.decay", "fall.envshake.time", "fall.envshake.ampl", "fall.envshake.freq", "fall.envshake.phase", "fall.envshake.mul", "fall.envshake.dir", "dizzypoints", "guardpoints", "redlife", "score", "p2clsncheck", "p2clsnrequire", "down.recover", "down.recovertime", "attack.depth", "sparkscale", "guard.sparkscale", "unhittabletime", "stand.friction", "crouch.friction", "ignorereversaldef", "redirectid"}

// resolveSparkNo evaluates a sparkno written as an expression after its S or
// F prefix ("S8210+(random%8)", Sakura CVS), keeping the prefix; changed is
// false for a literal or a value that does not evaluate.
func resolveSparkNo(raw string, ctx *evaluator.Context) (value string, changed bool) {
	prefix, rest := splitAnimPrefix(raw)
	if isLiteral(strings.TrimSpace(rest)) {
		return raw, false
	}
	v, err := evalHitDefPart(rest, ctx)
	if err != nil {
		return raw, false
	}
	return prefix + strconv.Itoa(v.Int()), true
}

func allLiterals(parts []string) bool {
	for _, p := range parts {
		if !isLiteral(p) {
			return false
		}
	}
	return true
}

// isLiteral reports an empty part or a plain number.
func isLiteral(part string) bool {
	if part == "" {
		return true
	}
	_, err := strconv.ParseFloat(part, 64)
	return err == nil
}

// evalHitDefPart evaluates one value of a HitDef parameter, as a .zss reads it (an
// && or || that short-circuits, a local) when the controller runs in one.
func evalHitDefPart(expr string, ctx *evaluator.Context) (evaluator.Value, error) {
	if ctx.ZSS {
		return evaluator.EvaluateMutShortCircuit(expr, ctx)
	}
	return evaluator.EvaluateMut(expr, ctx)
}

func init() {
	registerActing(ControllerTypeHitDef, applyHitDef)
}

// applyHitDef is hitDef.Run (v1.0.0, bytecode.go:7966-8000): the HitDef of the fighter on, its numbers evaluated on runner and
// written as they are, in no space but the one on has. It is the HitDef of on at once, for the controllers that run after it.
func applyHitDef(ctrl cns.Controller, runner, on *evaluator.Context) error {
	resolved, err := resolveHitDef(ctrl, runner)
	if err != nil {
		return err
	}
	on.ForgetHitDefContacts()
	// Its reach is set where it runs: an AttackDist after it in the state has the last word
	// (v1.0.0, bytecode.go:10986-10991; drill-prepared, tick 676).
	reach := GuardDist(resolved, runner, on)
	// The controllers after it read it at once: HitDefAttr (hitDef.Run writes the fighter's own HitDef, v1.0.0,
	// bytecode.go:7966-8000; homer-vs-computer-riesz, tick 710).
	on.HitDef = buildHitDef(resolved, on, 0, reach)
	return nil
}

// resolveSoundNo evaluates a hitsound or guardsound written as expressions after its
// S or F prefix ("S5, random%3"), keeping the prefix; changed is false for literals
// or a value that does not evaluate (hitDefSub reads them as prefixed values with
// two parts, compiler_functions.go:1863, 1870).
func resolveSoundNo(raw string, ctx *evaluator.Context) (value string, changed bool) {
	prefix, rest := splitAnimPrefix(raw)
	parts := evaluator.SplitList(rest)
	out := make([]string, len(parts))
	for i, part := range parts {
		part = strings.TrimSpace(part)
		out[i] = part
		if isLiteral(part) {
			continue
		}
		v, err := evalHitDefPart(part, ctx)
		if err != nil {
			return raw, false
		}
		out[i] = strconv.Itoa(v.Int())
		changed = true
	}
	if !changed {
		return raw, false
	}
	return prefix + strings.Join(out, ","), true
}

// buildHitDef is the HitDef value of the fighter on, for the controller resolved: the parameters filled as v1.0.0 does
// once, when the controller runs (finalizeParams(crun), char.go:831-1010), with the constants and settings of on. reversalAttr is
// the reversal.attr of a ReversalDef, 0 for a HitDef, and reach its guard distance.
func buildHitDef(resolved cns.Controller, on *evaluator.Context, reversalAttr int32, reach [2]float64) *evaluator.HitDef {
	attr, err := evaluator.ParseAttr(resolved.Parameters["attr"], true)
	if err != nil || !evaluator.HasAttackClass(attr) {
		attr = 0
	}
	input := on.FillInput(attr, reversalAttr != 0, on.RunsIkemenStates())
	return &evaluator.HitDef{
		Written:      resolved.Parameters,
		Params:       combat.ResolveHitDef(resolved.Parameters, resolved.Parameters["damage"], input),
		Attr:         attr,
		ReversalAttr: reversalAttr,
		HitOnce:      evaluator.HitOnceOf(resolved.Parameters, input.Throw),
		Side:         hitDefSideOf(resolved, on),
		GuardDist:    reach,
		Owner:        on.StatesSlot(),
	}
}

// hitDefSideOf is the teamside a HitDef of the fighter on hits for: its own unless the HitDef gives one
// (char.go:751-752, bytecode.go:8262-8270).
func hitDefSideOf(hitDef cns.Controller, on *evaluator.Context) match.Side {
	raw, ok := hitDef.Parameters["teamside"]
	if !ok {
		return on.Side
	}
	side, valid, err := TeamSideParam(raw, on)
	if err != nil || !valid {
		return on.Side
	}
	return side
}
