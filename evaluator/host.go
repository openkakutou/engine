package evaluator

import (
	"fmt"
	"slices"
	"strings"
)

// HostReads is what the host of the match answers for the triggers that read what it holds and the engine does not
// know: the music, the sounds, the screens around the fight.
type HostReads interface {
	// Number is the variable of a trigger, both in lower case ("bgmvar", "position"), "" for a trigger without any;
	// fighter is who is read.
	Number(trigger, variable string, fighter TargetRef) Value
	// Text is the same for a text.
	Text(trigger, variable string) string
	// Sound is a variable of the sound the fighter's player plays on that channel, the first that plays for a
	// negative one; ok is false when none does.
	Sound(fighter TargetRef, channel int, variable string) (v Value, ok bool)
}

// hostVariables are the variables of each trigger the host answers, the texts apart (v1.0.0, compiler.go:1787-1816,
// 1844-1900, 3566-3569, 4465-4491, 4502-4600, 4604-4636, 4891-4892, 4944-4978).
var hostVariables = map[string]struct{ numbers, texts []string }{
	"introstate": {numbers: []string{""}},
	"outrostate": {numbers: []string{""}},
	"ishost":     {numbers: []string{""}},
	"analog":     {numbers: []string{"leftx", "lefty", "rightx", "righty", "lefttrigger", "righttrigger"}},
	"bgmvar": {
		numbers: []string{"length", "loop", "loopcount", "loopend", "loopstart", "position", "startposition", "volume"},
		texts:   []string{"filename"},
	},
	"debugmode":        {numbers: []string{"accel", "clsndisplay", "debugdisplay", "lifebarhide", "wireframedisplay", "roundreset"}},
	"fightscreenstate": {numbers: []string{"fightdisplay", "kodisplay", "rounddisplay", "windisplay"}},
	"fightscreenvar": {
		numbers: []string{"info.localcoord.x", "info.localcoord.y", "round.ctrl.time", "round.over.hittime", "round.over.time",
			"round.over.waittime", "round.over.wintime", "round.slow.time", "round.start.waittime", "round.callfight.time",
			"time.framespercount"},
		texts: []string{"info.author", "info.name"},
	},
	"gamevar": {numbers: []string{"introtime", "outrotime", "slowtime", "persistlife", "persistmusic", "persistrounds", "hidebars"}},
	"motifstate": {numbers: []string{"challenger", "continuescreen", "continueyes", "continueno", "demo", "dialogue", "menu",
		"victoryscreen", "winscreen", "hiscore"}},
	// Any name is a variable of the motif, 0 when it has none (v1.0.0, bytecode.go:2938-2963).
	"motifvar": {},
}

func isHostTrigger(name string) bool {
	_, known := hostVariables[name]
	return known
}

// hostNumber is a variable of the host as a number, 0 without a host.
func hostNumber(trigger, variable string) readFunc {
	return func(ctx *Context) Value {
		if ctx.runner().MatchInfo.Host == nil {
			return intValue(0)
		}
		return ctx.runner().MatchInfo.Host.Number(trigger, variable, ctx.ref())
	}
}

// compileHostVariable is a trigger of the host with its variable between brackets. A text read as a number is 0, as
// StageVar's.
func compileHostVariable(n callNode) code {
	variable, err := onlyName(n)
	if err != nil {
		return failing(err)
	}
	known := hostVariables[n.name]
	if slices.Contains(known.texts, variable) {
		return constant(intValue(0))
	}
	if n.name != "motifvar" && !slices.Contains(known.numbers, variable) {
		return failing(fmt.Errorf("evaluator: %s: unknown argument %q", n.name, variable))
	}
	return reading(hostNumber(n.name, variable))
}

// compileHostText is a text of the host compared to another, or != when not: only the case of a
// file name counts (v1.0.0, bytecode.go:3602-3611, 3716-3718).
func compileHostText(call callNode, text string, not bool) code {
	variable, err := onlyName(call)
	if err != nil {
		return failing(err)
	}
	if !slices.Contains(hostVariables[call.name].texts, variable) {
		return failing(fmt.Errorf("evaluator: %s(%s) is not a text", call.name, variable))
	}
	return reading(func(ctx *Context) Value {
		value := ""
		if ctx.runner().MatchInfo.Host != nil {
			value = ctx.runner().MatchInfo.Host.Text(call.name, variable)
		}
		same := strings.EqualFold(value, text)
		if variable == "filename" {
			same = value == text
		}
		return boolValue(same != not)
	})
}

// silent are what SoundVar reads of a channel that plays nothing, and the variables it knows (soundVar, v1.0.0, char.go).
var silent = map[string]Value{
	"group": intValue(-1), "number": intValue(-1), "freqmul": floatValue(1), "isplaying": boolValue(false),
	"length": intValue(0), "loopcount": intValue(0), "loopend": intValue(0), "loopstart": intValue(0),
	"pan": floatValue(0), "position": intValue(0), "priority": intValue(0), "startposition": intValue(0),
	"volumescale": floatValue(0),
}

// compileSoundVar is SoundVar(channel, variable).
func compileSoundVar(n callNode) code {
	if len(n.args) != 2 {
		return failing(fmt.Errorf("evaluator: SoundVar() expects 2 arguments, got %d", len(n.args)))
	}
	name, ok := n.args[1].(identifierNode)
	if !ok {
		return failing(fmt.Errorf("evaluator: SoundVar() expects a variable name"))
	}
	none, known := silent[name.name]
	if !known {
		return failing(fmt.Errorf("evaluator: SoundVar: unknown variable %q", name.name))
	}
	return apply(compile(n.args[0]), func(ctx *Context, channel Value) Value {
		if channel.Kind == KindUndefined {
			return undefined
		}
		if ctx.runner().MatchInfo.Host == nil {
			return none
		}
		v, plays := ctx.runner().MatchInfo.Host.Sound(ctx.ref(), channel.Int(), name.name)
		if !plays {
			return none
		}
		return v
	})
}
