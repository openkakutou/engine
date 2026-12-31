package engine

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/character/zss"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/physics"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/engine/v2/statemachine"
	"github.com/openkakutou/engine/v2/zssexec"
	"github.com/openkakutou/stage"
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
	// CommonCommandNames are the names of data/common.cmd, which Ikemen GO
	// appends to every character's command list: the computer's cheated command
	// is drawn among them too. A Tag fighter has them in Commands already.
	CommonCommandNames []string `json:"commonCommandNames,omitempty"`

	// animIndex is Animations precomputed into a map keyed by Number, built
	// once by NewFighterProgram -- see .vibe/decisions/013. It stays nil on a FighterProgram built via a raw struct literal
	// (this package's own tests, integration_test.go) or JSON-decoded
	// directly (cmd/wasm's incoming request shape, whose field tags above
	// only ever populate Animations, never this unexported field); findAnimation
	// falls back to scanning Animations in that case, so neither of those
	// existing construction paths needs to change.
	animIndex map[int]air.Animation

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
	prog := FighterProgram{States: states, Animations: animations, Commands: input.Remapped(commands), animIndex: indexAnimations(animations)}
	prog.Constants = consts
	return prog.WithScripts(scripts)
}

// entryHeader is a Statedef header as enterState applies it.
type entryHeader struct {
	cns.StateDef
	// script reports a .zss header (zssexec.Header): every value field it
	// writes is in HeaderExprs, so an absent ctrl was omitted. A .cns
	// StateDef cannot tell an omitted ctrl from "ctrl = 0".
	script bool
}

// stateHeader returns the header of state number -- a .zss Statedef's
// header converted (zssexec.Header) -- and whether the program defines it in
// either format. A state the program does not define gets the header of
// Ikemen GO's empty state: state type, move type and physics "unchanged"
// (ST_U, MT_U, char.go:6884-6887) and nothing else written.
func (p FighterProgram) stateHeader(number int) (entryHeader, bool) {
	if def, ok := p.States[number]; ok {
		return entryHeader{StateDef: def}, true
	}
	def, ok := p.script.Header(number)
	if !ok {
		return entryHeader{StateDef: emptyStateDef(number)}, false
	}
	return entryHeader{StateDef: def, script: true}, true
}

// emptyStateDef is the header of the empty state a change to state number
// enters when the character lacks it. Written is non-nil and empty so no
// field (ctrl, anim) reads as written.
func emptyStateDef(number int) cns.StateDef {
	return cns.StateDef{
		Number:   number,
		Type:     "U",
		MoveType: "U",
		Physics:  "U",
		Written:  map[string]string{},
	}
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
	// The four calls are written out, not picked through a function
	// variable: an indirect call makes p.hasState escape, one allocation per
	// call (decision 009's discipline).
	if _, ok := p.States[number]; ok {
		if number < 0 && p.script.Defines(number) {
			return p.stepAppended(ctx, number, frozen)
		}
		return p.stepStates(ctx, number, frozen)
	}
	// An empty state has no controllers: it runs as nothing, as in Ikemen GO
	// (the state is a StateBytecode with no controllers, char.go:6884-6887).
	if !p.hasState(number) {
		return stepEffects{}, nil
	}
	return p.stepScript(ctx, number, frozen)
}

