package engine

import (
	"slices"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/character/zss"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/statemachine"
	"github.com/openkakutou/engine/v2/zssexec"
)

// FighterProgram bundles one fighter's loaded character data needed to
// drive its own simulation each tick: its state definitions, its animation
// frames, and its command file for input recognition. Read-only and
// unchanged across a whole match -- loaded once, not threaded tick-to-tick
// (see FighterRuntime for what is).
//
// The states come in two formats, as in Ikemen GO where one state table
// holds both: States (.cns) and a compiled .zss script (see WithScripts and
// NewFighterProgramFromFiles). A state number defined in both resolves to
// States -- NewFighterProgramFromFiles drops the .cns definition when a .zss
// file defined it first, so that the first file in load order wins
// (decision 024).
type FighterProgram struct {
	States     map[int]cns.StateDef `json:"states"`
	Animations []air.Animation      `json:"animations"`
	Commands   cmd.CommandFile      `json:"commands"`
	// CommonCommands are the commands of data/common.cmd, which Ikemen GO appends to every character's command list: the
	// computer's cheated command is drawn among their names too, and the fighter steps those that have keys
	// (steppedCommands). A Tag fighter has them in Commands already.
	CommonCommands []cmd.Command `json:"commonCommands,omitempty"`
	// stepped is Commands with the commands of CommonCommands that have keys, built by WithCommonCommands from the
	// Commands that steppedFrom (its first) and steppedOwn (their number) tell.
	// remap is the [Remap] of the character's command file, which Ikemen GO applies to the commands of data/common.cmd as to its own
	// (compiler.go:8217-8268, ReadCommandSymbols with the same remap).
	remap       map[string]string
	stepped     cmd.CommandFile
	steppedFrom *cmd.Command
	steppedOwn  int

	// animIndex is Animations precomputed into a map keyed by Number, built
	// once by NewFighterProgram -- see .vibe/decisions/013. It stays nil on a FighterProgram built via a raw struct literal
	// (this package's own tests, integration_test.go) or JSON-decoded
	// directly (cmd/wasm's incoming request shape, whose field tags above
	// only ever populate Animations, never this unexported field); findAnimation
	// falls back to scanning Animations in that case, so neither of those
	// existing construction paths needs to change.
	animIndex map[int]air.Animation

	// cheats is the list of the commands the computer can be given, built once with the program (withCheatList). Nil on a
	// program built by a struct literal or decoded from JSON: cheatList then builds it on the spot.
	cheats []input.Cheat

	// compiled is States with each controller resolved once, built by
	// NewFighterProgram and WithStates -- see .vibe/decisions/042. It is nil
	// on a program built by a struct literal, and stale when States was
	// replaced by hand; compiledState compiles on the spot in both cases.
	compiled map[int]statemachine.CompiledState

	// Constants is the character's constants table (Const(name), and the
	// physics of backlog item 043), read from the .def's "cns" file by
	// LoadFighterProgram. Nil reads Ikemen GO's defaults. Not part of the
	// JSON request shape.
	Constants *evaluator.Constants `json:"-"`
	// LocalcoordWidth and LocalcoordHeight are the space the character is
	// written in, the .def's [Info] localcoord, filled by the loaders: its
	// positions, speeds, boxes and offsets are in it, and a consumer draws it
	// scaled by 320 / LocalcoordWidth (see decision 045). 0 reads 320 by 240,
	// as a program built by a struct literal. Not part of the JSON request
	// shape.
	LocalcoordWidth, LocalcoordHeight int `json:"-"`
	// IkemenVersion is the .def's [Info] ikemenversion, read as Ikemen GO's
	// ParseIkemenVersion does (common.go:931-945); all zero for a MUGEN
	// character. A request may give it as ikemenVersion.
	IkemenVersion [3]uint16 `json:"ikemenVersion,omitempty"`
	// Name and Author are the .def [Info] name and author, DisplayName the name shown, "" when the .def
	// gives none (it is then Name).
	Name, Author, DisplayName string `json:"-"`
	// MugenVersion is the .def's mugenversion as Ikemen GO's
	// ParseMugenVersion keeps it: 1.0 or 1.1, else 0.5 (WinMUGEN). The loader
	// writes it; a program built by hand that leaves it zero follows the rules
	// of Mugen 1.0, and a request may give it as mugenVersion.
	MugenVersion [2]uint16 `json:"mugenVersion,omitempty"`
	// CommonAnims are the animation numbers of the common fightfx file the game
	// draws F animations from. An Explod of an F animation outside them is not
	// made, as in Ikemen GO where such an explod is invalid (commitExplod,
	// char.go:7385-7394), and NumExplod does not count it. Nil, the default,
	// stands for a file the engine does not know: every F animation is made.
	// Not part of the JSON request shape.
	CommonAnims map[int]bool `json:"-"`
	// Sheet is the character's sprite file, for SpriteVar and DrawPal. Nil, the default, stands for a host that gives
	// none: they then read no sprite.
	Sheet evaluator.SpriteSheet `json:"-"`
	// CommonAnimLengths are the ticks each of them lasts, played once, 0 for one
	// that holds a frame forever: an explod of the common fightfx with a remove
	// time of -2 goes when its animation ends (char.go:2151). Without it (nil) such
	// an explod stays until something else removes it.
	CommonAnimLengths map[int]int `json:"-"`
	// GoFxAnimLengths are the same for the animations of data/gofx/gofx.def, that a character's code calls with
	// GO before their number. Nil, the default, stands for a host that has none: such an explod is not made, and
	// is reported in Unsupported as "explod:gofx".
	GoFxAnimLengths map[int]int `json:"-"`

	// script is the compiled .zss of the character, set by WithScripts; the
	// zero value defines no state. Unexported like animIndex: a program
	// decoded from JSON has none until the caller runs WithScripts.
	script zssexec.CompiledScript
}

