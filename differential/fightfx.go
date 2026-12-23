package differential

// ikemenFightFx are the actions of the data/fightfx.air of the Ikemen GO
// build the traces are recorded on (the nightly's own, read from its folder on
// 2026-12-23): the F animations an Explod can make there. The engine does not
// load the file, so the run is told its numbers (FighterProgram.CommonAnims).
var ikemenFightFx = []int{0, 1, 2, 3, 10, 11, 12, 40, 60, 61, 62, 70, 71, 72, 100, 101, 102, 120, 130}

// commonAnims is ikemenFightFx as the set the engine reads.
func commonAnims() map[int]bool {
	anims := make(map[int]bool, len(ikemenFightFx))
	for _, n := range ikemenFightFx {
		anims[n] = true
	}
	return anims
}
