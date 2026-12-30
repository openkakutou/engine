package differential

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
)

// opponent is what P2 does while P1 makes its move.
type opponent int

const (
	opponentStands opponent = iota
	opponentCrouches
	opponentJumps
	opponentGuards
	opponentGuardsLow
	opponentAttacks
)

var opponentNames = map[opponent]string{
	opponentStands: "P2 stands", opponentCrouches: "P2 crouches", opponentJumps: "P2 jumps",
	opponentGuards: "P2 guards", opponentGuardsLow: "P2 guards crouching", opponentAttacks: "P2 attacks",
}

// stance is where P1's move starts from.
type stance int

const (
	stanceStands stance = iota
	stanceCrouches
	stanceRises
	stanceFalls
	stanceGuards
)

var stanceNames = map[stance]string{
	stanceStands: "standing", stanceCrouches: "crouching", stanceRises: "in the air", stanceFalls: "in the air, falling", stanceGuards: "guarding",
}

// showing is one thing a match shows of an attack: that it is entered, or that it
// touches a fighter in one way.
type showing struct {
	state int
	how   string
}

const (
	showsEntered  = "entered"
	showsStanding = "hits standing"
	showsCrouched = "hits crouching"
	showsAir      = "hits in the air"
	showsGuarded  = "guarded"
)

// scriptFrame is the inputs of one frame, with the note written before it in the script.
type scriptFrame struct {
	inputs [2]input.TickInput
	note   string
}

// rehearsal is a match played on the engine as its script is written: what the next keys
// are depends on where the fighters are.
type rehearsal struct {
	duel   *duel
	moves  *Moves
	script []scriptFrame
	note   string
	// lastAttack is the last attack P1 was in: what its projectiles touch is told of it.
	lastAttack int
	seen       map[showing]bool
	// states are the states P1 was in.
	states map[int]bool
	// wanted is an attack that the commands must lead to at once, or the attempt is given up; 0 is none.
	wanted int
}

func (r *rehearsal) copyOf() *rehearsal {
	copied := *r
	copied.duel = r.duel.copyOf()
	copied.script = slices.Clone(r.script)
	copied.seen, copied.states = map[showing]bool{}, map[int]bool{}
	return &copied
}

func (r *rehearsal) context(player int) *evaluator.Context {
	return &r.duel.runner.Runtimes[player].Context
}

// play gives both players' keys for one tick and notes what P1's attack does.
func (r *rehearsal) play(p1, p2 input.Held) error {
	inputs := [2]input.TickInput{p1.TickInput(r.context(0).Facing), p2.TickInput(r.context(1).Facing)}
	before := *r.context(1)
	err := r.duel.step(inputs)
	if err != nil {
		return err
	}
	for range r.duel.runner.Frames {
		r.script = append(r.script, scriptFrame{inputs: inputs, note: r.note})
		r.note = ""
	}
	r.observe(before)
	return nil
}

func (r *rehearsal) observe(p2Before evaluator.Context) {
	p1, p2 := r.context(0), r.context(1)
	r.states[p1.StateNo] = true
	_, isAttack := slices.BinarySearch(r.moves.Attacks, p1.StateNo)
	if isAttack {
		r.lastAttack = p1.StateNo
		r.seen[showing{p1.StateNo, showsEntered}] = true
	}
	if r.lastAttack == 0 {
		return
	}
	guards := func(state int) bool { return state >= firstGuardHitState && state <= lastGuardHitState }
	switch {
	case guards(p2.StateNo) && !guards(p2Before.StateNo):
		r.seen[showing{r.lastAttack, showsGuarded}] = true
	case p2.MoveType == 'H' && p2Before.MoveType != 'H' && !guards(p2.StateNo):
		how := map[byte]string{'S': showsStanding, 'C': showsCrouched, 'A': showsAir}[p2Before.StateType]
		if how != "" {
			r.seen[showing{r.lastAttack, how}] = true
		}
	}
}

// distance is how far the fighters are from each other along x, in the common space.
func (r *rehearsal) distance() float64 {
	return math.Abs(r.context(0).Position.X - r.context(1).Position.X)
}

// isFree is a fighter that stands and can act.
func isFree(c *evaluator.Context) bool {
	return c.HasControl() && c.StateType == 'S' && c.MoveType == 'I' && c.Position.Y == 0
}

// rest is how long both are left alone once they can act: the keys pressed before are forgotten by
// the commands, whose window is 15 ticks by default.
const rest = 16

// settle waits until both have been free for a while. It gives up after limit ticks.
func (r *rehearsal) settle(limit int) error {
	free := 0
	for range limit {
		if err := r.play(input.Held{}, input.Held{}); err != nil {
			return err
		}
		free++
		if !isFree(r.context(0)) || !isFree(r.context(1)) {
			free = 0
		}
		if free >= rest && r.inFight() {
			return nil
		}
	}
	return errNotSettled
}

// untilNextRound leaves the fighters alone from a KO to the next round, or to the end of the match.
func (r *rehearsal) untilNextRound() error {
	const longest = 2500
	for range longest {
		if r.duel.over {
			return nil
		}
		if r.inFight() {
			return r.settle(300)
		}
		if err := r.play(input.Held{}, input.Held{}); err != nil {
			return err
		}
	}
	return errNotSettled
}

func (r *rehearsal) inFight() bool {
	return r.duel.runner.Clock.State() == 2
}

var errNotSettled = fmt.Errorf("the fighters did not come back to a stand")

