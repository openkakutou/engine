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
	built float32
	count int
	// tickedAt is built as the last tick began (lastTick, v1.0.0, system.go:2632-2640).
	tickedAt   float32
	add, speed float32
	noTick     bool
	slowLeft   int
	// noKOSlow is a fighter asserting nokoslow: the slow motion's ticks are spent at full
	// speed (system.go:2986-2996).
	noKOSlow bool
	// begun is that the slow motion has started in this round, and held that the round is back in the fight since.
	begun, held bool
}

// Start begins the slow motion: slow.time ticks of it are left (the KO of a round). One that was held goes on with the
// ticks it had left: sys.slowtime is set at the round's start and only counts down while sys.intro is under 0
// (getSlowtime, v1.0.0, system.go:2482, 3193-3198).
func (p *Pacer) Start(slow Slow) {
	if !p.begun {
		p.slowLeft = slow.Time
	}
	p.begun, p.held = true, false
}

// Hold stops the slow motion while the round is back in the fight (sys.intro is 0 again, getSlowtime is 0): it keeps
// the ticks it had left for a new decision.
func (p *Pacer) Hold() { p.held = true }

// Cancel leaves the slow motion no tick: the round's time ran out as the KO decided it (getSlowtime wants
// curRoundTime not to be 0, v1.0.0, system.go:3193-3198).
func (p *Pacer) Cancel() { p.slowLeft = 0 }

// SlowTime is how many ticks of the slow motion are left (getSlowtime, v1.0.0, system.go:3193-3198).
func (p *Pacer) SlowTime() int { return max(p.slowLeft, 0) }

// Stop ends the slow motion and starts the frame time over (a new round: resetFrameTime,
// system.go:2499, 2695).
func (p *Pacer) Stop() { *p = Pacer{} }

// Group is the number of frames of the tick that has just begun: its own, then those in which
// no tick steps, until the frame that begins the next one.
func (p *Pacer) Group(slow Slow) int {
	return max(len(p.group(slow)), 1)
}

// group is, for each frame of the tick that has just begun, how much of the tick's movement it
// shows; nil for a single one, which shows it all.
func (p *Pacer) group(slow Slow) []float32 {
	first := p.progress()
	p.endFrame(slow)
	if !p.noTick {
		return nil
	}
	shown := []float32{first, p.progress()}
	for {
		p.endFrame(slow)
		if !p.noTick {
			return shown
		}
		shown = append(shown, p.progress())
	}
}

// progress is how much of the tick's movement the frame shows, all of it on the last one
// (tickInterpolation, v1.0.0, system.go:2609-2622).
func (p *Pacer) progress() float32 {
	add := p.frameTime()
	if int(p.built+add) > p.count {
		return 1
	}
	return min(max(p.built-p.tickedAt+add, 0), 1)
}

// frameTime is the time the frame adds.
func (p *Pacer) frameTime() float32 {
	if p.add == 0 {
		return 1
	}
	return p.add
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
	return max(len(p.Shown(slow)), 1)
}

// Shown is, for each frame of the tick about to be played, how much of the tick's movement it
// shows, 1 on the last one; nil for a single frame, which shows it all. The pacer is left as it is.
func (p Pacer) Shown(slow Slow) []float32 {
	if slow.Time <= 0 {
		return nil
	}
	return p.group(slow)
}

// endFrame is the end of a frame: it picks the speed when a tick ends in the next frame
// (tickNextFrame) and builds the frame's time up (addFrameTime).
func (p *Pacer) endFrame(slow Slow) {
	add := p.frameTime()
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
		p.tickedAt = p.built
	}
	p.add = speed
}

// slowSpeed is the speed of the tick that ends now: 1, or the slow motion's, of which one
// tick has been spent.
func (p *Pacer) slowSpeed(slow Slow) float32 {
	if p.slowLeft <= 0 || p.held {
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
