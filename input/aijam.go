package input

// AIJam is the button jamming of a computer player in Ikemen GO (AiInput,
// input.go:1941-2013): a direction and each button are held for a random time
// that starts by chance, drawn from the match's random numbers. It is the
// inputs of a fighter whose runtime asks for it (FighterRuntime.JamAI), so that
// the draws come in the sequence of the real program. The counters are the
// fields of AiInput.
type AIJam struct {
	dir, dirt, at, bt, ct, xt, yt, zt, st, dt, wt int32
}

// Update is AiInput.Update: fighting is the round being fought (sys.intro 0),
// outside which nothing is drawn and every counter is cleared. rand is Ikemen
// GO's Rand(min, max) on the match's seed.
func (j *AIJam) Update(level float32, fighting bool, rand func(lo, hi int32) int32) {
	if !fighting {
		*j = AIJam{}
		return
	}
	chance, time := int32(15), int32(60)
	jam := func(t *int32) bool {
		*t--
		if *t <= 0 {
			if rand(1, chance) == 1 {
				*t = rand(1, time)
				return true
			}
			*t = 0
		}
		return false
	}
	if jam(&j.dirt) {
		j.dir = rand(0, 7)
	}
	chance, time = int32((-11.25*level+165)*7), 30
	jam(&j.at)
	jam(&j.bt)
	jam(&j.ct)
	jam(&j.xt)
	jam(&j.yt)
	jam(&j.zt)
	jam(&j.dt)
	jam(&j.wt)
	chance = 3600
	jam(&j.st)
}

// Input is the keys the jam holds: its direction, one of 8 (0 up, 1 up right,
// 2 right ... 7 up left, turning clockwise), and the buttons.
func (j *AIJam) Input() TickInput {
	held := j.dirt != 0
	in := TickInput{
		Up:    held && (j.dir == 7 || j.dir == 0 || j.dir == 1),
		Down:  held && (j.dir == 3 || j.dir == 4 || j.dir == 5),
		Left:  held && (j.dir == 5 || j.dir == 6 || j.dir == 7),
		Right: held && (j.dir == 1 || j.dir == 2 || j.dir == 3),
	}
	buttons := map[string]bool{"a": j.at != 0, "b": j.bt != 0, "c": j.ct != 0, "x": j.xt != 0, "y": j.yt != 0, "z": j.zt != 0, "s": j.st != 0, "d": j.dt != 0, "w": j.wt != 0}
	in.Buttons = buttons
	return in
}
