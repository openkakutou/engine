package input

import (
	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/engine/v2/match"
	"math"
	"slices"
	"strings"
)

// TickInput is one simulation tick's raw device input: which of the four
// directions are currently held, and which named buttons are currently
// held. It is deliberately not facing-relative -- Left/Right are the raw
// physical directions a host/game-mode input source would report (a
// keyboard key, a gamepad D-pad) -- Step resolves them against the
// fighter's current facing internally, since .cmd command strings are
// themselves authored relative to facing (F/B), not absolute left/right.
// See .vibe/decisions/005-tickinput-is-raw-left-right-not-facing-relative.md.
//
// Its zero value (nothing held) is valid and usable.
type TickInput struct {
	Up    bool `json:"up"`
	Down  bool `json:"down"`
	Left  bool `json:"left"`
	Right bool `json:"right"`
	// Buttons is the set of currently-held button names (e.g. "a", "b"),
	// matching character/cmd.Command.Input's own lowercase button tokens.
	// A nil map reads every button as not held.
	Buttons map[string]bool `json:"buttons"`
}

// resolve converts a raw TickInput into the facing-relative directionSet a
// parsed step is matched against, given the fighter's current facing.
func (in TickInput) resolve(facing match.Facing) directionSet {
	forward, back := in.Right, in.Left
	if facing == match.FacingLeft {
		forward, back = in.Left, in.Right
	}
	// A raw dpad/keyboard can report both directions on the same axis at
	// once (e.g. two opposing keys held together); that cancels out to
	// neutral on that axis rather than producing a nonsensical direction,
	// the same way a real analog stick can't physically be in two places.
	return directionSet{
		up:      in.Up && !in.Down,
		down:    in.Down && !in.Up,
		back:    back && !forward,
		forward: forward && !back,
	}
}

// commandProgress is one command's evolving recognition state, carried
// across ticks by the caller inside State -- this package holds no hidden
// state of its own, the same statelessness convention engine/statemachine
// already follows for evaluator.Context.
type commandProgress struct {
	// startTick is the tick at which the command's step 0 last matched --
	// the reference point the recognition window (Time) is measured from.
	startTick int
	// matchedTick is the tick at which the full sequence last completed;
	// -1 means it has never completed (or its buffer window has nothing
	// left to report -- State never needs to distinguish the two, since
	// both read as "not currently active").
	matchedTick int
	// bufferLeft is the ticks the command stays recognized, from the tick it
	// completed (Command.curbuftime, input.go:2557-2559, 2707).
	bufferLeft int
}

// attempt is one completed step of one command, still waiting for the step
// after it (Ikemen GO's Command.completed and stepTimers, input.go:2096-2099).
// Steps complete independently: a step 0 that matches again while the attempt
// is at step 2 starts another one at step 1 and leaves the first running.
type attempt struct {
	cmd, step, doneAt int
}

// State is a command matcher's evolving per-command progress, threaded
// across ticks by the caller the same way evaluator.Context is threaded
// through statemachine.Step calls. Its zero value is valid and usable:
// every command starts with no progress and no recognized match.
type State struct {
	// progress is each command's, by its position in the command file:
	// commands sharing a name are alternatives, each with its own progress
	// (Ikemen GO keeps one Command per [Command] block, input.go).
	progress []commandProgress
	// attempts are the completed steps of every command, ordered by command. Neither list is
	// ever written again: a Step that changes nothing in one hands it on, and a saved State
	// replays the same.
	attempts []attempt
	// compiled are the commands of the file the State is stepped with, resolved at
	// its first tick and never written again; file tells it from another one.
	compiled []*compiledCommand
	file     *cmd.Command
	// blanks are the commands without keys an AssertCommand keeps recognized: see AssertedBlank.
	blanks []blankBuffer
	// buffered is set while some command is recognized or is still so by its buffer
	// time.
	buffered bool
	// buf is the input buffer: how long each direction and button has been
	// held or released, this tick's and the previous tick's, to tell a press
	// from a hold, and to measure a release and a charge.
	buf buffers
}

