package statemachine

import (
	"os"
	"reflect"
	"testing"

	"github.com/openkakutou/character/cns"
)

func TestUnknownTriggers_UnsupportedGetHitVarVariable_IsUnknownTrigger(t *testing.T) {
	ctrl := cns.Controller{Type: "ChangeState", Triggers: []string{"GetHitVar(zvel) > 0 && GetHitVar(hittime) > 0"}}
	unknown, unparsable := UnknownTriggers(ctrl)
	if unparsable || !reflect.DeepEqual(unknown, []string{"gethitvar(zvel)"}) {
		t.Errorf("unknown = %v unparsable = %v, want [gethitvar(zvel)] false", unknown, unparsable)
	}
}

func TestUnknownTriggers_PlaySndHalves_AreInspectedSeparately(t *testing.T) {
	ctrl := cns.Controller{Type: "PlaySnd", Triggers: []string{"1"}, Parameters: map[string]string{"value": "0, NoSuchA % 3"}}
	unknown, _ := UnknownTriggers(ctrl)
	if !reflect.DeepEqual(unknown, []string{"nosucha"}) {
		t.Errorf("unknown = %v, want [nosucha]", unknown)
	}
	ctrl.Parameters["value"] = "NoSuchB, 1"
	unknown, _ = UnknownTriggers(ctrl)
	if !reflect.DeepEqual(unknown, []string{"nosuchb"}) {
		t.Errorf("unknown = %v, want [nosuchb]", unknown)
	}
}

func TestUnknownTriggers_OpponentAndContactTriggers_AreNoLongerUnknown(t *testing.T) {
	ctrl := cns.Controller{Type: "ChangeState", Triggers: []string{
		"P2BodyDist X < 40 && P2Dist Y > -5 && P2StateNo = 5000 && P2MoveType = H && P2StateType != A && P2Life > 0",
		"MoveContact && MoveHit && !MoveGuarded && !MoveReversed && HitFall && CanRecover && NumEnemy && NumTarget",
		"HitDefAttr = SCA, NA && p2,time > 1 && enemy,life && enemyNear(0),anim = 5120 && target,getHitVar(hittime)",
		"GetHitVar(yvel) != 0 || GetHitVar(fall) || GetHitVar(fall.yvel) = 0 || GetHitVar(ctrltime) || GetHitVar(yaccel)",
	}}
	unknown, unparsable := UnknownTriggers(ctrl)
	if unparsable || len(unknown) != 0 {
		t.Errorf("unknown = %v unparsable = %v, want none", unknown, unparsable)
	}
}

func TestUnknownTriggers_UnknownNameInSupportedParameter_IsReported(t *testing.T) {
	for _, key := range []string{"value", "x"} {
		ctrl := cns.Controller{Type: "HitVelSet", Triggers: []string{"1"}, Parameters: map[string]string{key: "bogusParam"}}
		unknown, unparsable := UnknownTriggers(ctrl)
		if unparsable || !reflect.DeepEqual(unknown, []string{"bogusparam"}) {
			t.Errorf("%s: unknown = %v unparsable = %v, want [bogusparam] false", key, unknown, unparsable)
		}
	}
}

func TestUnknownTriggers_LocalVariableInParameter_IsNotUnknown(t *testing.T) {
	ctrl := cns.Controller{Type: "VelSet", Triggers: []string{"1"}, Parameters: map[string]string{"x": "$x + 1"}}
	unknown, unparsable := UnknownTriggers(ctrl)
	if unparsable || len(unknown) != 0 {
		t.Errorf("unknown = %v unparsable = %v, want none", unknown, unparsable)
	}
}

func TestUnknownTriggers_UnparsableTrigger_IsReported(t *testing.T) {
	_, unparsable := UnknownTriggers(cns.Controller{Type: "VarSet", Triggers: []string{"1 +* ("}})
	if !unparsable {
		t.Error("unparsable = false, want true")
	}
}

func TestEngineHandles_ReportsSupportedTypesAndHitDefOnly(t *testing.T) {
	for typ, want := range map[string]bool{"ChangeState": true, "velset": true, "HitDef": true, "hitdef": true, "NotARealController": false} {
		if got := EngineHandles(typ); got != want {
			t.Errorf("EngineHandles(%q) = %v, want %v", typ, got, want)
		}
	}
}

