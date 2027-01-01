package evaluator

import (
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"math"
	"slices"
	"strings"
)

// maxVars, maxSysVars, maxFVars and maxSysFVars mirror MUGEN's fixed variable
// slot counts (var(0)..var(59), sysvar(0)..sysvar(4), fvar(0)..fvar(39),
// sysfvar(0)..sysfvar(4)) — an out-of-range index is a genuine authoring
// mistake, not a value the evaluator should invent a meaning for. (Ikemen GO
// keeps its variables in unbounded sparse maps, char.go cnsvar/cnsfvar; the
// fixed arrays keep Context allocation-free and MUGEN's limits.)
const (
	maxVars     = 60
	maxSysVars  = 5
	maxFVars    = 40
	maxSysFVars = 5
	// MaxPersistent is the number of persistent(N) counters a Statedef can
	// hold; zssexec rejects a Statedef with more at parse time.
	MaxPersistent = 32
)

// Context is the per-fighter, per-tick data a trigger expression is
// evaluated against.
//
// It embeds match.FighterState (item 001) for the fields that package
// already models (e.g. StateNo), and adds the runtime data the built-in
// triggers in this item need but that FighterState does not carry yet:
// the state timer, animation/animation timer, control flag, general-
// purpose variables, and currently-recognized input commands. That data
// is rightfully owned by state-machine execution (item 003) and command
// matching (item 008); Context exists so this item does not have to wait
// for either, and so match.FighterState's already-closed API stays
// untouched. See .vibe/decisions/002.
//
// Its zero value is valid and usable: every numeric field reads as 0,
// Ctrl reads as false, and a nil ActiveCommands reads every command as
// not currently held — matching a fighter that has just entered state 0
// with no input yet.
type Context struct {
	match.FighterState

	// Time is the number of simulation ticks elapsed since the fighter
	// entered its current StateNo.
	Time int
	// Ctrl reports whether the fighter currently has control.
	Ctrl bool
	// GameMode is what the GameMode trigger reads, compared to a quoted name;
	// the engine has no game modes, so it is empty unless the caller sets it.
	GameMode string
	// Standby reports the fighter waiting out of the fight (Tag): the engine
	// sets it from the match state before every tick. The ctrl trigger reads
	// false on standby.
	Standby bool
	// Anim is the fighter's current animation number.
	Anim int
	// AnimElapsed is the number of simulation ticks elapsed since Anim
	// started playing.
	AnimElapsed int
	// Drawn is the animation the fighter is drawn with, which is not always the
	// one it plays (see DrawnAnim).
	Drawn DrawnAnim
	// AnimCharacter is what the fighter reads of the players AnimSource names, without a link to them, which a match handed
	// back does not hold. Set with AnimSource by ChangeAnim.
	AnimCharacter AnimCharacter `json:"-"`
	// Anims is the character's own animations by number, read by
	// SelfAnimExist, and by AnimElem, AnimElemTime, AnimElemNo and AnimExist
	// unless the animation is another's (ShownAnims). Like Consts it is set once per
	// fighter by FighterProgram.NewRuntime, so copying a Context copies one
	// map header, not the table. Nil means the character has no animation.
	Anims map[int]air.Animation
	// OwnStates are the states of the character, for SelfStateNoExist; set and copied as Anims.
	OwnStates StateLookup `json:"-"`
	// Sheet is the fighter's sprites, nil when the host gave none; set and copied as it is.
	Sheet SpriteSheet `json:"-"`
	// YAccel is the vertical acceleration the Gravity controller adds to
	// the fighter's downward velocity each time it runs (Ikemen GO's
	// movement.yaccel constant). The caller supplies it from simulation
	// config, like Round and RandSeed; zero makes Gravity a no-op.
	YAccel float64
	// Vars holds MUGEN's general-purpose per-fighter integer variables,
	// indexed by var(N). An index never written reads as 0, matching
	// MUGEN's default.
	Vars [maxVars]int
	// SysVars holds MUGEN's system integer variables, indexed by
	// sysvar(N). An index never written reads as 0.
	SysVars [maxSysVars]int
	// FVars and SysFVars are MUGEN's float variables, indexed by fvar(N) and
	// sysfvar(N), stored as float32 like Ikemen GO's (char.go cnsfvar).
	FVars    [maxFVars]float32
	SysFVars [maxSysFVars]float32
	// ExtraVars are the variables past those slots (Ikemen GO's are maps),
	// replaced, never changed in place, on a write.
	ExtraVars map[extraVarKey]float64
	// Consts is the character's constants table, read by Const(name). Set
	// once per fighter by FighterProgram.NewRuntime, never written after, so
	// copying a Context copies one pointer. Nil reads Ikemen GO's defaults.
	Consts *Constants
	// PalNo is the palette number the game chose for the fighter, read by the
	// PalNo trigger (Ikemen GO gi().palno, bytecode.go:2671). Zero, the
	// choice not made, reads as 1.
	PalNo int
	// Maps are the fighter's named variables (Ikemen GO c.mapArray), keyed by
	// lower-cased name: MapSet and MapAdd write them, map(name) reads them.
	// The map is shared by the copies of a Context, like the fighter it
	// belongs to; the engine makes it with the fighter.
	Maps map[string]Value
	// SpriteRemaps are the sprites shown in place of others (RemapSprite), nil for none.
	SpriteRemaps *SpriteRemaps
	// HitBy are the fighter's HitBy / NotHitBy slots (Ikemen GO c.hitby,
	// char.go:3710): which attacks may hit it, each for Time more ticks.
	HitBy [8]HitBySlot
	// PosFreeze, set by the PosFreeze controller, keeps the fighter's
	// position this tick (Ikemen GO CSF_posfreeze, char.go:10102-10105); the
	// engine clears it before any fighter acts (prepareActions), unless the fighter is in a hit pause.
	PosFreeze bool
	// HitPauseTime is the attacker's remaining hit pause (Ikemen GO
	// c.hitPauseTime), copied from the runtime each tick.
	HitPauseTime int
	// ScreenLeft and ScreenRight are the screen edges the fighter moves
	// between this tick (Ikemen GO sys.xmin, sys.xmax), read by the edge
	// distance triggers.
	ScreenLeft, ScreenRight float64
	// Camera is the match camera of this tick, read by the camera and view
	// triggers; the zero value is no camera (see Camera).
	Camera Camera
	// HomeSide is sys.home, the side IsHomeTeam is true for: 0 is P1's, 1 is P2's
	// (docs/home-side.md).
	HomeSide int
	// MatchNo is the match's number in its run, for the trigger MatchNo; 0 reads as the first.
	MatchNo int
	// MatchInfo is what the match tells every fighter alike.
	MatchInfo MatchInfo
	// Defence is the fighter's final defence as the last tick's hits began, for the triggers Defence and
	// DefenceMul (finalDefense, v1.0.0, char.go:12418-12426); 0 before the first.
	Defence float64
	// GameTime is the match's tick count, for GameTime.
	GameTime int
	// InputWait is set while the round lets no key act (see RoundProgress.InputWait).
	InputWait bool
	// RoundStart is the match's ticks before this round, which RoundTime leaves out.
	RoundStart int
	// RoundState is Ikemen GO's RoundState (0 to 4), set by the engine every
	// tick; RoundEnd is the decided round, for Win, Lose and DrawGame.
	RoundState int
	RoundEnd   RoundEnd
	// RoundNoDamage is set while the round's decision is old enough that the
	// fighters still alive cannot lose life (Ikemen GO roundNoDamage).
	RoundNoDamage bool
	// OverKO is Ikemen GO's SCF_over_ko: the fighter has reached state 5150,
	// which RoundState 4 waits for in a fighter with no life.
	OverKO bool
	// RoundEnded is over.hittime having passed since the round was decided (roundEnded, v1.0.0, system.go:1796).
	RoundEnded bool
	// NoKO is that nothing knocks the fighter out in this tick: its own NoKO, or the GlobalNoKO of anyone.
	NoKO bool
	// RoundTimer is the ticks left on the round's timer and RoundTimerMax its
	// full length, 0 for an untimed round: the clock TimeRemaining and
	// TimeElapsed read. PauseTime and SuperTime are the match's pauses, read
	// by GameVar.
	RoundTimer, RoundTimerMax int
	PauseTime, SuperTime      int
	// PauseTrigger is the PauseTime trigger: the pause the fighter is held
	// by (char.go:6278-6286), 0 for one that moves through it.
	PauseTrigger int
	// HitCount is the hits the fighter's moves landed since it entered a
	// state without hitcountpersist (HitCount): each hit adds its numhits
	// (char.go:13125-13128), HitAdd its value.
	HitCount int
	// UniqHitCount counts each landed hit once, whatever its numhits
	// (char.go:14353), HitAdd's value added (7821); GuardCount adds the numhits of
	// each guarded hit (13129-13130). Both start over with HitCount.
	UniqHitCount, GuardCount int
	// ProjectileIDs are the ids of the player's live projectiles (NumProjID);
	// ProjContact is the last contact of its projectiles, for ProjHitTime, ProjGuardedTime,
	// ProjCancelTime and ProjContactTime.
	ProjectileIDs []int
	ProjContact   ProjContact
	// DustSpacing is the ticks it acted since its last MakeDust (makeDustSpacing, v1.0.0, char.go:12158).
	DustSpacing int
	// DustX is where its ground dust last found it (_iksys_dustposx, v1.0.0, data/system.zss:40).
	DustX float32
	// Name and AuthorName are the character's .def [Info] name and author,
	// for the Name, P1Name and AuthorName triggers.
	Name, AuthorName string
	// MoveReversedTime counts the ticks since its own move was reversed (MoveReversed); the ReversalDef itself is
	// Context.HitDef, read by ReversalAttr and Reversal.
	// HitDefHits has a bit set for each slot the fighter's HitDef has hit, as Ikemen GO's hitdefTargets keeps a HitDef
	// from hitting the same fighter twice (char.go:869, 11193-11195); every bit is set once a HitOnce HitDef has hit.
	// HitDefHelpers are the helpers it has hit. A HitDef, a ReversalDef or a state change without hitdefpersist clears them
	// (hitdef.reset, char.go:814-815; ForgetHitDefContacts).
	HitDefHits    uint8
	HitDefHelpers []TargetRef
	// ReversedSlots has a bit set for each slot the ReversalDef has reversed: it reverses no
	// attacker twice, not even by its next HitDef (hitdefTargets, char.go:11194, 11615), but
	// another one yes (hitonce is 0). The attr stays (reversal_attr is not cleared,
	// char.go:14290-14310), so the fighter keeps its target and its push priority until its
	// next ReversalDef, HitDef or state change without hitdefpersist (ForgetHitDefContacts).
	ReversedSlots uint8
	// ReversedHelpers are the helpers it has reversed.
	ReversedHelpers []TargetRef
	// HitDefContact is that the fighter's HitDef hit or was reversed in this tick, or cancelled a projectile (hitdefContact,
	// v1.0.0, char.go:13562, 13644, 13786); the end of the tick spends the HitDef then, if it is a hitonce one or was reversed
	// (SpendHitDef).
	HitDefContact bool
	// LyingTouch is that a projectile of the fighter touched while the fighter lay down, and did not hit (ltypehit, v1.0.0,
	// char.go:10813-10817): the end of the tick takes the state type of the fighter's HitDef attr to the fighter's (SpendHitDef).
	LyingTouch       bool
	MoveReversedTime int
	// Pause and SuperPause are the controllers of that name that ran this tick, for the
	// engine to start: one of each can (sys.pausetimebuffer, supertimebuffer).
	Pause, SuperPause PauseRequest
	// HitOverrides are the fighter's HitOverride slots (bytecode.go:11047-
	// 11100).
	HitOverrides [8]HitOverride
	// InOpponentStates reports the fighter running its opponent's states (a
	// custom state: p2stateno, TargetState; Ikemen GO's ss.sb.playerNo), until
	// SelfState.
	InOpponentStates bool
	// AnimSource is whose animation and sprites the fighter shows (animPN and spritePN, v1.0.0, char.go:3333-3334), set when the
	// animation changes. Its zero value is the fighter's own, which a Context made by hand and a fighter that never took
	// another's hold.
	AnimSource AnimSource
	// FrameChanged says that another fighter changed the animation after the turn of this one took its frame: the hits
	// read the frame it has now.
	FrameChanged bool
	// InState is that the fighter runs its current state now, and what follows in its turn (minus 0, v1.0.0,
	// char.go:3679-3685, 11991, 12191): the version that decides is then that of the owner of the state. Anywhere else
	// it is false, and the version is the fighter's own, in another's states too: its commands and basic actions, a
	// negative state of its own, a fighter that has not acted yet, another one acting on it, the hit checks, the push
	// between two fighters (pushDetection, char.go:13936; not the corner push, read in the turn, see
	// StatesOwnerIsIkemen) (minus other than 0: 3 at the start, 1 after actionRun, 2 after actionFinish, 3 after
	// update, char.go:3497, 12191, 12254, 12472). Another fighter's expression through a redirection is the same, see
	// Context.outOfState.
	InState bool
	// StateOwnerCharacter is the character whose states the fighter runs besides its own: the owner of its custom state,
	// set with StateOwner (the engine's takeStatesOf) and again at each turn while it lasts. The fighter reads it without
	// a link to that fighter, which a match handed back does not hold. It means nothing outside a custom state.
	StateOwnerCharacter OwnerCharacter
	// StateOwner is the slot whose character's states a custom
	// state is (while InOpponentStates): the one that sent the fighter there.
	StateOwner int
	// LocalScl is the localscl the fighter's position and speeds are written
	// in (Scl): 0 reads the ratio of its own character. FollowStateOwner sets
	// it when the state it enters belongs to a character of another localcoord.
	LocalScl float64
	// CommonAnims are the animation numbers of the common fightfx file the
	// game draws F animations from. An Explod of an F animation outside it is
	// invalid and not made (commitExplod, char.go:7385-7394); nil means the
	// engine does not know the file, and every F animation is made.
	CommonAnims map[int]bool
	// GoFxAnims are those of the gofx file, with the ticks each lasts; nil when the host has none.
	GoFxAnims map[int]int
	// IsHelper is set on a helper, HelperID its helper id.
	IsHelper bool
	HelperID int
	// HelperSerial tells a helper from the others of its player for life, whatever its
	// id: the Serial of a TargetRef. 0 for a player.
	HelperSerial int
	// MadeOrder is a helper's place, from 1, among those made (MatchState.HelpersMade), whoever made
	// them, which gives its player id; 0 for a player.
	MadeOrder int
	// KeyCtrl is a helper's keyctrl (see HelperSpawn).
	KeyCtrl [3]bool
	// ClsnOfMaker is set on a helper whose Clsn boxes are scaled by the
	// size.xscale and size.yscale of ClsnConsts, its player's constants (the
	// character whose animations it shows), where its own Consts carry the
	// size.* its Helper wrote. A player and a helper with ownclsnscale scale
	// their boxes with Consts.
	ClsnOfMaker bool
	ClsnConsts  *Constants
	// RootConsts are the constants of a helper's player, whose size.* airOffsetFix reads (char.go:12946-12947),
	// fixed when the helper is made: Root is gone when a tick has ended. nil on a player.
	RootConsts *Constants
	// Parent and Root are a helper's parent and root, the fighters themselves (nil on a player and when the
	// parent is gone); Helpers are the player's helpers, for helper(id) and NumHelper, on the player and its
	// helpers. The engine sets these links (Link, in the root package); a match handed back by Tick holds none.
	Parent, Root *Context
	Helpers      []*Context
	// NewHelpers are the Helper controllers that ran this tick, which the
	// engine turns into helpers; Destroyed is set by DestroySelf on a helper.
	NewHelpers []HelperSpawn
	// Dialogue is the lines the player's Dialogue controller set for the fight
	// screen (Char.dialogue, char.go:9937-9940); the first text of a run starts the
	// list again. DialogueForce and DialogueHideBars are its force and hidebars.
	Dialogue                        []string
	DialogueForce, DialogueHideBars bool
	// SpawnHelper, when the engine sets it for a fighter's turn, makes the helper of
	// a Helper controller at once, as Ikemen GO's newHelper does (char.go:7156-7247):
	// it counts for NumHelper from then on and its header draws Random before
	// the controllers that follow. Without it the controller only notes the spawn
	// in NewHelpers.
	SpawnHelper func(runner, on *Context, s HelperSpawn)
	// ActOnTarget, when the engine sets it for a fighter's turn, does a Target*
	// controller of the runner on the targets of the fighter on, which is the runner
	// or the one its redirectid names, at once, as Ikemen GO's do (bytecode.go:
	// 9690-10080, 11608, 13444-13600): the controllers that follow read what it did. Without it the
	// controller does nothing, as with no target.
	ActOnTarget func(runner, on *Context, op TargetOp)
	// ActOnTeam, when the engine sets it for a fighter's turn, does one step of a TagIn or TagOut of the runner on the team of
	// the fighter on, at once and in the order the controller reads its parameters (tagIn.Run, tagOut.Run, v1.0.0,
	// bytecode.go:5274-5432): the controllers that follow read what it did. It returns the partner a TeamPartner asks for.
	// Without it the steps on the team do nothing: the state and the control are the controller's own.
	ActOnTeam func(runner, on *Context, step TeamStep) (partner *Context)
	// NoteTarget, when the engine sets it for a fighter's turn, tells the char ref that the fighter holder, the runner or the one
	// its redirectid names, holds it, as a TargetAdd of the runner makes it do (ghv.addId, v1.0.0, char.go:9905-9906).
	NoteTarget func(runner, holder *Context, ref TargetRef)
	// SidesChanged, when the engine sets it for a fighter's turn, is called by a ModifyPlayer that changed a teamside: the runner
	// chooses its P2 again at once, as the lists of enemies are cleared (enemyNearChanged, v1.0.0, bytecode.go:14639-14648).
	SidesChanged func(runner *Context)
	// SeeExplod, when the engine sets it for a fighter's turn, is the explod of owner, the runner or a fighter it
	// redirects to, that ExplodVar names, as the controllers of the tick have left it. Without it there is none.
	SeeExplod func(runner, owner *Context, id, index int) (e ExplodState, found bool)
	// SeeProjectile is the same for the active projectiles of a player, which ProjVar and ProjClsnOverlap name.
	SeeProjectile func(runner, owner *Context, id, index int) (p ProjectileState, found bool)
	// HelpersMade is how many helpers were made so far (MatchState.HelpersMade), those of the turn included, for
	// LastPlayerID.
	HelpersMade int
	// SeeRemaps is the palette remaps owner is drawn with, the RemapPal runner has run in the turn done.
	SeeRemaps func(runner, owner *Context) PalRemaps
	// Hooks is what SpawnHelper, ActOnTarget, ActOnTeam, SeeExplod, SeeProjectile, SeeRemaps
	// need, the engine's.
	Hooks     any
	Destroyed bool
	// Texts are those the fighter shows on the screen, drawn with by the game alone.
	Texts []Text
	// NewExplods, RemovedExplods and ModifiedExplods are the Explod,
	// RemoveExplod and ModifyExplod controllers that ran this tick, and
	// ExplodSteps the order they ran in; ExplodIDs are the ids of the
	// fighter's explods as of this point of the tick, for NumExplod. Write them
	// with QueueExplod, QueueExplodRemoval and QueueExplodModification.
	NewExplods      []ExplodSpawn
	RemovedExplods  []ExplodRemoval
	ModifiedExplods []ExplodModification
	ExplodSteps     []ExplodStep
	ExplodIDs       []int
	// ExplodOwnPal tells of each of ExplodIDs whether the explod has a palette of its
	// own: what a ModifyExplod's palfx parameters are evaluated for (bytecode.go:7710-7717).
	ExplodOwnPal []bool
	// ProjectileOps are the Projectile and ModifyProjectile controllers the fighter's states ran this tick, whoever's
	// projectiles they are for, which the engine turns into projectiles and changes at the end of its turn.
	ProjectileOps []ProjectileOp
	// NumProjectiles is how many active projectiles the fighter threw, for
	// NumProj, set by the engine at the start of each tick and by every throw
	// after it (ThrowProjectile). ProjectileTotal is how many the player has
	// in all, the active and the ones playing out their last animation, which
	// ProjectileMax limits; a helper throws into its root's. ProjectilesSkipped
	// counts the throws the limit refused this tick, for one warning.
	NumProjectiles     int
	ProjectileTotal    int
	ProjectilesSkipped int
	// Events are the visual and feedback controllers the fighter's states ran
	// this tick, cleared by the engine at the start of each tick.
	Events []ControllerEvent
	// SprPriority is the fighter's draw priority and LayerNo its layer, as the last
	// SprPriority controller (bytecode.go:10303-10323) or Statedef header writing
	// sprpriority (5469-5471) left them, 0 as a round starts; the explods
	// and projectiles it makes start from the layer.
	SprPriority, LayerNo int
	// PalFX is the fighter's own colour effect, as its PalFX controller set it;
	// a helper that shares its maker's (SharesPalFX, a Helper without ownpal)
	// ignores the controller, and is drawn with the PalFX of the fighter the
	// engine's Helper.PalFXOwner names.
	PalFX       PalFX
	SharesPalFX bool
	// PalRemaps is the palette remaps in force on that PalFX, as the RemapPal
	// controllers of the fighter (and of the helpers sharing it) asked for them,
	// in palette numbers (docs/palremap.md). It is what Ikemen GO keeps in
	// PalFX.remap; empty for a SharesPalFX fighter, which is drawn with the
	// PalRemaps of the one PalFXOwner names. PalRemapOps are the RemapPal
	// controllers that ran this tick, applied by the engine with the explods.
	PalRemaps   PalRemaps
	PalRemapOps []PalRemapOp
	// Body is how much room the fighter takes: its push box and its widths against the
	// screen, as its last action left them.
	Body Body
	// Guarding is Ikemen GO's SCF_guard: the fighter can guard this tick
	// (char.go:12535-12543), computed by the engine after its states run.
	Guarding bool
	// ContactGuarded is true when the attacker's last contact was guarded,
	// for MoveHit and MoveGuarded (Ikemen GO mctype MC_Guarded).
	ContactGuarded bool
	// Asserted are the AssertSpecial flags the fighter's states asserted
	// this tick; the engine clears them each tick after the built-in
	// actions read them (Ikemen GO char.go:12300-12345, 12430-12434).
	Asserted AssertFlags
	// PrevNoStandGuard is nostandguard as the states asserted it two ticks
	// ago, which the walk reads (prevNoStandGuard, char.go:12332, 12419).
	PrevNoStandGuard bool
	// AirJumpCount is the number of air jumps made since the fighter was
	// last out of the air (Ikemen GO airJumpCount, char.go:12315-12317, 12347).
	AirJumpCount int32
	// CustomDefence is the DefenceMulSet multiplier of the fighter's defence
	// (Ikemen GO customDefense; 0 reads as 1). DefenceMulOnHit applies it
	// only while the fighter is being hit (defenseMulDelay).
	CustomDefence   float64
	DefenceMulOnHit bool
	// FallDefenceMul is Ikemen GO's fallDefenseMul: each landing of the
	// combo multiplies it by (fall.defence_up + 100) / 100. SuperDefenceMul
	// is its superDefenseMul: a SuperPause's p2defmul, kept while the
	// fighter is being hit. Both read 0 as 1 and go back to 1 out of a hit.
	FallDefenceMul  float64
	SuperDefenceMul float64
	// DisplayName is the name shown of the character, for DisplayName.
	DisplayName string
	// MugenVersion is the character's .def mugenversion as Ikemen GO keeps it
	// (1.0, 1.1, else 0.5), read by MugenVersion(major|minor).
	MugenVersion [2]int
	// IkemenVersion is its .def's ikemenversion, zeros for a MUGEN character, read by IkemenVersion(major|minor|patch).
	IkemenVersion [3]uint16
	// IkemenChar is true for a character whose .def gives an ikemenversion
	// (Ikemen GO stWgi().ikemenver not 0.0), false for a MUGEN one: some
	// defaults differ between the two.
	IkemenChar bool
	// AILevel is the level of the CPU driving the fighter, 0 for a human
	// player (Ikemen GO sys.aiLevel[playerNo], 1 to 8), read by the AILevel
	// and AILevelF triggers. The game sets it; the engine never writes it.
	AILevel float64
	// ActiveCommands is the set of command names currently recognized as
	// held/triggered this tick, checked by the Command trigger. A nil map
	// reads every command as not active.
	ActiveCommands map[string]bool
	// OtherCommands is, for each slot but the fighter's own, the set of command names recognized in the list of that
	// player, stepped with the fighter's keys: the list of the owner of the states the fighter runs, which a MUGEN
	// reader reads (CommandReads). The engine sets them as it sets ActiveCommands.
	OtherCommands [match.MaxPlayers]map[string]bool
	// CommandAsserts are the commands an AssertCommand asked to keep recognized, for the next command step of the fighter
	// to set in its lists; the sets above already have them.
	CommandAsserts []CommandAssertion
	// NoCommandList is a helper that has not finished its first action: its command list is made at the end of it
	// (Char.tick, v1.0.0, char.go:12524-12536), so an AssertCommand it runs finds none.
	NoCommandList bool
	// InputShift are the ShiftInput pairs the fighter's keys are moved by at the next command step: a source and a
	// destination, by the index of the key (U, D, L, R, then the buttons a b c x y z s d w m), -1 for none. The pairs are
	// forgotten at the start of a tick the fighter is not held in by a pause, a hit pause included (c.inputShift, v1.0.0, char.go:11837-11838).
	InputShift [][2]int
	// CheatCommand is the index, plus 1, of the command the computer gave the fighter when its commands were last
	// updated, 0 for none (Ikemen GO's cpucmd, v1.0.0, char.go:13250, 13315): in the list of the owner of the states it
	// ran then. It is kept until the next update, and the Command trigger finds what it is in the list it reads
	// (CommandReads).
	CheatCommand int
	// Cheats is the command list of the fighter's own character, the names the computer's index counts and a Command
	// trigger looks a name up in: set by the engine when the fighter is made, a helper's too.
	Cheats []input.Cheat
	// Sounds is the list of SoundEvents a PlaySnd controller recorded
	// during the current statemachine.Step call, in trigger order. Unlike
	// Vars/Power, this is not persistent fighter state: it is a per-tick
	// event log that Step clears to nil before running a state's
	// controllers and again before returning, so it never carries over
	// from a previous simulation tick's Context (see
	// .vibe/decisions/017 in the engine repo). Lives here, rather than on
	// statemachine.Result alone, because ApplyController's only mutable
	// output channel is *Context.
	Sounds []SoundEvent
	// TurnSounds are those of the states the fighter has run earlier in its turn, kept here for a
	// StopSnd to take out; nil between the turns.
	TurnSounds []SoundEvent
	// AskedSounds, on a player, are the sounds that it and its helpers asked for this tick, in the order they were asked,
	// and those that another fighter asked for them: a StopSnd, a SndPan or a ModifySnd reaches those of the one it names
	// whether that one acted or not. The tick takes them at its end and empties them at its start.
	AskedSounds []SoundEvent
	// SoundCuts says which of the char's sounds that already play this tick ended.
	SoundCuts SoundCuts
	// Unsupported lists, lower-cased and deduplicated, the controller types
	// whose trigger conditions held during the current statemachine.Step
	// call but which the engine does not implement. Like Sounds it is a
	// per-call log, never carried over between ticks: Step resets its
	// length to 0 before and after running a state's controllers. Unlike
	// Sounds, the emptied slice keeps its backing array so a fighter that
	// triggers unsupported controllers every tick does not allocate a new
	// one each time (see .vibe/decisions/017 and 020).
	Unsupported []string
	// Warnings lists the console warnings Ikemen GO would print during the
	// current Step call (today: "changed to invalid state N (from state M)").
	// A per-call log like Sounds: Step resets it to nil before running a
	// state and moves it into its Result, so nothing allocates on a call
	// with no warning.
	Warnings []string
	// StateType and MoveType are the fighter's current state type (S, C, A
	// or L) and move type (I, A or H) as upper-case letters, read by the
	// StateType and MoveType triggers. Zero until the fighter has entered a
	// state that declares one; a state that declares none leaves the
	// previous value (MUGEN's "unchanged").
	StateType, MoveType byte
	// Physics is the fighter's current physics type (S, C, A or N) as an
	// upper-case letter, set by the state it entered and overridable by
	// StateTypeSet. Tick applies gravity automatically only for A, as
	// Ikemen GO's char.go posUpdate does. Zero before any state is entered.
	Physics byte
	// PrevStateType and PrevMoveType are the types before the last change, even to the same letter (ChangeStateType,
	// ChangeMoveType), and PrevAnim the animation before the last one started (ChangeAnim).
	PrevStateType, PrevMoveType byte
	PrevAnim                    int
	// KeepPrevMoveType has the next state entered leave PrevMoveType as the hit that causes it set it.
	KeepPrevMoveType bool
	// PrevStateNo is the number of the state the fighter was in before its
	// current one (0 before any change).
	PrevStateNo int
	// PlayerPush, PushPriority and PushAffectTeam are Ikemen GO's playerpush
	// flag, pushPriority and pushAffectTeam (char.go:11787-11800): the tick sets
	// them to true, 0 and 1 before any fighter acts (prepareActions) out of a hit pause, and the
	// PlayerPush controller of any fighter changes them for that tick. PushAffectTeam is 1
	// for enemies, -1 for the own team only, 0 for both.
	PlayerPush bool
	// ScreenBound keeps the fighter between the screen edges and MoveCamera
	// makes the camera follow it (x, y): on at each unfrozen tick, a
	// ScreenBound controller changes them for that tick (Ikemen GO
	// CSF_screenbound, CSF_movecamera_x / _y).
	ScreenBound bool
	// StageBound keeps the fighter inside the stage's limits, on the screen or not: on at each
	// unfrozen tick, a ScreenBound controller's stagebound changes it for that tick
	// (CSF_stagebound, v1.0.0, char.go:11789).
	StageBound bool
	// CornerVelOff is the corner push the fighter's last hit or guarded hit left it, Ikemen GO's
	// mhv.cornerpush_veloff (signed, along the world x axis); each tick it moves the fighter by CornerDist,
	// then CornerVelOff is multiplied by CornerMul. Tick sets CornerDist and
	// CornerMul before the fighter acts (char.go:9982-10147).
	CornerVelOff          float64
	CornerDist, CornerMul float64
	MoveHit               MoveHit
	MoveCamera            [2]bool
	// InterPos is the position the camera follows (Ikemen GO interPos,
	// char.go:13004-13016, 12832-12865), set by Tick after the fighter has
	// moved and before the pushes of the tick: where the fighter ended its
	// movement, or where it started it when it was pushed in the tick before
	// or its position is frozen; a fighter that does not act (hit pause,
	// pause) keeps it.
	InterPos match.Position
	// HeldPos is Ikemen GO's interPos itself as the tick leaves it: InterPos
	// less what a push, a screen bound or a controller moved after the camera
	// had read it; a fighter that does not act keeps it as its next InterPos.
	HeldPos match.Position
	// PosMoved says which axes (x, y) a PosSet, PosAdd, TargetBind or
	// BindToTarget moved since the fighter's movement started, which also move
	// its old position and interPos (setPosX and setPosY with all, char.go:
	// 7760-7800). Tick clears it each tick.
	PosMoved [2]bool
	// Pushed is that the fighter was pushed by another in the tick before
	// (Ikemen GO c.pushed, set at char.go:14673, read and cleared at
	// char.go:13004-13042).
	Pushed bool
	// Trans and TransAlpha are how the fighter is drawn this tick: a Trans
	// controller's type ("" for its animation's own blend) and alpha
	// (Ikemen GO c.trans, back to default each unfrozen tick).
	Trans      string
	TransAlpha [2]int
	// Shadow and Reflection are what ModifyShadow and ModifyReflection changed in how
	// the fighter's shadow and reflection are drawn this tick (see ShadowModifiers).
	Shadow, Reflection ShadowModifiers
	// Bind is the helper's BindToParent or BindToRoot.
	Bind HelperBind
	// BindPosAdd is what a PosSet or a PosAdd gave the offset of the bind that holds the fighter, in its own space, x
	// as written (not along a facing) and y as written (down is positive): the bind places it at its binder's place
	// plus its own offset plus this, until the fighter's own move ends the tick (bindPosAdd, v1.0.0, char.go:9866,
	// 9989-10006, bytecode.go:5799-5850).
	BindPosAdd [2]float64
	// Angle is the fighter's drawing angle in degrees (AngleSet, AngleAdd,
	// AngleMul); AngleDraw draws it rotated this tick, by AngleDrawScale
	// (Ikemen GO rot.angle, CSF_angledraw, angleDrawScale).
	Angle     float64
	AngleDraw bool
	// AngleX and AngleY are the angles out of the plane of the screen, which those controllers write too.
	// shortcut: the fighter is not drawn turned by them.
	AngleX, AngleY float64
	AngleDrawScale [2]float64
	// DrawOffset is an Offset's drawing offset (x, y down) for the tick
	// (Ikemen GO c.offset, back to 0 each unfrozen tick).
	DrawOffset [2]float64
	// GroundLevelOffset is the height, y down and in the fighter's own space, a GroundLevelOffset gave the ground for the
	// turn: Pos Y, PosSet and the landing count from it (c.groundLevel, v1.0.0, char.go:12033, 12049). It is 0 again once
	// the fighter has moved and landed, in a hit pause too, not in a pause.
	GroundLevelOffset float64
	// ClsnChanges are what the TransformClsn and OverrideClsn of the turn made of the fighter's collision boxes: their scale,
	// their angle and the boxes they add, change or take away. They start over at the start of each tick out of a pause
	// (c.clsnScaleMul, clsnAngle, clsnOverrides, v1.0.0, char.go:11864-11867).
	ClsnChanges ClsnChanges
	// ClsnScaleKept is the scale of the boxes the last TransformClsn or change of animation left, which outlives the tick.
	ClsnScaleKept ClsnScaleKept
	AttackMuls
	PushPriority   int
	PushAffectTeam int
	// MaxPowerMode, which a host sets once, keeps the fighter's power at its cap (Ikemen GO's option
	// -maxpowermode), see ClampPower.
	MaxPowerMode bool
	// LifeMax is the fighter's life max now, the one place that holds it: the match gives it as the round starts
	// (system.go:4342-4398: its [Data] life scaled by the team options), a ModifyPlayer changes it, and it lasts the match,
	// a new round keeping it (resetRound does not compute it again, v1.0.0, system.go:2452-2560). 0 is none given yet:
	// the fighter reads the life the match starts with (match.TeamState.LifeMax) or its [Data] life constant.
	LifeMax int
	// ModifiedPowerMax is the power max a ModifyPlayer gave, read only when PowerMaxModified (PowerMax).
	ModifiedPowerMax int
	PowerMaxModified bool
	// Round is the number of the round being fought, read by RoundNo.
	Round int
	// RandSeed is the state of the match's random generator, which both
	// fighters share: Ikemen GO draws Random from one global seed. The
	// caller loads it from match state before evaluating a fighter and
	// stores it back afterwards; EvalMut advances it.
	RandSeed int32
	// Score and ScoreBefore are the match's (match.TeamState), carried from a turn to the next as RandSeed is.
	Score, ScoreBefore [2]float32
	// GetHit is the hit the fighter most recently took, as the engine
	// recorded it when the hit landed (see .vibe/decisions/018). Its zero
	// value is "no hit taken yet".
	GetHit GetHit
	// P2 is the opponent, the fighter itself (nil when there is none), set by the engine: the opponent
	// triggers and the redirections to it read it.
	P2 *Context
	// TickStart is where the fighter was when the tick began, which the turn toward it reads (Ikemen GO
	// turns every fighter before any acts); HasTickStart tells it was given, else the turn reads Position.
	TickStart    match.Position
	HasTickStart bool
	// Players is every player of a team match, indexed by slot (nil for an empty one), set by the engine.
	// It is empty in a one-on-one match, where P2 is the only other player.
	Players []*Context
	// Team is where the fighter stands in its team, set by the engine each
	// tick, for TeamMode, TeamSize, NumPartner, PlayerNo and the redirections
	// by slot.
	Team TeamInfo
	// MoveContactTime is Ikemen GO's |mctime|: 0 until this fighter's HitDef
	// lands, then 1 from the tick it lands, growing by one after each unfrozen
	// tick and reset when a state is entered (unless its StateDef says
	// movehitpersist). MoveContact reads it, MoveHit and MoveGuarded too as
	// ContactGuarded says; MoveReversed reads MoveReversedTime.
	MoveContactTime int
	// CounterHit is true when this fighter's last hit caught its target
	// attacking (Ikemen GO counterHit, char.go:12075-12077); MoveCountered
	// reads it with MoveContactTime. Entering a state clears it with the
	// contact counter.
	CounterHit bool
	// FirstAttack is true for the fighter whose hit was the round's first
	// (sys.firstAttack, char.go:12939-12945), set by the tick after the hit.
	FirstAttack bool
	// FirstAttackBy is, for each teamside, the slot plus one of the fighter given the first attack for that side, 0 for none
	// (sys.firstAttack[side]: the side is the opposite of the teamside of the fighter hit, char.go:12368-12371). Every fighter
	// holds the same two; FirstAttack reads them for the fighter's own teamside (bytecode.go:3321).
	FirstAttackBy [2]uint8
	// RunOrder is the fighter's place, from 1, in the order the chars act in this tick
	// (runOrderTrigger, v1.0.0, char.go:5475-5482).
	RunOrder int
	// HitOverridden is true from the tick a HitOverride caught a hit until
	// the fighter's update of the next tick (hoverIdx >= 0, char.go:11566,
	// 12985).
	HitOverridden bool
	// PendingFacing is the facing a hit's p1facing or p2facing turns the fighter to
	// at the end of its next action (Ikemen GO p1facing, char.go:12198-12205,
	// 12591): 1 right, -1 left, 0 none.
	PendingFacing int
	// HoverSlot is the HitOverride slot that caught a hit this tick, plus one
	// (hoverIdx, char.go:11566): it stays until the fighter's update, and a later
	// hit of the tick that no slot catches still goes to it. 0 for none.
	HoverSlot int
	// ComboCount is the hits the opposing side's fighters have taken in
	// their running combo, set before each tick's actions
	// (sys.comboCount[teamside], char.go:5664-5669).
	// shortcut: Ikemen GO counts each hit's numhits as the lifebar's combo
	// counter adds them; the engine reads the hits taken (GetHit.HitCount).
	ComboCount int
	// ReceivedDamage is the damage the fighter has taken since it was last
	// idle (receivedDmg, char.go:8954, 12647-12679): every life loss, a hit's,
	// LifeAdd's and a fall's.
	ReceivedDamage int
	// ReceivedHits is the hits the fighter has taken since it was last idle,
	// each hit's numhits (receivedHits, char.go:12084, 12647-12679). A hit a
	// HitOverride catches is not counted.
	ReceivedHits int
	// BeforeHits is what the lifebar of a host reads of the fighter: the hits of the tick itself are not in it.
	BeforeHits BeforeHits
	// HitDef is the fighter's one HitDef, or ReversalDef, as its controller built it; nil since it entered a state
	// without hitdefpersist. Replaced, never changed in place.
	HitDef *HitDef
	// InGuardDist is whether an attack was within guard distance in the last
	// tick's hit detection (the InGuardDist trigger).
	InGuardDist bool
	// PendingHitDamage is the life the hits of the last tick take off the fighter,
	// taken at the end of its next action.
	PendingHitDamage int
	// RedLife is the fighter's red life (char.go:3698): the part of the life a hit
	// took that it can still win back. It starts at the life, a hit takes less of
	// it than of the life (hitredlife, guardredlife) and it stays between the life
	// and the life max when it is set (redLifeSet, char.go:9094-9110). A host that
	// draws a red bar reads it.
	RedLife int
	// NoRedLife turns the red life off, as the red life bar being off does: the red
	// life then is the life (char.go:9005-9007). TickConfig.NoRedLife sets it.
	NoRedLife bool
	// Stun is its dizziness, its broken guard and their points.
	Stun
	// InputTimes are how long its keys have been held, for InputTime.
	InputTimes InputTimes
	// BGPalFX is the last BGPalFX, whoever ran it: the match state's, lent for a turn as Score is.
	BGPalFX match.BGPalFX
	// SpecialFlags are the flags of the whole match asserted so far this tick, by anyone: the match state's, lent for
	// a turn as Score is.
	SpecialFlags AssertFlags
	// Ikemen100Bugs plays v1.0.0's five bugs instead of the corrected rules. TickConfig.Ikemen100Bugs sets it.
	Ikemen100Bugs bool
	// PendingRedLife is the red life the hits of the last tick take off, applied
	// with the damage while the fighter is in a hit state (ghv.redlife,
	// char.go:12618-12623).
	PendingRedLife int
	// PendingHitPower is the power the hits of the last tick give the fighter, as
	// their striker or their target, taken at the end of its next action.
	PendingHitPower int
	// StateChanged reports that a ChangeState ran since the caller last
	// cleared it, even into the same state number: Ikemen GO re-enters the
	// state either way (char.go changeStateEx, 6727-6756). Tick clears it
	// before each phase and enters the state when it is set.
	StateChanged bool
	// StateEntryPending is a state change whose entry (Ikemen GO stateChange2:
	// the StateDef's anim, ctrl, types and persist resets) waits for the
	// fighter's next action: one made during a hit pause, or by a hit (the
	// get-hit state, p2stateno, p1stateno), which Ikemen GO enters at the start
	// of the next tick (char.go:6704-6706, applied at 11954 before the current
	// state runs).
	StateEntryPending bool
	// Targets are the chars the fighter has hit that have not left their hit states since
	// (NumTarget, "target,", the Target* controllers), in Ikemen GO's order; the engine
	// drops them before anyone acts or once everyone has. TargetedBy are the chars whose
	// target it is, the last to hit it last, with the juggle points each has left on it
	// (ghv.targetedBy, char.go:1119, 1300-1322). Both lists are replaced, never written to.
	Targets    []TargetRef
	TargetedBy []TargetedBy
	// Juggle is the juggle points the fighter's attack costs, from its StateDef's juggle: a
	// target it no longer has as many left on cannot be hit again (char.go:11179-11190).
	Juggle int
	// UnhittableTime is the ticks no attack can hit the fighter, given by a throw's contact
	// or a SuperPause and counted down before every action, a pause's included
	// (char.go:11038-11041, 12487-12489).
	UnhittableTime int
	// UndarkenedTime is the ticks the darkening of a SuperPause leaves out the fighter, its explods and its projectiles:
	// those of the SuperPause it asked for and one more, counted down as UnhittableTime (ignoreDarkenTime, v1.0.0,
	// char.go:9197-9199, 11904-11906). Drawn with by the host, read by nothing here.
	UndarkenedTime int
	// PlayerType is a helper made with helpertype = player: it runs its character's states -3 and
	// -2 without a keyctrl, stands on the screen, is followed by the camera and pushes as a
	// player does, and takes the power its strikers give (isPlayerType, v1.0.0,
	// char.go:11790-11797, 11934-11941, 11428-11440; match doctor-strange-giang-moves-1, tick 2712).
	// shortcut: its enemies do not take it for their P2, which Ikemen GO's do (14283): backlog 133.
	PlayerType bool
	// MadeWith are the parameters of the Helper that made it, which only HelperVar and HelperName read.
	MadeWith HelperParams
	// P2Slot is the slot of the enemy P2 reads, set by the engine each tick: -1 when the fighter has no enemy.
	P2Slot int
	// P2Backup is the last P2 the fighter had, which it turns to when P2 is nil (p2EnemyBackup, v1.0.0, char.go:6534-6544).
	// It is no enemy: the triggers never read it.
	P2Backup *Context
	// Locals is the frame of local variables ($name) the expression runs
	// in; see LocalFrame. The zero value has none.
	Locals LocalFrame
	// Persistent holds the counts of the persistent of 2 or more that have run in the
	// current state, PersistentPlaces the place of each from 1, 0 for a free one: the place
	// of its controller in the state, or of its persistent(N) block among those of a .zss one,
	// as Ikemen GO keeps them in ctrlsps (v1.0.0, char.go:6643-6661). See CountDown.
	Persistent       [MaxPersistent]int32
	PersistentPlaces [MaxPersistent]uint16
	// Spent holds, one bit each by its place in the state, the controllers persistent = 0 stops
	// until the state is entered again. They are kept by place as Ikemen GO keeps its counters:
	// after a change of state in a hit pause (ChangeCounters), they are those of the controllers
	// of the new state at the same places, corrected (CarryCounter).
	Spent [4]uint64
	// CountersCarried is that the counters are those of the state before, not corrected yet for
	// the controllers of this one: its first run does it.
	CountersCarried bool
	// HitStateChange is the place, from 1, of the controller that changed the state of a MUGEN
	// character in the hit pause it is in, 0 for none (hitStateChangeIdx, v1.0.0, char.go:6662-6668).
	HitStateChange int
	// ZSS reports that the expressions being evaluated come from a .zss
	// script: EvaluateMut then short-circuits && and || as Ikemen GO's .zss
	// compiler does (compiler.go:8410, 6042-6072), where a .cns controller
	// does not. zssexec sets it for the length of a Step, so the
	// statemachine handlers it calls through ApplyController follow; it is
	// false in every Context Step returns.
	ZSS bool
}

