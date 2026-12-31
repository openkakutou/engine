package engine

import (
	"fmt"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/physics"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/stage"
)

// TickResult is the outcome of one Tick call: the updated MatchState, both
// fighters' updated FighterRuntime (index by match.Side), and whether/how
// the round ended this tick.
type TickResult struct {
	State    match.MatchState
	Fighters [2]FighterRuntime
	Round    round.RoundResult
	// FightTime is whether this tick counted as fight time: the round timer ran
	// in it (a round without a timer counts it as well), which includes the tick
	// after a KO; a pause or a TimerFreeze holds it as it holds the timer. A host that adds up the time a round was
	// fought reads it here.
	FightTime bool
	// IntrosSkipped is whether a RoundRunner skipped the intros at the end of this tick: a game then ends the effects
	// of the screen it draws, palette, shake, zoom and colour (resetGblEffect, v1.0.0, system.go:2256-2264, 2722).
	IntrosSkipped bool
	// paused is whether a pause or a super pause ran in this tick.
	paused bool
	// Sounds is each fighter's PlaySnd events recorded this tick, indexed
	// by match.Side like every other per-side result here -- nil for a
	// side that triggered none, matching this package's idiomatic Go API
	// (JSON-null-vs-empty-array normalization is cmd/wasm's own
	// boundary-only responsibility). See .vibe/decisions/017.
	Sounds [2][]evaluator.SoundEvent
	// Events is each fighter's visual and feedback controllers of this tick
	// (PalFX, Explod, EnvShake, ...), in the order they ran, for the game to
	// draw; nil for a side with none.
	Events [2][]evaluator.ControllerEvent
	// Projectiles is each fighter's live projectiles after this tick, the
	// runtime's own slice.
	Projectiles [2][]Projectile
	// Helpers is each player's helpers after this tick, the runtime's own
	// slice.
	Helpers [2][]Helper
	// Explods is each player's live explods after this tick, the runtime's
	// own slice.
	Explods [2][]Explod
	// Warnings is each fighter's Ikemen GO console warnings of this tick, in
	// the order they happened: a state change to a state the character does
	// not have reads "changed to invalid state N (from state M)"
	// (char.go:6639-6647), and the fighter enters an empty state. nil for a
	// side with none; a fresh slice, allocated only when a warning happens.
	Warnings [2][]string
	// Unsupported is each fighter's controller types that fired this tick
	// without an implementation, lower-cased and deduplicated across the
	// special states and the current state -- nil for a side with none.
	// It shares storage with the runtime's reused buffer: read it before the
	// next Tick, which overwrites it. See .vibe/decisions/020.
	Unsupported [2][]string
	// SkippedCalls is each fighter's .zss calls that did nothing this tick
	// (an undefined function, a wrong argument or return count), as the
	// Ikemen GO console logs them (bytecode.go:5050-5069) -- nil for a side
	// with none. Same reused storage as Unsupported: read it before the next
	// Tick.
	SkippedCalls [2][]string
}

