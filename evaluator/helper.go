package evaluator

// HelperSpawn is a Helper controller that ran: what the engine needs to
// create the helper (Ikemen GO helper.Run, bytecode.go:6161-6300; newHelper
// and helperInit, char.go:7156-7247). Pos is in the content's units (x
// forward, y down).
type HelperSpawn struct {
	ID, StateNo int
	// PosType is postype as written, lower-cased ("p1" when not given).
	PosType string
	Pos     [2]float64
	// Facing is -1 to face away from the spawner, else 1.
	Facing int
	Name   string
	// KeyCtrl is keyctrl: [0] reads the player's commands and runs state
	// -1, [1] runs -2, [2] runs -3 (char.go:12506-12527).
	KeyCtrl [3]bool
	// PauseMoveTime and SuperMoveTime let the helper move during a Pause
	// and a SuperPause.
	PauseMoveTime, SuperMoveTime int
	// Size is the size.* parameters the Helper wrote, by the name Const()
	// reads them under ("size.xscale", "size.head.pos.y"); the helper's own
	// constants, the root's for what it does not write.
	Size map[string]float64
	// OwnPal is ownpal: the helper has a PalFX of its own, where the others
	// share their maker's (bytecode.go:6189-6190, char.go:7221-7230). RemapPal
	// is remappal, {-1, 0} when not written (bytecode.go:6172).
	OwnPal   bool
	RemapPal [2]int
}
