package evaluator

import (
	"fmt"
	"strings"
)

// StageInfo is the stage of the match as StageVar reads it. It is shared by the fighters.
type StageInfo struct {
	Name, DisplayName, Author string
	// LocalScl is the ratio of the stage's space to the common one; 0 reads as 1.
	LocalScl float64
	// Numbers are the stage's values by the name StageVar gives them ("camera.boundleft"), as the stage writes them:
	// lengths in its space, 1 or 0 for yes or no. One that is not there reads 0.
	Numbers map[string]float64
	// Constants are the numbers of its [Constants] by their lower-case name, for StageConst.
	Constants map[string]float64
}

func (s *StageInfo) scl() float32 {
	if s == nil || s.LocalScl == 0 {
		return 1
	}
	return float32(s.LocalScl)
}

// FromFighter is a length the fighter writes, in the stage's space.
func (s *StageInfo) FromFighter(v float64, ctx *Context) float64 {
	return float64(float32(v) * (float32(ctx.Scl()) / s.scl()))
}

// TurnsFighters is false for a stage of "autoturn = 0", where nobody turns to face the opponent by themselves.
func (s *StageInfo) TurnsFighters() bool {
	if s == nil {
		return true
	}
	autoturn, written := s.Numbers["stageinfo.autoturn"]
	return !written || autoturn != 0
}

// stageNumber is how StageVar gives a number.
type stageNumber struct {
	// isLength is one converted from the stage's space to the fighter's.
	isLength bool
	isFloat  bool
}

// stageNumbers are the numbers StageVar knows (v1.0.0, bytecode.go:2762-2921).
var stageNumbers = map[string]stageNumber{
	"info.ikemenversion.major":    {},
	"info.ikemenversion.minor":    {},
	"info.ikemenversion.patch":    {},
	"info.mugenversion.major":     {},
	"info.mugenversion.minor":     {},
	"camera.autocenter":           {},
	"camera.boundleft":            {isLength: true},
	"camera.boundright":           {isLength: true},
	"camera.boundhigh":            {isLength: true},
	"camera.boundlow":             {isLength: true},
	"camera.floortension":         {isLength: true},
	"camera.lowestcap":            {},
	"camera.tension":              {isLength: true},
	"camera.tensionvel":           {isFloat: true},
	"camera.cuthigh":              {},
	"camera.cutlow":               {},
	"camera.tensionhigh":          {isLength: true},
	"camera.tensionlow":           {isLength: true},
	"camera.startzoom":            {isFloat: true},
	"camera.verticalfollow":       {isFloat: true},
	"camera.zoomout":              {isFloat: true},
	"camera.zoomin":               {isFloat: true},
	"camera.zoomindelay":          {isFloat: true},
	"camera.zoominspeed":          {isFloat: true},
	"camera.zoomoutspeed":         {isFloat: true},
	"camera.yscrollspeed":         {isFloat: true},
	"camera.ytension.enable":      {},
	"playerinfo.leftbound":        {isLength: true, isFloat: true},
	"playerinfo.rightbound":       {isLength: true, isFloat: true},
	"playerinfo.topbound":         {isLength: true, isFloat: true},
	"playerinfo.botbound":         {isLength: true, isFloat: true},
	"playerinfo.p1startx":         {isLength: true},
	"playerinfo.p2startx":         {isLength: true},
	"playerinfo.p1starty":         {isLength: true},
	"playerinfo.p2starty":         {isLength: true},
	"playerinfo.p1startz":         {isLength: true},
	"playerinfo.p2startz":         {isLength: true},
	"playerinfo.p1facing":         {isLength: true}, // as v1.0.0 does (bytecode.go:2839-2842)
	"playerinfo.p2facing":         {isLength: true},
	"scaling.topz":                {isFloat: true},
	"scaling.botz":                {isFloat: true},
	"scaling.topscale":            {isFloat: true},
	"scaling.botscale":            {isFloat: true},
	"bound.screenleft":            {isLength: true},
	"bound.screenright":           {isLength: true},
	"stageinfo.autoturn":          {},
	"stageinfo.localcoord.x":      {},
	"stageinfo.localcoord.y":      {},
	"stageinfo.resetbg":           {},
	"stageinfo.xscale":            {isFloat: true},
	"stageinfo.yscale":            {isFloat: true},
	"stageinfo.zoffset":           {isLength: true},
	"stageinfo.zoffsetlink":       {},
	"shadow.intensity":            {},
	"shadow.color.r":              {},
	"shadow.color.g":              {},
	"shadow.color.b":              {},
	"shadow.yscale":               {isFloat: true},
	"shadow.ydelta":               {isFloat: true},
	"shadow.fade.range.begin":     {isLength: true},
	"shadow.fade.range.end":       {isLength: true},
	"shadow.xshear":               {isFloat: true},
	"shadow.offset.x":             {isLength: true, isFloat: true},
	"shadow.offset.y":             {isLength: true, isFloat: true},
	"reflection.intensity":        {},
	"reflection.yscale":           {isFloat: true},
	"reflection.ydelta":           {isFloat: true},
	"reflection.fade.range.begin": {isLength: true},
	"reflection.fade.range.end":   {isLength: true},
	"reflection.offset.x":         {isLength: true, isFloat: true},
	"reflection.offset.y":         {isLength: true, isFloat: true},
	"reflection.xshear":           {isFloat: true},
	"reflection.color.r":          {},
	"reflection.color.g":          {},
	"reflection.color.b":          {},
}

