//go:build comparereadings

package engine

// This comparison goes away with backlog item 146, which replaces the copies of the fighters.
//
// It tells the evaluator (evaluator/compare_readings.go) where the fighters really are while the
// tick runs: the one whose turn runs is worked on in turnCtx, a target lent to the turn in the
// turn's hooks, a helper made in the turn in the hooks' batch, the others in the runtimes.

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

func init() {
	evaluator.Real = evaluator.RealFighters{Opponent: realOpponent, Moment: readingMoment}
}

// reading is where the tick stands.
var reading struct {
	runtimes  *[match.MaxPlayers]FighterRuntime
	tickStart [match.MaxPlayers]match.Position
	// acted are the fighters that have had their turn in the tick.
	acted map[actor]bool
	// turn is the fighter whose turn runs, with hooks, when turnOn; inTurnCtx is that tickFighter
	// has copied it into turnCtx, where its state is from then until the turn ends.
	turn      actor
	hooks     *turnHooks
	turnOn    bool
	inTurnCtx bool
}

func noteTick(runtimes *[match.MaxPlayers]FighterRuntime, tickStart *[match.MaxPlayers]match.Position) {
	reading.runtimes, reading.tickStart = runtimes, *tickStart
	reading.acted = map[actor]bool{}
}

func noteTurnStart(hooks *turnHooks, slot, serial int) {
	reading.turn, reading.hooks, reading.turnOn, reading.inTurnCtx = actor{slot, serial}, hooks, true, false
}

func noteTurnInTurnCtx() { reading.inTurnCtx = true }

// noteTurnEnd ends the turn of hooks; it was the fighter's own turn, and not one a controller
// with a redirectid runs at the end of another's, when hooks are those of its player.
func noteTurnEnd(hooks *turnHooks) {
	reading.turnOn, reading.inTurnCtx = false, false
	if reading.runtimes[hooks.slot].hooks == hooks {
		reading.acted[actor{hooks.slot, hooks.serial}] = true
	}
}

// realContext is the Context of the fighter of that slot and helper serial, with its Helper for a
// helper; nil when there is none. A slot whose runtime has no hooks was never made.
func realContext(slot, serial int) (*evaluator.Context, *Helper) {
	if reading.runtimes == nil || slot < 0 || slot >= match.MaxPlayers || reading.runtimes[slot].hooks == nil {
		return nil, nil
	}
	rt := &reading.runtimes[slot]
	if reading.turnOn {
		if reading.turn == (actor{slot, serial}) && reading.inTurnCtx {
			return &turnCtx, findHelper(rt.Helpers, serial)
		}
		if lent := reading.hooks.lent(evaluator.TargetRef{Slot: slot, Serial: serial}); lent != nil && lent.changed {
			return &lent.ctx, findHelper(rt.Helpers, serial)
		}
	}
	if serial == 0 {
		return &rt.Context, nil
	}
	if h := findHelper(rt.Helpers, serial); h != nil {
		return &h.Context, h
	}
	for _, h := range madeHelpers(slot) {
		if h.Serial == serial {
			return &h.Context, h
		}
	}
	return nil, nil
}

// madeHelpers are the helpers the turns of the player slot made in this tick that its helper list
// has not taken yet.
func madeHelpers(slot int) []*Helper {
	hooks := []*turnHooks{reading.runtimes[slot].hooks}
	if reading.hooks != hooks[0] {
		hooks = append(hooks, reading.hooks)
	}
	var made []*Helper
	for _, m := range hooks {
		if m == nil || !m.started || m.slot != slot {
			continue
		}
		for i := range m.b.helpers {
			made = append(made, &m.b.helpers[i])
		}
	}
	return made
}

// realOpponent is the fighter as another reads it when it reads it where it stands: what
// snapshotOf gives, from the Context where its state is, with its helpers, parent and root as
// they stand too, and none of showBeforeTurn.
func realOpponent(slot, serial int) (evaluator.Opponent, bool) {
	player, ok := realAlone(slot, 0, nil)
	if !ok {
		return player, false
	}
	helpers := realHelpers(slot, &player)
	if serial == 0 {
		own := player
		own.Helpers = helpers
		return own, true
	}
	for i := range helpers {
		if helpers[i].HelperSerial == serial {
			return helpers[i], true
		}
	}
	return evaluator.Opponent{}, false
}

// realAlone is the fighter without its list of helpers, root being the player of a helper's slot,
// built already (nil when not known: it is built).
func realAlone(slot, serial int, root *evaluator.Opponent) (evaluator.Opponent, bool) {
	ctx, helper := realContext(slot, serial)
	if ctx == nil {
		return evaluator.Opponent{}, false
	}
	o := snapshotOf(ctx.FighterState, ctx)
	o.Helpers, o.ParentSnap, o.RootSnap, o.ParentIsOwner, o.RootIsOwner = nil, nil, nil, false, false
	if helper == nil {
		o.TickStart = reading.tickStart[slot]
		return o, true
	}
	if root == nil {
		player, _ := realAlone(slot, 0, nil)
		root = &player
	}
	o.RootSnap, o.RootIsOwner = root, true
	if helper.Parent == 0 {
		o.ParentSnap, o.ParentIsOwner = root, true
		return o, true
	}
	if parent, ok := realAlone(slot, helper.Parent, root); ok {
		o.ParentSnap = &parent
	}
	return o, true
}

// realHelpers are the helpers of the player of slot, each with that list as its own.
func realHelpers(slot int, player *evaluator.Opponent) []evaluator.Opponent {
	rt := &reading.runtimes[slot]
	var list []evaluator.Opponent
	add := func(serial int) {
		if o, ok := realAlone(slot, serial, player); ok {
			list = append(list, o)
		}
	}
	for i := range rt.Helpers {
		add(rt.Helpers[i].Serial)
	}
	for _, h := range madeHelpers(slot) {
		add(h.Serial)
	}
	for i := range list {
		list[i].Helpers = list
	}
	return list
}

// readingMoment is when in the tick a reader reads: in whose turn, and, for one fighter read,
// whether it has had its turn.
func readingMoment(reader *evaluator.Context, target *evaluator.Opponent, reads evaluator.Read) string {
	moment := "outside a turn"
	if reading.turnOn {
		moment = "turn of another fighter"
		if reading.turn == readerActor(reader) {
			moment = "turn of the reader"
		}
	}
	switch {
	case reads == evaluator.ReadsItself:
		return moment + ", itself"
	case reads == evaluator.ReadsNone:
		return moment + ", no such fighter"
	case reads == evaluator.ReadsSeveral:
		return moment + ", several fighters"
	case reading.turnOn && reading.turn == copyActor(target):
		return moment + ", read in its turn"
	case reading.acted[copyActor(target)]:
		return moment + ", read has acted"
	}
	return moment + ", read yet to act"
}

func readerActor(ctx *evaluator.Context) actor { return actor{ctx.Team.Slot, ctx.HelperSerial} }

func copyActor(o *evaluator.Opponent) actor { return actor{o.Team.Slot, o.HelperSerial} }
