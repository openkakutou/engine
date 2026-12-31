package evaluator

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// Ikemen GO v1.0.0, char.go:11997-12015: the end of an action gives the body of the state type the
// fighter has then, and drops what no controller wrote in it.
func TestBody_Settle_KeepsOnlyWhatTheActionWrote(t *testing.T) {
	var b Body
	b.Begin()
	b.SetWidth('S', [2]float64{5, 6})
	b.SetHeight([2]float64{7, 8})
	b.SetEdge([2]float64{1, 2})
	b.Settle('A')
	if b.StateType != 'S' || b.Width != [2]float64{5, 6} || b.Height != [2]float64{7, 8} || b.Edge != [2]float64{1, 2} {
		t.Errorf("after the action that wrote them: %+v, want what it wrote, in the state type it had then", b)
	}
	// Until the next action ends, nothing changes.
	b.Begin()
	if b.StateType != 'S' || b.Width != [2]float64{5, 6} || b.Edge != [2]float64{1, 2} {
		t.Errorf("as the next action begins: %+v, want no change yet", b)
	}
	b.Settle('A')
	if b != (Body{StateType: 'A'}) {
		t.Errorf("after an action that wrote nothing: %+v, want the bare body in the air", b)
	}
}

// Each of the three has its own flag (CSF_width, CSF_height, CSF_widthedge).
func TestBody_Settle_DropsEachPartOnItsOwn(t *testing.T) {
	full := Body{StateType: 'S', Width: [2]float64{5, 6}, Height: [2]float64{7, 8}, Edge: [2]float64{1, 2}}
	b := full
	b.SetEdge([2]float64{3, 4})
	b.Settle('A')
	if want := [2]float64{3, 4}; b.Edge != want || b.Width != [2]float64{} || b.Height != [2]float64{} || b.StateType != 'A' {
		t.Errorf("%+v, want the edge widths alone, %v, in the air", b, want)
	}
}

// A second settling without a Begin between, as in a pause, still keeps what the last action wrote.
func TestBody_Settle_InAPause_KeepsTheWidthsOfTheLastAction(t *testing.T) {
	var b Body
	b.Begin()
	b.SetWidth('S', [2]float64{5, 6})
	b.Settle('S')
	b.Settle('A')
	if b.StateType != 'S' || b.Width != [2]float64{5, 6} {
		t.Errorf("%+v, want the widths written before the pause", b)
	}
}

// Before its first action a fighter stands.
func TestBody_Widths_OfAFighterThatHasNotActed_AreTheStandingOnes(t *testing.T) {
	var b Body
	front, back := b.Widths(sizeConsts(t), 1)
	if front != 20 || back != 10 {
		t.Errorf("widths %v and %v, want the ground ones, 20 and 10", front, back)
	}
}

// The constants are in the character's own space and what the controllers add in the one of the state
// it runs (coordRatio, char.go:7786-7794): 20 of a 320-wide character is 40 in a 640-wide one's states.
func TestBody_Widths_InTheStatesOfAnotherSpace_ScaleTheConstantsAlone(t *testing.T) {
	b := Body{StateType: 'S', Width: [2]float64{10, 0}, Height: [2]float64{4, 1}}
	front, back := b.Widths(sizeConsts(t), 0.5)
	if front != 2*20+10 || back != 2*10 {
		t.Errorf("widths %v and %v, want 50 and 20", front, back)
	}
	above, below := b.Heights(sizeConsts(t), 0.5)
	if above != 2*60+4 || below != 1 {
		t.Errorf("heights %v and %v, want 124 and 1", above, below)
	}
}

// stateChange1, char.go:6594-6608: the lengths follow the fighter into the new space.
func TestFollowStateOwner_RescalesTheBody(t *testing.T) {
	ctx := Context{Consts: constantsOfWidth(t, 320), InOpponentStates: true, StateOwner: 1,
		StateOwnerCharacter: OwnerCharacter{Consts: constantsOfWidth(t, 640)}}
	ctx.Body = Body{StateType: 'S', Width: [2]float64{10, 0}, Height: [2]float64{0, 3}, Edge: [2]float64{5, 6}}
	ctx.FollowStateOwner()
	want := Body{StateType: 'S', Width: [2]float64{20, 0}, Height: [2]float64{0, 6}, Edge: [2]float64{10, 12}}
	if ctx.Scl() != 0.5 || ctx.Body != want {
		t.Errorf("space %v, body %+v, want 0.5 and %+v", ctx.Scl(), ctx.Body, want)
	}
}

// What P2BodyDist reads is the body, not the state type of the moment: a fighter that lands is still as
// wide as in the air until its next action ends.
func TestEval_P2BodyDistX_ReadsTheBodyNotTheStateType(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 100, match.FacingLeft)
	ctx.P2.Body.StateType, ctx.P2.StateType = 'A', 'S'
	if got := evalFloat(t, "P2BodyDist X", ctx); got != 100-20-7 {
		t.Errorf("P2BodyDist X = %v, want 73 (their front in the air is 7)", got)
	}
}

// A box turned inside out by a Width of negative numbers has its sides swapped, for the push and for the body
// distances alike (sizeToBox, v1.0.0, char.go:10185-10198, read at 9026-9047).
func TestBody_WidthsAndHeights_OfABoxInsideOut_AreSwapped(t *testing.T) {
	b := Body{StateType: 'S', Width: [2]float64{-50, -50}, Height: [2]float64{-70, 3}}
	front, back := b.Widths(sizeConsts(t), 1)
	// 20 - 50 = -30 in front and 10 - 50 = -40 behind: from 40 to -30, put right from -30 to 40.
	if front != 40 || back != 30 {
		t.Errorf("widths %v and %v, want 40 and 30", front, back)
	}
	// 60 - 70 = -10 above and 3 below: the top is 10 under the feet, the bottom 3 under them.
	above, below := b.Heights(sizeConsts(t), 1)
	if above != -3 || below != 10 {
		t.Errorf("heights %v and %v, want -3 and 10", above, below)
	}
}

func TestEval_P2BodyDistX_OfABoxInsideOut_ReadsItsSwappedFront(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 100, match.FacingLeft)
	ctx.Body.Width = [2]float64{-50, -50}
	if got := evalFloat(t, "P2BodyDist X", ctx); got != 100-40-20 {
		t.Errorf("P2BodyDist X = %v, want 40", got)
	}
}