// stageTexts are the texts StageVar compares (v1.0.0, bytecode.go:2756-2774).
var stageTexts = map[string]func(s *StageInfo) string{
	"info.name":        func(s *StageInfo) string { return s.Name },
	"info.displayname": func(s *StageInfo) string { return s.DisplayName },
	"info.author":      func(s *StageInfo) string { return s.Author },
}

// stageVarName is the name between the brackets of StageVar, "" for anything else.
func stageVarName(n callNode) string {
	if len(n.args) != 1 {
		return ""
	}
	name, ok := n.args[0].(identifierNode)
	if !ok {
		return ""
	}
	return strings.ToLower(name.name)
}

// compileStageVar is StageVar(name) read as a number. Without a stage (Context.MatchInfo.Stage) it reads 0.
func compileStageVar(n callNode) code {
	name := stageVarName(n)
	if _, isText := stageTexts[name]; isText {
		return constant(intValue(0))
	}
	number, known := stageNumbers[name]
	if !known {
		return failing(fmt.Errorf("evaluator: StageVar: unknown argument %q", name))
	}
	source := name
	if name == "shadow.ydelta" {
		source = "shadow.yscale" // a slip of v1.0.0 (compiler.go:3890-3891)
	}
	return reading(func(ctx *Context) Value {
		stage := ctx.runner().MatchInfo.Stage
		if stage == nil {
			return intValue(0)
		}
		return number.value(stage.Numbers[source], ctx)
	})
}

// value is v, as the stage writes it, given to the fighter that reads it.
func (n stageNumber) value(v float64, ctx *Context) Value {
	given := float32(v)
	if n.isLength {
		given = given * ctx.runner().MatchInfo.Stage.scl() / float32(ctx.Scl())
	}
	if n.isFloat {
		return floatValue(float64(given))
	}
	return intValue(float64(int32(given)))
}

// compileStageText is StageVar(info.name) = "text", or != when not: the case does not count.
func compileStageText(name, text string, not bool) code {
	read, known := stageTexts[name]
	if !known {
		return failing(fmt.Errorf("evaluator: StageVar(%s) is not a text", name))
	}
	return reading(func(ctx *Context) Value {
		value := ""
		if ctx.runner().MatchInfo.Stage != nil {
			value = read(ctx.runner().MatchInfo.Stage)
		}
		return boolValue(strings.EqualFold(value, text) != not)
	})
}

// compileStageConst is StageConst(name): a number of the stage's [Constants], 0 for one it does not have (v1.0.0,
// compiler.go:5129-5140, bytecode.go:2964-2966).
func compileStageConst(n callNode) code {
	name := stageVarName(n)
	if name == "" {
		return failing(fmt.Errorf("evaluator: StageConst() expects a name"))
	}
	return reading(func(ctx *Context) Value {
		if ctx.runner().MatchInfo.Stage == nil {
			return floatValue(0)
		}
		return floatValue(float64(float32(ctx.runner().MatchInfo.Stage.Constants[name])))
	})
}
