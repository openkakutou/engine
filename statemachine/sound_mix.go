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
func playSndMix(ctrl cns.Controller, ctx *evaluator.Context, prefixed bool, channel int) (evaluator.SoundMix, error) {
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
		v, err := evaluator.EvaluateMut(expr, ctx)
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
		if !scaled && !ctx.RunsIkemenStates() {
			percent = fullVolume
		}
	}
	mix.Volume = ownVolume(ctx, percent)
	if prefixed {
		mix.Volume = prefixedVolume(percent)
	}
	// The abspan of a PlaySnd is in the common space (bytecode.go:5135-5138).
	mix.Pan = worldX(mix.Pan, ctx.Facing)
	if !mix.AbsPan {
		mix.Pan = match.ToCommon(mix.Pan, ctx.Scl())
	}
	return mix, nil
}

// applySndPan is sndPan.Run (v1.0.0, bytecode.go:11336-11363): the event of the channel (-1, all of them) and of the
// side its sounds go to, from the caller's place whoever they were heard from. A sound asked for earlier in the tick
// starts there.
// shortcut: redirectid is not read, the sounds are the caller's.
func applySndPan(ctrl cns.Controller, ctx *evaluator.Context) error {
	event := eventOf("SndPan", ctrl, ctx, []string{"channel", "pan", "abspan"})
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
	pan = match.ToCommon(worldX(pan, ctx.Facing), ctx.Scl())
	name := "pan"
	if abs {
		name = "abspan"
	}
	event.From = ctx.HelperSerial
	event.Params = []evaluator.EventParam{
		{Name: "channel", Values: []float64{float64(channel)}},
		{Name: name, Values: []float64{pan}},
	}
	ctx.Events = append(ctx.Events, event)
	for _, sounds := range [][]evaluator.SoundEvent{ctx.TurnSounds, ctx.Sounds} {
		for i := range sounds {
			if channel < 0 || sounds[i].Channel == channel {
				sounds[i].Mix.Pan, sounds[i].Mix.AbsPan = pan, abs
				sounds[i].AtOther = false
			}
		}
	}
	return nil
}

// applyModifySnd is modifySnd.Run (v1.0.0, bytecode.go:13217-13350): the event of the caller's sounds of the channel (-1,
// all of them) that play, with the volume, freqmul and priority to give them, each only when written. A sound asked for
// earlier in the tick starts with them.
// shortcut: the pan, the loop, the position and the stops are not read, nor redirectid: each is reported in Unsupported.
func applyModifySnd(ctrl cns.Controller, ctx *evaluator.Context) error {
	reportUnreadParams(ctrl, ctx, "channel", "volume", "volumescale", "freqmul", "priority")
	written := eventOf("ModifySnd", ctrl, ctx, []string{"channel", "volume", "volumescale", "freqmul", "priority"})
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
	event := evaluator.ControllerEvent{Type: written.Type, From: ctx.HelperSerial}
	give := func(name string, v float64) {
		event.Params = append(event.Params, evaluator.EventParam{Name: name, Values: []float64{v}})
	}
	give("channel", channel)
	volume, hasVolume := modifiedVolume(value, ctx)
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
	ctx.Events = append(ctx.Events, event)
	for _, sounds := range [][]evaluator.SoundEvent{ctx.TurnSounds, ctx.Sounds} {
		for i := range sounds {
			if channel >= 0 && sounds[i].Channel != int(channel) {
				continue
			}
			mix := &sounds[i].Mix
			if hasVolume {
				mix.Volume = volume
			}
			if hasSpeed {
				mix.FreqMul = speed
			}
			if hasPriority {
				mix.Priority = int(priority)
			}
		}
	}
	return nil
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
