package evaluator

// PalFXOp is one PalFX parameter a controller writes: a scalar (time, color, hue,
// invertall, invertblend) or a list (add, mul, sinadd, sinmul, sincolor, sinhue).
type PalFXOp struct {
	Key    string
	Scalar float64
	List   []int
}

// ApplyPalFXOp stores op in pf, the other parameters staying as they are
// (palFX.runSub, bytecode.go:6528-6597).
func ApplyPalFXOp(pf *PalFX, op PalFXOp) {
	if op.List != nil {
		setPalFXList(pf, op.Key, op.List)
		return
	}
	setPalFXScalar(pf, op.Key, op.Scalar)
}

// setPalFXScalar stores the single-valued parameter key.
func setPalFXScalar(pf *PalFX, key string, v float64) {
	switch key {
	case "time":
		pf.Time = int(v)
	case "color":
		pf.Color = float64(float32(v) / 256)
	case "hue":
		pf.Hue = float64(float32(v) / 512)
	case "invertall":
		pf.InvertAll = v != 0
	case "invertblend":
		pf.InvertBlend = min(max(int(v), -1), 2)
	}
}

// setPalFXList stores the list parameter key. For the sin ones a negative
// cycle time is its absolute value and turns the values over; a missing cycle
// time leaves the one there was (bytecode.go:6544-6591).
func setPalFXList(pf *PalFX, key string, values []int) {
	switch key {
	case "add":
		copy(pf.Add[:], values)
	case "mul":
		copy(pf.Mul[:], values)
	case "sinadd":
		pf.SinAdd, pf.CycleTime[0] = sinValues(values, 3, pf.CycleTime[0])
	case "sinmul":
		pf.SinMul, pf.CycleTime[1] = sinValues(values, 3, pf.CycleTime[1])
	case "sincolor":
		sin, cycle := sinValues(values, 1, pf.CycleTime[2])
		pf.SinColor, pf.CycleTime[2] = sin[0], cycle
	case "sinhue":
		sin, cycle := sinValues(values, 1, pf.CycleTime[3])
		pf.SinHue, pf.CycleTime[3] = sin[0], cycle
	}
}

// sinValues splits a sin parameter into its n amplitudes and its cycle time,
// the amplitudes turned over for a negative cycle time.
func sinValues(values []int, n, cycle int) ([3]int, int) {
	side := 1
	if len(values) > n {
		cycle = values[n]
		if cycle < 0 {
			cycle = -cycle
			side = -1
		}
	}
	var amplitudes [3]int
	for i := 0; i < n; i++ {
		amplitudes[i] = values[i] * side
	}
	return amplitudes, cycle
}