// Emptied is the State with nothing held, begun nor recognized: a key still held is pressed anew at the next tick
// (BufReset, v1.0.0, input.go:2911-2920).
func (s State) Emptied() State { return State{compiled: s.compiled, file: s.file} }

// Step advances every command defined in cmds by one simulation tick,
// given tick (the current simulation tick number, expected to increase by
// exactly 1 between successive calls for the same logical stream of
// input), the fighter's current facing (to resolve in's raw Left/Right
// against the command strings' facing-relative F/B), and the raw input
// itself. It returns the updated State to pass into the next tick's call,
// and the set of command names currently recognized -- directly assignable
// to evaluator.Context.ActiveCommands, which the "Command" trigger already
// reads (see engine/evaluator).
//
// A command is recognized once its full step sequence has matched, in
// order, within its declared recognition window (Command.Time, falling
// back to CommandFile.Defaults.Time when zero) measured from the tick its
// first step last matched -- exceeding the window abandons the partial
// progress rather than leaving it pending forever. Once recognized, a
// command stays reported as active for its buffer window (Command.
// BufferTime, falling back to Defaults.BufferTime) after the completing
// tick, then stops. A tick that doesn't match a command's next expected
// step keeps its progress, as Ikemen GO's Command.Step drops it only when
// its time runs out (input.go:2566-2584), and tries the first step again, so
// one wrong input doesn't require fully replaying an otherwise-correct
// sequence. A step without "/" matches only on the tick its inputs become
// pressed; a "/" step matches while they are held (input.go:2621-2625); a
// "~" input matches on the tick it is released, and "~30" only when it had
// been held 30 ticks; a ">" step drops the progress when any other key is
// pressed or released on its tick (input.go:2661-2667). See
// .vibe/decisions/038.
func Step(state State, tick int, facing match.Facing, in TickInput, cmds cmd.CommandFile) (State, map[string]bool) {
	return StepWith(state, tick, facing, in, cmds, Rules{})
}

// defaultCommandTime is the recognition window of a command that names none,
// in a file that names none either (input.go:2731).
const defaultCommandTime = 15

// Rules are what the character and its state change in the matching of its
// commands.
type Rules struct {
	// ExtraBuffer is how many ticks longer a command that completes on this
	// tick stays recognized than its buffer time: the extratime of Ikemen GO's
	// CommandList.Step (char.go:13977-13986, input.go:2707), 1 in the hit pause
	// and 1 more for a character of a Mugen before 1.0.
	ExtraBuffer int
	// FreezeBuffer is set on a tick in the hit pause: the buffer of a command
	// completed earlier is not reduced (hpbuf, input.go:2557-2559).
	FreezeBuffer bool
	// Legacy is a character without an ikemenversion: the version is that of the character whose command file it is, whoever
	// steps the list and whichever states it runs (v1.0.0 decides it when the file is read, compiler.go:8333-8335). A command made only of
	// held keys ("/$B") is buffered for one tick whatever its buffer time says
	// (Command.ApplyBackwardCompatibility, input.go:2469-2525, called at
	// compiler.go:8764).
	// shortcut: its other quirk, a "/" spread to the whole step ("/x+y" read
	// "/x+/y"), is not applied.
	Legacy bool
	// AI is a command of a computer-controlled fighter (Step's ai, true for
	// c.controller < 0): its steps are dropped only by their own time, never
	// by the time of the whole command (input.go:2694-2696).
	// shortcut: the rule of input.go:2593-2606 (a computer's helper of a
	// Mugen character reads only the commands with a "/") is not done.
	AI bool
}

// StepWith is Step with the character's rules.
func StepWith(state State, tick int, facing match.Facing, in TickInput, cmds cmd.CommandFile, rules Rules) (State, map[string]bool) {
	var pressed [numButtons]bool
	for name, down := range in.Buttons {
		if i := buttonIndex(name); i >= 0 && down {
			pressed[i] = true
		}
	}
	buf := buffers{prev: state.buf.cur, cur: state.buf.cur.next(in.resolve(facing), pressed)}
	next, active := stepCommands(state, buf, tick, cmds, rules)
	if active == nil {
		active = map[string]bool{}
	}
	return next, active
}

