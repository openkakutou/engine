package engine

import (
	"fmt"
	"github.com/openkakutou/engine/v2/statemachine"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// helperMax is Ikemen GO's default HelperMax (defaultConfig.ini), the most
// helpers a player can have (char.go:7172-7178).
const helperMax = 56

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

	// keys are the keys the computer's jamming gave this helper's own command
	// list this tick (jamHelpers), when jammed says it was asked.
	keys   input.TickInput
	jammed bool
}

// helperTick is what a player's helpers did this tick, merged into the
// player's own report.
type helperTick struct {
	sounds   []evaluator.SoundEvent
	warnings []string
}

// tickHelpers spawns the helpers the player made this tick, then runs every
// helper, new ones included, as Ikemen GO's charList.action runs them after
// the players in creation order (char.go:7214-7247 actionPrepare); helpers
// they spawn run in the same tick too. A destroyed helper is dropped. It
// leaves the player's Helpers snapshots for NumHelper and helper(id).
// shortcut: helpers cannot be hit, pushed or screen-bound; a keyctrl
// helper matches the player's commands with its own buffer, from its spawn.
func tickHelpers(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, live []int, slot, p2 int, prog FighterProgram, opponent evaluator.Opponent, in input.TickInput, cfg TickConfig, screen [2]float64, round int, seed *int32) (helperTick, error) {
	var out helperTick
	rt := &runtimes[slot]
	// A fresh list: the snapshot slice of the tick before belongs to it.
	rt.Context.Helpers = helperSnapshots(nil, rt.Helpers)
	out.warnings = spawnHelpers(rt, &rt.Context, 0, prog, out.warnings, seed)
	for i := 0; i < len(rt.Helpers); i++ {
		h := &rt.Helpers[i]
		// A helper new this tick is read before it runs, one held by a pause
		// does not run: both see the tick's screen and camera.
		h.Context.ScreenLeft, h.Context.ScreenRight, h.Context.Camera = screen[0], screen[1], cfg.Camera
		// A helper without move time stands frozen through a pause.
		if pausedFor(state, h.SuperMoveTime, h.PauseMoveTime) {
			continue
		}
		h.Context.Root = snapshotOf(rt.Context.FighterState, &rt.Context)
		h.Context.Parent = h.Context.Root
		if h.Parent != 0 {
			h.Context.Parent = evaluator.Opponent{}
		}
		if parent := findHelper(rt.Helpers, h.Parent); parent != nil {
			h.Context.Parent = snapshotOf(parent.Context.FighterState, &parent.Context)
		}
		h.Context.Helpers = rt.Context.Helpers
		h.Context.Team, h.Context.Players = rt.Context.Team, rt.Context.Players
		h.Context.RoundState, h.Context.RoundEnd = rt.Context.RoundState, rt.Context.RoundEnd
		h.Context.CheatCommand = rt.Context.CheatCommand
		h.Context.RoundTimer, h.Context.RoundTimerMax = rt.Context.RoundTimer, rt.Context.RoundTimerMax
		h.Context.PauseTime, h.Context.SuperTime = rt.Context.PauseTime, rt.Context.SuperTime
		// A helper with keyctrl reads the player's input, so its commands are
		// the player's (char.go:5672); the others read none.
		var helperIn input.TickInput
		if h.Context.KeyCtrl[0] {
			helperIn = in
		}
		if rt.JamAI && rt.Context.AILevel > 0 {
			helperIn = h.keys
			if !h.jammed {
				helperIn = input.TickInput{}
			}
			h.jammed = false
		}
		h.targetMove = runtimes[targetSlot(&h.FighterRuntime, p2)].Context.MoveType
		h.Context.TargetSlot = h.targetSlot
		h.Context.P2Slot = p2
		prepareCornerPush(&h.Context, runtimes, live, slot, h.Serial, state.SuperTime > 0, screen)
		res, err := tickFighter(fighterPrograms{prog, prog}, h.FighterRuntime, h.Context.FighterState, opponent, helperIn, cfg.Tick, cfg.Bounds, screen, cfg.Camera, round, *seed)
		if err != nil {
			return out, fmt.Errorf("helper %d: %w", h.Context.HelperID, err)
		}
		*seed = res.Runtime.Context.RandSeed
		h.FighterRuntime, h.Frame = res.Runtime, res.Frame
		settleInterPos(&h.Context, res)
		if err := applyParentVarOps(rt, h); err != nil {
			return out, fmt.Errorf("helper %d: %w", h.Context.HelperID, err)
		}
		bindHelper(rt, h)
		// getTarget (char.go:8561-8586) is any char's, helpers included.
		target := targetSlot(&h.FighterRuntime, p2)
		entered, hold, err := applyTargetOps(&h.Context, &runtimes[target].Context, prog, slot)
		placeHeldTarget(&h.Context, &runtimes[target].Context, hold)
		if entered {
			runtimes[target].animStep = false
		}
		if err != nil {
			return out, fmt.Errorf("helper %d: %w", h.Context.HelperID, err)
		}
		state.Fighters[target] = runtimes[target].Context.FighterState
		armHitDef(&h.FighterRuntime, res)
		out.sounds = append(out.sounds, res.Sounds...)
		out.warnings = append(out.warnings, res.Warnings...)
		rt.Context.Events = append(rt.Context.Events, h.Context.Events...)
		if len(h.Context.NewProjectiles) > 0 {
			spawnProjectiles(&h.Context, rt)
			refreshSnapshot(state, runtimes, slot)
		}
		spawner := h.Context
		h.Context.NewHelpers = nil
		out.warnings = spawnHelpers(rt, &spawner, h.Serial, prog, out.warnings, seed)
	}
	kept := rt.Helpers[:0]
	for _, h := range rt.Helpers {
		if !h.Context.Destroyed {
			kept = append(kept, h)
			continue
		}
		if len(h.Context.ExplodSteps) > 0 {
			rt.departed = append(rt.departed, h)
		}
	}
	rt.Helpers = kept
	rt.Context.Helpers = helperSnapshots(nil, rt.Helpers)
	return out, nil
}

