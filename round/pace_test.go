package round

import "testing"

// frameCounts plays ticks of a pacer, starting the slow motion with the tick koTick (decided in it) (0: never),
// and gives the frames each tick takes.
func frameCounts(slow Slow, koTick, ticks int) []int {
	var p Pacer
	out := make([]int, 0, ticks)
	for tick := 1; tick <= ticks; tick++ {
		if tick == koTick {
			p.Start(slow)
		}
		out = append(out, p.Group(slow))
	}
	return out
}

// Without a slow motion every tick is one frame (a host that gives none keeps today's
// behaviour).
func TestPacer_WithoutSlowMotionEveryTickIsOneFrame(t *testing.T) {
	for i, n := range frameCounts(Slow{}, 5, 30) {
		if n != 1 {
			t.Fatalf("tick %d takes %d frames, want 1", i+1, n)
		}
	}
}

// The KO slow motion of the nightly's fight.def (slow.time 60, fadetime 45, speed 0.25) as the
// real program ran it: frames 406-409 are tick 406, the next four tick 407 (ps/frames dump of
// the real Ikemen GO, KO at tick 405; system.go:2651-2693, 2985-3005). The ticks of the slow
// motion are 4 frames, then fewer as it fades back to full speed; the
// real program is at tick 428.
func TestPacer_NightlySlowMotionMatchesTheRealFrames(t *testing.T) {
	slow := Slow{Time: 60, FadeTime: 45, Speed: 0.25}
	counts := frameCounts(slow, 405, 500)
	if counts[404] != 1 {
		t.Errorf("the tick that decides the round (405) takes %d frames, want 1", counts[404])
	}
	// Ticks 406 to 427 are frames 406 to 489 of the real dump: 84 (tick 428 starts at frame 490).
	frames := 0
	for _, n := range counts[405:427] {
		frames += n
	}
	if frames != 84 {
		t.Errorf("ticks 406-427 take %d frames, want 84", frames)
	}
	if counts[405] != 4 {
		t.Errorf("tick 406 takes %d frames, want 4", counts[405])
	}
}

// SFZ3's fight.def (slow.time 40, fadetime 30): ticks 406 to 438 are the 90 frames from 406 to 495
// of the real dump, tick 439 starting at frame 496 (ps/frames-sfz3.stdout).
func TestPacer_SFZ3SlowMotionMatchesTheRealFrames(t *testing.T) {
	counts := frameCounts(Slow{Time: 40, FadeTime: 30, Speed: 0.25}, 405, 500)
	frames := 0
	for _, n := range counts[405:438] {
		frames += n
	}
	if frames != 90 {
		t.Errorf("ticks 406-438 take %d frames, want 90", frames)
	}
}

// A fighter asserting nokoslow keeps the slow motion's ticks at full speed: one frame each, the
// slow time still running out (system.go:2986-2996).
func TestPacer_NoKOSlowKeepsFullSpeed(t *testing.T) {
	var p Pacer
	slow := Slow{Time: 60, FadeTime: 45, Speed: 0.25}
	for tick := 1; tick <= 20; tick++ {
		if frames, _ := p.Frames(slow, tick == 1, true); frames != 1 {
			t.Fatalf("tick %d takes %d frames, want 1", tick, frames)
		}
	}
	if p.slowLeft != 60-20 && p.slowLeft != 60-21 {
		t.Errorf("slow time left %d, want about 40 (the ticks are still spent)", p.slowLeft)
	}
}

// The frames of every tick of the KO slow motion in the real program's dumps (KO at tick 405; the ticks 406
// to the last whole one of a 590-frame run): the whole fade back to full speed, not only its sums. The loop's
// time is float32 as Ikemen GO's (system.go:97-99).
func TestPacer_MatchesTheRealFramesOfEveryTickOfTheFade(t *testing.T) {
	for _, c := range []struct {
		name string
		slow Slow
		want string
	}{
		{"nightly", Slow{Time: 60, FadeTime: 45, Speed: 0.25}, "44444444444444444433333323222222222212122112121112111112111111111111111111111111111111111111111111"},
		{"SFZ3", Slow{Time: 40, FadeTime: 30, Speed: 0.25}, "444444444444433232232212212211211211111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111"},
	} {
		counts := frameCounts(c.slow, 405, 406+len(c.want))
		got := ""
		for _, n := range counts[405 : 405+len(c.want)] {
			got += string(rune('0' + n))
		}
		if got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
}