// approach walks P1 to a distance of P2, or away from it, as near as their bodies let it.
func (r *rehearsal) approach(wanted float64) error {
	const margin, limit, stuckTicks = 6, 260, 12
	last, stuck := math.Inf(1), 0
	for range limit {
		apart := r.distance() - wanted
		stuck++
		if r.distance() < last-1 {
			last, stuck = r.distance(), 0
		}
		if apart > margin && stuck > stuckTicks {
			return r.settle(120)
		}
		var p1, p2 input.Held
		switch {
		case apart > margin:
			p1.Forward = true
		case apart < -margin:
			p1.Back, p2.Back = true, true
		default:
			return r.settle(120)
		}
		if err := r.play(p1, p2); err != nil {
			return err
		}
	}
	return errNotSettled
}

// hold is what P2 holds at a tick of P1's move.
func (o opponent) hold(tick int) input.Held {
	switch o {
	case opponentCrouches:
		return input.Held{Down: true}
	case opponentJumps:
		return input.Held{Up: true}
	case opponentGuards:
		return input.Held{Back: true}
	case opponentGuardsLow:
		return input.Held{Back: true, Down: true}
	case opponentAttacks:
		const between, held = 30, 3
		if tick%between < held {
			return input.Held{Buttons: []string{"y"}}
		}
	}
	return input.Held{}
}

// link is a command given some ticks after the end of the one before it.
type link struct {
	command string
	delay   int
	// with are the directions held with it, as a command writes them: "", "F", "DB"...
	with string
}

// attempt is a move asked for from a distance and a stance, against an opponent. before is an attempt made
// first, for a mode it leaves the character in.
type attempt struct {
	before   *attempt
	distance float64
	stance   stance
	opponent opponent
	links    []link
}

func (a attempt) String() string {
	var links []string
	for i, one := range a.links {
		text := one.command
		if one.with != "" {
			text += " with " + one.with
		}
		if i > 0 {
			text = fmt.Sprintf("%d ticks later %s", one.delay, text)
		}
		links = append(links, text)
	}
	return fmt.Sprintf("%s %s from %.0f, %s", strings.Join(links, ", "), stanceNames[a.stance], a.distance, opponentNames[a.opponent])
}

// make plays the attempt from where the fighters are, to the end of the move.
func (r *rehearsal) make(a attempt) error {
	if a.before != nil {
		if err := r.make(*a.before); err != nil {
			return err
		}
	}
	if err := r.settle(300); err != nil {
		return err
	}
	if err := r.approach(a.distance); err != nil {
		return err
	}
	r.note = a.String()
	return r.perform(a)
}

// perform gives the commands of the attempt from here, then waits until both are free.
func (r *rehearsal) perform(a attempt) error {
	r.lastAttack = 0
	tick := 0
	play := func(p1 input.Held) error {
		err := r.play(p1, a.opponent.hold(tick))
		tick++
		return err
	}
	if err := r.takeStance(a.stance, play); err != nil {
		return err
	}
	for i, one := range a.links {
		if i > 0 {
			for range one.delay {
				if err := play(input.Held{}); err != nil {
					return err
				}
			}
		}
		for _, held := range input.Perform(one.command) {
			held.Down = held.Down || (a.stance == stanceCrouches && i == 0 && !held.Up && !held.Back && !held.Forward)
			held.Down = held.Down || strings.Contains(one.with, "D")
			held.Up = held.Up || strings.Contains(one.with, "U")
			held.Forward = held.Forward || strings.Contains(one.with, "F")
			held.Back = held.Back || strings.Contains(one.with, "B")
			if err := play(held); err != nil {
				return err
			}
		}
	}
	const atLeast, atMost, atOnce = 10, 330, 40
	for waited := range atMost {
		if waited == atOnce && r.wanted != 0 && !r.seen[showing{r.wanted, showsEntered}] {
			return errNotSettled
		}
		if waited >= atLeast && isFree(r.context(0)) && len(r.duel.runner.Runtimes[0].Projectiles) == 0 {
			return nil
		}
		if err := play(input.Held{}); err != nil {
			return err
		}
		if !r.inFight() {
			return errNotSettled
		}
	}
	return errNotSettled
}

// guardAttack holds back until an attack of P2 is guarded.
func (r *rehearsal) guardAttack(play func(input.Held) error) error {
	const longest = 90
	for range longest {
		if state := r.context(0).StateNo; state >= firstGuardHitState && state <= lastGuardHitState {
			return nil
		}
		if err := play(input.Held{Back: true}); err != nil {
			return err
		}
	}
	return errNotSettled
}

// takeStance crouches, jumps or guards, and waits for the moment of the move.
func (r *rehearsal) takeStance(wanted stance, play func(input.Held) error) error {
	const crouching, jumping, rising, falling, leaving = 12, 4, 8, 24, 20
	if wanted == stanceStands {
		return nil
	}
	if wanted == stanceGuards {
		return r.guardAttack(play)
	}
	if wanted == stanceCrouches {
		for range crouching {
			if err := play(input.Held{Down: true}); err != nil {
				return err
			}
		}
		return nil
	}
	for range jumping {
		if err := play(input.Held{Up: true, Forward: true}); err != nil {
			return err
		}
	}
	for range leaving {
		if r.context(0).StateType == 'A' {
			break
		}
		if err := play(input.Held{}); err != nil {
			return err
		}
	}
	inTheAir := rising
	if wanted == stanceFalls {
		inTheAir = falling
	}
	for range inTheAir {
		if err := play(input.Held{}); err != nil {
			return err
		}
	}
	return nil
}
