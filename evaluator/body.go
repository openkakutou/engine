package evaluator

import "github.com/openkakutou/engine/v2/match"

// Body is how much room a fighter takes, as its last action left it: the box that pushes the
// other fighters and gives P2BodyDist, and its widths against the edges of the screen. It is
// settled at the end of each action, so until then everyone, the fighter itself included,
// reads the one of the action before: a fighter that lands keeps its width in the air for that
// tick (Ikemen GO v1.0.0's sizeWidth, sizeHeight and edgeWidth, char.go:7786-7820,
// 11997-12015). The lengths are in the space of the state the fighter runs.
type Body struct {
	// StateType is the state type whose constants give the widths, 0 for a fighter that has not
	// acted yet, which stands.
	StateType byte
	// Width is what a Width controller adds in front and behind, Height what a Height one adds
	// above and below, Edge the front and back widths a Width one gives against the screen.
	Width, Height, Edge [2]float64
	// widthSet, heightSet and edgeSet say that a controller wrote them since the fighter last
	// began an action out of a hit pause (CSF_width, CSF_height, CSF_widthedge): Settle then
	// leaves them.
	widthSet, heightSet, edgeSet bool
}

// SetWidth is a Width controller's player widths, for a fighter of that state type (setWidth).
func (b *Body) SetWidth(stateType byte, widths [2]float64) {
	b.StateType, b.Width, b.widthSet = stateType, widths, true
}

// SetHeight is a Height controller's heights (setHeight).
func (b *Body) SetHeight(heights [2]float64) {
	b.Height, b.heightSet = heights, true
}

// SetEdge is a Width controller's edge widths (setWidthEdge).
func (b *Body) SetEdge(widths [2]float64) {
	b.Edge, b.edgeSet = widths, true
}

// Begin starts an action out of a hit pause and of a pause: what the controllers wrote before
// holds until Settle, which no longer keeps it (specialFlag, char.go:11787-11788).
func (b *Body) Begin() {
	b.widthSet, b.heightSet, b.edgeSet = false, false, false
}

// Settle ends an action out of a hit pause, in a pause too: the body is the one of the state type
// the fighter has now, with only what its controllers wrote in the action (char.go:11997-12015).
func (b *Body) Settle(stateType byte) {
	if !b.widthSet {
		b.StateType, b.Width = stateType, [2]float64{}
	}
	if !b.heightSet {
		b.Height = [2]float64{}
	}
	if !b.edgeSet {
		b.Edge = [2]float64{}
	}
}

// rescale is the body in another space, its lengths times ratio (stateChange1, char.go:6594-6608).
func (b *Body) rescale(ratio float32) {
	for _, lengths := range []*[2]float64{&b.Width, &b.Height, &b.Edge} {
		lengths[0], lengths[1] = scaled(lengths[0], ratio), scaled(lengths[1], ratio)
	}
}

// Widths are the widths of the push box of a fighter of these constants, in front and behind,
// in the space of ratio scl. shortcut: the crouch and down boxes (crouch.sizebox, down.sizebox) are
// not read by Constants, so C and L take the stand box, which is Ikemen GO's default for them
// (char.go:4072-4076).
func (b *Body) Widths(consts *Constants, scl float64) (front, back float64) {
	frontName, backName := "size.ground.front", "size.ground.back"
	if b.StateType == 'A' {
		frontName, backName = "size.air.front", "size.air.back"
	}
	base := float64(consts.RawLocalScl())
	front = match.Rescale(consts.Lookup(frontName).Float(), base, scl) + b.Width[0]
	back = match.Rescale(consts.Lookup(backName).Float(), base, scl) + b.Width[1]
	return rightWayOut(front, back)
}

// Heights are how far the push box goes above and below the fighter's feet, as Widths.
func (b *Body) Heights(consts *Constants, scl float64) (above, below float64) {
	base := float64(consts.RawLocalScl())
	above = match.Rescale(consts.Lookup("size.height").Float(), base, scl) + b.Height[0]
	return rightWayOut(above, b.Height[1])
}

// rightWayOut gives the two sides of a box, each how far it goes its own way, swapped when their
// controllers turned it inside out (sizeToBox, v1.0.0, char.go:10185-10198).
func rightWayOut(ahead, behind float64) (float64, float64) {
	if -behind > ahead {
		return -behind, -ahead
	}
	return ahead, behind
}