// spawnHelpers turns spawner's Helper controllers of this tick into the
// player's helpers (newHelper, helperInit, char.go:7156-7247): in its state
// stateno at pos from postype (p1, or p2 the opponent; others are read as
// p1), facing its way or, with a negative facing, away; life and life max
// those of the match (the player's life max, char.go:7200). Past helperMax, or into a state the character lacks, it
// warns and makes none.
// shortcut: postype front, back, left and right are read as p1; a missing
// state is not entered empty as Ikemen GO does.
func spawnHelpers(rt *FighterRuntime, spawner *evaluator.Context, serial int, prog FighterProgram, warnings []string, seed *int32) []string {
	for _, s := range spawner.NewHelpers {
		if len(rt.Helpers) >= helperMax {
			warnings = append(warnings, fmt.Sprintf("Reached limit of %d helpers. Helper creation skipped", helperMax))
			continue
		}
		if !prog.hasState(s.StateNo) {
			warnings = append(warnings, fmt.Sprintf("helper %d: state %d not found, helper creation skipped", s.ID, s.StateNo))
			continue
		}
		// The helper is written in the spawner's current space (char.go:7197-7198); a
		// p2 origin is in the opponent's (char.go:7262).
		origin, facing := s.From, s.FromFacing
		if s.PosType == "p2" && s.P2From.Valid {
			p2 := &s.P2From
			origin, facing = p2.Position, p2.Facing
			origin.X = match.Rescale(origin.X, p2.Scl(), spawner.Scl())
			origin.Y = match.Rescale(origin.Y, p2.Scl(), spawner.Scl())
		}
		pos := match.Position{X: origin.X + s.Pos[0]*facingSign(facing), Y: origin.Y - s.Pos[1]}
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
		fighter := match.FighterState{Side: rt.Context.Side, Position: pos, Facing: facing, Health: life, StateNo: s.StateNo}
		// All it is and all it sees is set before it enters its first state: the
		// header reads it (changeStateEx at the end of helperInit, char.go:7237).
		hrt, err := prog.newRuntime(fighter, func(ctx *evaluator.Context) {
			ctx.LocalScl = spawner.LocalScl
			if len(s.Size) > 0 {
				ctx.Consts = ctx.Consts.WithSize(s.Size)
			}
			ctx.IsHelper, ctx.HelperID, ctx.KeyCtrl = true, s.ID, s.KeyCtrl
			ctx.LifeMax = spawner.LifeMax
			ctx.AILevel = rt.Context.AILevel
			ctx.IkemenChar, ctx.MugenVersion = rt.Context.IkemenChar, rt.Context.MugenVersion
			ctx.SharesPalFX = !s.OwnPal
			if !s.OwnClsnScale {
				ctx.ClsnOfMaker, ctx.ClsnConsts = true, rt.Context.Consts
			}
			ctx.Root = snapshotOf(rt.Context.FighterState, &rt.Context)
			ctx.Parent = snapshotOf(spawner.FighterState, spawner)
			ctx.Helpers = rt.Context.Helpers
			ctx.P2, ctx.P2Slot = spawner.P2, spawner.P2Slot
			ctx.Team, ctx.Players = rt.Context.Team, rt.Context.Players
			ctx.ScreenLeft, ctx.ScreenRight, ctx.Camera = spawner.ScreenLeft, spawner.ScreenRight, spawner.Camera
			ctx.Round, ctx.RoundState, ctx.GameTime = spawner.Round, spawner.RoundState, spawner.GameTime
			// shortcut: it draws after its spawner's turn, not at the Helper
			// controller; the later draws of that turn come before it.
			ctx.RandSeed = *seed
		})
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("helper %d: %v", s.ID, err))
			continue
		}
		*seed = hrt.Context.RandSeed
		hrt.PauseMoveTime, hrt.SuperMoveTime = s.PauseMoveTime, s.SuperMoveTime
		rt.NextHelper++
		holder := rt.NextHelper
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
		}
		rt.Helpers = append(rt.Helpers, Helper{FighterRuntime: hrt, Serial: rt.NextHelper, Parent: serial,
			OwnPal: s.OwnPal, RemapPal: s.RemapPal, PalFXOwner: holder})
		// The new helper counts at once for NumHelper and helper(id)
		// (char.go:6162-6177 reads sys.chars, which newHelper appended to).
		rt.Context.Helpers = append(rt.Context.Helpers, snapshotOf(hrt.Context.FighterState, &hrt.Context))
	}
	spawner.NewHelpers = nil
	return warnings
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