// LocalFrame is the local variables an expression can read as $name: the
// caller (zssexec) fixes Names at parse time and passes the window of its
// value stack holding the current frame, so Values[i] is the value of
// Names[i]. A slot never assigned holds the zero Value, which reads as 0
// as Ikemen GO's bvNone (bytecode.go:1417, 1551) does in arithmetic.
type LocalFrame struct {
	Names  []string
	Values []Value
}

// GetHit is a fighter's get-hit variables (MUGEN's GetHitVar set), read by
// the HitShakeOver/HitOver triggers and GetHitVar(). A plain value struct,
// no pointers, so Context stays cheap to copy on the per-tick hot path.
// AnimType and GroundType/AirType carry MUGEN's numeric codes (animtype
// Light=0, Medium=1, Hard=2, Back=3, Up=4, DiagUp=5; type None=0, High=1,
// Low=2, Trip=3).
type GetHit struct {
	// Active reports that a hit has been taken: false on the zero value,
	// where HitOver reads true (MUGEN initializes hittime to -1).
	Active bool
	// Score is the points the hit gave its attacker (ghv.score).
	Score float32
	// HitShakeTime is the remaining ticks of the defender's shake, which the
	// defender spends acting (decision 039).
	HitShakeTime int
	// HitTime counts down on each tick from the one the shake reaches 0, stopping
	// at -1; HitOver reads true once it is negative.
	HitTime    int
	SlideTime  int
	AnimType   int
	GroundType int
	AirType    int
	// CtrlTime, Yvel, Yaccel, Fall, FallYvel, FallRecover, FallRecoverTime,
	// FallTime and HitID are the values the HitDef gave the hit (Ikemen GO's
	// ghv.ctrltime, yvel, yaccel, fallflag, fall_yvelocity, fall_recover,
	// fall_recovertime, fall_time, hitid, char.go:11680-11810). Yvel, Yaccel
	// and FallYvel are in the content's units, Y down, as GetHitVar returns
	// them. FallTime counts the ticks spent in a hit state with Fall set.
	CtrlTime     int
	Yvel, Yaccel float64
	// Xvel is the knock-back x velocity in world space (Ikemen GO ghv.xvel:
	// the HitDef's x times minus the attacker's facing, char.go:11690-11793),
	// which HitVelSet x gives the fighter.
	Xvel     float64
	Fall     bool
	FallYvel float64
	// FallXvel is fall.xvelocity relative to the fighter's facing, used by
	// HitFallVel when HasFallXvel; FallDamage and FallKill are fall.damage
	// and fall.kill, applied by HitFallDamage (char.go:9572-9604).
	FallXvel    float64
	HasFallXvel bool
	// FallEnvShake is the HitDef\'s fall.envshake, which FallEnvShake reports
	// once (its Time then spent).
	FallEnvShake    EnvShake
	FallDamage      int
	FallKill        bool
	FallRecover     bool
	FallRecoverTime int
	// Guarded is true when the hit was guarded (Ikemen GO ghv.guarded).
	Guarded bool
	// Attr is the attr of the HitDef that hit (Ikemen GO ghv.attr).
	Attr int32
	// DownRecoverTime is the ticks left lying down before the engine gets
	// the fighter up (Ikemen GO ghv.down_recovertime).
	DownRecoverTime int
	// DownRecover is the HitDef's down.recover (true by default): the fighter
	// can shorten its lie-down by pressing a key (Ikemen GO ghv.down_recover).
	DownRecover bool
	FallTime    int
	// XOff and YOff move the fighter once, at the end of its next action in the hit, to where
	// the HitDef's mindist, maxdist or snap wants it (ghv.xoff, char.go:11896-11905,
	// 12902-12912): x in world space, y down.
	XOff, YOff float64
	// AirVelocity is the air.velocity of the HitDef that hit, in world space as Xvel and Yvel are, whatever the
	// fighter's stance (ghv.air_velocity, v1.0.0, char.go:11303-11304).
	AirVelocity [2]float64
	// FallCount is the times the fighter hit the ground in this combo.
	FallCount int
	// HitCount is the hits taken in this combo, Damage the last one's.
	HitCount, Damage int
	// Bind is the TargetBind or BindToTarget holding the fighter.
	Bind TargetBind
	// HitID is the id of the HitDef that hit last (Ikemen GO ghv.hitid), -1 for a
	// fighter never hit, 0 again (or still -1) out of its hit states: what a target's id
	// is compared with. GetHitVar(chainid) reads 0 for either.
	HitID int
	// Type is the hit's type for the stance it met, GroundType or AirType as the HitDef
	// wrote it (ghv._type, char.go:11630-11636, 11705-11709).
	Type int
	// StrikerSlot and StrikerSerial name the char that landed the hit, the
	// player of that slot (StrikerSerial 0) or the helper of that serial, and
	// ByProjectile that a projectile did (ghv.playerid and ghv.projid): only a
	// fighter hit by a char itself makes it push back.
	StrikerSlot, StrikerSerial int
	ByProjectile               bool
	// HasStriker is false for a fighter no hit has met, whose StrikerSlot names nobody. A hit of type None
	// sets it, though it does not make the fighter Active.
	HasStriker bool
	// TeamSide is Ikemen GO's ghv.teamside plus 2 (the HitDef's teamside the
	// hit carried, -1 for neutral, 0 or 1; GetHitVarSet sets it), so that its
	// zero value reads ghv's default of -2: GetHitVar(teamside) reads it less 1
	// (bytecode.go:3652-3653, char.go:1224).
	TeamSide int
}

