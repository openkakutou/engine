package statemachine

import (
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

func mixOf(t *testing.T, ctx evaluator.Context, params map[string]string) evaluator.SoundMix {
	t.Helper()
	params["value"] = "1, 0"
	if err := applyCtrl(t, &ctx, "PlaySnd", params); err != nil {
		t.Fatal(err)
	}
	if len(ctx.Sounds) != 1 {
		t.Fatalf("%d sounds, want 1", len(ctx.Sounds))
	}
	return ctx.Sounds[0].Mix
}

// playSnd.Run and playSound (v1.0.0, bytecode.go:5103-5183, char.go:6459-6486).
func TestPlaySnd_HowTheSoundPlays(t *testing.T) {
	plain := evaluator.SoundMix{Volume: 256, FreqMul: 1, Plays: 1}
	with := func(change func(*evaluator.SoundMix)) evaluator.SoundMix {
		mix := plain
		change(&mix)
		return mix
	}
	for name, c := range map[string]struct {
		params map[string]string
		want   evaluator.SoundMix
	}{
		"nothing written":           {map[string]string{}, plain},
		"volumescale":               {map[string]string{"volumescale": "50"}, with(func(m *evaluator.SoundMix) { m.Volume = 128 })},
		"volume adds 25/128 of it":  {map[string]string{"volume": "-128"}, with(func(m *evaluator.SoundMix) { m.Volume = 192 })},
		"volume held to twice":      {map[string]string{"volumescale": "999"}, with(func(m *evaluator.SoundMix) { m.Volume = 512 })},
		"volume held to silence":    {map[string]string{"volumescale": "-10"}, with(func(m *evaluator.SoundMix) { m.Volume = 0 })},
		"freqmul held to 5":         {map[string]string{"freqmul": "9"}, with(func(m *evaluator.SoundMix) { m.FreqMul = 5 })},
		"freqmul held to 0.01":      {map[string]string{"freqmul": "0"}, with(func(m *evaluator.SoundMix) { m.FreqMul = 0.01 })},
		"loop drops volume":         {map[string]string{"loop": "1", "volume": "-128"}, with(func(m *evaluator.SoundMix) { m.Plays = -1 })},
		"loop keeps volumescale":    {map[string]string{"loop": "1", "volumescale": "50"}, with(func(m *evaluator.SoundMix) { m.Plays, m.Volume = -1, 128 })},
		"loopcount wins over loop":  {map[string]string{"loop": "1", "loopcount": "3"}, with(func(m *evaluator.SoundMix) { m.Plays = 3 })},
		"loopcount below 0":         {map[string]string{"loopcount": "-2"}, with(func(m *evaluator.SoundMix) { m.Plays = -1 })},
		"places in the sound":       {map[string]string{"loopstart": "10", "loopend": "20", "startposition": "5"}, with(func(m *evaluator.SoundMix) { m.LoopStart, m.LoopEnd, m.StartPosition = 10, 20, 5 })},
		"channel 0 stops when hit":  {map[string]string{"channel": "0"}, with(func(m *evaluator.SoundMix) { m.StopOnGetHit = true })},
		"unless told not to":        {map[string]string{"channel": "0", "stopongethit": "0"}, plain},
		"stops with its state":      {map[string]string{"stoponchangestate": "1", "priority": "4"}, with(func(m *evaluator.SoundMix) { m.StopOnChangeState, m.Priority = true, 4 })},
		"one left blank":            {map[string]string{"volume": " "}, plain},
		"an expression is computed": {map[string]string{"volumescale": "20 + 30"}, with(func(m *evaluator.SoundMix) { m.Volume = 128 })},
	} {
		if got := mixOf(t, evaluator.Context{}, c.params); got != c.want {
			t.Errorf("%s: %+v, want %+v", name, got, c.want)
		}
	}
}

func TestPlaySnd_AnIkemenCharacterKeepsTheVolumeOfALoop(t *testing.T) {
	if got := mixOf(t, evaluator.Context{IkemenChar: true}, map[string]string{"loop": "1", "volume": "-128"}).Volume; got != 192 {
		t.Errorf("volume %d, want 192", got)
	}
}

// The character's own sounds play at its data.volume, the common ones do not (char.go:6464-6468).
func TestPlaySnd_TheVolumeOfTheCharacter(t *testing.T) {
	consts, err := evaluator.ParseConstants(strings.NewReader("[Data]\nvolumescale = 50\n"))
	if err != nil {
		t.Fatal(err)
	}
	for value, want := range map[string]int{"1, 0": 128, "S1, 0": 256, "F1, 0": 256} {
		ctx := evaluator.Context{Consts: consts}
		if err := applyCtrl(t, &ctx, "PlaySnd", map[string]string{"value": value}); err != nil {
			t.Fatal(err)
		}
		if got := ctx.Sounds[0].Mix.Volume; got != want {
			t.Errorf("%s: volume %d, want %d", value, got, want)
		}
	}
}

// SetPan(pan*facing, localscl, x) and an abspan, whose localScale is 1 (char.go:6486, bytecode.go:5135-5138).
func TestPlaySnd_ThePanFollowsTheFacingAndTheSpaceOfTheCharacter(t *testing.T) {
	ctx := evaluator.Context{FighterState: match.FighterState{Facing: match.FacingLeft}, LocalScl: 0.5}
	if got := mixOf(t, ctx, map[string]string{"pan": "40"}); got.Pan != -20 || got.AbsPan {
		t.Errorf("pan: %+v, want -20 from the fighter", got)
	}
	if got := mixOf(t, evaluator.Context{}, map[string]string{"pan": "40"}); got.Pan != 40 {
		t.Errorf("pan: %+v, want 40 to the right", got)
	}
	if got := mixOf(t, ctx, map[string]string{"abspan": "40"}); got.Pan != -40 || !got.AbsPan {
		t.Errorf("abspan: %+v, want -40 from the middle", got)
	}
}

// SetPan(pan*facing, localscl, x) for the abspan too (bytecode.go:11359).
func TestSndPan_AnAbspanIsInTheSpaceOfTheCharacter(t *testing.T) {
	ctx := evaluator.Context{LocalScl: 0.25}
	if err := applyCtrl(t, &ctx, "SndPan", map[string]string{"channel": "1", "abspan": "400"}); err != nil {
		t.Fatal(err)
	}
	if got := ctx.Events[0].Param("abspan").Values; !sameValues(got, []float64{100}) {
		t.Errorf("abspan %v, want 100", got)
	}
}

func TestSndPan_MovesTheSoundsOfItsChannel(t *testing.T) {
	ctx := evaluator.Context{HelperSerial: 7}
	for _, channel := range []string{"1", "2"} {
		if err := applyCtrl(t, &ctx, "PlaySnd", map[string]string{"value": "1, 0", "channel": channel}); err != nil {
			t.Fatal(err)
		}
	}
	ctx.Sounds[0].AtOther = true
	if err := applyCtrl(t, &ctx, "SndPan", map[string]string{"channel": "1", "abspan": "30"}); err != nil {
		t.Fatal(err)
	}
	if ctx.Sounds[0].AtOther {
		t.Error("the sound is still heard from the one hit")
	}
	if first, second := ctx.Sounds[0].Mix, ctx.Sounds[1].Mix; first.Pan != 30 || !first.AbsPan || second.Pan != 0 {
		t.Errorf("asked for this tick: %+v and %+v, want the first alone at 30", first, second)
	}
	event := ctx.Events[len(ctx.Events)-1]
	if event.Type != "SndPan" || event.From != 7 || !sameValues(event.Param("channel").Values, []float64{1}) || !sameValues(event.Param("abspan").Values, []float64{30}) {
		t.Errorf("event %+v, want channel 1 to 30 from helper 7", event)
	}
}

// A helper that plays a sound and destroys itself in the same tick is heard from where it was (match kakou-gadgets of
// the game, tick 953: the drone that falls).
func TestApplyController_APlaySndTellsWhereItsCharStands(t *testing.T) {
	ctx := evaluator.Context{LocalScl: 0.25}
	ctx.Position.X = 400
	if _, err := ApplyController(controller("PlaySnd", "value", "20, 2"), &ctx, func(int) bool { return true }); err != nil {
		t.Fatal(err)
	}
	if len(ctx.Sounds) != 1 || ctx.Sounds[0].X != 100 {
		t.Errorf("asked for %+v, want one sound at 100", ctx.Sounds)
	}
}

// modifySnd.Run (v1.0.0, bytecode.go:13217-13350). Its volume is twice that of a PlaySnd for the same number: 0 is 512,
// -256 the 256 of a sound as it is in its file (13247, against 5140).
func TestModifySnd_ChangesOnlyWhatIsWrittenOnItsChannel(t *testing.T) {
	ctx := evaluator.Context{HelperSerial: 3}
	for _, channel := range []string{"1", "2"} {
		if err := applyCtrl(t, &ctx, "PlaySnd", map[string]string{"value": "1, 0", "channel": channel, "freqmul": "2"}); err != nil {
			t.Fatal(err)
		}
	}
	before := ctx.Sounds[1].Mix
	if err := applyCtrl(t, &ctx, "ModifySnd", map[string]string{"channel": "1", "volume": "-256", "freqmul": "9"}); err != nil {
		t.Fatal(err)
	}
	if got := ctx.Sounds[0].Mix; got.Volume != 256 || got.FreqMul != 5 {
		t.Errorf("channel 1: %+v, want volume 256 and freqmul held at 5", got)
	}
	if ctx.Sounds[1].Mix != before {
		t.Errorf("channel 2: %+v, want it as it was, %+v", ctx.Sounds[1].Mix, before)
	}
	event := ctx.Events[len(ctx.Events)-1]
	if event.Type != "ModifySnd" || event.From != 3 || !sameValues(event.Param("volume").Values, []float64{256}) || len(event.Param("priority").Values) != 0 {
		t.Errorf("event %+v, want the volume and no priority, from helper 3", event)
	}
}

func TestModifySnd_WithoutAChannelChangesThemAll(t *testing.T) {
	ctx := evaluator.Context{}
	if err := applyCtrl(t, &ctx, "ModifySnd", map[string]string{"priority": "4"}); err != nil {
		t.Fatal(err)
	}
	if got := ctx.Events[0].Param("channel").Values; !sameValues(got, []float64{-1}) {
		t.Errorf("channel %v, want -1", got)
	}
}

func TestPlaySnd_TheGOPrefixNamesTheFileOfTheEffects(t *testing.T) {
	var ctx evaluator.Context
	for _, value := range []string{"GO 5300, 0", "go5400,0", "S5, 0"} {
		if err := applyCtrl(t, &ctx, "PlaySnd", map[string]string{"value": value}); err != nil {
			t.Fatal(err)
		}
	}
	if s := ctx.Sounds[0]; !s.GoFx || s.Group != 5300 || s.Common {
		t.Errorf("GO 5300: %+v", s)
	}
	if s := ctx.Sounds[1]; !s.GoFx || s.Group != 5400 {
		t.Errorf("go5400: %+v", s)
	}
	if s := ctx.Sounds[2]; s.GoFx {
		t.Errorf("S5 is of the character: %+v", s)
	}
}