// StepShared steps another list of the same player, which has one input buffer for all its lists (v1.0.0,
// compiler.go:8209-8214): the buffer of own, the State of the player's own list after this tick's StepWith, is
// taken as it is. The set of the commands recognized is nil, not an empty map made for the call, when there is none.
func StepShared(state, own State, tick int, cmds cmd.CommandFile, rules Rules) (State, map[string]bool) {
	return stepCommands(state, own.buf, tick, cmds, rules)
}

// stepCommands advances the commands of cmds by one tick, the keys of the tick being already in buf.
func stepCommands(state State, buf buffers, tick int, cmds cmd.CommandFile, rules Rules) (State, map[string]bool) {
	var next State
	next.compiled, next.file = compiledFor(&state, cmds.Commands)
	next.buf = buf
	var active map[string]bool
	next.blanks, active = stepBlanks(state.blanks, rules, active)
	next.buffered = len(next.blanks) > 0
	// No key touched for two ticks, no command begun nor buffered: nothing changes.
	if len(state.attempts) == 0 && !state.buffered && len(state.progress) == len(cmds.Commands) && next.buf.cur.quiet() && !beginsAlone(next.compiled) {
		next.progress, next.attempts = state.progress, state.attempts
		return next, active
	}
	// Worked on here, and kept only when they differ from the previous State's.
	var progressBuf [256]commandProgress
	progress := append(progressBuf[:0], make([]commandProgress, len(cmds.Commands))...)
	var attemptsBuf [32]attempt
	attempts := attemptsBuf[:0]

	known := len(state.progress) == len(cmds.Commands)
	var running []attempt
	if known {
		running = state.attempts
	}
	var scratch [16]attempt
	cursor := 0
	for i := range cmds.Commands {
		c := &cmds.Commands[i]
		first := cursor
		for cursor < len(running) && running[cursor].cmd == i {
			cursor++
		}
		progress[i] = commandProgress{matchedTick: -1}
		compiled := next.compiled[i]
		p := commandProgress{matchedTick: -1}
		if known {
			p = state.progress[i]
		}
		if len(compiled.steps) == 0 {
			// A command without keys counts its buffer time down before its steps are skipped (Command.Step, v1.0.0,
			// input.go:2449-2456): only an AssertCommand gives it one.
			p = countDownBlank(p, rules)
			progress[i] = p
			if p.bufferLeft > 0 {
				active = withActive(active, c.Name)
				next.buffered = true
			}
			continue
		}
		// Most commands on most ticks: nothing begun, nothing buffered, and this
		// tick's inputs do not begin it.
		idle := first == cursor && p.bufferLeft == 0 && p.matchedTick != tick
		if idle && !matches(compiled.steps[0], &next.buf) {
			progress[i] = p
			continue
		}

		recognitionWindow, bufferWindow := commandWindows(c, cmds.Defaults, compiled, rules)

		// A copy: the previous State's attempts stay untouched.
		done := append(scratch[:0], running[first:cursor]...)
		if p.bufferLeft > 0 && !rules.FreezeBuffer {
			p.bufferLeft--
		}
		p, done = advance(p, compiled, done, tick, recognitionWindow, rules.AI, &next.buf)

		if p.matchedTick == tick {
			p.bufferLeft = max(p.bufferLeft, max(bufferWindow, 1)+rules.ExtraBuffer)
		}
		progress[i] = p
		for _, a := range done {
			a.cmd = i
			attempts = append(attempts, a)
		}
		// Active while the buffer time left is above 0: it is set on the
		// completing tick and one is taken off before each later match, except
		// in the hit pause (input.go:2557-2559, 2707, 3070); buffer.time is at
		// least 1 (compiler.go:8745-8746).
		if p.bufferLeft > 0 {
			active = withActive(active, c.Name)
			next.buffered = true
		}
	}

	keepChanged(&next, state, progress, attempts, cmds.Commands, tick)
	return next, active
}