// WithScripts returns p with scripts, the character's .zss files in load
// order (Ikemen GO: st, stN, then stcommon), compiled once so that Tick does
// not parse them. Their Statedefs join p's state table, and a Function is
// shared by every script, the first loaded winning even over the common
// file's (Ikemen GO src/compiler.go:8500-8503, "the first loaded one
// overrides others"). A parse error in a block is reported when that block is
// entered, naming it (zssexec.CompiledScript.Errors lists them all).
func (p FighterProgram) WithScripts(scripts []zss.Script) FighterProgram {
	var all zss.Script
	for _, script := range scripts {
		all.Blocks = append(all.Blocks, script.Blocks...)
	}
	p.script = zssexec.CompileWith(all, p.Constants)
	return p
}

// StateFile is one state file of a character in load order: either .cns
// states (States) or a .zss script (Script, when not nil).
type StateFile struct {
	States []cns.StateDef
	Script *zss.Script
}

// NewFighterProgramFromFiles builds a FighterProgram from the character's
// state files in Ikemen GO's load order -- every "st" and "stN", the .cmd,
// then "stcommon" (src/compiler.go:8776-8798) -- mixing .cns and .zss. The
// first definition of a state number wins whatever its format, as Ikemen GO
// skips a state already declared (:7538-7539, and in stateCompileZSS for a
// non-negative state: `if _, ok := states[c.stateNo]; !ok || c.stateNo < 0`).
//
// A negative state a .zss file defines keeps the controllers of every file
// that defines it, in file order, and runs them one after the other (:8466-
// 8467); a negative .cns state follows the rule above.
// shortcut: Ikemen GO also appends a negative .cns state for a character
// flagged ikemenversion; here a later one is dropped.
func NewFighterProgramFromFiles(files []StateFile, animations []air.Animation, commands cmd.CommandFile) FighterProgram {
	prog := newFighterProgramFromFiles(files, animations, commands, nil)
	return prog.WithStates(prog.States)
}

