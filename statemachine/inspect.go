package statemachine

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// keywordParams are the controller parameters whose value (or the tail of it)
// is a keyword, not an expression. UnknownTriggers inspects every other
// parameter of a controller the engine handles. A key is a lower-cased
// parameter name, or "controller:name" for a parameter that is a keyword in
// one controller only (looked up first); the value is how many leading list
// parts are expressions (0: the whole value is a keyword).
//
// Grounded in Ikemen GO's compiler (src/compiler.go, src/compiler_functions.go,
// commit 54d4148a), which reads these through stateParam with its own parser
// instead of paramValue's expression: ignorehitpause (read as an Atoi
// integer, ikemenAtoi; Explod, ModifyExplod and AfterImage
// evaluate it, :1078-1083, :1659-1662); hitBySub attr, value, value2 (:19, :75,
// :83); assertSpecial flag..flag8 (:308-347); helper helpertype (:630) and
// name (:658, string); paramPostype, paramSpace, paramProjection, paramTrans
// (compiler.go:6715-6900); hitDefSub attr, guardflag, hitflag, affectteam,
// priority (its second part: Hit, Miss, Dodge, :1877-1896), the hit and anim
// types (paramHittype, paramAnimtype) and p2clsncheck/p2clsnrequire
// (paramClsnType, :2277); reversalDef reversal.attr and guardflags (:2353-2367);
// hitOverride attr and guardflags (:3404-3438); playerPush affectteam
// (:3565); stateTypeSet statetype, value, movetype, physics (:3652-3670);
// forceFeedback waveform (:4397); bindToTarget pos (its third part H, M or F,
// :3024); mapSetSub map (:4827).
var keywordParams = map[string]int{
	"ignorehitpause": 0, "explod:ignorehitpause": 1, "modifyexplod:ignorehitpause": 1, "afterimage:ignorehitpause": 1,
	"attr": 0, "guardflag": 0, "guardflag.not": 0, "hitflag": 0, "affectteam": 0,
	"flag": 0, "flag2": 0, "flag3": 0, "flag4": 0, "flag5": 0, "flag6": 0, "flag7": 0, "flag8": 0,
	"exclude": 0, "exclude2": 0, "exclude3": 0, "exclude4": 0, "exclude5": 0, "exclude6": 0, "exclude7": 0, "exclude8": 0,
	"helpertype": 0, "name": 0, "waveform": 0,
	"statetype": 0, "movetype": 0, "physics": 0,
	"postype": 0, "space": 0, "projection": 0, "projprojection": 0, "trans": 0,
	"ground.type": 0, "air.type": 0, "afterimage.trans": 0, "animtype": 0, "air.animtype": 0, "fall.animtype": 0,
	"p2clsncheck": 0, "p2clsnrequire": 0, "clsn.group": 0,
	"reversal.attr": 0, "reversal.guardflag": 0, "reversal.guardflag.not": 0,
	"priority":           1,
	"hitby:value":        0,
	"hitby:value2":       0,
	"nothitby:value":     0,
	"nothitby:value2":    0,
	"statetypeset:value": 0,
	"mapset:map":         0,
	"mapadd:map":         0,
	"parentmapset:map":   0,
	"parentmapadd:map":   0,
	"rootmapset:map":     0,
	"rootmapadd:map":     0,
	"teammapset:map":     0,
	"teammapadd:map":     0,
	"remapsprite:preset": 0,
	"bindtotarget:pos":   2,
	// GetHitVarSet's groundtype and airtype; HitDef and Projectile do not
	// read them, and content writes them as words ("High").
	"hitdef:groundtype":     0,
	"hitdef:airtype":        0,
	"projectile:groundtype": 0,
	"projectile:airtype":    0,
}

// shaderParam matches shaderSub's numbered params ("shader.param3"), read
// for any number (compiler_functions.go:7029-7031).
var shaderParam = regexp.MustCompile(`^(afterimage\.)?shader\.param\d+$`)

// readsParameter reports whether a controller of ctrlType can read the
// lower-cased key: a name Ikemen GO's compiler reads (ikemenParameterNames)
// or a key it builds at compile time -- the var controllers' "var(index)"
// (varSetSub, compiler_functions.go:2741-2920, parseVarSetKey here), MapSet
// and MapAdd's "map(name)" (:4785-4806), Helper's "map.name" (:799-824) and
// the shader params. Ikemen GO ignores any other key, e.g. a misspelt name.
func readsParameter(ctrlType, key string) bool {
	if ikemenParameterNames[key] || shaderParam.MatchString(key) {
		return true
	}
	switch strings.ToLower(ctrlType) {
	case "varset", "varadd", "parentvarset", "parentvaradd", "rootvarset", "rootvaradd":
		_, _, ok := parseVarSetKey(key)
		return ok
	case "mapset", "mapadd", "parentmapset", "parentmapadd", "rootmapset", "rootmapadd", "teammapset", "teammapadd":
		return strings.HasPrefix(key, "map(")
	case "helper":
		return strings.HasPrefix(key, "map.")
	}
	return false
}

