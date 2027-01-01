package evaluator

import "testing"

func spentCtx(t *testing.T, hitOnce bool, reversed int) Context {
	t.Helper()
	attr, err := ParseAttr("S, NA", true)
	if err != nil {
		t.Fatal(err)
	}
	rev, err := ParseAttr("SCA, NA", true)
	if err != nil {
		t.Fatal(err)
	}
	ctx := Context{StateType: 'C', MoveType: 'A', MoveReversedTime: reversed, HitDefContact: true}
	ctx.HitDef = &HitDef{Attr: attr, ReversalAttr: rev, HitOnce: hitOnce}
	return ctx
}

// A HitDef of hitonce that made contact is spent at the end of the tick: its attr and reversal.attr are negative, the attr
// with the state type of the fighter then (updateStateType, v1.0.0, char.go:1018-1022, 12537-12541).
func TestSpendHitDef_AHitOnceHitDefThatTouched_HasNegativeAttrs(t *testing.T) {
	ctx := spentCtx(t, true, 0)
	ctx.SpendHitDef()
	want, _ := ParseAttr("C, NA", true)
	if ctx.ArmedAttr() != want|-1<<31 || ctx.ReversalAttr() >= 0 || ctx.HitDefContact {
		t.Errorf("attr %#x, reversal attr %#x, contact %v; want %#x, a negative one and no contact", ctx.ArmedAttr(), ctx.ReversalAttr(), ctx.HitDefContact, want|-1<<31)
	}
}

// One that is not of hitonce is not spent by a hit, one that was reversed is.
func TestSpendHitDef_WithoutHitOnce_IsSpentOnlyWhenReversed(t *testing.T) {
	hit := spentCtx(t, false, 0)
	hit.SpendHitDef()
	if hit.ArmedAttr() < 0 {
		t.Error("a HitDef that is not of hitonce was spent by a hit")
	}
	reversed := spentCtx(t, false, 1)
	reversed.SpendHitDef()
	if reversed.ArmedAttr() >= 0 {
		t.Error("a HitDef that was reversed is not spent")
	}
}

// A contact spends a HitDef of a fighter whose move is reversed, at whatever tick of the reversal it is (moveReversed() != 0,
// v1.0.0, char.go:12538), not in the first one only.
func TestSpendHitDef_AMoveReversedSomeTicksAgo_StillSpends(t *testing.T) {
	for _, reversed := range []int{1, 2, 7} {
		ctx := spentCtx(t, false, reversed)
		ctx.SpendHitDef()
		if ctx.ArmedAttr() >= 0 {
			t.Errorf("a move reversed %d ticks ago: the HitDef is not spent", reversed)
		}
	}
}

// Nothing is spent without a contact, and a spent HitDef still matches the HitDefAttr trigger (testAttr ignores the sign).
func TestSpendHitDef_WithoutContact_SpendsNothing_AndASpentAttrStillMatches(t *testing.T) {
	ctx := spentCtx(t, true, 0)
	ctx.HitDefContact = false
	ctx.SpendHitDef()
	if ctx.ArmedAttr() < 0 {
		t.Error("spent without a contact")
	}
	ctx.HitDefContact = true
	ctx.SpendHitDef()
	if got := evalFloat(t, "HitDefAttr = SCA, NA", ctx); got != 1 {
		t.Errorf("HitDefAttr = SCA, NA is %v for a spent HitDef, want 1", got)
	}
}

// A ReversalDef that reversed one of hitonce reverses nobody more at once, before the end of the tick spends it.
func TestContext_ReversalSpent_IsAtOnceAndThenNegative(t *testing.T) {
	ctx := spentCtx(t, true, 0)
	ctx.HitDefContact = false
	if ctx.ReversalSpent() {
		t.Fatal("spent before any contact")
	}
	ctx.HitDefContact = true
	if !ctx.ReversalSpent() {
		t.Error("not spent in the tick of the contact")
	}
	ctx.SpendHitDef()
	if !ctx.ReversalSpent() {
		t.Error("not spent after the end of the tick")
	}
}

