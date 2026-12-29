package differential

import (
	"fmt"
	"slices"

	"github.com/openkakutou/character"
	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// soundID is the group and the number of a sound.
type soundID struct{ group, number int }

// ikemenCommonSounds are the sounds of the data/common.snd of the build the
// traces are recorded on (read from its zip, v1.0.0): a common sound outside
// them is asked for and never played (playSound, char.go:6413-6443).
var ikemenCommonSounds = map[soundID]bool{
	{5, 0}: true, {5, 1}: true, {5, 2}: true, {5, 3}: true, {5, 4}: true,
	{6, 0}: true, {7, 0}: true, {7, 1}: true, {7, 2}: true, {20, 0}: true,
}

// soundsHeldBy are the sounds of a character's own file.
func soundsHeldBy(ch *character.Character) map[soundID]bool {
	held := map[soundID]bool{}
	for _, group := range ch.Sounds {
		for _, sound := range group.Sounds {
			held[soundID{sound.Group, sound.Sample}] = true
		}
	}
	return held
}

// playerDetail is what a player has after a tick, in the conventions of a trace.
type playerDetail struct {
	// player is its number, 1 for P1.
	player  int
	runtime *engine.FighterRuntime
	sounds  []evaluator.SoundEvent
	// held are the sounds of its character's file.
	held map[soundID]bool
}

// addTo adds to the detail what the player has.
func (p playerDetail) addTo(detail *Detail) {
	for i := range p.runtime.Helpers {
		detail.Helpers = append(detail.Helpers, p.helper(&p.runtime.Helpers[i]))
	}
	for i := range p.runtime.Projectiles {
		projectile := &p.runtime.Projectiles[i]
		if projectile.Status == engine.ProjectileActive {
			detail.Projectiles = append(detail.Projectiles, p.projectile(projectile))
		}
	}
	p.addExplods(detail, 0, 0)
	for i := range p.runtime.Helpers {
		p.addExplods(detail, i+1, p.runtime.Helpers[i].Serial)
	}
	justHit := p.runtime.Context.MoveType == 'H' && p.runtime.Context.Time == 0
	for _, sound := range p.sounds {
		if sound.Channel == 0 && justHit {
			continue // the hit stops it in the same tick (stopOnGetHit, v1.0.0, bytecode.go:5129, char.go:11034-11042)
		}
		id := soundID{sound.Group, sound.Sample}
		held := p.held
		if sound.Common {
			held = ikemenCommonSounds
		}
		if held[id] {
			detail.Sounds = append(detail.Sounds, Sound{P: p.player, Channel: sound.Channel, Group: id.group, Number: id.number})
		}
	}
}

func (p playerDetail) helper(h *engine.Helper) Helper {
	f := FighterOf(h.Context)
	return Helper{
		P: p.player, ID: h.Context.HelperID, StateNo: f.StateNo, Anim: f.Anim, X: f.X, Y: f.Y, VelX: f.VelX, VelY: f.VelY,
		Life: f.Life, MoveType: f.MoveType, StateType: f.StateType,
	}
}

func (p playerDetail) projectile(one *engine.Projectile) Projectile {
	return Projectile{
		P: p.player, ID: one.ID, Anim: one.Anim, X: one.Position.X, Y: 0 - one.Position.Y,
		VelX: one.Velocity[0], VelY: one.Velocity[1], Facing: sign(one.Facing), Hits: one.Hits,
	}
}

// addExplods adds the explods with an id of one owner: the player, serial 0, or a helper.
func (p playerDetail) addExplods(detail *Detail, owner, serial int) {
	for i := range p.runtime.Explods {
		one := &p.runtime.Explods[i]
		if one.ID < 0 || one.Owner != serial {
			continue
		}
		anchorY := one.Anchor.Y
		countsFromTheTop := one.Space == "screen" && one.PosType != "p1" && one.PosType != "p2"
		if countsFromTheTop {
			// The engine counts it from the ground line, Ikemen GO's offset is 0 (setPos, char.go:1767-1847).
			anchorY = 0
		}
		detail.Explods = append(detail.Explods, Explod{
			P: p.player, Owner: owner, ID: one.ID, Anim: one.Anim,
			X: one.Moved.X + one.Anchor.X + one.Rel[0], Y: one.Rel[1] - one.Moved.Y - anchorY,
			Facing: sign(one.Facing), Time: one.Time,
		})
	}
}

func sign(facing match.Facing) int {
	if facing == match.FacingLeft {
		return -1
	}
	return 1
}

// firstDetailDifference is the first thing that is not the same in the two details, in the
// order helpers, projectiles, explods, sounds.
func firstDetailDifference(ikemen, engine *Detail) (difference Divergence, differs bool) {
	difference, differs = firstListDifference("h", ikemen.Helpers, engine.Helpers)
	if differs {
		return difference, true
	}
	difference, differs = firstListDifference("pr", ikemen.Projectiles, engine.Projectiles)
	if differs {
		return difference, true
	}
	difference, differs = firstListDifference("ex", ikemen.Explods, engine.Explods)
	if differs {
		return difference, true
	}
	difference, differs = firstSoundDifference(ikemen.Sounds, engine.Sounds)
	if differs || ikemen.Score == nil || engine.Score == nil {
		return difference, differs
	}
	for side := range ikemen.Score {
		if !equalValues(ikemen.Score[side], engine.Score[side]) {
			return Divergence{Field: fmt.Sprintf("sc[%d]", side), Ikemen: ikemen.Score[side], Engine: engine.Score[side]}, true
		}
	}
	return Divergence{}, false
}

func firstListDifference[T any](name string, ikemen, engine []T) (Divergence, bool) {
	for i := range min(len(ikemen), len(engine)) {
		field, a, b, differs := firstFieldDifference(ikemen[i], engine[i])
		if differs {
			return Divergence{Field: fmt.Sprintf("%s[%d].%s", name, i, field), Ikemen: fmt.Sprintf("%v (%+v)", a, ikemen[i]), Engine: fmt.Sprintf("%v (%+v)", b, engine[i])}, true
		}
	}
	if len(ikemen) != len(engine) {
		return Divergence{Field: name, Ikemen: fmt.Sprintf("%d %+v", len(ikemen), ikemen), Engine: fmt.Sprintf("%d %+v", len(engine), engine)}, true
	}
	return Divergence{}, false
}

// firstSoundDifference compares the sounds of a tick. The engine tells them all and Ikemen GO
// some (Sound): each of its sounds must be one the player asked for here, and a player it
// shows none of must have none here.
func firstSoundDifference(ikemen, engine []Sound) (Divergence, bool) {
	asked := func(sounds []Sound, player int, id soundID) bool {
		return slices.ContainsFunc(sounds, func(s Sound) bool { return s.P == player && soundID{s.Group, s.Number} == id })
	}
	for _, sound := range ikemen {
		if !asked(engine, sound.P, soundID{sound.Group, sound.Number}) {
			return Divergence{Field: "snd", Ikemen: sound, Engine: engine}, true
		}
	}
	for _, sound := range engine {
		if !slices.ContainsFunc(ikemen, func(s Sound) bool { return s.P == sound.P }) {
			return Divergence{Field: "snd", Ikemen: ikemen, Engine: sound}, true
		}
	}
	return Divergence{}, false
}