func TestUnknownTriggers_UnknownNameInAnyParameter_IsReported(t *testing.T) {
	for _, c := range []struct{ typ, key string }{
		{"ChangeState", "anim"},
		{"ChangeState", "ctrl"},
		{"VarSet", "var(3)"},
		{"Pause", "movetime"},
		{"HitVelSet", "x"},
		{"HitFallSet", "yvel"},
		{"DefenceMulSet", "onhit"},
		{"Explod", "sprpriority"},
		{"HitDef", "damage"},
		{"HitDef", "ground.velocity"},
	} {
		ctrl := cns.Controller{Type: c.typ, Triggers: []string{"1"}, Parameters: map[string]string{c.key: "1 + bogusParam"}}
		unknown, unparsable := UnknownTriggers(ctrl)
		if unparsable || !reflect.DeepEqual(unknown, []string{"bogusparam"}) {
			t.Errorf("%s %s: unknown = %v unparsable = %v, want [bogusparam] false", c.typ, c.key, unknown, unparsable)
		}
	}
}

// A controller type read through the parameter table reports the expressions
// Ikemen GO compiles: "fv" is read with its "value" (varSetOlderSub), not on
// its own.
func TestUnknownTriggers_VarSetOldForm_ReadsTheIndexAndTheValue(t *testing.T) {
	for _, key := range []string{"fv", "value"} {
		params := map[string]string{"fv": "1", "value": "1"}
		params[key] = "1 + bogusParam"
		unknown, unparsable := UnknownTriggers(cns.Controller{Type: "VarSet", Triggers: []string{"1"}, Parameters: params})
		if unparsable || !reflect.DeepEqual(unknown, []string{"bogusparam"}) {
			t.Errorf("VarSet %s: unknown = %v unparsable = %v, want [bogusparam] false", key, unknown, unparsable)
		}
	}
}

func TestUnknownTriggers_UnknownNameInListPart_IsReported(t *testing.T) {
	ctrl := cns.Controller{Type: "Explod", Triggers: []string{"1"}, Parameters: map[string]string{"pos": "0, 1, bogusZ"}}
	unknown, _ := UnknownTriggers(ctrl)
	if !reflect.DeepEqual(unknown, []string{"bogusz"}) {
		t.Errorf("unknown = %v, want [bogusz]", unknown)
	}
}

func TestUnknownTriggers_KeywordParameters_AreNotReported(t *testing.T) {
	for _, c := range []struct{ typ, key, value string }{
		{"AssertSpecial", "flag", "NoWalk"},
		{"AssertSpecial", "flag2", "NoAutoTurn"},
		{"NotHitBy", "value", "SCA"},
		{"NotHitBy", "value2", ", NT,ST,HT"},
		{"HitBy", "value", "SA, NA"},
		{"StateTypeSet", "statetype", "S"},
		{"StateTypeSet", "movetype", "I"},
		{"StateTypeSet", "physics", "C"},
		{"ForceFeedback", "waveform", "sinesquare"},
		{"Explod", "postype", "none"},
		{"Explod", "anim", "F60"},
		{"Explod", "anim", "F(1+2)"},
		{"PlaySnd", "value", "F7, 0"},
		{"PlaySnd", "value", "S5, 3"},
		{"Helper", "helpertype", "normal"},
		{"Helper", "name", "\"spark\""},
		{"HitDef", "attr", "S, NA"},
		{"HitDef", "hitflag", "MAF"},
		{"HitDef", "guardflag", "MA"},
		{"HitDef", "affectteam", "E"},
		{"HitDef", "animtype", "Light"},
		{"HitDef", "ground.type", "High"},
		{"HitDef", "air.type", "Low"},
		{"HitDef", "priority", "3, Hit"},
		{"HitDef", "sparkno", "S5"},
		{"HitDef", "hitsound", "S5, 0"},
		{"HitDef", "guardsound", "F6, 0"},
		{"HitDef", "p2clsncheck", "Hurt"},
		{"BindToTarget", "pos", "10, 0, Hit"},
		{"HitDef", "ground.velocity", "n, -4"},
		{"Projectile", "afterimage.trans", "add"},
		{"MapSet", "map", "mymap"},
	} {
		ctrl := cns.Controller{Type: c.typ, Triggers: []string{"1"}, Parameters: map[string]string{c.key: c.value}}
		unknown, unparsable := UnknownTriggers(ctrl)
		if unparsable || len(unknown) != 0 {
			t.Errorf("%s %s = %q: unknown = %v unparsable = %v, want none", c.typ, c.key, c.value, unknown, unparsable)
		}
	}
}

func TestUnknownTriggers_ExpressionPartNextToKeywordPart_IsStillInspected(t *testing.T) {
	for _, c := range []struct{ typ, key, value, want string }{
		{"HitDef", "priority", "bogusPrio, Hit", "bogusprio"},
		{"BindToTarget", "pos", "bogusX, 0, Hit", "bogusx"},
		{"Explod", "anim", "Fbogus", "fbogus"},
		{"HitDef", "sparkno", "Sbogus", "sbogus"},
		{"PlaySnd", "value", "F7, bogusSample", "bogussample"},
	} {
		ctrl := cns.Controller{Type: c.typ, Triggers: []string{"1"}, Parameters: map[string]string{c.key: c.value}}
		unknown, _ := UnknownTriggers(ctrl)
		if !reflect.DeepEqual(unknown, []string{c.want}) {
			t.Errorf("%s %s = %q: unknown = %v, want [%s]", c.typ, c.key, c.value, unknown, c.want)
		}
	}
}