// TargetBind is a TargetBind or BindToTarget holding a fighter (Ikemen GO's
// bindToId, bindTime and bindPos, char.go:8604-8656, 10192-10224).
type TargetBind struct {
	// Held is set by the bind and outlives Time until the binder has acted once
	// more (updateBinding, char.go:10226-10237): GetHitVar(isbound).
	Held bool
	// Slot and Serial name the binder, the player of that slot (Serial 0) or
	// its helper of that serial.
	Slot, Serial int
	// Time is the ticks left, negative for ever.
	Time int
	// X and Y are the place from the binder in the common space, X toward its
	// facing, Y up.
	X, Y float64
}

// IsBy reports a bind held by the player of slot (serial 0) or its helper of serial.
func (b TargetBind) IsBy(slot, serial int) bool {
	return b.Held && b.Slot == slot && b.Serial == serial
}

// TargetRef names a char that is a target: the player of Slot (Serial 0) or its helper
// of Serial.
type TargetRef struct {
	Slot   int `json:"slot"`
	Serial int `json:"serial"`
}

// TargetedBy is a char whose target the fighter is, with the juggle points it has left.
type TargetedBy struct {
	TargetRef
	Juggle int
}

// SoundEvent is one PlaySnd controller execution recorded onto a fighter's
// Context: the (Group, Sample) pair its "value" parameter resolved to,
// addressing a character's decoded sound the same way character.Sound
// itself is keyed. engine only reports which sample was triggered -- it
// never decodes or plays the audio itself (see .vibe/decisions/017).
type SoundEvent struct {
	// Group is the sound group index the triggering PlaySnd controller's
	// "value" parameter resolved to.
	Group int `json:"group"`
	// Sample is the sound sample index within Group the same "value"
	// parameter resolved to.
	Sample int `json:"sample"`
	// Common is true when the sample is read from the common sound file
	// (fight.def's common.snd: the F prefix, Ikemen GO src/char.go:6653-6663
	// and src/fightscreen.go:4978), false when it is read from the
	// character's own sounds (no prefix or the S prefix).
	Common bool `json:"common"`
	// Channel is PlaySnd's "channel" parameter, -1 when absent (Ikemen GO
	// newPlaySndParams, src/sound.go:1471). A sound on a channel >= 0 stops
	// the fighter's sound still playing on the same channel (SoundChannels.
	// Request, src/sound.go:1247-1263) unless LowPriority is set.
	Channel int `json:"channel"`
	// LowPriority is PlaySnd's "lowpriority" parameter: when set, the sound
	// does not play if the fighter's channel is still busy instead of
	// stopping it (src/sound.go:1253-1256).
	LowPriority bool `json:"lowPriority"`
	// From is the HelperSerial of the helper that plays the sound, 0 for the player. A char's channels are its own.
	From int `json:"from,omitempty"`
	// At is the char whose place the sound comes from when it is another one's (AtOther): a hit's, the one it hit.
	At      TargetRef `json:"at"`
	AtOther bool      `json:"atOther"`
	// GoFx is a sound of the file of the GO prefix, Ikemen GO's data/gofx/gofx.snd, which the host holds.
	GoFx bool `json:"goFx,omitempty"`
	// X is where the char stood when its PlaySnd asked for the sound, in the common space: a helper may destroy itself
	// in the same tick. A hit's sound, a KO's and a SuperPause's leave it at 0.
	X float64 `json:"x"`
	// Mix is how loud, how fast, how often and on which side it plays.
	Mix SoundMix `json:"mix"`
}

