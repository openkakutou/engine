package input

// shiftDirections is how many directions come before the buttons in the index of a ShiftInput key.
const shiftDirections = 4

// Shifted is the keys with the ShiftInput pairs applied, each a source and a destination by index (U, D, L, R, then the
// buttons a b c x y z s d w m), a destination below 0 being none: a key held whose source has a pair is held as its
// destination instead, the others stay (input.go:2767-2790). The keys given are left as they were.
func (in TickInput) Shifted(pairs [][2]int) TickInput {
	if len(pairs) == 0 {
		return in
	}
	var held, shifted [shiftDirections + len(buttonLetters)]bool
	held[0], held[1], held[2], held[3] = in.Up, in.Down, in.Left, in.Right
	for i := range buttonLetters {
		held[shiftDirections+i] = in.Buttons[buttonLetters[i:i+1]]
	}
	for i, down := range held {
		if !down {
			continue
		}
		dst := i
		for _, pair := range pairs {
			if pair[0] == i {
				dst = pair[1]
			}
		}
		if dst >= 0 && dst < len(shifted) {
			shifted[dst] = true
		}
	}
	out := TickInput{Up: shifted[0], Down: shifted[1], Left: shifted[2], Right: shifted[3]}
	for i := range buttonLetters {
		if shifted[shiftDirections+i] {
			if out.Buttons == nil {
				out.Buttons = map[string]bool{}
			}
			out.Buttons[buttonLetters[i:i+1]] = true
		}
	}
	return out
}