// TickConfig bundles Tick's simulation-constant parameters (bounds,
// comboWindow) together with the current simulation tick number, which the
// caller advances by exactly 1 between successive calls (see input.Step).
// bounds is the current stage's horizontal boundaries; comboWindow is a
// simulation constant the caller supplies (engine holds no default balance
// data of its own, matching combat.ApplyHits's own existing contract).
// Gravity is a compatibility field only: Tick ignores it.
//
// Passed to Tick by value, not by pointer: at this size (a pointer plus
// three scalars) it is cheap to copy and Go's calling convention passes it
// in registers, so a caller building a fresh TickConfig{...} literal at
// each call site -- as cmd/wasm's tickJS does -- allocates nothing. Taking
// its address instead would be a classic escape-analysis trap, reintroducing
// a per-tick heap allocation this repo's allocation-discipline ADRs
// (.vibe/decisions/009-011) specifically exist to avoid.
type TickConfig struct {
	// NoRedLife turns the red life off, as the game option of the red life bar does
	// (char.go:9182-9184): the red life is then the life. The zero value keeps it on,
	// as Ikemen GO does by default.
	NoRedLife bool
	// DizzyPoints and GuardPoints have the hits take the points of the same name, and let the controllers change them
	// (v1.0.0, fightScreen.stunbar and guardbar). The zero value keeps every fighter at its max, as Ikemen GO does by
	// default; DizzySet and GuardBreakSet work either way.
	DizzyPoints, GuardPoints bool
	// Asserted are the AssertSpecial flags the host asserts for everyone in this tick (evaluator.AssertFlagSet). They
	// hold from the moment every fighter and helper has acted: for the knock-outs, the hits and what the round reads
	// of them. A flag read while a fighter acts (NoScore, NoFaceP2, the guard flags...) has no effect from here.
	Asserted evaluator.AssertFlags
	// Ikemen100Bugs plays the five bugs of Ikemen GO v1.0.0 that the engine corrects by default
	// (docs/departures.md), all five together. It is for checking matches recorded on v1.0.0 tick for tick:
	// a game leaves it off.
	Ikemen100Bugs bool
	Bounds        *stage.StageBoundaries
	// Limits, when set, are the left and right ends of Bounds with their decimals, in the common space: those of a
	// stage finer than it.
	Limits *[2]float64
	// Screen is the left and right screen edges of this tick (Ikemen GO
	// sys.xmin, sys.xmax, set from its camera), read by the edge distance
	// triggers. Left not below Right means unset: the stage bounds stand in.
	Screen [2]float64
	// Camera is the match camera of this tick, for the triggers that read its
	// height and zoom (CameraPos, CameraZoom, ScreenPos, the view edges). It
	// is a field of its own beside Screen: the screen edges are the camera's
	// view less the stage's margins, which only the caller can work out (the
	// stage's bounds clamp them), where the rest is the camera's own state.
	// The zero value gives none: see evaluator.Camera.
	Camera evaluator.Camera
	// ViewLimits is how far the edges of the camera's view can ever go, left and right, in the
	// common space (sys.cam.XMin and XMax, v1.0.0, camera.go:122-123: [Camera] boundleft and
	// boundright, half a view farther): a projectile that flies on past one by its
	// projstagebound is over. Left not below Right means unset: Bounds stands in, which is wider
	// on most stages.
	ViewLimits [2]float64
	// HomeSide is sys.home, the side IsHomeTeam is true for: 0 is P1's, 1 is P2's, which most
	// of Ikemen GO's modes have (main.lua:2145); versus, training and watch have 0. See
	// docs/home-side.md for the side of each mode.
	HomeSide int
	// MatchNo is the match's number in its run, from 1, that the trigger MatchNo reads; 0 is the first too.
	MatchNo int
	// MatchInfo is what the match tells every fighter: the stage's edges (left not below right means unset: Bounds
	// stands in), its time, the decisive round, and in TimeTotal the fight time of the matches before in the run. A
	// round runner adds its own times.
	MatchInfo evaluator.MatchInfo
	// FollowCamera, when set, is called once the fighters have moved and
	// pushed each other, and returns the screen edges to clamp them with. Ikemen
	// GO moves its camera there and clamps with the new edges (system.go:
	// 2958-2972); Screen, fixed before the tick, is the camera of the tick
	// before and is still what the fighters' own triggers read. Without it
	// Screen clamps too. The targets are what the fighters give the camera.
	FollowCamera func(targets [match.MaxPlayers]CameraTarget) [2]float64
	// Gravity is not read any more: each fighter falls by its own
	// movement.yaccel (Ikemen GO char.go:9963-9965). Kept so callers built
	// against earlier versions still compile.
	Gravity     float64
	Tick        int
	ComboWindow int
	// Frames is how many frames the tick takes, several in the slow motion of a KO; 0 reads as
	// 1. The runners set it (RoundRunner.Frames gives it once the tick is played).
	Frames int
	// Shown is how much of the tick's movement each of its frames shows, 1 on the last one
	// (round.Pacer.Shown); nil when every frame shows it all. The camera moves on every
	// frame: FollowCamera is called once for each.
	Shown []float32
	// Round is where the round is (round.Clock); nil is the fight itself,
	// RoundState 2. The round timer counts and the outcome is decided only
	// in RoundState 2.
	Round *RoundProgress
}