// prefixedParams are the parameters whose first part may start with a
// fightfx or sound-file prefix (F, S, M: "F60", "S5, 0"), Ikemen GO's
// paramPrefixValue (compiler.go:6485) read through getDataPrefix, as
// playSndPrefix does. Same keys as keywordParams.
var prefixedParams = map[string]bool{
	"anim": true, "sparkno": true, "guard.sparkno": true, "hitsound": true, "guardsound": true,
	"projanim": true, "projhitanim": true, "projremanim": true, "projcancelanim": true, "sound": true,
	"playsnd:value": true, "changeanim:value": true, "changeanim2:value": true, "gamemakeanim:value": true,
}

// readsGoFx are the controllers the engine reads the GO prefix of.
var readsGoFx = map[string]bool{"explod": true, "modifyexplod": true, "playsnd": true}

// lookupParam finds name in a table keyed as keywordParams is, the
// controller's own entry first.
func lookupParam[V any](table map[string]V, ctrlType, name string) (V, bool) {
	if v, ok := table[strings.ToLower(ctrlType)+":"+name]; ok {
		return v, true
	}
	v, ok := table[name]
	return v, ok
}

// EngineHandles reports whether the engine acts on a controller type
// (case-insensitive): the types Step and ApplyController run, plus HitDef,
// which Tick handles itself.
func EngineHandles(controllerType string) bool {
	if strings.EqualFold(controllerType, ControllerTypeHitDef) {
		return true
	}
	return IsSupportedController(controllerType)
}

// parameterExpressions returns the expressions a parameter holds, as the
// handlers read it: the list parts (evaluator.SplitList) after a fightfx or
// sound prefix for a prefixed parameter, less the keyword parts. Empty parts
// are skipped (the handlers default them).
func parameterExpressions(ctrlType, name, value string) []string {
	value = strings.TrimSpace(value)
	if _, ok := lookupParam(prefixedParams, ctrlType, name); ok {
		_, value = playSndPrefix(value)
		if hasGoFxPrefix(value) && readsGoFx[strings.ToLower(ctrlType)] {
			value = value[len("go"):]
		}
	}
	parts := evaluator.SplitList(value)
	if count, ok := lookupParam(keywordParams, ctrlType, name); ok && len(parts) > count {
		parts = parts[:count]
	}
	exprs := make([]string, 0, len(parts))
	for _, part := range parts {
		if part == "" {
			continue
		}
		if name == "ground.velocity" && strings.EqualFold(part, "n") {
			// "n" leaves that velocity component unchanged (hitDefSub,
			// compiler_functions.go:2109-2155; WinMugen updates.txt).
			continue
		}
		exprs = append(exprs, part)
	}
	return exprs
}

// keyAndValueExpressions returns the expressions a parameter holds, its key's
// included: the index of a var(index) key, and for MapSet and MapAdd the index
// of a map(name, index) key and both sides of the "map = map(name, index) :=
// value" form (mapSetSub, compiler_functions.go:4785-4872). An alpha is read
// only under a trans paramTrans accepts (compiler.go:6846-6917).
func keyAndValueExpressions(ctrl cns.Controller, name, value string) []string {
	var exprs []string
	if _, index, ok := parseVarSetKey(name); ok && index != "" {
		exprs = append(exprs, index)
	}
	switch strings.ToLower(ctrl.Type) {
	case "mapset", "mapadd", "parentmapset", "parentmapadd", "rootmapset", "rootmapadd", "teammapset", "teammapadd":
		if strings.HasPrefix(name, "map(") {
			if call, err := parseMapCall(name); err == nil && call.index != "" {
				exprs = append(exprs, call.index)
			}
		}
		if name == "map" {
			if call, ok, err := mapAssignment(value); ok && err == nil {
				if call.index != "" {
					exprs = append(exprs, call.index)
				}
				return append(exprs, call.rest)
			}
		}
	}
	if prefix, ok := strings.CutSuffix(name, "alpha"); ok && !transAccepted(ctrl.Parameters, prefix+"trans") {
		return exprs
	}
	return append(exprs, parameterExpressions(ctrl.Type, name, value)...)
}

// mapCall is "map(name[, index])" followed by rest.
type mapCall struct {
	name, index, rest string
}

