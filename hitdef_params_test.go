package engine

import (
	"strconv"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
)

// filledParams is the HitDef that written gives, of the attr attr, with the power, red life and points it leaves out
// filled in by the constants of owner, as they are when a hit lands.
func filledParams(written map[string]string, attr string, owner *evaluator.Context) combat.HitDefParams {
	params := combat.ParseHitDef(written)
	params.Attr, _ = evaluator.ParseAttr(attr, true)
	fillShares(&params, owner, written["damage"])
	return params
}

func TestResolveHitDef_EvaluatesNumbersAndKeepsWords(t *testing.T) {
	ctx := &evaluator.Context{}
	ctx.Vars[1] = 4
	ctx.FVars[0] = 0.5
	hd := cns.Controller{Type: "HitDef", Parameters: map[string]string{
		"damage": "floor(90*fvar(0)), var(1)", "attr": "S, NA", "pausetime": "12, 12",
		"ground.velocity": "-var(1)", "priority": "4, Hit", "sparkno": "S8210",
	}}
	got := resolveHitDef(hd, ctx).Parameters
	want := map[string]string{"damage": "45,4", "attr": "S, NA", "pausetime": "12, 12", "ground.velocity": "-4", "priority": "4, Hit", "sparkno": "S8210"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
	if hd.Parameters["damage"] != "floor(90*fvar(0)), var(1)" {
		t.Error("the character's own HitDef was modified")
	}
}

func TestResolveHitDef_AnUnreadableExpressionIsKeptAsWritten(t *testing.T) {
	hd := cns.Controller{Parameters: map[string]string{"damage": "nosuchtrigger, 5"}}
	if got := resolveHitDef(hd, &evaluator.Context{}).Parameters["damage"]; got != "nosuchtrigger,5" {
		t.Errorf("damage = %q, want the expression kept", got)
	}
}

func TestResolveHitDef_ALiteralHitDefAllocatesNothing(t *testing.T) {
	hd := cns.Controller{Parameters: map[string]string{"damage": "30, 5", "pausetime": "12,12", "attr": "S, NA", "ground.velocity": "-4.5"}}
	ctx := &evaluator.Context{}
	resolveHitDef(hd, ctx)
	if n := testing.AllocsPerRun(20, func() { resolveHitDef(hd, ctx) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}

// Sakura CVS: "sparkno = S8210+(random%8)" keeps its prefix, evaluated.
func TestResolveHitDef_EvaluatesAPrefixedSparkNo(t *testing.T) {
	ctx := &evaluator.Context{}
	ctx.Vars[2] = 3
	hd := cns.Controller{Parameters: map[string]string{"sparkno": "S8210+var(2)", "guard.sparkno": "F40", "attr": "S, NA"}}
	got := resolveHitDef(hd, ctx).Parameters
	if got["sparkno"] != "S8213" || got["guard.sparkno"] != "F40" {
		t.Errorf("sparkno %q guard %q, want S8213 and F40 as written", got["sparkno"], got["guard.sparkno"])
	}
	if got := resolveHitDef(cns.Controller{Parameters: map[string]string{"sparkno": "StateNo"}}, &evaluator.Context{}).Parameters["sparkno"]; got != "0" {
		t.Errorf("an unprefixed trigger sparkno = %q, want it evaluated (0)", got)
	}
}

// A HitDef evaluates its parameters in the order Ikemen GO's compiler reads them
// (hitDefSub, compiler_functions.go:1756-2330), sparkxy included: a Random in two of
// them draws in that order, whatever the order of the file or of a map. Recorded in
// Ranko (seeds 10 and 34): her HitDef 1170 writes `sparkxy = -10-random%35,
// floor(-40+...)-random%25` and the real program drew twice for it, the engine not.
func TestResolveHitDef_EvaluatesSparkNoThenSparkXYInTheCompilersOrder(t *testing.T) {
	hd := cns.Controller{Type: "HitDef", Parameters: map[string]string{
		"sparkxy": "-10-random%35, -random%25", "sparkno": "s7100+(random%8)",
	}}
	var want [3]int
	ref := &evaluator.Context{RandSeed: 4321}
	for i, expr := range []string{"random%8", "random%35", "random%25"} {
		v, err := evaluator.EvaluateMut(expr, ref)
		if err != nil {
			t.Fatal(err)
		}
		want[i] = v.Int()
	}
	for run := 0; run < 20; run++ {
		ctx := &evaluator.Context{RandSeed: 4321}
		got := resolveHitDef(hd, ctx).Parameters
		wantXY := strconv.Itoa(-10-want[1]) + "," + strconv.Itoa(-want[2])
		if got["sparkno"] != "s"+strconv.Itoa(7100+want[0]) || got["sparkxy"] != wantXY {
			t.Fatalf("run %d: sparkno %q sparkxy %q, want s%d and %s (sparkno first, then x, then y)", run, got["sparkno"], got["sparkxy"], 7100+want[0], wantXY)
		}
	}
}

// The palfx.* are evaluated where the HitDef runs, after zaccel and before envshake.time
// (compiler_functions.go:2202), in the order of palFXSub (1460-1555): the lists before invertall.
func TestResolveHitDef_EvaluatesPalFXInTheCompilersOrder(t *testing.T) {
	order := []string{"zaccel", "palfx.time", "palfx.color", "palfx.hue", "palfx.add", "palfx.mul", "palfx.sinadd", "palfx.sinmul", "palfx.sincolor", "palfx.sinhue", "palfx.invertall", "palfx.invertblend", "envshake.time"}
	hd := cns.Controller{Type: "HitDef", Parameters: map[string]string{}}
	want := map[string]string{}
	ref := &evaluator.Context{RandSeed: 4321}
	for _, key := range order {
		hd.Parameters[key] = "random"
		v, err := evaluator.EvaluateMut("random", ref)
		if err != nil {
			t.Fatal(err)
		}
		want[key] = strconv.Itoa(v.Int())
	}
	got := resolveHitDef(hd, &evaluator.Context{RandSeed: 4321}).Parameters
	for _, key := range order {
		if got[key] != want[key] {
			t.Errorf("%s = %s, want %s", key, got[key], want[key])
		}
	}
}

// A HitDef's priority written as an expression is evaluated at each run, not once for the match.
func TestResolveHitDef_EvaluatesItsPriorityAtEachRun(t *testing.T) {
	hitDef := cns.Controller{Type: "HitDef", Parameters: map[string]string{"priority": "var(7), Miss"}}
	for _, value := range []int{3, 5} {
		var ctx evaluator.Context
		ctx.Vars[7] = value
		if got, kind := hitPriority(resolveHitDef(hitDef, &ctx)); got != value || kind != "miss" {
			t.Errorf("priority with var(7) = %d: %d, %s; want %d, miss", value, got, kind, value)
		}
	}
}

func modifiedFrom(t *testing.T, base, written map[string]string) (cns.Controller, *combat.HitDefParams, combat.HitDefParams, cns.Controller) {
	t.Helper()
	hitDef := cns.Controller{Type: "HitDef", Parameters: base}
	params := resolveParams(hitDef, &evaluator.Context{}, true)
	modifiedDef, modified := modifiedHitDef(hitDef, &params, written)
	return modifiedDef, modified, params, hitDef
}

// A ModifyProjectile makes a changed copy of the HitDef and leaves what the projectile (and the copies of it that are kept)
// holds as it is.
func TestModifiedHitDef_ChangesACopyAndNeverTheOriginal(t *testing.T) {
	base := map[string]string{"attr": "S, NA", "damage": "30", "ground.velocity": "-5, -3", "guard.pausetime": "4, 5"}
	modifiedDef, modified, params, hitDef := modifiedFrom(t, base, map[string]string{"damage": "90", "ground.velocity": "-9", "guard.pausetime": "1"})
	if modified == &params {
		t.Fatalf("the modified HitDef is the original, want a copy")
	}
	if params.GroundVelocityX != -5 || params.GuardPauseTime != [2]int{4, 5} || hitDef.Parameters["damage"] != "30" || base["damage"] != "30" {
		t.Errorf("the original is now %+v and %v, want ground velocity -5, guard pause time 4, 5 and damage 30", params, hitDef.Parameters)
	}
	if modified.GroundVelocityX != -9 || modified.GuardPauseTime != [2]int{1, 0} || modifiedDef.Parameters["damage"] != "90" {
		t.Errorf("the copy is %+v and %v, want the values written", modified, modifiedDef.Parameters)
	}
}

// An attr written later is the attr of the HitDef that lands (modifyProjectile.Run, v1.0.0, bytecode.go:8768-8773), and a hyper
// takes the super constants from then on only for what is filled after it: nothing is.
func TestModifiedHitDef_AnAttrWrittenLater_ReachesTheParams(t *testing.T) {
	_, modified, params, _ := modifiedFrom(t, map[string]string{"attr": "S, NA", "damage": "30"}, map[string]string{"attr": "C, HA"})
	want, _ := evaluator.ParseAttr("C, HA", true)
	if modified.Attr != want || modified.Attr == params.Attr || !evaluator.IsHyper(modified.Attr) {
		t.Errorf("attr = %d, want %d (C, HA) and not %d", modified.Attr, want, params.Attr)
	}
	if modified.GetPower != params.GetPower {
		t.Errorf("getpower = %v, want %v as thrown", modified.GetPower, params.GetPower)
	}
}

// modifyProjectile.Run has no case for these (bytecode.go:8433-9560, its default, 9516, takes only the afterimage ones): they
// stay as thrown, in the parameters and in the HitDef.
func TestModifiedHitDef_ParametersItDoesNotWrite_StayAsThrown(t *testing.T) {
	base := map[string]string{"attr": "S, NA"}
	written := map[string]string{"damage": "7"}
	keys := []string{
		"palfx.time", "palfx.mul", "palfx.color", "ground.cornerpush.veloff", "air.cornerpush.veloff", "down.cornerpush.veloff",
		"guard.cornerpush.veloff", "airguard.cornerpush.veloff", "crouch.friction", "stand.friction", "sparkscale",
		"guard.sparkscale", "ignorereversaldef", "keepstate", "missonoverride", "p1facing", "p1getp2facing", "p1sprpriority",
		"sprpriority", "unhittabletime",
	}
	for _, key := range keys {
		base[key], written[key] = "1", "2"
	}
	modifiedDef, modified, params, _ := modifiedFrom(t, base, written)
	for _, key := range keys {
		if modifiedDef.Parameters[key] != "1" {
			t.Errorf("%s = %q after the change, want 1 as thrown", key, modifiedDef.Parameters[key])
		}
	}
	if *modified != params {
		t.Errorf("params = %+v, want as thrown %+v", *modified, params)
	}
	if modifiedDef.Parameters["damage"] != "7" {
		t.Errorf("damage = %q, want the 7 written", modifiedDef.Parameters["damage"])
	}
}
