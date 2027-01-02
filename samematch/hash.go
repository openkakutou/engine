// Package samematch plays real characters through the engine and takes a
// digest of the whole match state after every tick, to tell that a change of
// the engine left every match the same, tick for tick (backlog item 110).
// The digest reads the state with reflection, so a field added to the
// runtime is hashed without anyone thinking of it; what is left out is the
// explicit list in skips, a reason each.
package samematch

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"unsafe"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// A skip is a field or a whole type the digest does not read.
type skip struct {
	// typ and field name the field of a struct; with no field, the type
	// itself is left out wherever it is met.
	typ    reflect.Type
	field  string
	reason string
	// unlessZero reads the field when it is not its zero value: a value nothing writes is no state, one that is written is.
	unlessZero bool
}

// commandProgressType is the matcher's per-command progress, an unexported
// type of package input reached through State.
var commandProgressType = func() reflect.Type {
	progress, _ := reflect.TypeOf(input.State{}).FieldByName("progress")
	return progress.Type.Elem()
}()

// skips is everything the digest leaves out. Each entry must still exist
// (the digest panics at start if a field was renamed or removed) and is
// counted when it applies, so a dead entry is told by the tests.
var skips = []skip{
	{typ: reflect.TypeOf(evaluator.Context{}), field: "ModifiedPowerMax", unlessZero: true, reason: "the power max a ModifyPlayer gave, read when it is set; unset it is 0, for every fighter whose power max is its character's or its team's"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "PowerMaxModified", unlessZero: true, reason: "whether a ModifyPlayer gave a power max, read when it is set; unset it is false, for every fighter that never had one"},
	{typ: reflect.TypeOf(engine.FighterProgram{}), reason: "a character's loaded program: states, animations and commands, never written during a match"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "P2", reason: "a link to the opponent, always nil in a match that is handed back"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "P2Backup", reason: "a link to the last P2 the fighter had, always nil in a match that is handed back"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "lastP2", reason: "the slot of the last P2 the player had, read where it has none (after the KO of its enemies, or a change of teamside): the fighter's turn toward it, whose facing is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "Parent", reason: "a link to a helper's parent, always nil in a match that is handed back"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "Root", reason: "a link to a helper's player, always nil in a match that is handed back"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "Helpers", reason: "a link to each helper of the player, always nil in a match that is handed back"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "Players", reason: "a link to each player of a team match, always nil in a match that is handed back"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "StateOwnerCharacter", reason: "the constants and versions of the character whose states the fighter runs, fixed by the program of StateOwner, which is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "TickStart", reason: "where the fighter stood when the tick began, read by the turn of the fighters toward it in the same tick: the position is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "HasTickStart", reason: "whether TickStart was given, which every tick does"},
	{typ: reflect.TypeOf(evaluator.Constants{}), reason: "a character's constants, read-only once loaded (Context.Consts)"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "PrevStateType", reason: "what the fighter was before its last change, read by its own trigger alone, which no match here uses; tested in previous_test.go"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "PrevMoveType", reason: "what the fighter was before its last change, read by its own trigger alone, which no match here uses; tested in previous_test.go"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "PrevAnim", reason: "what the fighter was before its last change, read by its own trigger alone, which no match here uses; tested in previous_test.go"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "KeepPrevMoveType", reason: "what the fighter was before its last change, read by its own trigger alone, which no match here uses; tested in previous_test.go"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "Anims", reason: "the animation table of the program, shared and read-only"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "OwnStates", reason: "the states of the program, shared and read-only"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "AnimCharacter", reason: "the animation table, constants and sprite file of the programs AnimSource names, shared and read-only; the slots it is fixed by are hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "LocalScl", reason: "the ratio of the state owner's constants, 0 for a fighter in its own states (every match here); what it changes, the positions and speeds, is read"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "ExplodSteps", reason: "the order the tick's Explod, ModifyExplod and RemoveExplod ran in, which the engine spends in the same tick and leaves nil; what it orders, the explods, is read"},
	{typ: reflect.TypeOf(engine.Projectile{}), field: "Scl", reason: "the ratio of its thrower's constants at the throw, which the thrower's program fixes; the place it moves is read"},
	{typ: reflect.TypeOf(engine.Projectile{}), field: "XScale", reason: "the thrower's size.xscale at the throw, which the thrower's program fixes; what it scales, the hits, is read"},
	{typ: reflect.TypeOf(engine.Projectile{}), field: "YScale", reason: "the thrower's size.yscale at the throw, which the thrower's program fixes; what it scales, the hits, is read"},
	{typ: reflect.TypeOf(engine.Projectile{}), field: "Scale", reason: "its projscale, times the thrower's size.xscale and size.yscale with size.proj.doscale, which the thrower's program fixes at the throw; the game draws with it, nothing reads it"},
	{typ: reflect.TypeOf(engine.Explod{}), field: "Scl", reason: "the ratio of its owner's constants at its making, which the owner's program fixes; the place it moves is read"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "MaxPowerMode", reason: "a match setting, off in every match here; what it changes, the power, is read"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "UndarkenedTime", reason: "what the darkening of a SuperPause leaves out, drawn with by the game, read by no controller or trigger"},
	{typ: reflect.TypeOf(evaluator.PauseRequest{}), field: "By", reason: "the fighter that ran a SuperPause for another, whose explod is its effect, spent in the tick it ran in; what it makes, the explod, is hashed"},
	{typ: reflect.TypeOf(evaluator.PauseRequest{}), field: "Brightness", reason: "what MatchState.SuperBrightness is set from"},
	{typ: reflect.TypeOf(match.MatchState{}), field: "SuperBrightness", reason: "how bright a SuperPause leaves the screen, drawn with by the game, read by no controller or trigger; that it darkens (SuperDarken) is read"},
	{typ: reflect.TypeOf(match.TeamState{}), field: "SuperBrightness", reason: "how bright a SuperPause leaves the screen, drawn with by the game, read by no controller or trigger; that it darkens (SuperDarken) is read"},
	{typ: reflect.TypeOf(evaluator.SoundEvent{}), field: "Mix", reason: "how a sound plays, heard from the game, read by no controller or trigger; its rules are tested in statemachine/sound_mix_test.go"},
	{typ: reflect.TypeOf(evaluator.SoundEvent{}), field: "From", reason: "which helper plays the sound, heard from the game, read by no controller or trigger"},
	{typ: reflect.TypeOf(evaluator.SoundEvent{}), field: "At", reason: "whose place the sound comes from, heard from the game, read by no controller or trigger"},
	{typ: reflect.TypeOf(evaluator.SoundEvent{}), field: "AtOther", reason: "whose place the sound comes from, heard from the game, read by no controller or trigger"},
	{typ: reflect.TypeOf(evaluator.SoundEvent{}), field: "X", reason: "where the sound comes from, heard from the game, read by no controller or trigger"},
	{typ: reflect.TypeOf(evaluator.ControllerEvent{}), field: "From", reason: "which helper stops or moves a sound, heard from the game, read by no controller or trigger"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "SoundCuts", reason: "why the char's flagged sounds end, heard from the game, read by no controller or trigger"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "Texts", reason: "the texts on the screen, drawn with by the game, read by the ModifyText and RemoveText alone: one that finds no text does not evaluate its parameters, so a text that lives too long shows here only by what these change (random, a variable)"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "leftTexts", reason: "the texts of destroyed helpers, drawn with by the game, read by no controller or trigger"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "leftColours", reason: "the colours of destroyed helpers, drawn with by the game, read by no controller or trigger"},
	{typ: reflect.TypeOf(engine.Helper{}), field: "shownPalFX", reason: "the helper's PalFX before its turn, which leftColours takes; drawn with by the game"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "holdsPlayersBack", reason: "what the helper reads of its player's keys, which are read, for its turn; what it decides, Context.Guarding, is read"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "koEchoTimer", reason: "the ticks since the KO, read for the echo of its sound alone; the sound it asks for is read"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "PalFX", reason: "drawn with by the game, read by no controller or trigger the engine runs (PalFX is a colour effect, LayerNo the layer its explods and projectiles start from, which Explod.LayerNo and Projectile.LayerNo carry)"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "PalRemaps", reason: "the palette remaps the game draws the fighter with (item 123), kept as palette numbers in the order asked and read by the DrawPal trigger alone, which no match here uses; a character that never remaps has nil, which the digest would still fold in"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "PalRemapOps", reason: "the RemapPal controllers of the tick, which the engine spends in the same tick (into PalRemaps) and leaves nil"},
	{typ: reflect.TypeOf(engine.Explod{}), field: "PalRemaps", reason: "the palette remaps the game draws the explod with (item 123), read by ExplodVar(drawpal) alone, which no match here uses"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "LayerNo", reason: "drawn with by the game, read by no controller or trigger the engine runs (PalFX is a colour effect, LayerNo the layer its explods and projectiles start from, which Explod.LayerNo and Projectile.LayerNo carry)"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "SharesPalFX", reason: "drawn with by the game, read by no controller or trigger the engine runs (PalFX is a colour effect, LayerNo the layer its explods and projectiles start from, which Explod.LayerNo and Projectile.LayerNo carry)"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "CommonAnims", reason: "the numbers of the common fightfx the program was given, which no match here gives (nil); what it decides, which F explods are made, is read"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "ClsnConsts", reason: "the constants whose size scales a helper's boxes, its player's, fixed when it is made; what they scale, the hits, is read"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "RootConsts", reason: "the constants of a helper's player, fixed when it is made and read only by ShadowOffsetScale, which the game draws with; nothing a controller or trigger reads"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "CheatCommand", reason: "the command the computer gave the fighter at its last command update, only for a fighter with an AILevel, which no match here sets; what it decides, the commands read, is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "ClsnOfMaker", reason: "whether a helper's boxes follow its player's size, fixed when it is made by its Helper controller; what it scales, the hits, is read"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "DustSpacing", reason: "the ticks since the last MakeDust, read by MakeDust alone; what it decides, the explods made, is read"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "DustX", reason: "where the ground dust last found the fighter, a copy of its position before the move; what it decides, the explods made, is read"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "BindPosAdd", reason: "what a PosSet or a PosAdd gave the offset of the bind that holds the fighter: zero but from that controller to the fighter's next move, which a pause or a hit pause puts off; it acts only through the place the bind gives the fighter, which is hashed in the tick the bind is made"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "GroundLevelOffset", reason: "the ground level a GroundLevelOffset gave, 0 but from that controller to the end of the turn of the fighter it was given to; what it changes, the place and the landing, is read in the same tick"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "CommandAsserts", reason: "the commands an AssertCommand asked to keep recognized, empty but from an AssertCommand to the next command step, which sets them in the lists; what they set is read at once in Context.ActiveCommands, and their time in the progress of the lists, which is hashed, from that step"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "LyingTouch", unlessZero: true, reason: "the mark a projectile left on its owner as it touched while the owner lay down, read when it is set; unset it is false, for every fighter whose projectiles never touched while it lay down"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "ClsnScaleKept", unlessZero: true, reason: "the scale of the boxes a TransformClsn left, read when it is set; unset it is 1 times 1, for every fighter that never wrote one"},
	{typ: reflect.TypeOf(combat.HitDefParams{}), field: "P2GetP1State", unlessZero: true, reason: "p2getp1state as a HitDef writes it, read when it is written; unwritten it is nil and follows p2stateno, for every HitDef that writes p2stateno alone or neither"},
	{typ: reflect.TypeOf(engine.Projectile{}), field: "StatesOf", unlessZero: true, reason: "the states a projectile was thrown from when they are not its thrower's, read when it is set; unset it is 0, for every projectile thrown from its thrower's own states"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "NoCommandList", reason: "a helper that has not finished its first action, true from its spawn to the next tick's command step: it is FighterRuntime.unborn's copy, which the helper's states and the commands it reads show"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "InputShift", reason: "the ShiftInput pairs a fighter wrote, spent by the next command step (nil but from a ShiftInput to then); what they move, the keys the commands read, is read in the commands of that step, which are hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "ClsnChanges", reason: "what a TransformClsn or an OverrideClsn gave the boxes this tick, the product of its scales, the angle and the overridden boxes, empty again when the next tick starts: what they change, the hits and the pushes, is read in the tick, and the scale that outlives them is ClsnScaleKept, which is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "CornerDist", reason: "the corner push of a tick, found before the fighter acts from the fighters it hit and spent in the same tick; what it moves, the position, is read"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "CornerMul", reason: "what the corner push is multiplied by after the tick, found with CornerDist and spent in the same tick; what it changes, the push of the next ticks, is read in the position"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "CornerVelOff", reason: "the distance a hit left to push the attacker back, which only moves its position when the fighter hit is at the screen's edge; what it moves, the position, is read"},
	{typ: reflect.TypeOf(evaluator.GetHit{}), field: "ByProjectile", reason: "whether a projectile hit, read only to find the fighters the corner push looks at; what it moves, the position, is read"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "FirstAttackBy", reason: "the fighter each side was given the first attack for, the same two in every fighter; read only through FirstAttack, which the triggers of Ikemen GO's data/functions.zss and data/action.zss read (item 124), which no match here loads, and what they decide, the LifebarAction events, is read"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "FirstAttack", reason: "read only by the triggers of Ikemen GO's data/functions.zss and data/action.zss (the lifebar's action messages, item 124), which no match here loads; what they decide, the LifebarAction events, is read"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "CounterHit", reason: "read only by the triggers of Ikemen GO's data/functions.zss and data/action.zss (the lifebar's action messages, item 124), which no match here loads; what they decide, the LifebarAction events, is read"},
	{typ: reflect.TypeOf(evaluator.TeamInfo{}), field: "Joined", reason: "the order the members of the Turns sides joined in, TeamState.Joined; no match here has a Turns side, so it is empty"},
	{typ: reflect.TypeOf(match.TeamState{}), field: "Joined", reason: "the order the members of the Turns sides joined in; no match here has a Turns side, so it is empty"},
	{typ: reflect.TypeOf(engine.TeamRunner{}), field: "joined", reason: "the order the members of the Turns sides joined in; no match here has a Turns side, so it is empty"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "RunOrder", reason: "the place in the tick's run order, read by the trigger RunOrder only; what decides it, the move types and the flags, is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "HitOverridden", reason: "read only by the triggers of Ikemen GO's data/functions.zss and data/action.zss (the lifebar's action messages, item 124), which no match here loads; what they decide, the LifebarAction events, is read"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "BeforeHits", reason: "a copy of three fields for the lifebar of the game, read by no controller or trigger"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "ComboCount", reason: "read only by the triggers of Ikemen GO's data/functions.zss and data/action.zss (the lifebar's action messages, item 124), which no match here loads; what they decide, the LifebarAction events, is read"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "ReceivedDamage", reason: "read only by the triggers of Ikemen GO's data/functions.zss and data/action.zss (the lifebar's action messages, item 124), which no match here loads; what they decide, the LifebarAction events, is read"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "ReceivedHits", reason: "read only by the triggers of Ikemen GO's data/functions.zss and data/action.zss (the lifebar's action messages, item 124), which no match here loads; what they decide, the LifebarAction events, is read"},
	{typ: reflect.TypeOf(evaluator.HitOverride{}), field: "ForceAir", reason: "a HitOverride slot's ForceAir (item 101), read only when a hit chooses the slot or the stance it lands in; what that decides, the state entered and the life taken, is hashed"},
	{typ: reflect.TypeOf(evaluator.HitOverride{}), field: "HasGuardFlag", reason: "a HitOverride slot's HasGuardFlag (item 101), read only when a hit chooses the slot or the stance it lands in; what that decides, the state entered and the life taken, is hashed"},
	{typ: reflect.TypeOf(evaluator.HitOverride{}), field: "GuardFlag", reason: "a HitOverride slot's GuardFlag (item 101), read only when a hit chooses the slot or the stance it lands in; what that decides, the state entered and the life taken, is hashed"},
	{typ: reflect.TypeOf(evaluator.HitOverride{}), field: "HasGuardFlagNot", reason: "a HitOverride slot's HasGuardFlagNot (item 101), read only when a hit chooses the slot or the stance it lands in; what that decides, the state entered and the life taken, is hashed"},
	{typ: reflect.TypeOf(evaluator.HitOverride{}), field: "GuardFlagNot", reason: "a HitOverride slot's GuardFlagNot (item 101), read only when a hit chooses the slot or the stance it lands in; what that decides, the state entered and the life taken, is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "Dialogue", reason: "the lines a Dialogue controller set (item 097), read only when round 1's intro reaches ctrl.time; the hold they cause is hashed in the clock's intro count"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "DialogueForce", reason: "the force of a Dialogue controller (item 097), which the engine does not act on; the lines it goes with are skipped above"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "Drawn", reason: "the animation a host draws the fighter with, read by the trigger ClsnOverlap and by DrawScl (the size of the picture drawn, which a hit pause keeps) only; the one it plays, Anim and AnimElapsed, is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "DialogueHideBars", reason: "the hidebars of a Dialogue controller (item 097), read by the game to hide the lifebars; the hold of the round is hashed in the clock's intro count"},
	{typ: reflect.TypeOf(round.Timings{}), field: "Dialogue", reason: "the motif's [Dialogue Info] (item 097), the nightly's own (nil) in every match here; what it decides, the round's hold, is hashed in the clock's intro count"},
	{typ: reflect.TypeOf(engine.RoundRunner{}), field: "dialogue", reason: "the character dialogue of round 1's start (item 097): its progress shows in the clock's hold, which is hashed"},
	{typ: reflect.TypeOf(engine.TeamRunner{}), field: "dialogue", reason: "the character dialogue of round 1's start (item 097): its progress shows in the clock's hold, which is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "SpriteRemaps", reason: "the sprites RemapSprite shows in place of others, drawn with by the game, read by no controller or trigger"},
	{typ: reflect.TypeOf(round.Clock{}), field: "dialogue", reason: "whether a character dialogue holds the round (item 097), set from the runner at the start of a tick; what it holds, the clock's intro count, is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "ExplodOwnPal", reason: "whether each of ExplodIDs has a palette of its own (item 122), read only by a ModifyExplod's palfx parameters; what they do to the explod is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "FrameChanged", reason: "that another fighter changed the animation after the fighter took its frame, set and read inside one tick by the hits; the animation it plays, Anim and AnimElapsed, is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "Shadow", reason: "how ModifyShadow changes the fighter's shadow for the tick (item 119), read by the host that draws it only"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "Reflection", reason: "how ModifyReflection changes the fighter's reflection for the tick (item 119), read by the host that draws it only"},
	{typ: reflect.TypeOf(engine.Explod{}), field: "bindID", reason: "the bindid as written, read by the trigger ExplodVar only; the fighter it names, bound, is hashed"},
	{typ: reflect.TypeOf(engine.Explod{}), field: "hasBindID", reason: "whether bindID was written, read by the trigger ExplodVar only"},
	{typ: reflect.TypeOf(engine.Explod{}), field: "Angle", reason: "the explod's angle, read by the host that draws it only"},
	{typ: reflect.TypeOf(engine.Explod{}), field: "Shadow", reason: "the explod's shadow color (item 119), read by the host that draws it only"},
	{typ: reflect.TypeOf(engine.Explod{}), field: "Reflection", reason: "the explod's reflection (item 119), read by the host that draws it only"},
	{typ: reflect.TypeOf(engine.Projectile{}), field: "Shadow", reason: "the projectile's projshadow (item 119), read by the host that draws it only"},
	{typ: reflect.TypeOf(engine.Projectile{}), field: "Reflection", reason: "the projectile's projreflection (item 119), read by the host that draws it only"},
	{typ: reflect.TypeOf(round.Clock{}), field: "skipRound", reason: "whether a fighter asserts skipRoundDisplay, set by the runner before each step; what it decides, when the fight starts, is hashed in the clock's intro"},
	{typ: reflect.TypeOf(round.Clock{}), field: "skipFight", reason: "whether a fighter asserts skipFightDisplay, as skipRound"},
	{typ: reflect.TypeOf(round.Clock{}), field: "leftFight", reason: "whether the last clock step took the round out of the fight, set by every step and read by the runner of the same tick for the round timer (item 099); what it counts, the timer, is hashed"},
	{typ: reflect.TypeOf(round.Timings{}), field: "OverForceWinTime", reason: "over.forcewintime (item 104), 0 (the default 900) in every match here; what it decides, when the clock leaves the wait for the fighters at rest, is hashed in the clock's own counters"},
	{typ: reflect.TypeOf(engine.RoundRunner{}), field: "roundTimer", reason: "the round's timer at its start (item 095), kept for the next round; the timer itself is hashed in the match state"},
	{typ: reflect.TypeOf(engine.RoundRunner{}), field: "timings", reason: "the round's timings (item 095), kept for the next round and the same as the clock's own, which is hashed"},
	{typ: reflect.TypeOf(engine.TickResult{}), field: "FightTime", reason: "whether the last tick counted as fight time (item 099), derived from the clock's step and the pause, which are hashed; read by the host that adds the time up"},
	{typ: reflect.TypeOf(engine.TeamTickResult{}), field: "FightTime", reason: "whether the last tick counted as fight time (item 099), as TickResult.FightTime"},
	{typ: reflect.TypeOf(engine.TickResult{}), field: "paused", reason: "whether a pause ran in the last tick, read by the next one for the round timer; the pause times it comes from and the timer it holds are hashed"},
	{typ: reflect.TypeOf(engine.TeamTickResult{}), field: "paused", reason: "whether a pause ran in the last tick, as TickResult.paused"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "Score", reason: "the match's points while a turn lasts (item 137), given back to the match state, which is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "ScoreBefore", reason: "a copy of the match state's, which is hashed (item 137)"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "UniqHitCount", reason: "a counter read only by a character's own triggers (item 102); what a character does with it is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "GuardCount", reason: "a counter read only by a character's own triggers (item 102); what a character does with it is hashed"},
	{typ: reflect.TypeOf(round.Clock{}), field: "inputsFree", reason: "whether the step after the poses has passed (item 102), derived from the clock's own posed flag, which is hashed; what it decides, whether the inputs are read, is hashed in the fighters"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "SpawnHelper", reason: "the function the engine sets for a fighter's turn to make its helpers at their Helper controllers, and clears at the turn's end (item 117); what it makes, the helpers, is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "ActOnTarget", reason: "the function the engine sets for a fighter's turn to act on its target at its Target* controllers, and clears at the turn's end (item 117); what it changes, the target, is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "SeeProjectile", reason: "the function the engine sets for a fighter's turn to read its projectiles (item 135), and clears at the turn's end; it changes nothing"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "noHitDef", reason: "the parameters of a fighter with no HitDef, worked out from its constants and version the first time a hit asks for them; which hits land is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "OtherCommands", reason: "the commands recognized in the lists of the other players, stepped with the fighter's keys and read only in the states of a MUGEN character that holds it; what they decide is hashed with the fighter's variables and states"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "OtherInputs", reason: "the progress of the lists of the other players, which Context.OtherCommands reads; what they decide is hashed with the fighter's variables and states"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "Cheats", reason: "the command list of the fighter's own program, which does not change in a match, set when the runtime is made; what it decides with CheatCommand, the commands read, is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "HelpersMade", reason: "a copy of MatchState.HelpersMade for LastPlayerID (item 135)"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "IkemenVersion", reason: "the program's own version, which does not change in a match, for the IkemenVersion trigger (item 135)"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "DisplayName", reason: "the program's own, which does not change in a match, for the DisplayName trigger (item 135)"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "AngleX", reason: "written by the x of the Angle controllers, which only the XAngle trigger reads (item 135)"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "AngleY", reason: "written by their y, which only the YAngle trigger reads (item 135)"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "NoteTarget", reason: "the function the engine sets for a fighter's turn to tell a target who holds it at a TargetAdd, and clears at the turn's end; what it changes, who the target is held by, is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "ActOnTeam", reason: "the function the engine sets for a fighter's turn to act on the team at its TagIn and TagOut controllers, and clears at the turn's end; what it changes, the team's standby, order and leader, is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "SidesChanged", reason: "the function the engine sets for a fighter's turn to choose its P2 again after a ModifyPlayer changed a teamside, and clears at the turn's end; what it sets, the P2 the fighter reads and turns to, shows in the fighter, which is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "SeeRemaps", reason: "the function the engine sets for a fighter's turn to read its palette remaps (item 135), and clears at the turn's end; it changes nothing"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "Sheet", reason: "the sprite file the host gives, shared and read-only; a match here has none"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "SeeExplod", reason: "the function the engine sets for a fighter's turn to read its explods (item 135), and clears at the turn's end; it changes nothing"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "Hooks", reason: "what SpawnHelper and ActOnTarget need (item 117), set for a turn and cleared after it"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "hooks", reason: "what the callbacks of the fighter's turn need (item 117): its fields are set again for each turn and hold nothing between ticks"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "HoverSlot", reason: "the slot that caught a hit this tick, set and cleared inside one tick (the hit phase to the next update); what it decides, the state the fighter enters, is hashed"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "hitMoveType", reason: "the fighter's move type as the tick's hits read it, set before them and read by them only"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "gotHitTick", reason: "CSF_gethit: a hit of this tick, reset at the next one before the fighter acts or before its hit detection (char.go:12350, 14966) and read by the explods of the same tick (removeongethit) and by a TargetDrop of the next in a hit pause; what it decides, the explods and the state of the target dropped, is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "NoRedLife", reason: "the red life being off, copied from the tick's configuration every tick (item 094); what it decides, the red life, is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "MatchInfo", reason: "the stage's edges and the match's times, copied from the tick's configuration every tick (item 135); what a character does with them is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "MoveHit", reason: "what MoveHitVar reads of the last hit (item 135); the hit itself, its power and its spark are hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "Defence", reason: "FinalDefence as the hits begin, for the triggers Defence and DefenceMul (item 135); what it comes from is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "SpecialFlags", reason: "the match state's while a turn lasts (item 135), given back to it"},
	{typ: reflect.TypeOf(match.MatchState{}), field: "SpecialFlags", reason: "the flags of the match, which the fighters' own flags hold too (item 135)"},
	{typ: reflect.TypeOf(match.TeamState{}), field: "SpecialFlags", reason: "the flags of the match, as MatchState.SpecialFlags"},
	{typ: reflect.TypeOf(engine.RoundRunner{}), field: "Fight", reason: "the ticks of fight, for the triggers TimeElapsed and TimeTotal (item 135); the timer is hashed"},
	{typ: reflect.TypeOf(engine.TeamRunner{}), field: "Fight", reason: "the ticks of fight, as RoundRunner.Fight"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "MatchNo", reason: "the match's number in its run, copied from the tick's configuration every tick and 0 here; what a character does with it is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "Ikemen100Bugs", reason: "whether v1.0.0's five bugs are played, copied from the tick's configuration every tick (item 130) and off here; what it decides, the hits and the guards, is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "PendingRedLife", reason: "the red life the hits of a tick take, spent with the damage in the same tick (item 094), as PendingHitDamage; the red life it moves is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "Stun", reason: "the dizziness, the broken guard and their points (item 125), which no match here turns on; the hit they remember for a tick is hashed as the state it gives"},
	{typ: reflect.TypeOf(evaluator.AttackMuls{}), field: "AttackMulDizzyPoints", reason: "what an AttackMulSet makes of the dizzy and guard points a hit takes (item 125), which no match here counts"},
	{typ: reflect.TypeOf(evaluator.AttackMuls{}), field: "AttackMulGuardPoints", reason: "what an AttackMulSet makes of the dizzy and guard points a hit takes (item 125), which no match here counts"},
	{typ: reflect.TypeOf(evaluator.AttackMuls{}), field: "HasAttackMulDizzyPoints", reason: "what an AttackMulSet makes of the dizzy and guard points a hit takes (item 125), which no match here counts"},
	{typ: reflect.TypeOf(evaluator.AttackMuls{}), field: "HasAttackMulGuardPoints", reason: "what an AttackMulSet makes of the dizzy and guard points a hit takes (item 125), which no match here counts"},
	{typ: reflect.TypeOf(evaluator.SoundEvent{}), field: "GoFx", reason: "a sound of the file of the GO prefix (item 125), which no character here asks for; read by the host that plays it only"},
	{typ: reflect.TypeOf(evaluator.GetHit{}), field: "AirVelocity", reason: "the air.velocity of the last hit, read only by a character's own triggers (item 125); what a character does with it is hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "InputTimes", reason: "how long the keys have been held, for InputTime (item 125), a copy of the input state's counters, which are hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "BGPalFX", reason: "the match state's while a turn lasts (item 125), given back to it"},
	{typ: reflect.TypeOf(match.MatchState{}), field: "BGPalFX", reason: "the last BGPalFX, read only by PalFXVar(bg.time) (item 125); what a character does with it is hashed"},
	{typ: reflect.TypeOf(match.TeamState{}), field: "BGPalFX", reason: "the last BGPalFX, as MatchState.BGPalFX"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "RoundNoDamage", reason: "the round's no damage window, copied from the clock every tick; what it holds back, the life, is read"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "OverKO", reason: "the fighter has reached state 5150, which only decides when the round clock goes on to RoundState 4; what it moves, the clock, is hashed"},
	{typ: reflect.TypeOf(engine.Helper{}), field: "keys", reason: "the keys the computer's jamming gave a keyctrl helper's command list this tick, set and spent in the same tick; no match here has a computer, what they decide, the helper's commands, is read"},
	{typ: reflect.TypeOf(engine.Helper{}), field: "shifted", reason: "the keys a keyctrl helper's commands were updated with this tick, its ShiftInput applied, written again at each tick's command step before anyone acts; what they decide, its commands and its guard, is hashed"},
	{typ: reflect.TypeOf(engine.Helper{}), field: "jammed", reason: "whether the computer's jamming gave a keyctrl helper keys this tick, set and spent in the same tick: always false between ticks"},
	{typ: reflect.TypeOf(match.TeamState{}), field: "PauseEndCmdBufTime", reason: "the last ticks of a Pause in which the held fighters' commands are buffered through it, set by the controller and read only while a pause runs; what it decides, the commands, is hashed"},
	{typ: reflect.TypeOf(match.TeamState{}), field: "SuperEndCmdBufTime", reason: "the last ticks of a SuperPause in which the held fighters' commands are buffered through it, set by the controller and read only while a pause runs; what it decides, the commands, is hashed"},
	{typ: reflect.TypeOf(match.MatchState{}), field: "PauseEndCmdBufTime", reason: "the last ticks of a Pause in which the held fighters' commands are buffered through it, set by the controller and read only while a pause runs; what it decides, the commands, is hashed"},
	{typ: reflect.TypeOf(match.MatchState{}), field: "SuperEndCmdBufTime", reason: "the last ticks of a SuperPause in which the held fighters' commands are buffered through it, set by the controller and read only while a pause runs; what it decides, the commands, is hashed"},
	{typ: reflect.TypeOf(evaluator.PauseRequest{}), field: "EndCmdBufTime", reason: "the endcmdbuftime of the pause a controller asked for this tick, spent in the same tick into the match state's (skipped with its reason); the commands it decides are hashed"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "P2Slot", reason: "the slot of the enemy P2 reads, set by the engine each tick from the match state (the enemy's fields are hashed); read only to tell whether what a Target* controller did reaches P2"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "JamAI", reason: "asks for the computer's button jamming, set by a consumer for a fighter with an AILevel, which no match here has; what it decides, the keys, is read"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "AIJam", reason: "the counters of the computer's button jamming, unused by a fighter without an AILevel; what they decide, the keys, is read"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "hitTmp", reason: "Ikemen GO's hittmp, set as the hits of a tick begin and read by them only"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "ReversedHelpers", reason: "the helpers a ReversalDef has reversed, read only to reverse none twice; what it decides, the hits, is hashed"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "tradeLost", reason: "a throw that lost its draw in the tick, set and read by its hits only"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "hitBefore", reason: "HitDefHits as the hits of a tick begin, read by them only; HitDefHits itself is hashed"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "helpersHitBefore", reason: "how many helpers the HitDef had hit as the hits of a tick begin, read by them only"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "hitActive", reason: "a move type other than I as the hits of a tick begin, read by them only; the move type itself is hashed"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "fellBefore", reason: "the fall flag as the hits of a tick begin, read by them only; the flag itself is hashed"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "acts", reason: "whether the fighter acted in the tick, set as its hits begin and read by them only"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "changing", reason: "whether the fighter is on its way to another state, set as the hits of a tick begin and read by them only; the pending change is hashed"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "basicKeys", reason: "the directions of the keys the fighter's basic actions read, set again by the commands' update at the start of each tick, whose actions, their state, are hashed"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "keysIgnored", reason: "whether a helper's keys do nothing this tick, set again by the commands' update at the start of each tick, whose keys, their commands, are hashed"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "inputStepped", reason: "set when a tick begins and consumed by the fighter's turn: always false between ticks"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "heldByPause", reason: "whether a pause holds the fighter this tick, set as its turn comes from the pause and its move time, which are hashed"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "animStep", reason: "set while a tick runs, consumed by stepAnimations before it ends: always false between ticks"},
	{typ: reflect.TypeOf(engine.Explod{}), field: "OwnPal", reason: "what the game draws the explod with (its colours and layer); nothing in the simulation reads it"},
	{typ: reflect.TypeOf(engine.Explod{}), field: "PalFX", reason: "what the game draws the explod with (its colours and layer); nothing in the simulation reads it"},
	{typ: reflect.TypeOf(engine.Explod{}), field: "RemapPal", reason: "what the game draws the explod with (its colours and layer); nothing in the simulation reads it"},
	{typ: reflect.TypeOf(engine.Explod{}), field: "PalFXOwner", reason: "what the game draws the explod with (its colours and layer); nothing in the simulation reads it"},
	{typ: reflect.TypeOf(engine.Explod{}), field: "LayerNo", reason: "what the game draws the explod with (its colours and layer); nothing in the simulation reads it"},
	{typ: reflect.TypeOf(engine.Explod{}), field: "Under", reason: "what the game draws the explod with (its colours and layer); nothing in the simulation reads it"},
	{typ: reflect.TypeOf(engine.Projectile{}), field: "Angle", reason: "how far the game turns the projectile's sprite (item 134); nothing in the simulation reads it"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "ProjectileOps", reason: "the Projectile and ModifyProjectile controllers of the turn under way (item 134), spent and left nil as it ends; what they do, the projectiles, is hashed"},
	{typ: reflect.TypeOf(engine.Projectile{}), field: "SprPriority", reason: "the order the game draws the projectile in; nothing in the simulation reads it"},
	{typ: reflect.TypeOf(engine.Projectile{}), field: "LayerNo", reason: "the order the game draws the projectile in; nothing in the simulation reads it"},
	{typ: reflect.TypeOf(engine.Helper{}), field: "OwnPal", reason: "which colours the game draws the helper with; nothing in the simulation reads it"},
	{typ: reflect.TypeOf(engine.Helper{}), field: "RemapPal", reason: "which colours the game draws the helper with; nothing in the simulation reads it"},
	{typ: reflect.TypeOf(engine.Helper{}), field: "PalFXOwner", reason: "which colours the game draws the helper with; nothing in the simulation reads it"},
	{typ: reflect.TypeOf(engine.Explod{}), field: "movedBefore", reason: "Moved as the tick's update found it, read by a ModifyExplod of the same tick only"},
	{typ: reflect.TypeOf(engine.Explod{}), field: "bindBefore", reason: "BindTime as the tick's update found it, read by a ModifyExplod of the same tick only"},
	{typ: reflect.TypeOf(engine.Explod{}), field: "HoldsInHitPause", reason: "the explod's ignorehitpause (item 128), fixed by its controller; what it holds, the explod's time and place, is hashed"},
	{typ: reflect.TypeOf(evaluator.RoundEnd{}), field: "ConsecutiveWins", reason: "the matches won in a row, read by the trigger ConsecutiveWins only; what a character does with it is hashed"},
	{typ: reflect.TypeOf(round.Progress{}), field: "BestOf", reason: "the rounds the match is played to, which the runners do not read"},
	{typ: reflect.TypeOf(round.Progress{}), field: "RoundsPlayed", reason: "the rounds before this one, which the state says too (MatchState.Round)"},
	{typ: reflect.TypeOf(round.Progress{}), field: "Draws", reason: "the draws of the match, counted between the rounds; the wins and the members they decide are hashed"},
	{typ: reflect.TypeOf(round.Progress{}), field: "MaxDraws", reason: "the draws the match allows, the default in every match here; the wins and the members they decide are hashed"},
	{typ: reflect.TypeOf(engine.RoundRunner{}), field: "ConsecutiveWins", reason: "the matches won in a row, read by the trigger ConsecutiveWins only; what a character does with it is hashed"},
	{typ: reflect.TypeOf(engine.RoundRunner{}), field: "winCounted", reason: "the matches won in a row, read by the trigger ConsecutiveWins only; what a character does with it is hashed"},
	{typ: reflect.TypeOf(engine.TeamRunner{}), field: "ConsecutiveWins", reason: "the matches won in a row, read by the trigger ConsecutiveWins only; what a character does with it is hashed"},
	{typ: reflect.TypeOf(engine.TeamRunner{}), field: "winCounted", reason: "the matches won in a row, read by the trigger ConsecutiveWins only; what a character does with it is hashed"},
	{typ: reflect.TypeOf(engine.RoundRunner{}), field: "ClutchThreshold", reason: "the lifebar's clutch.threshold (item 128), the default in every match here"},
	{typ: reflect.TypeOf(engine.RoundRunner{}), field: "record", reason: "what the decisions of the round leave for the triggers Win, WinKO, WinPerfect, WinClutch, WinSpecial, WinHyper and Lose: the last decision (the round's, hashed, but for one that no longer holds), the kind of each side's win, from the lives and the targets, which are hashed, and the players knocked out; what a character does with them is hashed"},
	{typ: reflect.TypeOf(engine.TeamRunner{}), field: "ClutchThreshold", reason: "the lifebar's clutch.threshold (item 128), the default in every match here"},
	{typ: reflect.TypeOf(engine.TeamRunner{}), field: "record", reason: "what the decisions of the round leave for the triggers Win, WinKO, WinPerfect, WinClutch, WinSpecial, WinHyper and Lose: the last decision (the round's, hashed, but for one that no longer holds), the kind of each side's win, from the lives and the targets, which are hashed, and the players knocked out; what a character does with them is hashed"},
	{typ: reflect.TypeOf(evaluator.RoundEnd{}), field: "Clutch", reason: "the kind of the win of the decided round (item 128), read by the triggers WinClutch, WinSpecial and WinHyper; what a character does with it is hashed"},
	{typ: reflect.TypeOf(evaluator.RoundEnd{}), field: "Special", reason: "the kind of the win of the decided round (item 128), read by the triggers WinClutch, WinSpecial and WinHyper; what a character does with it is hashed"},
	{typ: reflect.TypeOf(evaluator.RoundEnd{}), field: "Hyper", reason: "the kind of the win of the decided round (item 128), read by the triggers WinClutch, WinSpecial and WinHyper; what a character does with it is hashed"},
	{typ: reflect.TypeOf(engine.Explod{}), field: "aged", reason: "set on an explod whose Time counts this tick's update and cleared by the next tick's; it only decides how a ModifyExplod of the tick reads its relative times"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "departedCuts", reason: "the SoundCuts of the helpers destroyed this tick, as the field SoundCuts"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "departed", reason: "the helpers destroyed this tick whose explods the engine makes before the tick ends, left nil by it; what they make is read"},
	{typ: reflect.TypeOf(cns.Controller{}), field: "TriggerLines", reason: "the lines of the file its Triggers were read from, never written during a match"},
	{typ: reflect.TypeOf(engine.TickResult{}), field: "State", reason: "the runner's own State, already read"},
	{typ: reflect.TypeOf(engine.TickResult{}), field: "Fighters", reason: "the runner's own Runtimes, already read"},
	{typ: reflect.TypeOf(engine.TickResult{}), field: "Projectiles", reason: "the runtimes' own slices, already read"},
	{typ: reflect.TypeOf(engine.TickResult{}), field: "Helpers", reason: "the runtimes' own slices, already read"},
	{typ: reflect.TypeOf(engine.TickResult{}), field: "Explods", reason: "the runtimes' own slices, already read"},
	{typ: reflect.TypeOf(engine.TeamTickResult{}), field: "State", reason: "the team match's own State, already read"},
	{typ: reflect.TypeOf(engine.TickResult{}), field: "IntrosSkipped", reason: "read by the game only; what the skip does to the fighters is read"},
	{typ: reflect.TypeOf(engine.TeamTickResult{}), field: "IntrosSkipped", reason: "read by the game only; what the skip does to the fighters is read"},
	{typ: reflect.TypeOf(engine.RoundRunner{}), field: "EndsMatch", reason: "a function the caller sets, not state"},
	{typ: reflect.TypeOf(engine.RoundRunner{}), field: "starts", reason: "the fighters' round-start states the caller gave, kept to send them back when the intros are skipped, never written during a match"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "AskedSounds", reason: "the sounds of the tick, nil at its start; those of the tick are read in its result"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "TurnSounds", reason: "the sounds of the turn under way, nil once it ends; those of the tick are read in its result"},
	{typ: reflect.TypeOf(evaluator.EnvShake{}), field: "PhaseWritten", reason: "whether the phase of a fall.envshake was written, which only tells the FallEnvShake controller to choose 0 or 90 from the frequency when it runs (item 159); what it decides, the phase of the EnvShake event, is hashed"},
	{typ: reflect.TypeOf(engine.Projectile{}), field: "hitParams", reason: "its HitDef as its hits read it: worked out once at the throw from the HitDef parameters, the version of the states that threw it, the constants, the localscl and the Ikemen100Bugs setting of its thrower (fixed by its program and the match settings), then changed by each ModifyProjectile, so that it cannot be deduced from the HitDef map after one (tested in projectile_hitdef_test.go); hashing it moves the digests of the matches with projectiles (4 of 19); what it decides, the life, the power, the states and the get-hit variables of its hits, is read"},
	{typ: reflect.TypeOf(engine.Projectile{}), field: "Written", reason: "what ProjVar alone reads of a projectile, which no match here uses; tested in projectile_seen_test.go"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "MadeWith", reason: "the parameters of the Helper that made it, fixed from then on and read by HelperVar and HelperName alone, which no match here uses; tested in helpervar_test.go"},
	{typ: reflect.TypeOf(evaluator.Context{}), field: "PlayerType", reason: "a helper's helpertype, fixed by the controller that makes it; what it decides, the states it runs and where it stands, is hashed"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "shownFrom", reason: "where the movement of the tick started, read by the camera of the same tick only"},
	{typ: reflect.TypeOf(engine.FighterRuntime{}), field: "movedAlone", reason: "whether shownFrom is set, read by the camera of the same tick only"},
	{typ: reflect.TypeOf(engine.Projectile{}), field: "ThrownFacing", reason: "its thrower's facing at the throw; the way it decides, the velocity once removed, is hashed"},
	{typ: reflect.TypeOf(engine.Projectile{}), field: "AttackMuls", reason: "its thrower's attack multipliers at the throw; what they decide, the life its hits take, is hashed"},
	{typ: reflect.TypeOf(round.Pacer{}), field: "begun", reason: "that the slow motion has begun in the round, read by Start alone to leave a slow motion that was held as it was; it is true from the KO on in every match here, and what it decides, the ticks left and the frames, is hashed"},
	{typ: reflect.TypeOf(round.Pacer{}), field: "held", reason: "that the round is back in the fight after a decision, which no match here takes back (it is false all along); what it stops, the frames of the slow motion, is hashed"},
	{typ: reflect.TypeOf(round.Pacer{}), field: "tickedAt", reason: "when the last tick began in the frame time, read for how much of it each frame shows; the frame time itself is hashed"},
	{typ: reflect.TypeOf(input.State{}), field: "compiled", reason: "the character's commands resolved once, never written during a match"},
	{typ: reflect.TypeOf(input.State{}), field: "blanks", reason: "the commands without keys an AssertCommand keeps recognized, and the ticks left: nil but from such an AssertCommand to the end of its buffer time; the commands the fighter reads (Context.ActiveCommands) say it while it lasts, and its end"},
	{typ: reflect.TypeOf(input.State{}), field: "buffered", reason: "whether some command is recognized, which the commands the fighter reads (Context.ActiveCommands) say"},
	{typ: reflect.TypeOf(input.State{}), field: "file", reason: "which commands those are"},
	{typ: commandProgressType, field: "bufferLeft", reason: "the ticks a command completed stays recognized, counted down each tick but those of the hit pause; what it changes, the commands the fighter reads (Context.ActiveCommands), is read"},
	{typ: reflect.TypeOf(round.Timings{}), field: "OverHitTime", reason: "over.hittime, 0 (the code's default) in every match here; what it decides, the life of the fighters after the round is decided, is read"},
	{typ: reflect.TypeOf(round.Clock{}), field: "shutter", reason: "the intro skip's shutter, started by a button during the intros; what it changes, the clock and the fighters' states, is read"},
	{typ: reflect.TypeOf(round.Clock{}), field: "skipCall", reason: "the intro skip's signal, set and used within one tick; what it changes is read"},
	{typ: reflect.TypeOf(engine.TeamRunner{}), field: "starts", reason: "the members' round-start states the caller gave, kept to send them back as the intros end or are skipped, never written during a match"},
	{typ: reflect.TypeOf(engine.TeamRunner{}), field: "EndsMatch", reason: "a function the caller sets, not state"},
}

// orderless are the slices whose order is not part of the state: the
// controller events build their parameters from a map, so two runs of the
// same match list them in two orders, and everything reads them by name
// (ControllerEvent.Param). They are hashed as sets.
var orderless = map[reflect.Type]string{
	reflect.TypeOf([]evaluator.EventParam(nil)): "built from a map by statemachine.controllerEvent, read by name only",
}

// consumerOnlyParams are the event parameters the engine adds for the game to
// draw with, which no state reads: the hash leaves them out.
var consumerOnlyParams = map[string]string{
	"sparkscale":   "a HitSpark's sparkscale, fixed by the HitDef that landed",
	"randomoffset": "a GameMakeAnim's draw of its random, which the seed (hashed) decides",
}

type fieldKey struct {
	typ   reflect.Type
	field string
}

var (
	typeSkips  = map[reflect.Type]*skipUse{}
	fieldSkips = map[fieldKey]*skipUse{}
)

type skipUse struct {
	skip skip
	used bool
}

func init() {
	for _, s := range skips {
		use := &skipUse{skip: s}
		if s.field == "" {
			typeSkips[s.typ] = use
			continue
		}
		if _, ok := s.typ.FieldByName(s.field); !ok {
			panic(fmt.Sprintf("samematch: %v has no field %s: update the skip list", s.typ, s.field))
		}
		fieldSkips[fieldKey{s.typ, s.field}] = use
	}
}

// UnusedSkips lists the skip entries no digest has needed yet.
func UnusedSkips() []string {
	var out []string
	for _, u := range typeSkips {
		if !u.used {
			out = append(out, u.skip.typ.String())
		}
	}
	for _, u := range fieldSkips {
		if !u.used {
			out = append(out, u.skip.typ.String()+"."+u.skip.field)
		}
	}
	sort.Strings(out)
	return out
}

// Hasher folds a value into a 64-bit digest, walking every field it reaches.
// The mixing is its own (a multiply and a fold per word) rather than a hash
// from the standard library: a tick folds hundreds of thousands of words.
type Hasher struct {
	h     uint64
	stack map[uintptr]bool
	memo  map[sliceKey]uint64
}

type sliceKey struct {
	ptr uintptr
	n   int
	typ reflect.Type
}

const mixPrime = 0x9E3779B97F4A7C15

func newHasher(stack map[uintptr]bool, memo map[sliceKey]uint64) *Hasher {
	return &Hasher{h: 0xcbf29ce484222325, stack: stack, memo: memo}
}

// Digest is a 32-bit digest of everything root points to. It panics on a
// value it cannot read (a function, a channel, an unsafe pointer) that is not
// in the skip list: a state of that kind must be looked at, not ignored.
func Digest(root any) uint32 {
	z := newHasher(map[uintptr]bool{}, map[sliceKey]uint64{})
	z.walk(reflect.ValueOf(root))
	return uint32(z.h >> 32)
}

func (z *Hasher) u(v uint64) {
	z.h = (z.h ^ v) * mixPrime
	z.h ^= z.h >> 29
}

func (z *Hasher) walk(v reflect.Value) {
	switch v.Kind() {
	case reflect.Bool:
		if v.Bool() {
			z.u(1)
		} else {
			z.u(0)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		z.u(uint64(v.Int()))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		z.u(v.Uint())
	case reflect.Float32, reflect.Float64:
		z.u(math.Float64bits(v.Float()))
	case reflect.String:
		str := v.String()
		z.u(uint64(len(str)))
		for i := 0; i < len(str); i++ {
			z.u(uint64(str[i]))
		}
	case reflect.Slice:
		z.slice(v)
	case reflect.Array:
		if v.CanAddr() && plain(v.Type().Elem()) && v.Len() > 0 {
			z.words(v.Addr().UnsafePointer(), v.Len()*int(v.Type().Elem().Size()))
			return
		}
		for i := 0; i < v.Len(); i++ {
			z.walk(v.Index(i))
		}
	case reflect.Map:
		z.mapValue(v)
	case reflect.Pointer:
		z.pointer(v)
	case reflect.Interface:
		if v.IsNil() {
			z.u(0xfeed)
			return
		}
		name := v.Elem().Type().String()
		for i := 0; i < len(name); i++ {
			z.u(uint64(name[i]))
		}
		z.walk(v.Elem())
	case reflect.Struct:
		z.structValue(v)
	default:
		panic(fmt.Sprintf("samematch: cannot read a %v (%v): add it to the skip list with a reason, or give it a state", v.Kind(), v.Type()))
	}
}

// plan is what the digest reads of a struct type: the indices of its fields
// that are not skipped, nil when the whole type is.
type plan struct {
	fields []int
	whole  *skipUse
	skips  []*skipUse
	// whenSet are the fields of a skip that is lifted for a value that is not zero.
	whenSet []int
}

var plans = map[reflect.Type]*plan{}

func planOf(t reflect.Type) *plan {
	if p, ok := plans[t]; ok {
		return p
	}
	p := &plan{whole: typeSkips[t]}
	for i := 0; i < t.NumField(); i++ {
		if use, ok := fieldSkips[fieldKey{t, t.Field(i).Name}]; ok {
			if use.skip.unlessZero {
				p.whenSet = append(p.whenSet, i)
			}
			p.skips = append(p.skips, use)
			continue
		}
		p.fields = append(p.fields, i)
	}
	plans[t] = p
	return p
}

func (z *Hasher) structValue(v reflect.Value) {
	p := planOf(v.Type())
	if p.whole != nil {
		p.whole.used = true
		return
	}
	for _, use := range p.skips {
		use.used = true
	}
	for _, i := range p.whenSet {
		if !v.Field(i).IsZero() {
			z.walk(v.Field(i))
		}
	}
	for _, i := range p.fields {
		z.walk(v.Field(i))
	}
}

func (z *Hasher) pointer(v reflect.Value) {
	if v.IsNil() {
		z.u(0xbeef)
		return
	}
	p := v.Pointer()
	if z.stack[p] {
		z.u(0xc1c)
		return
	}
	z.stack[p] = true
	z.walk(v.Elem())
	delete(z.stack, p)
}

func (z *Hasher) slice(v reflect.Value) {
	if v.IsNil() {
		z.u(0xdead)
		return
	}
	if _, ok := orderless[v.Type()]; ok {
		z.set(v)
		return
	}
	z.u(uint64(v.Len()))
	if v.Len() == 0 {
		return
	}
	if plain(v.Type().Elem()) {
		z.words(v.UnsafePointer(), v.Len()*int(v.Type().Elem().Size()))
		return
	}
	// A slice shared by many fighters is hashed once.
	key := sliceKey{v.Pointer(), v.Len(), v.Type()}
	if sum, ok := z.memo[key]; ok {
		z.u(sum)
		return
	}
	sub := newHasher(z.stack, z.memo)
	for i := 0; i < v.Len(); i++ {
		sub.walk(v.Index(i))
	}
	z.memo[key] = sub.h
	z.u(sub.h)
}

// plain is a type made of numbers and booleans only, with no padding between
// its elements: its memory is its value, read in words.
func plain(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	}
	return false
}

// words folds n bytes of memory at p, the whole words first.
func (z *Hasher) words(p unsafe.Pointer, n int) {
	whole := n / 8
	for _, w := range unsafe.Slice((*uint64)(p), whole) {
		z.u(w)
	}
	if rest := n - whole*8; rest > 0 {
		var tail uint64
		for i, b := range unsafe.Slice((*byte)(unsafe.Add(p, whole*8)), rest) {
			tail |= uint64(b) << (8 * i)
		}
		z.u(tail)
	}
}

// set hashes the elements of v in the order of their own digests.
func (z *Hasher) set(v reflect.Value) {
	sums := make([]uint64, 0, v.Len())
	for i := 0; i < v.Len(); i++ {
		if param, ok := v.Index(i).Interface().(evaluator.EventParam); ok && consumerOnlyParams[param.Name] != "" {
			continue
		}
		sub := newHasher(z.stack, z.memo)
		sub.walk(v.Index(i))
		sums = append(sums, sub.h)
	}
	sort.Slice(sums, func(i, j int) bool { return sums[i] < sums[j] })
	z.u(uint64(len(sums)))
	for _, s := range sums {
		z.u(s)
	}
}

// fighterMaps is the type of a fighter's Maps, made with it and empty until the first MapSet: empty, they are read as
// no map at all.
var fighterMaps = reflect.TypeFor[map[string]evaluator.Value]()

func (z *Hasher) mapValue(v reflect.Value) {
	noMap := v.IsNil() || (v.Type() == fighterMaps && v.Len() == 0)
	if noMap {
		z.u(0xdeaf)
		return
	}
	type entry struct {
		key   uint64
		value reflect.Value
	}
	entries := make([]entry, 0, v.Len())
	it := v.MapRange()
	for it.Next() {
		sub := newHasher(z.stack, z.memo)
		sub.walk(it.Key())
		entries = append(entries, entry{sub.h, it.Value()})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].key < entries[j].key })
	z.u(uint64(len(entries)))
	for _, e := range entries {
		z.u(e.key)
		z.walk(e.value)
	}
}
