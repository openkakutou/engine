package engine

import (
	"fmt"
	"slices"

	"github.com/openkakutou/character/air"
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
	sounds   []evaluator.SoundEvent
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
// slot, the helpers by when they were made, which is Ikemen GO's char id).
func runOrderOf(dst []actor, runtimes *[match.MaxPlayers]FighterRuntime, live []int, playerPriorities *[match.MaxPlayers]int, joined evaluator.JoinOrder) []actor {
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
		entries = append(entries, entry{actor{i, 0}, playerPriorities[i], id})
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
	p2 := p2SlotAt(state, runtimes, slot, distanceX(runtimes, rt, h), h.Context.Facing)
	if p2 < 0 {
		return nil
	}
	opponent := snapshotOf(state.Fighters[p2], &runtimes[p2].Context)
	runtimes[p2].showBeforeTurn(&opponent)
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
	h.Context.Root = snapshotOf(rt.Context.FighterState, &rt.Context)
	rt.showBeforeTurn(&h.Context.Root)
	h.Context.Parent = h.Context.Root
	if h.Parent != 0 {
		h.Context.Parent = evaluator.Opponent{}
	}
	if parent := findHelper(rt.Helpers, h.Parent); parent != nil {
		h.Context.Parent = helperSnapshot(parent)
	}
	h.Context.Helpers = rt.Context.Helpers
	h.Context.Team, h.Context.Players = rt.Context.Team, rt.Context.Players
	h.Context.RoundStart, h.Context.ComboCount = rt.Context.RoundStart, rt.Context.ComboCount
	h.Context.RoundState, h.Context.RoundEnd = rt.Context.RoundState, rt.Context.RoundEnd
	h.Context.CheatCommand = rt.Context.CheatCommand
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
	if ignoresKeys(&h.Context, &rt.Context) {
		helperIn = input.TickInput{}
	}
	h.Context.P2Slot, h.Context.P2Last = p2, isOutOfFight(state, runtimes, p2)
	prepareCornerPush(&h.Context, runtimes, live, slot, h.Serial, state.SuperTime > 0, screen)
	// Its power is its player's, which a PowerAdd of its own changes.
	h.Context.Power = rt.Context.Power
	rt.hooks.forTurn(runtimes, slot, prog, h.Serial, state.HelpersMade, &h.Context)
	rt.hooks.runnerHit = h.gotHitTick
	h.Context.Score, h.Context.ScoreBefore = state.Score, state.ScoreBefore
	h.Context.BGPalFX, h.Context.SpecialFlags = state.BGPalFX, state.SpecialFlags
	rt.hooks.lendTargets(&h.FighterRuntime, state, runtimes)
	inHitPause := h.HitPause > 0
	lifeBefore := h.Context.Health
	res, err := tickFighter(fighterPrograms{prog, programs[opponentProgramSlot(&h.Context, p2)]}, h.FighterRuntime, h.Context.FighterState, opponent, helperIn, cfg.Tick, screen, cfg.Camera, round, *seed)
	if err != nil {
		return fmt.Errorf("helper %d: %w", h.Context.HelperID, err)
	}
	*seed = res.Runtime.Context.RandSeed
	state.Score = res.Runtime.Context.Score
	state.BGPalFX, state.SpecialFlags = res.Runtime.Context.BGPalFX, res.Runtime.Context.SpecialFlags
	takeHitDamage(&res.Runtime.Context)
	// Given at the end of the turn, a pause or not (actionRun, v1.0.0, char.go:12166-12169).
	res.Runtime.Context.MoveHit.Power = 0
	holdLifeOfTheAlive(&res.Runtime.Context, lifeBefore)
	spendMoveTime(state, &res.Runtime, inHitPause)
	res.Runtime.Context.DustSpacing++
	h.FighterRuntime, h.Frame = res.Runtime, res.Frame
	h.prepared = nil
	rt.hooks.endTurn(&h.Context)
	rt.hooks.takeTargetsBack(state, runtimes)
	givePowerToRoot(state, rt, slot, h.Context.Power)
	if len(h.Context.TagOps) > 0 {
		applyTagOps(state, programs, runtimes, &h.Context, &out.warnings)
		syncTeamPlaces(state, runtimes, live)
	}
	forgetHitsReceived(&h.FighterRuntime)
	settleInterPos(&h.FighterRuntime, res)
	holdInside(&h.FighterRuntime, cfg.limits(), cfg.Screen)
	updateBinding(state, runtimes, &h.FighterRuntime, slot, h.Serial)
	armHitDef(&h.FighterRuntime, res, slot)
	out.sounds = append(out.sounds, res.Sounds...)
	out.warnings = append(out.warnings, res.Warnings...)
	handOnEvents(rt, h.Context.Events)
	if len(h.Context.NewProjectiles) > 0 || len(h.Context.ProjectileChanges) > 0 {
		spawnProjectiles(&h.Context, rt, runtimes)
	}
	// What the chars that act after it read of it and of its player: the helper as
	// it now stands (helper(id), NumHelper) and the player, whose variables it may
	// have set.
	for i := range rt.Helpers {
		if &rt.Helpers[i] == h && i < len(rt.Context.Helpers) {
			rt.Context.Helpers[i] = snapshotOf(h.Context.FighterState, &h.Context)
		}
	}
	refreshSnapshot(state, runtimes, slot)
	return nil
}

// dropDestroyedHelpers takes the helpers that ran DestroySelf off the player's list once
// everyone has acted (Char.update's pruning, char.go:14099-14110). It adds to pausing those of
// them that asked for a pause in the tick, which starts without them (setPauseTime writes
// it as the controller runs, char.go:9384-9410).
func dropDestroyedHelpers(rt *FighterRuntime, slot int, pausing []departedHelper) []departedHelper {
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
		if h.Context.Pause.Set || h.Context.SuperPause.Set {
			left := h.FighterRuntime // a copy of its own: h would go to the heap for every helper
			pausing = append(pausing, departedHelper{actor: actor{slot: slot, serial: h.Serial}, rt: &left})
		}
	}
	rt.Helpers = kept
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
// at their Helper controllers, the fighter, its program, whose helper makes them
// (0 for the player), and the batch of what it made; to act on its targets at its
// Target* controllers, the targets. One lives with each player and is set again
// for each turn, so a turn that does neither allocates nothing.
type turnHooks struct {
	slot int
	// born is the creation counter of the match as the turn began, and as it ends.
	born    int
	rt      FighterRuntime // a copy as the turn begins: the helpers it makes are the batch's
	prog    FighterProgram
	serial  int
	started bool
	b       helperBatch
	// targets are the fighter's targets while its turn lasts, chosen a scratch list of them.
	targets []lentTarget
	chosen  []*lentTarget
	// addedHits are what the HitAdds of the turn gave each player without being its target, comboHits what they
	// gave the combo of the fighter's side.
	addedHits [match.MaxPlayers]int
	// addedPower is the power the turn gave each player through a helper of the player type.
	addedPower [match.MaxPlayers]int
	comboHits  int
	// runnerHit is that the fighter of the turn is flagged as hit (CSF_gethit).
	runnerHit bool
	// actors is how many act in the tick, before those the turn makes.
	actors int
	// seen are the explods SeeExplod last read in the turn.
	seen seenExplods
	// thrown are the projectiles SeeProjectile last read in the turn.
	thrown seenProjectiles
	// players are those of the match, while the turn lasts.
	players *[match.MaxPlayers]FighterRuntime
}

// helperBatch holds what a player's turn (and its helpers') made in the tick,
// until the player's helper list takes it: the helpers, the snapshots
// NumHelper and helper(id) read from the first Helper controller on, the
// warnings and the serial counter.
type helperBatch struct {
	helpers    []Helper
	snaps      []evaluator.Opponent
	warnings   []string
	nextHelper int
	// made is how many helpers the round has made before the next one of the batch.
	made int
	// runOrder is the place in the tick of the helper being made.
	runOrder int
}

// forTurn readies the hooks of the player slot for a turn of its fighter serial (0: the
// player itself) and gives them to ctx.
func (m *turnHooks) forTurn(players *[match.MaxPlayers]FighterRuntime, slot int, prog FighterProgram, serial int, made int, ctx *evaluator.Context) {
	m.born = made
	ctx.HelpersMade = made
	m.players = players
	noteTurnStart(m, slot, serial)
	m.seen.isRead, m.thrown.isRead = false, false
	m.rt, m.slot, m.prog, m.serial, m.started = players[slot], slot, prog, serial, false
	ctx.SpawnHelper, ctx.ActOnTarget, ctx.Hooks = spawnFromTurn, actOnTarget, m
	ctx.SeeExplod, ctx.SeeProjectile, ctx.SeeRemaps = seeExplod, seeProjectile, seeRemaps
}

// endTurn takes the hooks back from ctx, whose turn is over.
func (m *turnHooks) endTurn(ctx *evaluator.Context) {
	m.players = nil
	noteTurnEnd(m)
	ctx.SpawnHelper, ctx.ActOnTarget, ctx.SeeExplod, ctx.SeeProjectile, ctx.SeeRemaps, ctx.Hooks = nil, nil, nil, nil, nil, nil
}

// spawnFromTurn is Context.SpawnHelper: the helper of the Helper controller
// spawner just ran, made at once.
func spawnFromTurn(spawner *evaluator.Context, s evaluator.HelperSpawn) {
	m := spawner.Hooks.(*turnHooks)
	if !m.started {
		m.started = true
		m.b = helperBatch{snaps: helperSnapshots(nil, m.rt.Helpers), nextHelper: m.rt.NextHelper}
	}
	made := len(m.b.helpers)
	m.b.made = m.born
	m.b.runOrder = m.actors + made + 1
	spawnHelper(&m.rt, &m.b, spawner, m.serial, m.prog, s)
	if len(m.b.helpers) > made {
		m.b.helpers[made].Born = firstHelperBorn + m.born
		m.born++
		spawner.HelpersMade = m.born
	}
	spawner.Helpers = m.b.snaps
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
	rt.Context.Helpers = helperSnapshots(nil, rt.Helpers)
	warnings := b.warnings
	b.helpers, b.warnings = nil, nil
	return warnings
}

// spawnHelpers turns spawner's Helper controllers noted in NewHelpers into the
// player's helpers, as spawnHelper does for each.
func spawnHelpers(rt *FighterRuntime, spawner *evaluator.Context, serial int, prog FighterProgram, warnings []string, seed *int32) []string {
	b := &helperBatch{snaps: helperSnapshots(nil, rt.Helpers), nextHelper: rt.NextHelper}
	spawner.RandSeed = *seed
	for _, s := range spawner.NewHelpers {
		spawnHelper(rt, b, spawner, serial, prog, s)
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
func spawnHelper(rt *FighterRuntime, b *helperBatch, spawner *evaluator.Context, serial int, prog FighterProgram, s evaluator.HelperSpawn) {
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
	// A helper's power is its player's (powerOwner, char.go:5814-5827): its header's
	// poweradd gives it to the player.
	rootPower := spawner.Power
	fighter := match.FighterState{Side: rt.Context.Side, Position: pos, Facing: facing, Health: life, StateNo: s.StateNo, Power: rootPower}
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
		// The root is read as it stands now: the spawner itself when it is the player.
		ctx.Root = snapshotOf(rt.Context.FighterState, &rt.Context)
		if serial == 0 {
			ctx.Root = snapshotOf(spawner.FighterState, spawner)
		}
		ctx.Parent = snapshotOf(spawner.FighterState, spawner)
		ctx.Helpers = b.snaps
		ctx.P2, ctx.P2Slot, ctx.P2Last = spawner.P2, spawner.P2Slot, spawner.P2Last
		ctx.Team, ctx.Players = rt.Context.Team, rt.Context.Players
		ctx.ScreenLeft, ctx.ScreenRight, ctx.Camera = spawner.ScreenLeft, spawner.ScreenRight, spawner.Camera
		ctx.Round, ctx.RoundStart, ctx.RoundState, ctx.GameTime = spawner.Round, spawner.RoundStart, spawner.RoundState, spawner.GameTime
		ctx.RandSeed = spawner.RandSeed
		ctx.Score, ctx.ScoreBefore = spawner.Score, spawner.ScoreBefore
		ctx.BGPalFX, ctx.SpecialFlags = spawner.BGPalFX, spawner.SpecialFlags
		ctx.CountsDizzyPoints, ctx.CountsGuardPoints = spawner.CountsDizzyPoints, spawner.CountsGuardPoints
	})
	if err != nil {
		b.warnings = append(b.warnings, fmt.Sprintf("helper %d: %v", s.ID, err))
		return
	}
	spawner.RandSeed = hrt.Context.RandSeed
	spawner.Score = hrt.Context.Score
	spawner.BGPalFX, spawner.SpecialFlags = hrt.Context.BGPalFX, hrt.Context.SpecialFlags
	spawner.Power = hrt.Context.Power
	hrt.PauseMoveTime, hrt.SuperMoveTime = s.PauseMoveTime, s.SuperMoveTime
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
	b.snaps = append(b.snaps, snapshotOf(hrt.Context.FighterState, &hrt.Context))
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

// showHelpers gives the player a fresh list of its helpers as they stand, and gives it to each
// of them: none keeps the list of a past tick, which would lead to the ones before.
func showHelpers(rt *FighterRuntime) {
	rt.Context.Helpers = nil
	if len(rt.Helpers) == 0 {
		return
	}
	shown := make([]evaluator.Opponent, len(rt.Helpers))
	for i := range rt.Helpers {
		rt.Helpers[i].Context.Helpers = shown
	}
	rt.Context.Helpers = helperSnapshots(shown[:0], rt.Helpers)
}

// helperSnapshots is the player's helpers as its triggers see them, in dst's
// storage.
func helperSnapshots(dst []evaluator.Opponent, helpers []Helper) []evaluator.Opponent {
	dst = slices.Grow(dst, len(helpers))
	for i := range helpers {
		dst = append(dst, helperSnapshot(&helpers[i]))
	}
	return dst
}

// helperSnapshot is a helper as the others see it, in the state its basic action gives it when it
// has not acted yet.
func helperSnapshot(h *Helper) evaluator.Opponent {
	seen := snapshotOf(h.Context.FighterState, &h.Context)
	h.showBeforeTurn(&seen)
	return seen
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
	h.Context.Position = match.Position{X: match.Rescale(to.Position.X, to.Scl(), scl) + b.Pos[0]*facingSign(to.Facing), Y: match.Rescale(to.Position.Y, to.Scl(), scl) - b.Pos[1]}.Float32()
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

// givePowerToRoot sets the power of a player to what its helper's turn left it
// (a helper's power is its player's, powerOwner, char.go:5814-5827), in the
// match state; the team's pool, when power is shared, takes the change when its
// power is settled, as it does for the player's own.
func givePowerToRoot(state *match.TeamState, rt *FighterRuntime, slot, power int) {
	rt.Context.Power = power
	state.Fighters[slot].Power = power
}

// spawnPlace is Ikemen GO's helperPos (char.go:7249-7300) for a helper or a
// projectile thrown by a fighter at from, facing fromFacing: p1 from the thrower,
// p2 from the opponent as it stood, front and back from the screen's edge the
// thrower faces or has behind it, left and right from the screen's edges, none
// from the ground's origin. offset is x forward, y down, in the thrower's units.
// It also gives the facing the controller's facing then flips: the thrower's for
// p1, front and back (and for a projectile always), the opponent's for p2, and
// right for the others of a helper.
func spawnPlace(postype string, offset [2]float64, from match.Position, fromFacing match.Facing, p2 evaluator.Opponent, left, right, scl float64, projectile bool) (match.Position, match.Facing) {
	switch postype {
	case "p2":
		if p2.Valid {
			origin := p2.Position
			origin.X = match.Rescale(origin.X, p2.Scl(), scl)
			origin.Y = match.Rescale(origin.Y, p2.Scl(), scl)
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
// shortcut: its AfterImage and AfterImageTime are left out: an event does not say whose it is, and the game would put the
// trail on the player (game item 196).
func handOnEvents(rt *FighterRuntime, events []evaluator.ControllerEvent) {
	for _, event := range events {
		if event.Type == "AfterImage" || event.Type == "AfterImageTime" {
			continue
		}
		rt.Context.Events = append(rt.Context.Events, event)
	}
}