// SoundCuts are the reasons a char's flagged sounds end: it was hit (SoundMix.StopOnGetHit), it changed state
// (StopOnChangeState).
type SoundCuts struct {
	GotHit, ChangedState bool
}

// SoundMix is how a sound plays, as Ikemen GO works it out when it starts (v1.0.0, bytecode.go:5103-5183 and
// char.go:6398-6488).
type SoundMix struct {
	// Volume is 256 for the sound as it is in its file, 0 to 512.
	Volume int `json:"volume"`
	// Pan moves the sound to the right by that many units of the common space, from the place of the char that plays
	// it, or from the middle of the screen with AbsPan.
	Pan    float64 `json:"pan"`
	AbsPan bool    `json:"absPan"`
	// FreqMul multiplies its speed, so its pitch, 0.01 to 5.
	FreqMul float64 `json:"freqMul"`
	// Plays is how many times it plays, -1 for ever. The first time starts at sample StartPosition, the others at
	// LoopStart; each ends at LoopEnd (0: the end of the file) but the last, which goes to the end of the file.
	Plays         int `json:"plays"`
	LoopStart     int `json:"loopStart"`
	LoopEnd       int `json:"loopEnd"`
	StartPosition int `json:"startPosition"`
	// Priority lets the sound cut one of a lower or equal priority; once it plays, it is kept from those of a lower one
	// if it has a channel (char.go:6471-6475).
	Priority int `json:"priority"`
	// StopOnGetHit and StopOnChangeState end it when its char is hit, or changes state.
	StopOnGetHit      bool `json:"stopOnGetHit"`
	StopOnChangeState bool `json:"stopOnChangeState"`
}