// RoundProgress is the round's state for a tick: Ikemen GO's RoundState
// (0 to 4) and, once decided, its result.
type RoundProgress struct {
	// Start is the match's ticks before the round (TickConfig.Tick counts the match's), for RoundTime.
	Start     int
	State     int
	Result    round.RoundResult
	MatchOver bool
	// Wins are the rounds each side has won in the match, this one from over.hittime after its decision
	// on, as MatchOver.
	Wins [2]int
	// ConsecutiveWins are RoundRunner.ConsecutiveWins.
	ConsecutiveWins [2]int
	// Perfect is whether every member of the winning team was at full life
	// when the round was decided (system.go:3555-3564), for WinPerfect.
	Perfect bool
	// Clutch, Special and Hyper are what WinClutch, WinSpecial and WinHyper read: a win with no more
	// than the clutch threshold of life left, by a special, by a hyper (v1.0.0, system.go:3510-3630).
	Clutch, Special, Hyper bool
	// TimerMax is the round's timer at its start, in ticks, for the
	// TimeElapsed and TimeRemaining triggers; 0 reads as an untimed round.
	TimerMax int
	// InputWait is set while the players' keys do nothing: once the time is over, and from over.waittime
	// after the decision to the poses (inputWait, v1.0.0, char.go:9297-9310).
	InputWait bool
	// NoDamage is set while the fighters still alive cannot lose life
	// (roundNoDamage, system.go:1887-1889), the clock's NoDamage.
	NoDamage bool
	// Ended is over.hittime having passed since the decision, the clock's Ended.
	Ended bool
	// CountsTime is set on the step that takes the clock out of the fight after
	// a KO: it still counts on the round timer (system.go:3377), though it
	// decides nothing more.
	CountsTime bool
	// TimeHeld is set while neither the round timer nor the fight time counts: after a tick played under a
	// pause, or with TimerFreeze (v1.0.0, system.go:3318-3322).
	TimeHeld bool
	// DialogueHeld is set while a character dialogue holds the round: nothing of the
	// round clock moves, so neither the timer nor the decision (stepRoundState does
	// not run, system.go:3333-3336).
	DialogueHeld bool
}

// Tick advances a full simulation tick for both fighters -- the one
// function tying every prior engine package into a usable match loop: for
// each fighter, input recognition, state execution (.cns or .zss, whichever
// format defines the state), and
// current-animation-frame resolution; then, once for the pair, hit
// detection; then, per fighter whose state's HitDef triggered this tick,
// damage/combo resolution; then, per fighter, physics; then a round-outcome
// check. This is the function the WASM entrypoint (cmd/wasm) exposes for a
// `game` app to drive a match one tick at a time -- see this item's
// own ADR for the scope this function deliberately does and does not cover.
//
// programs is read-only character data, loaded once per fighter outside
// the simulation loop. runtimes is each fighter's evolving state as of the
// start of this tick (see FighterRuntime); inputs is this tick's raw
// device input per fighter. cfg carries this tick's simulation constants
// and current tick number -- see TickConfig.
//
// Returns a descriptive error, never a panic, if either fighter's current
// state is not present in its own loaded FighterProgram, or if physics
// rejects the given stage boundaries.
func Tick(
	state match.MatchState,
	programs [2]FighterProgram,
	runtimes [2]FighterRuntime,
	inputs [2]input.TickInput,
	cfg TickConfig,
) (TickResult, error) {
	// The two fighters are slots 0 and 1 of the per-tick core.
	slotPrograms, slotRuntimes := &tickWork.programs, &tickWork.runtimes
	defer tickWork.empty()
	var slotInputs [match.MaxPlayers]input.TickInput
	for i := range programs {
		slotPrograms[i], slotRuntimes[i], slotInputs[i] = programs[i], runtimes[i], inputs[i]
	}
	out, err := tickSlots(teamStateOf(state), slotPrograms, slotRuntimes, &slotInputs, cfg)
	if err != nil {
		return TickResult{}, err
	}
	result := TickResult{State: matchStateOf(out.State), FightTime: out.FightTime, paused: out.Paused}
	if out.Fighting {
		teams := teamStateWithLives(result.State, slotRuntimes[:])
		result.Round = withoutTimeout(round.CheckTeamOutcome(&teams), out.Untimed)
	}
	for i := range result.Fighters {
		rt := &slotRuntimes[i]
		result.Fighters[i] = *rt
		result.Sounds[i] = out.Sounds[i]
		result.Events[i] = rt.Context.Events
		result.Projectiles[i] = rt.Projectiles
		result.Helpers[i] = rt.Helpers
		result.Explods[i] = rt.Explods
		result.Warnings[i] = out.Warnings[i]
		result.Unsupported[i] = nilIfEmpty(rt.Unsupported)
		result.SkippedCalls[i] = nilIfEmpty(rt.SkippedCalls)
	}
	return result, nil
}

