package round

// Timings are a round's announcement times, a fight.def's [Round] values
// (Ikemen GO FightScreenRound, fs.go:3298-3312, commit 54d4148a).
type Timings struct {
	StartWaitTime, CtrlTime, OverWaitTime, OverWinTime, OverTime int
	// OverHitTime is over.hittime: the ticks after the decision during which
	// the fighters can still be hurt, and from which the alive ones cannot be
	// any more until over.waittime (roundNoDamage, system.go:1887-1889). 0
	// stands for the code's default, 10 (fightscreen.go:3307; a value under 1
	// is 1, 3433-3436).
	OverHitTime int
	// OverForceWinTime is over.forcewintime: the longest the round waits after
	// the decision for the fighters to be at rest (fightscreen.go:3309, 3445-3448).
	// 0 stands for the code's default, 900; a written value under 1 is 1.
	OverForceWinTime int
	// CallTime is callfight.time: once the intro has counted down to
	// ctrl.time, the round state holds this many ticks while the round call
	// plays and before the fight call starts (FightScreenRound.act returns
	// false until then: fightscreen.go:3563-3640, 3764-3776; read at 3554,
	// default 60 at 3312, "Hardcoded in Mugen").
	// shortcut: the fight call itself is not played.
	CallTime int
	// FadeOut is the length of the round's fade out in ticks (fadeout.time, 30 in the
	// nightly's fight.def; 0 for none). The round lasts over.time or the fade if longer
	// (overTime, fightscreen.go:3558-3560), and the fade starts that long before it ends:
	// when intro reaches -over.waittime - 2 - overTime + fadeOut (system.go:3385-3438).
	FadeOut int
	// Slow is the KO slow motion ([Round] slow.time, slow.fadetime, slow.speed). The zero value
	// is none: every tick is one frame. It gives a tick several frames to draw (Pacer) and slows
	// neither the round's clock nor its waits, which count ticks (fightscreen.go:3604-3606).
	Slow Slow
	// Dialogue is the motif's [Dialogue Info]; nil is the nightly's own
	// (DefaultDialogueInfo).
	Dialogue *DialogueInfo
}

// DialogueOrDefault is t's dialogue settings, the defaults when none are given.
func (t Timings) DialogueOrDefault() DialogueInfo {
	if t.Dialogue == nil {
		return DefaultDialogueInfo
	}
	return *t.Dialogue
}

// DefaultTimings are the [Round] values of the nightly e9e99364's
// data/fight.def (start.waittime 30, ctrl.time 50, over.waittime 45,
// over.wintime 45, over.time 300: lines 2961-3087 of the recorded build's
// file), where the code's own defaults (fightscreen.go:3301-3310, commit
// 54d4148a) are ctrl.time 30 and over.time 210.
var DefaultTimings = Timings{StartWaitTime: 30, CtrlTime: 50, OverWaitTime: 45, OverWinTime: 45, OverTime: 300, CallTime: 60}

// Clock is a round's progress as Ikemen GO keeps it in sys.intro
// (system.go:1908-1923, 2528, 3318-3470): counting down from the round's
// start to 0, the fight, then below 0 once the round is decided.
type Clock struct {
	t     Timings
	intro int
	// call counts down the announcements' hold (Timings.CallTime), once the
	// intro has reached ctrl.time.
	call int
	// skipRound and skipFight: a fighter asserts skipRoundDisplay, skipFightDisplay (SkipCalls).
	skipRound, skipFight bool
	// winPose counts down to the poses once RoundState 4 is reached.
	winPose int
	posed   bool
	// inputsFree is set by the step after the poses: the inputs still wait on the
	// tick of the poses (winposetime >= 0, char.go:9536).
	inputsFree bool
	// settleWait counts down the ticks after the decision during which
	// RoundState 4 still waits for the fighters to be at rest.
	settleWait int
	// shutter counts down the intro skip's shutter once a button started it;
	// skipCall is its signal to skip the intros.
	shutter  int
	skipCall bool
	// leftFight is whether the last Step took the clock out of the fight.
	leftFight bool
	// fadeAge counts the frames since the fade out started, -1 before it; poseAge the steps since
	// the poses were sent; skipped is the poses skipped by a button; the three inputs are read
	// by the next Step (SetPoseSkip).
	fadeAge, poseAge                int
	skipped                         bool
	anyButton, noSkip, roundNotOver bool
	// dialogue is set while a character dialogue plays: it holds the round once the
	// intro has reached ctrl.time (fightscreen.go:3615).
	dialogue bool
}

