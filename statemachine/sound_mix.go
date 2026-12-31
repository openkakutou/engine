package statemachine

import (
	"fmt"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

const (
	fullVolume = 100 // a sound as it is in its file, in the percentages of volumescale
	maxVolume  = 512 // in 256ths (SetVolume, v1.0.0, sound.go)
)

// DefaultMix is how a sound asked for with a prefix (S or F) and no parameter plays: as it is in its file.
func DefaultMix() evaluator.SoundMix {
	return evaluator.SoundMix{Volume: prefixedVolume(fullVolume), FreqMul: 1, Plays: 1}
}

// OwnMix is how a sound of the character asked for without a prefix plays at percent of the volume: its data.volume
// counts, for those alone (playSound, v1.0.0, char.go:6459-6468).
func OwnMix(ctx *evaluator.Context, percent int) evaluator.SoundMix {
	return evaluator.SoundMix{Volume: ownVolume(ctx, percent), FreqMul: 1, Plays: 1}
}

// prefixedVolume and ownVolume are the volume, in 256ths, of a sound at percent.
func prefixedVolume(percent int) int {
	return heldVolume(heldPercent(percent) * 64 / 25)
}

func ownVolume(ctx *evaluator.Context, percent int) int {
	return heldVolume(ctx.Consts.Lookup("data.volume").Int() * heldPercent(percent) / 100)
}

func heldPercent(percent int) int { return min(max(percent, -25600), 25600) }

func heldVolume(volume int) int { return min(max(volume, 0), maxVolume) }

// playSndMix reads how the sound of a PlaySnd plays, its parameters evaluated in the compiler's order: the match's next
// draws of Random depend on it (playSnd, v1.0.0, compiler_functions.go:378-429, and playSnd.Run, bytecode.go:5103-5183).
func playSndMix(ctrl cns.Controller, runner, on *evaluator.Context, prefixed bool, channel int) (evaluator.SoundMix, error) {
	mix := DefaultMix()
	mix.StopOnGetHit = channel == 0
	percent, scaled, loops, count := fullVolume, false, false, 0
	params := []struct {
		name string
		read func(v evaluator.Value)
	}{
		{"pan", func(v evaluator.Value) { mix.Pan = v.Float() }},
		{"abspan", func(v evaluator.Value) { mix.Pan, mix.AbsPan = v.Float(), true }},
		{"volume", func(v evaluator.Value) { percent += int(float64(v.Int()) * (25.0 / 128.0)) }},
		{"volumescale", func(v evaluator.Value) { percent, scaled = v.Int(), true }},
		{"freqmul", func(v evaluator.Value) { mix.FreqMul = min(max(v.Float(), 0.01), 5) }},
		{"loop", func(v evaluator.Value) { loops = v.Bool() }},
		{"priority", func(v evaluator.Value) { mix.Priority = v.Int() }},
		{"loopstart", func(v evaluator.Value) { mix.LoopStart = v.Int() }},
		{"loopend", func(v evaluator.Value) { mix.LoopEnd = v.Int() }},
		{"startposition", func(v evaluator.Value) { mix.StartPosition = v.Int() }},
		{"loopcount", func(v evaluator.Value) { count = v.Int() }},
		{"stopongethit", func(v evaluator.Value) { mix.StopOnGetHit = v.Bool() }},
		{"stoponchangestate", func(v evaluator.Value) { mix.StopOnChangeState = v.Bool() }},
	}
	for _, p := range params {
		expr := ctrl.Parameters[p.name]
		// One left blank is ignored (compiler.go:6161-6165).
		if strings.TrimSpace(expr) == "" {
			continue
		}
		v, err := evaluator.EvaluateMut(expr, runner)
		if err != nil {
			return mix, fmt.Errorf("PlaySnd %s %q: %w", p.name, expr, err)
		}
		p.read(v)
	}
	switch {
	case count < 0:
		mix.Plays = -1
	case count > 0:
		mix.Plays = count
	case loops:
		mix.Plays = -1
		// A MUGEN character's volume does nothing on a sound that loops.
		if !scaled && !runner.RunsIkemenStates() {
			percent = fullVolume
		}
	}
	mix.Volume = ownVolume(on, percent)
	if prefixed {
		mix.Volume = prefixedVolume(percent)
	}
	// The abspan of a PlaySnd is in the common space (bytecode.go:5135-5138).
	mix.Pan = worldX(mix.Pan, on.Facing)
	if !mix.AbsPan {
		mix.Pan = match.ToCommon(mix.Pan, on.Scl())
	}
	return mix, nil
}

// applySndPan is sndPan.Run (v1.0.0, bytecode.go:11336-11363): the event of the channel (-1, all of them) and of the
// side its sounds go to, from the place of on whoever they were heard from. A sound asked for earlier in the tick
// starts there.
func applySndPan(ctrl cns.Controller, runner, on *evaluator.Context) error {
	event := eventOf("SndPan", ctrl, runner, []string{"channel", "pan", "abspan"})
	channel, pan, abs := -1, 0.0, false
	if v := event.Param("channel").Values; len(v) > 0 {
		channel = int(v[0])
	}
	if v := event.Param("pan").Values; len(v) > 0 {
		pan = v[0]
	}
	if v := event.Param("abspan").Values; len(v) > 0 {
		pan, abs = v[0], true
	}
	// Its abspan is in the character's own space, unlike a PlaySnd's.
	pan = match.ToCommon(worldX(pan, on.Facing), on.Scl())
	name := "pan"
	if abs {
		name = "abspan"
	}
	event.From = on.HelperSerial
	event.Params = []evaluator.EventParam{
		{Name: "channel", Values: []float64{float64(channel)}},
		{Name: name, Values: []float64{pan}},
	}
	giveEvent(runner, on, event)
	eachSoundOf(on, channel, func(s *evaluator.SoundEvent) {
		s.Mix.Pan, s.Mix.AbsPan = pan, abs
		s.AtOther = false
	})
	return nil
}

// applyModifySnd is modifySnd.Run (v1.0.0, bytecode.go:13217-13350): the event of the caller's sounds of the channel (-1,
// all of them) that play, with the volume, freqmul and priority to give them, each only when written. A sound asked for
// earlier in the tick starts with them.
// shortcut: the pan, the loop, the position and the stops are not read: each is reported in Unsupported.
func applyModifySnd(ctrl cns.Controller, runner, on *evaluator.Context) error {
	reportUnreadParams(ctrl, runner, "redirectid", "channel", "volume", "volumescale", "freqmul", "priority")
	written := eventOf("ModifySnd", ctrl, runner, []string{"channel", "volume", "volumescale", "freqmul", "priority"})
	value := func(name string) (float64, bool) {
		v := written.Param(name).Values
		if len(v) == 0 {
			return 0, false
		}
		return v[0], true
	}
	channel := -1.0
	if v, ok := value("channel"); ok {
		channel = v
	}
	event := evaluator.ControllerEvent{Type: written.Type, From: on.HelperSerial}
	give := func(name string, v float64) {
		event.Params = append(event.Params, evaluator.EventParam{Name: name, Values: []float64{v}})
	}
	give("channel", channel)
	volume, hasVolume := modifiedVolume(value, on)
	if hasVolume {
		give("volume", float64(volume))
	}
	speed, hasSpeed := value("freqmul")
	speed = min(max(speed, 0.01), 5)
	if hasSpeed {
		give("freqmul", speed)
	}
	priority, hasPriority := value("priority")
	if hasPriority {
		give("priority", priority)
	}
	giveEvent(runner, on, event)
	eachSoundOf(on, int(channel), func(s *evaluator.SoundEvent) {
		if hasVolume {
			s.Mix.Volume = volume
		}
		if hasSpeed {
			s.Mix.FreqMul = speed
		}
		if hasPriority {
			s.Mix.Priority = int(priority)
		}
	})
	return nil
}

// giveEvent reports an event for the fighter on: with the events of the runner when it is on, else with those of its
// player, marked with its own serial when it is a helper, where those of a player that has not acted yet, or has, are
// kept.
func giveEvent(runner, on *evaluator.Context, event evaluator.ControllerEvent) {
	if on == runner {
		runner.Events = append(runner.Events, event)
		return
	}
	event.From = on.HelperSerial
	player := on.Player()
	player.Events = append(player.Events, event)
}

// askSound lists a sound of the fighter on: in the sounds of its turn when it is the one that runs, in those of its
// player otherwise, whether on has acted or not.
func askSound(runner, on *evaluator.Context, event evaluator.SoundEvent) {
	if on == runner {
		runner.Sounds = append(runner.Sounds, event)
		return
	}
	player := on.Player()
	player.AskedSounds = append(player.AskedSounds, event)
}

// soundListsOf are the lists the sounds of the fighter on asked for this tick are in: those of its earlier turn, of its
// turn, and those another fighter asked of it in its player's.
func soundListsOf(on *evaluator.Context) [3]*[]evaluator.SoundEvent {
	return [3]*[]evaluator.SoundEvent{&on.TurnSounds, &on.Sounds, &on.Player().AskedSounds}
}

// isSoundOf is whether the sound is one of the fighter on, on the channel, or on any for a negative one
// (getOwnChannels, v1.0.0, char.go:6386-6396).
func isSoundOf(s *evaluator.SoundEvent, on *evaluator.Context, channel int) bool {
	return s.From == on.HelperSerial && (channel < 0 || s.Channel == channel)
}

// eachSoundOf calls do with each sound of the fighter on asked for this tick, on the channel, or on any for a negative
// one.
func eachSoundOf(on *evaluator.Context, channel int, do func(s *evaluator.SoundEvent)) {
	for _, list := range soundListsOf(on) {
		sounds := *list
		for i := range sounds {
			if isSoundOf(&sounds[i], on, channel) {
				do(&sounds[i])
			}
		}
	}
}

// modifiedVolume is the volume of a ModifySnd, in 256ths: volume 0 is 512, twice that of a PlaySnd, volumescale a percentage of
// the character's data.volume even for a sound that is not its own (v1.0.0, bytecode.go:13244-13251).
func modifiedVolume(value func(string) (float64, bool), ctx *evaluator.Context) (int, bool) {
	if scale, ok := value("volumescale"); ok {
		return heldVolume(ctx.Consts.Lookup("data.volume").Int() * int(scale) / fullVolume), true
	}
	if volume, ok := value("volume"); ok {
		return heldVolume(int((fullVolume + float64(int(volume))*(25.0/128.0)) * (128.0 / 25.0))), true
	}
	return 0, false
}
