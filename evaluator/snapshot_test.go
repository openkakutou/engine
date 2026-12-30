package evaluator

import (
	"reflect"
	"slices"
	"testing"
)

// notCarried are the Context fields a snapshot leaves out: what the redirection sets from the
// reader or the match, what only the fighter's own turn uses, and what no trigger reads.
var notCarried = []string{"SoundCuts",
	"FighterState", // compared field by field below
	"P2", "P2Slot", "P2Last", "PlayerType", "Parent", "Root", "Players", "ReaderScl", "ReaderHitID", "ReaderIsIkemen",
	"Round", "RoundStart", "InputWait", "RoundState", "RoundTimer", "RoundTimerMax", "GameTime", "RandSeed", "Zoom", "ZSS", "Locals",
	// Only the engine and the fighter's own controllers read these.
	"YAccel", "HitBy", "PosFreeze", "RoundNoDamage", "OverKO", "ReversedSlots", "Pause", "SuperPause", "HitOverrides", "AssertOps", "TagOps", "RedirectedOps", "AddedTargets", "SpriteRemaps",
	"CommonAnims", "GoFxAnims", "KeyCtrl", "NewHelpers", "RanHitDefs", "Dialogue", "DialogueForce", "DialogueHideBars", "NewProjectiles", "ProjectileChanges",
	"ProjectilesSkipped", "Events", "SprPriority", "LayerNo", "PalFX", "SharesPalFX", "PalRemaps",
	"Guarding", "PrevNoStandGuard", "AirJumpCount", "CheatCommand", "TurnSounds", "Sounds",
	"Unsupported", "Warnings", "Physics", "PlayerPush", "ScreenBound", "StageBound", "CornerVelOff", "CornerVelMul", "CornerDist",
	"CornerMul", "MoveCamera", "InterPos", "HeldPos", "PosMoved", "Pushed", "Shadow", "Reflection", "Bind", "Angle",
	"AngleDraw", "AngleDrawScale", "DrawOffset", "ParentVarOps", "RootVarOps", "AttackMuls",
	"PushPriority", "PushAffectTeam", "PendingFacing", "HoverSlot", "HitDefGuardDist",
	// enterRedirect gives them: they are the match's.
	"Score", "ScoreBefore",
	// The game alone draws them.
	"Texts",
	"PendingHitDamage", "PendingRedLife", "PendingHitPower", "StateChanged", "StateEntryPending", "Persistent", "PersistentPlaces", "Juggle", "UnhittableTime", "UndarkenedTime", "DustSpacing", "DustX", "BeforeHits", "HitStateChange", "Spent", "CountersCarried", "Drawn", "ReversedHelpers", "ReversalOwner", "ReversalSpent", "RoundEnded", "NoKO", "MaxPowerMode",
}

// setNonZero makes v something else than its zero value; false for a kind it does not know.
func setNonZero(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int32, reflect.Int64:
		v.SetInt(3)
	case reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v.SetUint(3)
	case reflect.Float32, reflect.Float64:
		v.SetFloat(1.5)
	case reflect.String:
		v.SetString("x")
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
	case reflect.Map:
		v.Set(reflect.MakeMap(v.Type()))
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
	case reflect.Array:
		return setNonZero(v.Index(0))
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Field(i).CanSet() && setNonZero(v.Field(i)) {
				return true
			}
		}
		return false
	default:
		return false
	}
	return true
}

// Every Context field a trigger of another fighter could read is carried by its snapshot: one left out read 0 in
// a redirection (root,NumTarget, enemy,HitCount, root,SysFvar).
func TestSnapshot_CarriesWhatTheTriggersOfAnotherFighterRead(t *testing.T) {
	typ := reflect.TypeFor[Context]()
	var lost []string
	for i := range typ.NumField() {
		f := typ.Field(i)
		if slices.Contains(notCarried, f.Name) {
			continue
		}
		var ctx Context
		field := reflect.ValueOf(&ctx).Elem().Field(i)
		if !field.CanSet() || !setNonZero(field) {
			continue
		}
		o := ctx.Snapshot()
		var back Context
		o.fillContext(&back)
		if !reflect.DeepEqual(reflect.ValueOf(&back).Elem().Field(i).Interface(), field.Interface()) {
			lost = append(lost, f.Name)
		}
	}
	if len(lost) > 0 {
		t.Errorf("a snapshot loses %v", lost)
	}
}

// char.go:6211-6224, read on another fighter: Dizzy's helper counts its player's targets. In a one-on-one match the
// enemy's target is the reader's own player.
func TestEvaluate_NumTargetOfAnotherFighter(t *testing.T) {
	ctx := Context{P2: Opponent{Valid: true, Targets: []TargetRef{{Slot: 1}}}, Root: Opponent{Valid: true, Targets: []TargetRef{{Slot: 1}}}, IsHelper: true}
	ctx.P2.GetHit.HitID, ctx.Root.GetHit.HitID = 5, 7
	for expr, want := range map[string]float64{"root,NumTarget": 1, "root,NumTarget(5)": 1, "root,NumTarget(6)": 0,
		"enemy,NumTarget": 1, "enemy,NumTarget(7)": 1, "enemy,NumTarget(5)": 0, "NumTarget": 0} {
		v, err := Evaluate(expr, ctx)
		if err != nil {
			t.Fatal(err)
		}
		if v.Number != want {
			t.Errorf("%s = %v, want %v", expr, v.Number, want)
		}
	}
}