// shutterTime is shutter.time: the shutter takes twice as long to open and
// close (fightscreen.go:3290, 3311, "default: 15").
// shortcut: a fight.def's own shutter.time is not read, upgrade with the
// [Round] timings when a lifebar sets it.
const shutterTime = 15

// defaultForceWinTime is over.forcewintime when the fight.def does not give
// one: how long after the decision RoundState 4 waits for fighters at rest
// before the poses are forced (fightscreen.go:3309, "Hardcoded in Mugen";
// system.go:2526, 3444, 3541-3543).
const defaultForceWinTime = 900

// NewClock starts a round's clock: intro = start.waittime + ctrl.time + 1
// (system.go:2528).
func NewClock(t Timings) *Clock {
	forceWinTime := t.OverForceWinTime
	if forceWinTime == 0 {
		forceWinTime = defaultForceWinTime
	}
	return &Clock{t: t, intro: t.StartWaitTime + t.CtrlTime + 1, call: t.CallTime, winPose: t.OverWinTime, settleWait: forceWinTime, fadeAge: -1}
}

// SkipCalls tells the clock, before a step, whether a fighter asserts skipRoundDisplay and skipFightDisplay.
func (c *Clock) SkipCalls(skipRound, skipFight bool) {
	c.skipRound, c.skipFight = skipRound, skipFight
}

// skipCalls is what FightScreenRound.handleRoundIntro does once the intro has reached ctrl.time. skipRoundDisplay alone
// ends the round call only (roundDisplayPhase = 2, fightscreen.go:3534-3536): the fight call still waits its
// callfight.time and holds the intro (3640-3652), which c.call counts. skipFightDisplay, once the round call is over,
// ends the fight call for good and cuts the ticks of ctrl.time left (3630-3635), so the intro goes on in the same step.
// shortcut: the clock does not know when the round call ends by itself (its animation, 3540-3625), only callfight.time:
// skipFightDisplay alone takes effect when that has passed.
func (c *Clock) skipCalls() {
	if c.intro <= 0 || c.intro > c.t.CtrlTime || c.dialogue {
		return
	}
	roundCallOver := c.skipRound || c.call == 0
	if c.skipFight && roundCallOver {
		c.call = 0
		c.intro = min(c.intro, 1)
	}
}

// State is Ikemen GO's RoundState (system.go:1908-1923): 0 before the
// intros, 1 during them, 2 the fight, 3 decided and 4 once over.waittime has
// passed.
func (c *Clock) State() int {
	switch {
	case c.intro > c.t.CtrlTime+1:
		return 0
	case c.intro > 0:
		return 1
	case c.intro == 0:
		return 2
	case c.intro < -c.t.OverWaitTime:
		return 4
	}
	return 3
}

// The steps of a round before and after the fight, as the IntroState and OutroState triggers name them; 0 out of them.
const (
	IntroNone = iota
	IntroBefore
	IntroOfPlayers
	IntroRoundCall
	IntroFightCall
)

const (
	OutroNone = iota
	OutroDoubleKO
	OutroDecided
	OutroNoControl
	OutroPoses
	OutroOver
)

