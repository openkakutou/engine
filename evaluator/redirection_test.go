package evaluator

import "testing"

// A trigger read on another fighter is the trigger read on that fighter: a Context field a trigger reads is read
// through a redirection without any other line of code (root,NumTarget, enemy,HitCount, root,SysFvar).
func TestRedirection_ReadsTheSameAsTheFighterItself(t *testing.T) {
	foe := &Context{Targets: []TargetRef{{Slot: 0}}, ComboCount: 4, HitCount: 3, GuardCount: 2, LifeMax: 900, PauseTime: 6}
	foe.SysFVars[1] = 2.5
	foe.Vars[7], foe.FVars[3], foe.GetHit.HitID = 11, 1.5, 5
	reader := &Context{P2: foe}
	for _, trigger := range []string{"NumTarget", "HitCount", "ComboCount", "GuardCount", "LifeMax", "SysFVar(1)", "Var(7)", "FVar(3)", "GetHitVar(hitid)"} {
		own, err := Evaluate(trigger, *foe)
		if err != nil {
			t.Fatal(err)
		}
		if own.Number == 0 {
			t.Fatalf("%s reads 0 on the fighter itself, the test shows nothing", trigger)
		}
		through, err := Evaluate("enemy, "+trigger, *reader)
		if err != nil {
			t.Fatal(err)
		}
		if through != own {
			t.Errorf("enemy, %s = %v, the fighter itself reads %v", trigger, through, own)
		}
	}
}

// char.go:6211-6224, read on another fighter: Dizzy's helper counts its player's targets. In a one-on-one match the
// enemy's target is the reader's own player.
func TestEvaluate_NumTargetOfAnotherFighter(t *testing.T) {
	ctx := Context{P2: &Context{Targets: []TargetRef{{Slot: 1}}}, Root: &Context{Targets: []TargetRef{{Slot: 1}}}, IsHelper: true}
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
