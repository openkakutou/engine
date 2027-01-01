package engine

import (
	"fmt"
	"slices"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// helperMax is Ikemen GO's default HelperMax (defaultConfig.ini), the most
// helpers a player can have (char.go:7172-7178).
const helperMax = evaluator.HelperMax

// Helper is one of a player's helpers (Ikemen GO helper chars): a fighter
// running the player's own states with its own runtime, made by a Helper
// controller and gone on DestroySelf or the round's end.
type Helper struct {
	FighterRuntime
	// Serial tells the player's helpers apart for life; Parent is the
	// spawner's serial, 0 for the player.
	Serial, Parent int
	// Frame is the helper's animation frame this tick, its hit boxes.
	Frame air.Frame
	// OwnPal is the helper's ownpal: with it, its Context.PalFX is its own and
	// RemapPal (-1, 0 for none) its palette remap; without it the helper is
	// drawn with, and its PalFX controllers leave, the PalFX of the fighter
	// PalFXOwner names: 0 for the player, else the Serial of the helper that
	// has it (helperInit, char.go:7221-7230).
	OwnPal     bool
	RemapPal   [2]int
	PalFXOwner int
	// shownPalFX is its PalFX before its turn: what a helper destroyed in the tick was last shown with.
	shownPalFX evaluator.PalFX

	// keys are the keys the computer's jamming gave this helper's own command
	// list this tick (jamHelpers), when jammed says it was asked.
	keys   input.TickInput
	jammed bool
	// Born tells when it was made, which orders it among the chars of its priority.
	Born int
}

// helperTick is what a player's helpers did this tick, merged into the
// player's own report.
type helperTick struct {
	warnings []string
}

// actor is a char of the run order: a player (serial 0) or one of its helpers.
type actor struct {
	slot, serial int
}

// helperRunPriority is the priority a helper has in the run order
// (getPriority, char.go:14012-14040): runfirst 100, runlast -100, attacking 5,
// idle 2, others 1.
func helperRunPriority(ctx *evaluator.Context) int {
	if ctx.Asserted != (evaluator.AssertFlags{}) {
		first, last := ctx.Asserted.Has("runfirst"), ctx.Asserted.Has("runlast")
		if first && !last {
			return 100
		}
		if last && !first {
			return -100
		}
	}
	switch ctx.MoveType {
	case 'A':
		return 5
	case 'I':
		return 2
	}
	return 1
}

// runOrderOf is the run order of the tick, decided before anyone acts: every live
// player and the helpers they have, by priority, then by creation (the players by
// slot, the helpers by when they were made, which is Ikemen GO's char id). The players run
// the ones asserting runfirst, then the attacking ones, the idle ones, the others (updateRunOrder,
// char.go:14012-14063), a tie going to the lower player id.
func runOrderOf(dst []actor, runtimes *[match.MaxPlayers]FighterRuntime, live []int, joined evaluator.JoinOrder) []actor {
	type entry struct {
		actor
		priority, born int
	}
	var buf [24]entry
	entries := buf[:0]
	for _, i := range live {
		id := 0
		for j := 0; j < match.MaxPlayers; j++ {
			if evaluator.IDBefore(joined, j, i) {
				id++
			}
		}
		entries = append(entries, entry{actor{i, 0}, runPriority(&runtimes[i].Context), id})
		for h := range runtimes[i].Helpers {
			helper := &runtimes[i].Helpers[h]
			entries = append(entries, entry{actor{i, helper.Serial}, helperRunPriority(&helper.Context), helper.Born})
		}
	}
	slices.SortFunc(entries, func(a, b entry) int {
		if a.priority != b.priority {
			return b.priority - a.priority
		}
		return a.born - b.born
	})
	for _, e := range entries {
		dst = append(dst, e.actor)
	}
	return dst
}

// backHeld is whether the keys the helper guards with hold back: its own with keyctrl, else those of its player; none
// before its first action, which has no commands yet (c.cmd, v1.0.0, char.go:11960-11969, 12524-12536).
func (h *Helper) backHeld(player *FighterRuntime) bool {
	if h.unborn {
		return false
	}
	if h.Context.KeyCtrl[0] {
		return h.Input.BackHeld()
	}
	return player.Input.BackHeld()
}

// tickHelper runs one helper of player slot, as Ikemen GO's charList.action runs
// a char (char.go:7214-7247 actionPrepare, 14076-14090). A destroyed helper does
// not act. The helper sees the opponent as it stands now.
// shortcut: a keyctrl helper
// matches the player's commands with its own buffer, from its spawn.
func tickHelper(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, live []int, slot, serial int, programs *[match.MaxPlayers]FighterProgram, in input.TickInput, cfg TickConfig, screen [2]float64, round int, seed *int32, out *helperTick) error {
	rt, prog := &runtimes[slot], programs[slot]
	h := findHelper(rt.Helpers, serial)
	if h == nil || h.Context.Destroyed {
		return nil
	}
	p2 := p2SlotAt(state, runtimes, slot, h.Context.Side, distanceX(runtimes, rt, h), h.Context.Facing)
	// A helper new this tick is read before it runs, one held by a pause
	// does not run: both see the tick's screen and camera.
	h.Context.ScreenLeft, h.Context.ScreenRight, h.Context.Camera = screen[0], screen[1], cfg.Camera
	h.Context.HomeSide, h.Context.MatchNo = cfg.HomeSide, cfg.MatchNo
	h.Context.MatchInfo = cfg.MatchInfo
	h.Context.Ikemen100Bugs = cfg.Ikemen100Bugs
	h.shownPalFX = h.Context.PalFX
	// A helper without move time stands frozen through a pause, once it has acted.
	h.heldByPause = !h.unborn && pausedFor(state, h.SuperMoveTime, h.PauseMoveTime)
	backHeld := h.backHeld(rt)
	h.holdsPlayersBack = backHeld && !h.Context.KeyCtrl[0]
	h.unborn = false
	if h.heldByPause {
		settleInPause(&h.FighterRuntime)
		h.Context.Guarding = canGuardNow(&h.Context, backHeld)
		h.Context.MoveHit.Power = 0
		holdInside(&h.FighterRuntime, cfg.limits(), cfg.Screen)
		return nil
	}
	h.Context.Team = rt.Context.Team
	h.Context.RoundStart = rt.Context.RoundStart
	h.Context.RoundState, h.Context.RoundEnd = rt.Context.RoundState, rt.Context.RoundEnd
	h.Context.RoundTimer, h.Context.RoundTimerMax = rt.Context.RoundTimer, rt.Context.RoundTimerMax
	h.Context.PauseTime, h.Context.SuperTime = rt.Context.PauseTime, rt.Context.SuperTime
	// A helper with keyctrl reads the player's input, so its commands are
	// the player's (char.go:5672); the others read none.
	var helperIn input.TickInput
	if h.Context.ActiveCommands != nil {
		helperIn = in
	}
	h.inputStepped = true // its commands were updated before anyone acted (stepHelperCommands)
	if rt.JamAI && rt.Context.AILevel > 0 {
		helperIn = h.keys
		if !h.jammed {
			helperIn = input.TickInput{}
		}
		h.jammed = false
	}
	if h.keysIgnored {
		helperIn = input.TickInput{}
	}
	h.Context.P2, h.Context.P2Slot = contextAt(state, runtimes, p2), p2
	h.Context.Players = playersSeenBy(state, p2)
	prepareCornerPush(&h.Context, runtimes, live, slot, h.Serial, state.SuperTime > 0, screen)
	rt.hooks.forTurn(state, runtimes, programs, slot, &h.Context)
	h.Context.Score, h.Context.ScoreBefore = state.Score, state.ScoreBefore
	h.Context.BGPalFX, h.Context.SpecialFlags = state.BGPalFX, state.SpecialFlags
	inHitPause := h.HitPause > 0
	res, err := tickFighter(fighterPrograms{own: prog, opp: programs[opponentProgramSlot(&h.Context, p2, rt.lastP2)], all: programs}, &h.FighterRuntime, helperIn, cfg.Tick, screen, cfg.Camera, round, *seed)
	if err != nil {
		return fmt.Errorf("helper %d: %w", h.Context.HelperID, err)
	}
	*seed = h.Context.RandSeed
	state.Score = h.Context.Score
	state.BGPalFX, state.SpecialFlags = h.Context.BGPalFX, h.Context.SpecialFlags
	takeHitDamage(&h.Context)
	// Given at the end of the turn, a pause or not (actionRun, v1.0.0, char.go:12166-12169).
	h.Context.MoveHit.Power = 0
	spendMoveTime(state, &h.FighterRuntime, inHitPause)
	h.Context.DustSpacing++
	h.Frame = res.Frame
	rt.hooks.endTurn(&h.Context)
	forgetHitsReceived(&h.FighterRuntime)
	settleInterPos(&h.FighterRuntime, res)
	holdInside(&h.FighterRuntime, cfg.limits(), cfg.Screen)
	updateBinding(runtimes, &h.FighterRuntime, slot, h.Serial)
	armHitDef(&h.FighterRuntime, res, slot)
	out.warnings = append(out.warnings, res.Warnings...)
	handOnEvents(rt, h.Context.Events)
	if len(h.Context.ProjectileOps) > 0 {
		spawnProjectiles(&h.Context, rt, runtimes)
	}
	return nil
}

// dropDestroyedHelpers takes the helpers that ran DestroySelf off the player's list once
// everyone has acted (Char.update's pruning, char.go:14099-14110). It adds to pausing those of
// them that asked for a pause in the tick, which starts without them (setPauseTime writes
// it as the controller runs, char.go:9384-9410), and those that ran the SuperPause of another fighter, listed in makers:
// the effect of the pause is their explod (pauseMakers). The links of those left are set again, in a list of their own: the
// ones that departed keep the list they had.
func dropDestroyedHelpers(rt *FighterRuntime, slot int, pausing []departedHelper, makers []evaluator.TargetRef) []departedHelper {
	before := len(rt.Helpers)
	kept := rt.Helpers[:0]
	rt.departedAsserted = evaluator.AssertFlags{}
	rt.departedCuts = nil
	forgetUnusedColours(rt)
	for _, h := range rt.Helpers {
		if !h.Context.Destroyed {
			kept = append(kept, h)
			continue
		}
		for i := range rt.departedAsserted {
			rt.departedAsserted[i] |= h.Context.Asserted[i]
		}
		if h.OwnPal { // its RemapPal of this tick is not applied yet: kept whatever it holds
			rt.leftColours = append(slices.Clone(rt.leftColours), heldColours{h.Serial, h.shownPalFX, h.Context.PalRemaps})
		}
		if h.Context.SoundCuts != (evaluator.SoundCuts{}) {
			rt.departedCuts = append(rt.departedCuts, helperSoundCuts{h.Serial, h.Context.SoundCuts})
		}
		rt.leftTexts = append(slices.Clone(rt.leftTexts), h.Context.Texts...)
		if len(h.Context.ExplodSteps) > 0 {
			rt.departed = append(rt.departed, h)
		}
		if h.Context.Pause.Set || h.Context.SuperPause.Set || slices.Contains(makers, h.Context.Ref()) {
			left := h.FighterRuntime // a copy of its own: h would go to the heap for every helper
			pausing = append(pausing, departedHelper{actor: actor{slot: slot, serial: h.Serial}, rt: &left})
		}
	}
	rt.Helpers = kept
	if len(kept) != before {
		linkHelpers(rt, nil)
	}
	return pausing
}

// heldColours are the PalFX the helper with that serial was last shown with, before the turn it was
// destroyed in, and its remaps.
type heldColours struct {
	serial int
	palFX  evaluator.PalFX
	remaps evaluator.PalRemaps
}

// forgetUnusedColours drops the colours left by destroyed helpers that nothing alive is drawn with.
func forgetUnusedColours(rt *FighterRuntime) {
	if len(rt.leftColours) == 0 {
		return
	}
	rt.leftColours = slices.DeleteFunc(slices.Clone(rt.leftColours), func(c heldColours) bool {
		ofExplod := slices.ContainsFunc(rt.Explods, func(e Explod) bool { return !e.OwnPal && e.PalFXOwner == c.serial })
		ofHelper := slices.ContainsFunc(rt.Helpers, func(h Helper) bool { return !h.OwnPal && h.PalFXOwner == c.serial })
		return !ofExplod && !ofHelper
	})
}

// HeldColours are the PalFX and the remaps an explod or helper without ownpal is drawn with, holder
// being its PalFXOwner: the player's (0) or its helper's. Those of a destroyed helper stay as they
// were last shown: they step no more, but what it made goes on pointing to them (getPalfx, actionFinish,
// v1.0.0, char.go:9255-9271, 12192-12200; match kage-shadows, ticks 600 to 618).
func (rt *FighterRuntime) HeldColours(holder int) (evaluator.PalFX, evaluator.PalRemaps) {
	if holder == 0 {
		return rt.Context.PalFX, rt.Context.PalRemaps
	}
	if h := findHelper(rt.Helpers, holder); h != nil {
		return h.Context.PalFX, h.Context.PalRemaps
	}
	for _, c := range rt.leftColours {
		if c.serial == holder {
			return c.palFX, c.remaps
		}
	}
	return evaluator.PalFX{}, nil
}

type helperSoundCuts struct {
	serial int
	cuts   evaluator.SoundCuts
}

// EachSoundCuts calls do with why sounds of the player (serial 0) and of each of its helpers end this tick, those
// destroyed in it included.
func (rt *FighterRuntime) EachSoundCuts(do func(serial int, cuts evaluator.SoundCuts)) {
	do(0, rt.Context.SoundCuts)
	for i := range rt.Helpers {
		do(rt.Helpers[i].Serial, rt.Helpers[i].Context.SoundCuts)
	}
	for _, gone := range rt.departedCuts {
		do(gone.serial, gone.cuts)
	}
}

// departedHelper is a helper destroyed in the tick, as it left.
type departedHelper struct {
	actor
	rt *FighterRuntime
}

// turnHooks is what the callbacks of a fighter's turn need: to make its helpers
// at their Helper controllers, the fighter, its program, and the batch of what it made; to act on its targets at its
// Target* controllers, the targets. One lives with each player and is set again
// for each turn, so a turn that does neither allocates nothing.
type turnHooks struct {
	slot int
	// born is the creation counter of the match, advanced by each helper the turn makes; first is its value as the turn began.
	born, first int
	rt          *FighterRuntime // the player: the helpers it makes are the batch's, not its own
	// programs are those of the match: a controller acts for the fighter that runs it, whichever player it is of.
	programs *[match.MaxPlayers]FighterProgram
	started  bool
	b        helperBatch
	// others are the batches the turn made for the players that are not its own, one for each.
	others []otherBatch
	// chosen is a scratch list of the targets a controller acts on.
	chosen []chosenTarget
	// actors is how many act in the tick, before those the turn makes.
	actors int
	// seen are the explods SeeExplod last read in the turn.
	seen seenExplods
	// thrown are the projectiles SeeProjectile last read in the turn.
	thrown seenProjectiles
	// state and players are those of the match, while the turn lasts.
	state   *match.TeamState
	players *[match.MaxPlayers]FighterRuntime
}

// otherBatch is the helpers a turn made for the player of slot.
type otherBatch struct {
	slot int
	b    helperBatch
}

// helperBatch holds what a player's turn (and its helpers') made in the tick,
// until the player's helper list takes it: the helpers, the list
// NumHelper and helper(id) read from the first Helper controller on, the
// warnings and the serial counter.
type helperBatch struct {
	helpers []Helper
	// links is the player's helpers and those of the batch, as the spawner reads them. The batch grows by
	// append, which moves its Contexts: link sets it, and the links of the batch, again after each helper.
	links      []*evaluator.Context
	warnings   []string
	nextHelper int
	// made is how many helpers the round has made before the next one of the batch.
	made int
	// runOrder is the place in the tick of the helper being made.
	runOrder int
}

// forTurn readies the hooks of the player slot for a turn of one of its fighters, the player or a helper, and gives them
// to ctx.
func (m *turnHooks) forTurn(state *match.TeamState, players *[match.MaxPlayers]FighterRuntime, programs *[match.MaxPlayers]FighterProgram, slot int, ctx *evaluator.Context) {
	m.born, m.first = state.HelpersMade, state.HelpersMade
	ctx.HelpersMade = state.HelpersMade
	m.state, m.players = state, players
	m.seen.isRead, m.thrown.isRead = false, false
	m.rt, m.slot, m.programs, m.started = &players[slot], slot, programs, false
	ctx.SpawnHelper, ctx.ActOnTarget, ctx.NoteTarget, ctx.ActOnTeam, ctx.ArmHitDef, ctx.Hooks = spawnFromTurn, actOnTarget, noteTarget, actOnTeam, armGivenHitDef, m
	ctx.SeeExplod, ctx.SeeProjectile, ctx.SeeRemaps, ctx.SidesChanged = seeExplod, seeProjectile, seeRemaps, chooseP2Again
}

// endTurn takes the hooks back from ctx, whose turn is over.
func (m *turnHooks) endTurn(ctx *evaluator.Context) {
	m.state, m.players = nil, nil
	m.chosen = m.chosen[:0]
	ctx.SpawnHelper, ctx.ActOnTarget, ctx.NoteTarget, ctx.ActOnTeam, ctx.ArmHitDef, ctx.SeeExplod, ctx.SeeProjectile, ctx.SeeRemaps, ctx.SidesChanged, ctx.Hooks = nil, nil, nil, nil, nil, nil, nil, nil, nil, nil
}

// armGivenHitDef is Context.ArmHitDef: the HitDef of the fighter on is the one given, as armHitDef keeps one its states
// ran, the fighter on being a player or a helper, whether it has acted or not.
func armGivenHitDef(runner, on *evaluator.Context, hitDef cns.Controller) {
	m := runner.Hooks.(*turnHooks)
	rt := m.targetOf(on.Ref())
	if rt == nil {
		return
	}
	rt.hitDefHelpers, rt.parsedHitDef = nil, nil
	rt.HitDef, rt.HitDefHits = hitDef, 0
	if hitDef.Type == "" {
		return
	}
	rt.HitDefSide, rt.hitDefOwner = hitDefSide(hitDef, on), rt.stateOwner(on.SelfSlot())
}

// spawnFromTurn is Context.SpawnHelper: the helper of the Helper controller
// spawner just ran, made at once.
func spawnFromTurn(runner, on *evaluator.Context, s evaluator.HelperSpawn) {
	m := runner.Hooks.(*turnHooks)
	slot := on.SelfSlot()
	b := m.batchOf(slot)
	made := len(b.helpers)
	b.made = m.born
	b.runOrder = m.actors + m.born - m.first + 1
	spawnHelper(&m.players[slot], b, runner, on, on.HelperSerial, m.programs[slot], s)
	if len(b.helpers) > made {
		b.helpers[made].Born = firstHelperBorn + m.born
		m.born++
		runner.HelpersMade = m.born
	}
	on.Helpers = b.links
}

// batchOf is the batch of what the turn makes for the player of slot, begun when it is the first.
func (m *turnHooks) batchOf(slot int) *helperBatch {
	if slot == m.slot {
		if !m.started {
			m.started = true
			m.b = helperBatch{nextHelper: m.rt.NextHelper}
			m.b.link(m.rt)
		}
		return &m.b
	}
	for i := range m.others {
		if m.others[i].slot == slot {
			return &m.others[i].b
		}
	}
	rt := &m.players[slot]
	m.others = append(m.others, otherBatch{slot: slot, b: helperBatch{nextHelper: rt.NextHelper}})
	other := &m.others[len(m.others)-1].b
	other.link(rt)
	return other
}

// sortByCreation puts the helpers in the order they were made, which is the order they act in.
func sortByCreation(made []actor, runtimes *[match.MaxPlayers]FighterRuntime) {
	born := func(a actor) int { return findHelper(runtimes[a.slot].Helpers, a.serial).Born }
	slices.SortStableFunc(made, func(a, b actor) int { return born(a) - born(b) })
}

// takeOthers moves the helpers the turn made for the other players into their lists, and returns the actors they are, the
// warnings added to those of the turn.
func (m *turnHooks) takeOthers(runtimes *[match.MaxPlayers]FighterRuntime, actors []actor, warnings *[]string) []actor {
	for i := range m.others {
		rt := &runtimes[m.others[i].slot]
		before := len(rt.Helpers)
		*warnings = append(*warnings, m.others[i].b.takeBatch(rt)...)
		for _, h := range rt.Helpers[before:] {
			actors = append(actors, actor{slot: m.others[i].slot, serial: h.Serial})
		}
	}
	m.others = m.others[:0]
	return actors
}

// firstHelperBorn is the order of the first helper: after the players (their
// ids go from 0 to 3).
const firstHelperBorn = match.MaxPlayers

// take moves what the turn made into rt's helpers and returns its warnings; it
// is nothing when no helper was made.
func (m *turnHooks) take(rt *FighterRuntime) []string {
	if !m.started {
		return nil
	}
	m.started = false
	return m.b.takeBatch(rt)
}

// takeBatch moves what the batch made into rt's helpers, and returns its
// warnings.
func (b *helperBatch) takeBatch(rt *FighterRuntime) []string {
	rt.Helpers = append(rt.Helpers, b.helpers...)
	rt.NextHelper = b.nextHelper
	linkHelpers(rt, nil)
	warnings := b.warnings
	b.helpers, b.warnings = nil, nil
	return warnings
}

// spawnHelpers turns spawner's Helper controllers noted in NewHelpers into the
// player's helpers, as spawnHelper does for each.
func spawnHelpers(rt *FighterRuntime, spawner *evaluator.Context, serial int, prog FighterProgram, warnings []string, seed *int32) []string {
	b := &helperBatch{nextHelper: rt.NextHelper}
	b.link(rt)
	spawner.RandSeed = *seed
	for _, s := range spawner.NewHelpers {
		spawnHelper(rt, b, spawner, spawner, serial, prog, s)
	}
	*seed = spawner.RandSeed
	spawner.NewHelpers = nil
	return append(warnings, b.takeBatch(rt)...)
}

// spawnHelper makes the helper of one Helper controller of spawner (newHelper,
// helperInit, char.go:7156-7247): in its state stateno at pos from postype (p1,
// or p2 the opponent; others are read as p1), facing its way or, with a negative
// facing, away; life and life max those of the match (the player's life max,
// char.go:7200). Past helperMax, or into a state the character lacks, it warns and
// makes none. Its header draws Random from spawner's seed, which the draws leave
// advanced.
// shortcut: a missing state is not entered empty as Ikemen GO does.
func spawnHelper(rt *FighterRuntime, b *helperBatch, runner, spawner *evaluator.Context, serial int, prog FighterProgram, s evaluator.HelperSpawn) {
	if len(rt.Helpers)+len(b.helpers) >= helperMax {
		b.warnings = append(b.warnings, fmt.Sprintf("Reached limit of %d helpers. Helper creation skipped", helperMax))
		return
	}
	if !prog.hasState(s.StateNo) {
		b.warnings = append(b.warnings, fmt.Sprintf("helper %d: state %d not found, helper creation skipped", s.ID, s.StateNo))
		return
	}
	// The helper is written in the spawner's current space (char.go:7197-7198); a
	// p2 origin is in the opponent's (char.go:7262).
	pos, facing := spawnPlace(s.PosType, s.Pos, s.From, s.FromFacing, s.P2From, s.ScreenLeft, s.ScreenRight, spawner.Scl(), false)
	pos = pos.Float32()
	if s.Facing < 0 {
		facing = 1 - facing
	}
	life := spawner.LifeMax
	if life <= 0 {
		life = rt.Context.Consts.Lookup("data.life").Int()
	}
	if life <= 0 {
		life = rt.Context.Health
	}
	fighter := match.FighterState{Side: spawner.Side, Position: pos, Facing: facing, Health: life, StateNo: s.StateNo}
	// All it is and all it sees is set before it enters its first state: the
	// header reads it (changeStateEx at the end of helperInit, char.go:7237).
	hrt, err := prog.newRuntime(fighter, func(ctx *evaluator.Context) {
		ctx.LocalScl = spawner.LocalScl
		if len(s.Size) > 0 {
			ctx.Consts = ctx.Consts.WithSize(s.Size)
		}
		ctx.IsHelper, ctx.HelperID, ctx.KeyCtrl = true, s.ID, s.KeyCtrl
		ctx.PlayerType, ctx.MadeWith = s.PlayerType, s.Params
		ctx.MadeWith.Name = s.Name
		if s.Name == "" {
			ctx.MadeWith.Name = spawner.OwnName() + "'s helper" // v1.0.0, char.go:6886
		}
		ctx.ScreenBound, ctx.MoveCamera = s.PlayerType, [2]bool{s.PlayerType, s.PlayerType}
		ctx.HelperSerial = b.nextHelper + 1
		ctx.MadeOrder, ctx.RunOrder = b.made+1, b.runOrder
		ctx.LifeMax = spawner.LifeMax
		ctx.TakeStunMaxes(spawner)
		ctx.AILevel = rt.Context.AILevel
		ctx.IkemenChar, ctx.MugenVersion, ctx.IkemenVersion = rt.Context.IkemenChar, rt.Context.MugenVersion, rt.Context.IkemenVersion
		ctx.SharesPalFX = !s.OwnPal
		if !s.OwnClsnScale {
			ctx.ClsnOfMaker, ctx.ClsnConsts = true, rt.Context.Consts
		}
		ctx.Root, ctx.Parent = &rt.Context, spawner
		ctx.P2, ctx.P2Slot = spawner.P2, spawner.P2Slot
		ctx.Team, ctx.Players = rt.Context.Team, rt.Context.Players
		ctx.ScreenLeft, ctx.ScreenRight, ctx.Camera = runner.ScreenLeft, runner.ScreenRight, runner.Camera
		ctx.Round, ctx.RoundStart, ctx.RoundState, ctx.GameTime = runner.Round, runner.RoundStart, runner.RoundState, runner.GameTime
		ctx.RandSeed = runner.RandSeed
		ctx.Score, ctx.ScoreBefore = runner.Score, runner.ScoreBefore
		ctx.BGPalFX, ctx.SpecialFlags = runner.BGPalFX, runner.SpecialFlags
		ctx.CountsDizzyPoints, ctx.CountsGuardPoints = spawner.CountsDizzyPoints, spawner.CountsGuardPoints
	})
	if err != nil {
		b.warnings = append(b.warnings, fmt.Sprintf("helper %d: %v", s.ID, err))
		return
	}
	runner.RandSeed = hrt.Context.RandSeed
	runner.Score = hrt.Context.Score
	runner.BGPalFX, runner.SpecialFlags = hrt.Context.BGPalFX, hrt.Context.SpecialFlags
	hrt.PauseMoveTime, hrt.SuperMoveTime = s.PauseMoveTime, s.SuperMoveTime
	// Prepared as the others are before anyone acts, once, as it is made (helperInit ends with actionPrepare, v1.0.0,
	// char.go:6948): a helper of helpertype = player pushes in the tick it is made. What another fighter sets on it before
	// its first turn stays.
	hrt.startOver()
	b.nextHelper++
	holder := b.nextHelper
	if s.OwnPal {
		// A copy of its maker's table, its remappal forced (helperInit,
		// char.go:7221-7227).
		maker := makerRemaps(rt, palFXHolder(rt, serial))
		for _, op := range spawner.PalRemapOps[:min(s.RemapsBefore, len(spawner.PalRemapOps))] {
			if op.Target < 0 {
				maker = maker.AfterRemapPal(op.Source, op.Dest)
			}
		}
		hrt.Context.PalRemaps = maker.AfterForce(s.RemapPal)
	} else {
		holder = palFXHolder(rt, serial)
		hrt.Context.UndarkenedTime = spawner.UndarkenedTime
	}
	b.helpers = append(b.helpers, Helper{FighterRuntime: hrt, Serial: b.nextHelper, Parent: serial,
		OwnPal: s.OwnPal, RemapPal: s.RemapPal, PalFXOwner: holder})
	// The new helper counts at once for NumHelper and helper(id)
	// (char.go:6162-6177 reads sys.chars, which newHelper appended to).
	b.link(rt)
}

// link sets the list of the helpers the spawner reads, the player's and those of the batch, and gives it to the
// player and to all its helpers.
func (b *helperBatch) link(rt *FighterRuntime) {
	b.links = make([]*evaluator.Context, 0, len(rt.Helpers)+len(b.helpers))
	for i := range rt.Helpers {
		b.links = append(b.links, &rt.Helpers[i].Context)
	}
	for i := range b.helpers {
		b.links = append(b.links, &b.helpers[i].Context)
	}
	rt.Context.Helpers = b.links
	for i := range rt.Helpers {
		rt.Helpers[i].Context.Helpers = b.links
	}
	for i := range b.helpers {
		b.helpers[i].Context.Helpers = b.links
	}
}

// palFXHolder is the serial of the fighter whose PalFX the fighter with that
// serial is drawn with: its own with ownpal, else its maker's holder, and the
// player's (0) at the top (getPalfx, char.go:9484-9500).
func palFXHolder(rt *FighterRuntime, serial int) int {
	if h := findHelper(rt.Helpers, serial); h != nil {
		return h.PalFXOwner
	}
	return 0
}

func findHelper(helpers []Helper, serial int) *Helper {
	for i := range helpers {
		if helpers[i].Serial == serial {
			return &helpers[i]
		}
	}
	return nil
}

// bindHelpers puts each bound helper on its parent or root once everyone has acted, in run order,
// but one held by a pause (updateBinding in Char.update, char.go:12892-12894).
func bindHelpers(runtimes *[match.MaxPlayers]FighterRuntime, actors []actor) {
	for n, a := range actors {
		if a.serial == 0 {
			continue
		}
		rt := &runtimes[a.slot]
		h := findHelper(rt.Helpers, a.serial)
		if h == nil || h.heldByPause {
			continue
		}
		bindHelper(rt, h)
		binder := actor{slot: a.slot, serial: h.Parent}
		if h.Context.Bind.Root {
			binder.serial = 0
		}
		// A binder updated before it has forgotten the push of the tick before, that holds its interPos: the
		// helper is drawn at its own place (Char.update, v1.0.0, char.go:12431-12470; the match
		// simul-lee-nakoruru-homer-ash, tick 1104).
		isBound, acts := h.Context.Bind.Time != 0, h.HitPause <= 0 && !h.Context.PosFreeze
		if isBound && acts && slices.Contains(actors[:n], binder) {
			h.Context.InterPos, h.Context.HeldPos = h.Context.Position, h.Context.Position
		}
	}
}

// drawWhereBinderIs leaves a bound char put back after a push drawn where its binder is: the push
// has moved the binder's interPos too (setPosX with all, v1.0.0, char.go:14110-14113), and the gap
// between its interPos and its place is added as it is, whatever the localcoord of the two
// (bindToPlayer, 9981-10014). The camera has read followed, its interPos before the push.
func drawWhereBinderIs(binder, bound *evaluator.Context, followed match.Position) {
	bound.HeldPos = match.Position{
		X: bound.Position.X + binder.HeldPos.X - binder.Position.X,
		Y: bound.Position.Y + binder.HeldPos.Y - binder.Position.Y,
	}.Float32()
	bound.InterPos = followed
}

// stepHelperBinds counts the binds of the helpers down as the tick ends (Char.tick,
// char.go:13085-13095).
func stepHelperBinds(runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	for _, i := range live {
		for n := range runtimes[i].Helpers {
			h := &runtimes[i].Helpers[n]
			if h.Context.Bind.Time > 0 && !h.heldByPause {
				h.Context.Bind.Time--
				if h.Context.Bind.Time == 0 {
					// Over at once, its facing forgotten, unlike a TargetBind (resetBind, v1.0.0, char.go:12511-12519).
					h.Context.Bind = evaluator.HelperBind{}
				}
			}
		}
	}
}

// helperBinder is the char a helper is bound to, its parent or its root; nil when
// that helper is gone.
func helperBinder(rt *FighterRuntime, h *Helper) *evaluator.Context {
	if h.Context.Bind.Root || h.Parent == 0 {
		return &rt.Context
	}
	if p := findHelper(rt.Helpers, h.Parent); p != nil {
		return &p.Context
	}
	return nil
}

// bindHelper holds a bound helper on its parent or root (bindToPlayer,
// char.go:10262-10312): at its position plus pos, x toward its facing,
// facing its way or away when the bind asks. One whose parent is gone is free
// (updateBinding, char.go:10243-10248).
func bindHelper(rt *FighterRuntime, h *Helper) {
	b := &h.Context.Bind
	if b.Time == 0 {
		return
	}
	to := helperBinder(rt, h)
	if to == nil {
		b.Time = 0
		return
	}
	// The parent's place is read in the helper's space (char.go:10272-10282).
	scl := h.Context.Scl()
	add := h.Context.BindPosAdd
	h.Context.Position = match.Position{X: match.Rescale(to.Position.X, to.Scl(), scl) + (b.Pos[0]+add[0])*facingSign(to.Facing), Y: match.Rescale(to.Position.Y, to.Scl(), scl) - (b.Pos[1] + add[1])}.Float32()
	h.Context.InterPos = h.Context.Position
	h.Context.InterPos.X += to.InterPos.X - to.Position.X
	h.Context.InterPos.Y += to.InterPos.Y - to.Position.Y
	h.Context.InterPos = h.Context.InterPos.Float32()
	h.Context.HeldPos = h.Context.InterPos
	switch b.Facing {
	case 1:
		h.Context.Facing = to.Facing
	case -1:
		h.Context.Facing = to.Facing.Opposite()
	}
}

// spawnPlace is Ikemen GO's helperPos (char.go:7249-7300) for a helper or a
// projectile thrown by a fighter at from, facing fromFacing: p1 from the thrower,
// p2 from the opponent as it stood, front and back from the screen's edge the
// thrower faces or has behind it, left and right from the screen's edges, none
// from the ground's origin. offset is x forward, y down, in the thrower's units.
// It also gives the facing the controller's facing then flips: the thrower's for
// p1, front and back (and for a projectile always), the opponent's for p2, and
// right for the others of a helper.
func spawnPlace(postype string, offset [2]float64, from match.Position, fromFacing match.Facing, p2 evaluator.P2Place, left, right, scl float64, projectile bool) (match.Position, match.Facing) {
	switch postype {
	case "p2":
		if p2.Valid {
			origin := p2.Position
			origin.X = match.Rescale(origin.X, p2.Scl, scl)
			origin.Y = match.Rescale(origin.Y, p2.Scl, scl)
			facing := p2.Facing
			if projectile {
				facing = fromFacing
			}
			return match.Position{X: origin.X + offset[0]*facingSign(p2.Facing), Y: origin.Y - offset[1]}, facing
		}
		// Without a P2 it stands at the middle of the stage (helperPos, v1.0.0, char.go:6962-6973).
		return match.Position{}, match.FacingRight
	case "front", "back":
		// The edge the thrower faces, or the one behind it, then offset x by its facing.
		edge := left
		if (fromFacing == match.FacingRight) == (postype == "front") {
			edge = right
		}
		return match.Position{X: edge + offset[0]*facingSign(fromFacing), Y: -offset[1]}, fromFacing
	case "left", "right":
		edge := left
		if postype == "right" {
			edge = right
		}
		facing := match.FacingRight
		if projectile {
			facing = fromFacing
		}
		return match.Position{X: edge + offset[0], Y: -offset[1]}, facing
	case "none":
		facing := match.FacingRight
		if projectile {
			facing = fromFacing
		}
		return match.Position{X: offset[0], Y: -offset[1]}, facing
	}
	return match.Position{X: from.X + offset[0]*facingSign(fromFacing), Y: from.Y - offset[1]}, fromFacing
}

// handOnEvents reports a helper's events of the tick with its player's.
// shortcut: its AfterImage and AfterImageTime, made by it or given it by another fighter, are left out: an event does not say whose it is, and the game would put the
// trail on the player (game item 196).
func handOnEvents(rt *FighterRuntime, events []evaluator.ControllerEvent) {
	for _, event := range events {
		if event.Type == "AfterImage" || event.Type == "AfterImageTime" {
			continue
		}
		rt.Context.Events = append(rt.Context.Events, event)
	}
}