// MapValue is the named variable name (any case), 0 when unset.
func (c *Context) MapValue(name string) Value {
	return MapValueIn(c.Maps, name)
}

// SetMap stores v under name (any case).
func (c *Context) SetMap(name string, v Value) {
	if c.Maps == nil {
		c.Maps = make(map[string]Value)
	}
	SetMapIn(c.Maps, name, v)
}

// MapValueIn is the named variable name (any case) of a fighter's maps, 0 when unset: a decimal number always, so that
// map(x) / 2 of 3 is 1.5 (OC_ex_maparray, v1.0.0, bytecode.go:3412-3414).
func MapValueIn(maps map[string]Value, name string) Value {
	return floatValue(maps[strings.ToLower(name)].Float())
}

// SetMapIn stores v under name (any case) in a fighter's maps, as a float32 (mapSet, v1.0.0, char.go:9553-9563); nil
// maps are those of no fighter and keep nothing.
func SetMapIn(maps map[string]Value, name string, v Value) {
	if maps == nil {
		return
	}
	maps[strings.ToLower(name)] = floatValue(float64(float32(v.Float())))
}

// MatchInfo is what the triggers of every fighter read of the match itself.
type MatchInfo struct {
	// StageEdges are the left and right ends of where a fighter can go on the stage, in the common space, for
	// StageBackEdgeDist and StageFrontEdgeDist: the nearer of the stage's bound and of the farthest the screen's edge
	// goes, less its margin (v1.0.0, char.go:6155-6181).
	StageEdges [2]float64
	// StageTime is the ticks the stage has run, for StageTime.
	StageTime int
	// DecisiveRound tells for each side whether winning this round wins it the match, for DecisiveRound.
	DecisiveRound [2]bool
	// TimePlayed is the ticks of fight of the round, which TimeElapsed reads without a time limit, and TimeTotal those
	// of the match (v1.0.0, system.go:3200-3225).
	TimePlayed, TimeTotal int
	// Stage is what StageVar reads; nil gives empty texts and zeros.
	Stage *StageInfo
	// Background is the stage's moving background, run by the host; nil for a stage without any.
	Background Background
	// Zoom is the effect of the Zoom controller, for ZoomVar; nil for a host that runs none.
	Zoom *ZoomState
	// Shake is the shake of the screen, for EnvShakeVar; nil for a host that runs none.
	Shake *ShakeState
	// Host reads what the host of the match holds (HostReads); nil gives zeros and empty texts.
	Host HostReads
	// ChangeStage writes settings of the stage, those of one controller together. Stage and the bounds of the tick follow
	// at once. Nil changes nothing.
	ChangeStage func(changes []StageChange)
}