// IntroState is where the round is before its fight (introState, v1.0.0, system.go:1839-1863).
// shortcut: with a dialogue to come, the tick it starts at is still that of the players' intros there.
func (c *Clock) IntroState() int {
	switch {
	case c.intro > c.t.CtrlTime+1:
		return IntroBefore
	case c.dialogue || c.intro == c.t.CtrlTime+1:
		return IntroOfPlayers
	case c.intro == c.t.CtrlTime:
		return IntroRoundCall
	case c.intro > 0:
		return IntroFightCall
	}
	return IntroNone
}

// OutroState is where the round is after its fight (outroState, v1.0.0, system.go:1865-1893).
func (c *Clock) OutroState() int {
	switch {
	case c.intro >= 0:
		return OutroNone
	case c.intro < -(c.t.OverWaitTime + c.overTime()):
		return OutroOver
	case c.winPose <= 0:
		return OutroPoses
	case c.intro <= -c.t.OverWaitTime:
		return OutroNoControl
	case c.Ended() || c.overHitTime() == 1:
		return OutroDecided
	}
	return OutroDoubleKO
}

// DefaultOverHitTime is over.hittime when the fight.def does not give one.
const DefaultOverHitTime = 10

// NoDamage reports that the fighters still alive cannot lose life: the round
// is decided, over.hittime ticks have passed and over.waittime has not
// (roundNoDamage, system.go:1887-1889, read by lifeSet, char.go:8960-8962).
func (c *Clock) NoDamage() bool {
	hitTime := c.overHitTime()
	return c.intro < 0 && c.intro <= -hitTime && c.intro >= -c.t.OverWaitTime
}

// overHitTime is over.hittime, its default when the fight.def gives none.
func (c *Clock) overHitTime() int {
	if c.t.OverHitTime == 0 {
		return DefaultOverHitTime
	}
	return c.t.OverHitTime
}

// Ended reports that over.hittime has passed since the decision, which changes no more (roundEnded, v1.0.0,
// system.go:1796-1798).
func (c *Clock) Ended() bool { return c.intro < -c.overHitTime() }

// Won reports that the decided round counts among those its winner has won, from over.hittime after the decision
// on (stepRoundState, v1.0.0, system.go:3331-3349).
func (c *Clock) Won() bool { return c.intro <= -c.overHitTime() }

// Intro is Ikemen GO's sys.intro: the ticks left before the fight starts,
// 0 during it, then the ticks since the round was decided, negated. The
// lifebar's round and fight calls start once it reaches ctrl.time.
func (c *Clock) Intro() int { return c.intro }

// InputWait reports the players' inputs ignored from over.waittime after the decision until the poses (Ikemen GO
// inputWait, v1.0.0, char.go:9297-9310, which has a time over ignore them too).
func (c *Clock) InputWait() bool {
	return c.intro <= -c.t.OverWaitTime && !c.inputsFree
}

// Event is what a clock step asks the caller to do.
type Event int

const (
	// EventNone: nothing.
	EventNone Event = iota
	// EventIntroEnd: the intros and the round call are over, the fighters go
	// back to their start positions (system.go:3345-3355).
	EventIntroEnd
	// EventFightStart: give the fighters control (and state 0).
	EventFightStart
	// EventIntroEndAndFightStart: both on one tick, when ctrl.time is 1
	// (system.go:3346-3371): the fighters go back first, then take control.
	EventIntroEndAndFightStart
	// EventPoses: send the fighters to their win, lose or draw poses.
	EventPoses
	// EventRoundOver: the round is done; start the next one.
	EventRoundOver
)

