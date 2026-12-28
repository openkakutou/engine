package differential

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/openkakutou/character"
	"github.com/openkakutou/engine/v2/input"
)

// BuildOptions says what to build matches of a character with.
type BuildOptions struct {
	// Dir is the store, Name what the names of the matches begin with.
	Dir, Name string
	// P1 is the character, P2 the one its moves are made on.
	P1, P2       string
	ReferenceDir string
	Seed         int32
	// Matches and Ticks are the most matches to make and the length of each.
	Matches, Ticks int
}

const (
	// builtLife is the life of both: enough for a whole match of attacks.
	builtLife = 20000
	// lowLife is the life of P1 in the part of the search for the moves of a fighter about to lose, in
	// hundredths of its own.
	lowLife = 15
	// longestCommand is the most ticks a command may take: longer ones are the names
	// some characters give to what only the computer does.
	longestCommand = 120
)

// tried is an attempt and what it showed when it was made alone.
type tried struct {
	attempt
	shows []showing
	// states are the states it goes through, attacks or not.
	states map[int]bool
	ticks  int
	// damage is the life it took.
	damage int
	// fails counts the matches in which it showed nothing new.
	fails int
	// needsLowLife is one that was made with little life.
	needsLowLife bool
	// changes is that it left the variables of the character changed.
	changes bool
}

// builder makes the matches of one character.
type builder struct {
	options BuildOptions
	match   Match
	players [2]loaded
	moves   Moves
	log     io.Writer

	// commands are the inputs of the .cmd by name, those that can be given; inputs all of them once.
	commands map[string][]string
	inputs   []string

	tried []tried
	done  map[showing]bool
}

// BuildMatches writes matches that show the moves of a character: it gives each command of its .cmd
// on the engine, from several distances and stances, keeps what enters an attack or touches in a new
// way, and strings the attempts into scripts. It returns the folders written.
func BuildMatches(options BuildOptions, log io.Writer) ([]string, error) {
	b := &builder{options: options, log: log, done: map[showing]bool{}}
	err := b.load()
	if err != nil {
		return nil, err
	}
	err = b.search()
	if err != nil {
		return nil, err
	}
	b.listMissing()
	return b.write()
}

func (b *builder) load() error {
	b.match = Match{
		P1: b.options.P1, P2: b.options.P2, Stage: "stages/stage0.def", Seed: b.options.Seed,
		P1X: -70, P2X: 70, LeftBound: -1000, RightBound: 1000, Collection: CollectionDir(),
		P1LifeMax: builtLife, P2LifeMax: builtLife,
		Timings: Timings{StartWaitTime: 30, CtrlTime: 50, OverTime: 300},
	}
	var err error
	b.players, err = loadPlayers(b.match, b.options.ReferenceDir)
	if err != nil {
		return err
	}
	path, err := b.match.characterPath(b.options.P1, b.options.ReferenceDir)
	if err != nil {
		return err
	}
	ch, err := character.Load(path)
	if err != nil {
		return err
	}
	b.moves = movesOf(ch, b.players[0].program)
	b.commands = map[string][]string{}
	for _, command := range b.players[0].program.Commands.Commands {
		ticks := len(input.Perform(command.Input))
		if !b.moves.commands[command.Name] || ticks == 0 || ticks > longestCommand || slices.Contains(b.commands[command.Name], command.Input) {
			continue
		}
		b.commands[command.Name] = append(b.commands[command.Name], command.Input)
		if !slices.Contains(b.inputs, command.Input) && hasButtonOrMotion(command.Input) {
			b.inputs = append(b.inputs, command.Input)
		}
	}
	return nil
}

// hasButtonOrMotion leaves out the single directions a .cmd names ("/$F", "$D").
func hasButtonOrMotion(commandInput string) bool {
	return strings.ContainsAny(commandInput, "abcxyz,")
}

