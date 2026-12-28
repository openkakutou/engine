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

// ikemenGoFx are those of data/gofx/gofx.air in the same zip, that tag.zss and others make with GO before the number.
var ikemenGoFx = map[int]int{
	5300: 1, 5301: 1, 5302: 1, 5303: 1, 5304: 1, 5305: 1, 5306: 1, 5307: 1, 5308: 1, 5400: 32, 5401: 32,
	5402: 32, 5410: 16, 5600: 76, 5601: 76, 5602: 76, 5603: 76, 5604: 76, 5605: 76, 5606: 76, 5607: 76,
	5608: 76,
}

// commonAnims is the numbers of ikemenFightFx as the set the engine reads.
func commonAnims() map[int]bool {
	anims := make(map[int]bool, len(ikemenFightFx))
	for number := range ikemenFightFx {
		anims[number] = true
	}
	return anims
}
