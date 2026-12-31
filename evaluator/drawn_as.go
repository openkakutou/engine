package evaluator

import (
	"fmt"
)

// drawnAngle is Angle, XAngle or YAngle: the angle the fighter is drawn at, 0 while no AngleDraw draws it turned
// (v1.0.0, bytecode.go:3536-3541, 3704-3715).
func drawnAngle(name string) readFunc {
	return func(ctx *Context) Value {
		if !ctx.AngleDraw {
			return floatValue(0)
		}
		switch name {
		case "xangle":
			return floatValue(ctx.AngleX)
		case "yangle":
			return floatValue(ctx.AngleY)
		}
		return floatValue(ctx.Angle)
	}
}

// compileScale is Scale X, Y or Z: what AngleDraw scales the fighter by (v1.0.0, bytecode.go:3542-3555).
// shortcut: Z, the scale the depth gives, is always 1: fighters have no depth.
func compileScale(axis byte) code {
	if axis == 'z' {
		return constant(floatValue(1))
	}
	part := int(axis - 'x')
	return reading(func(ctx *Context) Value {
		if !ctx.AngleDraw {
			return floatValue(1)
		}
		return floatValue(ctx.AngleDrawScale[part])
	})
}

// compileOffset is Offset X or Y, what the Offset controller moves the drawing by (v1.0.0, bytecode.go:3556-3559).
func compileOffset(axis byte) code {
	if axis == 'z' {
		return failing(&UnknownTriggerError{Name: "offset"})
	}
	part := int(axis - 'x')
	return reading(func(ctx *Context) Value { return floatValue(ctx.toReader(ctx.DrawOffset[part])) })
}

// opaque is the alpha of a fighter no Trans changes (v1.0.0, char.go:11854).
var opaque = [2]int{255, 0}

// compileAlpha is Alpha source or Alpha dest, the alpha Trans draws the fighter with (v1.0.0, bytecode.go:3560-3563).
func compileAlpha(n callNode) code {
	name, err := onlyName(n)
	if err != nil {
		return failing(err)
	}
	part := 0
	switch name {
	case "source":
	case "dest":
		part = 1
	default:
		return failing(fmt.Errorf("evaluator: Alpha: unknown argument %q", name))
	}
	return reading(func(ctx *Context) Value {
		alpha := ctx.TransAlpha
		if ctx.Trans == "" {
			alpha = opaque
		}
		return intValue(float64(alpha[part]))
	})
}

// animPlayerNo is the number of the player whose animation the fighter shows, its own unless ChangeAnim2 gave it one of
// the owner of its state (v1.0.0, bytecode.go:3293-3294).
func (c *Context) animPlayerNo() int {
	if c.AnimFromOpponent {
		return c.StateOwner + 1
	}
	return c.selfSlot() + 1
}

// lastID is the last player id given: that of the last helper made, else of the last player (v1.0.0, system.go:2216-2254).
func (c *Context) lastID() int {
	run := c.runner()
	return lastPlayerID(run.presentSlots(), run.Team.Joined) + run.HelpersMade
}

// compileIkemenVersion is IkemenVersion(major|minor|patch) (v1.0.0, bytecode.go:3342-3347).
func compileIkemenVersion(n callNode) code {
	name, err := onlyName(n)
	if err != nil {
		return failing(err)
	}
	for part, known := range [...]string{"major", "minor", "patch"} {
		if name == known {
			return reading(func(ctx *Context) Value { return intValue(float64(ctx.IkemenVersion[part])) })
		}
	}
	return failing(fmt.Errorf("evaluator: IkemenVersion() expects major, minor or patch"))
}

// stateOwner is the player whose states the fighter runs: that of its own character, for a helper too, unless another
// sent it to one of its states (v1.0.0, char.go:4894-4897).
func (c *Context) stateOwner() (owner *Opponent, self bool) {
	slot := c.selfSlot()
	if c.InOpponentStates {
		slot = c.StateOwner
	}
	return playerRedirectTarget("player", slot+1, c)
}

// descendant is HelperIndex(index): the helpers the fighter made, and those they made in turn, in the order they were
// made; 0 or less is the fighter itself (getHelperChainIndex, v1.0.0, char.go:4932-4988).
func (c *Context) descendant(index int) (helper *Opponent, self bool) {
	if index <= 0 {
		return nil, true
	}
	helpers := c.runner().helpersOf(c.selfSlot())
	last := 0
	for ; index > 0; index-- {
		next := c.nextDescendant(helpers, last)
		if next == nil {
			return nil, false
		}
		helper, last = next, next.MadeOrder
	}
	if c.runner() != c {
		return helper, false
	}
	return c.helperWithLiveParent(helper), false
}

// nextDescendant is the first of the helpers made after the one of that order that descends from the fighter, one
// destroyed in this tick still being there (getHelperChainIndex, v1.0.0, char.go:4932-4988).
func (c *Context) nextDescendant(helpers []Opponent, after int) *Opponent {
	var next *Opponent
	for i := range helpers {
		h := &helpers[i]
		if h.MadeOrder <= after || !c.descends(h, helpers) {
			continue
		}
		if next == nil || h.MadeOrder < next.MadeOrder {
			next = h
		}
	}
	return next
}

// descends reports a helper of the same player that the fighter made, or that one it made did; every helper descends
// from the player.
func (c *Context) descends(h *Opponent, helpers []Opponent) bool {
	if !c.IsHelper {
		return true
	}
	if h.HelperSerial == c.HelperSerial {
		return false
	}
	for h != nil && !h.ParentIsOwner && h.ParentSnap != nil {
		serial := h.ParentSnap.HelperSerial
		if serial == c.HelperSerial {
			return true
		}
		h = helperOfSerial(helpers, serial)
	}
	return false
}

func helperOfSerial(helpers []Opponent, serial int) *Opponent {
	for i := range helpers {
		if helpers[i].HelperSerial == serial {
			return &helpers[i]
		}
	}
	return nil
}

// ref names the fighter.
func (c *Context) ref() TargetRef {
	return TargetRef{Slot: c.selfSlot(), Serial: c.HelperSerial}
}

// OwnName is the name of the fighter itself: that a helper was made with, or the character's.
func (c *Context) OwnName() string {
	if c.IsHelper {
		return c.MadeWith.Name
	}
	return c.Name
}

// DrawPlainly takes back what AngleDraw, Offset and Trans made of the fighter's drawing, which lasts a tick.
func (c *Context) DrawPlainly() {
	c.Trans, c.TransAlpha = "", [2]int{}
	c.AngleDraw, c.AngleDrawScale = false, [2]float64{1, 1}
	c.DrawOffset = [2]float64{}
}