// tickWork is what a tick works on, kept from one to the next and empty in between.
// Expressions are functions the compiler cannot see through: whatever is reached with
// a Context would be made on the heap at every tick if it were local to it, 75 KB for
// the runtimes alone. Unsynchronized: the simulation is single-threaded.
var tickWork tickMemory

type tickMemory struct {
	// programs and runtimes are Tick's; a team match has its own.
	programs  [match.MaxPlayers]FighterProgram
	runtimes  [match.MaxPlayers]FighterRuntime
	state     match.TeamState
	frames    [match.MaxPlayers]air.Frame
	hitSounds [match.MaxPlayers][]evaluator.SoundEvent
	// projectile is a fighter as seen where its projectile stands, one projectile at a time.
	projectile evaluator.Context
	// players are the links of a team match to each player, shared by every fighter (Context.Players).
	players [match.MaxPlayers]*evaluator.Context
	// liveBuf and actorsBuf hold the slots on the field and the players and helpers of the run order.
	liveBuf   [match.MaxPlayers]int
	actorsBuf [24]actor
	// phase is the hit phase of the tick: what its methods do with it would put a run on the heap.
	phase hitPhase
	// helperLists are the lists of helpers (Context.Helpers) a tick begins with, one for each player.
	helperLists [match.MaxPlayers][evaluator.HelperMax]*evaluator.Context
}

// empty lets go of all it holds, a match that is over among it: only the two slots of
// Tick are written, and 75 KB of the others would be cleared for nothing.
func (m *tickMemory) empty() {
	clear(m.programs[:2])
	clear(m.runtimes[:2])
	m.emptyTick()
}

// emptyTick is empty for what tickSlots uses.
func (m *tickMemory) emptyTick() {
	m.state = match.TeamState{}
	m.frames = [match.MaxPlayers]air.Frame{}
	m.hitSounds = [match.MaxPlayers][]evaluator.SoundEvent{}
	m.players = [match.MaxPlayers]*evaluator.Context{}
	m.helperLists = [match.MaxPlayers][evaluator.HelperMax]*evaluator.Context{}
	clearContext(&m.projectile)
	m.liveBuf = [match.MaxPlayers]int{}
	m.actorsBuf = [24]actor{}
	m.phase = hitPhase{}
}

// withoutTimeout is result, or no result when the round is untimed and result
// is a timeout: an untimed round does not end on time.
func withoutTimeout(result round.RoundResult, untimed bool) round.RoundResult {
	if untimed && (result.Outcome == round.OutcomeTimeout || result.Outcome == round.OutcomeTimeoutDraw) {
		return round.RoundResult{}
	}
	return result
}

// slotsTick is what tickSlots reports besides the runtimes it updates in
// place: the match state, each slot's sounds and warnings of the tick, and
// whether the tick was one the round can be decided in.
type slotsTick struct {
	State    match.TeamState
	Sounds   [match.MaxPlayers][]evaluator.SoundEvent
	Warnings [match.MaxPlayers][]string
	// Fighting is a tick of the fight (RoundState 2), the only one that
	// decides the round; Untimed one where the round timer did not count.
	Fighting, Untimed bool
	// FightTime is a tick that counts as fight time: the fight, or the tick a KO
	// takes the clock out of it (system.go:3377), unless the time is held. It does
	// not depend on the round timer, an untimed round has fight time as well.
	FightTime bool
	// Paused is a tick a pause or a super pause ran in.
	Paused bool
}

