package evaluator

// ExplodSpawn is an Explod controller that ran (Ikemen GO explod.Run,
// bytecode.go:6773-7074, defaults initFromChar char.go:1885-1930): what the
// engine needs to make the explod. Positions and velocities are in the
// content's units (x forward, y down).
type ExplodSpawn struct {
	ID, Anim int
	// Common is an F anim, the common fightfx's.
	Common bool
	// PosType is postype as written, lower-cased ("p1" when not given, ""
	// for "none").
	PosType string
	// Space is the space parameter, "stage" or "screen"; "" when it is not
	// given or is none (Ikemen GO then takes it from the postype).
	Space           string
	Pos, Vel, Accel [2]float64
	// Scale is the drawing scale, 1,1 by default.
	Scale [2]float64
	// Trans is the trans type, lower-cased ("" for the animation's own
	// blend); Alpha its source and destination weights (0-255).
	Trans           string
	Alpha           [2]int
	Facing, VFacing int
	BindTime        int
	RemoveTime      int
	SprPriority     int
	OnTop           bool
	RemoveOnGetHit  bool
	// MovesInPause is a supermove, supermovetime or pausemovetime: the explod
	// goes on during a pause.
	MovesInPause bool
}

// ExplodRemoval is a RemoveExplod that ran: the fighter's explods with that
// id, every one for -1.
type ExplodRemoval struct{ ID int }

// ExplodModification is a ModifyExplod that ran (bytecode.go modifyExplod.Run,
// 7158-7560): the fighter's explods with ID (every one for -1) take the
// parameters it wrote. Set* tells which.
type ExplodModification struct {
	ExplodSpawn
	SetPosType, SetFacing, SetVFacing, SetPos, SetVel, SetAccel bool
	SetBindTime, SetRemoveTime, SetSprPriority, SetOnTop        bool
	SetRemoveOnGetHit, SetAnim, SetMovesInPause, SetScale       bool
	SetTrans                                                    bool
	// SetSpace is a space the character may change; ResetPlacement is a MUGEN
	// character's postype, which clears the explod's place, velocity and space
	// before the modification (bytecode.go:7741-7782).
	SetSpace, ResetPlacement bool
	// Relative makes bindtime and removetime count from the explod's age
	// (an Ikemen GO character).
	Relative bool
	// PosOffset is the random draw of the controller's random parameter, added
	// to each modified explod's position after pos (bytecode.go:7276-7297).
	PosOffset [2]float64
}
