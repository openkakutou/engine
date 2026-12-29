package engine

import (
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// onlyWhich is a sound without how nor where it plays.
func onlyWhich(s evaluator.SoundEvent) evaluator.SoundEvent {
	s.At, s.AtOther, s.X, s.Mix = evaluator.TargetRef{}, false, 0, evaluator.SoundMix{}
	return s
}

// sameSounds compares which sounds are asked for, not how they play.
func sameSounds(got, want []evaluator.SoundEvent) bool {
	return slices.EqualFunc(got, want, func(a, b evaluator.SoundEvent) bool { return onlyWhich(a) == b })
}

// A hit sound is "[S]group[,sample]" (the sample 0 when missing), and a comma
// with nothing after it ends the list ("5," is the group 5, compiler.go:6153-6168).
func TestHitSound_ReadsGroupAndSampleWhateverTheTrailingComma(t *testing.T) {
	cases := []struct {
		raw  string
		want evaluator.SoundEvent
	}{
		{"S5,", evaluator.SoundEvent{Group: 5, Sample: 0, Common: false, Channel: -1}},
		{"S5", evaluator.SoundEvent{Group: 5, Sample: 0, Common: false, Channel: -1}},
		{"S5,3", evaluator.SoundEvent{Group: 5, Sample: 3, Common: false, Channel: -1}},
		{"F5,", evaluator.SoundEvent{Group: 5, Sample: 0, Common: true, Channel: -1}},
		{"5,", evaluator.SoundEvent{Group: 5, Sample: 0, Common: true, Channel: -1}},
	}
	for _, tc := range cases {
		got, ok := hitSound(cns.Controller{Parameters: map[string]string{"hitsound": tc.raw}}, false, &evaluator.Context{}, evaluator.TargetRef{Slot: 1})
		if !ok || onlyWhich(got) != tc.want {
			t.Errorf("hitSound(%q) = %+v, %v; want %+v, true", tc.raw, got, ok, tc.want)
		}
	}
}

// The channel of a hit's sound is the HitDef's, by default its character's data.hitsound.channel; it is heard from the
// place of the char hit (v1.0.0, char.go:11546-11573).
func TestHitSound_PlaysOnItsChannelFromTheCharHit(t *testing.T) {
	consts, err := evaluator.ParseConstants(strings.NewReader("[Data]\nguardsound.channel = 3\n"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := evaluator.Context{Consts: consts}
	hitDef := cns.Controller{Parameters: map[string]string{"hitsound": "5,0", "hitsound.channel": "1 + 1", "guardsound": "6,0"}}
	hit := evaluator.TargetRef{Slot: 1, Serial: 4}
	for guarded, want := range map[bool]int{false: 2, true: 3} {
		got, ok := hitSound(hitDef, guarded, &ctx, hit)
		if !ok || got.Channel != want || got.At != hit || !got.AtOther {
			t.Errorf("guarded %v: %+v, want channel %d from %+v", guarded, got, want, hit)
		}
	}
}

// v1.0.0, char.go:12443-12460: the timer is 1 at the KO, and the sound is heard again when it is 60, then 120.
func TestKOEcho_IsHeardTwiceMoreAtHalfThenAQuarter(t *testing.T) {
	rt := FighterRuntime{koEchoTimer: 1}
	rt.Context.KnockedOut = true
	heard := map[int]int{}
	for tick := range 200 {
		if percent := rt.koEcho(false, 1); percent > 0 {
			heard[tick] = percent
		}
	}
	if len(heard) != 2 || heard[59] != 50 || heard[119] != 25 {
		t.Errorf("heard %v, want 50 at tick 59 and 25 at tick 119", heard)
	}
	rt.koEchoTimer = 1
	slow := []int{}
	for tick := range 40 {
		if percent := rt.koEcho(false, 4); percent > 0 {
			slow = append(slow, tick)
		}
	}
	if !slices.Equal(slow, []int{14, 29}) {
		t.Errorf("heard at ticks %v of 4 frames, want 14 and 29", slow)
	}
	rt.koEchoTimer = 1
	if rt.koEcho(true, 1); rt.koEchoTimer != 0 {
		t.Error("nokosnd does not end the echo")
	}
}
