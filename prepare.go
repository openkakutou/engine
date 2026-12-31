package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// prepareActions is what v1.0.0 does to every char before any of them acts (actionPrepare, char.go:11717-11870, 13385-13387),
// done for real on each runtime: the walk, jump, crouch or guard its keys give it, and its flags and the way it is drawn
// starting over. v1.0.0 goes in run order; here the players come first, each followed by its helpers, which makes no
// difference: a char is prepared from its own state, flags and keys alone, and draws no random number. A helper made in the
// tick is prepared when it is made (spawnHelper), and one destroyed does not act: it is not prepared.
func prepareActions(state *match.TeamState, programs *[match.MaxPlayers]FighterProgram, runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	for _, i := range live {
		rt := &runtimes[i]
		rt.prepare(state, &programs[i])
		for h := range rt.Helpers {
			if rt.Helpers[h].Context.Destroyed {
				continue
			}
			rt.Helpers[h].prepare(state, &programs[i])
		}
	}
}

// prepare is the preparation of one char. One a pause holds keeps its flags and is not moved by its keys; the flags of one
// in the hit pause of a WinMUGEN character are those that do not pass, and it is not drawn plainly again (char.go:11848-11861).
// The version is that of the char itself, whatever states it runs (stWgi at minus 3, char.go:3679-3685).
// The basic actions read the flags of the tick before: the walk reads those of two ticks before for standing guard.
func (rt *FighterRuntime) prepare(state *match.TeamState, prog *FighterProgram) {
	if pausedFor(state, rt.SuperMoveTime, rt.PauseMoveTime) {
		return
	}
	ctx := &rt.Context
	rt.startOver()
	flags := ctx.Asserted
	if hasBasicActions(ctx) {
		basicActions(ctx, *prog, rt.basicKeys, rt.Input.UpPressed(), flags)
	}
	if ctx.StateType != 'A' {
		ctx.AirJumpCount = 0 // char.go:11784-11786
	}
	ctx.PrevNoStandGuard = flags.Has("nostandguard")
	if rt.HitPause > 0 && ctx.IsWinMugenCharacter() {
		ctx.Asserted = flags.KeptInHitPause()
		return
	}
	ctx.Asserted = evaluator.AssertFlags{}
	ctx.DrawPlainly()
}

// startOver clears what the controllers of the tick before left on the char, before any char acts, so that one that
// acts on another leaves it for that tick (actionPrepare, char.go:11787-11800, 11869-11895). A hit pause keeps the
// special flags: the freeze of the position, the body, the push. The shadow and the reflection start over in it too.
func (rt *FighterRuntime) startOver() {
	ctx := &rt.Context
	ctx.PosMoved = [2]bool{}
	ctx.Shadow, ctx.Reflection = evaluator.ShadowModifiers{}, evaluator.ShadowModifiers{}
	if rt.HitPause > 0 {
		return
	}
	ctx.PosFreeze = false
	ctx.Body.Begin()
	counts := (!ctx.IsHelper || ctx.PlayerType) && (!ctx.KnockedOut || ctx.NumPartner() == 0)
	ctx.PlayerPush = counts && ctx.RoundState > 0 && ctx.RoundState < 4
	ctx.PushPriority = 0
	ctx.PushAffectTeam = 1
}