// newFighterProgramFromFiles is NewFighterProgramFromFiles for a character
// with constants, which a .zss Statedef numbered by an expression needs
// (zssexec.CompileWith). The .cns states are not resolved yet (WithStates
// does it): a loader resolves them once, after the checks that may change them.
func newFighterProgramFromFiles(files []StateFile, animations []air.Animation, commands cmd.CommandFile, consts *evaluator.Constants) FighterProgram {
	states := map[int]cns.StateDef{}
	zssNumbers := map[int]bool{}
	var scripts []zss.Script
	for _, f := range files {
		if f.Script != nil {
			scripts = append(scripts, *f.Script)
			for _, b := range f.Script.Blocks {
				if _, inCns := states[b.Number]; b.Kind == zss.BlockKindStatedef && b.NumberRaw == "" && !inCns {
					zssNumbers[b.Number] = true
				}
			}
			continue
		}
		for _, def := range f.States {
			if _, exists := states[def.Number]; exists || zssNumbers[def.Number] {
				continue
			}
			// A parsed header that writes no optional field has a nil Written
			// (cns.StateDef): it omitted ctrl and anim, which then keep their
			// value; only a hand-built StateDef falls back to its typed fields.
			if def.Written == nil {
				def.Written = map[string]string{}
			}
			states[def.Number] = def
		}
	}
	prog := FighterProgram{States: states, Animations: animations, Commands: input.Remapped(commands), remap: commands.Remap, animIndex: indexAnimations(animations)}
	prog.Constants = consts
	return prog.withCheatList().WithScripts(scripts)
}

// hasState reports whether number is defined in either format: the check of
// every ChangeState target, as Ikemen GO changes state in one table.
func (p FighterProgram) hasState(number int) bool {
	_, ok := p.stateHeader(number)
	return ok
}

// programStates is the evaluator.StateLookup of a program.
type programStates struct{ program FighterProgram }

func (s programStates) HasState(number int) bool { return s.program.hasState(number) }

// stepEffects is what running a state reports besides the Context it updated.
type stepEffects struct {
	// HasHitDef reports whether a HitDef controller applied; HitDef is the
	// last one that ran, the same shape for both formats.
	HasHitDef    bool
	HitDef       cns.Controller
	Sounds       []evaluator.SoundEvent
	Unsupported  []string
	SkippedCalls []string // .zss only
	Warnings     []string
	// Stopped is that a change of state ended the run (statemachine.Effects.Stopped).
	Stopped bool
}

// stepIn runs the controllers of state number against *ctx -- the .cns
// StateDef or the .zss Statedef block, whichever the program defines --
// outside a hit pause, or, when frozen, only what ignorehitpause lets run.
// A negative state a .cns file and a later .zss file both define runs the
// .cns controllers, then the .zss ones unless they changed the state
// (Ikemen GO appends the .zss file's, compiler.go:8466-8467).
// A Context is several kilobytes: a state that changes to itself hundreds of
// times in one tick (followChanges) is run on the Context itself, never on
// copies. When it fails *ctx may be partly updated.
func (p FighterProgram) stepIn(ctx *evaluator.Context, number int, frozen bool) (stepEffects, error) {
	return p.stepInFollowing(ctx, number, frozen, nil)
}

// stepInFollowing is stepIn for the run of the current state, where a ChangeState with continue = 1 enters the new
// state at once: follow does it (statemachine.RunCompiledFollowing, zssexec.RunStateFollowing).
func (p FighterProgram) stepInFollowing(ctx *evaluator.Context, number int, frozen bool, follow func() error) (stepEffects, error) {
	// The four calls are written out, not picked through a function
	// variable: an indirect call makes p.hasState escape, one allocation per
	// call (decision 009's discipline).
	if _, ok := p.States[number]; ok {
		if number < 0 && p.script.Defines(number) {
			return p.stepAppended(ctx, number, frozen)
		}
		return p.stepStates(ctx, number, frozen, follow)
	}
	// An empty state has no controllers: it runs as nothing, as in Ikemen GO
	// (the state is a StateBytecode with no controllers, char.go:6884-6887).
	if !p.hasState(number) {
		return stepEffects{}, nil
	}
	return p.stepScript(ctx, number, frozen, follow)
}

// stepStates runs state number of the .cns table.
func (p FighterProgram) stepStates(ctx *evaluator.Context, number int, frozen bool, follow func() error) (stepEffects, error) {
	def := p.States[number]
	ctx.RanHitDefs = nil
	r, err := statemachine.RunCompiledFollowing(ctx, p.compiledState(number, def), p.hasState, frozen, follow)
	ctx.TurnSounds = append(ctx.TurnSounds, r.Sounds...)
	out := stepEffects{Unsupported: r.Unsupported, Warnings: r.Warnings, Stopped: r.Stopped}
	// The HitDefs ran at their place, their numbers evaluated there; the last wins
	// (bytecode.go:8631-8650).
	if n := len(ctx.RanHitDefs); n > 0 {
		out.HitDef, out.HasHitDef = ctx.RanHitDefs[n-1], true
	}
	ctx.RanHitDefs = nil
	return out, err
}

