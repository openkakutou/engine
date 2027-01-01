package evaluator

// ControllerEvent is a visual or feedback controller a fighter's states ran
// this tick (PalFX, Explod, EnvShake, ...), reported for the game to draw;
// the engine only records it (backlog item 052).
type ControllerEvent struct {
	Type   string       `json:"type"`
	Params []EventParam `json:"params"`
	// From is the HelperSerial of the helper the event is from or for (a StopSnd, a SndPan, a PalFX another fighter gave it), 0 for the player.
	From int `json:"from,omitempty"`
}

// EventParam is one parameter of a ControllerEvent: its text as written and,
// when every comma-separated part evaluated, the values.
type EventParam struct {
	Name   string    `json:"name"`
	Raw    string    `json:"raw"`
	Values []float64 `json:"values"`
}

// Param is the parameter name, the zero EventParam when the event has none.
func (e ControllerEvent) Param(name string) EventParam {
	for _, p := range e.Params {
		if p.Name == name {
			return p
		}
	}
	return EventParam{}
}

// Number is the first value of a parameter, def when it is not written.
func (e ControllerEvent) Number(name string, def float64) float64 {
	values := e.Param(name).Values
	if len(values) == 0 {
		return def
	}
	return values[0]
}

// EnvShake is a screen shake, Ikemen GO's EnvShake time, freq, ampl and
// phase (a HitDef's fall.envshake.*).
type EnvShake struct {
	Time       int
	Freq, Ampl float64
	Phase      float64
	// PhaseWritten is that Phase is written: else it is 0 (as v1.0.0's NaN reads) and ShakePhase picks the default from
	// the frequency, when the shake runs (char.go:799, 11130; bytecode.go:1099-1112, 11115-11127).
	PhaseWritten bool
}

// ShakePhase is the phase the shake starts at: the one written, else 90 from a frequency of 90 on and 0 below
// (setDefaultPhase, v1.0.0, system.go:6700-6708).
func (e EnvShake) ShakePhase() float64 {
	if e.PhaseWritten {
		return e.Phase
	}
	if e.Freq >= 90 {
		return 90
	}
	return 0
}