// countDownBlank is the progress of a command without keys a tick later: its buffer time left is one less, unless the buffer
// is frozen.
func countDownBlank(p commandProgress, rules Rules) commandProgress {
	if p.bufferLeft > 0 && !rules.FreezeBuffer {
		p.bufferLeft--
	}
	return p
}

// withActive is the set of the commands recognized with name in it, made when there was none.
func withActive(active map[string]bool, name string) map[string]bool {
	if active == nil {
		active = map[string]bool{}
	}
	active[name] = true
	return active
}

// keepChanged clears the attempts of the commands of the same name as one that completed, then gives next the progress
// and the attempts of the tick, those of state themselves when they are the same.
func keepChanged(next *State, state State, progress []commandProgress, attempts []attempt, commands []cmd.Command, tick int) {
	for i := range commands {
		if progress[i].matchedTick == tick {
			attempts = clearSameName(attempts, progress, commands, i, tick)
		}
	}
	next.attempts = state.attempts
	if !slices.Equal(attempts, state.attempts) {
		next.attempts = slices.Clone(attempts)
	}
	next.progress = state.progress
	if !slices.Equal(progress, state.progress) {
		next.progress = slices.Clone(progress)
	}
}

// commandWindows are the ticks a command's steps must be done within, and the ticks it stays active once complete.
func commandWindows(c *cmd.Command, defaults cmd.CommandDefaults, compiled *compiledCommand, rules Rules) (recognition, buffer int) {
	// A [Command] with no time in a file with no [Defaults] time reads 15,
	// Ikemen GO's default (input.go:2731). The step time is taken equal to the
	// window, as Ikemen GO defaults it (compiler.go:8739-8742), since
	// character/cmd does not carry "steptime": backlog item 098.
	// A "time = 0" written out (ZeroTime) makes a window of 0: the steps done are dropped
	// on the tick they are, so only a command of one step completes (maxtime 0: curtime
	// 0 < 0 is false, input.go:2698).
	recognition = c.Time
	if recognition == 0 && !c.ZeroTime {
		recognition = defaults.Time
		if recognition == 0 && !defaults.ZeroTime {
			recognition = defaultCommandTime
		}
	}
	recognition = max(recognition, 0)
	buffer = c.BufferTime
	if buffer == 0 && !c.ZeroBufferTime {
		buffer = defaults.BufferTime
	}
	if rules.Legacy && compiled.holdOnly() {
		buffer = 1
	}
	return recognition, buffer
}

// compiledFor is the commands resolved, kept from the tick before when the State
// was stepped with the same ones.
func compiledFor(state *State, commands []cmd.Command) ([]*compiledCommand, *cmd.Command) {
	if len(commands) == 0 {
		return nil, nil
	}
	file := &commands[0]
	if state.file == file && len(state.compiled) == len(commands) {
		return state.compiled, file
	}
	compiled := make([]*compiledCommand, len(commands))
	for i := range commands {
		compiled[i] = compileCached(commands[i].Input)
	}
	return compiled, file
}

// beginsAlone reports a command whose first step can match while no key has moved
// for two ticks: a held release ("/~D") does, and a step of no key.
func beginsAlone(commands []*compiledCommand) bool {
	for _, c := range commands {
		if c.beginsAlone {
			return true
		}
	}
	return false
}

// clearSameName drops the steps already done of the commands that share the
// name of command done, completed on this tick: CommandList.Step clears them
// with ClearName (input.go:2999-3016, 2980-2992), so a move written twice (x
// pressed, x released) comes out once. Their buffer time is kept. shortcut:
// every command shares its buffer, as the default "buffer.shared" says; the
// parameter itself (input.go:2750, compiler.go:8750) is not read, since
// character/cmd does not carry it.
func clearSameName(attempts []attempt, progress []commandProgress, commands []cmd.Command, done, tick int) []attempt {
	kept := attempts[:0]
	for _, a := range attempts {
		sameName := a.cmd != done && commands[a.cmd].Name == commands[done].Name
		if sameName && progress[a.cmd].matchedTick != tick {
			continue
		}
		kept = append(kept, a)
	}
	return kept
}

