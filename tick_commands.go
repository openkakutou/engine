package engine

import (
	"slices"
	"strings"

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
		cheat := drawCheatCommand(state, &programs[runtimes[i].stateOwner(i)], &runtimes[i])
		if runtimes[i].JamAI && runtimes[i].Context.AILevel > 0 {
			r.inputs[i] = jamAIInput(state, &runtimes[i])
			jamHelpers(state, &runtimes[i])
		}
		r.keys[i] = r.inputs[i]
		if ignoresKeys(&runtimes[i].Context, &runtimes[i].Context) {
			r.keys[i] = input.TickInput{}
		}
		stepCommands(state, programs, runtimes, &r.keys, i, cheat, r.cfg.Tick)
		stepHelperCommands(state, programs, i, &runtimes[i], cheat, r.inputs[i], r.cfg.Tick)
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
func stepCommands(state *match.TeamState, programs *[match.MaxPlayers]FighterProgram, runtimes *[match.MaxPlayers]FighterRuntime, inputs *[match.MaxPlayers]input.TickInput, i int, cheat int, tick int) {
	rt := &runtimes[i]
	held := pausedFor(state, rt.SuperMoveTime, rt.PauseMoveTime)
	ctx := &commandCtx
	defer clearContext(ctx)
	*ctx = rt.Context
	givesP2(state, runtimes, i, p2Slot(state, runtimes, i), ctx)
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
		rt.Input, rt.Context.ActiveCommands = input.StepWith(rt.Input, tick, ctx.Facing, inputs[i], programs[i].steppedCommands(), commandRules(state, rt, held))
		rt.Context.CheatCommand = cheat
		stepOtherLists(state, programs, rt, i, tick, held)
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

// forgetKeys empties the keys and the commands of a player or helper whose keys do nothing, in every list it holds
// (BufReset of each, char.go:13280-13285).
func (rt *FighterRuntime) forgetKeys() {
	rt.Input, rt.Context.ActiveCommands = rt.Input.Emptied(), map[string]bool{}
	for slot := range rt.OtherInputs {
		rt.OtherInputs[slot] = rt.OtherInputs[slot].Emptied()
		rt.Context.OtherCommands[slot] = nil
	}
}

// stepOtherLists steps the commands of every player present but the one in slot, for the fighter rt of that player (or
// its keyctrl helper), after its own list: the lists a trigger of a MUGEN character's states reads when the fighter runs
// them (v1.0.0 steps them all, all the time, char.go:13306-13312). They share the buffer of its own list, as in v1.0.0
// (compiler.go:8209-8214), and its rules but for the quirks of a MUGEN command, which the version of the character of
// the list decides when the file is read (compiler.go:8333-8335).
func stepOtherLists(state *match.TeamState, programs *[match.MaxPlayers]FighterProgram, rt *FighterRuntime, slot, tick int, held bool) {
	rules := commandRules(state, rt, held)
	for other := range programs {
		if other == slot || !state.IsPresent(other) {
			continue
		}
		_, ikemen := programs[other].versions()
		rules.Legacy = !ikemen
		rt.OtherInputs[other], rt.Context.OtherCommands[other] = input.StepShared(rt.OtherInputs[other], rt.Input, tick, programs[other].steppedCommands(), rules)
	}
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
func stepHelperCommands(state *match.TeamState, programs *[match.MaxPlayers]FighterProgram, slot int, rt *FighterRuntime, cheat int, in input.TickInput, tick int) {
	prog := &programs[slot]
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
			h.Input, h.Context.ActiveCommands = input.StepWith(h.Input, tick, h.Context.Facing, keys, prog.steppedCommands(), rules)
			stepOtherLists(state, programs, &h.FighterRuntime, slot, tick, held)
			h.Context.CheatCommand = cheat
		}
		h.Input.HeldTimes(evaluator.InputTimeKeys, h.Context.InputTimes[:])
		h.basicKeys = keys.Directions(h.Context.Facing)
	}
}

// ownCommandRules is how the commands of the fighter's own list buffer, without a pause.
func ownCommandRules(rt *FighterRuntime) input.Rules {
	ctx := &rt.Context
	return input.Rules{ExtraBuffer: commandExtraTime(rt.HitPause, ctx), FreezeBuffer: rt.HitPause > 0, Legacy: !ctx.IkemenChar, AI: ctx.AILevel > 0}
}

// commandRules is how the commands of a player or helper buffer this tick, held telling
// that a pause holds it.
func commandRules(state *match.TeamState, rt *FighterRuntime, held bool) input.Rules {
	rules := ownCommandRules(rt)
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

// steppedCommands is the command file the fighter reads its keys with: its own commands, and those of data/common.cmd
// that have a step (TagShiftBack, TagShiftFwd), which every character has (compiler.go:8189-8203). The others are blank
// (input.go:2031-2036) and never read true: they are left out of the lists that are stepped every tick, as they are
// left out of no name the computer draws.
func (p FighterProgram) steppedCommands() cmd.CommandFile {
	own := p.Commands.Commands
	if len(p.stepped.Commands) == 0 || len(own) != p.steppedOwn || p.stepped.Defaults != p.Commands.Defaults {
		return p.Commands
	}
	if len(own) > 0 && &own[0] != p.steppedFrom {
		return p.Commands
	}
	return p.stepped
}

// withSteppedCommands builds the command file steppedCommands gives, once, when the common commands are set.
func (p FighterProgram) withSteppedCommands() FighterProgram {
	p.stepped, p.steppedOwn, p.steppedFrom = cmd.CommandFile{}, 0, nil
	var keyed []cmd.Command
	for _, c := range p.CommonCommands {
		if strings.TrimSpace(c.Input) != "" {
			keyed = append(keyed, c)
		}
	}
	if len(keyed) == 0 {
		return p
	}
	keyed = input.Remapped(cmd.CommandFile{Remap: p.remap, Commands: keyed}).Commands
	own := p.Commands.Commands
	p.stepped = p.Commands
	p.stepped.Commands = append(slices.Clone(own), keyed...)
	p.steppedOwn = len(own)
	if len(own) > 0 {
		p.steppedFrom = &own[0]
	}
	return p
}

// withCheatList is p with the list of the commands the computer can be given, built from its Commands and
// CommonCommands: once, with the program.
func (p FighterProgram) withCheatList() FighterProgram {
	p.cheats = input.CheatList(p.Commands, p.CommonCommands)
	return p
}

// WithCommonCommands returns p with the commands of data/common.cmd that Ikemen GO appends to its command list, which the
// computer's cheated command is drawn among (see FighterProgram.CommonCommands); the list is built again.
func (p FighterProgram) WithCommonCommands(common []cmd.Command) FighterProgram {
	p.CommonCommands = common
	return p.withSteppedCommands().withCheatList()
}

// cheatList is the list of the commands the computer can be given with the program p: the one built with it, else, for
// a program of a struct literal, built on the spot.
func (p FighterProgram) cheatList() []input.Cheat {
	if p.cheats != nil {
		return p.cheats
	}
	return input.CheatList(p.Commands, p.CommonCommands)
}

// drawCheatCommand draws the command the computer is given as the tick begins
// (commandUpdate, char.go:13247-13252), for a fighter with an AILevel: while
// the round is fought, RandF32(0, aiLevel/2 + 32) above 32, then the index of
// one of the commands of owner, the program whose states the player runs
// (root.cmd[root.ss.sb.playerNo], char.go:13249), by Rand(0, count - 1); else none.
// It returns that index plus 1, 0 for none, as Context.CheatCommand keeps it.
// Both draws come from the match's seed, player by player, before anyone acts. A human
// (AILevel 0) draws nothing. The draw is made for a fighter whose keys do nothing too; it is
// given to the commands that are updated, and read in the list of whoever reads it (Context.CommandReads).
func drawCheatCommand(state *match.TeamState, owner *FighterProgram, rt *FighterRuntime) int {
	ctx := &rt.Context
	if ctx.AILevel <= 0 || ctx.RoundState != 2 {
		return 0
	}
	cheated := 0
	ctx.RandSeed = state.RandSeed
	level := float32(ctx.AILevel)
	if evaluator.RandomFloat32(ctx, 0, level/2+32) > 32 {
		if count := len(owner.cheatList()); count > 0 {
			cheated = int(evaluator.RandomRange(ctx, 0, int32(count-1))) + 1
		}
	}
	state.RandSeed = ctx.RandSeed
	return cheated
}
