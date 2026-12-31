package engine

import (
	"slices"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// seeExplod is Context.SeeExplod: the explod of owner with that id (any for a negative one) and index, counted from 0
// in the order they were made (getMultipleExplods, v1.0.0, char.go:7029-7059). Ikemen GO makes, modifies and removes an
// explod when its controller runs, where the engine keeps the operations for the end of the tick: those that owner has
// queued are done here on a copy.
func seeExplod(runner, owner *evaluator.Context, id, index int) (evaluator.ExplodState, bool) {
	m := runner.Hooks.(*turnHooks)
	explods := m.explodsSeen(owner)
	matching := 0
	for i := range explods {
		if !matchesExplod(&explods[i], owner.HelperSerial, id) {
			continue
		}
		if matching == index {
			state := explodState(&explods[i], owner, m.programs[m.slot])
			state.Remaps = explodRemaps(&explods[i], m.players, runner, owner.SelfSlot())
			return state, true
		}
		matching++
	}
	return evaluator.ExplodState{}, false
}

// seenExplods are the explods of a player as its fighter by has left them after so many operations.
type seenExplods struct {
	isRead  bool
	by      evaluator.TargetRef
	steps   int
	explods []Explod
}

// explodsSeen is explodsAsLeft, made again only for another fighter or once it has queued more: a loop reads every
// explod one by one.
func (m *turnHooks) explodsSeen(owner *evaluator.Context) []Explod {
	by := evaluator.TargetRef{Slot: owner.SelfSlot(), Serial: owner.HelperSerial}
	steps := len(owner.ExplodSteps)
	if !m.seen.isRead || m.seen.by != by || m.seen.steps != steps {
		m.seen = seenExplods{isRead: true, by: by, steps: steps, explods: explodsAsLeft(m.players, by.Slot, owner)}
	}
	return m.seen.explods
}

// explodsAsLeft is a copy of the explods with the operations owner has queued in the tick done on it.
func explodsAsLeft(players *[match.MaxPlayers]FighterRuntime, slot int, owner *evaluator.Context) []Explod {
	seen := FighterRuntime{Explods: slices.Clone(players[slot].Explods)}
	holder := palFXHolder(&players[slot], owner.HelperSerial)
	for i := range seen.Explods {
		finishUpdate(&seen.Explods[i])
	}
	camera := owner.Camera.OrDefault(owner.ScreenLeft, owner.ScreenRight)
	made, removed, modified, remapped := 0, 0, 0, 0
	for _, step := range owner.ExplodSteps {
		switch step {
		case evaluator.ExplodStepMake:
			if len(seen.Explods) < explodMax {
				spawn := owner.NewExplods[made]
				e := placedExplod(owner.HelperSerial, spawn, owner, camera)
				e.PalFXOwner = holder
				if spawn.OwnPal && !spawn.Common {
					e.PalRemaps = remapsAsLeft(players, owner, slot, holder, remapped).AfterForce(spawn.RemapPal)
				}
				seen.Explods = append(seen.Explods, e)
			}
			made++
		case evaluator.ExplodStepRemove:
			removeExplods(&seen, owner.HelperSerial, owner.RemovedExplods[removed])
			removed++
		case evaluator.ExplodStepModify:
			modifyExplods(&seen, nil, owner.HelperSerial, &owner.ModifiedExplods[modified], owner, camera)
			modified++
		case evaluator.ExplodStepRemap:
			remapped++
		}
	}
	return seen.Explods
}

// finishUpdate does to an explod what Ikemen GO's update of the tick before did at its end and the engine leaves to the
// start of the next: its velocity has grown and its animation has stepped (Explod.update, v1.0.0, char.go:2099-2128).
func finishUpdate(e *Explod) {
	e.aged = false
	if e.unstarted {
		return
	}
	e.Vel[0] += e.Accel[0]
	e.Vel[1] += e.Accel[1]
	e.AnimTime++
}

func explodState(e *Explod, owner *evaluator.Context, prog FighterProgram) evaluator.ExplodState {
	length := prog.CommonAnimLengths[e.Anim]
	if e.GoFx {
		length = prog.GoFxAnimLengths[e.Anim]
	}
	return evaluator.ExplodState{
		ID: e.ID, Anim: e.Anim, AnimElapsed: e.AnimTime, Common: e.Common, CommonLength: length, Time: e.Time,
		Slot: owner.SelfSlot(), Pos: placeSeen(e, owner), Vel: e.Vel, Accel: e.Accel, Scale: e.Scale, Angle: e.Angle, Facing: e.Facing,
		BindTime: e.BindTime, RemoveTime: e.RemoveTime, PauseMoveTime: e.PauseMoveTime,
		SprPriority: e.SprPriority, LayerNo: e.LayerNo, HoldsInHitPause: e.HoldsInHitPause,
		Bound: e.bound, IsBound: e.isBoundTo, BindID: e.bindID, HasBindID: e.hasBindID,
	}
}

// placeSeen is the sum of Ikemen GO's pos, offset and relativePos, y down (explodVar, v1.0.0, char.go:5787-5792). On
// the screen the offset of a fighter's explod counts from the ground line, that of the others from the top, where the
// engine's Anchor holds the ground line (setPos, char.go:1766-1845).
func placeSeen(e *Explod, owner *evaluator.Context) [2]float64 {
	offsetY := 0.0
	if e.Space == "screen" && e.isOnFighter() {
		camera := owner.Camera.OrDefault(owner.ScreenLeft, owner.ScreenRight)
		offsetY = match.ToCommon(camera.GroundLevel, e.LocalScl()) - e.Anchor.Y
	}
	x := float32(e.Moved.X) + float32(e.Anchor.X) + float32(e.Rel[0])
	y := float32(-e.Moved.Y) + float32(offsetY) + float32(e.Rel[1])
	return [2]float64{float64(x), float64(y)}
}
