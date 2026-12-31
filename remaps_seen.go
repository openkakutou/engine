package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// seeRemaps is Context.SeeRemaps: the palette remaps owner is drawn with, its own or those of the fighter that holds its
// colours. Ikemen GO remaps when RemapPal runs, where the engine keeps the operations for the end of the tick: those
// queued so far are done here on a copy.
func seeRemaps(runner, owner *evaluator.Context) evaluator.PalRemaps {
	players := runner.Hooks.(*turnHooks).players
	slot := owner.SelfSlot()
	return remapsAsLeft(players, runner, slot, palFXHolder(&players[slot], owner.HelperSerial), len(runner.PalRemapOps))
}

// remapsAsLeft is the remaps of the PalFX that holder, of the player of slot, holds, with those the fighters that acted
// before in the tick asked for and the first ops of runner done.
func remapsAsLeft(players *[match.MaxPlayers]FighterRuntime, runner *evaluator.Context, slot, holder, ops int) evaluator.PalRemaps {
	remaps := makerRemaps(&players[slot], holder)
	apply := func(by *evaluator.Context, ops []evaluator.PalRemapOp) {
		for _, op := range ops {
			opSlot, serial := by.SelfSlot(), by.HelperSerial
			if op.Target >= 0 {
				opSlot, serial = op.Target, op.Serial
			}
			if opSlot == slot && palFXHolder(&players[slot], serial) == holder {
				remaps = remaps.AfterRemapPal(op.Source, op.Dest)
			}
		}
	}
	for i := range players {
		player := &players[i]
		// The fighter of the turn is the runtime itself, the ops it has queued all there: only the first ones count.
		if &player.Context != runner {
			apply(&player.Context, player.Context.PalRemapOps)
		}
		for j := range player.Helpers {
			helper := &player.Helpers[j].Context
			if helper != runner {
				apply(helper, helper.PalRemapOps)
			}
		}
	}
	apply(runner, runner.PalRemapOps[:ops])
	return remaps
}

// explodRemaps is the remaps an explod owner made is drawn with, none for one of a common file (v1.0.0,
// char.go:7140-7156).
func explodRemaps(e *Explod, players *[match.MaxPlayers]FighterRuntime, runner *evaluator.Context, slot int) evaluator.PalRemaps {
	if e.OwnPal || e.Common {
		return e.PalRemaps
	}
	return remapsAsLeft(players, runner, slot, e.PalFXOwner, len(runner.PalRemapOps))
}