// parseMapCall reads "map(name[, index])" at the start of text, as mapSetSub
// tokenizes it (compiler_functions.go:4848-4866): "map", "(", the name up to
// the first comma (names hold none), the index up to the matching ")";
// rest is what follows, trimmed.
func parseMapCall(text string) (mapCall, error) {
	text = strings.TrimSpace(text)
	if len(text) < len("map") || !strings.EqualFold(text[:len("map")], "map") {
		return mapCall{}, fmt.Errorf("%q does not start with map(", text)
	}
	inner := strings.TrimLeft(text[len("map"):], " \t")
	if !strings.HasPrefix(inner, "(") {
		return mapCall{}, fmt.Errorf("%q: expected \"(\" after map", text)
	}
	closing := matchingParen(inner)
	if closing < 0 {
		return mapCall{}, fmt.Errorf("%q: missing \")\"", text)
	}
	name, index, _ := strings.Cut(inner[1:closing], ",")
	call := mapCall{
		name:  strings.Trim(strings.TrimSpace(name), `"`),
		index: strings.TrimSpace(index),
		rest:  strings.TrimSpace(inner[closing+1:]),
	}
	return call, nil
}

// matchingParen returns the index of the ")" closing the "(" at text[0], or
// -1 when there is none.
func matchingParen(text string) int {
	depth := 0
	for i, r := range text {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// mapAssignment reads a MapSet "map" value written "map(name[, index]) :=
// value" (or "="): ok when the value starts with "map" and holds "=" past it
// and is not "map = name" (see mapNameRepeated), as mapSetSub decides
// (compiler_functions.go:4826-4838); the returned rest is the value. err
// reports a value Ikemen GO's compiler rejects (no parentheses, another
// operator).
func mapAssignment(value string) (call mapCall, ok bool, err error) {
	value = strings.TrimSpace(value)
	if strings.Index(value, "=") <= 0 || !strings.HasPrefix(strings.ToLower(value), "map") {
		return mapCall{}, false, nil
	}
	if _, repeated := mapNameRepeated(value); repeated {
		return mapCall{}, false, nil
	}
	call, err = parseMapCall(value)
	if err != nil {
		return mapCall{}, true, err
	}
	rest, found := strings.CutPrefix(call.rest, ":=")
	if !found {
		rest, found = strings.CutPrefix(call.rest, "=")
	}
	if !found {
		return mapCall{}, true, fmt.Errorf("%q: expected := or = after map(...)", value)
	}
	call.rest = strings.TrimSpace(rest)
	return call, true, nil
}

// mapNameRepeated reads a MapSet "map" value written "map = name", the key
// repeated in the value, which mapSetSub reads as the name
// (compiler_functions.go:4834-4835).
func mapNameRepeated(value string) (name string, ok bool) {
	left, right, found := strings.Cut(value, "=")
	if !found || !strings.EqualFold(strings.TrimSpace(left), "map") {
		return "", false
	}
	return strings.TrimSpace(right), true
}

// transTypes are the trans types paramTrans accepts (compiler.go:6870-6903).
var transTypes = map[string]bool{"default": true, "none": true, "add": true, "add1": true, "addalpha": true, "sub": true, "subadd": true}

// transAccepted reports whether params hold the lower-cased key with a trans
// type paramTrans accepts.
func transAccepted(params map[string]string, key string) bool {
	for k, v := range params {
		if strings.EqualFold(k, key) {
			return transTypes[strings.ToLower(strings.TrimSpace(v))]
		}
	}
	return false
}

// UnknownTriggers lists the unknown trigger names the controller's triggers
// and, for a controller the engine handles, every parameter that is an
// expression (see keywordParams, and ParameterExpressions for the controller
// types read through the table) mention, sorted, and whether a trigger or a
// parameter fails to parse. Names of a call are suffixed "()".
func UnknownTriggers(ctrl cns.Controller) (unknown []string, unparsable bool) {
	found := map[string]bool{}
	collect := func(expr string) error {
		names, err := evaluator.TriggerNames(expr)
		if err != nil {
			return err
		}
		for _, n := range names {
			if evaluator.IsKnownTrigger(n.Name, n.Call) {
				continue
			}
			if n.Call {
				found[n.Name+"()"] = true
			} else {
				found[n.Name] = true
			}
		}
		return nil
	}
	for _, trigger := range ctrl.Triggers {
		if err := collect(trigger); err != nil {
			unparsable = true
		}
	}
	if exprs, moved := ParameterExpressions(ctrl); moved {
		for _, expr := range exprs {
			if err := collect(expr); err != nil {
				unparsable = true
			}
		}
	} else if EngineHandles(ctrl.Type) && !strings.EqualFold(ctrl.Type, "Null") {
		for key, value := range ctrl.Parameters {
			name := strings.ToLower(key)
			if !readsParameter(ctrl.Type, name) {
				continue
			}
			if readsLoosely(ctrl.Type, name) && evaluator.RejectedByIkemen(value) {
				continue // Ikemen GO ignores it with a warning
			}
			for _, expr := range keyAndValueExpressions(ctrl, name, value) {
				if err := collect(expr); err != nil {
					unparsable = true
				}
			}
		}
	}
	unknown = make([]string, 0, len(found))
	for name := range found {
		unknown = append(unknown, name)
	}
	sort.Strings(unknown)
	return unknown, unparsable
}