// Step advances the clock one tick (stepRoundState, system.go:3332-3470):
// the intro counts down, held at ctrl.time+1 while a fighter asserts intro;
// at 0 the fight starts and the clock waits there until the round is
// decided; then it counts down through RoundState 3 and 4, asking for the
// poses over.wintime ticks into RoundState 4 and ending the round
// over.time ticks after RoundState 4 began (roundOver, system.go:1977-1979).
//
// settled reports every fighter at rest (in control, idle and standing, or
// knocked out): RoundState 4 waits for it (system.go:3441-3466), for
// forceWinTime at most.
func (c *Clock) Step(intro, decided, settled bool) Event {
	// The fade steps before the clock (FightScreenRound.act, fightscreen.go:3573-3578).
	if c.fadeAge >= 0 {
		c.fadeAge++
	}
	c.leftFight = false
	c.inputsFree = c.posed
	if c.shutter > 1 && c.intro >= 0 && c.intro <= c.t.CtrlTime {
		// The round call waits for the shutter (fightscreen.go:3615). The recorded
		// match of Aino (seed 12) starts its fight one tick before a hold of the
		// timer's whole value gives, as if its last tick did not hold (cause not
		// found in the source).
		return EventNone
	}
	c.skipCalls()
	started := EventNone
	switch {
	case c.intro > c.t.CtrlTime:
		c.intro--
		if intro && c.intro <= c.t.CtrlTime {
			c.intro = c.t.CtrlTime + 1
		}
		return EventNone
	case c.dialogue:
		// A dialogue holds everything stepRoundState does, the fight and the end of the
		// round included, once the intro has reached ctrl.time (a forced one plays
		// there too, fightscreen.go:3615).
		return EventNone
	case c.intro > 0 && c.call > 0:
		c.call--
		return EventNone
	case c.intro > 0:
		atCtrlTime := c.intro == c.t.CtrlTime
		c.intro--
		started = introEvent(c.intro == 0, atCtrlTime)
		if c.intro != 0 || !decided {
			return started
		}
		// A round decided by the time when the fight starts is over in that same step: intro is taken below 0 after the
		// fight was started (system.go:3296-3329, 3549).
	case c.intro == 0 && !decided:
		return EventNone
	}
	c.leftFight = c.intro == 0
	c.intro--
	c.fadeAndSkip()
	if c.intro == -c.t.OverWaitTime-1 && !settled && c.settleWait > 0 {
		c.intro = -c.t.OverWaitTime
	}
	if c.settleWait > 0 {
		c.settleWait--
	}
	if c.posed {
		c.poseAge++
	}
	posing := false
	if c.State() == 4 && !c.posed {
		c.winPose--
		posing = c.winPose <= 0
		c.posed = posing
	}
	// With the round not to be over, the clock turns back one tick at the fade's start
	// (system.go:3544-3547). With a fade out of 0 it never gets there, the round being over one tick before.
	if c.roundNotOver && !c.skipped && c.intro == c.fadeStart() {
		c.intro++
	}
	if posing {
		return EventPoses
	}

	// shortcut: a round whose over.time is shorter than over.wintime ends at its
	// poses, where Ikemen GO ends it before them; none of the lifebars does.
	if c.posed && c.intro < -(c.t.OverWaitTime+c.overTime()) {
		return EventRoundOver
	}
	return started
}

// introEvent is what a step of the intro announces: the fight starting, the intro ending, both or nothing.
func introEvent(fightStarts, atCtrlTime bool) Event {
	switch {
	case fightStarts && atCtrlTime:
		return EventIntroEndAndFightStart
	case fightStarts:
		return EventFightStart
	case atCtrlTime:
		return EventIntroEnd
	}
	return EventNone
}

// HoldForDialogue tells the clock a character dialogue is playing (or not), which
// holds the round where the intro has reached ctrl.time until it is over (the
// round's act returns false while motif.di.active, fightscreen.go:3615, so
// stepRoundState does nothing, system.go:3333-3336).
func (c *Clock) HoldForDialogue(on bool) { c.dialogue = on }

// DialogueHeld reports a dialogue holding the round.
func (c *Clock) DialogueHeld() bool { return c.dialogue }

// AtCtrlTime reports the intro just at ctrl.time, where a round 1 dialogue starts
// (motif.go:3333-3340).
func (c *Clock) AtCtrlTime() bool { return c.intro == c.t.CtrlTime }

// LeftFight reports that the last Step took the clock out of the fight: the
// round was decided at the step before, and this one is still fight time for
// the round timer when a KO decided it (system.go:3377-3391).
func (c *Clock) LeftFight() bool { return c.leftFight }