// advance runs one tick of a command (Ikemen GO Command.Step,
// input.go:2543-2700): done is its completed steps (its own copy, returned
// updated), window the recognition window and the longest a step waits for
// the next. A step is tried only when the one before it is completed, the
// last steps first, so one input never completes two steps -- except the
// steps that match together (compiledCommand.order).
func advance(p commandProgress, c *compiledCommand, done []attempt, tick, window int, ai bool, b *buffers) (commandProgress, []attempt) {
	// A window of 0 gives no step time either (maxsteptime follows maxtime and
	// a step time of 0 is no limit, input.go:2571).
	stepWindow := window
	if window == 0 {
		stepWindow = math.MaxInt
	}
	live := done[:0]
	for _, a := range done {
		if tick-a.doneAt <= stepWindow {
			live = append(live, a)
		}
	}
	done = live

	for _, i := range c.order {
		if i > 0 && !completed(done, i-1) {
			continue
		}
		matched := matches(c.steps[i], b)
		if i > 0 && c.steps[i].greater && !completed(done, i) && greaterFails(c.steps[i], b) {
			matched = false
			done = uncomplete(done, i-1)
		}
		if !matched {
			continue
		}
		if i > 0 {
			done = uncomplete(done, i-1)
		}
		done = complete(done, i, tick)
		if i == 0 {
			p.startTick = tick
		}
	}

	if completed(done, len(c.steps)-1) {
		p.matchedTick = tick
		return p, done[:0]
	}
	// A computer's commands ignore the overall time (input.go:2694-2696).
	if !ai && len(done) > 0 && tick-p.startTick >= window {
		return p, done[:0]
	}
	return p, done
}

func completed(done []attempt, step int) bool {
	for _, a := range done {
		if a.step == step {
			return true
		}
	}
	return false
}

// uncomplete removes step from done.
func uncomplete(done []attempt, step int) []attempt {
	for i, a := range done {
		if a.step == step {
			return append(done[:i], done[i+1:]...)
		}
	}
	return done
}

// complete marks step completed on tick, restarting its timer if it already
// was.
func complete(done []attempt, step, tick int) []attempt {
	for i := range done {
		if done[i].step == step {
			done[i].doneAt = tick
			return done
		}
	}
	return append(done, attempt{step: step, doneAt: tick})
}

// dirToButton reports whether next can match on the tick cur did (Ikemen GO
// IsDirToButton, input.go:2031-2070): next is not held, cur has no button and
// shares no direction with it, and next presses a button or cur is a
// direction release followed by something other than a direction release.
func dirToButton(cur, next step) bool {
	if next.hold || len(cur.buttons) > 0 {
		return false
	}
	if cur.hasDir && next.hasDir && (cur.namesDir(next.dirs) || slices.ContainsFunc(next.moreDirs, func(d step) bool { return cur.namesDir(d.dirs) })) {
		return false
	}
	for _, k := range next.buttons {
		if !k.tilde {
			return true
		}
	}
	if !cur.hasDir || !cur.dirTilde {
		return false
	}
	return len(next.buttons) > 0 || (next.hasDir && !next.dirTilde)
}

// matches reports whether this tick's input buffer satisfies s: each of its
// keys is pressed (counter at 1), held ("/", above 0) or released ("~"), and
// has the charge time it names (Ikemen GO Command.Step, input.go:2589-2660).
func matches(s step, b *buffers) bool {
	if s.hasDir {
		if !keyOn(s.hold, b.dirState(s)) {
			return false
		}
		if s.dirTilde && s.dirCharge > 1 && b.dirCharge(s) < s.dirCharge {
			return false
		}
	}
	for _, d := range s.moreDirs {
		d.hold = s.hold
		if !matches(d, b) {
			return false
		}
	}
	for _, k := range s.buttons {
		i := buttonIndex(k.name)
		if i < 0 {
			return false
		}
		if !keyOn(s.hold, b.buttonState(i, k.tilde)) {
			return false
		}
		if k.tilde && k.charge > 1 && b.buttonCharge(i) < k.charge {
			return false
		}
	}
	return true
}

