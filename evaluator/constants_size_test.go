package evaluator

import "testing"

// A helper's size.* parameters replace its constants for itself alone
// (bytecode.go:6191-6226, h.size), the root's table stays as it was.
func TestConstants_WithSize_ReplacesTheSizeConstantsOfTheCopyOnly(t *testing.T) {
	root := newDefaultConstants()
	helper := root.WithSize(map[string]float64{"size.xscale": 0.5, "size.ground.front": 40, "size.weight": 77.9})
	x, y := helper.Scales()
	if x != 0.5 || y != 1 {
		t.Errorf("helper scales = %v, %v, want 0.5, 1", x, y)
	}
	if v := helper.Lookup("size.ground.front"); v.Float() != 40 {
		t.Errorf("helper size.ground.front = %v, want 40", v.Float())
	}
	if v := helper.Lookup("size.weight"); v.Int() != 77 {
		t.Errorf("helper size.weight = %v, want 77 (an integer constant)", v.Float())
	}
	rx, _ := root.Scales()
	if rx != 1 || root.Lookup("size.ground.front").Float() == 40 {
		t.Errorf("the root's constants changed: xscale %v, ground.front %v", rx, root.Lookup("size.ground.front").Float())
	}
}

// A fighter or helper is drawn at the ratio of its character's localcoord
// times its own size.xscale and size.yscale: 640 wide is 0.5, an xscale of 2
// makes 1 along x and 0.5 along y.
func TestContext_DrawScale_IsTheRatioTimesTheOwnSize(t *testing.T) {
	ctx := Context{Consts: DefaultConstantsAt(640, 480).WithSize(map[string]float64{"size.xscale": 2})}
	if got := ctx.DrawScale(); got != [2]float64{1, 0.5} {
		t.Errorf("draw scale = %v, want [1 0.5]", got)
	}
}