// TakesControl reports the first tick of RoundState 4, on which every player
// loses its control (system.go:3470-3477).
func (c *Clock) TakesControl() bool {
	// A held clock has not moved: the control was taken the tick it got there.
	return c.intro == -c.t.OverWaitTime-1 && !c.dialogue
}

// Hold takes back the tick the last Step counted, so that the round does not
// end while a fighter asserts roundNotOver: Ikemen GO turns sys.intro back one
// tick at fadeoutStart for as long as the flag is asserted (system.go:3545-3547).
// shortcut: the clock holds at the tick that ends the round, where Ikemen GO
// holds fadeOut.duration ticks before it (the fade out is not modelled).
func (c *Clock) Hold() {
	c.intro++
}

// SkipIntros runs a tick's end the way Ikemen GO does (fightscreen.go:3579-3588
// then runIntroSkip, system.go:2753-2790): the shutter closes by one tick,
// and, while a fighter asserts intro (intro) and the intro has not reached
// ctrl.time, a button pressed (anyButton) starts it. It reports the tick the
// shutter is about to be fully closed, shutter.time ticks after the press: the
// clock then goes to ctrl.time and the caller sends the fighters to state 0.
func (c *Clock) SkipIntros(intro, anyButton bool) bool {
	if c.shutter > 0 {
		if c.shutter == shutterTime+1 {
			c.skipCall = true
		}
		c.shutter--
	}
	if !intro || c.intro <= c.t.CtrlTime {
		return false
	}
	if c.shutter == 0 && anyButton {
		c.shutter = shutterTime * 2
	}
	if !c.skipCall {
		return false
	}
	c.skipCall = false
	c.intro = c.t.CtrlTime
	return true
}

// overTime is how long the round lasts after RoundState 4 begins: over.time, or the fade out when it is
// longer (fightscreen.go:3558-3560).
func (c *Clock) overTime() int { return max(c.t.OverTime, c.t.FadeOut) }

// fadeStart is the intro the fade out starts at (system.go:3385-3387).
func (c *Clock) fadeStart() int {
	return -c.t.OverWaitTime - 2 - c.overTime() + c.t.FadeOut
}

// SetPoseSkip gives the next Steps what the poses' skip reads: a button pressed (anyButton), the
// roundnotskip flag asserted by a fighter and the roundnotover one. A button after the poses began skips the
// rest of them, bringing the clock to the fade out's start at once (system.go:3412-3425).
func (c *Clock) SetPoseSkip(anyButton, roundNotSkip, roundNotOver bool) {
	c.anyButton, c.noSkip, c.roundNotOver = anyButton, roundNotSkip, roundNotOver
}

// CountFrames counts the frames of the last tick after its first, those of the KO slow motion: the fade out
// steps on every frame (fadeOut.step, fightscreen.go:3573-3576), where the clock steps on the first of a tick
// only (3604-3606).
func (c *Clock) CountFrames(extra int) {
	if c.fadeAge >= 0 {
		c.fadeAge += extra
	}
}

// FadeFrames is the number of frames since the fade out started, 0 on the frame it starts, or -1 when it has not.
func (c *Clock) FadeFrames() int { return c.fadeAge }

// fadeAndSkip is the part of stepRoundState after sys.intro counted down that skips the poses and starts the
// fade out; with a fade out of 0 the skip ends the round at once.
func (c *Clock) fadeAndSkip() {
	// winposetime, 0 on the step of the poses, is counted down after this test (system.go:3411, 3481): it is
	// below 0 from the second step after them.
	if !c.skipped && c.posed && c.poseAge >= 1 && c.anyButton && !c.noSkip {
		c.intro = min(c.intro, c.fadeStart())
		c.skipped = true
	}
	if c.t.FadeOut > 0 && c.fadeAge < 0 && c.intro == c.fadeStart() && (!c.roundNotOver || c.skipped) {
		c.fadeAge = 0
	}
}