// StageChange is a setting of the stage under the name StageVar gives it, a list as shadow.color taking several
// numbers, lengths in the stage's space.
type StageChange struct {
	Name   string
	Values []float64
}

// RoundEnd is how the round ended, once decided (RoundState 3 and 4).
type RoundEnd struct {
	Decided bool
	// Winner is the winning side, unless Draw.
	Winner   match.Side
	Draw, KO bool
	// Perfect is true when the winning team's members all ended at full life
	// (checkPerfect, system.go:3555-3564), whoever reads WinPerfect.
	Perfect bool
	// Clutch is a win with little life left, Special and Hyper one by such an attack, for WinClutch,
	// WinSpecial and WinHyper (v1.0.0, char.go:6376-6382).
	Clutch, Special, Hyper bool
	MatchOver              bool
	// Wins are the rounds each side has won in the match, for RoundsWon.
	Wins [2]int
	// ConsecutiveWins are the matches each side has won in a row without losing a round.
	ConsecutiveWins [2]int
}

// TargetOp is a Target* controller that ran (TargetBind, TargetFacing,
// TargetState, TargetLifeAdd, TargetPowerAdd, TargetVelSet, TargetVelAdd,
// TargetDrop): Kind its type lower-cased, the rest its evaluated parameters.
type TargetOp struct {
	Kind           string
	X, Y           float64
	HasX, HasY     bool
	Value, Time    int
	Kill, Absolute bool
	// NoRedLife is a TargetLifeAdd with redlife = 0: it leaves the red life alone.
	NoRedLife bool
	// NoDizzy is a TargetLifeAdd with dizzy = 0: it leaves the dizzy points alone.
	NoDizzy bool
	// Score is TargetScoreAdd's value.
	Score float32
	// ID and Index choose the target among the fighter's (getTarget, char.go:8561-8586): the
	// ones its hit had that HitDef id, then the one at that index; -1 is any.
	ID, Index int
	// ExcludeID and KeepOne are TargetDrop's: it keeps the targets with that hit id (-1 drops
	// them all) and, with KeepOne, one of those at random (char.go:8790-8858).
	ExcludeID int
	KeepOne   bool
}

