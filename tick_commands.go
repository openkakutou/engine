package engine

import (
	"slices"

	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// commands is the second step of a tick: the commands of every fighter and of its helpers are updated
// with the keys of the tick, before anyone acts.
func (r *tickRun) commands() {
	state, programs, runtimes := r.state, r.programs, r.runtimes
	// Every command is updated before anyone acts (commandUpdate, char.go:13236-13320, run
	// before actionPrepare, 13376-13387): a fighter that acts first reads its enemy's commands of this tick.
	for _, i := range r.live {
		giveStunSettings(&runtimes[i], &r.cfg)
		cheat := drawCheatCommand(state, &programs[i], &runtimes[i])
		if runtimes[i].JamAI && runtimes[i].Context.AILevel > 0 {
			r.inputs[i] = jamAIInput(state, &runtimes[i])
			jamHelpers(state, &runtimes[i])
		}
		r.keys[i] = r.inputs[i]
		if ignoresKeys(&runtimes[i].Context, &runtimes[i].Context) {
			r.keys[i] = input.TickInput{}
		}
		stepCommands(state, programs, runtimes, &r.keys, i, cheat, r.cfg.Tick)
		stepHelperCommands(state, &programs[i], &runtimes[i], cheat, r.inputs[i], r.cfg.Tick)
	}
}

// stepCommands updates the commands of fighter i with this tick's input, with
// the facing it will have after its turn toward its P2 as the tick begins, and
// marks its runtime so that tickFighter does not step them again. A fighter
// the pause holds has them updated too, without its turn, and in the last
// endcmdbuftime ticks of the pause their buffer time is kept and the command
// that completes lasts a tick longer (commandUpdate, char.go:13236-13320;
// Command.Step, input.go:2543-2559).
// shortcut: every command buffers through the end of a pause, whatever its
// buffer.pauseend (default 1), as every one does in the hit pause.
func stepCommands(state *match.TeamState, programs *[match.MaxPlayers]FighterProgram, runtimes *[match.MaxPlayers]FighterRuntime, inputs *[match.MaxPlayers]input.TickInput, i int, cheat string, tick int) {
	rt := &runtimes[i]
	held := pausedFor(state, rt.SuperMoveTime, rt.PauseMoveTime)
	p2 := p2Slot(state, runtimes, i)
	if p2 < 0 {
		return
	}
	ctx := &commandCtx
	defer clearContext(ctx)
	*ctx = rt.Context
	ctx.P2, ctx.P2Last = &runtimes[p2].Context, isOutOfFight(state, runtimes, p2)
	ctx.InState = false
	if !held {
		autoTurn(ctx)
		// Every fighter turns before any acts: the first to act sees the others turned.
		rt.Context.Facing = ctx.Facing
		rt.Context.Anim, rt.Context.PrevAnim = ctx.Anim, ctx.PrevAnim
		rt.Context.AnimElapsed, rt.Context.AnimFromOpponent = ctx.AnimElapsed, ctx.AnimFromOpponent
	}
	if ignoresKeys(ctx, ctx) {
		rt.forgetKeys()
	} else {
		rt.Input, rt.Context.ActiveCommands = input.StepWith(rt.Input, tick, ctx.Facing, inputs[i], programs[i].Commands, commandRules(state, rt, held))
		rt.Context.CheatCommand = cheatKept(cheat, programs[i].Commands, false)
	}
	rt.Input.HeldTimes(evaluator.InputTimeKeys, ctx.InputTimes[:])
	rt.inputStepped = true
	rt.basicKeys = inputs[i].Directions(ctx.Facing)
}

// ignoresKeys reports a player or helper whose keys do nothing this tick: the round has them wait (InputWait, of
// its player) and it does not assert postroundinput, or it asserts noinput (commandUpdate, v1.0.0,
// char.go:13280-13285; the match turns-ash-lee-nakoruru-kfm, tick 982).
func ignoresKeys(ctx, player *evaluator.Context) bool {
	if player.InputWait && !ctx.Asserted.Has("postroundinput") {
		return true
	}
	return ctx.Asserted.Has("noinput")
}

// forgetKeys empties the keys and the commands of a player or helper whose keys do nothing.
func (rt *FighterRuntime) forgetKeys() {
	rt.Input, rt.Context.ActiveCommands = rt.Input.Emptied(), map[string]bool{}
}

// commandCtx is the Context stepCommands reads the commands of a fighter with, one
// fighter at a time, empty between two: kept as the memory of a tick is (tickMemory).
var commandCtx evaluator.Context

// stepHelperCommands updates the commands of the player's helpers with keyctrl, which have
// a command list of their own, before anyone acts, one held by a pause too
// (commandUpdate, char.go:13236-13320), and gives them the command the computer drew for
// their player (char.go:13315). A helper made this tick has no list yet: it reads every
// command as false and its keys count from the next tick (the list is made in Char.tick,
// 12524-12535).
func stepHelperCommands(state *match.TeamState, prog *FighterProgram, rt *FighterRuntime, cheat string, in input.TickInput, tick int) {
	for n := range rt.Helpers {
		h := &rt.Helpers[n]
		if !h.Context.KeyCtrl[0] {
			continue
		}
		if rt.JamAI && rt.Context.AILevel > 0 {
			in = input.TickInput{}
			if h.jammed {
				in = h.keys
			}
		}
		held := pausedFor(state, h.SuperMoveTime, h.PauseMoveTime)
		keys := in
		h.keysIgnored = ignoresKeys(&h.Context, &rt.Context)
		if h.keysIgnored {
			keys = input.TickInput{}
			h.forgetKeys()
		} else {
			rules := commandRules(state, &h.FighterRuntime, held)
			h.Input, h.Context.ActiveCommands = input.StepWith(h.Input, tick, h.Context.Facing, keys, prog.Commands, rules)
			h.Context.CheatCommand = cheatKept(cheat, prog.Commands, true)
		}
		h.Input.HeldTimes(evaluator.InputTimeKeys, h.Context.InputTimes[:])
		h.basicKeys = keys.Directions(h.Context.Facing)
	}
}

// commandRules is how the commands of a player or helper buffer this tick, held telling
// that a pause holds it.
func commandRules(state *match.TeamState, rt *FighterRuntime, held bool) input.Rules {
	ctx := &rt.Context
	rules := input.Rules{ExtraBuffer: commandExtraTime(rt.HitPause, ctx), FreezeBuffer: rt.HitPause > 0, Legacy: !ctx.IkemenChar, AI: ctx.AILevel > 0}
	if held && endsPauseBuffered(state) {
		rules.FreezeBuffer = true
		rules.ExtraBuffer = max(rules.ExtraBuffer, 1)
	}
	return rules
}

// endsPauseBuffered is whether the running pause is in its last endcmdbuftime
// ticks: a SuperPause, else a Pause (char.go:13988-13999).
func endsPauseBuffered(state *match.TeamState) bool {
	if state.SuperTime > 0 {
		return state.SuperTime <= state.SuperEndCmdBufTime
	}
	return state.PauseTime > 0 && state.PauseTime <= state.PauseEndCmdBufTime
}

// jamAIInput is the keys of a computer's button jamming this tick, after its
// cheated command (input.go:2787-2790): none with AssertSpecial noaibuttonjam.
// The draws are the match's.
func jamAIInput(state *match.TeamState, rt *FighterRuntime) input.TickInput {
	if rt.Context.Asserted.Has("noaibuttonjam") {
		return input.TickInput{}
	}
	return advanceJam(state, rt)
}

// jamHelpers asks the computer's keys again for each helper of the player with
// keyctrl, right after the player's own (commandUpdate, char.go:13236-13320):
// the helper has a command list of its own, and its InputUpdate calls the
// player's AiInput.Update once more, which draws from the match's seed and
// moves the same counters, then reads the keys (input.go:2786-2790). A helper
// made this tick has no command update yet and keeps none.
// shortcut: helpers are visited in the order they were made, Ikemen GO's in
// the order of its helper slots, which a destroyed helper's slot reuse can
// change; a helper held by inputWait or noinput is not skipped.
func jamHelpers(state *match.TeamState, rt *FighterRuntime) {
	for h := range rt.Helpers {
		helper := &rt.Helpers[h]
		helper.jammed = helper.Context.KeyCtrl[0]
		if !helper.jammed {
			continue
		}
		helper.keys = input.TickInput{}
		if !helper.Context.Asserted.Has("noaibuttonjam") {
			helper.keys = advanceJam(state, rt)
		}
	}
}

// advanceJam is AiInput.Update on the player's counters, with the draws of
// the match, then the keys it holds.
func advanceJam(state *match.TeamState, rt *FighterRuntime) input.TickInput {
	ctx := &rt.Context
	ctx.RandSeed = state.RandSeed
	rt.AIJam.Update(float32(ctx.AILevel), ctx.RoundState == 2, func(lo, hi int32) int32 {
		return evaluator.RandomRange(ctx, lo, hi)
	})
	state.RandSeed = ctx.RandSeed
	return rt.AIJam.Input()
}

// firstCommandNamed is the first command of the file with that name, the one
// whose steps decide whether a cheated command reads true (Char.command, char.go:5343-5376).
func firstCommandNamed(f cmd.CommandFile, name string) (cmd.Command, bool) {
	for _, c := range f.Commands {
		if c.Name == name {
			return c, true
		}
	}
	return cmd.Command{}, false
}

// drawCheatCommand draws the command the computer is given as the tick begins
// (commandUpdate, char.go:13247-13252), for a fighter with an AILevel: while
// the round is fought, RandF32(0, aiLevel/2 + 32) above 32, then the index of
// one of its command names, by Rand(0, count - 1); else none. Both draws come
// from the match's seed, player by player, before anyone acts. A human
// (AILevel 0) draws nothing. The draw is made for a fighter whose keys do nothing too; it is
// given (cheatKept) to the commands that are updated.
func drawCheatCommand(state *match.TeamState, prog *FighterProgram, rt *FighterRuntime) string {
	ctx := &rt.Context
	if ctx.AILevel <= 0 || ctx.RoundState != 2 {
		return ""
	}
	cheated := ""
	ctx.RandSeed = state.RandSeed
	level := float32(ctx.AILevel)
	if evaluator.RandomFloat32(ctx, 0, level/2+32) > 32 {
		if names := cheatNames(prog); len(names) > 0 {
			cheated = names[evaluator.RandomRange(ctx, 0, int32(len(names)-1))]
		}
	}
	state.RandSeed = ctx.RandSeed
	return cheated
}

// cheatKept is the command the computer gave a fighter, as the fighter keeps it (cpucmd, char.go:13315) until its
// commands are updated again, one whose keys do nothing keeping its last (char.go:13280-13285). Only a command that
// can read true is kept: a player is not given one of a single key, a helper any (Char.command, char.go:5360-5370);
// the noaicheat flag is read with the trigger (Context.CommandReads).
func cheatKept(cheated string, f cmd.CommandFile, helper bool) string {
	first, ok := firstCommandNamed(f, cheated)
	if cheated == "" || !ok || !helper && !input.Cheatable(first) {
		return ""
	}
	return cheated
}

// cheatNames are the names the cheated command is drawn among: the commands
// of the character, then those of data/common.cmd it does not have.
func cheatNames(prog *FighterProgram) []string {
	names := input.DistinctNames(prog.Commands)
	for _, name := range prog.CommonCommandNames {
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}
