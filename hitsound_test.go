package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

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
		got, ok := hitSound(tc.raw, &evaluator.Context{})
		if !ok || got != tc.want {
			t.Errorf("hitSound(%q) = %+v, %v; want %+v, true", tc.raw, got, ok, tc.want)
		}
	}
}
