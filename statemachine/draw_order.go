package statemachine

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// explodOrder is the number parameters of an Explod in the order Ikemen GO's compiler adds
// them, which is the order the controller evaluates them in, before and after "random",
// whose draws come between (explodSub, compiler_functions.go:862-1146).
var (
	explodBeforeRandom = []string{"remappal", "id", "facing", "vfacing", "pos"}
	explodAfterRandom  = []string{"vel", "velocity", "friction", "accel", "scale", "syncid",
		"bindid", "bindtime", "removetime", "supermove", "supermovetime", "pausemovetime",
		"sprpriority", "ontop", "under", "layerno", "shadow", "reflection", "removeongethit", "removeonchangestate",
		"hidewithbars", "alpha", "ownpal",
		"palfx.time", "palfx.color", "palfx.hue", "palfx.add", "palfx.mul", "palfx.sinadd", "palfx.sinmul", "palfx.sincolor", "palfx.sinhue", "palfx.invertall", "palfx.invertblend",
		"window", "anim", "animelem", "animelemtime", "animfreeze", "angle", "yangle", "xangle", "xshear", "focallength"}
)

// drawnInOrder is ctrl with each parameter of order that draws a Random replaced by the value
// it has when they are evaluated one after the other, the ones the engine does nothing with
// too: the match's next draws depend on them. The others are left to the controller.
func drawnInOrder(ctrl cns.Controller, ctx *evaluator.Context, order []string) (cns.Controller, error) {
	cloned := false
	for _, key := range order {
		raw, ok := ctrl.Parameters[key]
		if !ok || !drawsRandom(raw) {
			continue
		}
		prefix, rest := splitAnimPrefix(raw)
		parts := slices.Clone(evaluator.SplitList(rest)) // the list is shared by every reader of the text
		for i, part := range parts {
			if isLiteral(part) {
				continue
			}
			v, err := evalPart(ctrl, key, part, ctx)
			if err != nil {
				return ctrl, err
			}
			parts[i] = strconv.FormatFloat(v.Number, 'f', -1, 64)
		}
		if !cloned {
			ctrl.Parameters, cloned = maps.Clone(ctrl.Parameters), true
		}
		ctrl.Parameters[key] = prefix + strings.Join(parts, ",")
	}
	return ctrl, nil
}

// playSndUnread are the parameters of a PlaySnd the engine makes nothing of, in the compiler's order.
var playSndUnread = []string{"pan", "abspan", "volume", "volumescale", "freqmul", "loop", "priority", "loopstart", "loopend",
	"startposition", "loopcount", "stopongethit", "stoponchangestate"}

// splitAnimPrefix parts an animation or sound number from the letter of its file before it, as
// playSndPrefix tells it: "sIfElse(var(1), 310, 300)" is IfElse of the S file.
func splitAnimPrefix(raw string) (prefix, rest string) {
	raw = strings.TrimSpace(raw)
	_, rest = playSndPrefix(raw)
	return raw[:len(raw)-len(rest)], rest
}

// drawsRandom reports a parameter whose text names Random.
func drawsRandom(raw string) bool {
	return strings.Contains(strings.ToLower(raw), "random")
}
