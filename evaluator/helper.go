package evaluator

import "github.com/openkakutou/engine/v2/match"

// P2Place is what postype p2 reads of the P2 of the fighter whose Helper or Projectile controller ran: where it stood,
// which way it faced and the ratio of its space, as the controller ran. Valid is false for a fighter with no P2.
type P2Place struct {
	Valid    bool
	Position match.Position
	Facing   match.Facing
	Scl      float64
}

// PlaceOfP2 is the place of the fighter's P2 as it stands now.
func (c *Context) PlaceOfP2() P2Place {
	p2 := c.CurrentP2()
	if p2 == nil {
		return P2Place{}
	}
	return P2Place{Valid: true, Position: p2.Position, Facing: p2.Facing, Scl: p2.Scl()}
}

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
	// From and FromFacing are where the spawner stood and which way it faced
	// when the controller ran: the helper is placed from them, not from where
	// the spawner is when its tick ends (helperPos, char.go:7214-7215, 7256).
	From       match.Position
	FromFacing match.Facing
	// P2From is where the spawner's P2 stood when the controller ran, for postype p2 (helperPos, char.go:7260-7269).
	P2From P2Place
	// ScreenLeft and ScreenRight are the screen's edges as the controller ran, which
	// postype left, right, front and back count from.
	ScreenLeft, ScreenRight float64
	Name                    string
	// PlayerType is helpertype = player (isPlayerType, v1.0.0, char.go:5573-5575): see
	// Context.PlayerType.
	PlayerType bool
	// Params are those kept for HelperVar.
	Params HelperParams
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
	// RemapsBefore is how many of the spawner's PalRemapOps this tick ran before
	// the Helper controller: the remaps a helper with ownpal starts from.
	RemapsBefore int
	// OwnClsnScale is ownclsnscale: the helper's Clsn boxes are scaled by its
	// own size.xscale and size.yscale, where the others take its player's
	// (bytecode.go:6275-6276, char.go:8070-8082).
	OwnClsnScale bool
}