func TestUnknownTriggers_UnparsableParameter_IsReported(t *testing.T) {
	for _, c := range []struct{ typ, key, value string }{
		{"VelSet", "x", "1 +"},
		{"PlaySnd", "value", "0, 1 +"},
		{"Explod", "pos", "0, (1"},
		{"HitDef", "damage", "1 +"},
	} {
		ctrl := cns.Controller{Type: c.typ, Triggers: []string{"1"}, Parameters: map[string]string{c.key: c.value}}
		if _, unparsable := UnknownTriggers(ctrl); !unparsable {
			t.Errorf("%s %s = %q: unparsable = false, want true", c.typ, c.key, c.value)
		}
	}
}

func TestUnknownTriggers_ParametersOfUnhandledController_AreNotInspected(t *testing.T) {
	ctrl := cns.Controller{Type: "NotARealController", Triggers: []string{"1"}, Parameters: map[string]string{"x": "bogusParam"}}
	unknown, unparsable := UnknownTriggers(ctrl)
	if unparsable || len(unknown) != 0 {
		t.Errorf("unknown = %v unparsable = %v, want none", unknown, unparsable)
	}
}

func TestUnknownTriggers_EveryControllerOfRealFiles_HasNoUnknownTrigger(t *testing.T) {
	for _, path := range []string{"../testdata/reference/common1.cns", "../testdata/reference/chars/kfm/kfm.cns"} {
		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defs, err := cns.Parse(file)
		file.Close()
		if err != nil {
			t.Fatalf("%s: cns.Parse: %v", path, err)
		}
		for _, def := range defs {
			for _, ctrl := range def.Controllers {
				if unknown, unparsable := UnknownTriggers(ctrl); unparsable || len(unknown) != 0 {
					t.Errorf("%s state %d %s: unknown = %v unparsable = %v", path, def.Number, ctrl.Type, unknown, unparsable)
				}
			}
		}
	}
}

// Ikemen GO reads only the parameters a controller names: Null reads none
// (compiler_functions.go:7216-7218), a misspelt key is never read, persistent is read by the state machine only (as an
// Atoi integer) and ignorehitpause is an Atoi integer too (ikemenAtoi).
func TestUnknownTriggers_ParametersNoControllerReads_AreNotInspected(t *testing.T) {
	for _, c := range []struct{ typ, key, value string }{
		{"Null", "text", "Var(9) = %d, Var(10) = %d"},
		{"Null", "sysvar(1)", "ifelse(p2bodydist x>35),1,0)"},
		{"Explod", "persistent", "0]"},
		{"VelSet", "ignorehitpause", "1 ;"},
		{"Helper", "helperype", "normal"},
		{"Explod", "postyep", "p1"},
		{"HitDef", "priorit", "4, Hit"},
		{"HitDef", "groundtype", "Hard"},
		{"LifeAdd", "fvar(0)", "garbled \x95 text"},
	} {
		ctrl := cns.Controller{Type: c.typ, Triggers: []string{"1"}, Parameters: map[string]string{c.key: c.value}}
		if unknown, unparsable := UnknownTriggers(ctrl); unparsable || len(unknown) != 0 {
			t.Errorf("%s %s = %q: unknown = %v unparsable = %v, want none", c.typ, c.key, c.value, unknown, unparsable)
		}
	}
}

func TestUnknownTriggers_VarAssignmentKey_IsStillInspected(t *testing.T) {
	for _, key := range []string{"var(5)", "fvar(2)", "sysvar(1)", "sysfvar(0)"} {
		ctrl := cns.Controller{Type: "VarAdd", Triggers: []string{"1"}, Parameters: map[string]string{key: "NoSuchName"}}
		if unknown, _ := UnknownTriggers(ctrl); !reflect.DeepEqual(unknown, []string{"nosuchname"}) {
			t.Errorf("VarAdd %s = NoSuchName: unknown = %v, want [nosuchname]", key, unknown)
		}
	}
}

