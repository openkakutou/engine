package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// The fighters of a tick read each other where they stand: Context.P2, Parent, Root, Helpers and Players are links to
// the real Contexts, which live in the runtimes of the tick. A link is good for as long as what it points to stays
// where it is, so it is set again after each thing that moves a Context: the helpers handed to a tick are cloned as it
// begins (linkFighters), a turn that made helpers appends them to the player's list (takeBatch) and the helpers that ran
// DestroySelf leave it (dropDestroyedHelpers); each of the three calls linkHelpers itself. The match a tick hands back
// holds none (unlinkFighters): the next tick sets them again.

// linkFighters sets every link of the match for the tick, as linkAll does for the live slots of runtimes.
func linkFighters(runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	var fighters [match.MaxPlayers]*FighterRuntime
	for _, i := range live {
		fighters[i] = &runtimes[i]
	}
	linkAll(&fighters, tickWork.players[:], &tickWork.helperLists)
}

// linkAll sets every link of the match, idempotent: the players of a team match in each of them, kept in the buffer
// players, the opponent of each fighter as the last tick decided it, and the helpers of each player, each list built in
// the one of lists of its slot. fighters are the players by slot, nil for an empty one.
func linkAll(fighters *[match.MaxPlayers]*FighterRuntime, buffer []*evaluator.Context, lists *[match.MaxPlayers][evaluator.HelperMax]*evaluator.Context) {
	present := 0
	for slot, rt := range fighters {
		if rt != nil {
			present++
			buffer[slot] = &rt.Context
		}
	}
	for slot, rt := range fighters {
		if rt == nil {
			continue
		}
		rt.Context.Players = nil
		if present > 2 || rt.Context.P2Slot < 0 {
			rt.Context.Players = buffer
		}
		rt.Context.P2 = opponentLink(fighters, rt.Context.P2Slot, slot)
		rt.Context.P2Backup = nil
		if rt.lastP2.known {
			rt.Context.P2Backup = opponentLink(fighters, rt.lastP2.slot, slot)
		}
		linkHelpers(rt, &lists[slot])
		for h := range rt.Helpers {
			rt.Helpers[h].Context.P2 = opponentLink(fighters, rt.Helpers[h].Context.P2Slot, slot)
		}
	}
}

// opponentLink is the Context of the player in slot, nil when there is none or it is the fighter's own.
func opponentLink(fighters *[match.MaxPlayers]*FighterRuntime, slot, own int) *evaluator.Context {
	if slot < 0 || slot >= match.MaxPlayers || slot == own || fighters[slot] == nil {
		return nil
	}
	return &fighters[slot].Context
}

// Link sets the links between the fighters of the match a tick handed back (Context.P2, Parent, Root, Helpers and
// Players), for a host that reads one fighter through another between two ticks, as an expression with a redirection
// does. A tick sets them again itself; the links are good until the match is copied, or its helpers change.
func (r *TickResult) Link() {
	var fighters [match.MaxPlayers]*FighterRuntime
	for i := range r.Fighters {
		fighters[i] = &r.Fighters[i]
	}
	linkAll(&fighters, make([]*evaluator.Context, match.MaxPlayers), new([match.MaxPlayers][evaluator.HelperMax]*evaluator.Context))
}

// Link is TickResult.Link for the fighters of the team match, after TickTeams.
func (m *TeamMatch) Link() {
	var fighters [match.MaxPlayers]*FighterRuntime
	for slot := range fighters {
		if m.State.IsPresent(slot) {
			fighters[slot] = &m.Runtimes[slot]
		}
	}
	linkAll(&fighters, make([]*evaluator.Context, match.MaxPlayers), new([match.MaxPlayers][evaluator.HelperMax]*evaluator.Context))
}

// linkHelpers sets the links of the helpers of the player rt and of rt itself that follow its list of helpers: the list,
// the player as the root and its team's players, the parent as the helper with the serial it was made by (nothing once
// it is gone). It is called after each change of rt.Helpers. The list is made in buffer when there is one, else of its
// own.
func linkHelpers(rt *FighterRuntime, buffer *[evaluator.HelperMax]*evaluator.Context) {
	var list []*evaluator.Context
	switch {
	case len(rt.Helpers) == 0:
	case buffer != nil && len(rt.Helpers) <= len(buffer):
		list = buffer[:len(rt.Helpers):len(rt.Helpers)]
	default:
		list = make([]*evaluator.Context, len(rt.Helpers))
	}
	for i := range rt.Helpers {
		list[i] = &rt.Helpers[i].Context
	}
	rt.Context.Helpers = list
	for i := range rt.Helpers {
		h := &rt.Helpers[i]
		h.Context.Helpers = list
		h.Context.Players = rt.Context.Players
		h.Context.Root = &rt.Context
		h.Context.Parent = parentOf(rt, h)
	}
}

// parentOf is the Context of the player or helper that made h: the player for 0, nothing for a helper that is gone.
func parentOf(rt *FighterRuntime, h *Helper) *evaluator.Context {
	if h.Parent == 0 {
		return &rt.Context
	}
	if parent := findHelper(rt.Helpers, h.Parent); parent != nil {
		return &parent.Context
	}
	return nil
}

// unlinkFighters cuts every link of the match, the helpers that departed with an explod included: what a tick hands
// back points to nothing of the memory of the tick.
func unlinkFighters(runtimes *[match.MaxPlayers]FighterRuntime) {
	for i := range runtimes {
		rt := &runtimes[i]
		unlink(&rt.Context)
		for h := range rt.Helpers {
			unlink(&rt.Helpers[h].Context)
		}
		for h := range rt.departed {
			unlink(&rt.departed[h].Context)
		}
	}
}

func unlink(ctx *evaluator.Context) {
	ctx.P2, ctx.P2Backup, ctx.Parent, ctx.Root, ctx.Helpers, ctx.Players = nil, nil, nil, nil, nil, nil
}
