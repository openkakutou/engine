package combat

import "testing"

func TestSetGuardTimes_TheDefaults(t *testing.T) {
	const unwritten = -1
	for _, tc := range []struct {
		name                   string
		ikemen, bugs           bool
		hitTime, slideTime     int
		wantHitTime, wantSlide int
	}{
		{"MUGEN states", false, false, unwritten, unwritten, 12, 7},
		{"MUGEN states, v1.0.0's bugs", false, true, unwritten, unwritten, 7, 7},
		{"MUGEN states, slidetime written", false, false, unwritten, 3, 12, 3},
		{"MUGEN states, hittime written", false, false, 20, unwritten, 20, unwritten},
		{"Ikemen GO states", true, false, unwritten, unwritten, 12, unwritten},
		{"Ikemen GO states, v1.0.0's bugs", true, true, unwritten, unwritten, 12, unwritten},
	} {
		t.Run(tc.name, func(t *testing.T) {
			params := HitDefParams{GuardHitTime: tc.hitTime, GuardSlideTime: tc.slideTime, GroundSlideTime: 7, GroundHitTime: 12, IkemenStates: tc.ikemen}
			setGuardTimes(&params, tc.bugs)
			if params.GuardHitTime != tc.wantHitTime || params.GuardSlideTime != tc.wantSlide {
				t.Errorf("guard.hittime %d, guard.slidetime %d; want %d, %d (-1: the guard.hittime)", params.GuardHitTime, params.GuardSlideTime, tc.wantHitTime, tc.wantSlide)
			}
		})
	}
}

// The unhittable times a HitDef leaves out (char.go:984-998): the pause time plus one for the fighter a ReversalDef
// reverses, for both of a throw, else -1; a time written stays.
func TestResolveHitDef_UnhittableTime_TheDefaults(t *testing.T) {
	for _, tc := range []struct {
		name           string
		written        map[string]string
		throw, reverse bool
		want           [2]int
	}{
		{"an ordinary HitDef", map[string]string{"pausetime": "5, 5"}, false, false, [2]int{-1, -1}},
		{"a throw", map[string]string{"pausetime": "5, 5"}, true, false, [2]int{6, 6}},
		{"a ReversalDef", map[string]string{"pausetime": "5, 5"}, false, true, [2]int{-1, 6}},
		{"a ReversalDef that is a throw", map[string]string{"pausetime": "5, 5"}, true, true, [2]int{6, 6}},
		{"a ReversalDef that writes only the first", map[string]string{"pausetime": "5, 5", "unhittabletime": "3"}, false, true, [2]int{3, 6}},
		{"both written", map[string]string{"pausetime": "5, 5", "unhittabletime": "2, 3"}, true, true, [2]int{2, 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := ResolveHitDef(tc.written, "", FillInput{OriginScl: 1, Throw: tc.throw, Reversal: tc.reverse}).UnhittableTime
			if got != tc.want {
				t.Errorf("unhittable time %v, want %v", got, tc.want)
			}
		})
	}
}