// Keys Ikemen GO builds at compile time are read too: a var assignment whose
// index is an expression (varSetNewerSub, compiler_functions.go:2741-2808),
// MapSet's map(name) (:4785-4806), Helper's map.<name> (:799-824), the
// shader params and textures (shaderSub, :7013-7115), and Explod's
// ignorehitpause, which explodSub also evaluates (:1078-1083).
func TestUnknownTriggers_KeysIkemenBuildsAtCompileTime_AreInspected(t *testing.T) {
	for _, c := range []struct{ typ, key, value, want string }{
		{"VarSet", "var(var(1))", "NoSuchName", "nosuchname"},
		{"VarSet", "var(NoSuchIndex)", "1", "nosuchindex"},
		{"MapSet", "map(score)", "NoSuchName", "nosuchname"},
		{"Helper", "map.power", "NoSuchName", "nosuchname"},
		{"Explod", "shader.param3", "NoSuchName", "nosuchname"},
		{"Explod", "shader.tex1.anim", "NoSuchName", "nosuchname"},
		{"Projectile", "afterimage.shader.param0", "NoSuchName", "nosuchname"},
		{"Explod", "ignorehitpause", "NoSuchName", "nosuchname"},
	} {
		ctrl := cns.Controller{Type: c.typ, Triggers: []string{"1"}, Parameters: map[string]string{c.key: c.value}}
		if unknown, _ := UnknownTriggers(ctrl); !reflect.DeepEqual(unknown, []string{c.want}) {
			t.Errorf("%s %s = %s: unknown = %v, want [%s]", c.typ, c.key, c.value, unknown, c.want)
		}
	}
}

// palFXSub reads no trans: a stray palfx.trans is ignored by Ikemen GO.
func TestUnknownTriggers_PrefixedNameNoSubParserReads_IsNotInspected(t *testing.T) {
	ctrl := cns.Controller{Type: "HitDef", Triggers: []string{"1"}, Parameters: map[string]string{"palfx.trans": "add"}}
	if unknown, unparsable := UnknownTriggers(ctrl); unparsable || len(unknown) != 0 {
		t.Errorf("unknown = %v unparsable = %v, want none", unknown, unparsable)
	}
}

// AfterImage evaluates ignorehitpause (afterImageSub, compiler_functions.go:
// 1659-1662); MapSet's index is an expression, in its map(name, index) key
// (:4808-4815) and in the "map = map(name, index) := value" form (:4827-4872).
func TestUnknownTriggers_AfterImageAndMapSetExpressions_AreInspected(t *testing.T) {
	for _, c := range []struct{ typ, key, value, want string }{
		{"AfterImage", "ignorehitpause", "NoSuchName", "nosuchname"},
		{"MapSet", "map(combo, NoSuchName)", "1", "nosuchname"},
		{"MapAdd", "map", "map(hits) := NoSuchName", "nosuchname"},
		{"MapSet", "map", "map(hits, NoSuchName) = 1", "nosuchname"},
	} {
		ctrl := cns.Controller{Type: c.typ, Triggers: []string{"1"}, Parameters: map[string]string{c.key: c.value}}
		if unknown, _ := UnknownTriggers(ctrl); !reflect.DeepEqual(unknown, []string{c.want}) {
			t.Errorf("%s %s = %s: unknown = %v, want [%s]", c.typ, c.key, c.value, unknown, c.want)
		}
	}
}

// paramTrans reads alpha only under a trans of a type it accepts
// (compiler.go:6846-6857, 6904-6917): an alpha without one is never compiled.
func TestUnknownTriggers_AlphaWithoutTrans_IsNotInspected(t *testing.T) {
	for _, params := range []map[string]string{
		{"alpha": "256*NoSuchName"},
		{"trans": "bogus", "alpha": "256*NoSuchName"},
		{"afterimage.alpha": "NoSuchName"},
	} {
		ctrl := cns.Controller{Type: "Explod", Triggers: []string{"1"}, Parameters: params}
		if unknown, _ := UnknownTriggers(ctrl); len(unknown) != 0 {
			t.Errorf("%v: unknown = %v, want none", params, unknown)
		}
	}
	ctrl := cns.Controller{Type: "Explod", Triggers: []string{"1"}, Parameters: map[string]string{"trans": "AddAlpha", "alpha": "256*NoSuchName"}}
	if unknown, _ := UnknownTriggers(ctrl); !reflect.DeepEqual(unknown, []string{"nosuchname"}) {
		t.Errorf("trans AddAlpha: unknown = %v, want [nosuchname]", unknown)
	}
}

// "map = name" repeats the key in the value: mapSetSub reads the name, not
// an expression (compiler_functions.go:4834-4835), so it is no unknown name.
func TestUnknownTriggers_MapSetNameRepeatedInMap_IsNotAnExpression(t *testing.T) {
	ctrl := cns.Controller{Type: "MapSet", Triggers: []string{"1"}, Parameters: map[string]string{"map": "map = lives", "value": "0"}}
	if unknown, unparsable := UnknownTriggers(ctrl); unparsable || len(unknown) != 0 {
		t.Errorf("unknown = %v unparsable = %v, want none", unknown, unparsable)
	}
}
