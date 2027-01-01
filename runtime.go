package engine

import (
	"fmt"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// FighterRuntime is one fighter's evolving simulation state, threaded
// tick-to-tick by the caller -- the same "caller threads it, this package
// holds no hidden state of its own" convention every other engine package
// with per-tick carried state already follows (evaluator.Context via
// statemachine, input.State via input.Step, combat.ComboState via
// combat.ApplyHits). Build the first one with NewFighterRuntime.
type FighterRuntime struct {
	Context evaluator.Context
	Input   input.State
	// OtherInputs are the commands of the other players, by slot, as this fighter's keys step them: v1.0.0 gives each
	// player (and each keyctrl helper) a copy of every list, which it steps all the time (char.go:12524-12535,
	// 13306-13312), with one input buffer for all of them (compiler.go:8209-8214), the one of Input. The list of the
	// owner of the states the fighter runs is what a MUGEN reader reads (evaluator.Context.CommandReads).
	OtherInputs [match.MaxPlayers]input.State
	Combo       combat.ComboState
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
	// basicKeys are the directions its basic actions (prepareActions) read, from the keys of the tick: its own, or
	// its player's for a helper with keyctrl. Set when its commands are stepped.
	basicKeys input.Directions
	// keysIgnored is a helper with keyctrl whose keys do nothing this tick, decided with the flags of the tick before
	// (ignoresKeys, stepHelperCommands).
	keysIgnored bool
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
	// lastP2 is the last P2 the player had, which it turns to when it has none.
	lastP2 lastP2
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
// It knows no program, so nothing that needs the character's command list works with it: the commands the computer
// is given, and those read on another fighter. FighterProgram.NewRuntime is the one to use for a match.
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
	ctx.Name, ctx.AuthorName, ctx.DisplayName = p.Name, p.Author, p.ShownName()
	ctx.CommonAnims, ctx.GoFxAnims = p.CommonAnims, p.GoFxAnimLengths
	ctx.MugenVersion, ctx.IkemenChar = p.versions()
	ctx.Cheats = p.cheatList()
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

// versions are the mugenversion and the IkemenChar a character's fighters have.
func (p FighterProgram) versions() (mugen [2]int, ikemen bool) {
	ikemen = p.IkemenVersion[0] != 0 || p.IkemenVersion[1] != 0
	if ikemen {
		return [2]int{1, 1}, true // whatever it writes (v1.0.0, compiler.go:8154-8156)
	}
	if p.MugenVersion == [2]uint16{} {
		return [2]int{1, 0}, false
	}
	return [2]int{int(p.MugenVersion[0]), int(p.MugenVersion[1])}, false
}

// setStateOwnerCharacter gives ctx what it reads of the character of owner, whose states it runs.
func setStateOwnerCharacter(ctx *evaluator.Context, owner FighterProgram) {
	mugen, ikemen := owner.versions()
	ctx.StateOwnerCharacter = evaluator.OwnerCharacter{Consts: owner.Constants, MugenVersion: mugen, IkemenChar: ikemen, Cheats: owner.cheatList()}
}

// takeStatesOf sends ctx into the states and animations of the character of the player in slot: its opponent's, in
// a custom state (p2stateno, TargetState). The constants and versions of the character go with it, which ctx reads of
// it.
func takeStatesOf(ctx *evaluator.Context, owner FighterProgram, slot int) {
	ctx.InOpponentStates, ctx.StateOwner = true, slot
	setStateOwnerCharacter(ctx, owner)
}
