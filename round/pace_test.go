package round

import "testing"

// frameCounts plays ticks of a pacer, starting the slow motion with the tick koTick (decided in it) (0: never),
// and gives the frames each tick takes.
func frameCounts(slow Slow, koTick, ticks int) []int {
	var p Pacer
	out := make([]int, 0, ticks)
	for tick := 1; tick <= ticks; tick++ {
		frames, _ := p.Frames(slow, tick == koTick, false)
		out = append(out, frames)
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

// The real program with a KO at tick 260 (kfm mirror, the nightly's [Round], sys.tickCount dumped on every frame):
// the slow motion is picked as the first tick after the decision ends (getSlowtime wants sys.intro under 0,
// system.go:2985, 3253), so that tick still takes one frame and the next one is the first of 4.
func TestPacer_TheTickAfterTheDecisionIsTheLastAtFullSpeed(t *testing.T) {
	counts := frameCounts(Slow{Time: 60, FadeTime: 45, Speed: 0.25}, 260, 330)
	got := ""
	for _, n := range counts[259:319] {
		got += string(rune('0' + n))
	}
	if want := "114444444444444444443333332322222222221212211212111211111211"; got != want {
		t.Errorf("frames of ticks 260 to 319:\n got %s\nwant %s", got, want)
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
	if p.slowLeft != 60-19 {
		t.Errorf("slow time left %d, want 41 (the 19 ticks after the decision are still spent)", p.slowLeft)
	}
}

// The frames of every tick of the KO slow motion in the real program's dumps (KO at tick 405; the ticks 407
// to the last whole one of a 590-frame run; the dump's gameTime counts a tick at its last frame, so its first
// frames still carry the number of the tick before): the whole fade back to full speed, not only its sums. The loop's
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
		counts := frameCounts(c.slow, 405, 407+len(c.want))
		got := ""
		for _, n := range counts[406 : 406+len(c.want)] {
			got += string(rune('0' + n))
		}
		if got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
}

// A new round starts its frame time from 0 (resetRound calls resetFrameTime, system.go:2499, 2695): a KO at the
// same tick of it has the same frames as in round 1, whatever the round before left.
func TestPacer_ANewRoundPacesItsKOAsTheFirst(t *testing.T) {
	var p Pacer
	slow := Slow{Time: 60, FadeTime: 45, Speed: 0.25}
	play := func() string {
		got := ""
		for tick := 1; tick <= 480; tick++ {
			frames, _ := p.Frames(slow, tick == 405, false)
			got += string(rune('0' + frames))
		}
		return got
	}
	first := play()
	p.Stop()
	if second := play(); second != first {
		t.Errorf("round 2 paces its ticks differently:\n got %s\nwant %s", second[400:], first[400:])
	}
}

// Next tells, before a tick, the frames Frames gives after it, and changes nothing.
func TestPacer_Next_IsTheFramesOfTheTickAboutToBePlayed(t *testing.T) {
	slow := Slow{Time: 60, FadeTime: 45, Speed: 0.25}
	var p Pacer
	several := false
	for tick := range 120 {
		next := p.Next(slow)
		if again := p.Next(slow); again != next {
			t.Fatalf("tick %d: asked twice, %d then %d", tick, next, again)
		}
		frames, _ := p.Frames(slow, tick == 10, false)
		if next != frames {
			t.Errorf("tick %d: Next %d, want %d", tick, next, frames)
		}
		several = several || frames > 1
	}
	if !several {
		t.Error("no tick of the slow motion took several frames")
	}
	if got := p.Next(Slow{}); got != 1 {
		t.Errorf("without a slow motion Next is %d, want 1", got)
	}
}

// The slow motion is on only while the round is decided (getSlowtime wants sys.intro under 0, v1.0.0, system.go:3193-3198):
// a round back in the fight holds it, and a new decision goes on with the ticks it had left, as sys.slowtime is set once
// in a round (system.go:2482).
func TestPacer_HeldWhileTheRoundIsBackInTheFightThenGoesOnWithWhatIsLeft(t *testing.T) {
	slow := Slow{Time: 20, Speed: 0.5}
	var p Pacer
	p.Start(slow)
	for range 5 {
		p.Frames(slow, false, false)
	}
	left := p.SlowTime()
	if left >= 20 {
		t.Fatalf("slow motion has %d ticks left after 5 ticks, want fewer than 20", left)
	}
	p.Hold()
	for range 5 {
		p.Frames(slow, false, false)
	}
	if got := p.SlowTime(); got != left {
		t.Errorf("slow motion has %d ticks left after a hold, want the %d it had", got, left)
	}
	p.Start(slow)
	if got := p.SlowTime(); got != left {
		t.Errorf("slow motion has %d ticks left at a new decision, want the %d it had (not %d again)", got, left, slow.Time)
	}
}
