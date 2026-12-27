package round

// Slow is the KO slow motion of a fight.def's [Round]: slow.time ticks at slow.speed of the
// full speed, eased back to full speed over the last slow.fadetime (system.go:2985-2997;
// fightscreen.go:3424-3432). The zero value is no slow motion.
type Slow struct {
	Time, FadeTime int
	Speed          float64
}

// The frame loop's time is float32, as Ikemen GO's tickCountF and nextAddTime are (system.go:97-99,
// 2681-2691): the same sums in float64 round differently over a long slow motion.

// Pacer is Ikemen GO's frame loop for the slow motion (system.go:2651-2693, 2985-3005,
// 4226): a tick is built up from frames at the speed picked on the last frame a tick ended,
// so while the match is slowed one tick takes several frames. The fighters and, once the
// round is decided, its clock (fightscreen.go:3604-3606) run on the first frame of a tick
// only; this says how many frames each tick has. It depends on the slow motion and the ticks alone.
type Pacer struct {
	built      float32
	count      int
	add, speed float32
	noTick     bool
	slowLeft   int
	// noKOSlow is a fighter asserting nokoslow: the slow motion's ticks are spent at full
	// speed (system.go:2986-2996).
	noKOSlow bool
}

// Start begins the slow motion: slow.time ticks of it are left (the KO of a round).
func (p *Pacer) Start(slow Slow) { p.slowLeft = slow.Time }

// Cancel leaves the slow motion no tick: the round's time ran out as the KO decided it (getSlowtime wants
// curRoundTime not to be 0, v1.0.0, system.go:3193-3198).
func (p *Pacer) Cancel() { p.slowLeft = 0 }

// Stop ends the slow motion and starts the frame time over (a new round: resetFrameTime,
// system.go:2499, 2695).
func (p *Pacer) Stop() { *p = Pacer{} }

// Group is the number of frames of the tick that has just begun: its own, then those in which
// no tick steps, until the frame that begins the next one.
func (p *Pacer) Group(slow Slow) int {
	frames := 1
	for {
		p.endFrame(slow)
		if !p.noTick {
			return frames
		}
		frames++
	}
}

// Frames is Group for a runner after a tick: it begins the slow motion when the tick decided the
// round by a KO (start), its speed being first picked as the next tick ends (getSlowtime wants
// sys.intro under 0, system.go:2985, 3253), so that one still takes one frame, and
// gives the frames of the tick and those after its first. Without a slow motion it is 1 and 0.
func (p *Pacer) Frames(slow Slow, start, noKOSlow bool) (frames, extra int) {
	if slow.Time <= 0 {
		return 1, 0
	}
	p.noKOSlow = noKOSlow
	frames = p.Group(slow)
	if start {
		p.Start(slow)
	}
	return frames, frames - 1
}

// Next is how many frames the tick about to be played takes, the pacer left as it is.
func (p Pacer) Next(slow Slow) int {
	if slow.Time <= 0 {
		return 1
	}
	return p.Group(slow)
}

// endFrame is the end of a frame: it picks the speed when a tick ends in the next frame
// (tickNextFrame) and builds the frame's time up (addFrameTime).
func (p *Pacer) endFrame(slow Slow) {
	add := p.add
	if add == 0 {
		add = 1
	}
	if int(p.built+add) > p.count {
		p.speed = p.slowSpeed(slow)
	}
	speed := p.speed
	if speed == 0 {
		speed = 1
	}
	p.noTick = true
	if int(p.built) > p.count {
		p.count++
		p.noTick = false
		return
	}
	p.built += add
	if int(p.built) > p.count {
		p.count++
		p.noTick = false
	}
	p.add = speed
}

// slowSpeed is the speed of the tick that ends now: 1, or the slow motion's, of which one
// tick has been spent.
func (p *Pacer) slowSpeed(slow Slow) float32 {
	if p.slowLeft <= 0 {
		return 1
	}
	speed := float32(slow.Speed)
	if p.slowLeft < slow.FadeTime {
		ratio := float32(slow.FadeTime-p.slowLeft) / float32(slow.FadeTime)
		speed += (1 - speed) * ratio
	}
	p.slowLeft--
	if p.noKOSlow {
		return 1
	}
	return speed
}