// namesDir reports a step one of whose direction keys is d.
func (s step) namesDir(d directionSet) bool {
	return s.namesDirKey(d, false) || s.namesDirKey(d, true)
}

// namesDirKey is namesDir for a key pressed, or released with tilde.
func (s step) namesDirKey(d directionSet, tilde bool) bool {
	if s.hasDir && s.dirs == d && s.dirTilde == tilde {
		return true
	}
	for _, more := range s.moreDirs {
		if more.dirs == d && more.dirTilde == tilde {
			return true
		}
	}
	return false
}

// keyOn reports a key's state satisfying its step: above 0 for a held step,
// exactly 1 otherwise (input.go:2621-2625).
func keyOn(hold bool, state int32) bool {
	if hold {
		return state > 0
	}
	return state == 1
}

// strictDirections are the directions a ">" step looks at, none of them with
// another held (input.go:1894-1920): the left and right ones belong to
// commands this package does not parse.
var strictDirections = [...]directionSet{
	{up: true}, {down: true},
	{back: true}, {forward: true},
	{up: true, forward: true}, {up: true, back: true},
	{down: true, forward: true}, {down: true, back: true},
}

// greaterFails reports whether a key was pressed or released on this tick
// that the ">" step s does not name (Ikemen GO GreaterCheckFail,
// input.go:1868-1930): a press must be one of s's pressed keys, a release one
// of its "~" keys.
func greaterFails(s step, b *buffers) bool {
	for _, d := range strictDirections {
		if b.cur.strictHold(d) == 1 && !s.namesDirKey(d, false) {
			return true
		}
		if b.releaseStrict(d) == 1 && !s.namesDirKey(d, true) {
			return true
		}
	}
	for i := 0; i < numButtons; i++ {
		pressedByStep, releasedByStep := false, false
		for _, k := range s.buttons {
			if buttonIndex(k.name) != i {
				continue
			}
			pressedByStep = pressedByStep || !k.tilde
			releasedByStep = releasedByStep || k.tilde
		}
		if b.buttonState(i, false) == 1 && !pressedByStep {
			return true
		}
		if b.buttonState(i, true) == 1 && !releasedByStep {
			return true
		}
	}
	return false
}

// UpPressed tells whether up became held on the tick this State was stepped
// for: Ikemen GO's Buffer.Ub == 1 (input.go:697-760), which its air jump reads
// (char.go:12313).
func (s State) UpPressed() bool {
	return s.buf.cur.dirs[dirUp] == 1
}

// BackHeld tells whether back was held on the tick this State was stepped for.
func (s State) BackHeld() bool { return s.buf.cur.dirs[dirBack] > 0 }

// HeldTimes writes, for each key of keys, the ticks it has been held on the tick this State was stepped for, or minus
// those it has not: U, D, B and F are the directions, the small letters the buttons.
func (s State) HeldTimes(keys string, times []int32) {
	for i := range times {
		if direction := strings.IndexByte("UDBF", keys[i]); direction >= 0 {
			times[i] = s.buf.cur.dirs[direction]
			continue
		}
		times[i] = s.buf.cur.buttons[strings.IndexByte(buttonLetters, keys[i])]
	}
}

// AnyKeyPressed tells whether any direction or button but the menu one (m)
// became held on the tick this State was stepped for, as the fast recovery
// from lying down reads it (char.go:13231-13239).
func (s State) AnyKeyPressed() bool {
	for _, n := range s.buf.cur.dirs {
		if n == 1 {
			return true
		}
	}
	for i, n := range s.buf.cur.buttons {
		if n == 1 && buttonLetters[i] != 'm' {
			return true
		}
	}
	return false
}

// Directions are the directions a fighter holds, relative to its facing.
type Directions struct {
	Up, Down, Forward, Back bool
}

// Directions resolves in's raw directions against facing, opposing ones
// cancelling out as for command matching.
func (in TickInput) Directions(facing match.Facing) Directions {
	d := in.resolve(facing)
	return Directions{Up: d.up, Down: d.down, Forward: d.forward, Back: d.back}
}
