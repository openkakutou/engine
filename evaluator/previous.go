package evaluator

// ChangeStateType makes letter the state type (changeStateType, v1.0.0, char.go:3193-3196).
func (c *Context) ChangeStateType(letter byte) {
	c.PrevStateType = c.StateType
	c.StateType = letter
}

// ChangeMoveType makes letter the move type (changeMoveType, v1.0.0, char.go:3198-3201).
func (c *Context) ChangeMoveType(letter byte) {
	c.PrevMoveType = c.MoveType
	c.MoveType = letter
}

// EnterMoveType makes letter the move type of the state entered: after a hit, the previous one stays that of before the
// hit (StateBytecode.init, v1.0.0, bytecode.go:15533-15540).
func (c *Context) EnterMoveType(letter byte) {
	if c.KeepPrevMoveType {
		c.MoveType = letter
		return
	}
	c.ChangeMoveType(letter)
}

// ChangeAnim starts the animation number, the opponent's or the fighter's own (changeAnimEx, v1.0.0, char.go:4648-4665).
func (c *Context) ChangeAnim(number int, fromOpponent bool) {
	c.PrevAnim = c.Anim
	c.Anim = number
	c.AnimFromOpponent = fromOpponent
	c.AnimElapsed = 0
	c.RefreshClsnScale()
}