// begin is a match of these settings, played until the fighters can act.
func (b *builder) begin(settings Match) (*rehearsal, error) {
	duel, err := newDuel(settings, b.players)
	if err != nil {
		return nil, err
	}
	r := &rehearsal{duel: duel, moves: &b.moves, seen: map[showing]bool{}, states: map[int]bool{}}
	const longestIntro = 1500
	err = r.settle(longestIntro)
	if err != nil {
		return nil, fmt.Errorf("%s: the fight does not start: %w", b.options.P1, err)
	}
	return r, nil
}

// place is where attempts are made from: a match brought to a distance.
type place struct {
	*rehearsal
	distance float64
	before   *attempt
	lowLife  bool
}

const (
	near = 20
	far  = 110
	jump = 70
)

// search tries the commands, then goes further from what it found: other opponents, the moves
// that follow a move, those of a mode and those of a fighter about to lose.
func (b *builder) search() error {
	settings := b.match
	settings.MaxPower = true
	start, err := b.begin(settings)
	if err != nil {
		return err
	}
	places, err := b.placesFrom(start, nil, false)
	if err != nil {
		return err
	}
	for _, input := range b.inputs {
		b.tryEverywhere(places, input)
	}
	b.report("commands alone")
	b.tryWithDirections(places)
	b.report("commands with directions, or during a guard")
	b.followMoves(places)
	b.report("moves that follow a move")
	b.tryModes(start, places)
	b.report("modes")
	settings.P1Life = builtLife * lowLife / 100
	weak, err := b.begin(settings)
	if err != nil {
		return err
	}
	weakPlaces, err := b.placesFrom(weak, nil, true)
	if err != nil {
		return err
	}
	b.tryMissing(weakPlaces)
	b.report("little life")
	b.tryOpponents(places)
	b.report("other opponents")
	return nil
}

func (b *builder) placesFrom(start *rehearsal, before *attempt, lowLife bool) ([]place, error) {
	var places []place
	for _, distance := range []float64{near, jump, far} {
		r := start.copyOf()
		if before != nil {
			err := r.make(*before)
			if err != nil {
				return nil, err
			}
		}
		err := errors.Join(r.settle(300), r.approach(distance))
		if err != nil {
			return nil, err
		}
		places = append(places, place{rehearsal: r, distance: distance, before: before, lowLife: lowLife})
	}
	return places, nil
}

// try makes an attempt from a place and keeps it when it shows something of an attack.
func (b *builder) try(from place, a attempt) *tried {
	return b.tryFor(0, from, a)
}

// tryFor is try for one attack: an attempt that does not enter it is not kept.
func (b *builder) tryFor(wanted int, from place, a attempt) *tried {
	a.distance, a.before = from.distance, from.before
	r := from.copyOf()
	r.script, r.wanted = nil, wanted
	vars, life := r.context(0).Vars, r.context(1).Health
	err := r.perform(a)
	misses := wanted != 0 && !r.seen[showing{wanted, showsEntered}]
	if err != nil || len(r.seen) == 0 || misses {
		return nil
	}
	one := tried{attempt: a, ticks: len(r.script), states: r.states, damage: life - r.context(1).Health, needsLowLife: from.lowLife, shows: slices.Collect(maps.Keys(r.seen)), changes: r.context(0).Vars != vars}
	b.tried = append(b.tried, one)
	return &one
}

// tryEverywhere gives a command standing near and far, crouching and in the air.
func (b *builder) tryEverywhere(places []place, commandInput string) {
	atNear, atJump, atFar := places[0], places[1], places[2]
	alone := []link{{command: commandInput}}
	b.try(atNear, attempt{links: alone})
	b.try(atFar, attempt{links: alone})
	b.try(atNear, attempt{links: alone, stance: stanceCrouches})
	b.try(atJump, attempt{links: alone, stance: stanceRises})
	b.try(atJump, attempt{links: alone, stance: stanceFalls})
	isButton := !strings.Contains(commandInput, ",")
	if isButton {
		b.try(atNear, attempt{links: []link{{command: commandInput, with: "F"}}})
		b.try(atNear, attempt{links: []link{{command: commandInput, with: "B"}}})
	}
}

// entered are the attacks some attempt enters.
func (b *builder) entered() map[int]bool {
	entered := map[int]bool{}
	for _, one := range b.tried {
		for _, shown := range one.shows {
			entered[shown.state] = true
		}
	}
	return entered
}