// stepStates runs state number of the .cns table.
func (p FighterProgram) stepStates(ctx *evaluator.Context, number int, frozen bool) (stepEffects, error) {
	def := p.States[number]
	ctx.RanHitDefs = nil
	r, err := statemachine.RunCompiledInPlace(ctx, p.compiledState(number, def), p.hasState, frozen)
	ctx.TurnSounds = append(ctx.TurnSounds, r.Sounds...)
	out := stepEffects{Unsupported: r.Unsupported, Warnings: r.Warnings}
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

// stepScript runs state number of the .zss script.
func (p FighterProgram) stepScript(ctx *evaluator.Context, number int, frozen bool) (stepEffects, error) {
	var r zssexec.Result
	var err error
	ctx.RanHitDefs = nil
	if frozen {
		r, err = zssexec.StepStateDuringHitPause(*ctx, number, p.script, p.hasState)
	} else {
		r, err = zssexec.StepState(*ctx, number, p.script, p.hasState)
	}
	if err != nil {
		return stepEffects{}, err
	}
	*ctx = r.Context
	ctx.RanHitDefs = nil
	ctx.TurnSounds = append(ctx.TurnSounds, r.Sounds...)
	return stepEffects{HasHitDef: r.HasHitDef, HitDef: r.HitDef, Unsupported: r.Unsupported, SkippedCalls: r.SkippedCalls, Warnings: r.Warnings}, nil
}

// stepAppended runs the negative state number defined by both formats: its
// .cns controllers, then its .zss ones unless the .cns ones changed the state.
// ctx.StateChanged, which an earlier negative state may have set, is kept.
func (p FighterProgram) stepAppended(ctx *evaluator.Context, number int, frozen bool) (stepEffects, error) {
	changedBefore := ctx.StateChanged
	ctx.StateChanged = false
	out, err := p.stepStates(ctx, number, frozen)
	if err != nil {
		return stepEffects{}, err
	}
	if !ctx.StateChanged {
		// Cloned: the script step reuses the buffer the .cns step reported in.
		first := out
		first.Unsupported = slices.Clone(out.Unsupported)
		out, err = p.stepScript(ctx, number, frozen)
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
		animIndex:  indexAnimations(animations),
		compiled:   statemachine.CompileStates(states),
	}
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

// FighterRuntime is one fighter's evolving simulation state, threaded
// tick-to-tick by the caller -- the same "caller threads it, this package
// holds no hidden state of its own" convention every other engine package
// with per-tick carried state already follows (evaluator.Context via
// statemachine, input.State via input.Step, combat.ComboState via
// combat.ApplyHits). Build the first one with NewFighterRuntime.
type FighterRuntime struct {
	Context evaluator.Context
	Input   input.State
	Combo   combat.ComboState
	// HitPause is the attacker's remaining frozen ticks after a landed
	// hit (HitDef pausetime[0]), counted down as the tick ends; each tick
	// copies it to Context.HitPauseTime for the HitPauseTime trigger. The defender's shake,
	// Context.GetHit.HitShakeTime, freezes nothing. See .vibe/decisions/018
	// and 039.
	HitPause int
	// shownFrom is where the movement of the tick started of a char that moved of its own
	// (movedAlone): showMovement goes from there.
	shownFrom  match.Position
	movedAlone bool
	// Unsupported is the controller types that fired unimplemented in the
	// last tick this runtime went through, in a buffer reused tick after
	// tick so reporting allocates nothing once it has grown. TickResult
	// exposes it: read it before the next Tick, which overwrites it.
	Unsupported []string
	// SkippedCalls is the .zss calls skipped in the last tick (undefined
	// function, wrong argument or return count), in a buffer reused like
	// Unsupported.
	SkippedCalls []string
	// HitDef is the fighter's active HitDef, armed when its controller runs
	// and kept while Context.HitDefAttr is (a state change without
	// hitdefpersist clears both). HitDefHits has a bit set for each slot it
	// has hit, as Ikemen GO's hitdefTargets keeps a HitDef from hitting the
	// same fighter twice (char.go:869, 11193-11195); every bit is set once a
	// HitOnce HitDef has hit. HitDefSide is the HitDef's teamside, its
	// fighter's own unless the HitDef gives one.
	HitDef     cns.Controller
	HitDefHits uint8
	HitDefSide match.Side
	// hitDefHelpers are the helpers it has hit, hitDefOwner the slot whose state it was run
	// from (statePN), and parsedHitDef its parameters (hitParams).
	hitDefHelpers []evaluator.TargetRef
	hitDefOwner   int
	parsedHitDef  *combat.HitDefParams
	// Projectiles are the fighter's live projectiles, its helpers' included.
	Projectiles []Projectile
	// Helpers are the player's helpers; NextHelper numbers them.
	Helpers    []Helper
	NextHelper int
	// hooks is what the callbacks of the player's turns and its helpers' need (one for its life).
	hooks *turnHooks
	// Explods are the player's and its helpers' live explods.
	Explods []Explod
	// PauseMoveTime and SuperMoveTime are the ticks the fighter still moves
	// during a Pause and a SuperPause it started.
	PauseMoveTime, SuperMoveTime int
	// reversed is a fighter a ReversalDef has hit since it was last in a hit
	// state (hittmp -1, char.go:14339-14341).
	reversed bool
	// JamAI asks Tick to give a fighter with an AILevel the keys of Ikemen GO's
	// button jamming (input.AIJam) in place of its input, drawing them from the
	// match's seed in the real program's order; AIJam holds its counters.
	JamAI bool
	AIJam input.AIJam
	// departed are the helpers destroyed this tick that still have explods
	// to make or change: their Explod controllers ran before DestroySelf, and
	// Ikemen GO keeps what they made (destroySelf, char.go:7125-7138). tickExplods
	// spends them.
	departed []Helper
	// departedAsserted are the flags the helpers destroyed this tick had asserted in it: the
	// global ones hold for the tick whoever set them (sys.specialFlag).
	departedAsserted evaluator.AssertFlags
	// given are the flags the AssertSpecial of others gave the fighter in this tick, before its turn.
	given givenFlags
	// turnTaken is whether the fighter has had its turn in this tick.
	turnTaken bool
	// flagsKept are the flags of the tick before it still has while its turn is to come (awaitTurn).
	flagsKept evaluator.AssertFlags
	// leftTexts are the texts of the helpers destroyed since, which stay until their time is over.
	leftTexts []evaluator.Text
	// leftColours are the colours of destroyed helpers that what they made is still drawn with.
	leftColours []heldColours
	// departedCuts are the SoundCuts of the helpers destroyed this tick.
	departedCuts []helperSoundCuts
	// gotHit is a hit taken in this tick's hit detection (CSF_gethit).
	gotHit bool
	// downHitOffset is a hit that throws up the fighter, lying on the ground: its next movement lowers it.
	downHitOffset bool
	// gotHitTick is CSF_gethit, set when a hit lands (char.go:11958): the explods of the
	// tick (removeongethit) and the fighter's binds read it. It is reset before the
	// fighter next acts, or, for one held by a pause or a hit pause (its hit caught by a
	// HitOverride keepstate), whose TargetDrop reads it too, before the next hit
	// detection (char.go:12350, 14966).
	gotHitTick bool
	// prepared is the state change of the walk, jump, crouch or guard the
	// fighter's keys give it this tick (basicActions), made known to the
	// fighter that acts before it: Ikemen GO does it for every fighter before
	// any acts (actionPrepare, char.go:12279-12345). Nil when there is none;
	// set by the commands' update of each tick.
	prepared *preparedChange
	// unborn is a helper that has not acted yet: no pause holds its first action (its cmd is nil,
	// v1.0.0, char.go:11717-11731, 12524-12536).
	unborn bool
	// holdsPlayersBack is a helper without keyctrl whose player holds back: it guards with the keys of its player, though
	// it reads none of them (Helper.backHeld).
	holdsPlayersBack bool
	// What the hit detection of the tick reads as it was before its first hit (hitPhase):
	// hitTmp is Ikemen GO's hittmp, fellBefore the fall flag (prevfallflag), acts that
	// neither a pause nor a hit pause held the fighter (acttmp > 0), hitActive that its move
	// type was not I (char.go:12984).
	hitTmp     int
	fellBefore bool
	acts       bool
	hitActive  bool
	// tradeLost is a throw that lost its draw against another in the tick (atktmp = -1); hitBefore and
	// helpersHitBefore are HitDefHits and the length of hitDefHelpers as the tick's hits begin.
	tradeLost bool
	// reversalStood is that the fighter's ReversalDef was not spent before the tick's hits, nor by a
	// reversal once those have landed.
	reversalStood    bool
	hitBefore        uint8
	helpersHitBefore int
	// changing is a change of state waiting to be entered (stchtmp): one that waited before
	// the hits, or a p1stateno's or p2stateno's, but not the get-hit state of a hit, which
	// Ikemen GO asks for once all have landed.
	changing bool
	// hitMoveType is the move type as the tick's hits read it (ss.moveType): the one the char has
	// once it has acted, H from the hit that sends it into a custom state.
	hitMoveType byte
	// inputStepped is set when the tick's commands were updated before anyone
	// acted (stepCommands), for tickFighter to take as they are.
	inputStepped bool
	// heldByPause is a Pause or SuperPause holding the fighter this tick
	// (pauseBool, char.go:12287-12299), set as its turn comes.
	heldByPause bool
	// koEchoTimer counts the ticks since the KO of a character with ko.echo, from 1; 0: no echo (koEcho).
	koEchoTimer int
	// shown is the animation frame its boxes are those of since the fighter last acted, once
	// hasShown: in a pause or a hit pause they stay those of that tick, though the animation
	// stepped once more at its end (curFrame, char.go:12607-12610, 13055-13061).
	shown    air.Frame
	hasShown bool
	// animStep is set when the fighter acted this tick: its animation steps
	// when the tick ends, once everyone has acted (stepAnimations).
	animStep bool
}

// NewFighterRuntime builds a fresh FighterRuntime for a fighter entering
// states[fighter.StateNo] for the first time -- typically match start or a
// round reset (see round.ResetRound). The fighter enters the state as Tick
// enters any later one (enterState), then gets control as the round starts
// (Ikemen GO system.go:3364, setSCF(SCF_ctrl, true) as the intro ends).
//
// Returns a descriptive error, rather than a runtime built against a
// nonexistent state, if fighter.StateNo is not present in states.
func NewFighterRuntime(fighter match.FighterState, states map[int]cns.StateDef) (FighterRuntime, error) {
	def, ok := states[fighter.StateNo]
	if !ok {
		return FighterRuntime{}, fmt.Errorf("engine: NewFighterRuntime: state %d not found in loaded character", fighter.StateNo)
	}

	ctx := evaluator.Context{FighterState: fighter, StageBound: true}
	if _, err := enterState(&ctx, entryHeader{StateDef: def}); err != nil {
		return FighterRuntime{}, fmt.Errorf("engine: NewFighterRuntime: %w", err)
	}
	ctx.Ctrl = true
	ctx.RedLife = fighter.Health
	ctx.FillStunPoints()
	resetGetHit(&ctx)
	return FighterRuntime{Context: ctx, hooks: &turnHooks{}}, nil
}

// resetGetHit gives a fighter that was never hit the gravity and the bounce of a fresh HitDef (GetHitVar.reset,
// v1.0.0, char.go:1119-1148, 3548): a get-hit state that a custom state, or a life lost out of a hit, sends it to
// falls and bounces by them.
func resetGetHit(ctx *evaluator.Context) {
	origin := ctx.OriginScl()
	ctx.GetHit.Yaccel, ctx.GetHit.FallYvel = combat.DefaultYAccel(origin), combat.DefaultFallYVelocity(origin)
	ctx.GetHit.HitID, ctx.GetHit.HitTime = -1, -1
}

// NewRuntime is NewFighterRuntime for a fighter whose first state may be
// defined in .zss as well as .cns: the fighter enters fighter.StateNo with
// the Statedef header of whichever format defines it. It returns a
// descriptive error if neither does, but for the state a round starts in,
// which a character may lack (see NewRoundRuntime).
func (p FighterProgram) NewRuntime(fighter match.FighterState) (FighterRuntime, error) {
	rt, err := p.newRuntime(fighter, nil)
	if err != nil {
		return FighterRuntime{}, err
	}
	rt.Context.Ctrl = true // round start, as NewFighterRuntime
	rt.hooks = &turnHooks{}
	return rt, nil
}

// newRuntime is NewRuntime for any char, a helper too: it enters its first
// state in control, which the state's header may take away. A helper only enters it as
// its turn comes, later in the tick: until then it stands idle, with animation 0
// (helperInit's changeStateEx(st, pn, 0, 1), which a char out of its turn leaves
// waiting, v1.0.0, char.go:3497, 6746, 6939).
func (p FighterProgram) newRuntime(fighter match.FighterState, prepare func(*evaluator.Context)) (FighterRuntime, error) {
	def, ok := p.stateHeader(fighter.StateNo)
	// One without a state 0 either was given no states at all: the caller's mistake.
	startsEmpty := fighter.StateNo == roundStartState && p.hasState(0)
	if !ok && !startsEmpty {
		return FighterRuntime{}, fmt.Errorf("engine: NewRuntime: state %d not found in loaded character", fighter.StateNo)
	}
	ctx := evaluator.Context{FighterState: fighter, InterPos: fighter.Position, HeldPos: fighter.Position, Consts: p.Constants, Anims: p.animationTable(), OwnStates: programStates{p}, Sheet: p.Sheet, ScreenBound: true, StageBound: true, MoveCamera: [2]bool{true, true}, AngleDrawScale: [2]float64{1, 1}, Maps: make(map[string]evaluator.Value)}
	ctx.IkemenVersion = p.IkemenVersion
	ctx.IkemenChar = p.IkemenVersion[0] != 0 || p.IkemenVersion[1] != 0
	ctx.Name, ctx.AuthorName, ctx.DisplayName = p.Name, p.Author, p.ShownName()
	ctx.CommonAnims, ctx.GoFxAnims = p.CommonAnims, p.GoFxAnimLengths
	ctx.MugenVersion = [2]int{int(p.MugenVersion[0]), int(p.MugenVersion[1])}
	if p.MugenVersion == [2]uint16{} {
		ctx.MugenVersion = [2]int{1, 0}
	}
	if ctx.IkemenChar {
		ctx.MugenVersion = [2]int{1, 1} // whatever it writes (v1.0.0, compiler.go:8154-8156)
	}
	ctx.Ctrl = true
	ctx.RedLife = fighter.Health
	ctx.FillStunPoints()
	if prepare != nil {
		prepare(&ctx)
	}
	resetGetHit(&ctx)
	ctx.StateType, ctx.MoveType, ctx.Physics = 'S', 'I', 'N'
	if ctx.IsHelper {
		ctx.FollowStateOwner()
		ctx.StateEntryPending = true
		return FighterRuntime{Context: ctx, unborn: true}, nil
	}
	if _, err := enterState(&ctx, def); err != nil {
		return FighterRuntime{}, fmt.Errorf("engine: NewRuntime: %w", err)
	}
	ctx.DrawAnim()
	return FighterRuntime{Context: ctx}, nil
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

// TickResult is the outcome of one Tick call: the updated MatchState, both
// fighters' updated FighterRuntime (index by match.Side), and whether/how
// the round ended this tick.
type TickResult struct {
	State    match.MatchState
	Fighters [2]FighterRuntime
	Round    round.RoundResult
	// FightTime is whether this tick counted as fight time: the round timer ran
	// in it (a round without a timer counts it as well), which includes the tick
	// after a KO; a pause or a TimerFreeze holds it as it holds the timer. A host that adds up the time a round was
	// fought reads it here.
	FightTime bool
	// IntrosSkipped is whether a RoundRunner skipped the intros at the end of this tick: a game then ends the effects
	// of the screen it draws, palette, shake, zoom and colour (resetGblEffect, v1.0.0, system.go:2256-2264, 2722).
	IntrosSkipped bool
	// paused is whether a pause or a super pause ran in this tick.
	paused bool
	// Sounds is each fighter's PlaySnd events recorded this tick, indexed
	// by match.Side like every other per-side result here -- nil for a
	// side that triggered none, matching this package's idiomatic Go API
	// (JSON-null-vs-empty-array normalization is cmd/wasm's own
	// boundary-only responsibility). See .vibe/decisions/017.
	Sounds [2][]evaluator.SoundEvent
	// Events is each fighter's visual and feedback controllers of this tick
	// (PalFX, Explod, EnvShake, ...), in the order they ran, for the game to
	// draw; nil for a side with none.
	Events [2][]evaluator.ControllerEvent
	// Projectiles is each fighter's live projectiles after this tick, the
	// runtime's own slice.
	Projectiles [2][]Projectile
	// Helpers is each player's helpers after this tick, the runtime's own
	// slice.
	Helpers [2][]Helper
	// Explods is each player's live explods after this tick, the runtime's
	// own slice.
	Explods [2][]Explod
	// Warnings is each fighter's Ikemen GO console warnings of this tick, in
	// the order they happened: a state change to a state the character does
	// not have reads "changed to invalid state N (from state M)"
	// (char.go:6880-6887), and the fighter enters an empty state. nil for a
	// side with none; a fresh slice, allocated only when a warning happens.
	Warnings [2][]string
	// Unsupported is each fighter's controller types that fired this tick
	// without an implementation, lower-cased and deduplicated across the
	// special states and the current state -- nil for a side with none.
	// It shares storage with the runtime's reused buffer: read it before the
	// next Tick, which overwrites it. See .vibe/decisions/020.
	Unsupported [2][]string
	// SkippedCalls is each fighter's .zss calls that did nothing this tick
	// (an undefined function, a wrong argument or return count), as the
	// Ikemen GO console logs them (bytecode.go:5050-5069) -- nil for a side
	// with none. Same reused storage as Unsupported: read it before the next
	// Tick.
	SkippedCalls [2][]string
}

// TickConfig bundles Tick's simulation-constant parameters (bounds,
// comboWindow) together with the current simulation tick number, which the
// caller advances by exactly 1 between successive calls (see input.Step).
// bounds is the current stage's horizontal boundaries; comboWindow is a
// simulation constant the caller supplies (engine holds no default balance
// data of its own, matching combat.ApplyHits's own existing contract).
// Gravity is a compatibility field only: Tick ignores it.
//
// Passed to Tick by value, not by pointer: at this size (a pointer plus
// three scalars) it is cheap to copy and Go's calling convention passes it
// in registers, so a caller building a fresh TickConfig{...} literal at
// each call site -- as cmd/wasm's tickJS does -- allocates nothing. Taking
// its address instead would be a classic escape-analysis trap, reintroducing
// a per-tick heap allocation this repo's allocation-discipline ADRs
// (.vibe/decisions/009-011) specifically exist to avoid.
type TickConfig struct {
	// NoRedLife turns the red life off, as the game option of the red life bar does
	// (char.go:9182-9184): the red life is then the life. The zero value keeps it on,
	// as Ikemen GO does by default.
	NoRedLife bool
	// DizzyPoints and GuardPoints have the hits take the points of the same name, and let the controllers change them
	// (v1.0.0, fightScreen.stunbar and guardbar). The zero value keeps every fighter at its max, as Ikemen GO does by
	// default; DizzySet and GuardBreakSet work either way.
	DizzyPoints, GuardPoints bool
	// Asserted are the AssertSpecial flags the host asserts for everyone in this tick (evaluator.AssertFlagSet). They
	// hold from the moment every fighter and helper has acted: for the knock-outs, the hits and what the round reads
	// of them. A flag read while a fighter acts (NoScore, NoFaceP2, the guard flags...) has no effect from here.
	Asserted evaluator.AssertFlags
	// Ikemen100Bugs plays the five bugs of Ikemen GO v1.0.0 that the engine corrects by default
	// (docs/departures.md), all five together. It is for checking matches recorded on v1.0.0 tick for tick:
	// a game leaves it off.
	Ikemen100Bugs bool
	Bounds        *stage.StageBoundaries
	// Limits, when set, are the left and right ends of Bounds with their decimals, in the common space: those of a
	// stage finer than it.
	Limits *[2]float64
	// Screen is the left and right screen edges of this tick (Ikemen GO
	// sys.xmin, sys.xmax, set from its camera), read by the edge distance
	// triggers. Left not below Right means unset: the stage bounds stand in.
	Screen [2]float64
	// Camera is the match camera of this tick, for the triggers that read its
	// height and zoom (CameraPos, CameraZoom, ScreenPos, the view edges). It
	// is a field of its own beside Screen: the screen edges are the camera's
	// view less the stage's margins, which only the caller can work out (the
	// stage's bounds clamp them), where the rest is the camera's own state.
	// The zero value gives none: see evaluator.Camera.
	Camera evaluator.Camera
	// ViewLimits is how far the edges of the camera's view can ever go, left and right, in the
	// common space (sys.cam.XMin and XMax, v1.0.0, camera.go:122-123: [Camera] boundleft and
	// boundright, half a view farther): a projectile that flies on past one by its
	// projstagebound is over. Left not below Right means unset: Bounds stands in, which is wider
	// on most stages.
	ViewLimits [2]float64
	// HomeSide is sys.home, the side IsHomeTeam is true for: 0 is P1's, 1 is P2's, which most
	// of Ikemen GO's modes have (main.lua:2145); versus, training and watch have 0. See
	// docs/home-side.md for the side of each mode.
	HomeSide int
	// MatchNo is the match's number in its run, from 1, that the trigger MatchNo reads; 0 is the first too.
	MatchNo int
	// MatchInfo is what the match tells every fighter: the stage's edges (left not below right means unset: Bounds
	// stands in), its time, the decisive round, and in TimeTotal the fight time of the matches before in the run. A
	// round runner adds its own times.
	MatchInfo evaluator.MatchInfo
	// FollowCamera, when set, is called once the fighters have moved and
	// pushed each other, and returns the screen edges to clamp them with. Ikemen
	// GO moves its camera there and clamps with the new edges (system.go:
	// 2958-2972); Screen, fixed before the tick, is the camera of the tick
	// before and is still what the fighters' own triggers read. Without it
	// Screen clamps too. The targets are what the fighters give the camera.
	FollowCamera func(targets [match.MaxPlayers]CameraTarget) [2]float64
	// Gravity is not read any more: each fighter falls by its own
	// movement.yaccel (Ikemen GO char.go:9963-9965). Kept so callers built
	// against earlier versions still compile.
	Gravity     float64
	Tick        int
	ComboWindow int
	// Frames is how many frames the tick takes, several in the slow motion of a KO; 0 reads as
	// 1. The runners set it (RoundRunner.Frames gives it once the tick is played).
	Frames int
	// Shown is how much of the tick's movement each of its frames shows, 1 on the last one
	// (round.Pacer.Shown); nil when every frame shows it all. The camera moves on every
	// frame: FollowCamera is called once for each.
	Shown []float32
	// Round is where the round is (round.Clock); nil is the fight itself,
	// RoundState 2. The round timer counts and the outcome is decided only
	// in RoundState 2.
	Round *RoundProgress
}

// RoundProgress is the round's state for a tick: Ikemen GO's RoundState
// (0 to 4) and, once decided, its result.
type RoundProgress struct {
	// Start is the match's ticks before the round (TickConfig.Tick counts the match's), for RoundTime.
	Start     int
	State     int
	Result    round.RoundResult
	MatchOver bool
	// Wins are the rounds each side has won in the match, this one from over.hittime after its decision
	// on, as MatchOver.
	Wins [2]int
	// ConsecutiveWins are RoundRunner.ConsecutiveWins.
	ConsecutiveWins [2]int
	// Perfect is whether every member of the winning team was at full life
	// when the round was decided (system.go:3555-3564), for WinPerfect.
	Perfect bool
	// Clutch, Special and Hyper are what WinClutch, WinSpecial and WinHyper read: a win with no more
	// than the clutch threshold of life left, by a special, by a hyper (v1.0.0, system.go:3510-3630).
	Clutch, Special, Hyper bool
	// TimerMax is the round's timer at its start, in ticks, for the
	// TimeElapsed and TimeRemaining triggers; 0 reads as an untimed round.
	TimerMax int
	// InputWait is set while the players' keys do nothing: once the time is over, and from over.waittime
	// after the decision to the poses (inputWait, v1.0.0, char.go:9297-9310).
	InputWait bool
	// NoDamage is set while the fighters still alive cannot lose life
	// (roundNoDamage, system.go:1887-1889), the clock's NoDamage.
	NoDamage bool
	// Ended is over.hittime having passed since the decision, the clock's Ended.
	Ended bool
	// CountsTime is set on the step that takes the clock out of the fight after
	// a KO: it still counts on the round timer (system.go:3377), though it
	// decides nothing more.
	CountsTime bool
	// TimeHeld is set while neither the round timer nor the fight time counts: after a tick played under a
	// pause, or with TimerFreeze (v1.0.0, system.go:3318-3322).
	TimeHeld bool
	// DialogueHeld is set while a character dialogue holds the round: nothing of the
	// round clock moves, so neither the timer nor the decision (stepRoundState does
	// not run, system.go:3333-3336).
	DialogueHeld bool
}

// Tick advances a full simulation tick for both fighters -- the one
// function tying every prior engine package into a usable match loop: for
// each fighter, input recognition, state execution (.cns or .zss, whichever
// format defines the state), and
// current-animation-frame resolution; then, once for the pair, hit
// detection; then, per fighter whose state's HitDef triggered this tick,
// damage/combo resolution; then, per fighter, physics; then a round-outcome
// check. This is the function the WASM entrypoint (cmd/wasm) exposes for a
// `game` app to drive a match one tick at a time -- see this item's
// own ADR for the scope this function deliberately does and does not cover.
//
// programs is read-only character data, loaded once per fighter outside
// the simulation loop. runtimes is each fighter's evolving state as of the
// start of this tick (see FighterRuntime); inputs is this tick's raw
// device input per fighter. cfg carries this tick's simulation constants
// and current tick number -- see TickConfig.
//
// Returns a descriptive error, never a panic, if either fighter's current
// state is not present in its own loaded FighterProgram, or if physics
// rejects the given stage boundaries.
func Tick(
	state match.MatchState,
	programs [2]FighterProgram,
	runtimes [2]FighterRuntime,
	inputs [2]input.TickInput,
	cfg TickConfig,
) (TickResult, error) {
	// The two fighters are slots 0 and 1 of the per-tick core.
	slotPrograms, slotRuntimes := &tickWork.programs, &tickWork.runtimes
	defer tickWork.empty()
	var slotInputs [match.MaxPlayers]input.TickInput
	for i := range programs {
		slotPrograms[i], slotRuntimes[i], slotInputs[i] = programs[i], runtimes[i], inputs[i]
	}
	out, err := tickSlots(teamStateOf(state), slotPrograms, slotRuntimes, &slotInputs, cfg)
	if err != nil {
		return TickResult{}, err
	}
	result := TickResult{State: matchStateOf(out.State), FightTime: out.FightTime, paused: out.Paused}
	if out.Fighting {
		teams := teamStateWithLives(result.State, slotRuntimes[:])
		result.Round = withoutTimeout(round.CheckTeamOutcome(&teams), out.Untimed)
	}
	for i := range result.Fighters {
		rt := &slotRuntimes[i]
		result.Fighters[i] = *rt
		result.Sounds[i] = out.Sounds[i]
		result.Events[i] = rt.Context.Events
		result.Projectiles[i] = rt.Projectiles
		result.Helpers[i] = rt.Helpers
		result.Explods[i] = rt.Explods
		result.Warnings[i] = out.Warnings[i]
		result.Unsupported[i] = nilIfEmpty(rt.Unsupported)
		result.SkippedCalls[i] = nilIfEmpty(rt.SkippedCalls)
	}
	return result, nil
}

// tickWork is what a tick works on, kept from one to the next and empty in between.
// Expressions are functions the compiler cannot see through: whatever is reached with
// a Context would be made on the heap at every tick if it were local to it, 75 KB for
// the runtimes alone. Unsynchronized: the simulation is single-threaded.
var tickWork tickMemory

type tickMemory struct {
	// programs and runtimes are Tick's; a team match has its own.
	programs  [match.MaxPlayers]FighterProgram
	runtimes  [match.MaxPlayers]FighterRuntime
	state     match.TeamState
	frames    [match.MaxPlayers]air.Frame
	hitSounds [match.MaxPlayers][]evaluator.SoundEvent
	// projectile is a fighter as seen where its projectile stands, one projectile at a time.
	projectile evaluator.Context
}

// empty lets go of all it holds, a match that is over among it: only the two slots of
// Tick are written, and 75 KB of the others would be cleared for nothing.
func (m *tickMemory) empty() {
	clear(m.programs[:2])
	clear(m.runtimes[:2])
	m.emptyTick()
}

// emptyTick is empty for what tickSlots uses.
func (m *tickMemory) emptyTick() {
	m.state = match.TeamState{}
	m.frames = [match.MaxPlayers]air.Frame{}
	m.hitSounds = [match.MaxPlayers][]evaluator.SoundEvent{}
	clearContext(&m.projectile)
}

// withoutTimeout is result, or no result when the round is untimed and result
// is a timeout: an untimed round does not end on time.
func withoutTimeout(result round.RoundResult, untimed bool) round.RoundResult {
	if untimed && (result.Outcome == round.OutcomeTimeout || result.Outcome == round.OutcomeTimeoutDraw) {
		return round.RoundResult{}
	}
	return result
}

// slotsTick is what tickSlots reports besides the runtimes it updates in
// place: the match state, each slot's sounds and warnings of the tick, and
// whether the tick was one the round can be decided in.
type slotsTick struct {
	State    match.TeamState
	Sounds   [match.MaxPlayers][]evaluator.SoundEvent
	Warnings [match.MaxPlayers][]string
	// Fighting is a tick of the fight (RoundState 2), the only one that
	// decides the round; Untimed one where the round timer did not count.
	Fighting, Untimed bool
	// FightTime is a tick that counts as fight time: the fight, or the tick a KO
	// takes the clock out of it (system.go:3377), unless the time is held. It does
	// not depend on the round timer, an untimed round has fight time as well.
	FightTime bool
	// Paused is a tick a pause or a super pause ran in.
	Paused bool
}

// p2Slot is the slot of the fighter's P2, Ikemen GO's "p2": the nearest enemy
// by distance along the fighter's facing, an enemy behind counting BehindBuffer farther
// so the fighter turns less when surrounded, ties to the lower slot; enemies
// that are over KO (state 5150) are skipped (enemyNear with the p2 list,
// char.go:15015-15080, 3973-4040, SCF_over_ko at 12807). It is -1 when the
// fighter has no enemy.
// With every enemy over KO or on standby (isOutOfFight) it is the nearest of them, whom the
// fighter still turns to but whom its triggers do not see (Context.P2Last).
// shortcut: Ikemen GO turns to the last one it had (p2EnemyBackup, v1.0.0, char.go:6534-6544),
// which among several enemies may be another; the distance is in stage units, without
// localcoord scaling.
func p2Slot(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, slot int) int {
	ctx := &runtimes[slot].Context
	x := match.ToCommon(state.Fighters[slot].Position.X, ctx.Scl())
	if bind := &ctx.GetHit.Bind; bind.Held {
		x = evaluator.DistancePlace(ctx, placementOf(binderOf(runtimes, bind))).X
	}
	return p2SlotAt(state, runtimes, slot, x, state.Fighters[slot].Facing)
}

// isOutOfFight reports the enemy of slot nobody has for P2: it is over KO, once it has reached
// state 5150, or on standby (enemyNear with the p2 list, v1.0.0, char.go:14286-14289; match
// eko-moves-ko, tick 5050).
func isOutOfFight(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, slot int) bool {
	return slot >= 0 && (runtimes[slot].Context.OverKO || state.IsStandby(slot))
}

// distanceX is the x a helper counts its distances from, in the common space.
func distanceX(runtimes *[match.MaxPlayers]FighterRuntime, rt *FighterRuntime, h *Helper) float64 {
	if bind := &h.Context.GetHit.Bind; bind.Held {
		return evaluator.DistancePlace(&h.Context, placementOf(binderOf(runtimes, bind))).X
	}
	binder := helperBinder(rt, h)
	if binder == nil {
		return match.ToCommon(h.Context.Position.X, h.Context.Scl())
	}
	return evaluator.DistancePlace(&h.Context, evaluator.Placement{Valid: true, FighterState: binder.FighterState, Scl: binder.Scl()}).X
}

// placementOf is where a fighter stands, nowhere for nil.
func placementOf(rt *FighterRuntime) evaluator.Placement {
	if rt == nil {
		return evaluator.Placement{}
	}
	return evaluator.Placement{Valid: true, FighterState: rt.Context.FighterState, Scl: rt.Context.Scl()}
}

// p2SlotAt is p2Slot for a character at x of the common space facing facing, of the side of
// slot: a helper has its own P2, the enemy nearest to it, not to its player
// (enemyNear sorts from the character itself, char.go:5464, 15066-15100).
func p2SlotAt(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, slot int, x float64, facing match.Facing) int {
	if best := nearestEnemy(state, runtimes, slot, x, facing, false); best >= 0 {
		return best
	}
	return nearestEnemy(state, runtimes, slot, x, facing, true)
}

// nearestEnemy is p2Slot's search; withStandby counts the enemies on standby
// too, the fallback when every enemy is on standby (Ikemen GO then has no P2).
func nearestEnemy(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, slot int, x float64, facing match.Facing, withStandby bool) int {
	best, bestKnockedOut, bestDist := -1, false, 0.0
	for other := 0; other < match.MaxPlayers; other++ {
		if !state.IsPresent(other) || !(isEnemy(state, slot, other) || (withStandby && state.Fighters[other].Side >= 0 && state.Fighters[other].Side != state.Fighters[slot].Side)) {
			continue
		}
		knockedOut := runtimes[other].Context.OverKO
		// The distance is in the searching fighter's space.
		reader := &runtimes[slot].Context
		gap := match.ToCommon(state.Fighters[other].Position.X, runtimes[other].Context.Scl()) - x
		dist := match.FromCommon(gap, reader.Scl()) * facingSign(facing)
		if dist < 0 {
			dist -= reader.BehindBuffer()
		}
		dist = math.Abs(dist)
		if best >= 0 && knockedOut && !bestKnockedOut {
			continue
		}
		if best >= 0 && knockedOut == bestKnockedOut && dist >= bestDist {
			continue
		}
		best, bestKnockedOut, bestDist = other, knockedOut, dist
	}
	return best
}

// opponentProgramSlot is the slot of the program a fighter's opponent-side
// states and animations come from: the owner of the custom state it runs
// (Ikemen GO's ss.sb.playerNo), else its P2.
func opponentProgramSlot(ctx *evaluator.Context, p2 int) int {
	if ctx.InOpponentStates {
		return ctx.StateOwner
	}
	return p2
}

// tickSlots is the per-tick core: it advances the fighters of the slots
// state.Present holds (slot i is player number i+1, side match.SideOfSlot(i))
// by one tick, in run order, with the runtimes updated in place.
// Tick runs it for two slots.
func tickSlots(
	start match.TeamState,
	programs *[match.MaxPlayers]FighterProgram,
	runtimes *[match.MaxPlayers]FighterRuntime,
	inputs *[match.MaxPlayers]input.TickInput,
	cfg TickConfig,
) (slotsTick, error) {
	if err := physics.CheckBounds(cfg.Bounds); err != nil {
		return slotsTick{}, fmt.Errorf("engine: Tick: %w", err)
	}
	state := &tickWork.state
	*state = start
	frames, hitSounds := &tickWork.frames, &tickWork.hitSounds
	defer tickWork.emptyTick()
	var liveBuf [match.MaxPlayers]int
	live := liveBuf[:0]
	for i := 0; i < match.MaxPlayers; i++ {
		if state.IsPresent(i) {
			live = append(live, i)
			// The helpers handed in stay as they were, for a match played again from them.
			runtimes[i].Helpers = slices.Clone(runtimes[i].Helpers)
		}
	}
	// Ikemen GO runs the fighters one after the other (char.go:14066-14090),
	// each acting then moving (actionRun, char.go:12583): the first sees the
	// second as the previous tick left it, the second sees the first after
	// its controllers and its movement; collision detection comes after both
	// (system.go:2734). See decisions 027 and 029.
	// The run order is decided before the fighters act (action, char.go:14064-14069).
	var runPriorities [match.MaxPlayers]int
	var given [match.MaxPlayers]powerGiven
	for _, i := range live {
		runPriorities[i] = runPriority(&runtimes[i].Context)
	}
	screen := screenEdges(cfg)
	if edges := &cfg.MatchInfo.StageEdges; edges[0] >= edges[1] && cfg.Bounds != nil {
		*edges = cfg.limits()
	}
	// Where every fighter stands as the tick begins, for the turns.
	var tickStart [match.MaxPlayers]match.Position
	for _, i := range live {
		tickStart[i] = state.Fighters[i].Position
	}
	noteTick(runtimes, &tickStart)
	for _, i := range live {
		// The screen and the camera are the same for every fighter, whichever
		// acts first: the snapshots the first one reads of the others have them.
		runtimes[i].Context.ScreenLeft, runtimes[i].Context.ScreenRight = screen[0], screen[1]
		runtimes[i].Context.Camera = cfg.Camera
		runtimes[i].Context.HomeSide, runtimes[i].Context.MatchNo = cfg.HomeSide, cfg.MatchNo
		runtimes[i].Context.MatchInfo = cfg.MatchInfo
		runtimes[i].Context.Ikemen100Bugs = cfg.Ikemen100Bugs
		for h := range runtimes[i].Helpers {
			helper := &runtimes[i].Helpers[h].Context
			helper.ScreenLeft, helper.ScreenRight, helper.Camera = screen[0], screen[1], cfg.Camera
			helper.HomeSide, helper.MatchNo = cfg.HomeSide, cfg.MatchNo
			helper.MatchInfo = cfg.MatchInfo
			helper.Ikemen100Bugs = cfg.Ikemen100Bugs
		}
		setRoundProgress(&runtimes[i].Context, cfg.Round)
		runtimes[i].Context.ProjectileTotal = len(runtimes[i].Projectiles)
		runtimes[i].Context.ProjectileIDs = activeProjectileIDs(runtimes[i].Projectiles)
		runtimes[i].Context.NumProjectiles = len(runtimes[i].Context.ProjectileIDs)
		setTeamPlace(state, &runtimes[i], i)
		pullPower(state, &runtimes[i], &given[i], i)
	}
	sharePowerMax(state, runtimes)
	// Every command is updated before anyone acts (char.go:13924-14003, 14066-
	// 14072): a fighter that acts first reads its enemy's commands of this tick.
	var jammed [match.MaxPlayers]input.TickInput
	for _, i := range live {
		if runtimes[i].JamAI && runtimes[i].Context.AILevel > 0 {
			jammed = *inputs
			inputs = &jammed
			break
		}
	}
	// keys are the inputs the fighters themselves act on.
	var keys [match.MaxPlayers]input.TickInput
	for _, i := range live {
		giveStunSettings(&runtimes[i], &cfg)
		drawCheatCommand(state, &programs[i], &runtimes[i])
		if runtimes[i].JamAI && runtimes[i].Context.AILevel > 0 {
			jammed[i] = jamAIInput(state, &runtimes[i])
			jamHelpers(state, &runtimes[i])
		}
		keys[i] = inputs[i]
		if ignoresKeys(&runtimes[i].Context, &runtimes[i].Context) {
			keys[i] = input.TickInput{}
		}
		stepCommands(state, programs, runtimes, &keys, i, tickStart, cfg.Tick)
		stepHelperCommands(state, &programs[i], &runtimes[i], inputs[i], cfg.Tick)
	}
	countDownUnhittable(runtimes, live)
	dropTargets(runtimes, live)
	resetForAction(state, runtimes, live)
	state.SpecialFlags = specialFlagsKept(state)
	shareSnapshots(state, runtimes, live)
	pause := pauseOf(state)
	paused := pause != noPause
	var outs [match.MaxPlayers]fighterTickOutput
	var p2 [match.MaxPlayers]int
	// The players act in run order: the ones asserting runfirst, then the
	// attacking ones, the idle ones, the others (updateRunOrder,
	// char.go:14012-14063), a tie going to the lower player number.
	var runOrderBuf [match.MaxPlayers]int
	runOrder := append(runOrderBuf[:0], live...)
	sortSlots(runOrder, &runPriorities, state.Joined)
	var acted [match.MaxPlayers]bool
	var helpers [match.MaxPlayers]helperTick
	// The events are reported for the tick they happen in. A helper may act before its player, whose turn keeps what it
	// reported.
	for _, i := range live {
		runtimes[i].Context.Events, runtimes[i].Context.SoundCuts = nil, evaluator.SoundCuts{}
		for h := range runtimes[i].Helpers {
			runtimes[i].Helpers[h].Context.SoundCuts = evaluator.SoundCuts{}
		}
	}
	playerTurn := func(i int) error {
		helpersEvents := runtimes[i].Context.Events
		p2[i] = p2Slot(state, runtimes, i)
		runtimes[i].Context.P2Slot, runtimes[i].Context.P2Last = p2[i], isOutOfFight(state, runtimes, p2[i])
		if p2[i] < 0 {
			return fmt.Errorf("engine: Tick: side %v: no enemy on the field", match.SideOfSlot(i))
		}
		pullPower(state, &runtimes[i], &given[i], i)
		seen := snapshotOf(state.Fighters[p2[i]], &runtimes[p2[i]].Context)
		runtimes[p2[i]].showBeforeTurn(&seen)
		seen.TickStart = tickStart[p2[i]]
		prepareCornerPush(&runtimes[i].Context, runtimes, live, i, 0, state.SuperTime > 0, screen)
		lifeBefore := state.Fighters[i].Health
		runtimes[i].heldByPause = pausedFor(state, runtimes[i].SuperMoveTime, runtimes[i].PauseMoveTime)
		runtimes[i].Context.NoRedLife = cfg.NoRedLife
		runtimes[i].hooks.forTurn(runtimes, i, programs[i], 0, state.HelpersMade, &runtimes[i].Context)
		runtimes[i].hooks.runnerHit = runtimes[i].gotHitTick
		runtimes[i].Context.Score, runtimes[i].Context.ScoreBefore = state.Score, state.ScoreBefore
		runtimes[i].Context.BGPalFX, runtimes[i].Context.SpecialFlags = state.BGPalFX, state.SpecialFlags
		runtimes[i].hooks.lendTargets(&runtimes[i], state, runtimes)
		out, err := tickOrFreeze(state, fighterPrograms{programs[i], programs[opponentProgramSlot(&runtimes[i].Context, p2[i])]}, runtimes[i], state.Fighters[i], seen, keys[i], cfg.Tick, screen, cfg.Camera, state.Round, state.RandSeed)
		if err != nil {
			return fmt.Errorf("engine: Tick: side %v: %w", match.SideOfSlot(i), err)
		}
		// Every fighter draws Random from one sequence, P1 first, as Ikemen
		// GO's single seed is advanced in player order; the seed rides in
		// match state.
		state.RandSeed = out.Runtime.Context.RandSeed
		state.Score = out.Runtime.Context.Score
		state.BGPalFX, state.SpecialFlags = out.Runtime.Context.BGPalFX, out.Runtime.Context.SpecialFlags
		out.Runtime.prepared = nil
		outs[i] = out
		acted[i] = true
		runtimes[i] = out.Runtime
		if len(helpersEvents) > 0 {
			runtimes[i].Context.Events = append(helpersEvents, runtimes[i].Context.Events...)
		}
		runtimes[i].hooks.endTurn(&runtimes[i].Context)
		runtimes[i].hooks.takeTargetsBack(state, runtimes)
		holdLifeOfTheAlive(&runtimes[i].Context, lifeBefore)
		state.Fighters[i] = runtimes[i].Context.FighterState
		settlePower(state, runtimes, &given, live)
		if len(runtimes[i].Context.TagOps) > 0 {
			state.Fighters[i] = runtimes[i].Context.FighterState
			applyTagOps(state, programs, runtimes, &runtimes[i].Context, &outs[i].Warnings)
			state.Fighters[i] = runtimes[i].Context.FighterState
			syncTeamPlaces(state, runtimes, live)
		}
		// What the controllers did to position, velocity, facing, health and
		// power is the fighter's new match state: hit detection below and the
		// next fighter's tick see it, as in Ikemen GO where a controller's
		// effect is immediate. BindToTarget moves the fighter itself.
		state.Fighters[i] = runtimes[i].Context.FighterState
		// The camera follows the fighter from where its movement ended, which
		// the explods bound to it read as well (char.go:13004-13016, 2181-2186).
		forgetHitsReceived(&runtimes[i])
		settleInterPos(&runtimes[i], outs[i])
		// The fighter is clamped to the screen and the stage when its own actions end, with
		// the edges of the tick before (the end of actionRun, v1.0.0, char.go:12170):
		// the fighters that act after it, the helpers bound to it and its
		// explods read its position clamped. It is
		// clamped again once the camera has moved (system.go:2918).
		holdInside(&runtimes[i], cfg.limits(), cfg.Screen)
		state.Fighters[i].Position = runtimes[i].Context.Position
		updateBinding(state, runtimes, &runtimes[i], i, 0)
		// The projectiles of the turn join the live ones in the order they are thrown, before
		// those of the helpers that act later: that order is the one they hit in
		// (spawnProjectile, v1.0.0, char.go:7555-7571; match ramlethal-ex-moves-4, tick 1283).
		// They all move before the collisions (charUpdate, system.go:2715-2718).
		spawnProjectiles(&runtimes[i].Context, &runtimes[i], runtimes)
		refreshSnapshot(state, runtimes, i)
		return nil
	}
	// Players and helpers act in one run order, as Ikemen GO's charList does
	// (updateRunOrder, char.go:14012-14063, 14076-14090): the runfirst ones, the
	// attacking players and helpers, the idle players, the other players, the idle
	// helpers, the other helpers, the runlast ones, each group by creation; a
	// helper made in the tick acts after all of them, in the order it was made.
	// The runtimes handed in stay as they were: the projectiles and explods change
	// in fresh slices (nil stays nil, so a tick without any allocates nothing).
	for _, i := range live {
		runtimes[i].Projectiles = slices.Clone(runtimes[i].Projectiles)
		runtimes[i].Explods = slices.Clone(runtimes[i].Explods)
	}
	var actorsBuf [24]actor
	actors := runOrderOf(actorsBuf[:0], runtimes, live, &runPriorities, state.Joined)
	for n, a := range actors {
		runtimeOf(runtimes, evaluator.TargetRef{Slot: a.slot, Serial: a.serial}).Context.RunOrder = n + 1
	}
	for _, i := range live {
		// A fresh list: the snapshot slice of the tick before belongs to it.
		showHelpers(&runtimes[i])
		if players := runtimes[i].Context.Players; len(players) > 0 {
			players[i].Helpers = runtimes[i].Context.Helpers
		}
		if len(runtimes[i].Context.Players) > 0 {
			runtimes[i].Context.Players[i].RunOrder = runtimes[i].Context.RunOrder
		}
	}
	for n := 0; n < len(actors); n++ {
		a := actors[n]
		rt := &runtimes[a.slot]
		if rt.hooks == nil {
			rt.hooks = &turnHooks{}
		}
		rt.hooks.actors = len(actors)
		if a.serial == 0 {
			if err := playerTurn(a.slot); err != nil {
				return slotsTick{}, err
			}
		} else {
			// A helper reads the power of its player's team as it stands.
			pullPower(state, rt, &given[a.slot], a.slot)
			if err := tickHelper(state, runtimes, live, a.slot, a.serial, programs, inputs[a.slot], cfg, screen, state.Round, &state.RandSeed, &helpers[a.slot]); err != nil {
				return slotsTick{}, fmt.Errorf("engine: Tick: side %v: %w", match.SideOfSlot(a.slot), err)
			}
			// What the helper did to its player's power joins the pool before anyone
			// pulls it again.
			settlePower(state, runtimes, &given, live)
		}
		// What the turn made joins the player's helpers, and acts after the others.
		state.HelpersMade = max(state.HelpersMade, rt.hooks.born)
		before := len(rt.Helpers)
		helpers[a.slot].warnings = append(helpers[a.slot].warnings, rt.hooks.take(rt)...)
		for _, h := range rt.Helpers[before:] {
			actors = append(actors, actor{slot: a.slot, serial: h.Serial})
		}
		// Once the helpers of the turn are there: a flag may be for one of them.
		applyAssertOps(runtimes, evaluator.TargetRef{Slot: a.slot, Serial: a.serial})
		if err := applyVarOps(state, runtimes, evaluator.TargetRef{Slot: a.slot, Serial: a.serial}); err != nil {
			return slotsTick{}, fmt.Errorf("engine: Tick: side %v: %w", match.SideOfSlot(a.slot), err)
		}
		if err := runRedirectedOps(state, programs, runtimes, evaluator.TargetRef{Slot: a.slot, Serial: a.serial}); err != nil {
			return slotsTick{}, fmt.Errorf("engine: Tick: side %v: %w", match.SideOfSlot(a.slot), err)
		}
	}
	letFallFromDestroyed(runtimes, live)
	untieDestroyedHelpers(runtimes, live)
	var departedPausing []departedHelper
	for _, i := range live {
		departedPausing = dropDestroyedHelpers(&runtimes[i], i, departedPausing)
	}
	finishActions(state, runtimes, live, cfg, hitSounds)
	bindHelpers(runtimes, actors)
	for _, i := range live {
		runtimes[i].Context.Helpers = helperSnapshots(nil, runtimes[i].Helpers)
	}
	// Explods see their player's P2 after every target op, all sides at the same
	// instant.
	var seen [match.MaxPlayers]evaluator.Opponent
	for _, i := range live {
		seen[i] = snapshotOf(state.Fighters[i], &runtimes[i].Context)
	}
	settleSnaps(runtimes, live)
	exitTargets(runtimes, live)
	updateActionFlags(runtimes, live, actors)
	for _, a := range actors {
		if rt := pausingRuntime(runtimes, a, departedPausing); rt != nil {
			raiseDefenceOfTheHit(state, runtimes, a.slot, &rt.Context.SuperPause)
		}
	}
	// Then the explods: the live ones update, the new ones appear.
	for _, i := range live {
		tickExplods(&runtimes[i], runtimes, programs[i], cfg.Camera.OrDefault(screen[0], screen[1]), pause, cfg.shownBeforeLast())
		stepTexts(&runtimes[i])
	}

	// The background's palette effect steps once everyone has acted, in a pause too (v1.0.0, system.go:2871).
	state.BGPalFX.Step()

	for _, i := range live {
		frames[i] = outs[i].Frame
	}
	// Ikemen GO pushes the fighters apart before hit detection, in
	// collisionDetection (v1.0.0, char.go:14193-14205); every pair twice, the
	// teammates too unless both push enemies only (hitPhase.push). See
	// decisions 031 and 063.
	phase := hitPhase{state: state, programs: programs, runtimes: runtimes, frames: frames, clock: comboClock{tick: cfg.Tick, window: cfg.ComboWindow}, sounds: hitSounds, hitLists: &phaseLists}
	phase.gather(actors)
	// Every frame ends by moving the camera and holding the fighters on the screen, and the hits
	// are those of the last one (v1.0.0, system.go:2888-2921): in the slow motion of a KO, one that
	// a throw holds past the edge is back on the screen by then (match goku-moves-ko, tick 481).
	for frame := 0; frame < cfg.Frames-1; frame++ {
		if cfg.FollowCamera != nil {
			showMovement(runtimes, live, cfg.shown(frame))
			cfg.Screen = cfg.FollowCamera(cameraTargets(runtimes, live))
			showMovement(runtimes, live, 1)
		}
		holdAllInside(runtimes, live, cfg.limits(), cfg.Screen)
	}
	phase.push(cfg.limits(), cfg.Screen)
	rebindIfPushed(runtimes, actors)
	// What the camera follows is read before the hits (track, char.go:12815-12873, in charUpdate).
	var targets [match.MaxPlayers]CameraTarget
	if cfg.FollowCamera != nil {
		targets = cameraTargets(runtimes, live)
	}
	for _, i := range live {
		state.Fighters[i].Position = runtimes[i].Context.Position
	}
	for _, i := range live {
		runtimes[i].gotHitTick = false // char.go:14963-14968
		for h := range runtimes[i].Helpers {
			runtimes[i].Helpers[h].gotHitTick = false
		}
	}
	for _, i := range live {
		armHitDef(&runtimes[i], outs[i], i)
	}
	// A pause holds the projectiles without move time left for it, which still hit and
	// trade: their collisions read no pause (globalCollision, system.go:2726-2734).
	for _, i := range live {
		updateProjectiles(state, &runtimes[i], programs[i], screen, cfg)
	}
	setGuardDist(state, runtimes, live)
	tradeProjectiles(programs, runtimes, live)
	phase.begin()
	if err := phase.hits(); err != nil {
		return slotsTick{}, err
	}
	if err := phase.projectileHits(); err != nil {
		return slotsTick{}, err
	}
	// A fighter that is hit has no hit pause, in a trade either, whichever
	// hit landed first (char.go:13141, 14346).
	for _, i := range live {
		dropHitPauseOfTheHit(&runtimes[i])
		for h := range runtimes[i].Helpers {
			dropHitPauseOfTheHit(&runtimes[i].Helpers[h].FighterRuntime)
		}
	}
	countDownHitPauses(runtimes, live)
	stepBinds(runtimes, live)
	stepHelperBinds(runtimes, live)
	for _, a := range actors {
		rt := runtimeOf(runtimes, evaluator.TargetRef{Slot: a.slot, Serial: a.serial})
		if rt == nil || rt.heldByPause {
			continue
		}
		keys := &rt.Input
		if a.serial != 0 && !rt.Context.KeyCtrl[0] {
			keys = &runtimes[a.slot].Input // its player's (Char.tick, char.go:12525-12534)
		}
		state.RandSeed = fastRecoverFromLyingDown(rt, keys, state.RandSeed)
	}
	// The camera moves and holds the fighters on the screen once the hits are resolved
	// (cam.action and xScreenBound after globalCollision, v1.0.0, system.go:2889-2918): their boxes met
	// where the edges of the tick before had left them.
	clamp := cfg.Screen
	if cfg.FollowCamera != nil {
		clamp = cfg.FollowCamera(targets)
	}
	holdAllInside(runtimes, live, cfg.limits(), clamp)
	followBounds(runtimes, live, cfg.Camera.OrDefault(screen[0], screen[1]))
	// The explods of a fighter that got hit in this tick's hit detection that were made to go
	// with removeongethit go: Explod.update reads CSF_gethit after the hits (system.go:2976,
	// char.go:2160-2166), a guard state excepted.
	for _, i := range live {
		if runtimes[i].gotHitTick {
			removeExplodsOnGetHit(&runtimes[i])
		}
	}
	for _, i := range live {
		tickProjectiles(&runtimes[i])
	}
	for _, i := range live {
		stepAnimations(&runtimes[i])
		// The snapshots of its helpers the player reads next tick are of the
		// helpers as the step left them.
		runtimes[i].Context.Helpers = helperSnapshots(nil, runtimes[i].Helpers)
	}

	// What the hit phase did on the runtime contexts (get-hit or custom
	// state, p1facing/p2facing, the entered state's facep2 and velset, a
	// PowerAdd) is the fighters' new match state; strike kept each context's
	// Health equal to the state's.
	var result slotsTick
	for _, i := range live {
		state.Fighters[i] = runtimes[i].Context.FighterState
		asked := soundsThatOutliveTheHits(&runtimes[i], append(outs[i].Sounds, helpers[i].sounds...))
		result.Sounds[i] = append(asked, hitSounds[i]...)
		result.Warnings[i] = append(outs[i].Warnings, helpers[i].warnings...)
	}

	// A RoundTimer of 0 at the start of a tick is an untimed round
	// (MUGEN/Ikemen's "unlimited time" convention): it neither counts down
	// nor ends on time. Otherwise the timer counts down one tick, and
	// reaching 0 is a timeout, which CheckTeamOutcome resolves.
	// The running pause counts down, then the pauses asked for this tick
	// start (in the next one).
	running := runningPauses{inPause: state.PauseTime > 0, inSuper: state.SuperTime > 0}
	switch {
	case state.SuperTime > 0:
		state.SuperTime--
	case state.PauseTime > 0:
		state.PauseTime--
	}
	settlePower(state, runtimes, &given, live)
	for _, a := range actors {
		rt := pausingRuntime(runtimes, a, departedPausing)
		if rt == nil {
			continue
		}
		startPause(state, runtimes, a, rt, &running)
		state.Fighters[a.slot].Power = runtimes[a.slot].Context.Power
		settlePower(state, runtimes, &given, live)
	}

	// What the players have thrown is counted from the list as it ends the tick:
	// a projectile removed in its own tick or taken off by a hit no longer counts
	// (numProj reads the live list).
	for _, i := range live {
		ctx := &runtimes[i].Context
		ctx.ProjectileTotal = len(runtimes[i].Projectiles)
		ctx.ProjectileIDs = activeProjectileIDs(runtimes[i].Projectiles)
		ctx.NumProjectiles = len(ctx.ProjectileIDs)
	}

	// Only the fight (RoundState 2) counts the time and decides the round.
	held := cfg.Round != nil && cfg.Round.DialogueHeld
	result.Fighting = (cfg.Round == nil || cfg.Round.State == 2) && !held
	counts := result.Fighting || (cfg.Round != nil && cfg.Round.CountsTime && !held)
	timeHeld := paused
	if cfg.Round != nil {
		timeHeld = cfg.Round.TimeHeld
	}
	result.FightTime = counts && !timeHeld
	result.Paused = paused
	result.Untimed = state.RoundTimer <= 0 || !counts || paused
	// A round runner has counted the tick before it, as Ikemen GO does (stepTimer).
	if !result.Untimed && cfg.Round == nil {
		state.RoundTimer--
	}
	result.State = *state
	return result, nil
}

// preparedChange is the state a fighter's basic action puts it in, as the
// others read it before its turn: the number, the one before, time 0, the
// velocity the crouch stops (char.go:12322-12324) and the air jumps, one more for
// a new one (v1.0.0, char.go:11753-11755).
type preparedChange struct {
	stateNo, prevStateNo int
	velocityX            float64
	airJumpCount         int32
}

// showOn puts the change on what the others see of a char that has not acted yet; nil is no change.
func (p *preparedChange) showOn(seen *evaluator.Opponent) {
	if p == nil {
		return
	}
	seen.StateNo, seen.PrevStateNo, seen.Time = p.stateNo, p.prevStateNo, 0
	seen.Velocity.X = p.velocityX
	seen.AirJumpCount = p.airJumpCount
}

// applyTo makes the change on ctx, for one that something else moves on before it acts.
func (p *preparedChange) applyTo(ctx *evaluator.Context) {
	ctx.StateNo, ctx.PrevStateNo, ctx.Time = p.stateNo, p.prevStateNo, 0
	ctx.Velocity.X = p.velocityX
	ctx.AirJumpCount = p.airJumpCount
}

// prepareBasicActions is the change of state the basic actions of a char about to act make,
// nil for none: v1.0.0 makes that of every char before any of them acts (actionPrepare,
// char.go:11738-11782, 13385-13387).
func prepareBasicActions(ctx *evaluator.Context, prog FighterProgram, held input.Directions, upPressed bool) *preparedChange {
	preview := *ctx
	preview.Warnings, preview.StateChanged = nil, false
	preview.OutOfState = true
	basicActions(&preview, prog, held, upPressed, ctx.Asserted)
	if !preview.StateChanged {
		return nil
	}
	return &preparedChange{stateNo: preview.StateNo, prevStateNo: preview.PrevStateNo, velocityX: preview.Velocity.X, airJumpCount: preview.AirJumpCount}
}

// stepCommands updates the commands of fighter i with this tick's input, with
// the facing it will have after its turn toward its P2 as the tick begins, and
// marks its runtime so that tickFighter does not step them again. A fighter
// the pause holds has them updated too, without its turn, and in the last
// endcmdbuftime ticks of the pause their buffer time is kept and the command
// that completes lasts a tick longer (commandUpdate, char.go:13960-14000;
// Command.Step, input.go:2543-2559).
// shortcut: every command buffers through the end of a pause, whatever its
// buffer.pauseend (default 1), as every one does in the hit pause.
func stepCommands(state *match.TeamState, programs *[match.MaxPlayers]FighterProgram, runtimes *[match.MaxPlayers]FighterRuntime, inputs *[match.MaxPlayers]input.TickInput, i int, tickStart [match.MaxPlayers]match.Position, tick int) {
	rt := &runtimes[i]
	held := pausedFor(state, rt.SuperMoveTime, rt.PauseMoveTime)
	p2 := p2Slot(state, runtimes, i)
	if p2 < 0 {
		return
	}
	ctx := &commandCtx
	defer clearContext(ctx)
	*ctx = rt.Context
	ctx.FighterState = state.Fighters[i]
	ctx.P2 = snapshotOf(state.Fighters[p2], &runtimes[p2].Context)
	ctx.P2.TickStart, ctx.P2Last = tickStart[p2], isOutOfFight(state, runtimes, p2)
	ctx.OutOfState = true
	if !held {
		autoTurn(ctx)
		// Every fighter turns before any acts: the first to act sees the others turned.
		state.Fighters[i].Facing, rt.Context.Facing = ctx.Facing, ctx.Facing
		rt.Context.Anim, rt.Context.PrevAnim = ctx.Anim, ctx.PrevAnim
		rt.Context.AnimElapsed, rt.Context.AnimFromOpponent = ctx.AnimElapsed, ctx.AnimFromOpponent
	}
	if ignoresKeys(ctx, ctx) {
		rt.forgetKeys()
	} else {
		rt.Input, rt.Context.ActiveCommands = input.StepWith(rt.Input, tick, ctx.Facing, inputs[i], programs[i].Commands, commandRules(state, rt, held))
	}
	if cheated := rt.Context.CheatCommand; cheated != "" && rt.Context.AILevel > 0 && !ctx.Asserted.Has("noaicheat") {
		if first, ok := firstCommandNamed(programs[i].Commands, cheated); ok && input.Cheatable(first) {
			rt.Context.ActiveCommands[cheated] = true
		}
	}
	rt.Input.HeldTimes(evaluator.InputTimeKeys, ctx.InputTimes[:])
	rt.inputStepped = true
	rt.prepared = nil
	if !held && !ctx.IsHelper {
		rt.prepared = prepareBasicActions(ctx, programs[i], inputs[i].Directions(ctx.Facing), rt.Input.UpPressed())
		if ctx.StateType != 'A' {
			rt.Context.AirJumpCount = 0 // seen by the first to act (v1.0.0, char.go:11784-11786)
		}
	}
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

// clearContext empties a Context that is kept, so that it holds nothing of a match.
func clearContext(ctx *evaluator.Context) { *ctx = evaluator.Context{} }

// stepHelperCommands updates the commands of the player's helpers with keyctrl, which have
// a command list of their own, before anyone acts, one held by a pause too
// (commandUpdate, char.go:13967-14003). A helper made this tick has no list yet: it reads
// every command as false and its keys count from the next tick (Char.tick, 13097-13109).
func stepHelperCommands(state *match.TeamState, prog *FighterProgram, rt *FighterRuntime, in input.TickInput, tick int) {
	changes := false
	for n := range rt.Helpers {
		h := &rt.Helpers[n]
		h.prepared = nil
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
		if ignoresKeys(&h.Context, &rt.Context) {
			keys = input.TickInput{}
			h.forgetKeys()
		} else {
			rules := commandRules(state, &h.FighterRuntime, held)
			h.Input, h.Context.ActiveCommands = input.StepWith(h.Input, tick, h.Context.Facing, keys, prog.Commands, rules)
		}
		h.Input.HeldTimes(evaluator.InputTimeKeys, h.Context.InputTimes[:])
		if !held && hasBasicActions(&h.Context) {
			h.prepared = prepareBasicActions(&h.Context, *prog, keys.Directions(h.Context.Facing), h.Input.UpPressed())
			changes = changes || h.prepared != nil
		}
	}
	if changes {
		rt.Context.Helpers = helperSnapshots(nil, rt.Helpers)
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

// countDownUnhittable takes a tick off the unhittable and the undarkened times of every char before anyone acts,
// a pause or a hit pause holding it or not (actionPrepare, char.go:12483-12489).
func countDownUnhittable(runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	forEachChar(runtimes, live, func(_ evaluator.TargetRef, rt *FighterRuntime) {
		if rt.Context.UnhittableTime > 0 {
			rt.Context.UnhittableTime--
		}
		if rt.Context.UndarkenedTime > 0 {
			rt.Context.UndarkenedTime--
		}
	})
}

// standsOnScreen is false for a player knocked out who lies in 5150 and has a partner: the screen
// does not hold it nor the camera follow it (actionPrepare, v1.0.0, char.go:11790-11793).
func standsOnScreen(ctx *evaluator.Context) bool {
	return !ctx.KnockedOut || ctx.StateNo != koState || ctx.NumPartner() == 0
}

// resetForAction clears the flag of a hit taken of every player and helper not held
// by a pause or its hit pause, and holds the players on the screen again, the camera following
// them, before any of them acts (actionPrepare, v1.0.0, char.go:11787-11793, 13385-13387): the
// corner push of the first to act reads it of the others. Their HitBy and HitOverride slots count down
// there too, and one another gives in the tick keeps its whole time (char.go:11800-11821). A helper is held on no screen, unless it
// is of the player type (standsOnScreen).
func resetForAction(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	for _, i := range live {
		rt := &runtimes[i]
		rt.awaitTurn(state)
		for h := range rt.Helpers {
			helper := &rt.Helpers[h].FighterRuntime
			helper.awaitTurn(state)
			if helper.HitPause <= 0 && !pausedFor(state, helper.SuperMoveTime, helper.PauseMoveTime) {
				helper.gotHitTick = false
				countDownHitOverride(&helper.Context)
				countDownHitBy(&helper.Context)
				onScreen := helper.Context.PlayerType && standsOnScreen(&helper.Context)
				helper.Context.ScreenBound, helper.Context.MoveCamera = onScreen, [2]bool{onScreen, onScreen}
				helper.Context.StageBound = true
			}
		}
		if rt.HitPause > 0 || pausedFor(state, rt.SuperMoveTime, rt.PauseMoveTime) {
			continue
		}
		rt.gotHitTick = false
		ctx := &rt.Context
		countDownHitOverride(ctx)
		countDownHitBy(ctx)
		onScreen := standsOnScreen(ctx)
		ctx.ScreenBound, ctx.MoveCamera = onScreen, [2]bool{onScreen, onScreen}
		ctx.StageBound = true
	}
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
// keyctrl, right after the player's own (commandUpdate, char.go:13960-13969):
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
// whose steps decide whether a cheated command reads true (char.go:5693).
func firstCommandNamed(f cmd.CommandFile, name string) (cmd.Command, bool) {
	for _, c := range f.Commands {
		if c.Name == name {
			return c, true
		}
	}
	return cmd.Command{}, false
}

// drawCheatCommand draws the command the computer is given as the tick begins
// (commandUpdate, char.go:13935-13944), for a fighter with an AILevel: while
// the round is fought, RandF32(0, aiLevel/2 + 32) above 32, then the index of
// one of its command names, by Rand(0, count - 1); else none. Both draws come
// from the match's seed, player by player, before anyone acts. A human
// (AILevel 0) draws nothing. One whose keys do nothing keeps the command it had, the draws being made all
// the same (v1.0.0, char.go:13280-13315).
func drawCheatCommand(state *match.TeamState, prog *FighterProgram, rt *FighterRuntime) {
	ctx := &rt.Context
	if ctx.AILevel <= 0 {
		return
	}
	if ignoresKeys(ctx, ctx) {
		defer func(kept string) { ctx.CheatCommand = kept }(ctx.CheatCommand)
	}
	ctx.CheatCommand = ""
	if ctx.RoundState != 2 {
		return
	}
	ctx.RandSeed = state.RandSeed
	level := float32(ctx.AILevel)
	if evaluator.RandomFloat32(ctx, 0, level/2+32) > 32 {
		if names := cheatNames(prog); len(names) > 0 {
			ctx.CheatCommand = names[evaluator.RandomRange(ctx, 0, int32(len(names)-1))]
		}
	}
	state.RandSeed = ctx.RandSeed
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

// powerGiven is what a fighter was last given as its power: the side it
// counted for and the value, so that settlePower sees what it changed since.
type powerGiven struct {
	side  match.Side
	power int
}

// pooled reports whether a fighter of teamside side reads and feeds a team
// power: with PowerShare, any fighter but a neutral one, which owns its own
// (powerOwner, char.go:5814-5827).
func pooled(state *match.TeamState, side match.Side) bool {
	return state.Options.PowerShare && side >= 0
}

// pullPower gives the fighter the power of its current teamside at the start
// of its turn, Ikemen GO's single value on sys.chars[teamside][0]
// (powerOwner, char.go:5814-5827).
func pullPower(state *match.TeamState, rt *FighterRuntime, given *powerGiven, slot int) {
	side := rt.Context.Side
	if pooled(state, side) {
		rt.Context.Power = state.TeamPower[side]
		state.Fighters[slot].Power = rt.Context.Power
		// The fighters acting later this tick read it through redirections.
		if players := rt.Context.Players; len(players) > slot {
			players[slot].Power = rt.Context.Power
		}
	}
	*given = powerGiven{side: side, power: rt.Context.Power}
}

// holdLifeOfTheAlive gives back the life a fighter that was alive had when its
// action began while the round forbids damage: lifeSet does nothing for an
// alive fighter then (v1.0.0, char.go:8738-8741). A knocked out one keeps what
// happened to it.
func holdLifeOfTheAlive(ctx *evaluator.Context, lifeBefore int) {
	if ctx.RoundNoDamage && !ctx.KnockedOut {
		ctx.Health = lifeBefore
	}
}

// roundEndedState is the RoundState from which the round is over (Ikemen GO's
// sys.intro below 0): the fighters' power no longer changes.
const roundEndedState = 3

// settlePower folds what the fighters did to their power since they were
// given it into the pools: each side's members' changes are added to its
// TeamPower, clamped once on the team's powerMax (powerAdd, setPower,
// char.go:9022-9044), and the pool is written to every member of the side. A
// side is written whenever a member changed its power, even when the changes
// cancel. A fighter that changed teamside since it was given its power takes
// the pool of its new side, without a change of its own.
// shortcut: a fighter moved to another teamside loses a power change it
// made in the same tick (Ikemen GO adds it to the new pool); upgrade when
// content changes teams and power in one tick.
func settlePower(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, given *[match.MaxPlayers]powerGiven, live []int) {
	var delta [2]int
	var changed [2]bool
	for _, i := range live {
		ctx := &runtimes[i].Context
		if ctx.RoundState >= roundEndedState && ctx.Side == given[i].side && ctx.Power != given[i].power {
			// setPower does nothing once the round has ended (char.go:9019-9024).
			ctx.Power = given[i].power
			state.Fighters[i].Power = given[i].power
		}
		if !pooled(state, ctx.Side) {
			continue
		}
		if ctx.Side != given[i].side {
			pullPower(state, &runtimes[i], &given[i], i)
			continue
		}
		if ctx.Power != given[i].power {
			delta[ctx.Side] += ctx.Power - given[i].power
			changed[ctx.Side] = true
		}
	}
	for side := range changed {
		if !changed[side] {
			continue
		}
		owner := powerOwner(state, runtimes, live, match.Side(side))
		state.TeamPower[side] = runtimes[owner].Context.ClampPower(state.TeamPower[side] + delta[side])
		for _, i := range live {
			if runtimes[i].Context.Side == match.Side(side) {
				pullPower(state, &runtimes[i], &given[i], i)
			}
		}
	}
}

// sharePowerMax gives the members of each side that shares its power one power cap: the higher of its first
// member's and its last one's (SetupCharRoundStart, v1.0.0, system.go:4231-4244, where each member after the first
// writes over what the one before it wrote).
func sharePowerMax(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime) {
	if !state.Options.PowerShare {
		return
	}
	var most [2]int
	for slot := range match.MaxPlayers {
		if state.IsPresent(slot) && state.Fighters[slot].Side >= 0 {
			first := &runtimes[slot&1].Context
			most[slot&1] = max(first.OwnPowerMax(), runtimes[slot].Context.OwnPowerMax())
		}
	}
	for slot := range match.MaxPlayers {
		if state.IsPresent(slot) {
			runtimes[slot].Context.Team.PowerMax = most[slot&1]
		}
	}
}

// powerOwner is the slot that owns the power of the team of teamside side: its
// first fighter on the field (sys.chars[teamside][0], char.go:5814-5823).
func powerOwner(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, live []int, side match.Side) int {
	for _, i := range live {
		if runtimes[i].Context.Side == side {
			return i
		}
	}
	return int(side)
}

// setTeamPlace tells the fighter of slot where it stands in its team, what
// its life max is and which enemy is its target, for the team and LifeMax
// triggers.
func setTeamPlace(state *match.TeamState, rt *FighterRuntime, slot int) {
	team := state.Teams[match.SideOfSlot(slot)]
	rt.Context.Team = evaluator.TeamInfo{
		PowerMax: rt.Context.Team.PowerMax, // sharePowerMax gives it
		Slot:     slot, Mode: team.Effective(), Size: team.Size, Joined: state.Joined,
		LifeShare:         state.Options.LifeShare,
		TurnsRecoveryBase: state.Options.TurnsRecoveryBase, TurnsRecoveryBonus: state.Options.TurnsRecoveryBonus,
	}
	rt.Context.RoundTimer = state.RoundTimer
	rt.Context.PauseTime, rt.Context.SuperTime = state.PauseTime, state.SuperTime
	rt.Context.PauseTrigger = pauseTrigger(state, rt)
	if state.LifeMax[slot] > 0 {
		// A match without teams tells none: a fighter keeps the one its host gave it.
		rt.Context.LifeMax = state.LifeMax[slot]
	}
	rt.Context.Standby = state.IsStandby(slot)
	rt.Context.Team.MemberNo = state.MemberNo[slot]
	rt.Context.Team.Leader = state.Leader[match.SideOfSlot(slot)]
}

// pauseTrigger is the PauseTime trigger, Ikemen GO's pauseTimeTrigger
// (char.go:6278-6286): the super pause, else the pause, the fighter is held by,
// the longer of the two.
func pauseTrigger(state *match.TeamState, rt *FighterRuntime) int {
	held := 0
	if state.SuperTime > 0 && rt.SuperMoveTime == 0 {
		held = state.SuperTime
	}
	if state.PauseTime > 0 && rt.PauseMoveTime == 0 && held < state.PauseTime {
		held = state.PauseTime
	}
	return held
}

// shareSnapshots fills the Players of every fighter with the snapshots of all
// the players, in the buffer of the first one (reused tick after tick). A
// one-on-one match has none: P2 is the only other player.
func shareSnapshots(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	if len(live) <= 2 {
		return
	}
	buf := runtimes[live[0]].Context.Players[:0]
	for slot := 0; slot < match.MaxPlayers; slot++ {
		var snap evaluator.Opponent
		if state.IsPresent(slot) {
			snap = snapshotOf(state.Fighters[slot], &runtimes[slot].Context)
			runtimes[slot].showBeforeTurn(&snap)
		}
		buf = append(buf, snap)
	}
	for _, i := range live {
		runtimes[i].Context.Players = buf
	}
}

// refreshSnapshot updates the fighter's entry of the shared Players, once it
// has acted or another has acted on it, for the fighters that act after.
func refreshSnapshot(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, slot int) {
	players := runtimes[slot].Context.Players
	if len(players) == 0 {
		return
	}
	players[slot] = snapshotOf(state.Fighters[slot], &runtimes[slot].Context)
	runtimes[slot].showBeforeTurn(&players[slot])
}

// ranRuntime is the runtime after an unfrozen tick: the one that came in
// with this tick's context, input and reports; every other field carries over.
func ranRuntime(runtime FighterRuntime, ctx evaluator.Context, in input.State, unsupported, skippedCalls []string) FighterRuntime {
	runtime.Context, runtime.Input = ctx, in
	runtime.Unsupported, runtime.SkippedCalls = unsupported, skippedCalls
	runtime.animStep = true
	return runtime
}

// stepAnimations steps the animation of a fighter, and of its helpers, that
// acted in the tick. Ikemen GO does it in Char.tick (char.go:13050-13061), once
// every fighter has acted and the hits are resolved: a fighter that acts after
// another, or a helper, reads the other's animation as the other's controllers
// did.
func stepAnimations(rt *FighterRuntime) {
	if rt.animStep {
		rt.Context.DrawAnim() // chosen before the step (v1.0.0, anim.go:789)
		rt.Context.AnimElapsed++
		rt.animStep = false
	}
	for i := range rt.Helpers {
		stepAnimations(&rt.Helpers[i].FighterRuntime)
	}
}

// fighterPrograms are the programs a fighter's tick reads: its own, and its
// opponent's, whose states it runs in a custom state (p2stateno,
// TargetState) and whose animation it shows after ChangeAnim2 (Ikemen GO's
// ss.sb.playerNo and animPN).
type fighterPrograms struct{ own, opp FighterProgram }

// states is the program whose states the fighter is running.
func (p fighterPrograms) states(ctx *evaluator.Context) FighterProgram {
	if ctx.InOpponentStates {
		return p.opp
	}
	return p.own
}

// anims is the program whose animation the fighter shows.
func (p fighterPrograms) anims(ctx *evaluator.Context) FighterProgram {
	if ctx.AnimFromOpponent {
		return p.opp
	}
	return p.own
}

// fighterTickOutput is tickFighter's result -- kept as a plain returned
// struct (not a shared mutable field) so the calls tickSlots makes (one per
// slot) stay independent.
type fighterTickOutput struct {
	Runtime   FighterRuntime
	Frame     air.Frame
	HasHitDef bool
	HitDef    cns.Controller
	// HitSide is the teamside of that HitDef.
	HitSide  match.Side
	Sounds   []evaluator.SoundEvent
	Warnings []string
	// Frozen reports the fighter was frozen this tick (its hit pause after a
	// hit it landed, or a pause that left it no move time): only controllers
	// flagged ignorehitpause ran, Time/AnimElapsed were held, and Tick skips
	// its physics. A defender's shake freezes nothing (decision 039).
	Frozen bool
	// Start is the position the fighter's movement started from, after its
	// controllers (Ikemen GO oldPos, set at posUpdate, char.go:10086).
	Start match.Position
}

// specialStates are the negative states run every tick before the current
// one, in Ikemen GO's order (char.go actionRun): -4, which no pause or helper
// limit stops, then -3, -2 and -1.
var specialStates = [...]int{-4, -3, -2, -1}

// inGuardState is Ikemen GO's inGuardState (char.go:9958-9961): the guard
// start, guarding, guard end and guard hit states.
func inGuardState(no int) bool {
	return no == 120 || no >= 130 && no <= 132 || no == 140 || no >= 150 && no <= 155
}

// canGuardNow is Ikemen GO's SCF_guard (char.go:12535-12543), set after the
// states run: idle with control (or landing, 52), or already guarding,
// holding back (or under autoguard), in a stance whose guard the states have
// not turned off.
func canGuardNow(ctx *evaluator.Context, back bool) bool {
	idle := (ctx.Ctrl || ctx.StateNo == 52) && ctx.MoveType == 'I'
	if !idle && !inGuardState(ctx.StateNo) {
		return false
	}
	if !back && !ctx.Asserted.Has("autoguard") {
		return false
	}
	switch ctx.StateType {
	case 'S':
		return !ctx.Asserted.Has("nostandguard")
	case 'C':
		return !ctx.Asserted.Has("nocrouchguard")
	case 'A':
		return !ctx.Asserted.Has("noairguard")
	}
	return false
}

// guards reports whether the defender guards an attack of params, Ikemen GO
// hitResultCheck (char.go:11466-11503): it can guard, is not already being
// hit by an unguarded hit, the attacker is not unguardable, the guardflag
// covers its stance, and it survives the guard damage.
func guards(attacker, defender *evaluator.Context, params combat.HitDefParams, guardDamage int) bool {
	if !defender.Guarding || attacker.Asserted.Has("unguardable") {
		return false
	}
	if defender.MoveType == 'H' && !defender.GetHit.Guarded {
		return false
	}
	covered := false
	switch defender.StateType {
	case 'S':
		covered = params.GuardFlag&combat.GuardHigh != 0
	case 'C':
		covered = params.GuardFlag&combat.GuardLow != 0
	case 'A':
		covered = params.GuardFlag&combat.GuardAir != 0
	}
	if !covered {
		return false
	}
	return defender.Health > guardChip(guardDamage, defender.Health, params) || defender.NoKO || defender.Asserted.Has("noguardko")
}

// guardChip is the guard damage a defender of life takes: with guard.kill 0
// it stops at life - 1 (computeDamage's kill flag, char.go:8907-8915).
func guardChip(guardDamage, life int, params combat.HitDefParams) int {
	if !params.GuardKill && guardDamage >= life {
		return max(life-1, 0)
	}
	return guardDamage
}

// riseFromLyingDown is the engine's own end of a lie-down, Ikemen GO actionRun (char.go:
// 12573-12577, 12702-12704): a fighter lying in state 5110 for at least a
// tick whose down recover time ran out, alive and without
// nogetupfromliedown, enters 5120 and runs it; otherwise the time counts
// down while it lies there. Each hit sets the time (downRecoverTime).
func riseFromLyingDown(ctx *evaluator.Context, prog FighterProgram, runs *stateRuns) error {
	if ctx.StateNo != 5110 {
		return nil
	}
	if ctx.Time >= 1 && ctx.GetHit.DownRecoverTime <= 0 && !ctx.KnockedOut && !ctx.Asserted.Has("nogetupfromliedown") && prog.hasState(5120) {
		ctx.PrevStateNo = ctx.StateNo
		ctx.StateNo = 5120
		ctx.ResetCounters()
		ctx.StateChanged = true
		return runs.followChanges(fighterPrograms{prog, prog}, ctx, false)
	}
	if ctx.GetHit.DownRecoverTime > 0 {
		ctx.GetHit.DownRecoverTime--
	}
	return nil
}

// fastRecoverFromLyingDown shortens the lie-down of a fighter that presses a
// key (Char.tick, once the hits are resolved, char.go:13231-13242): one that can recover (its HitDef's down.recover),
// has time left lying, has fallen or lies down, and has not asserted
// nofastrecoverfromliedown, takes RandI(1, (time+1)/2) off the time, drawn
// from the match's seed. The key is a press of the tick (a counter at 1), any
// direction or button but the menu's.
func fastRecoverFromLyingDown(rt *FighterRuntime, keys *input.State, seed int32) int32 {
	ctx := &rt.Context
	hit := &ctx.GetHit
	if !hit.DownRecover || hit.DownRecoverTime <= 0 || ctx.Asserted.Has("nofastrecoverfromliedown") {
		return seed
	}
	if hit.FallCount <= 0 && ctx.StateType != 'L' {
		return seed
	}
	if !keys.AnyKeyPressed() {
		return seed
	}
	ctx.RandSeed = seed
	hit.DownRecoverTime -= int(evaluator.RandomRange(ctx, 1, int32((hit.DownRecoverTime+1)/2)))
	return ctx.RandSeed
}

// guardGetter is who an attack's guard distance is measured to: a player
// (slot, its standby read from the match) or one of its helpers (slot -1).
type guardGetter struct {
	slot int
	self *FighterRuntime
	side match.Side
	x    float64
}

// inGuardDist reports that an attack is within guard distance of the getter,
// a player or a helper (char.go:14140-14183 runs for each of them): a fighter
// or helper attacking (its HitDef's guard.dist, the size.attack.dist.width
// constants without one) or a projectile, whose HitDef can hit the getter. A
// getter on standby is in nobody's; neither is one an attacker on standby
// reaches. Ikemen GO decides it in hit detection for the next tick
// (char.go:14152-14188, 14426-14450; reset at 12768).
// shortcut: the y and z guard distances are not checked.
func inGuardDist(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, live []int, getter guardGetter) bool {
	if getter.slot >= 0 && state.IsStandby(getter.slot) {
		return false
	}
	// The distance is the attacker's, in its own space (char.go:14160, 14421).
	getterScl := getter.self.Context.Scl()
	distance := func(from match.Position, fromScl float64, facing match.Facing) float64 {
		gap := match.ToCommon(getter.x, getterScl) - match.ToCommon(from.X, fromScl)
		return match.FromCommon(gap, fromScl) * facingSign(facing)
	}
	within := func(d float64, dist [2]float64) bool { return d < dist[0] && d > -dist[1] }
	attacks := func(rt *FighterRuntime) bool {
		if rt == getter.self || rt.Context.MoveType != 'A' {
			return false
		}
		// Whom the HitDef can hit follows its own teamside (char.go:14152).
		hitSide := rt.Context.Side
		if rt.HitDef.Type != "" {
			hitSide = rt.HitDefSide
		}
		if !affectsSide(rt.HitDef, hitSide, getter.side) {
			return false
		}
		d := distance(rt.Context.Position, rt.Context.Scl(), rt.Context.Facing)
		// Two fighters at one place are 0 apart, which no reach takes in when it has nothing
		// behind (distX, v1.0.0, char.go:8993-8997, 13466).
		if math.Abs(d) < samePlace {
			d = 0
		}
		return within(d, rt.Context.HitDefGuardDist)
	}
	for _, i := range live {
		if !state.IsStandby(i) && attacks(&runtimes[i]) {
			return true
		}
		for h := range runtimes[i].Helpers {
			if attacks(&runtimes[i].Helpers[h].FighterRuntime) {
				return true
			}
		}
		for p := range runtimes[i].Projectiles {
			proj := &runtimes[i].Projectiles[p]
			// One that is over but has hits left counts while its last animation plays, as it can
			// hit (v1.0.0, char.go:13680-13741).
			if proj.Hits <= 0 {
				continue
			}
			// A player's own projectile of its own teamside does not count
			// (char.go:14409-14412).
			if i == getter.slot && proj.Side == getter.side {
				continue
			}
			if affectsTeam(proj.AffectTeam, proj.Side, getter.side) && within(distance(proj.Position, proj.LocalScl(), proj.Facing), proj.GuardDist) {
				return true
			}
		}
	}
	return false
}

// setGuardDist is the guard distance flag of the last hit detection of every
// player and helper: the player's own, and the helper's own and its copy in
// the player's helper snapshots, which the player's states read.
func setGuardDist(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	for _, i := range live {
		rt := &runtimes[i]
		rt.Context.InGuardDist = inGuardDist(state, runtimes, live, guardGetter{slot: i, self: rt, side: state.Fighters[i].Side, x: rt.Context.Position.X})
		for h := range rt.Helpers {
			helper := &rt.Helpers[h].FighterRuntime
			helper.Context.InGuardDist = inGuardDist(state, runtimes, live, guardGetter{slot: -1, self: helper, side: helper.Context.Side, x: helper.Context.Position.X})
			if h < len(rt.Context.Helpers) {
				rt.Context.Helpers[h].InGuardDist = helper.Context.InGuardDist
			}
		}
	}
}

// projGuardDist is a projectile's guard.dist x reach, by default the
// size.proj.attack.dist.width constants (char.go:873-877, bytecode.go:9917-9928);
// none without a valid attr, which Ikemen GO's guard distance needs
// (char.go:14424).
func projGuardDist(hitDef cns.Controller, ctx *evaluator.Context) [2]float64 {
	if attr, err := evaluator.ParseAttr(hitDef.Parameters["attr"], true); err != nil || attr <= 0 {
		return [2]float64{}
	}
	reach := [2]float64{
		ctx.Consts.Lookup("size.proj.attack.dist.width.front").Number,
		ctx.Consts.Lookup("size.proj.attack.dist.width.back").Number,
	}
	return statemachine.OverrideGuardDist(reach, hitDef, ctx)
}

// endGuard is the engine's own end of the guard end state (char.go:
// 12579-12583): once its animation is over, state 140 goes to 0 standing, 11
// crouching or 51 in the air, turning as any change of state does (TurnOnChange).
func endGuard(ctx *evaluator.Context, progs fighterPrograms, runs *stateRuns) error {
	for ctx.StateNo == 140 && ctx.Time >= animationLength(findAnimation(progs.anims(ctx), ctx.Anim)) {
		next := 0
		switch ctx.StateType {
		case 'C':
			next = 11
		case 'A':
			next = 51
		}
		statemachine.TurnOnChange(ctx)
		basicChangeState(ctx, progs.states(ctx), next)
		if err := runs.followChanges(progs, ctx, false); err != nil {
			return err
		}
	}
	return nil
}

// hitSound is a HitDef's hitsound or guardsound, char.go:12100-12130: none
// by default; "S" reads the character's own sounds, no prefix or "F" the
// common sound file. It plays on the HitDef's hitsound.channel (guardsound.channel), by default the character's
// data.hitsound.channel, from the place of the char that is hit (v1.0.0, char.go:11546-11573).
func hitSound(hitDef cns.Controller, guarded bool, ctx *evaluator.Context, hit evaluator.TargetRef) (evaluator.SoundEvent, bool) {
	key := "hitsound"
	if guarded {
		key = "guardsound"
	}
	raw := strings.TrimSpace(hitDef.Parameters[key])
	if raw == "" {
		return evaluator.SoundEvent{}, false
	}
	common := true
	switch raw[0] {
	case 'S', 's':
		common, raw = false, raw[1:]
	case 'F', 'f':
		raw = raw[1:]
	}
	parts := evaluator.SplitList(raw)
	groupRaw, sampleRaw := parts[0], ""
	if len(parts) > 1 {
		sampleRaw = parts[1]
	}
	group, err := evaluator.EvaluateMut(strings.TrimSpace(groupRaw), ctx)
	if err != nil || group.Int() < 0 {
		return evaluator.SoundEvent{}, false
	}
	sample := 0
	if strings.TrimSpace(sampleRaw) != "" {
		v, err := evaluator.EvaluateMut(strings.TrimSpace(sampleRaw), ctx)
		if err != nil || v.Int() < 0 {
			return evaluator.SoundEvent{}, false
		}
		sample = v.Int()
	}
	channel := ctx.Consts.Lookup("data." + key + ".channel").Int()
	if expr, written := hitDef.Parameters[key+".channel"]; written {
		v, err := evaluator.EvaluateMut(expr, ctx)
		if err == nil {
			channel = v.Int()
		}
	}
	return evaluator.SoundEvent{Group: group.Int(), Sample: sample, Common: common, Channel: channel, From: ctx.HelperSerial,
		At: hit, AtOther: true, Mix: statemachine.DefaultMix()}, true
}

// hitSpark is the spark a landed (or guarded) hit shows, Ikemen GO hitspark
// (v1.0.0, char.go:11468-11525), reported as a HitSpark event: anim is sparkno (or
// guard.sparkno) as written, else the attacker's data.sparkno (data.guard.
// sparkno). Its place is in world space (Y up): x is the edge of the target, as wide as its body is
// then, less sparkxy's x toward the target: its front when the two face each other, its back when they
// face the same way; y is the attacker's height plus sparkxy's y. The spark of a projectile
// (attacker is then the projectile's place) is sparkxy from the projectile. sparkscale is sparkscale (guard.sparkscale when guarded), 1, 1 without,
// which the consumer draws the spark at on top of the attacker's ratio.
func hitSpark(attacker, defender *evaluator.Context, params map[string]string, guarded, projectile bool) evaluator.ControllerEvent {
	anim := strings.TrimSpace(params["sparkno"])
	if anim == "" {
		anim = strconv.Itoa(attacker.Consts.Lookup("data.sparkno").Int())
	}
	if guarded {
		anim = strings.TrimSpace(params["guard.sparkno"])
		if anim == "" {
			anim = strconv.Itoa(attacker.Consts.Lookup("data.guard.sparkno").Int())
		}
	}
	offset := sparkXY(params, attacker)
	defFacing, attFacing := facingSign(defender.Facing), facingSign(attacker.Facing)
	front, back := defender.Body.Widths(defender.Consts, defender.Scl())
	edge := -back
	if attacker.Facing != defender.Facing {
		edge = front
	}
	// The spark is the attacker's: its place is worked out in the common space
	// and given in the attacker's (char.go:11343-11375).
	attScl, defScl := attacker.Scl(), defender.Scl()
	x := match.ToCommon(defender.Position.X, defScl) + match.ToCommon(edge*defFacing, defScl) - match.ToCommon(offset[0]*attFacing, attScl)
	x = match.FromCommon(x, attScl)
	if projectile {
		x = attacker.Position.X + offset[0]*attFacing
	}
	y := attacker.Position.Y - offset[1]
	scaleKey := "sparkscale"
	if guarded {
		scaleKey = "guard.sparkscale"
	}
	scale := [2]float64{1, 1}
	for i, part := range evaluator.SplitList(params[scaleKey]) {
		if i > 1 {
			break
		}
		if v, err := evaluator.EvaluateMut(part, attacker); err == nil {
			scale[i] = v.Float()
		}
	}
	return evaluator.ControllerEvent{Type: "HitSpark", Params: []evaluator.EventParam{
		{Name: "anim", Raw: anim},
		{Name: "x", Values: []float64{x}},
		{Name: "y", Values: []float64{y}},
		{Name: "sparkscale", Values: scale[:]},
	}}
}

// noteSpark keeps for MoveHitVar where the spark of ctx's hit is, from a char that stands at at and faces facing, before
// placeSpark (mhv.sparkxy, v1.0.0, char.go:11468-11510).
func noteSpark(ctx *evaluator.Context, spark evaluator.ControllerEvent, at match.Position, facing match.Facing) {
	x, y := spark.Param("x").Values[0], spark.Param("y").Values[0]
	ctx.MoveHit.Spark = [2]float64{(x - at.X) * facingSign(facing), at.Y - y}
}

// placeSpark moves a spark of the space of ratio scl from where the char it is placed on stands to where that char is
// drawn, and has it face as that char does: a spark is an explod bound to it for a tick (Explod.setPos and update,
// v1.0.0, char.go:1768-1777, 1990). The two places are apart by the drawing offset, and by the tick's movement when
// the char was pushed in the tick before. A host adds nothing to the event's place.
// shortcut: a char held inside the screen after its hit does not take the spark along.
func placeSpark(spark evaluator.ControllerEvent, on *evaluator.Context, scl float64) evaluator.ControllerEvent {
	shown := shownPlace(on)
	x, y := spark.Param("x").Values, spark.Param("y").Values
	x[0] += match.Rescale(shown.X-on.Position.X, on.Scl(), scl)
	y[0] += match.Rescale(shown.Y-on.Position.Y, on.Scl(), scl)
	spark.Params = append(spark.Params, evaluator.EventParam{Name: "facing", Values: []float64{facingSign(on.Facing)}})
	return spark
}

// sparkXY is the sparkxy of a HitDef.
func sparkXY(params map[string]string, ctx *evaluator.Context) (offset [2]float64) {
	for i, part := range evaluator.SplitList(params["sparkxy"]) {
		if i > 1 {
			break
		}
		if v, err := evaluator.EvaluateMut(part, ctx); err == nil {
			offset[i] = v.Float()
		}
	}
	return offset
}

// armHitDef keeps the fighter's active HitDef: a HitDef its states ran this
// tick with a valid attr replaces it and may hit again; a cleared
// HitDefAttr (a state change without hitdefpersist) disarms it.
func armHitDef(rt *FighterRuntime, out fighterTickOutput, slot int) {
	if rt.Context.HitDefAttr == 0 || rt.Context.ReversalAttr != 0 {
		rt.HitDef, rt.HitDefHits, rt.hitDefHelpers, rt.parsedHitDef = cns.Controller{}, 0, nil, nil
		return
	}
	if out.HasHitDef {
		rt.HitDef, rt.HitDefSide, rt.HitDefHits = out.HitDef, out.HitSide, 0
		rt.hitDefHelpers, rt.parsedHitDef, rt.hitDefOwner = nil, nil, rt.stateOwner(slot)
	}
}

// lowerThrownUp moves a fighter that a hit throws up from the ground by its movement.down.gethit.offset (posUpdate,
// v1.0.0, char.go:9807-9817): x goes to the right whichever way it faces, its facing being multiplied in twice
// (addX, char.go:7509; drill-lying, tick 302).
func lowerThrownUp(ctx *evaluator.Context) {
	own := float64(ctx.Consts.RawLocalScl())
	x := match.Rescale(ctx.Consts.Lookup("movement.down.gethit.offset.x").Float(), own, ctx.Scl())
	y := match.Rescale(ctx.Consts.Lookup("movement.down.gethit.offset.y").Float(), own, ctx.Scl())
	ctx.Position = match.Position{X: ctx.Position.X + x, Y: ctx.Position.Y - y}.Float32()
}

// dropHitPauseOfTheHit takes the hit pause off a char hit in the tick.
func dropHitPauseOfTheHit(rt *FighterRuntime) {
	if !rt.gotHit {
		return
	}
	rt.gotHit, rt.HitPause = false, 0
	// (v1.0.0, char.go:12627-12630)
	ctx := &rt.Context
	if ctx.StateType == 'L' && ctx.Position.Y == 0 && ctx.GetHit.Yvel != 0 {
		rt.downHitOffset = true
	}
}

// hitDefReady reports whether the fighter's HitDef can hit this tick: armed,
// not spent on a HitOnce hit, and the fighter attacking as the hits began (hitActive,
// char.go:12984, 11168-11171).
func hitDefReady(rt *FighterRuntime) bool {
	return rt.HitDef.Type != "" && rt.HitDefHits != allSlots && rt.hitActive
}

// attackOver100 is [Data] attack over 100, times an AttackMulSet's multiplier when it has one, in
// float32 as Ikemen GO (v1.0.0, char.go:11360).
func attackOver100(attacker *evaluator.Context, hasMul bool, mul float64) float64 {
	attack := float32(attacker.Consts.Lookup("data.attack").Number) / 100
	if hasMul {
		attack *= float32(mul)
	}
	return float64(attack)
}

// redLifeMultiplier is damageMultiplier for the red life: AttackMulSet's redlife, not its
// damage (attackMul[1], bytecode.go:11828-11831), over the defender's final defence.
func redLifeMultiplier(attacker, defender *evaluator.Context) float64 {
	attack := attackOver100(attacker, attacker.HasAttackMulRedLife, attacker.AttackMulRedLife)
	defence := defender.FinalDefence()
	if defence == 0 {
		return attack
	}
	return attack / defence
}

// damageMultiplier is the attacker's attack over the defender's final
// defence, Ikemen GO's atkmul / finalDefense (char.go:8897, 12997-13001):
// [Data] attack and defence over 100, the defence times its DefenceMulSet
// multiplier unless that waits for a hit and the defender is not in one.
func damageMultiplier(attacker, defender *evaluator.Context) float64 {
	attack := attackOver100(attacker, attacker.HasAttackMul, attacker.AttackMul)
	defence := defender.FinalDefence()
	if defence == 0 {
		return attack
	}
	return attack / defence
}

// countDownHitOverride counts each HitOverride slot down a tick when the fighter
// is outside its hit pause, before anyone acts (actionPrepare,
// char.go:12375-12381): a slot of time 1 written by a controller stays through
// that tick's hit detection and is gone when the fighter next acts (-1 is for
// ever).
func countDownHitOverride(ctx *evaluator.Context) {
	for i := range ctx.HitOverrides {
		if ctx.HitOverrides[i].Time > 0 {
			ctx.HitOverrides[i].Time--
		}
	}
}

// countDownHitBy counts each active HitBy slot down a tick, clearing it at 0
// (Ikemen GO char.go:12365-12371, before anyone acts, outside the
// hit pause).
func countDownHitBy(ctx *evaluator.Context) {
	for i := range ctx.HitBy {
		if ctx.HitBy[i].Time <= 0 {
			continue
		}
		ctx.HitBy[i].Time--
		if ctx.HitBy[i].Time == 0 {
			ctx.HitBy[i] = evaluator.HitBySlot{}
		}
	}
}

// settleInterPos sets the position the camera follows (Ikemen GO's update,
// char.go:13004-13016): after the fighter's movement and before this tick's
// push, its position, or the position its movement started from when it was
// pushed in the tick before (its interpolation is held then) or when its
// position is frozen (posUpdate puts it there and update does not move it).
// A fighter that did not act keeps what it had. The pushed flag is read and
// cleared whether the fighter acted or not (char.go:13036-13042).
// shortcut: a fighter bound to a target does not follow the target's
// interpolation (char.go:10270-10296).
func settleInterPos(rt *FighterRuntime, out fighterTickOutput) {
	ctx := &rt.Context
	rt.movedAlone = false
	pushed := ctx.Pushed
	moved := ctx.PosMoved
	ctx.Pushed, ctx.PosMoved = false, [2]bool{}
	if out.Frozen {
		// It does not act: its interPos is the one it held, but a controller
		// that moved it sets that too (char.go:7760-7800).
		ctx.InterPos = ctx.HeldPos
		if moved[0] {
			ctx.InterPos.X = ctx.Position.X
		}
		if moved[1] {
			ctx.InterPos.Y = ctx.Position.Y
		}
		ctx.HeldPos = ctx.InterPos
		return
	}
	start := out.Start
	if moved[0] {
		start.X = ctx.Position.X
	}
	if moved[1] {
		start.Y = ctx.Position.Y
	}
	if pushed || ctx.PosFreeze {
		ctx.InterPos = start
	} else {
		ctx.InterPos = ctx.Position
		rt.shownFrom, rt.movedAlone = start, true
	}
	ctx.HeldPos = ctx.InterPos
}

// shownBeforeLast is the part of the tick's movement shown by the frame before its last one, 0
// when it has one frame.
func (cfg TickConfig) shownBeforeLast() float32 {
	if len(cfg.Shown) < 2 {
		return 0
	}
	return cfg.Shown[len(cfg.Shown)-2]
}

// shown is the part of the tick's movement the frame shows, all of it when the caller does not say.
func (cfg TickConfig) shown(frame int) float32 {
	if frame >= len(cfg.Shown) {
		return 1
	}
	return cfg.Shown[frame]
}

// showMovement puts the place the camera follows of the chars that moved in the tick at the part
// shown of their movement (update, v1.0.0, char.go:12431-12446), all of it for 1. One a bind
// holds goes with its binder's.
func showMovement(runtimes *[match.MaxPlayers]FighterRuntime, live []int, shown float32) {
	forEachChar(runtimes, live, func(_ evaluator.TargetRef, rt *FighterRuntime) {
		ctx := &rt.Context
		if !rt.movedAlone || (ctx.GetHit.Bind.Held && ctx.GetHit.Bind.Time != 0) {
			return
		}
		left := float64(1 - shown)
		ctx.InterPos = match.Position{
			X: ctx.Position.X - (ctx.Position.X-rt.shownFrom.X)*left,
			Y: ctx.Position.Y - (ctx.Position.Y-rt.shownFrom.Y)*left,
		}.Float32()
	})
}

// holdInside brings a fighter back inside the screen and the stage, the camera following it there
// (xScreenBound, v1.0.0, char.go:10031-10051): at the end of its action and of every frame.
func holdInside(rt *FighterRuntime, limits [2]float64, screen [2]float64) {
	ctx := &rt.Context
	x := heldX(ctx, limits, screen)
	if x == ctx.Position.X {
		return
	}
	ctx.Position.X, ctx.HeldPos.X, ctx.InterPos.X, rt.shownFrom.X = x, x, x, x // setPosX with all (char.go:10049)
}

// cameraTargets are what the players give the camera.
func cameraTargets(runtimes *[match.MaxPlayers]FighterRuntime, live []int) [match.MaxPlayers]CameraTarget {
	var targets [match.MaxPlayers]CameraTarget
	for _, i := range live {
		targets[i] = cameraTargetOf(&runtimes[i].Context)
		targets[i].Helpers = helperCameraTargets(runtimes[i].Helpers)
	}
	return targets
}

// heldX is where the screen, then the stage, let the fighter stand: the screen unless a ScreenBound
// controller lifted it this tick, the fighter is on standby or no screen is set (left not
// below right), the stage unless the controller's stagebound did.
func heldX(ctx *evaluator.Context, limits [2]float64, screen [2]float64) float64 {
	x := ctx.Position.X
	if ctx.ScreenBound && !ctx.Standby && screen[0] < screen[1] {
		left, right := screenSpan(ctx, screen)
		x = clampX(x, left, right)
	}
	if ctx.StageBound {
		scl := ctx.Scl()
		x = clampX(x, match.FromCommon(limits[0], scl), match.FromCommon(limits[1], scl))
	}
	return match.Float32(x)
}

// holdAllInside is holdInside for every player and helper.
func holdAllInside(runtimes *[match.MaxPlayers]FighterRuntime, live []int, limits [2]float64, screen [2]float64) {
	for _, i := range live {
		holdInside(&runtimes[i], limits, screen)
		for h := range runtimes[i].Helpers {
			holdInside(&runtimes[i].Helpers[h].FighterRuntime, limits, screen)
		}
	}
}

// screenSpan is where the screen lets a fighter stand, in its own space: the edge widths
// its Width controllers gave keep its body inside, the front one on the side it faces,
// the back one behind it (xScreenBound, v1.0.0, char.go:10035-10041).
func screenSpan(ctx *evaluator.Context, screen [2]float64) (left, right float64) {
	scl := ctx.Scl()
	low, high := ctx.Body.Edge[0], -ctx.Body.Edge[1]
	if ctx.Facing == match.FacingRight {
		low, high = -high, -low
	}
	return low + match.FromCommon(screen[0], scl), high + match.FromCommon(screen[1], scl)
}

// CameraTarget is what one fighter gives the camera for a tick (Ikemen GO
// track, char.go:12826-12873): whether it is on the field, the position the
// camera follows, whether it follows it on each axis (movecamera), and its
// velocity along the screen, 0 for a fighter that cannot move.
type CameraTarget struct {
	Present  bool
	InterPos match.Position
	// Left and Right are the edges of its body the camera keeps in view: InterPos.X
	// less or plus the front and back width edges of the Width controller on each
	// side, as the camera of Ikemen GO sees it (charleft and charright, char.go:12826-12835).
	Left, Right float64
	MoveCamera  [2]bool
	VelX        float64
	// Helpers are its helpers the camera follows too: those a ScreenBound of theirs puts on it.
	Helpers []CameraTarget
}

// cameraTargetOf is what a char gives the camera, in the common space (track, v1.0.0,
// char.go:12256-12310).
func cameraTargetOf(ctx *evaluator.Context) CameraTarget {
	scl := ctx.Scl()
	// The camera follows the body, not the point: its width edges in front of
	// and behind it count.
	edgeLeft, edgeRight := -ctx.Body.Edge[1], ctx.Body.Edge[0]
	if ctx.Facing == match.FacingLeft {
		edgeLeft, edgeRight = -edgeRight, -edgeLeft
	}
	target := CameraTarget{
		Present:    true,
		InterPos:   match.Position{X: match.ToCommon(ctx.InterPos.X, scl), Y: match.ToCommon(ctx.InterPos.Y, scl)},
		Left:       match.ToCommon(ctx.InterPos.X+edgeLeft, scl),
		Right:      match.ToCommon(ctx.InterPos.X+edgeRight, scl),
		MoveCamera: ctx.MoveCamera,
	}
	canMove := !ctx.PosFreeze && ctx.HitPauseTime <= 0
	if canMove {
		target.VelX = match.ToCommon(ctx.Velocity.X, scl)
	}
	return target
}

// helperCameraTargets are the targets of the helpers the camera follows, nil when it follows
// none: a helper starts each of its actions off the camera (char.go:11789-11793).
func helperCameraTargets(helpers []Helper) []CameraTarget {
	var targets []CameraTarget
	for h := range helpers {
		ctx := &helpers[h].Context
		if ctx.MoveCamera[0] || ctx.MoveCamera[1] {
			targets = append(targets, cameraTargetOf(ctx))
		}
	}
	return targets
}

// limits are the ends of the stage in the common space. Bounds must be set.
func (cfg *TickConfig) limits() [2]float64 {
	if cfg.Limits != nil {
		return *cfg.Limits
	}
	return [2]float64{float64(cfg.Bounds.Left), float64(cfg.Bounds.Right)}
}

// screenEdges is cfg.Screen, or the stage bounds when the caller gives no
// screen (a far-away edge on each side without bounds either).
func screenEdges(cfg TickConfig) [2]float64 {
	if cfg.Screen[0] < cfg.Screen[1] {
		return cfg.Screen
	}
	if cfg.Bounds != nil {
		return cfg.limits()
	}
	return [2]float64{-math.MaxFloat32, math.MaxFloat32}
}

// turnCtx is the Context of the fighter whose turn runs (tickFighter), one at a
// time. The controllers change it where it is: a Context is several kilobytes,
// which a state that changes hundreds of times in a tick cannot copy at each
// run, and one on the stack would be moved to the heap at every turn
// (statemachine.RunCompiledInPlace). Unsynchronized: the simulation is single-threaded.
var turnCtx evaluator.Context

// tickFighter advances one fighter's own per-tick simulation -- input
// recognition, CNS state-machine execution, and current-frame resolution
// -- given fighter, that fighter's live match.FighterState as of the start
// of this tick (position/facing/health, sourced from match.MatchState, the
// single source of truth Tick reconciles runtime.Context against every
// call).
func tickFighter(progs fighterPrograms, runtime FighterRuntime, fighter match.FighterState, opponent evaluator.Opponent, in input.TickInput, tick int, screen [2]float64, camera evaluator.Camera, round int, seed int32) (fighterTickOutput, error) {
	ctx := &turnCtx
	*ctx = runtime.Context
	noteTurnInTurnCtx()
	ctx.ScreenLeft, ctx.ScreenRight = screen[0], screen[1]
	ctx.Camera = camera
	ctx.HitPauseTime = runtime.HitPause
	ctx.PosFreeze = false // a PosFreeze controller holds for the tick it runs
	ctx.PosMoved = [2]bool{}
	ctx.Events = nil // those of its turn: a helper that acted before keeps its own aside
	// Its PalFX ages with the tick; a PalFX controller of this tick sets it afresh
	// (PalFX.step in actionFinish, char.go:12758-12760).
	if ctx.PalFX.Time != 0 {
		ctx.PalFX.Age++
	}
	if runtime.HitPause <= 0 {
		ctx.Body.Begin()
	}
	ctx.FighterState = fighter
	ctx.P2 = opponent
	ctx.OutOfState = true // until its current state runs
	ctx.Round = round
	ctx.GameTime = tick
	ctx.RandSeed = seed
	ctx.YAccel = ctx.Consts.Lookup("movement.yaccel").Number
	prog := progs.own
	// The animation tables the triggers read: the fighter's own (set once
	// at its start when not precomputed) and the opponent's, which a
	// ChangeAnim2 shows, even one run later in this tick (built once when
	// not precomputed).
	if progs.own.animIndex != nil {
		ctx.Anims = progs.own.animIndex
	} else if ctx.Anims == nil {
		ctx.Anims = progs.own.animationTable()
	}
	if ctx.OwnStates == nil {
		ctx.OwnStates = programStates{progs.own}
	}
	if progs.opp.animIndex != nil {
		ctx.OpponentAnims = progs.opp.animIndex
	} else if ctx.OpponentAnims == nil {
		ctx.OpponentAnims = progs.opp.animationTable()
	}
	ctx.Sheet = progs.own.Sheet

	// The turn comes before the commands, so back and forward follow it the
	// same tick (system.go:13953-13958); stepCommands made it with them.
	if !ctx.IsHelper && !runtime.inputStepped {
		autoTurn(ctx)
	}
	fighter.Facing = ctx.Facing
	newInputState, active := runtime.Input, ctx.ActiveCommands
	if !runtime.inputStepped {
		newInputState, active = input.StepWith(runtime.Input, tick, fighter.Facing, in, prog.Commands, input.Rules{ExtraBuffer: commandExtraTime(runtime.HitPause, ctx), FreezeBuffer: runtime.HitPause > 0, Legacy: !ctx.RunsIkemenStates(), AI: ctx.AILevel > 0})
	}
	newInputState.HeldTimes(evaluator.InputTimeKeys, ctx.InputTimes[:])
	runtime.inputStepped = false
	ctx.ActiveCommands = active
	// A helper with keyctrl is given the computer's command, whatever it is
	// (char.go:5693-5703).
	if ctx.IsHelper && active != nil && ctx.AILevel > 0 && ctx.CheatCommand != "" && !ctx.Asserted.Has("noaicheat") {
		if _, ok := firstCommandNamed(prog.Commands, ctx.CheatCommand); ok {
			active[ctx.CheatCommand] = true
		}
	}

	// The frame active as this tick begins; a state entered this tick
	// replaces it below with its first frame (decision 033).
	frame := currentFrame(findAnimation(progs.anims(ctx), ctx.Anim), ctx.AnimElapsed)

	// A fighter in hit pause (the attacker's freeze: hitPause() is only
	// hitPauseTime, char.go:9510) runs only the controllers flagged
	// ignorehitpause, advances no Time/AnimElapsed and moves no physics; input
	// recognition above keeps running. The defender's shake is not a freeze.
	// See .vibe/decisions/018, 021 and 039.
	frozen := runtime.HitPause > 0
	animBefore, elapsedBefore := ctx.Anim, ctx.AnimElapsed

	// Ikemen GO's actionRun (char.go): states -3, -2 then -1 run every
	// tick, each as its own phase, before the current state. A ChangeState
	// stops only the state it is in; the next phase still runs and sees the
	// new StateNo. A state change made by them is entered (stateChange2)
	// before the current state -- now the new one -- runs, in this tick.
	ctx.TurnSounds = nil
	var warnings []string
	unsupported := runtime.Unsupported[:0]
	skippedCalls := runtime.SkippedCalls[:0]
	ctx.StateChanged = false
	// Before an unfrozen tick's states, Ikemen GO's actionPrepare turns
	// playerpush back on and resets the push properties (char.go:12350-
	// 12361): a PlayerPush controller lasts the tick it runs in.
	// ModifyShadow and ModifyReflection are reset each tick, a hit pause included
	// (char.go:12437-12470).
	ctx.Shadow, ctx.Reflection = evaluator.ShadowModifiers{}, evaluator.ShadowModifiers{}
	if !frozen {
		// Neither is a helper's unless its own controllers ask for it, nor that of a player knocked
		// out who has a partner: it pushes nobody (v1.0.0, char.go:11790-11797).
		counts := (!ctx.IsHelper || ctx.PlayerType) && (!ctx.KnockedOut || ctx.NumPartner() == 0)
		ctx.PlayerPush = counts && ctx.RoundState > 0 && ctx.RoundState < 4
		ctx.PushPriority = 0
		ctx.PushAffectTeam = 1
	}
	runtime.turnTaken = true
	asserted := ctx.Asserted
	if frozen && ctx.RunsWinMugenStates() {
		ctx.Asserted = runtime.given.on(asserted.KeptInHitPause())
	} else {
		// The states assert them again (char.go:12423-12434).
		ctx.Asserted = runtime.given.on(evaluator.AssertFlags{})
		ctx.DrawPlainly()
	}
	if hasBasicActions(ctx) {
		basicActions(ctx, prog, in.Directions(fighter.Facing), newInputState.UpPressed(), asserted)
	}
	if ctx.StateType != 'A' {
		ctx.AirJumpCount = 0 // char.go:12347
	}
	// The walk of the next tick reads this one's flag, after this tick's walk
	// has read the one before (char.go:12332, 12419).
	ctx.PrevNoStandGuard = asserted.Has("nostandguard")
	for _, number := range specialStates {
		// A helper runs one only with its keyctrl (char.go:12506-12527), and a
		// fighter in its opponent's states runs only its own -2.
		if !prog.hasState(number) || (ctx.IsHelper && !helperRunsSpecial(ctx, number)) || (ctx.InOpponentStates && number != -2 && number != -4) {
			continue
		}
		special, err := prog.stepIn(ctx, number, frozen)
		if err != nil {
			return fighterTickOutput{}, err
		}
		warnings = append(warnings, special.Warnings...)
		unsupported = appendMissing(unsupported, special.Unsupported)
		skippedCalls = appendMissing(skippedCalls, special.SkippedCalls)
	}
	// A ChangeState made by -3/-2/-1 -- even into the current number -- or
	// one left pending by a hit pause or by a hit is entered now, before the
	// current state runs (Ikemen GO stateChange2, char.go:12529). During a hit
	// pause the entry waits (char.go:6943-6944).
	enter := ctx.StateChanged || (ctx.StateEntryPending && !frozen)
	if enter && frozen {
		ctx.StateEntryPending = true
	}
	time := 0
	if !ctx.StateChanged {
		time = ctx.Time // 1 in the 5030 of a fighter that lost its last life out of a hit (knockOutLifeless)
	}
	ctx.StateChanged = false
	if enter && !frozen {
		ctx.StateEntryPending = false
		entered, _ := progs.states(ctx).stateHeader(ctx.StateNo)
		if _, err := enterState(ctx, entered); err != nil {
			return fighterTickOutput{}, err
		}
		ctx.Time = time
		// Ikemen GO applies the new animation in stateChange2, before
		// collision detection: this tick uses its first frame (char.go:6943,
		// 13049-13062).
		frame = currentFrame(findAnimation(progs.anims(ctx), ctx.Anim), ctx.AnimElapsed)
	}

	ctx.OutOfState = false
	result, err := progs.states(ctx).stepIn(ctx, ctx.StateNo, frozen)
	if err != nil {
		return fighterTickOutput{}, err
	}
	runs := stateRuns{warnings: warnings, unsupported: unsupported, skippedCalls: skippedCalls}
	runs.add(&result, ctx)
	// A ChangeState made by the current state enters the new state and runs
	// it in this same tick (Ikemen GO changeStateEx, char.go:6966-6994).
	if err := runs.followChanges(progs, ctx, frozen); err != nil {
		return fighterTickOutput{}, err
	}
	warnings, unsupported, skippedCalls = runs.warnings, runs.unsupported, runs.skippedCalls
	// Guarding, then the guard entry again, after the states (char.go:
	// 12535-12551): a fighter that pressed back this tick starts guarding now.
	held := in.Directions(fighter.Facing)
	ctx.Guarding = canGuardNow(ctx, held.Back || runtime.holdsPlayersBack)
	// Here the change turns a MUGEN character toward an opponent behind it:
	// minus is 0 (char.go:6966-6974).
	if startsGuard(ctx, held.Back, ctx.Asserted.Has("nohardcodedkeys")) {
		statemachine.TurnOnChange(ctx)
		basicChangeState(ctx, prog, 120)
		if err := runs.followChanges(progs, ctx, frozen); err != nil {
			return fighterTickOutput{}, err
		}
		warnings, unsupported, skippedCalls = runs.warnings, runs.unsupported, runs.skippedCalls
	}
	// State +1 (stored as -10) runs after the current state, even in a pause
	// (char.go:12551-12561); a state change it makes is entered and run too.
	if prog.hasState(zssexec.RelativeState) {
		ctx.OutOfState = true
		after, err := prog.stepIn(ctx, zssexec.RelativeState, frozen)
		ctx.OutOfState = false
		if err != nil {
			return fighterTickOutput{}, err
		}
		runs.add(&after, ctx)
		if err := runs.followChanges(progs, ctx, frozen); err != nil {
			return fighterTickOutput{}, err
		}
		warnings, unsupported, skippedCalls = runs.warnings, runs.unsupported, runs.skippedCalls
	}
	if !frozen {
		statemachine.GroundDust(ctx)
	}
	// A change of state waits for the end of a hit pause to be entered, and as long as it waits the
	// state runs a second time here, its ignorehitpause controllers (v1.0.0, char.go:11990-11994;
	// stateChange2, 6722-6745).
	if frozen && ctx.StateEntryPending {
		again, err := progs.states(ctx).stepIn(ctx, ctx.StateNo, frozen)
		if err != nil {
			return fighterTickOutput{}, err
		}
		runs.add(&again, ctx)
		if err := runs.followChanges(progs, ctx, frozen); err != nil {
			return fighterTickOutput{}, err
		}
		warnings, unsupported, skippedCalls = runs.warnings, runs.unsupported, runs.skippedCalls
	}
	if !frozen {
		// The body is settled between the states and what the engine itself changes: getting up, the end of
		// the guard, the movement (v1.0.0, char.go:11997-12030): a landing changes it at the next action only.
		ctx.Body.Settle(ctx.StateType)
		if err := riseFromLyingDown(ctx, prog, &runs); err != nil {
			return fighterTickOutput{}, err
		}
		if err := endGuard(ctx, progs, &runs); err != nil {
			return fighterTickOutput{}, err
		}
		warnings, unsupported, skippedCalls = runs.warnings, runs.unsupported, runs.skippedCalls
	}
	// A fighter in a guard state guards, back held or not: the guard end (140)
	// still blocks (Char.update, char.go:12895-12904).
	if inGuardState(ctx.StateNo) {
		ctx.Guarding = true
	}
	if frozen {
		warnings = warnProjectilesRefused(ctx, &runs)
	}
	sounds := ctx.TurnSounds
	if frozen {
		ctx.TurnSounds = nil
		// The runtime as it came in, with this tick's context, input and
		// reports: every other field carries over.
		// A ChangeAnim of the hit pause shows its frame at once (char.go:5043).
		changed := ctx.Anim != animBefore || ctx.AnimElapsed != elapsedBefore
		if changed || !runtime.hasShown {
			frame = currentFrame(findAnimation(progs.anims(ctx), ctx.Anim), ctx.AnimElapsed)
		} else {
			frame = runtime.shown
		}
		frozenRuntime := runtime
		frozenRuntime.shown, frozenRuntime.hasShown = frame, true
		frozenRuntime.Context, frozenRuntime.Input = *ctx, newInputState
		frozenRuntime.Unsupported, frozenRuntime.SkippedCalls = unsupported, skippedCalls
		// A HitDef that a controller with ignorehitpause gives in the pause can hit at once (hitDef.Run,
		// v1.0.0; atktmp is set whatever the pause, char.go:12409-12411).
		return fighterTickOutput{Runtime: frozenRuntime, Frame: frame, Frozen: true, Sounds: sounds, Warnings: warnings, HasHitDef: runs.hasHitDef, HitDef: runs.hitDef, HitSide: runs.hitSide}, nil
	}
	// Ikemen GO actionRun moves the fighter after its states (posUpdate, v1.0.0,
	// char.go:12029), then lands it (char.go:12030-12036).
	start := ctx.Position
	ctx.PosMoved = [2]bool{} // what moves it from here on moves the start too
	// NoCornerPush is read as the tick's states left it: it removes the distance,
	// not the friction (v1.0.0, char.go:9774-9777).
	if ctx.Asserted.Has("nocornerpush") {
		ctx.CornerDist = 0
	}
	// A PosFreeze holds what moves it after (char.go:9807-9824; drill-lying, tick 644).
	if runtime.downHitOffset && ctx.GetHit.Bind.Time == 0 {
		lowerThrownUp(ctx)
	}
	runtime.downHitOffset = false
	moved := physics.Move(ctx.FighterState, gravityFor(ctx), ctx.CornerDist)
	// The facing a hit asked for is taken after the movement (char.go:12591-12592).
	if ctx.PendingFacing != 0 {
		moved.Facing = match.FacingRight
		if ctx.PendingFacing < 0 {
			moved.Facing = match.FacingLeft
		}
		ctx.PendingFacing = 0
	}
	if ctx.PosFreeze {
		// CSF_posfreeze keeps the position, the corner push still moving it;
		// the velocity still changes (char.go:10102-10105, then the physics
		// types).
		moved.Position = ctx.Position
		moved.Position.X = match.Float32(moved.Position.X + ctx.CornerDist)
	}
	if ctx.GetHit.Bind.Time != 0 {
		// A fighter bound by its opponent's TargetBind is not moved by its
		// velocity (nobind, char.go:10081-10084, 10108-10117); its binder
		// places it (updateBinding).
		moved.Position = ctx.Position
	}
	ctx.FighterState = moved
	applyFriction(ctx)
	fadeCornerPush(ctx)
	if err := land(ctx, prog, &runs); err != nil {
		return fighterTickOutput{}, err
	}
	warnings, unsupported, skippedCalls = runs.warnings, runs.unsupported, runs.skippedCalls
	warnings = warnProjectilesRefused(ctx, &runs)
	// Collision detection takes the frame the fighter shows once its states have
	// run: a state entered this tick shows its first frame, a ChangeAnim its
	// animation's (char.go:5043, 12608-12610); the animation steps after it
	// (char.go:13055-13061).
	frame = currentFrame(findAnimation(progs.anims(ctx), ctx.Anim), ctx.AnimElapsed)
	// Time grows once, at the end of the tick, after the new state's run
	// (char.go:12592).
	ctx.Time++
	// After every unfrozen action, a state change included, the contact
	// counter grows (char.go:12594-12596); a state entered without
	// movehitpersist has just reset it to 0.
	if ctx.MoveContactTime > 0 {
		ctx.MoveContactTime++
	}
	if ctx.MoveReversedTime > 0 {
		ctx.MoveReversedTime++
	}
	stepFall(ctx)
	if ctx.MoveType != 'A' && ctx.RunsIkemenStates() {
		ctx.Juggle = 0 // char.go:12706-12712
	}
	// The shake counts down while the fighter is hit and stops out of a hit
	// state, unless it is dizzy, which holds the shake (v1.0.0, char.go:12094-12107); the get-hit time counts down from the tick the shake ends on,
	// stopping at -1 (HitOver) (char.go:12644-12701).
	switch {
	case ctx.MoveType == 'H' && ctx.GetHit.HitShakeTime > 0:
		ctx.GetHit.HitShakeTime--
	case ctx.MoveType != 'H' && !ctx.Dizzy:
		ctx.GetHit.HitShakeTime = 0
	}
	if ctx.GetHit.Active && ctx.GetHit.HitShakeTime <= 0 && ctx.GetHit.HitTime >= 0 {
		ctx.GetHit.HitTime--
	}

	sounds = ctx.TurnSounds // landing may have run a state
	ctx.TurnSounds = nil
	runtime.shown, runtime.hasShown = frame, true
	return fighterTickOutput{
		Runtime:   ranRuntime(runtime, *ctx, newInputState, unsupported, skippedCalls),
		Frame:     frame,
		HasHitDef: runs.hasHitDef,
		HitDef:    runs.hitDef,
		HitSide:   runs.hitSide,
		Sounds:    sounds,
		Warnings:  warnings,
		Start:     start,
	}, nil
}

// maxStateLoop is Ikemen GO's MaxLoop (bytecode.go:15): the most states one
// tick enters and runs after a ChangeState; the ChangeState of the last one
// is refused (stateChange1, char.go:6803-6807).
const maxStateLoop = 2500

// stateRuns collects what the states run in one tick produce, across the
// ChangeStates that run a new state at once.
type stateRuns struct {
	warnings     []string
	unsupported  []string
	skippedCalls []string
	hasHitDef    bool
	hitDef       cns.Controller
	hitSide      match.Side
}

// add records the output of one state run. The HitDef that just applied
// becomes the one HitDefAttr reads; a state change in the same run, entered
// next, clears it unless the new state has hitdefpersist (enterState).
func (r *stateRuns) add(step *stepEffects, ctx *evaluator.Context) {
	r.warnings = append(r.warnings, step.Warnings...)
	r.unsupported = appendMissing(r.unsupported, step.Unsupported)
	r.skippedCalls = appendMissing(r.skippedCalls, step.SkippedCalls)
	// A Projectile's HitDef numbers are evaluated as the controller runs, with
	// the draws of Random in the fighter's sequence, like the HitDef's below
	// (bytecode.go:8631-8650). A spawn resolved by an earlier run is all
	// literals, which resolving again leaves as they are.
	if !step.HasHitDef {
		return
	}
	// Its numbers were evaluated where its controller ran (item 065, hitDef.Run);
	// the last HitDef run in the tick wins.
	r.hasHitDef, r.hitDef = true, step.HitDef
	r.hitSide = hitDefSide(r.hitDef, ctx)
	// A state change in the same run enters the new state next: without hitdefpersist
	// that clears it (enterState), with it the HitDef goes on (bytecode.go:5460-5468).
	// A ReversalDef that ran after it has taken its place.
	if attr, err := evaluator.ParseAttr(step.HitDef.Parameters["attr"], true); err == nil && ctx.ReversalAttr == 0 {
		ctx.HitDefAttr = attr
	}
}

// followChanges enters the state a ChangeState just named and runs it, again
// for every ChangeState that run makes, up to maxStateLoop runs (Ikemen GO
// changeStateEx, char.go:6966-6994). During a hit pause the entry waits
// (char.go:6943): the state is only left pending, but its ignorehitpause
// controllers still run.
func (r *stateRuns) followChanges(progs fighterPrograms, ctx *evaluator.Context, frozen bool) error {
	for loops := 1; ctx.StateChanged; loops++ {
		ctx.StateChanged = false
		if frozen {
			ctx.StateEntryPending = true
		} else {
			ctx.StateEntryPending = false
			entered, _ := progs.states(ctx).stateHeader(ctx.StateNo)
			if _, err := enterState(ctx, entered); err != nil {
				return err
			}
		}
		stateNo, prevStateNo, time := ctx.StateNo, ctx.PrevStateNo, ctx.Time
		persistent, places, spent, carried := ctx.Persistent, ctx.PersistentPlaces, ctx.Spent, ctx.CountersCarried
		effects, err := progs.states(ctx).stepIn(ctx, ctx.StateNo, frozen)
		if err != nil {
			return err
		}
		r.add(&effects, ctx)
		if loops == maxStateLoop && ctx.StateChanged {
			ctx.StateNo, ctx.PrevStateNo, ctx.Time = stateNo, prevStateNo, time
			ctx.Persistent, ctx.PersistentPlaces, ctx.Spent, ctx.CountersCarried = persistent, places, spent, carried
			ctx.StateChanged = false
		}
	}
	return nil
}

// warnProjectilesRefused reports the throws the limit refused this tick, once
// the last state of the tick has run. Ikemen GO says so for every throw
// (char.go:7854-7856); one line a tick with their number is all a state
// throwing hundreds of times a tick can afford.
func warnProjectilesRefused(ctx *evaluator.Context, runs *stateRuns) []string {
	if ctx.ProjectilesSkipped > 0 {
		runs.warnings = append(runs.warnings, fmt.Sprintf("Reached limit of %d projectiles. New projectile creation skipped (%d times this tick)", evaluator.ProjectileMax, ctx.ProjectilesSkipped))
		ctx.ProjectilesSkipped = 0
	}
	return runs.warnings
}

// land is Ikemen GO's hard-coded landing (char.go:12584-12590): a fighter in
// physics A falling (velocity down) at or below the ground, outside state
// 105, changes to state 52, entered and run at once like any ChangeState
// (changeStateEx, char.go:6987-6994): common1's state 52 puts it on the
// ground itself (common1.cns:273-281).
// A character without state 52 enters it empty, warned, as Ikemen GO does.
func land(ctx *evaluator.Context, prog FighterProgram, runs *stateRuns) error {
	if ctx.Physics != 'A' || ctx.Velocity.Y >= 0 || ctx.Position.Y > 0 || ctx.StateNo == 105 {
		return nil
	}
	warnIfMissing(ctx, prog, 52)
	ctx.PrevStateNo = ctx.StateNo
	ctx.StateNo = 52
	ctx.ResetCounters()
	ctx.StateChanged = true
	return runs.followChanges(fighterPrograms{prog, prog}, ctx, false)
}

// autoTurn turns a fighter toward an opponent behind it, Ikemen GO's
// autoTurn (char.go:6731-6745) as its main loop calls it (v1.0.0, char.go:
// 13261-13267): with control, or without it once the fight is over, in state 0, 11 or 20, or 52 on its first
// animation tick (any tick for an Ikemen GO character), unless the previous
// tick asserted noautoturn; standing it shows the turn animation 5,
// crouching 6.
// shortcut: the opponent's noturntarget and the stage's autoturn switch are
// not done.
func autoTurn(ctx *evaluator.Context) {
	canTurn := ctx.Ctrl || ctx.RoundState > 2
	if !canTurn || ctx.Asserted.Has("noautoturn") || !ctx.P2.Valid || !ctx.MatchInfo.Stage.TurnsFighters() {
		return
	}
	switch ctx.StateNo {
	case 0, 11, 20:
	case 52:
		if !ctx.RunsIkemenStates() {
			if t, err := evaluator.EvaluateMut("animtime", ctx); err != nil || t.Int() != 0 {
				return
			}
		}
	default:
		return
	}
	statemachine.TurnToP2(ctx)
}

// helperRunsSpecial is whether a helper runs the special state number: -4 always, -3 and -2 with
// the keyctrl for it or as one of the player type, -1 with the keyctrl alone (actionRun, v1.0.0,
// char.go:11927-11955).
func helperRunsSpecial(ctx *evaluator.Context, number int) bool {
	if number == -4 {
		return true
	}
	return ctx.KeyCtrl[-1-number] || (ctx.PlayerType && number != -1)
}

// hasBasicActions is whether the engine moves the fighter from its keys: a player always, a
// helper with keyctrl unless the computer plays it (v1.0.0, char.go:11740, 11973).
func hasBasicActions(ctx *evaluator.Context) bool {
	if !ctx.IsHelper {
		return true
	}
	return ctx.KeyCtrl[0] && ctx.ActiveCommands != nil && ctx.AILevel <= 0
}

// basicActions are the walk, jump and crouch a fighter with control gets
// from the engine itself, before its states -3, -2 and -1 run (Ikemen GO
// actionPrepare, char.go:12300-12345; common1 has no ChangeState into 20 or
// 40). Like a ChangeState there, the change is entered after state -1.
// asserted are the AssertSpecial flags of the previous tick: nohardcodedkeys
// turns them all off, nojump, nocrouch, nostand, nowalk and nobrake one
// each.
// upPressed is up becoming held this tick: the air jump (45) needs a press,
// not a hold (char.go:12313), at movement.airjump.height or more above the
// ground (the engine counts Y up, Ikemen GO down: its pos y <= -height) and with fewer than movement.airjump.num
// jumps made; a second tick in state 45 does not repeat it (char.go:12316).
// A fighter does not jump in RoundState 3, without postroundinput (v1.0.0, char.go:11746-11747).
// shortcut: the guard entry does not check for a lying fighter
// (char.go:12306).
func basicActions(ctx *evaluator.Context, prog FighterProgram, d input.Directions, upPressed bool, asserted evaluator.AssertFlags) {
	if asserted.Has("nohardcodedkeys") || ctx.Standby {
		return
	}
	// The guard entry comes first (char.go:12306). It does not turn the
	// fighter: changeStateEx turns only from minus 0 and below, and this runs
	// before state -1 (char.go:6966, 12300-12345).
	if startsGuard(ctx, d.Back, false) {
		basicChangeState(ctx, prog, 120)
		return
	}
	// Back walks outside guard distance, or when standing guard was off two
	// ticks ago (char.go:12332).
	backWalks := d.Back && (!ctx.InGuardDist || ctx.PrevNoStandGuard)
	jumps := !asserted.Has("nojump") && (ctx.RoundState != 3 || asserted.Has("postroundinput"))
	if ctx.HasControl() {
		switch {
		case ctx.StateType == 'S' && d.Up && jumps:
			if ctx.StateNo != 40 {
				basicChangeState(ctx, prog, 40)
			}
		case ctx.StateType == 'A' && upPressed && !asserted.Has("noairjump") && canAirJump(ctx):
			if ctx.StateNo != 45 || ctx.Time > 0 {
				ctx.AirJumpCount++
				basicChangeState(ctx, prog, 45)
			}
		case ctx.StateType == 'S' && d.Down && !asserted.Has("nocrouch"):
			if ctx.StateNo != 10 {
				if ctx.StateNo != 100 {
					ctx.Velocity.X = 0
				}
				basicChangeState(ctx, prog, 10)
			}
		case ctx.StateType == 'C' && !d.Down && !asserted.Has("nostand"):
			if ctx.StateNo != 12 {
				basicChangeState(ctx, prog, 12)
			}
		case ctx.StateType == 'S' && d.Forward != backWalks && !asserted.Has("nowalk"):
			if ctx.StateNo != 20 {
				basicChangeState(ctx, prog, 20)
			}
		}
	}
	// Braking does not need control (char.go:12338-12342).
	if ctx.StateNo == 20 && d.Back == d.Forward && !asserted.Has("nobrake") {
		basicChangeState(ctx, prog, 0)
	}
}

// canAirJump is the height and count a fighter in the air needs for an air
// jump (char.go:12314-12315).
func canAirJump(ctx *evaluator.Context) bool {
	height := ctx.Consts.Lookup("movement.airjump.height").Number
	num := ctx.Consts.Lookup("movement.airjump.num").Int()
	return ctx.Position.Y >= height && int(ctx.AirJumpCount) < num
}

// startsGuard is the rule of the two guard entries, before the states and
// after them (char.go:12306, 12548): a fighter with control that can guard,
// with an attack in reach and back held, not already in a guard state, whose
// keys are its own (no nohardcodedkeys, a helper only with keyctrl, not on standby).
func startsGuard(ctx *evaluator.Context, back, noHardcodedKeys bool) bool {
	if noHardcodedKeys || !hasBasicActions(ctx) {
		return false
	}
	return ctx.HasControl() && ctx.Guarding && back && ctx.InGuardDist && !inGuardState(ctx.StateNo)
}

// basicChangeState changes to state number as a ChangeState with no anim or
// ctrl does (statemachine applyChangeState); a character without that state
// enters it empty, with Ikemen GO's warning (char.go:6880-6887).
func basicChangeState(ctx *evaluator.Context, prog FighterProgram, number int) {
	warnIfMissing(ctx, prog, number)
	ctx.PrevStateNo = ctx.StateNo
	ctx.StateNo = number
	ctx.Time = 0
	ctx.StateChanged = true
	ctx.ResetCounters()
}

// warnIfMissing warns, as Ikemen GO's changeStateEx does (char.go:6880-
// 6887), when the fighter changes to a state its character lacks: it then
// runs that state empty.
func warnIfMissing(ctx *evaluator.Context, prog FighterProgram, number int) {
	if !prog.hasState(number) {
		ctx.Warnings = append(ctx.Warnings, fmt.Sprintf("changed to invalid state %d (from state %d)", number, ctx.StateNo))
	}
}

// nilIfEmpty returns names, or nil when it is empty, so a side with nothing
// to report reads as nil though its buffer is kept.
func nilIfEmpty(names []string) []string {
	if len(names) == 0 {
		return nil
	}
	return names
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

// soundsThatOutliveTheHits are the sounds the player and its helpers asked for in their turn, less those that end when
// their char is hit, if it was hit since (v1.0.0, char.go:11035-11043).
func soundsThatOutliveTheHits(rt *FighterRuntime, sounds []evaluator.SoundEvent) []evaluator.SoundEvent {
	return slices.DeleteFunc(sounds, func(s evaluator.SoundEvent) bool {
		if !s.Mix.StopOnGetHit {
			return false
		}
		if s.From == 0 {
			return rt.Context.SoundCuts.GotHit
		}
		return slices.ContainsFunc(rt.Helpers, func(h Helper) bool { return h.Serial == s.From && h.Context.SoundCuts.GotHit })
	})
}

// cutSoundsOfState ends the sounds the char asked to stop with its state (stoponchangestate; stateChange2, v1.0.0,
// char.go:6714-6720), those of this turn included.
func cutSoundsOfState(ctx *evaluator.Context) {
	ctx.SoundCuts.ChangedState = true
	ctx.TurnSounds = slices.DeleteFunc(ctx.TurnSounds, func(s evaluator.SoundEvent) bool { return s.Mix.StopOnChangeState })
}

// enterState applies the bookkeeping of entering the state def to ctx,
// whose StateNo is already the new state's, in Ikemen GO's order:
// stateChange1 restarted the persistent counters, StateBytecode.init
// sets the types (bytecode.go:17032-17076), then stateDef.Run runs the
// header fields that are written, each evaluated now (bytecode.go:5444-5512;
// compiler.go:7020-7130 makes all but the persist flags optional). It reports
// whether the header restarted the animation: without anim, the current one
// keeps running. Shared by tickFighter's state changes, NewRuntime and the
// get-hit entry.
func enterState(ctx *evaluator.Context, def entryHeader) (animRestarted bool, err error) {
	ctx.FollowStateOwner()
	cutSoundsOfState(ctx)
	ctx.Time = 0
	// An omitted physics is N (Ikemen GO newStateBytecode); U or an unknown
	// letter keeps the previous one (StateBytecode.init).
	if l := physicsLetter(def.Physics); strings.IndexByte("SCAN", l) >= 0 {
		ctx.Physics = l
	}
	// A state type or move type of U, or one that is not a known letter,
	// leaves the previous one in place (Ikemen GO bytecode.go
	// StateBytecode.init); an omitted one is S and I (newStateBytecode).
	if l := stanceLetter(def.Type); strings.IndexByte("SCAL", l) >= 0 {
		ctx.ChangeStateType(l)
	}
	if l := moveLetter(def.MoveType); strings.IndexByte("IAH", l) >= 0 {
		ctx.EnterMoveType(l)
	}
	ctx.KeepPrevMoveType = false

	// Entering a state clears the contact counter unless movehitpersist,
	// and its HitDef unless hitdefpersist (bytecode.go:5456-5463): attr 0
	// never matches HitDefAttr (char.go:5829-5830).
	persist, err := headerBool(ctx, def, "movehitpersist", def.MoveHitPersist)
	if err != nil {
		return false, err
	}
	if !persist {
		ctx.MoveContactTime, ctx.MoveReversedTime = 0, 0
		ctx.CounterHit = false
	}
	// and the hit count unless hitcountpersist (bytecode.go:5452-5455).
	if persist, err = headerBool(ctx, def, "hitcountpersist", def.HitCountPersist); err != nil {
		return false, err
	}
	if !persist {
		ctx.HitCount, ctx.UniqHitCount, ctx.GuardCount = 0, 0, 0
	}
	if persist, err = headerBool(ctx, def, "hitdefpersist", def.HitDefPersist); err != nil {
		return false, err
	}
	if !persist {
		ctx.HitDefAttr, ctx.HitDefWritten = 0, nil
		ctx.DisarmReversal()
		ctx.HitDefGuardDist = statemachine.DefaultGuardDist(ctx)
	}

	// sprpriority, on layer 0 (bytecode.go:5469-5471); an omitted one leaves both.
	priority, hasPriority, err := headerExpr(ctx, def, "sprpriority")
	if err != nil {
		return false, err
	}
	sprPriority := priority.Int()
	if !hasPriority && cnsWrote(def, "sprpriority", def.SprPriority != 0) {
		sprPriority, hasPriority = def.SprPriority, true
	}
	if hasPriority {
		ctx.SprPriority, ctx.LayerNo = sprPriority, 0
	}

	// facep2 turns toward an opponent behind (bytecode.go:5487-5490,
	// shouldFaceP2 char.go:6775-6800); P2Dist X reads 0 without one.
	faceP2, err := headerBool(ctx, def, "facep2", def.FaceP2)
	if err != nil {
		return false, err
	}
	if faceP2 {
		behind, err := evaluator.EvaluateMut("p2dist x < 0", ctx)
		if err != nil {
			return false, err
		}
		if behind.Bool() && ctx.Facing == match.FacingRight {
			ctx.Facing = match.FacingLeft
		} else if behind.Bool() {
			ctx.Facing = match.FacingRight
		}
	}

	// The juggle points its attack costs: none out of an attack, else what the state asks,
	// else those of the state before (StateBytecode.init, bytecode.go:17077-17085, 5476-5477).
	if ctx.MoveType != 'A' {
		ctx.Juggle = 0
	}
	juggle, hasJuggle, err := headerExpr(ctx, def, "juggle")
	if err != nil {
		return false, err
	}
	if hasJuggle {
		ctx.Juggle = juggle.Int()
	}
	if !hasJuggle && cnsWrote(def, "juggle", def.Juggle != 0) {
		ctx.Juggle = def.Juggle
	}

	// velset: facing-relative X, Y down in Ikemen GO (bytecode.go:5493-5500).
	// Only a .zss header carries it (zssexec.Header): character's .cns
	// StateDef drops the field.
	x, hasX, err := headerVelSet(ctx, def, "velset.x", 0)
	if err != nil {
		return false, err
	}
	if hasX {
		ctx.Velocity.X = 0 + x.Float()
	}
	if hasX && ctx.Facing == match.FacingLeft {
		ctx.Velocity.X = 0 - x.Float()
	}
	y, hasY, err := headerVelSet(ctx, def, "velset.y", 1)
	if err != nil {
		return false, err
	}
	if hasY {
		ctx.Velocity.Y = 0 - y.Float()
	}

	// anim: -1 means no change, an omitted one keeps the current animation
	// (bytecode.go:5501-5507). cns.StateDef.Anim 0 stands for omitted.
	anim, hasAnim, err := headerExpr(ctx, def, "anim")
	if err != nil {
		return false, err
	}
	animNo := anim.Int()
	if !hasAnim && cnsWrote(def, "anim", def.Anim != 0) {
		animNo, hasAnim = def.Anim, true
	}
	// The state's anim is the fighter's own animation, even after a ChangeAnim2 took the
	// opponent's (bytecode.go:5490, changeAnimEx's animPlayerNo, char.go:5031).
	if hasAnim && animNo != -1 && ctx.AnimDefined(animNo, false) {
		ctx.ChangeAnim(animNo, false)
		animRestarted = true
	}

	// ctrl (bytecode.go:5508-5510): an omitted one leaves Ctrl unchanged.
	ctrl, hasCtrl, err := headerExpr(ctx, def, "ctrl")
	if err != nil {
		return false, err
	}
	if hasCtrl {
		ctx.Ctrl = ctrl.Bool()
	}
	if !hasCtrl && !def.script && cnsWrote(def, "ctrl", true) {
		ctx.Ctrl = def.Ctrl
	}

	// poweradd (bytecode.go:5511-5512), clamped as the PowerAdd controller.
	power, hasPower, err := headerExpr(ctx, def, "poweradd")
	if err != nil {
		return false, err
	}
	add := def.PowerAdd
	if hasPower {
		add = power.Int()
	}
	ctx.Power = ctx.ClampPower(ctx.Power + add)
	return animRestarted, nil
}

// headerExpr evaluates the header field name when it is written as an
// expression (cns.StateDef.HeaderExprs; every written value field of a .zss
// header), reporting ok false when it is not.
func headerExpr(ctx *evaluator.Context, def entryHeader, name string) (v evaluator.Value, ok bool, err error) {
	raw, ok := def.HeaderExprs[name]
	if !ok {
		return evaluator.Value{}, false, nil
	}
	v, err = evaluator.EvaluateMut(raw, ctx)
	if err != nil {
		return evaluator.Value{}, false, fmt.Errorf("state %d header %s %q: %w", def.Number, name, raw, err)
	}
	return v, true, nil
}

// cnsWrote reports whether a .cns header writes field, from the written
// fields character records (cns.StateDef.Written): an omitted field keeps
// the fighter's current value (Ikemen GO bytecode.go:5444-5512). A StateDef
// built without them (Written nil, e.g. by hand) falls back to fallback.
func cnsWrote(def entryHeader, field string, fallback bool) bool {
	if def.Written == nil {
		return fallback
	}
	_, ok := def.Written[field]
	return ok
}

// headerVelSet is one component of the header's velset: a .zss header's
// expression under name, or the index-th comma-separated part of a .cns
// header's written "velset = x, y" (Ikemen GO compiler.go, commit 54d4148a),
// evaluated on entry.
func headerVelSet(ctx *evaluator.Context, def entryHeader, name string, index int) (v evaluator.Value, ok bool, err error) {
	if def.script {
		return headerExpr(ctx, def, name)
	}
	raw, ok := def.Written["velset"]
	if !ok {
		return evaluator.Value{}, false, nil
	}
	// x, y and an Ikemen GO z the engine does not read ("velset = 0,0,0").
	parts := evaluator.SplitList(raw)
	if index >= len(parts) {
		return evaluator.Value{}, false, nil
	}
	part := parts[index]
	if part == "" {
		return evaluator.Value{}, false, nil
	}
	v, err = evaluator.EvaluateMut(part, ctx)
	if err != nil {
		return evaluator.Value{}, false, fmt.Errorf("state %d header velset %q: %w", def.Number, raw, err)
	}
	return v, true, nil
}

// headerBool is a boolean header field: its expression when written as one,
// else the literal value.
func headerBool(ctx *evaluator.Context, def entryHeader, name string, literal bool) (bool, error) {
	v, ok, err := headerExpr(ctx, def, name)
	if err != nil || !ok {
		return literal, err
	}
	return v.Bool(), nil
}

// snapshotOf is what the other fighter's triggers read of fighter: its match
// state as of now and the rest from its runtime context.
func snapshotOf(fighter match.FighterState, ctx *evaluator.Context) evaluator.Opponent {
	o := ctx.Snapshot()
	o.FighterState = fighter
	o.TickStart, o.HasTickStart = fighter.Position, true
	// A helper's parent and root as it saw them: Helper(id), ParentDist X reads them. Their
	// helpers are its own player's, o.Helpers: a list kept here would lead to that of the tick
	// before, and it to every one since the round began.
	if ctx.Parent.Valid {
		parent := ctx.Parent
		parent.Helpers = nil
		o.ParentSnap = &parent
		o.ParentIsOwner = !parent.IsHelper
	}
	if ctx.Root.Valid {
		root := ctx.Root
		root.Helpers = nil
		o.RootSnap = &root
		o.RootIsOwner = true
	}
	return o
}

// stepFall is what a fighter's tick does to its fall: in a hit state the fall
// time counts while the fall flag is set, and the first tick out of one clears
// the flag (Ikemen GO char.go:12644-12673). canRecover reads the fall time.
// It is called once for each action the fighter takes. The first one in the
// bounce (5100) or the lie down from a trip (5070) counts a fall unless
// asserted nofallcount, and raises the fall defence by fall.defence_up unless
// asserted nofalldefenceup (char.go:12949-12957); out of a hit state the count
// and the fall and SuperPause defence multipliers are reset, and the down
// recover time is back to data.liedown.time (char.go:12671-12681).
func stepFall(ctx *evaluator.Context) {
	switch {
	case ctx.MoveType != 'H' && ctx.Dizzy:
		// A dizzy fighter keeps what its hits gave it (v1.0.0, char.go:12104).
	case ctx.MoveType != 'H':
		ctx.GetHit.Fall = false
		ctx.GetHit.FallCount = 0
		ctx.GetHit.HitID = min(ctx.GetHit.HitID, 0) // hitid >> 31, char.go:12675
		ctx.GetHit.DownRecoverTime = ctx.Consts.Lookup("data.liedown.time").Int()
		ctx.FallDefenceMul, ctx.SuperDefenceMul = 1, 1
	case ctx.GetHit.Fall:
		ctx.GetHit.FallTime++
	}
	landed := ctx.StateNo == 5070 || ctx.StateNo == 5100
	if !landed || ctx.Time != 1 {
		return
	}
	if !ctx.Asserted.Has("nofalldefenceup") {
		current := ctx.FallDefenceMul
		if current == 0 {
			current = 1
		}
		ctx.FallDefenceMul = current * fallDefenceStep(ctx)
	}
	if !ctx.Asserted.Has("nofallcount") {
		ctx.GetHit.FallCount++
	}
	// From the second fall the bounce halves the time to lie down, and a short one makes
	// the fighter invulnerable while it lies (char.go:12955-12967).
	if ctx.GetHit.FallCount > 1 && ctx.StateNo == 5100 {
		if ctx.GetHit.DownRecoverTime > 0 {
			ctx.GetHit.DownRecoverTime /= 2
		}
		if ctx.GetHit.DownRecoverTime <= 10 {
			ctx.HitBy[0] = evaluator.LieDownInvulnerability()
		}
	}
}

// fallDefenceStep is Ikemen GO's fall.defence_mul, (fall.defence_up + 100)
// / 100 in float32 (char.go:4412).
func fallDefenceStep(ctx *evaluator.Context) float64 {
	up := float32(ctx.Consts.Lookup("data.fall.defence_up").Number)
	return float64((up + 100) / 100)
}

// striker is who lands a hit, Ikemen GO's hitting char (hitResultCheck's c,
// char.go:11414): the player or the helper whose HitDef hit, or the owner
// of the projectile that hit.
type striker struct {
	slot int
	rt   *FighterRuntime
	// projectile is the projectile that hit, nil for a HitDef.
	projectile *Projectile
	// serial is the helper's, 0 for the player.
	serial int
}

// ref names the char that hit.
func (s striker) ref() evaluator.TargetRef {
	return evaluator.TargetRef{Slot: s.slot, Serial: s.serial}
}

// airJuggle is the juggle points a char has to spend on a target (data.airjuggle).
func airJuggle(ctx *evaluator.Context) int { return ctx.Consts.Lookup("data.airjuggle").Int() }

// scl is the localscl the HitDef's numbers are written in: the striker's, or the
// one a projectile was thrown with.
func (s striker) scl() float64 {
	if s.projectile != nil {
		return s.projectile.LocalScl()
	}
	return s.rt.Context.Scl()
}

// commandExtraTime is the ticks a command completed this tick stays
// recognized beyond its buffer time in the hit pause: 1 for the pause itself
// (hpbuf) and 1 more for a character that is neither an Ikemen GO one nor of
// Mugen 1.x (CommandList.Step's extratime and winbuf, char.go:13977-13986).
// shortcut: every command buffers in the hit pause (buffer.hitpause, default
// true) and input.pauseonhitpause is read as its default 1, none reads its own.
func commandExtraTime(hitPause int, c *evaluator.Context) int {
	if hitPause <= 0 {
		return 0
	}
	if c.IkemenChar || c.MugenVersion[0] == 1 {
		return 1
	}
	return 2
}

// attackerHitPause is the hit pause a player gets on its hit, a tick of which
// is gone when the tick of the hit ends (countDownHitPauses): pausetime plus 1
// for an Ikemen GO character or one of Mugen 1.x (hpFix), pausetime itself for
// the others, where "attacker hitpauses were off by 1 frame in WinMugen", 1 at
// least (char.go:14262-14266, 14348, 14360).
func attackerHitPause(attacker *evaluator.Context, pause int) int {
	if attacker.IkemenChar || attacker.MugenVersion[0] == 1 {
		pause++
	}
	return max(pause, 1)
}

// pauseOnContact gives the fighter the hit pause of its attack that touched, or that was reversed, unless a hit has
// landed on it before in the tick, a HitOverride with keepstate included (v1.0.0, char.go:13620-13637).
func (rt *FighterRuntime) pauseOnContact(pause int) {
	if !rt.gotHitTick {
		rt.HitPause = attackerHitPause(&rt.Context, pause)
	}
}

// countDownHitPauses takes a tick off the hit pause of every player and helper
// no pause holds, once everyone has acted and the hits are resolved (Char.tick,
// char.go:13211-13213): all the turns of a tick read the same value.
func countDownHitPauses(runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	for _, i := range live {
		countDownHitPause(&runtimes[i])
		for h := range runtimes[i].Helpers {
			countDownHitPause(&runtimes[i].Helpers[h].FighterRuntime)
		}
	}
}

func countDownHitPause(rt *FighterRuntime) {
	if rt.HitPause > 0 && !rt.heldByPause {
		rt.HitPause--
		if rt.HitPause == 0 && rt.Context.HitStateChange != 0 {
			// The counters a change of state carried are zeroed now (v1.0.0, char.go:12643-12655).
			rt.Context.ResetCounters()
		}
	}
	rt.Context.HitPauseTime = rt.HitPause
}

// fallShakeAmpl is fall.envshake.ampl in the defender's space, truncated as
// Ikemen GO does when the two spaces differ (char.go:11737).
func fallShakeAmpl(ampl, attackerScl, defenderScl float64) float64 {
	if attackerScl == defenderScl {
		return ampl
	}
	return math.Trunc(match.Rescale(ampl, attackerScl, defenderScl))
}

// hitSide is the teamside of the HitDef that hit: the projectile's or the
// fighter's.
func (s striker) hitSide() match.Side {
	if s.projectile != nil {
		return s.projectile.Side
	}
	return s.rt.HitDefSide
}

// shakeScreen reports the envshake of a HitDef or ReversalDef that landed as a HitEnvShake event
// of the player, its amplitude in the common space (v1.0.0, char.go:11677-11690). Ikemen GO sets it
// after the tick's shake is worked out (system.go:2872, 2888): it moves the screen from the next tick on,
// where an EnvShake controller's does in its own.
func shakeScreen(player, striker *evaluator.Context, shake combat.EnvShake) {
	if shake.Time <= 0 {
		return
	}
	ampl := math.Trunc(match.ToCommon(float64(shake.Ampl), striker.Scl()))
	value := func(name string, v float64) evaluator.EventParam {
		return evaluator.EventParam{Name: name, Values: []float64{v}}
	}
	event := evaluator.ControllerEvent{Type: "HitEnvShake", Params: []evaluator.EventParam{
		value("time", float64(shake.Time)), value("freq", shake.Freq), value("ampl", ampl),
		value("mul", shake.Mul), value("dir", shake.Dir), value("decay", 1),
	}}
	if shake.HasPhase {
		event.Params = append(event.Params, value("phase", shake.Phase))
	}
	player.Events = append(player.Events, event)
}

// giveSprPriority gives the fighter whose HitDef or ReversalDef landed its p1sprpriority, when
// written (char.go:11637-11639).
func giveSprPriority(ctx *evaluator.Context, params combat.HitDefParams) {
	if params.P1SprPriority != nil {
		ctx.SprPriority = *params.P1SprPriority
	}
}

// hitDef is the HitDef that hit, its numbers resolved.
func (s striker) hitDef() cns.Controller {
	if s.projectile != nil {
		return s.projectile.HitDef
	}
	return s.rt.HitDef
}

// givePalFX puts the palfx of a HitDef or ReversalDef on the fighter it hit (char.go:12230-12233).
func givePalFX(hitDef cns.Controller, striker, hit *evaluator.Context) {
	if pf, ok := statemachine.HitPalFX(hitDef, striker); ok {
		hit.PalFX = pf
	}
}

// knockbackFacing is the direction the defender is knocked toward (byf,
// char.go:11644-11651, 12168-12176): the projectile's facing, else the
// striker's own once p1facing has turned it.
func (s striker) knockbackFacing() match.Facing {
	if s.projectile != nil {
		return s.projectile.Facing
	}
	// A turn the fighter asked for in this tick counts (c.p1facing, char.go:12171).
	switch s.rt.Context.PendingFacing {
	case 1:
		return match.FacingRight
	case -1:
		return match.FacingLeft
	}
	return s.rt.Context.Facing
}

// applyHitReaction applies a landed hit's HitDef to both fighters on the
// tick it lands (a no-op for a miss): the striker is frozen for
// pausetime[0] ticks; the defender records its get-hit variables, shakes for
// pausetime[1] ticks without freezing, and takes the get-hit state matching
// its current StateDef type (first letter, case-insensitive; omitted = S) --
// S 5000, C 5010, A 5020 -- which it enters on its next tick (pendState). A
// projectile's owner gets neither the contact, the pause, the hit count nor
// p1facing: they are the projectile's (char.go:14525-14535), p1stateno is still
// the owner's. A defender whose stance is L/U, or whose character has no such
// state, keeps its current state (the variables still apply), no error. It
// returns the error of a HitOverride state the defender's state entry could
// not evaluate. See .vibe/decisions/018 and 039.
func applyHitReaction(state *match.TeamState, programs *[match.MaxPlayers]FighterProgram, runtimes *[match.MaxPlayers]FighterRuntime, by striker, getter hitGetter, params combat.HitDefParams, hit combat.HitResult, guarded bool) error {
	if !hit.Hit {
		return nil
	}
	attackerCtx := &by.rt.Context
	if by.projectile == nil {
		// The contact counter starts at 1 on the tick of the hit (Ikemen GO
		// char.go:14270-14271, 13125-13126).
		// A guarded hit of type none (result -2) gives no contact and no guard count
		// (char.go:14261, 14353).
		guardedNone := guarded && hit.TypeNone
		if !guardedNone {
			attackerCtx.MoveContactTime, attackerCtx.MoveReversedTime = 1, 0
			attackerCtx.ContactGuarded = guarded
		}
		// A hit adds its numhits to the attacker's hit count, a guard to its guard
		// count, a hit also 1 to the unique count (char.go:13125-13130, 14353).
		if guardedNone {
			// nothing more
		} else if guarded {
			attackerCtx.GuardCount += params.NumHits
		} else {
			attackerCtx.HitCount += params.NumHits
			attackerCtx.UniqHitCount++
		}
	}
	facingAtHit := attackerCtx.Facing
	ctx := &getter.rt.Context
	// A hit of its binder frees a bound fighter, another's leaves it bound (char.go:11670-11672).
	if !hit.TypeNone && ctx.GetHit.Bind.IsBy(by.slot, by.serial) {
		ctx.GetHit.Bind = evaluator.TargetBind{}
	}
	// The HitOverride a hit meets, caught (a slot, or one an earlier hit of the
	// tick met) or not, guarded or not.
	override, caught := catchOverride(getter.rt, params, attackerCtx, by.projectile != nil)
	if by.projectile == nil {
		attackerCtx.NoteMoveHit(ctx)
	}
	// The one hit becomes a target of the char or of the projectile's owner, unless a
	// HitOverride caught it (char.go:12133-12161).
	if !caught {
		if by.projectile == nil && hitOnce(by.rt.HitDef) {
			keepOnlyTarget(runtimes, attackerCtx, by.ref(), getter.ref)
		}
		addTarget(attackerCtx, getter.ref)
		noteTargetedBy(ctx, by.ref(), airJuggle(attackerCtx))
	}
	// One an earlier hit of the tick sent into a state takes nothing of this one but its damage
	// (ghvset, v1.0.0, char.go:10993, 11606-11609). A guarded hit does not shake the screen (char.go:11637-11690).
	alreadySent := getter.rt.sentByAHit()
	if !caught && !guarded && !alreadySent {
		shakeScreen(&runtimes[by.slot].Context, attackerCtx, params.EnvShake)
	}
	if !alreadySent {
		if by.projectile == nil {
			giveSprPriority(attackerCtx, params)
		}
		ctx.SprPriority = params.P2SprPriority
		// Every hit that sets the get-hit variables forgets the turn an earlier one
		// asked, a guard and a caught hit too (getter.p1facing = 0, char.go:12168).
		ctx.PendingFacing = 0
	}
	// The hit adds its numhits to the defender's received hits and to the
	// side's combo count (addComboHits, char.go:12080-12085), unless a
	// HitOverride caught it or its type is none for the defender's stance.
	if !guarded && !caught && !hit.TypeNone {
		ctx.ReceivedHits += params.NumHits
		for i := 0; i < match.MaxPlayers; i++ {
			if state.IsPresent(i) && match.SideOfSlot(i) == match.SideOfSlot(by.slot) {
				runtimes[i].Context.ComboCount += params.NumHits
			}
		}
	}
	// p2stateno sends the defender into the attacker's state of that number
	// instead of its get-hit state.
	sentIntoState := !caught && params.P2StateNo >= 0 && programs[by.slot].hasState(params.P2StateNo) && !alreadySent
	if sentIntoState && !guarded {
		getter.rt.hitMoveType = 'H'
	}
	// A hit or projectile that lands on a fighter in the middle of its own attack is a
	// counter hit, its move type being the one it has once it has acted, H once a hit sent it
	// into a custom state (v1.0.0, char.go:10979, 11444-11446); a guarded one, or one of type
	// none, leaves the flag as it was.
	if !guarded && !hit.TypeNone {
		attackerCtx.CounterHit = getter.rt.hitMoveType == 'A'
	}
	// The defender's hits taken in the combo, counted while it stays hit and not on a
	// guard, and the damage of this one (ghv.hitcount, ghv.damage, char.go:11464, 11813-11817).
	hitCount := ctx.GetHit.HitCount
	inCombo := (ctx.MoveType == 'H' || getter.rt.gotHitTick) && !ctx.GetHit.Guarded
	if !guarded && !inCombo {
		hitCount = 0
	}
	if !guarded {
		hitCount++
	}
	defer func() {
		if alreadySent {
			// Of a later hit it keeps the damage alone (ghvset, v1.0.0, char.go:10993-11068, 11346).
			if !hit.TypeNone {
				ctx.GetHit.Damage = ctx.PendingHitDamage
			}
			return
		}
		ctx.GetHit.TeamSide = int(by.hitSide()) + 2
		ctx.GetHit.HasStriker, ctx.GetHit.StrikerSlot, ctx.GetHit.StrikerSerial = true, by.slot, by.serial
		ctx.GetHit.ByProjectile = by.projectile != nil
		if hit.TypeNone {
			// A hit of type none writes only the variables set by default
			// (char.go:11621-11641): no hit count, attr or damage.
			ctx.GetHit.HitID = params.HitID
			ctx.GetHit.GroundType, ctx.GetHit.AirType = params.GroundType, params.AirType
			ctx.GetHit.Type = hitTypeFor(params, ctx.StateType)
			return
		}
		ctx.GetHit.HitCount = hitCount
		ctx.GetHit.Damage = ctx.PendingHitDamage
		ctx.GetHit.Attr = params.Attr
	}()
	defender := programs[getter.ref.Slot]
	if guarded && hit.TypeNone {
		// Guarded, type none (result -2): the attacker's guard pause and the target
		// stay (char.go:14359-14361, 12159), the guard itself does not.
		if by.projectile == nil {
			by.rt.pauseOnContact(params.GuardPauseTime[0])
		}
		if caught {
			enterNoneOverrideState(getter, defender, override)
		}
		return nil
	}
	if guarded {
		if by.projectile == nil {
			by.rt.pauseOnContact(params.GuardPauseTime[0])
		}
		hitBefore := getter.rt.gotHitTick
		if !hitBefore {
			getter.rt.changing = false
		}
		getter.rt.noteHitTick()
		setGuardTimes(&params, &by.rt.Context)
		target := guardReaction(ctx, defender, params, by.knockbackFacing(), guardKills(ctx), by.scl(), ctx.Scl())
		snapToAttacker(by, ctx, &params, false)
		holdsPauseMoveTime(state, getter.rt)
		// A HitOverride forcing the guard still catches the hit: keepstate
		// leaves the fighter as it is (char.go:13134), a stateno replaces the
		// guard state (char.go:13205-13212).
		if caught && override.KeepState {
			keepState(ctx, hitBefore)
			return nil
		}
		if by.projectile == nil && !caught && getter.isPlayerType() {
			setCornerPush(attackerCtx, ctx, params, true, facingAtHit)
		}
		hitMoveType(ctx, hitBefore)
		if caught && override.StateNo >= 0 {
			leaveCustomState(ctx)
			enterOverrideState(ctx, defender, override.StateNo, target)
			return nil
		}
		if target != 0 {
			leaveCustomState(ctx)
			pendState(ctx, target)
		}
		return nil
	}
	// A hit of type none stops nobody (the attacker's hit pause needs a type that is
	// not none, char.go:14346-14347) and makes the defender no hit fighter.
	none := hit.TypeNone
	if by.projectile == nil && !none {
		by.rt.pauseOnContact(params.PauseTime[0])
	}

	facingWhenHit := ctx.Facing
	// p1facing and p2facing turn the fighters at the end of their next action
	// (setFacing(p1facing) after posUpdate, char.go:12591-12592), from the
	// attacker's facing as its own p1facing -1 flips it (byf, char.go:11644-11656,
	// 12194-12209); a hit a HitOverride caught turns nobody and gives no p1stateno
	// (char.go:12187-12190).
	if !caught && !alreadySent {
		byf := attackerCtx.Facing
		if by.projectile != nil {
			byf = by.projectile.Facing
		} else if params.P1Facing < 0 {
			byf = byf.Opposite()
			attackerCtx.PendingFacing = pendingFacing(attackerCtx.Facing, byf)
		}
		switch params.P2Facing {
		case 1:
			ctx.PendingFacing = pendingFacing(ctx.Facing, byf.Opposite())
		case -1:
			ctx.PendingFacing = pendingFacing(ctx.Facing, byf)
		}
		if params.P1StateNo >= 0 {
			pendStateChange(programs[by.slot], attackerCtx, params.P1StateNo)
			by.rt.changing = true
		}
		givePalFX(by.hitDef(), attackerCtx, ctx)
	}

	if none && caught {
		enterNoneOverrideState(getter, defender, override)
		return nil
	}
	if none {
		spendJuggle(by, getter, &params)
		return enterNoneHit(programs, by, getter, params, caught)
	}
	// One an earlier hit of the tick sent into a custom state takes the damage of the
	// next ones and nothing else of them (ghvset, char.go:11617, 13147).
	if getter.rt.sentByAHit() {
		return nil
	}
	// The change of space of a p2stateno comes first, so what the hit gives is in
	// the lengths of the attacker's states (stateChange1, v1.0.0, char.go:10969-10976, before
	// scaleratio, 11053).
	if sentIntoState {
		ctx.InOpponentStates, ctx.StateOwner = true, by.slot
		ctx.FollowStateOwner()
	}
	ctx.GetHit = getHitFor(params, ctx, !attackerCtx.IkemenChar, by.knockbackFacing(), by.scl(), ctx.Scl())
	swapHitTypesFromBehind(&ctx.GetHit, facingWhenHit, by.knockbackFacing())
	snapToAttacker(by, ctx, &params, true)
	// shortcut: the KO is decided by the hit that sets the get-hit variables,
	// not by an earlier hit of the tick.
	if ctx.PendingHitDamage >= ctx.Health {
		knockOut(ctx, &ctx.GetHit, params.FallAnimType)
	}
	if params.UnhittableTime[1] >= 0 {
		ctx.UnhittableTime = params.UnhittableTime[1]
	}
	if !caught {
		spendJuggle(by, getter, &params)
	}
	holdsPauseMoveTime(state, getter.rt)
	// A HitOverride catching the hit keeps the fighter as it is with keepstate
	// (no get-hit change, hit pause and move type kept: char.go:11562, 13134),
	// else it goes on to the get-hit change, and its stateno, when not
	// negative, replaces the state (char.go:13205-13212); p2stateno is ignored
	// (char.go:11540-11600).
	if caught && override.KeepState {
		keepState(ctx, getter.rt.gotHitTick)
		if !getter.rt.gotHitTick {
			getter.rt.changing = false
		}
		// CSF_gethit is set by any hit that lands, keepstate or not (char.go:11958).
		getter.rt.gotHitTick, getter.rt.Context.HitLastTick = true, true
		return nil
	}
	overrideState := -1
	if caught {
		overrideState = override.StateNo
	}
	if by.projectile == nil && !caught && getter.isPlayerType() {
		setCornerPush(attackerCtx, ctx, params, false, facingAtHit)
	}
	hitBefore := getter.rt.gotHitTick
	if !hitBefore {
		getter.rt.changing = false // char.go:11954-11956
	}
	getter.rt.noteHitTick()
	// Ikemen GO makes the defender's move type H before entering the get-hit
	// state, whose StateDef may then set its own (char.go:13123-13129).
	if sentIntoState {
		ctx.ChangeMoveType('H') // p2stateno changes it first (v1.0.0, char.go:10979)
	}
	hitMoveType(ctx, hitBefore)
	if overrideState >= 0 {
		leaveCustomState(ctx)
		enterOverrideState(ctx, defender, overrideState, getHitState(params, ctx))
		return nil
	}
	if sentIntoState {
		pendGivenState(ctx, params.P2StateNo)
		getter.rt.changing = true
		// The get-hit change of its stance came first (char.go:13147-13162).
		ctx.PrevStateNo = customStatePrev(ctx)
		return nil
	}
	target := getHitState(params, ctx)
	if target != 0 {
		// A character without the get-hit state enters it empty, warned
		// (char.go:6880-6887).
		warnIfMissing(ctx, defender, target)
		leaveCustomState(ctx)
		pendState(ctx, target)
	}
	return nil
}

// keepState is a hit a HitOverride keepstate caught: the first of the tick makes the
// fighter forget a state change that waited to be entered, the number staying
// (stchtmp = false, char.go:11954-11956), hitBefore telling another came first.
func keepState(ctx *evaluator.Context, hitBefore bool) {
	if !hitBefore {
		ctx.StateEntryPending = false
	}
}

// leaveCustomState sends a fighter in its opponent's custom state back to its
// own states and animations, as any hit's get-hit change does (changeStateEx
// with the getter's own player number, selfState for a guard, char.go:13143-
// 13197, 6880); p2stateno, which sends it to a custom state, does not.
func leaveCustomState(ctx *evaluator.Context) {
	// The animation stays the opponent's until the new state's anim changes it, or the
	// fighter's own is not there: only a valid ChangeAnim moves animPN (char.go:5013-5031).
	ctx.InOpponentStates = false
	ctx.FollowStateOwner()
}

// sentByAHit reports that a hit of this tick has sent the fighter into a state (stchtmp and
// CSF_gethit, v1.0.0, char.go:10903): the later ones change nothing of where it goes.
func (rt *FighterRuntime) sentByAHit() bool {
	return rt.changing && rt.gotHitTick
}

// catchingOverride is the first HitOverride slot catching a hit of params on
// the defender, whether the hit is guarded or not; none does once an earlier hit of the tick has
// sent the defender into a state (v1.0.0, char.go:10903-10945).
func catchingOverride(defender *FighterRuntime, params combat.HitDefParams, attacker *evaluator.Context, projectile bool) (evaluator.HitOverride, int, bool) {
	if defender.sentByAHit() {
		return evaluator.HitOverride{}, 0, false
	}
	for i, o := range defender.Context.HitOverrides {
		if o.Time != 0 && evaluator.OverrideMatches(o.Attr, params.Attr, attacker.StateType, projectile) && overrideGuardFlagsAllow(o, params, attacker) {
			return o, i + 1, true
		}
	}
	return evaluator.HitOverride{}, 0, false
}

// overrideGuardFlagsAllow is the guardflag and guardflag.not check of a
// HitOverride slot (char.go:11551-11558): the hit must share one of the flags
// of guardflag and none of guardflag.not; an unguardable attacker's hit never
// meets guardflag and always passes guardflag.not.
func overrideGuardFlagsAllow(o evaluator.HitOverride, params combat.HitDefParams, attacker *evaluator.Context) bool {
	unguardable := attacker.Asserted.Has("unguardable")
	if o.HasGuardFlag && (o.GuardFlag&params.GuardFlag == 0 || unguardable) {
		return false
	}
	if o.HasGuardFlagNot && o.GuardFlagNot&params.GuardFlag != 0 && !unguardable {
		return false
	}
	return true
}

// noteOverridden is what MoveHitVar(Overridden) reads of a hit, one that misses for its missonoverride included. A hit
// on a fighter an earlier one of the tick has sent into a state looks at no HitOverride and leaves it (v1.0.0,
// char.go:10903-10937).
func noteOverridden(attacker *evaluator.Context, defender *FighterRuntime, caught bool) {
	if !defender.sentByAHit() {
		attacker.MoveHit.Overridden = caught
	}
}

// heldOverride is the slot an earlier hit of this tick was caught by, which a
// later hit goes to as well: hoverIdx stays until the update (char.go:11566, 12985).
func heldOverride(defender *evaluator.Context) (evaluator.HitOverride, bool) {
	if defender.HoverSlot == 0 {
		return evaluator.HitOverride{}, false
	}
	return defender.HitOverrides[defender.HoverSlot-1], true
}

// catchOverride is the HitOverride a hit meets: the slot that catches it, else
// the one an earlier hit of the tick was caught by. It is remembered for the tick.
func catchOverride(defender *FighterRuntime, params combat.HitDefParams, attacker *evaluator.Context, projectile bool) (evaluator.HitOverride, bool) {
	override, slot, caught := catchingOverride(defender, params, attacker, projectile)
	if caught {
		defender.Context.HoverSlot = slot
		defender.Context.HitOverridden = true
		return override, true
	}
	return heldOverride(&defender.Context)
}

// enterNoneOverrideState enters the stateno of the HitOverride that caught a hit of
// type none, guarded or not: it is entered whatever the sign of the result
// (char.go:13218-13223), once however many hits of the tick it caught, and no
// get-hit change runs, so the control stays until the state's header.
func enterNoneOverrideState(getter hitGetter, defender FighterProgram, override evaluator.HitOverride) {
	ctx := &getter.rt.Context
	if override.KeepState || override.StateNo < 0 {
		return
	}
	if ctx.StateEntryPending && ctx.StateNo == override.StateNo {
		return
	}
	leaveCustomState(ctx)
	ctrl := ctx.Ctrl
	enterOverrideState(ctx, defender, override.StateNo, 0)
	ctx.Ctrl = ctrl
}

// enterNoneHit is what a hit of type none leaves after the turns and p1stateno: the
// defender is no hit fighter (no get-hit variables, no shake, no get-hit state),
// but p2stateno still sends it into the attacker's state, with its move type H and
// no control (char.go:11597-11607), the way a throw is made.
func enterNoneHit(programs *[match.MaxPlayers]FighterProgram, by striker, getter hitGetter, params combat.HitDefParams, caught bool) error {
	ctx := &getter.rt.Context
	if caught || getter.rt.sentByAHit() || params.P2StateNo < 0 || !programs[by.slot].hasState(params.P2StateNo) {
		return nil
	}
	ctx.ChangeMoveType('H')
	ctx.InOpponentStates, ctx.StateOwner = true, by.slot
	ctx.FollowStateOwner()
	pendGivenState(ctx, params.P2StateNo)
	getter.rt.changing = true
	ctx.PrevStateNo = customStatePrev(ctx)
	return nil
}

// hitTypeNone reports a hit whose type is none for the stance the defender
// is in, which counts no hit (char.go:12083).
func hitTypeNone(params combat.HitDefParams, stateType byte) bool {
	if stateType == 'A' {
		return params.AirType == 0
	}
	return params.GroundType == 0
}

// pendStateChange is p1stateno's change of the striker's state (Ikemen GO
// stateChange1, then setSCF(SCF_ctrl, false), char.go:6802-6853,
// 12207-12209): the number changes and control goes at the hit, but the
// state is entered -- its header run -- at the start of the striker's next
// tick out of its hit pause (stateChange2, char.go:6943-6944), so the hit
// count added this tick stays until then. A state the character lacks
// leaves it where it is.
func pendStateChange(prog FighterProgram, ctx *evaluator.Context, number int) {
	if !prog.hasState(number) {
		return
	}
	pendState(ctx, number)
}

// pendState is the change of a fighter to state number as the hit makes it
// (stateChange1, char.go:6802-6853, with control removed as the get-hit
// change's ctrl 0 does, changeStateEx(5000, pn, -1, 0), char.go:6981-6982,
// 13176-13197): the number changes at the hit, and the state is entered, its
// header and controllers run, at the start of the fighter's next tick
// (stateChange2, char.go:6943-6944), shaking or not.
func pendState(ctx *evaluator.Context, number int) {
	ctx.ResetCounters()
	pendGivenState(ctx, number)
}

// pendGivenState is pendState for a state another fighter gives (p2stateno, TargetState): given
// in a hit pause of the fighter it carries its persistent counters into the state, for good since
// Ikemen GO's State +1 ran last (currentSctrlIndex -1, v1.0.0, char.go:6643-6668, 12643-12655).
func pendGivenState(ctx *evaluator.Context, number int) {
	ctx.PrevStateNo, ctx.StateNo = ctx.StateNo, number
	ctx.Time = 0
	ctx.ChangeCounters()
	ctx.Ctrl = false
	ctx.StateEntryPending = true
}

// setGuardTimes gives an attack without a guard.hittime its ground.hittime (nightly 4aa65050, char.go:982). v1.0.0
// gives the ground.slidetime of an attacker in the states of a MUGEN character (char.go:878-884), which stays the
// default of guard.slidetime, and so of guard.ctrltime, for that attacker.
func setGuardTimes(params *combat.HitDefParams, attacker *evaluator.Context) {
	if params.GuardHitTime >= 0 {
		return
	}
	params.GuardHitTime = params.GroundHitTime
	if attacker.RunsIkemenStates() {
		return
	}
	if params.GuardSlideTime < 0 {
		params.GuardSlideTime = params.GroundSlideTime
	}
	if attacker.Ikemen100Bugs {
		params.GuardHitTime = params.GroundSlideTime
	}
}

// guardReaction is a guarded hit's effect on the defender, Ikemen GO
// char.go:11710-11729 and 13163-13173: the guard pause, hit, slide and
// control times (chained by character version, char.go:935-946), the guard
// velocity, no fall, and the guard hit state for its stance (150 standing,
// 152 crouching, 154 in the air), entered without control at the next tick:
// selfState there only changes the number, the state machine not running
// (changeStateEx enters at once with c.minus 0 only, char.go:6985, 13045).
// It records the guard variables and returns that state, 0 for none; the
// caller enters it.
func guardReaction(ctx *evaluator.Context, defender FighterProgram, params combat.HitDefParams, attackerFacing match.Facing, ko bool, attackerScl, defenderScl float64) int {
	hitTime := params.GuardHitTime
	slideTime := params.GuardSlideTime
	if slideTime < 0 {
		slideTime = hitTime
	}
	ctrlTime := params.GuardCtrlTime
	if ctrlTime < 0 {
		ctrlTime = slideTime
	}
	byf := 1.0
	if attackerFacing == match.FacingLeft {
		byf = -1
	}
	g := evaluator.GetHit{
		Active: true, Guarded: true,
		HitShakeTime: params.GuardPauseTime[1], HitTime: hitTime, SlideTime: slideTime, CtrlTime: ctrlTime,
		GroundType: params.GroundType, AirType: params.AirType, Yaccel: match.Rescale(params.YAccel, attackerScl, defenderScl),
		HitID: params.HitID, Type: hitTypeFor(params, ctx.StateType),
		DownRecoverTime: ctx.GetHit.DownRecoverTime,
		DownRecover:     ctx.GetHit.DownRecover,
		FallCount:       ctx.GetHit.FallCount,
		XOff:            ctx.GetHit.XOff,
		YOff:            ctx.GetHit.YOff,
		Bind:            ctx.GetHit.Bind,
		Xvel:            match.Rescale(-params.GuardVelocityX*byf, attackerScl, defenderScl),
		AirVelocity:     airVelocity(&params, byf, attackerScl, defenderScl),
	}
	target := 150
	switch ctx.StateType {
	case 'C':
		target = 152
	case 'A':
		target = 154
		g.Xvel = match.Rescale(-params.AirGuardVelocityX*byf, attackerScl, defenderScl)
		g.Yvel = match.Rescale(params.AirGuardVelocityY, attackerScl, defenderScl)
		if params.AirGuardCtrlTime >= 0 {
			g.CtrlTime = params.AirGuardCtrlTime
		}
	}
	if ko {
		// The guards of the tick take the whole life: the get-hit state, its
		// fall (char.go:13163-13164, 12013-12019).
		target = 5000
		if ctx.StateType == 'A' {
			target = 5020
		}
		knockOut(ctx, &g, params.FallAnimType)
		warnIfMissing(ctx, defender, target)
	}
	ctx.GetHit = g
	if ko || defender.hasState(target) {
		return target
	}
	return 0
}

// guardKills reports that the guarded hits of the tick take the defender's
// whole life, when it has no noko and no noguardko to survive them: it then
// goes to the get-hit state with a KO fall, not to the guard state, which
// Ikemen GO enters only while ghv.damage < life (char.go:13163-13164).
func guardKills(ctx *evaluator.Context) bool {
	return ctx.PendingHitDamage >= ctx.Health && !ctx.NoKO && !ctx.Asserted.Has("noguardko")
}

// holdsPauseMoveTime lets a fighter that is hit in a SuperPause or a Pause
// move for the time of its shake, as the pause's move time is at least the
// shake (char.go:11948-11953): it acts, so its damage is taken and its get-hit
// state is entered at once.
func holdsPauseMoveTime(state *match.TeamState, rt *FighterRuntime) {
	shake := rt.Context.GetHit.HitShakeTime
	if state.SuperTime > 0 {
		rt.SuperMoveTime = max(rt.SuperMoveTime, shake)
	} else if state.PauseTime > 0 {
		rt.PauseMoveTime = max(rt.PauseMoveTime, shake)
	}
}

// airVelocity is ghv.air_velocity: the air.velocity of the HitDef in the defender's space, x away from an attacker
// whose facing is byf (v1.0.0, char.go:11303-11304).
func airVelocity(params *combat.HitDefParams, byf, attackerScl, defenderScl float64) [2]float64 {
	return [2]float64{
		match.Rescale(-params.AirVelocityX*byf, attackerScl, defenderScl),
		match.Rescale(params.AirVelocityY, attackerScl, defenderScl),
	}
}

// getHitFor is the defender's get-hit variables for a landed hit, as Ikemen GO
// copies them from the HitDef (char.go:11680-11838): the velocity, fall flag
// and control time of the air branch for a fighter in the air and of the ground
// one otherwise, the fall flag kept from an earlier hit it has not recovered
// from, and the animation type chosen by gethitAnimtype (char.go:8102-8114).
//
// shortcut: a defender lying down (type L) takes the ground branch, where
// Ikemen GO uses down.velocity and down.hittime (char.go:11773-11787); Tick does
// not put a lying fighter into a get-hit state yet.
func getHitFor(params combat.HitDefParams, defender *evaluator.Context, mugenAttacker bool, attackerFacing match.Facing, attackerScl, defenderScl float64) evaluator.GetHit {
	g := evaluator.GetHit{
		Active:          true,
		HitShakeTime:    params.PauseTime[1],
		SlideTime:       params.GroundSlideTime,
		GroundType:      params.GroundType,
		AirType:         params.AirType,
		Type:            hitTypeFor(params, defender.StateType),
		Yaccel:          match.Rescale(params.YAccel, attackerScl, defenderScl),
		DownRecoverTime: downRecoverTime(params, defender),
		DownRecover:     params.DownRecover,
		HitID:           params.HitID,
		Fall:            defender.GetHit.Fall && !params.ForceNoFall, // v1.0.0, char.go:11076-11078
		FallCount:       defender.GetHit.FallCount,
		XOff:            defender.GetHit.XOff,
		YOff:            defender.GetHit.YOff,
		Bind:            defender.GetHit.Bind,
	}
	giveFall(&g, params, attackerScl, defenderScl)
	// ghv.xvel = velocity x * -attacker facing (char.go:11690-11793).
	byf := 1.0
	if attackerFacing == match.FacingLeft {
		byf = -1
	}
	g.AirVelocity = airVelocity(&params, byf, attackerScl, defenderScl)
	airborne := defender.StateType == 'A'
	switch {
	case airborne:
		g.Xvel = match.Rescale(-params.AirVelocityX*byf, attackerScl, defenderScl)
		g.Yvel = match.Rescale(params.AirVelocityY, attackerScl, defenderScl)
		g.Fall = g.Fall || params.AirFall
		g.CtrlTime = params.AirHitTime
	case defender.StateType == 'L':
		// One above the ground takes the air velocity (char.go:11773-11792).
		velocityX, velocityY := params.AirVelocityX, params.AirVelocityY
		if defender.Position.Y == 0 {
			velocityX, velocityY = params.DownVelocityX, params.DownVelocityY
			if !params.DownBounce && velocityY != 0 {
				g.FallXvel, g.HasFallXvel, g.FallYvel = 0, false, 0
			}
		}
		g.Xvel = match.Rescale(-velocityX*byf, attackerScl, defenderScl)
		g.Yvel = match.Rescale(velocityY, attackerScl, defenderScl)
		g.Fall = g.Fall || params.GroundFall
		g.CtrlTime = params.DownHitTime
	default:
		g.Xvel = match.Rescale(-params.GroundVelocityX*byf, attackerScl, defenderScl)
		g.Yvel = match.Rescale(params.GroundVelocityY, attackerScl, defenderScl)
		g.Fall = g.Fall || params.GroundFall
		g.CtrlTime = params.GroundHitTime
		if g.Fall && g.Yvel == 0 {
			g.Yvel = match.Rescale(-0.001, attackerScl, defenderScl) // v1.0.0, char.go:11166-11169, "some form of internal workaround"
		}
	}
	const animTypeBack = 3
	switch {
	case g.Fall:
		g.AnimType = params.FallAnimType
	case airborne:
		g.AnimType = params.AirAnimType
	case params.AnimType >= animTypeBack && g.Yvel == 0:
		g.AnimType = 2 // Hard
	default:
		g.AnimType = params.AnimType
	}
	g.HitTime = getHitTime(params, defender.StateType, g.Yvel, mugenAttacker)
	return g
}

// giveFall gives g the fall of the HitDef or the ReversalDef of params, its lengths in the defender's
// space (v1.0.0, char.go:11119-11134, 13594-13608).
func giveFall(g *evaluator.GetHit, params combat.HitDefParams, attackerScl, defenderScl float64) {
	g.FallXvel, g.HasFallXvel = match.Rescale(params.FallXVelocity, attackerScl, defenderScl), params.HasFallXVelocity
	g.FallYvel = match.Rescale(params.FallYVelocity, attackerScl, defenderScl)
	g.FallRecover, g.FallRecoverTime = params.FallRecover, params.FallRecoverTime
	g.FallDamage, g.FallKill = params.FallDamage, params.FallKill
	g.FallEnvShake = evaluator.EnvShake{
		Time: params.FallEnvShakeTime, Freq: params.FallEnvShakeFreq,
		Ampl: fallShakeAmpl(params.FallEnvShakeAmpl, attackerScl, defenderScl), Phase: params.FallEnvShakePhase,
	}
}

// knockOut makes the get-hit variables g of a hit that takes the defender's
// whole life those of a KO (char.go:12012-12055): it falls, with the HitDef's
// fall.animtype, unless it asserts nokofall; and unless it asserts
// nokovelocity, or is a helper, its knock-back gets the KO velocities of its
// constants: in the air x moves further out when it is not 0, on the ground
// first times ko.xmul when the fighter is not thrown up, then the same;
// y moves up by ko.add and is brought down to ko.ymin when above it, y being
// negative upward; a lying fighter's
// velocity stays. Velocities are float32.
func knockOut(ctx *evaluator.Context, g *evaluator.GetHit, fallAnimType int) {
	if !ctx.Asserted.Has("nokofall") {
		g.Fall, g.AnimType = true, fallAnimType
	}
	if ctx.IsHelper || ctx.Asserted.Has("nokovelocity") || ctx.StateType == 'L' {
		return
	}
	stance := "ground"
	if ctx.StateType == 'A' {
		stance = "air"
	}
	addX := float32(ctx.Consts.Lookup("velocity." + stance + ".gethit.ko.add.x").Float())
	addY := float32(ctx.Consts.Lookup("velocity." + stance + ".gethit.ko.add.y").Float())
	minY := float32(ctx.Consts.Lookup("velocity." + stance + ".gethit.ko.ymin").Float())
	xvel, yvel := float32(g.Xvel), float32(g.Yvel)
	if stance == "ground" && yvel == 0 {
		xvel *= float32(ctx.Consts.Lookup("velocity.ground.gethit.ko.xmul").Float())
	}
	switch {
	case xvel > 0:
		xvel += addX * -1
	case xvel < 0:
		xvel += addX
	}
	if yvel <= 0 {
		yvel += addY
		yvel = min(yvel, minY)
	}
	g.Xvel, g.Yvel = float64(xvel), float64(yvel)
}

// swapHitTypesFromBehind turns a low hit type into a high one and the other way
// round when the attacker stands behind the fighter hit, both facing the same
// way (char.go:12178-12184); the fighter's facing is the one it had before the
// hit turned it. attackerFacing is knockbackFacing (byf there).
func swapHitTypesFromBehind(g *evaluator.GetHit, defenderFacing, attackerFacing match.Facing) {
	if defenderFacing != attackerFacing {
		return
	}
	const hitHigh, hitLow = 1, 2
	g.GroundType = swapHighLow(g.GroundType, hitHigh, hitLow)
	g.AirType = swapHighLow(g.AirType, hitHigh, hitLow)
}

func swapHighLow(hitType, high, low int) int {
	if hitType == high {
		return low
	}
	if hitType == low {
		return high
	}
	return hitType
}

// getHitTime is how long the get-hit state lasts: air.hittime for a fighter in
// the air and for a ground hit that lifts it (a vertical velocity, the fall's
// -0.001 included), down.hittime for one lying down (11773-11774), else ground.hittime
// (char.go:11801-11805); never negative
// (11807-11809), and one more for the hit of a MUGEN attacker, whose fighters
// could guard a tick later than in Ikemen GO (11811-11813).
func getHitTime(params combat.HitDefParams, stateType byte, yvel float64, mugenAttacker bool) int {
	hitTime := params.GroundHitTime
	switch {
	case stateType == 'L':
		hitTime = params.DownHitTime
	case stateType == 'A' || yvel != 0:
		hitTime = params.AirHitTime
	}
	hitTime = max(hitTime, 0)
	if mugenAttacker && hitTime > 0 {
		hitTime++
	}
	return hitTime
}

// downRecoverTime is the lie-down time a hit gives (char.go:11823-11830):
// the HitDef's down.recovertime, else the defender's data.liedown.time, each
// only shortening the time left of a defender already lying down.
func downRecoverTime(params combat.HitDefParams, defender *evaluator.Context) int {
	t := params.DownRecoverTime
	if t < 0 {
		t = defender.Consts.Lookup("data.liedown.time").Int()
	}
	if defender.StateType == 'L' && defender.GetHit.DownRecoverTime < t {
		return defender.GetHit.DownRecoverTime
	}
	return t
}

// moveLetter is a StateDef's move type as an upper-case letter: its first
// character, case-insensitive, and 'I' when the line was omitted.
func moveLetter(t cns.MoveType) byte {
	if t == "" {
		return 'I'
	}
	c := t[0]
	if c >= 'a' && c <= 'z' {
		c -= 'a' - 'A'
	}
	return c
}

// physicsLetter is a StateDef's physics type as an upper-case letter: its
// first character, case-insensitive, and 'N' when the line was omitted.
func physicsLetter(t cns.PhysicsType) byte {
	if t == "" {
		return 'N'
	}
	c := t[0]
	if c >= 'a' && c <= 'z' {
		c -= 'a' - 'A'
	}
	return c
}

// applyFriction slows a fighter on the ground after it moved, Ikemen GO
// posUpdate (char.go:10121-10137): physics S multiplies the x velocity by
// the character's stand.friction and zeroes it under 1, physics C by its
// crouch.friction.
// shortcut: a HitDef's own ground friction for the fighter it hits
// (ghv.stand_friction, Ikemen GO only) is not read.
func applyFriction(ctx *evaluator.Context) {
	switch ctx.Physics {
	case 'S':
		ctx.Velocity.X = match.Float32(ctx.Velocity.X * ctx.Consts.Lookup("movement.stand.friction").Number)
		// 1 in the common space, 1 / localscl in the fighter's (char.go:10124).
		if math.Abs(ctx.Velocity.X) < match.FromCommon(1, ctx.Scl()) {
			ctx.Velocity.X = 0
		}
	case 'C':
		ctx.Velocity.X = match.Float32(ctx.Velocity.X * ctx.Consts.Lookup("movement.crouch.friction").Number)
	}
}

// gravityFor is the gravity physics.Step should apply to a fighter: its own
// movement.yaccel in physics type A, none otherwise. Ikemen GO's char.go
// posUpdate adds yaccel automatically only for ss.physics == ST_A; any other
// state gets gravity from its Gravity controller.
func gravityFor(ctx *evaluator.Context) float64 {
	if ctx.Physics != 'A' {
		return 0
	}
	return ctx.Gravity()
}

// stanceLetter is a StateDef's type as an upper-case letter: its first
// character, case-insensitive, and 'S' when the type line was omitted (the
// MUGEN 1.1 cns doc: "If this line is omitted, it assumes the type is S").
func stanceLetter(t cns.StateType) byte {
	if t == "" {
		return 'S'
	}
	c := t[0]
	if c >= 'a' && c <= 'z' {
		c -= 'a' - 'A'
	}
	return c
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

// hitMoveType makes the move type of a fighter hit H, the one of before kept from the tick's first hit: Ikemen GO makes
// the change once, after all the hits (v1.0.0, char.go:12561-12564).
func hitMoveType(ctx *evaluator.Context, hitBefore bool) {
	if hitBefore {
		ctx.MoveType = 'H'
	} else {
		ctx.ChangeMoveType('H')
	}
	ctx.KeepPrevMoveType = true
}

// noteHitTick is what a hit or a guard that lands marks the fighter with (CSF_gethit and ghv.frame, v1.0.0,
// char.go:11326-11328).
func (rt *FighterRuntime) noteHitTick() {
	rt.gotHit, rt.gotHitTick = true, true
	rt.Context.HitLastTick = true
}

// forgetHitsReceived ends the count of the hits and the damage a player or a helper has received once it is out of
// its hit states, or guards: as its own actions end, unless a pause or its hit pause holds it (v1.0.0,
// char.go:12085-12121).
func forgetHitsReceived(rt *FighterRuntime) {
	ctx := &rt.Context
	if rt.heldByPause || rt.HitPause > 0 {
		return
	}
	if ctx.MoveType != 'H' && ctx.Dizzy {
		return // the combo goes on (v1.0.0, char.go:12104)
	}
	if ctx.MoveType != 'H' || ctx.GetHit.Guarded {
		ctx.ReceivedDamage, ctx.ReceivedHits = 0, 0
		ctx.GetHit.Score = 0
	}
}

// updateActionFlags is what a fighter's update leaves for the next tick's
// actions to read, in run order (charUpdate, system.go:2935; update,
// char.go:12875-12985): a fighter in a get-hit move type that was not guarded
// gives the opposing side the round's first attack, unless a side already has it
// from an earlier tick (char.go:12938-12946, system.go:2721-2723); the
// HitOverride that caught a hit is forgotten (hoverIdx = -1, char.go:12985); and the
// combo count of a side is the hits the opposing side has taken in a row (the
// lifebar's count, fightscreen.go:6188-6190). The helpers of a side count as its players do.
func updateActionFlags(runtimes *[match.MaxPlayers]FighterRuntime, live []int, actors []actor) {
	var firstAttackTaken bool
	var sideHasIt [2]bool
	for _, i := range live {
		if runtimes[i].Context.FirstAttack {
			firstAttackTaken = true
			sideHasIt[match.SideOfSlot(i)] = true
		}
	}
	for _, a := range actors {
		rt := runtimeOf(runtimes, evaluator.TargetRef{Slot: a.slot, Serial: a.serial})
		if rt == nil {
			continue
		}
		defender := &rt.Context
		defender.HitOverridden, defender.HoverSlot = false, 0
		if !rt.heldByPause {
			defender.HitLastTick, defender.MoveHit.Frame = false, false // v1.0.0, char.go:12199-12206
		}
		if defender.MoveType != 'H' {
			continue
		}
		if firstAttackTaken || defender.GetHit.Guarded {
			continue
		}
		striker := defender.GetHit.StrikerSlot
		if striker < 0 || striker >= match.MaxPlayers {
			continue
		}
		strikerSide := match.SideOfSlot(striker)
		if strikerSide == match.SideOfSlot(a.slot) || sideHasIt[strikerSide] {
			continue
		}
		runtimes[striker].Context.FirstAttack = true
		sideHasIt[strikerSide] = true
	}
	// A side whose opponents have received no hit that counts has no combo (the lifebar resets it, v1.0.0,
	// fightscreen.go:2505-2508).
	var hit [2]bool
	forEachChar(runtimes, live, func(ref evaluator.TargetRef, rt *FighterRuntime) {
		// Only the fighters alive, or dead but not yet in state 5150, count (5466-5480).
		ctx := &rt.Context
		if ctx.ReceivedHits > 0 && (!ctx.KnockedOut || !ctx.OverKO) {
			hit[match.SideOfSlot(ref.Slot)] = true
		}
	})
	for _, i := range live {
		if !hit[1-match.SideOfSlot(i)] {
			runtimes[i].Context.ComboCount = 0
		}
	}
	forEachChar(runtimes, live, func(_ evaluator.TargetRef, rt *FighterRuntime) {
		ctx := &rt.Context
		ctx.BeforeHits = evaluator.BeforeHits{ComboCount: ctx.ComboCount, ReceivedHits: ctx.ReceivedHits, InHitState: ctx.MoveType == 'H'}
	})
}

// pendingFacing is the facing a fighter turns to at the end of its next action
// (Ikemen GO's p1facing): 1 right, -1 left, 0 when it already looks that way.
func pendingFacing(now, to match.Facing) int {
	if now == to {
		return 0
	}
	return int(facingSign(to))
}

// forceStance is forcestand and forcecrouch: they change the defender's state
// type on the way to the get-hit state (char.go:13180-13184).
func forceStance(params combat.HitDefParams, ctx *evaluator.Context) {
	if params.ForceStand && ctx.StateType == 'C' {
		ctx.ChangeStateType('S')
	} else if params.ForceCrouch && ctx.StateType == 'S' {
		ctx.ChangeStateType('C')
	}
}

// getHitState is the get-hit state a hit takes the fighter to (char.go:
// 13174-13200): 5080 for a fighter lying on the ground, 5070 for a trip, else
// 5000, 5010 or 5020 by stance, after forcestand and forcecrouch have changed
// it; a crouching fighter the hit knocks out stands (and so enters 5000)
// unless noko.
func getHitState(params combat.HitDefParams, ctx *evaluator.Context) int {
	if ctx.StateType == 'L' && ctx.Position.Y == 0 {
		return 5080
	}
	if hitTypeIsTrip(ctx) {
		return 5070
	}
	forceStance(params, ctx)
	switch ctx.StateType {
	case 'S':
		return 5000
	case 'C':
		if ctx.PendingHitDamage >= ctx.Health && !ctx.NoKO {
			return 5000
		}
		return 5010
	}
	return 5020
}

// hitTypeIsTrip reports that the hit took the fighter, in its stance, with
// the hit type trip (ghv._type, char.go:11630-11635).
func hitTypeIsTrip(ctx *evaluator.Context) bool {
	const trip = 3
	return ctx.GetHit.Type == trip
}

// hitTypeFor is the hit type of a HitDef for a fighter of stateType: air.type in the
// air, ground.type else (ghv._type, char.go:11630-11636).
func hitTypeFor(params combat.HitDefParams, stateType byte) int {
	if stateType == 'A' {
		return params.AirType
	}
	return params.GroundType
}

// customStatePrev is the previous state a fighter hit into a custom state reads
// (char.go:13147-13162): the get-hit state of its stance.
func customStatePrev(ctx *evaluator.Context) int {
	switch {
	case ctx.StateType == 'L' && ctx.Position.Y == 0:
		return 5080
	case hitTypeIsTrip(ctx):
		return 5070
	case ctx.StateType == 'S':
		return 5000
	case ctx.StateType == 'C':
		return 5010
	}
	return 5020
}

// enterOverrideState is the HitOverride's stateChange1 over the get-hit change
// (char.go:13205-13211): the number changes at the hit and the state is entered
// when the fighter next acts, one the character lacks entered empty
// (char.go:6880-6887); the get-hit state is its previous state.
func enterOverrideState(ctx *evaluator.Context, prog FighterProgram, number, getHit int) {
	warnIfMissing(ctx, prog, number)
	pendState(ctx, number)
	if getHit != 0 {
		ctx.PrevStateNo = getHit
	}
}
