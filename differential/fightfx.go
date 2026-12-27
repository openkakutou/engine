package differential

// ikemenFightFx are the actions of the data/fightfx.air of the Ikemen GO v1.0.0
// the traces are recorded on, with the ticks each lasts (read from its zip on
// 2026-12-27; the actions are the nightly's too): the F animations an Explod can
// make there. The engine does not load the file, so the run is told them
// (FighterProgram.CommonAnims and CommonAnimLengths).
var ikemenFightFx = map[int]int{
	0: 14, 1: 14, 2: 14, 3: 17, 10: 20, 11: 18, 12: 18, 40: 12, 60: 10, 61: 10, 62: 17, 70: 15, 71: 15, 72: 15,
	100: 30, 101: 31, 102: 31, 120: 27, 130: 22,
}

// commonAnims is the numbers of ikemenFightFx as the set the engine reads.
func commonAnims() map[int]bool {
	anims := make(map[int]bool, len(ikemenFightFx))
	for number := range ikemenFightFx {
		anims[number] = true
	}
	return anims
}