// HitOverride is a HitOverride slot: a hit of its attr sends the fighter to
// StateNo (its own state) instead of its get-hit state, or keeps it where it
// is with KeepState or a negative StateNo, for Time more ticks (-1 for ever,
// 0 unused). Without ForceGuard it makes a guarded hit a plain hit; with it
// every hit it catches is guarded. ForceAir puts the defender in the air
// before its get-hit state is chosen. GuardFlag (when HasGuardFlag) restricts
// the slot to hits whose guardflag shares one of its flags, GuardFlagNot (when
// HasGuardFlagNot) to hits sharing none of them (combat.GuardHigh and the
// others).
type HitOverride struct {
	Attr            int32
	StateNo         int
	Time            int
	KeepState       bool
	ForceGuard      bool
	ForceAir        bool
	HasGuardFlag    bool
	GuardFlag       int32
	HasGuardFlagNot bool
	GuardFlagNot    int32
}

// IsBound reports a fighter a bind holds now: a helper on its parent or root, or a fighter of a TargetBind or
// BindToTarget (bindToId and bindTime, v1.0.0, char.go:9942-9954).
func (c *Context) IsBound() bool {
	return c.Bind.Time != 0 || (c.GetHit.Bind.Held && c.GetHit.Bind.Time != 0)
}

// HelperBind is a BindToParent or BindToRoot holding a helper on its parent
// (or root, Root) at Pos (x toward the parent's facing, y down) for Time
// more ticks (-1 for ever, 0 unbound), facing the parent's way for a Facing
// of 1, away for -1.
type HelperBind struct {
	Root   bool
	Pos    [2]float64
	Facing int
	Time   int
}

// VarOp is a write to a variable: Target (var, fvar, sysvar, sysfvar)
// Index gets Value, or adds it with Add.
type VarOp struct {
	Target string
	Index  int
	Value  Value
	Add    bool
}

// BeforeHits is a fighter's part in a combo once every fighter of the tick has acted and before the hits of the tick are
// found, which is when Ikemen GO steps its lifebar (v1.0.0, system.go:2879-2889).
type BeforeHits struct {
	// ComboCount and ReceivedHits are the Context's of the same names.
	ComboCount, ReceivedHits int
	// InHitState is move type H.
	InHitState bool
}

// PauseRequest is a Pause or SuperPause that ran (bytecode.go pause.Run,
// superPause.Run, 10420-10560): its time (30 for a SuperPause), the move
// time the fighter keeps, and for a SuperPause the darkening, the power it
// adds, its effect animation (100 of the common fightfx unless anim, -1 for
// none) at pos, and whether the fighter is unhittable during it.
type PauseRequest struct {
	Set            bool
	Time, MoveTime int
	// EndCmdBufTime is endcmdbuftime: the last ticks of the pause in which
	// the commands of the fighters it holds are buffered through it.
	EndCmdBufTime      int
	Darken, Unhittable bool
	// Brightness is how bright the screen stays, 0 to 1: 0.5 with darken, 1 without, or the brightness parameter / 256
	// (superPause.Run, v1.0.0, bytecode.go:10473, 10493-10502).
	Brightness float64
	Anim       int
	AnimCommon bool
	Pos        [2]float64
	// P2DefMul multiplies the defence of an opponent being hit (Const
	// super.targetdefencemul unless a positive p2defmul is given).
	P2DefMul float64
	// By is the fighter that ran the SuperPause, which is not always the one that holds the request: its effect is its explod,
	// not the holder's (superPause.Run, v1.0.0, bytecode.go:10534-10550).
	By TargetRef
}

// AnimDefined reports whether animation no can be switched to: the invisible -2 always,
// otherwise one of the table of the character source names.
// A fighter built without animations has no table to check, as in the tests.
func (c *Context) AnimDefined(no int, source AnimSource) bool {
	if no == -2 {
		return true
	}
	table := c.Anims
	if source.Anim != 0 {
		table = c.characterOf(source).Anims
	}
	if len(table) == 0 {
		return true
	}
	_, ok := table[no]
	return ok
}

// ShownAnims is the table the current animation comes from (Ikemen GO's
// c.animPN, char.go:5583-5595): that of the character AnimSource names, else the
// fighter's own.
func (c *Context) ShownAnims() map[int]air.Animation {
	if c.AnimIsOwn() {
		return c.Anims
	}
	return c.AnimCharacter.Anims
}

// TeamStepKind is what a TagIn or TagOut asks of the team of a fighter.
type TeamStepKind int

const (
	// TeamStandby puts the fighter on standby (Value 1) or brings it in (0): setSCF and unsetSCF of SCF_standby.
	TeamStandby TeamStepKind = iota
	// TeamOrder swaps the place of the fighter in its team with the place Value, 0 for the first (changeTagOrder).
	TeamOrder
	// TeamLeader makes the member Value, 0 for the first, the leader of the team of the fighter (changeTagLeader).
	TeamLeader
	// TeamPartner is partnerTag(Value): the fighter gives the partner of the fighter on, nil for none.
	TeamPartner
)

// TeamStep is one step of a TagIn or TagOut on the team of a fighter.
type TeamStep struct {
	Kind  TeamStepKind
	Value int
}

// SlotOfID is the slot of the player with that id, for a redirectid; ok is
// false for none (playerID, system.go:1732-1749).
func (c *Context) SlotOfID(id int) (slot int, ok bool) {
	return slotOfID(id, c.presentSlots(), c.Team.Joined)
}

// SelfSlot is the slot of the fighter's player.
func (c *Context) SelfSlot() int { return c.selfSlot() }

// Camera is the match camera of a tick as Ikemen GO's sys.cam holds it (commit
// 54d4148a), for CameraPos, CameraZoom, ScreenPos and the FrontEdge, BackEdge,
// TopEdge and BottomEdge triggers. Its numbers are in the fighters' units, y
// down as Ikemen GO's. The zero value, a Zoom of 0, is a caller that gives
// none: the camera is centred halfway between the screen edges, not zoomed
// and not raised, with the ground 220 below the top of the screen.
// shortcut: the screen is 320 by 240, and the stage's background offset
// (sys.cam.Offset, a BGCtrl PosSet) is 0.
type Camera struct {
	// Pos is sys.cam.Pos: the centre's x and the height y, already times the
	// zoom (camera.go:229-236).
	Pos [2]float64
	// Zoom is sys.cam.Scale (camera.go:216).
	Zoom float64
	// GroundLevel is sys.cam.GroundLevel(): the screen row of the fighters'
	// ground with the camera at 0 (camera.go:336-338).
	GroundLevel float64
	// YCorrection is sys.cam.aspectcorrection plus zoomanchorcorrection, which
	// CameraPos Y adds to Pos[1] (bytecode.go:2539).
	YCorrection float64
}

// ScreenWidth and ScreenHeight are the screen's size in the fighters' units.
// shortcut: 320 by 240 (the 4:3 default of a 320 localcoord), as the
// ScreenWidth and ScreenHeight triggers.
const (
	ScreenWidth  = 320
	ScreenHeight = 240
)

// DefaultGroundLevel is the screen row of the ground of the camera a caller
// did not give: the screen's top is 220 above it.
const DefaultGroundLevel = 220

// OrDefault is the camera, or when the caller gave none the default one:
// halfway between the screen edges, not zoomed, not raised.
func (c Camera) OrDefault(screenLeft, screenRight float64) Camera {
	if c.Zoom > 0 {
		return c
	}
	return Camera{Pos: [2]float64{(screenLeft + screenRight) / 2}, Zoom: 1, GroundLevel: DefaultGroundLevel}
}

// Left is the camera's left edge, Ikemen GO's ScreenPos[0] (camera.go:233).
func (c Camera) Left() float64 { return c.Pos[0] - ScreenWidth/2/c.Zoom }

// GameWidth is the width the camera shows: the screen's over the scale.
func (c Camera) GameWidth() float64 { return ScreenWidth / c.Zoom }