// compiledState is the resolved form of state number, def being its entry in
// States. A program built without NewFighterProgram, or whose States was
// replaced since, has none that matches def: it is compiled here, at every
// run, which only tests and hand-built programs pay.
func (p FighterProgram) compiledState(number int, def cns.StateDef) statemachine.CompiledState {
	compiled, ok := p.compiled[number]
	if ok && compiled.Matches(def) {
		return compiled
	}
	return statemachine.Compile(number, def)
}

// WithStates returns p with its .cns states replaced by states, resolved
// again. Assigning States directly runs the new states as well, compiled at
// every run.
func (p FighterProgram) WithStates(states map[int]cns.StateDef) FighterProgram {
	return p.withStates(states, evaluator.NewParseMemo())
}

// withStates is WithStates reading the parse of each trigger from memo, which
// the loader's check of what Ikemen GO refuses has filled.
func (p FighterProgram) withStates(states map[int]cns.StateDef, memo *evaluator.ParseMemo) FighterProgram {
	p.States = states
	p.compiled = statemachine.CompileStatesWith(states, memo)
	return p
}

// stepScript runs state number of the .zss script on *ctx, where it stands.
func (p FighterProgram) stepScript(ctx *evaluator.Context, number int, frozen bool, follow func() error) (stepEffects, error) {
	var r zssexec.Effects
	var err error
	ctx.RanHitDefs = nil
	if frozen {
		r, err = zssexec.RunStateDuringHitPauseFollowing(ctx, number, p.script, p.hasState, follow)
	} else {
		r, err = zssexec.RunStateFollowing(ctx, number, p.script, p.hasState, follow)
	}
	if err != nil {
		return stepEffects{}, err
	}
	ctx.RanHitDefs = nil
	ctx.TurnSounds = append(ctx.TurnSounds, r.Sounds...)
	return stepEffects{HasHitDef: r.HasHitDef, HitDef: r.HitDef, Unsupported: r.Unsupported, SkippedCalls: r.SkippedCalls, Warnings: r.Warnings, Stopped: r.Stopped}, nil
}

// stepAppended runs the negative state number defined by both formats: its
// .cns controllers, then its .zss ones unless the .cns ones changed the state.
// ctx.StateChanged, which an earlier negative state may have set, is kept.
func (p FighterProgram) stepAppended(ctx *evaluator.Context, number int, frozen bool) (stepEffects, error) {
	changedBefore := ctx.StateChanged
	ctx.StateChanged = false
	out, err := p.stepStates(ctx, number, frozen, nil)
	if err != nil {
		return stepEffects{}, err
	}
	if !ctx.StateChanged {
		// Cloned: the script step reuses the buffer the .cns step reported in.
		first := out
		first.Unsupported = slices.Clone(out.Unsupported)
		out, err = p.stepScript(ctx, number, frozen, nil)
		if err != nil {
			return stepEffects{}, err
		}
		out.Warnings = append(first.Warnings, out.Warnings...)
		out.Unsupported = appendMissing(first.Unsupported, out.Unsupported)
		if !out.HasHitDef {
			out.HasHitDef, out.HitDef = first.HasHitDef, first.HitDef
		}
	}
	ctx.StateChanged = ctx.StateChanged || changedBefore
	return out, nil
}

