package statemachine

import (
	"strings"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// shown runs the controllers on a fighter, a tick after each, and returns its texts.
func shown(t *testing.T, ctx *evaluator.Context, typ string, params map[string]string) []evaluator.Text {
	t.Helper()
	if err := applyCtrl(t, ctx, typ, params); err != nil {
		t.Fatal(err)
	}
	ctx.Texts = evaluator.StepTexts(ctx.Texts)
	return ctx.Texts
}

// text.Run (v1.0.0, bytecode.go:13622-13794), as Linn of Sega VS Capcom writes one.
func TestText_WritesItsParamsInTheCommonSpace(t *testing.T) {
	var ctx evaluator.Context
	texts := shown(t, &ctx, "Text", map[string]string{"text": "~%d of %.1f", "params": "3+4, 2.5", "pos": "640,72", "localcoord": "1280,720", "font": "F7", "scale": "2", "id": "6", "layerno": "1", "align": "-1", "color": "256,0"})
	if len(texts) != 1 {
		t.Fatalf("%d texts, want 1", len(texts))
	}
	got := texts[0]
	if got.Text != "~7 of 2.5" || got.ID != 6 || got.LayerNo != 1 || got.Align != -1 || got.Color != [4]int{256, 0, 255, 255} {
		t.Errorf("text %+v", got)
	}
	if got.Pos != [2]float64{160, 18} || got.Scale != [2]float64{640, 320} || got.ScaleOver != [2]string{"f", "f"} {
		t.Errorf("at %v, scale %v over %v, want 160 18, 640 320 over the lifebar's", got.Pos, got.Scale, got.ScaleOver)
	}
	if want := (evaluator.TextFont{Source: "f", No: 7}); got.Font != want {
		t.Errorf("font %v, want %v", got.Font, want)
	}
}

func TestText_WithoutATextPrintsItsFirstParam(t *testing.T) {
	var ctx evaluator.Context
	if texts := shown(t, &ctx, "Text", map[string]string{"params": "12, 13"}); texts[0].Text != "12" || texts[0].Font.No != -1 {
		t.Errorf("text %q of font %v, want 12 of the debug font", texts[0].Text, texts[0].Font)
	}
}

// charTextsUpdate prunes first: a removetime of 1 shows for the tick it was made in, 0 never (system.go:3139-3163).
func TestText_StaysForItsRemoveTime(t *testing.T) {
	for removeTime, want := range map[string]int{"0": 0, "1": 1, "3": 3, "-1": 10} {
		var ctx evaluator.Context
		ticks := 0
		for texts := shown(t, &ctx, "Text", map[string]string{"text": "x", "removetime": removeTime}); len(texts) > 0 && ticks < 10; texts = ctx.Texts {
			ticks++
			ctx.Texts = evaluator.StepTexts(ctx.Texts)
		}
		if ticks != want {
			t.Errorf("removetime %s: shown %d ticks, want %d", removeTime, ticks, want)
		}
	}
}

func TestText_MovesUntilItsMaxDist(t *testing.T) {
	var ctx evaluator.Context
	shown(t, &ctx, "Text", map[string]string{"text": "x", "removetime": "-1", "velocity": "4,1", "maxdist": "10", "friction": "1,.5"})
	for range 4 {
		ctx.Texts = evaluator.StepTexts(ctx.Texts)
	}
	// Down 1, .5, .25, .125, then under a tenth it stops.
	if got := ctx.Texts[0].Moved; got != [2]float64{10, 1.875} {
		t.Errorf("moved %v, want 10 1.875", got)
	}
}

func TestText_ShowsItsLettersOneByOne(t *testing.T) {
	var ctx evaluator.Context
	shown(t, &ctx, "Text", map[string]string{"text": "abc", "removetime": "-1", "textdelay": "2"})
	var got []int
	for range 6 {
		got = append(got, ctx.Texts[0].Shown())
		ctx.Texts = evaluator.StepTexts(ctx.Texts)
	}
	for i, want := range []int{1, 2, 2, 3, 3, 3} {
		if got[i] != want {
			t.Fatalf("letters %v, want 1 2 2 3 3 3", got)
		}
	}
}

func TestModifyText_ChangesTheTextsOfItsID(t *testing.T) {
	var ctx evaluator.Context
	for _, id := range []string{"1", "2", "2"} {
		shown(t, &ctx, "Text", map[string]string{"text": "%d", "params": "5", "removetime": "-1", "id": id, "friction": ".5,.5"})
	}
	before := ctx.Texts
	shown(t, &ctx, "ModifyText", map[string]string{"id": "2", "index": "1", "params": "9", "friction": "1", "scale": "3"})
	for i, want := range []string{"5", "5", "9"} {
		if ctx.Texts[i].Text != want {
			t.Errorf("text %d is %q, want %q", i, ctx.Texts[i].Text, want)
		}
	}
	if got := ctx.Texts[2]; got.Friction != [2]float64{1, 0} || got.Scale != [2]float64{3, 1} {
		t.Errorf("friction %v scale %v, want 1 0 and 3 1", got.Friction, got.Scale)
	}
	if before[2].Text != "5" {
		t.Error("the list of the tick before changed")
	}
}

func TestModifyText_WithoutATextOfItWarns(t *testing.T) {
	var ctx evaluator.Context
	shown(t, &ctx, "ModifyText", map[string]string{"id": "2", "params": "9"})
	if len(ctx.Warnings) != 1 {
		t.Errorf("warnings %q, want one", ctx.Warnings)
	}
}

func TestRemoveText_TakesAwayThoseOfItsID(t *testing.T) {
	for _, c := range []struct {
		params map[string]string
		left   int
	}{{map[string]string{"id": "2"}, 1}, {map[string]string{"id": "2", "index": "0"}, 2}, {map[string]string{}, 0}, {map[string]string{"id": "7"}, 3}} {
		var ctx evaluator.Context
		for _, id := range []string{"1", "2", "2"} {
			shown(t, &ctx, "Text", map[string]string{"text": "x", "removetime": "-1", "id": id})
		}
		if got := len(shown(t, &ctx, "RemoveText", c.params)); got != c.left {
			t.Errorf("RemoveText %v leaves %d texts, want %d", c.params, got, c.left)
		}
	}
}

// scaleRatio stays the Text's for the scales given after it (bytecode.go:14006-14016).
func TestModifyText_KeepsTheLocalcoordOfTheTextForItsScale(t *testing.T) {
	var ctx evaluator.Context
	before := shown(t, &ctx, "Text", map[string]string{"text": "x", "removetime": "-1", "font": "F1", "localcoord": "1280,720", "scale": "1,3"})[0]
	if got := shown(t, &ctx, "ModifyText", map[string]string{"scale": "1"})[0]; got.Scale != before.Scale || got.ScaleOver != before.ScaleOver {
		t.Errorf("scale %v over %v, want %v over %v", got.Scale, got.ScaleOver, before.Scale, before.ScaleOver)
	}
}

// A font given later changes the next scale, not the one there is (bytecode.go:13865-13892).
func TestModifyText_WithAFontKeepsTheScale(t *testing.T) {
	var ctx evaluator.Context
	shown(t, &ctx, "Text", map[string]string{"text": "x", "removetime": "-1", "scale": "2"})
	got := shown(t, &ctx, "ModifyText", map[string]string{"font": "F1"})[0]
	if got.Scale != [2]float64{2, 1} || got.ScaleOver != [2]string{} {
		t.Errorf("scale %v over %v, want 2 1 over nothing", got.Scale, got.ScaleOver)
	}
	got = shown(t, &ctx, "ModifyText", map[string]string{"scale": "2"})[0]
	if got.Scale != [2]float64{640, 1} || got.ScaleOver != [2]string{"f", ""} {
		t.Errorf("scale %v over %v, want 640 1 over the lifebar's across", got.Scale, got.ScaleOver)
	}
}

// The letters are counted once the tabs are spaces (TextSprite.draw, font.go:1393-1409).
func TestText_CountsTheSpacesOfATab(t *testing.T) {
	var ctx evaluator.Context
	shown(t, &ctx, "Text", map[string]string{"text": `a\tb\\nc`, "removetime": "-1", "textdelay": "1"})
	for range 20 {
		ctx.Texts = evaluator.StepTexts(ctx.Texts)
	}
	if got := ctx.Texts[0]; got.Text != "a    b\nc" || got.Shown() != len(got.Text) {
		t.Errorf("%d letters of %q, want all of a, four spaces, b, a line break and c", got.Shown(), got.Text)
	}
}

// Only the time is written: the sines go on (palFX.runSub).
func TestModifyText_RenewsAPalFXWhereItIs(t *testing.T) {
	var ctx evaluator.Context
	shown(t, &ctx, "Text", map[string]string{"text": "x", "removetime": "-1", "palfx.time": "5", "palfx.sinadd": "9,9,9,20"})
	for range 3 {
		ctx.Texts = evaluator.StepTexts(ctx.Texts)
	}
	age := ctx.Texts[0].PalFX.Age
	got := shown(t, &ctx, "ModifyText", map[string]string{"palfx.time": "5"})[0].PalFX
	if got.Age != age+1 || got.Time-got.Age != 5 {
		t.Errorf("age %d of %d, want %d with 5 left", got.Age, got.Time, age+1)
	}
}

func TestText_ReadsTheTextOfAFile(t *testing.T) {
	states, err := cns.Parse(strings.NewReader("[Statedef 5]\n[State 5]\ntype = Text\ntrigger1 = 1\ntext = \"READY FOR %d ?\"\nparams = 3\n"))
	if err != nil {
		t.Fatal(err)
	}
	var ctx evaluator.Context
	if err := applyText(states[0].Controllers[0], &ctx, &ctx); err != nil {
		t.Fatal(err)
	}
	if got := ctx.Texts[0].Text; got != "READY FOR 3 ?" {
		t.Errorf("text %q, want READY FOR 3 ?", got)
	}
}