// CountDown takes one off the counter of the controller at place i of the state, before its
// triggers are read, and reports whether it stops it: a persistent of N while its count lasts,
// one of 0 that has run for good (StateBlock.Run, v1.0.0, bytecode.go:4604-4611).
func (c *Context) CountDown(i int) (stopped bool) {
	if i < 64*len(c.Spent) && c.Spent[i/64]&(1<<(i%64)) != 0 {
		return true
	}
	for n, place := range c.PersistentPlaces {
		if place == 0 {
			return false
		}
		if int(place) == i+1 {
			c.Persistent[n]--
			return c.Persistent[n] > 0
		}
	}
	return false
}

// SetCounter starts the count of the controller at place i, of a persistent of n, which has just
// run: math.MaxInt32 is a persistent of 0.
// shortcut: past MaxPersistent counts in one state, or 256 places, the controller counts none.
func (c *Context) SetCounter(i int, n int32) {
	if n == math.MaxInt32 {
		if i < 64*len(c.Spent) {
			c.Spent[i/64] |= 1 << (i % 64)
		}
		return
	}
	for slot, place := range c.PersistentPlaces {
		if place == 0 && n == 1 {
			return
		}
		if place == 0 || int(place) == i+1 {
			c.PersistentPlaces[slot], c.Persistent[slot] = uint16(i+1), n
			return
		}
	}
}

// OwnerCharacter is what a fighter reads of the character whose states it runs: its constants, its mugenversion and
// whether it is an Ikemen GO one.
type OwnerCharacter struct {
	Consts       *Constants
	MugenVersion [2]int
	IkemenChar   bool
	// Cheats is its command list.
	Cheats []input.Cheat
}

// RunsIkemenStates reports that what runs now is of an Ikemen GO character (stWgi, v1.0.0,
// char.go:3679-3685): the owner of the state the fighter is in, the fighter itself out of it
// (InState).
func (c *Context) RunsIkemenStates() bool {
	if c.outOfState() {
		return c.IkemenChar
	}
	return c.StatesOwnerIsIkemen()
}

// StatesOwnerIsIkemen reports that the character whose states the fighter runs is an Ikemen GO one, in whatever
// phase it is asked (stOgi, v1.0.0, char.go:3669-3671), for what v1.0.0 reads in the turn of the fighter and the
// engine reads after it.
func (c *Context) StatesOwnerIsIkemen() bool {
	if c.InOpponentStates {
		return c.StateOwnerCharacter.IkemenChar
	}
	return c.IkemenChar
}

// ResetCounters zeroes the persistent counters, as entering a state does (v1.0.0, char.go:6643-6661).
func (c *Context) ResetCounters() {
	c.Persistent, c.PersistentPlaces = [MaxPersistent]int32{}, [MaxPersistent]uint16{}
	c.Spent, c.CountersCarried, c.HitStateChange = [4]uint64{}, false, 0
}

// Counters are the persistent counters of a state, as a fighter holds them.
type Counters struct {
	persistent [MaxPersistent]int32
	places     [MaxPersistent]uint16
	spent      [4]uint64
}

// TakeCounters returns the persistent counters as they stand.
func (c *Context) TakeCounters() Counters {
	return Counters{persistent: c.Persistent, places: c.PersistentPlaces, spent: c.Spent}
}

// PutCounters sets the persistent counters to those taken.
func (c *Context) PutCounters(counters Counters) {
	c.Persistent, c.PersistentPlaces, c.Spent = counters.persistent, counters.places, counters.spent
}

// ChangeCounters is what a change of state does to the persistent counters: it zeroes them, but
// in a hit pause when the states are a MUGEN character's, where they are carried into the new state
// (v1.0.0, char.go:6643-6663).
func (c *Context) ChangeCounters() {
	if c.HitPauseTime <= 0 || c.RunsIkemenStates() {
		c.ResetCounters()
		return
	}
	c.CountersCarried = true
}

// CarryCounter corrects the counter carried to place i of the state for the controller that is there, of
// this persistent, math.MaxInt32 for one of 0 (persistentChangeStateHitpauseCorrection, v1.0.0,
// char.go:6680-6702): one that still waited stops a persistent of 0 for good, and one of a persistent of 0
// that had run starts another persistent afresh.
func (c *Context) CarryCounter(i int, persistent int32) {
	if i >= 64*len(c.Spent) {
		return
	}
	word, bit := i/64, uint64(1)<<(i%64)
	if persistent == math.MaxInt32 {
		if c.count(i) > 1 {
			c.Spent[word] |= bit
		}
		return
	}
	if c.Spent[word]&bit != 0 {
		c.Spent[word] &^= bit
		c.SetCounter(i, persistent)
	}
}

// count is what is left of the count of the controller at place i, 0 without one.
func (c *Context) count(i int) int32 {
	for n, place := range c.PersistentPlaces {
		if int(place) == i+1 {
			return c.Persistent[n]
		}
	}
	return 0
}

// DropCounters zeroes the counters from place n on, those a state of n controllers has not.
func (c *Context) DropCounters(n int) {
	for i, place := range c.PersistentPlaces {
		if int(place) > n {
			c.Persistent[i] = 0
		}
	}
	for i := n; i < 64*len(c.Spent); i++ {
		c.Spent[i/64] &^= 1 << (i % 64)
	}
}

// CommandReads is what the Command trigger reads for a command name: the command is recognized in the list the
// trigger reads, or the computer gave it to the fighter and noaicheat is not asserted at this moment (Char.command,
// v1.0.0, char.go:5343-5376). Every player has a list of the commands of each player, stepped with its own keys
// (char.go:12524-12535, 13306-13312), and the trigger reads the one of a place of that list (OC_command,
// bytecode.go:2194-2212): the name is looked up in the list of the owner of the reader's states, and the command of
// that place is read in the list of the owner of the fighter's states, for a MUGEN reader; the fighter's own list
// for an Ikemen GO one and for `recovery`. The computer's index is a place of the list read as well.
func (c *Context) CommandReads(name string) bool {
	nameSlot, readSlot := c.commandSlots(name)
	return c.commandReadsIn(name, nameSlot, readSlot)
}

// SelfCommandReads is what the SelfCommand trigger reads: the name is looked up in the list of the owner of the code
// that reads it and the command is read in that same list, for an Ikemen GO reader and a MUGEN one, `recovery` too
// (OC_ex_selfcommand, v1.0.0, bytecode.go:3564-3572).
func (c *Context) SelfCommandReads(name string) bool {
	slot := c.reader().codeOwnerSlot()
	return c.commandReadsIn(name, slot, slot)
}

// codeOwnerSlot is the player whose state the fighter is running now (sys.workingState.playerNo, v1.0.0, char.go:15560):
// the owner of the states it runs while its current state runs, its own for a negative state or state +1 that it runs
// beside it.
func (c *Context) codeOwnerSlot() int {
	if c.InState {
		return c.ownerSlot()
	}
	return c.selfSlot()
}

// commandReadsIn reads a command name looked up in the list of the player in nameSlot, in the list of the player in readSlot.
func (c *Context) commandReadsIn(name string, nameSlot, readSlot int) bool {
	if nameSlot != readSlot {
		return c.commandReadsByPlace(name, nameSlot, readSlot)
	}
	if c.commandsOf(readSlot)[name] {
		return true
	}
	if !c.cheatGiven() {
		return false
	}
	read := c.commandNames(readSlot)
	place := c.CheatCommand - 1
	return place < len(read) && read[place].Name == name && (c.IsHelper || read[place].Player)
}

// commandReadsByPlace is CommandReads for a redirection between two different lists: the place of name in the list of
// the reader's owner is a place of the list of the fighter's owner, whose command is read (bytecode.go:2205-2211).
func (c *Context) commandReadsByPlace(name string, nameSlot, readSlot int) bool {
	place := indexOfCheat(c.reader().commandNames(nameSlot), name)
	read := c.commandNames(readSlot)
	if place < 0 || place >= len(read) {
		return false
	}
	if c.commandsOf(readSlot)[read[place].Name] {
		return true
	}
	return c.cheatGiven() && place == c.CheatCommand-1 && (c.IsHelper || read[place].Player)
}

// cheatGiven is that the computer gave the fighter a command and noaicheat is not asserted at this moment.
func (c *Context) cheatGiven() bool {
	return c.CheatCommand > 0 && c.AILevel > 0 && !c.Asserted.Has("noaicheat")
}

// commandSlots are the players whose lists the Command trigger looks the name up in, and reads the command of, as the
// fighter is read now.
func (c *Context) commandSlots(name string) (nameSlot, readSlot int) {
	if c.readerIsIkemen() || name == "recovery" {
		return c.selfSlot(), c.selfSlot()
	}
	return c.reader().ownerSlot(), c.ownerSlot()
}

// ownerSlot is the player whose states the fighter runs, and whose command list its states read.
func (c *Context) ownerSlot() int {
	if c.InOpponentStates {
		return c.StateOwner
	}
	return c.selfSlot()
}

// commandNames are the names of the command list of the player in slot, as the fighter has it: its own, that of
// the character whose states it runs, or that of the player itself, reached through the players it sees.
func (c *Context) commandNames(slot int) []input.Cheat {
	if c.InOpponentStates && slot == c.StateOwner {
		return c.StateOwnerCharacter.Cheats
	}
	if slot == c.selfSlot() {
		return c.Cheats
	}
	if other := c.playerAt(slot); other != nil && other.selfSlot() == slot {
		return other.Cheats
	}
	return c.Cheats
}

// commandsOf are the commands recognized in the list of the player in slot, the fighter's own or another's.
func (c *Context) commandsOf(slot int) map[string]bool {
	if slot == c.selfSlot() {
		return c.ActiveCommands
	}
	return c.OtherCommands[slot]
}

// indexOfCheat is the place of name in list, -1 when it has none.
func indexOfCheat(list []input.Cheat, name string) int {
	return slices.IndexFunc(list, func(c input.Cheat) bool { return c.Name == name })
}
