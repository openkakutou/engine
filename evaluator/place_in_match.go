package evaluator

import "github.com/openkakutou/engine/v2/match"

// index is the rank of the fighter, from 0, among the players and the helpers in the order they were made, those that
// are destroyed left out (indexTrigger, v1.0.0, char.go:5009-5028); -1 for a destroyed one.
func (c *Context) index() int {
	if c.Destroyed {
		return -1
	}
	run := c.runner()
	rank := 0
	for slot := range match.MaxPlayers {
		_, _, present := run.rootAt(slot)
		if !present {
			continue
		}
		if !c.IsHelper && slot == c.selfSlot() {
			return rank
		}
		rank++
	}
	return rank + run.helpersMadeBefore(c.MadeOrder)
}

// helpersMadeBefore counts the live helpers of every player made before the one of that order.
func (c *Context) helpersMadeBefore(order int) int {
	count := 0
	for slot := range match.MaxPlayers {
		for _, helper := range c.helpersOf(slot) {
			if !helper.Destroyed && helper.MadeOrder < order {
				count++
			}
		}
	}
	return count
}

// helpersOf are the helpers of the player of that slot, none for an empty one.
func (c *Context) helpersOf(slot int) []Opponent {
	other, isSelf, present := c.rootAt(slot)
	if !present {
		return nil
	}
	if isSelf {
		return c.Helpers
	}
	return other.Helpers
}

// helperOfRank is the live helper with rank others made before it, nil for none.
func (c *Context) helperOfRank(rank int) *Opponent {
	for slot := range match.MaxPlayers {
		helpers := c.helpersOf(slot)
		for i := range helpers {
			if !helpers[i].Destroyed && c.helpersMadeBefore(helpers[i].MadeOrder) == rank {
				return &helpers[i]
			}
		}
	}
	return nil
}

// compileLocalCoord is LocalCoord X or Y: the space the fighter's character is written in, whoever reads it
// (v1.0.0, bytecode.go:3408-3411).
func compileLocalCoord(axis byte) code {
	switch axis {
	case 'x':
		return reading(func(ctx *Context) Value {
			width, _ := ctx.Consts.Localcoord()
			return intValue(float64(width))
		})
	case 'y':
		return reading(func(ctx *Context) Value {
			_, height := ctx.Consts.Localcoord()
			return intValue(float64(height))
		})
	}
	return failing(&UnknownTriggerError{Name: "localcoord"})
}

// depthToBound is how far the fighter is from an edge of the stage's depth: the top one, or the bottom one (topBoundDist
// and botBoundDist, v1.0.0, char.go:5328-5330, 6353-6355).
// shortcut: fighters have no depth: they stand at 0.
func depthToBound(ctx *Context, isTop bool) Value {
	stage := ctx.runner().MatchInfo.Stage
	if stage == nil {
		return floatValue(0)
	}
	edge := stage.Numbers["playerinfo.botbound"]
	if isTop {
		edge = 0 - stage.Numbers["playerinfo.topbound"]
	}
	distance := float32(edge) * stage.scl() / float32(ctx.Scl())
	return floatValue(ctx.toReader(float64(distance)))
}