// clearContext empties a Context that is kept, so that it holds nothing of a match.
func clearContext(ctx *evaluator.Context) { *ctx = evaluator.Context{} }

// nilIfEmpty returns names, or nil when it is empty, so a side with nothing
// to report reads as nil though its buffer is kept.
func nilIfEmpty(names []string) []string {
	if len(names) == 0 {
		return nil
	}
	return names
}

// tickRun is what the steps of a tick share (decision 083): the match state, the programs, the
// fighters, the inputs, the ones on the field, the run order and the pause. It is a local of
// tickSlots, never kept: a tick that stored it in tickWork would put on the heap what the
// TickConfig it holds points to (hits.go, comboClock). Each step is a method of it, run in the
// order of tickSlots. live and actors are slices of the fixed arrays beside them, so that a tick
// allocates nothing for them.
type tickRun struct {
	state    *match.TeamState
	programs *[match.MaxPlayers]FighterProgram
	runtimes *[match.MaxPlayers]FighterRuntime
	// inputs are the keys the players gave, a copy (a pointer to the caller's would be one more the tick
	// puts on the heap): the keys of a computer are jammed in it.
	inputs [match.MaxPlayers]input.TickInput
	// cfg is the tick's own copy of its configuration: fixScreen gives the match information
	// the stage edges a caller left empty.
	cfg TickConfig
	// frames and hitSounds are tickMemory's.
	frames    *[match.MaxPlayers]air.Frame
	hitSounds *[match.MaxPlayers][]evaluator.SoundEvent

	// live and actors are slices of tickMemory's liveBuf and actorsBuf: a slice of an array of the run itself
	// would put it on the heap. A helper made in the tick is added to actors.
	live   []int
	actors []actor

	screen [2]float64
	// followedScreen are the edges of the screen as the camera follows the fighters through the frames
	// of a slow motion: they start as cfg.Screen, pushAndFollow moves them, and the push and moveCamera read them.
	followedScreen [2]float64
	given          [match.MaxPlayers]powerGiven
	// keys are the inputs the fighters themselves act on.
	keys  [match.MaxPlayers]input.TickInput
	pause pauseKind

	outs [match.MaxPlayers]fighterTickOutput
	// p2 is the P2 of each player as its turn began, which collectFrames reads for a player; a helper has its own, live.
	p2      [match.MaxPlayers]int
	helpers [match.MaxPlayers]helperTick

	departedPausing []departedHelper
	targets         [match.MaxPlayers]CameraTarget
}

// tickSlots is the per-tick core: it advances the fighters of the slots
// state.Present holds (slot i is player number i+1, side match.SideOfSlot(i))
// by one tick, in run order, with the runtimes updated in place.
// Tick runs it for two slots.
//
// A tick is the list of its seven steps, in the order v1.0.0 runs them (system.go:2660-2921,
// decision 083), each one in the file of its name.
func tickSlots(
	start match.TeamState,
	programs *[match.MaxPlayers]FighterProgram,
	runtimes *[match.MaxPlayers]FighterRuntime,
	inputs *[match.MaxPlayers]input.TickInput,
	cfg TickConfig,
) (slotsTick, error) {
	if err := physics.CheckBounds(cfg.Bounds); err != nil {
		return slotsTick{}, fmt.Errorf("engine: Tick: %w", err)
	}
	state := &tickWork.state
	*state = start
	defer tickWork.emptyTick()
	defer unlinkFighters(runtimes)
	run := tickRun{state: state, programs: programs, runtimes: runtimes, inputs: *inputs, cfg: cfg, frames: &tickWork.frames, hitSounds: &tickWork.hitSounds}
	// Ikemen GO runs the fighters one after the other (char.go:14066-14090),
	// each acting then moving (actionRun, char.go:12583): the first sees the
	// second as the previous tick left it, the second sees the first after
	// its controllers and its movement; collision detection comes after both
	// (system.go:2734). See decisions 027 and 029.
	run.start()
	run.commands()
	run.prepare()
	if err := run.turns(); err != nil {
		return slotsTick{}, err
	}
	run.afterTurns()
	if err := run.hits(); err != nil {
		return slotsTick{}, err
	}
	return run.end(), nil
}