// helperSnapshots is the player's helpers as its triggers see them, in dst's
// storage.
func helperSnapshots(dst []evaluator.Opponent, helpers []Helper) []evaluator.Opponent {
	for i := range helpers {
		dst = append(dst, snapshotOf(helpers[i].Context.FighterState, &helpers[i].Context))
	}
	return dst
}

// hitWithHelpers lands the attacker's helpers' HitDefs whose hit boxes touch
// the defender's hurt boxes, each like the player's own, every helper that
// touches it in the tick (hitDetectionPlayer runs for each char,
// char.go:14122). The helper, not the player, is the striker
// (char.go:12194-12209).
func hitWithHelpers(state *match.TeamState, programs *[match.MaxPlayers]FighterProgram, runtimes *[match.MaxPlayers]FighterRuntime, attacker, defenderSlot int, defClsn2 []air.ClsnBox, cfg TickConfig, hitSounds *[match.MaxPlayers][]evaluator.SoundEvent) error {
	rt := &runtimes[attacker]
	defender := &runtimes[defenderSlot].Context
	bit := uint8(1) << defenderSlot
	for i := range rt.Helpers {
		h := &rt.Helpers[i]
		if !hitDefReady(&h.FighterRuntime) || h.HitDefHits&bit != 0 {
			continue
		}
		if !affectsSide(h.HitDef, h.HitDefSide, state.Fighters[defenderSlot].Side) {
			continue
		}
		if !hitBoxesTouch(h.Context.Position, h.Context.Facing, h.Frame.Clsn1, spaceOf(&h.Context), defender, defClsn2) {
			continue
		}
		if !evaluator.HittableBy(defender.HitBy, h.Context.HitDefAttr) {
			continue
		}
		hit, guarded, params := strike(state, runtimes, attacker, defenderSlot, h.HitDef, &h.Context, false, cfg, hitSounds)
		if !hit.Hit {
			continue
		}
		h.HitDefHits = spendHitDef(h.HitDef, h.HitDefHits, bit)
		err := applyHitReaction(state, programs, runtimes, striker{slot: attacker, rt: &h.FighterRuntime, serial: h.Serial}, defenderSlot, params, hit, guarded)
		if err != nil {
			return err
		}
	}
	return nil
}

// applyParentVarOps writes the helper's ParentVarSet and ParentVarAdd of the
// tick to its parent: the player, or the helper that spawned it.
func applyParentVarOps(rt *FighterRuntime, h *Helper) error {
	ops := h.Context.ParentVarOps
	h.Context.ParentVarOps = nil
	if len(ops) == 0 {
		return nil
	}
	parent := &rt.Context
	if h.Parent != 0 {
		p := findHelper(rt.Helpers, h.Parent)
		if p == nil {
			// The parent helper is gone: parent is nothing (char.go:5188-5199)
			// and the write does nothing (char.go:8288-8298).
			return nil
		}
		parent = &p.Context
	}
	for _, op := range ops {
		if err := statemachine.ApplyVarOp(parent, op); err != nil {
			return err
		}
	}
	return nil
}

// bindHelper holds a bound helper on its parent or root (bindToPlayer,
// char.go:10262-10312): at its position plus pos, x toward its facing,
// facing its way or away when the bind asks, then counts the bind down.
func bindHelper(rt *FighterRuntime, h *Helper) {
	b := &h.Context.Bind
	if b.Time == 0 {
		return
	}
	to := &rt.Context
	if p := findHelper(rt.Helpers, h.Parent); p != nil && !b.Root {
		to = &p.Context
	}
	// The parent's place is read in the helper's space (char.go:10272-10282).
	scl := h.Context.Scl()
	h.Context.Position = match.Position{X: match.Rescale(to.Position.X, to.Scl(), scl) + b.Pos[0]*facingSign(to.Facing), Y: match.Rescale(to.Position.Y, to.Scl(), scl) - b.Pos[1]}
	switch b.Facing {
	case 1:
		h.Context.Facing = to.Facing
	case -1:
		h.Context.Facing = to.Facing.Opposite()
	}
	if b.Time > 0 {
		b.Time--
	}
}