// NewFighterProgram builds a FighterProgram with its animation lookup
// precomputed once, so tickFighter's per-tick findAnimation call is an O(1)
// map lookup instead of an O(n) scan over animations for the rest of the
// match -- see decision 013. Precomputing once here, rather than
// lazily on first lookup, matters because tickFighter performs exactly one
// lookup per fighter per tick: building the index on that same call would
// cost strictly more (build once *and* look up) than the scan it replaces,
// so the index must be built outside the tick loop, at load time, to pay
// off at all.
//
// When animations contains more than one entry with the same Number, the
// first one (in slice order) is the one findAnimation returns -- matching
// the original linear scan's own first-match behavior on the same
// malformed input, not silently flipped to last-occurrence-wins by a naive
// overwriting map-build loop.
func NewFighterProgram(states map[int]cns.StateDef, animations []air.Animation, commands cmd.CommandFile) FighterProgram {
	return FighterProgram{
		States:     states,
		Animations: animations,
		Commands:   input.Remapped(commands),
		remap:      commands.Remap,
		animIndex:  indexAnimations(animations),
		compiled:   statemachine.CompileStates(states),
	}.withCheatList()
}

// indexAnimations is animations by number, the first of a number winning.
func indexAnimations(animations []air.Animation) map[int]air.Animation {
	index := make(map[int]air.Animation, len(animations))
	for _, a := range animations {
		if _, exists := index[a.Number]; exists {
			continue
		}
		index[a.Number] = a
	}
	return index
}

// animationTable is the animations by number the evaluator reads
// (Context.Anims): the precomputed index, or one built now for a program made
// without NewFighterProgram.
func (p FighterProgram) animationTable() map[int]air.Animation {
	if p.animIndex != nil {
		return p.animIndex
	}
	return indexAnimations(p.Animations)
}

// fighterPrograms are the programs a fighter's tick reads: its own, and its
// opponent's, whose states it runs in a custom state (p2stateno,
// TargetState) and whose animation it shows after ChangeAnim2 (Ikemen GO's
// ss.sb.playerNo and animPN). all is the program of every slot of the match, nil for a caller that has two: the
// states of a player that a SelfState names are read there, not in the opponent's (selfState, v1.0.0, char.go:6762-6772).
type fighterPrograms struct {
	own, opp FighterProgram
	all      *[match.MaxPlayers]FighterProgram
}

// states is the program whose states the fighter is running.
func (p fighterPrograms) states(ctx *evaluator.Context) FighterProgram {
	if !ctx.InOpponentStates {
		return p.own
	}
	if p.all != nil && ctx.StateOwner >= 0 && ctx.StateOwner < len(p.all) {
		return p.all[ctx.StateOwner]
	}
	return p.opp
}

// anims is the program whose animation the fighter shows.
func (p fighterPrograms) anims(ctx *evaluator.Context) FighterProgram {
	if ctx.AnimFromOpponent {
		return p.opp
	}
	return p.own
}

// appendMissing appends to dst each of src's names it does not hold yet.
func appendMissing(dst, src []string) []string {
	for _, name := range src {
		if !slices.Contains(dst, name) {
			dst = append(dst, name)
		}
	}
	return dst
}

// findAnimation returns the Animation in prog whose Number matches number,
// or the zero Animation (no frames) if none matches -- a fighter whose
// current Anim references data its own FighterProgram doesn't carry simply
// contributes no Clsn boxes for that tick, the same "no error path, only
// geometry over whatever's there" stance hitdetect.Detect itself already
// takes on a frame with no boxes at all.
//
// Uses prog's precomputed animIndex (see NewFighterProgram) when present;
// falls back to a linear scan over prog.Animations for a FighterProgram
// built via a raw struct literal or decoded straight from JSON, neither of
// which populates animIndex.
func findAnimation(prog FighterProgram, number int) air.Animation {
	if prog.animIndex != nil {
		return prog.animIndex[number]
	}
	for _, a := range prog.Animations {
		if a.Number == number {
			return a
		}
	}
	return air.Animation{}
}

// currentFrame returns the Frame of anim active at animTime ticks since
// anim started playing, honoring anim's LoopStart once its sequence has
// played through once. A frame whose Time is zero or negative holds
// indefinitely -- MUGEN/Ikemen's own "-1 = infinite" convention for a
// frame's duration, generalized here to "non-positive" so a malformed
// zero-duration frame can never make this function loop forever. Returns
// the zero Frame if anim has no frames at all.
func currentFrame(anim air.Animation, animTime int) air.Frame {
	if len(anim.Frames) == 0 {
		return air.Frame{}
	}
	elem, _ := evaluator.ElementAt(anim, animTime)
	return anim.Frames[elem]
}