// An AttackDist of the reach the fighter has makes no new HitDef, not even for a fighter with none; one that changes it does.
func TestSetGuardDist_OfTheReachTheFighterHas_MakesNoNewHitDef(t *testing.T) {
	ctx := Context{Consts: DefaultConstantsAt(320, 240)}
	ctx.SetGuardDist(ctx.GuardDist())
	if ctx.HitDef != nil {
		t.Error("a fighter with no HitDef was given one for the reach it has")
	}
	ctx.HitDef = &HitDef{GuardDist: [2]float64{50, 20}}
	held := ctx.HitDef
	ctx.SetGuardDist([2]float64{50, 20})
	if ctx.HitDef != held {
		t.Error("the HitDef was copied for the reach it has")
	}
	ctx.SetGuardDist([2]float64{60, 20})
	if ctx.HitDef == held || ctx.HitDef.GuardDist != [2]float64{60, 20} || held.GuardDist != [2]float64{50, 20} {
		t.Errorf("reach %v in a new HitDef and %v in the old one, want [60 20] and [50 20]", ctx.HitDef.GuardDist, held.GuardDist)
	}
	ctx.HitDef = nil
	ctx.SetGuardDist([2]float64{5, 6})
	if ctx.HitDef == nil || ctx.HitDef.GuardDist != [2]float64{5, 6} {
		t.Errorf("HitDef %+v, want one of reach [5 6]", ctx.HitDef)
	}
}

// The mark a projectile leaves on a lying owner (LyingTouch, ltypehit, v1.0.0, char.go:10813-10817) is applied without a contact,
// and it is cleared when applied, when the HitDef is spent, when a new HitDef, ReversalDef or state change forgets the contacts, and
// kept by a contact that spends nothing (char.go:12537-12546).
func TestSpendHitDef_TheLyingMark(t *testing.T) {
	for _, tt := range []struct {
		name         string
		run          func(ctx *Context)
		wantNoState  bool
		wantMarkLeft bool
	}{
		{"applied without a contact", func(ctx *Context) { ctx.HitDefContact = false; ctx.SpendHitDef() }, true, false},
		{"kept by a contact that spends nothing", func(ctx *Context) { ctx.HitDef.HitOnce = false; ctx.SpendHitDef() }, false, true},
		{"cleared by the spending", func(ctx *Context) { ctx.HitDef.HitOnce = true; ctx.SpendHitDef() }, false, false},
		{"cleared by ForgetHitDefContacts", func(ctx *Context) { ctx.ForgetHitDefContacts(); ctx.SpendHitDef() }, false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := spentCtx(t, false, 0)
			ctx.StateType, ctx.LyingTouch = 'L', true
			before := ctx.ArmedAttr()
			tt.run(&ctx)
			if got := ctx.ArmedAttr()&attrStateTypes == 0; tt.wantNoState && !got {
				t.Errorf("attr %#x keeps a state type, want none", ctx.ArmedAttr())
			}
			if tt.wantNoState && ctx.ArmedAttr() != WithStateType(before, 'L') {
				t.Errorf("attr %#x, want %#x", ctx.ArmedAttr(), WithStateType(before, 'L'))
			}
			if ctx.LyingTouch != tt.wantMarkLeft {
				t.Errorf("LyingTouch %v, want %v", ctx.LyingTouch, tt.wantMarkLeft)
			}
			if !tt.wantNoState && tt.name != "cleared by the spending" && ctx.ArmedAttr() != before {
				t.Errorf("attr %#x, want %#x unchanged", ctx.ArmedAttr(), before)
			}
		})
	}
}

// A mark on a HitDef that already has the wanted attr changes nothing and copies nothing.
func TestSpendHitDef_TheLyingMarkOnTheWantedAttrCopiesNothing(t *testing.T) {
	ctx := spentCtx(t, false, 0)
	ctx.HitDefContact, ctx.StateType = false, 'L'
	ctx.HitDef.Attr = WithStateType(ctx.HitDef.Attr, 'L')
	hitDef := ctx.HitDef
	ctx.LyingTouch = true
	ctx.SpendHitDef()
	if ctx.HitDef != hitDef || ctx.LyingTouch {
		t.Errorf("HitDef copied %v or mark kept %v", ctx.HitDef != hitDef, ctx.LyingTouch)
	}
}