// missing are the attacks the player's controllers lead to and no attempt enters.
func (b *builder) missing() []int {
	entered := b.entered()
	return slices.DeleteFunc(slices.Clone(b.moves.Attacks), func(state int) bool {
		return entered[state] || b.moves.Access[state] != AccessPlayer
	})
}

// passedIn are the states of a range that some attempt goes through.
func (b *builder) passedIn(during stateRange) []int {
	passed := map[int]bool{}
	for _, one := range b.tried {
		for state := range one.states {
			if state >= during.first && state <= during.last {
				passed[state] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(passed))
}

// shortestTo is the shortest attempt that goes through a state.
func (b *builder) shortestTo(state int) *tried {
	var best *tried
	for i := range b.tried {
		one := &b.tried[i]
		if one.states[state] && (best == nil || one.ticks < best.ticks) {
			best = one
		}
	}
	return best
}

func placeOf(places []place, one *tried) (place, bool) {
	i := slices.IndexFunc(places, func(p place) bool {
		return p.distance == one.distance && p.before == one.before && p.lowLife == one.needsLowLife
	})
	if i < 0 {
		return place{}, false
	}
	return places[i], true
}

// followMoves gives, after the moves found, the commands that the missing ones ask for during them.
func (b *builder) followMoves(places []place) {
	const depth = 3
	for range depth {
		found := false
		for _, state := range b.missing() {
			left := followTries
			for _, way := range b.moves.leads[state] {
				if b.follow(places, state, way, &left) {
					found = true
					break
				}
			}
		}
		if !found {
			return
		}
	}
}

// followTries is how many attempts are made for each attack that follows another.
const followTries = 90

// follow tries one way into a state that another state opens; left counts the attempts down.
func (b *builder) follow(places []place, state int, way lead, left *int) bool {
	var passed []int
	for _, during := range way.during {
		passed = append(passed, b.passedIn(during)...)
	}
	for _, number := range passed {
		first := b.shortestTo(number)
		from, known := placeOf(places, first)
		if !known {
			continue
		}
		for _, commandInput := range b.inputsOf(way) {
			for _, delay := range []int{0, 5, 10, 16, 24, 34, 46} {
				if *left == 0 {
					return false
				}
				*left--
				next := link{command: commandInput, delay: delay, with: b.heldWith(way)}
				links := append(slices.Clone(first.links), next)
				one := b.tryFor(state, from, attempt{stance: first.stance, opponent: first.opponent, links: links})
				if one != nil {
					return true
				}
			}
		}
	}
	return false
}

// tryModes makes the moves that change the character's variables without touching, then the
// commands of what is still missing.
func (b *builder) tryModes(start *rehearsal, places []place) {
	const mostModes = 6
	var modes []attempt
	seen := map[int]bool{}
	for _, one := range b.tried {
		touches := slices.ContainsFunc(one.shows, func(s showing) bool { return s.how != showsEntered })
		last := one.shows[0].state
		if one.changes && !touches && last >= 1000 && !seen[last] && len(modes) < mostModes {
			seen[last] = true
			modes = append(modes, one.attempt)
		}
	}
	for i := range modes {
		if len(b.missing()) == 0 {
			return
		}
		inMode, err := b.placesFrom(start, &modes[i], false)
		if err != nil {
			continue
		}
		b.tryMissing(inMode)
	}
}

// inputsOf are what to give for a way: the buttons it asks for together, then each of its commands
// but the directions held (heldWith).
func (b *builder) inputsOf(way lead) []string {
	var inputs []string
	together := b.buttonsTogether(way)
	if together != "" {
		inputs = append(inputs, together)
	}
	for _, name := range way.commands {
		for _, commandInput := range b.commands[name] {
			if hasButtonOrMotion(commandInput) && !slices.Contains(inputs, commandInput) {
				inputs = append(inputs, commandInput)
			}
		}
	}
	return inputs
}

// buttonsTogether is the buttons of a way that asks for several ("y" and "b") as one input, "y+b"; ""
// for one that does not.
func (b *builder) buttonsTogether(way lead) string {
	var buttons []string
	for _, name := range way.commands {
		for _, commandInput := range b.commands[name] {
			isButton := len(commandInput) == 1 && hasButtonOrMotion(commandInput)
			if isButton && !slices.Contains(buttons, commandInput) {
				buttons = append(buttons, commandInput)
			}
		}
	}
	if len(buttons) < 2 {
		return ""
	}
	return strings.Join(buttons, "+")
}

// heldWith are the directions a way asks for next to its command ("holddown" and "x"), forward
// rather than back when it takes either.
func (b *builder) heldWith(way lead) string {
	held := ""
	for _, direction := range []string{"D", "U", "F", "B"} {
		asked := slices.ContainsFunc(way.commands, func(name string) bool {
			return slices.ContainsFunc(b.commands[name], func(commandInput string) bool {
				return !hasButtonOrMotion(commandInput) && strings.Contains(commandInput, direction)
			})
		})
		opposite := (direction == "U" && strings.Contains(held, "D")) || (direction == "B" && strings.Contains(held, "F"))
		if asked && !opposite {
			held += direction
		}
	}
	return held
}

// tryWithDirections gives the commands of what is missing with the directions asked for next to
// them, and during a guard those that are asked for there.
func (b *builder) tryWithDirections(places []place) {
	atNear, atJump := places[0], places[1]
	for _, state := range b.missing() {
		for _, way := range b.moves.leads[state] {
			with := b.heldWith(way)
			duringGuard := slices.ContainsFunc(way.during, func(s stateRange) bool { return s.first <= lastGuardHitState && s.last >= firstGuardHitState })
			if with == "" && !duringGuard && b.buttonsTogether(way) == "" {
				continue
			}
			for _, commandInput := range b.inputsOf(way) {
				links := []link{{command: commandInput, with: with}}
				if duringGuard {
					b.tryFor(state, atNear, attempt{links: links, stance: stanceGuards, opponent: opponentAttacks})
					continue
				}
				b.tryFor(state, atNear, attempt{links: links})
				b.tryFor(state, atJump, attempt{links: links, stance: stanceRises})
			}
		}
	}
}

// tryMissing gives, from places, the commands that lead to what is missing.
func (b *builder) tryMissing(places []place) {
	given := map[string]bool{}
	for _, state := range b.missing() {
		for _, way := range b.moves.leads[state] {
			for _, commandInput := range b.inputsOf(way) {
				if !given[commandInput] {
					given[commandInput] = true
					b.tryEverywhere(places, commandInput)
				}
			}
		}
	}
}

// tryOpponents makes the shortest attempt of each attack found on the other opponents.
func (b *builder) tryOpponents(places []place) {
	for state := range b.entered() {
		first := b.shortestTo(state)
		from, known := placeOf(places, first)
		if !known {
			continue
		}
		for _, other := range []opponent{opponentCrouches, opponentJumps, opponentGuards, opponentGuardsLow, opponentAttacks} {
			a := first.attempt
			a.opponent = other
			b.try(from, a)
		}
	}
}

func (b *builder) report(what string) {
	own := 0
	for _, state := range b.moves.Attacks {
		if b.moves.Access[state] == AccessPlayer {
			own++
		}
	}
	fmt.Fprintf(b.log, "%s: %d attacks entered, %d of the player's %d missing, %d attempts kept\n", what, len(b.entered()), len(b.missing()), own, len(b.tried))
}

// listMissing tells the attacks no attempt enters, with the commands that lead to them: their
// controllers ask for something else, which a script written by hand can give.
func (b *builder) listMissing() {
	for _, state := range b.missing() {
		var ways []string
		for _, way := range b.moves.leads[state] {
			text := strings.Join(way.commands, "+")
			if len(way.during) > 0 {
				text += fmt.Sprintf(" during %v", way.during)
			}
			ways = append(ways, text)
		}
		if len(ways) == 0 {
			ways = []string{"no command: another state leads to it"}
		}
		fmt.Fprintf(b.log, "not entered: %d (%s)\n", state, strings.Join(ways, "; "))
	}
}

// worth is what an attempt would add to what the matches show, an attack entered above all.
func (b *builder) worth(shows []showing) int {
	total := 0
	for _, shown := range shows {
		if b.done[shown] {
			continue
		}
		total += map[string]int{showsEntered: 8, showsStanding: 3}[shown.how] + 1
	}
	return total
}

// write strings the attempts into matches: the first with the power the fighters start with
// and earn, the next with full power at all times, the last with little life.
func (b *builder) write() ([]string, error) {
	var dirs []string
	for number := 1; number <= b.options.Matches; number++ {
		settings := b.match
		settings.P1Power, settings.P2Power = fullPower, fullPower
		settings.MaxPower = number > 1
		dir, err := b.writeMatch(settings, false, len(dirs)+1)
		if err != nil {
			return dirs, err
		}
		if dir != "" {
			dirs = append(dirs, dir)
		}
	}
	settings := b.match
	settings.MaxPower = true
	settings.P1Life = builtLife * lowLife / 100
	dir, err := b.writeMatch(settings, true, len(dirs)+1)
	if err != nil {
		return dirs, err
	}
	if dir != "" {
		dirs = append(dirs, dir)
	}
	dir, err = b.writeKnockouts()
	if err != nil {
		return dirs, err
	}
	return append(dirs, dir), nil
}

const (
	// knockoutRounds is how many rounds P1 wins in the match of knockouts, knockoutLife what P2 has
	// in the first.
	knockoutRounds, knockoutLife = 2, 400
	// approachTicks is about how long the fighters take to come to their places.
	approachTicks = 90
)

// writeKnockouts writes a match of two rounds with the life of the characters, each won by a KO:
// the attempts that take the most life for their length, one after the other.
func (b *builder) writeKnockouts() (string, error) {
	settings := b.match
	settings.P1LifeMax, settings.P2LifeMax = 0, 0
	settings.MaxPower, settings.Rounds, settings.P2Life = true, knockoutRounds, knockoutLife
	r, err := b.begin(settings)
	if err != nil {
		return "", err
	}
	strongest := slices.DeleteFunc(slices.Clone(b.tried), func(one tried) bool {
		return one.needsLowLife || one.damage <= 0 || one.opponent != opponentStands
	})
	rate := func(one tried) float64 { return float64(one.damage) / float64(one.ticks+approachTicks) }
	slices.SortStableFunc(strongest, func(a, b tried) int { return cmp.Compare(rate(b), rate(a)) })
	const mostTicks, mostAttempts = 9000, 8
	strongest = strongest[:min(len(strongest), mostAttempts)]
	for i := 0; !r.duel.over && len(r.script) < mostTicks && len(strongest) > 0; i++ {
		place := i % len(strongest)
		next := r.copyOf()
		err := next.make(strongest[place].attempt)
		if err != nil && next.inFight() {
			err = next.settle(400)
		}
		if !next.inFight() {
			err = next.untilNextRound()
		}
		if err != nil {
			strongest = slices.Delete(strongest, place, place+1)
			continue
		}
		r = next
	}
	if !r.duel.over {
		return "", fmt.Errorf("%s does not win %d rounds by a KO", b.options.P1, knockoutRounds)
	}
	dir := filepath.Join(b.options.Dir, b.options.Name+"-ko")
	return dir, writeBuiltMatch(dir, settings, r.script)
}

// fullPower is more than any character's cap, which the program brings it down to.
const fullPower = 100000

func (b *builder) writeMatch(settings Match, withLowLife bool, number int) (string, error) {
	r, err := b.begin(settings)
	if err != nil {
		return "", err
	}
	const mostFails, leastWorth = 2, 1
	used := map[*tried]bool{}
	added := 0
	for len(r.script) < b.options.Ticks {
		best := b.best(used, withLowLife)
		if best == nil || b.worth(best.shows) < leastWorth {
			break
		}
		used[best] = true
		next := r.copyOf()
		err := next.make(best.attempt)
		if err != nil {
			err = next.settle(400)
		}
		gained := b.worth(slices.Collect(maps.Keys(next.seen)))
		if err != nil || gained == 0 {
			best.fails++
			if best.fails >= mostFails {
				best.shows = nil
			}
			continue
		}
		for shown := range next.seen {
			b.done[shown] = true
		}
		added += gained
		r = next
	}
	const leastAdded = 10
	if added < leastAdded {
		return "", nil
	}
	dir := filepath.Join(b.options.Dir, fmt.Sprintf("%s-%d", b.options.Name, number))
	return dir, writeBuiltMatch(dir, settings, r.script)
}

// best is the unused attempt that adds the most for its length.
func (b *builder) best(used map[*tried]bool, withLowLife bool) *tried {
	var best *tried
	bestRate := 0.0
	for i := range b.tried {
		one := &b.tried[i]
		if used[one] || one.needsLowLife != withLowLife {
			continue
		}
		ticks := one.ticks + approachTicks
		if one.before != nil {
			ticks += 200
		}
		rate := float64(b.worth(one.shows)) / float64(ticks)
		if rate > bestRate {
			best, bestRate = one, rate
		}
	}
	return best
}

// writeBuiltMatch writes match.json and the script, with a note before each move.
func writeBuiltMatch(dir string, m Match, script []scriptFrame) error {
	settings := map[string]any{
		"p1": m.P1, "p2": m.P2, "stage": m.Stage, "seed": m.Seed,
		"p1x": m.P1X, "p2x": m.P2X, "leftbound": m.LeftBound, "rightbound": m.RightBound,
		"timings": map[string]int{"startWaitTime": m.Timings.StartWaitTime, "ctrlTime": m.Timings.CtrlTime, "overTime": m.Timings.OverTime},
	}
	if m.P1LifeMax > 0 {
		settings["p1lifeMax"], settings["p2lifeMax"] = m.P1LifeMax, m.P2LifeMax
	}
	if m.P1Life > 0 {
		settings["p1life"] = m.P1Life
	}
	if m.P2Life > 0 {
		settings["p2life"] = m.P2Life
	}
	if m.P1Power > 0 {
		settings["p1power"], settings["p2power"] = m.P1Power, m.P2Power
	}
	if m.MaxPower {
		settings["maxPower"] = true
	}
	if m.Rounds > 0 {
		settings["rounds"] = m.Rounds
	}
	raw, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	err = os.MkdirAll(dir, 0o755)
	if err != nil {
		return err
	}
	return errors.Join(
		os.WriteFile(filepath.Join(dir, matchFile), append(raw, '\n'), 0o644),
		os.WriteFile(filepath.Join(dir, inputsFile), []byte(scriptText(script)), 0o644))
}

func scriptText(script []scriptFrame) string {
	var text strings.Builder
	text.WriteString("# built from the character's own commands (docs/differential.md, Matches built on purpose)\n")
	for start := 0; start < len(script); {
		if script[start].note != "" {
			fmt.Fprintf(&text, "# tick %d: %s\n", start+1, script[start].note)
		}
		keys := [2]string{keysText(script[start].inputs[0]), keysText(script[start].inputs[1])}
		end := start + 1
		for end < len(script) && script[end].note == "" && keysText(script[end].inputs[0]) == keys[0] && keysText(script[end].inputs[1]) == keys[1] {
			end++
		}
		fmt.Fprintf(&text, "%d %s %s\n", end-start, keys[0], keys[1])
		start = end
	}
	return text.String()
}

// keysText is what a player holds as a script writes it.
func keysText(in input.TickInput) string {
	var keys strings.Builder
	for _, direction := range []struct {
		held   bool
		letter string
	}{{in.Up, "U"}, {in.Down, "D"}, {in.Left, "L"}, {in.Right, "R"}} {
		if direction.held {
			keys.WriteString(direction.letter)
		}
	}
	for _, button := range slices.Sorted(maps.Keys(in.Buttons)) {
		if in.Buttons[button] {
			keys.WriteString(button)
		}
	}
	if keys.Len() == 0 {
		return "-"
	}
	return keys.String()
}
