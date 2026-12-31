package evaluator

import (
	"math"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// localcoordConstants is the constants table of a character whose [Info]
// localcoord is width by height, with the given constants file text.
func localcoordConstants(t *testing.T, width, height int, text string) *Constants {
	t.Helper()
	c, err := ParseConstantFilesAt(width, height, strings.NewReader(text))
	if err != nil {
		t.Fatalf("ParseConstantFilesAt(%d, %d): %v", width, height, err)
	}
	return c
}

// char.go:8128-8187: with a localcoord of 640, every default length is
// multiplied by 1 / rawlocalscl = 640 / 320 = 2, written in its own coordinates
// as the character is. Numbers worked by hand from the defaults of
// char.go:391-418 and :477-556.
func TestConstants_WidthOf640_DoublesTheDefaultLengthsOnly(t *testing.T) {
	c := localcoordConstants(t, 640, 480, "")
	want := map[string]float64{
		"size.ground.front":                    32,
		"size.air.back":                        24,
		"size.height":                          120,
		"size.attack.dist.width.front":         320,
		"size.attack.dist.height.top":          2000,
		"size.proj.attack.dist.width.front":    180,
		"size.head.pos.y":                      -180,
		"size.depth.top":                       8,
		"movement.yaccel":                      float64(float32(0.44) * 2),
		"movement.air.gethit.groundlevel":      50,
		"movement.down.bounce.offset.y":        40,
		"movement.stand.friction.threshold":    4,
		"velocity.air.gethit.airrecover.up":    -4,
		"velocity.air.gethit.ko.ymin":          -6,
		"velocity.ground.gethit.ko.add.x":      -5,
		"velocity.air.gethit.airrecover.mul.x": 0.5, // a factor, not a length
		"velocity.ground.gethit.ko.xmul":       float64(float32(0.66)),
		"data.life":                            1000,
		"size.xscale":                          1,
	}
	for name, v := range want {
		if got := c.Lookup(name).Number; got != v {
			t.Errorf("Const(%s) = %v, want %v", name, got, v)
		}
	}
}

// A value the character writes is in its own coordinates already: only the
// defaults it leaves out are scaled.
func TestConstants_WidthOf640_KeepsWhatTheFileWrites(t *testing.T) {
	c := localcoordConstants(t, 640, 480, "[Size]\nground.front = 20\n")
	if got := c.Lookup("size.ground.front").Number; got != 20 {
		t.Errorf("a written ground.front = %v, want 20", got)
	}
	if got := c.Lookup("size.ground.back").Number; got != 32 {
		t.Errorf("a defaulted ground.back = %v, want 32", got)
	}
}

// 854 wide: rawlocalscl = 320 / 854 (float32), the ratio 1 / that, 2.66875;
// 16 * 2.66875 = 42.7.
func TestConstants_WidthOf854_ScalesTheDefaultsBy2Point66875(t *testing.T) {
	c := localcoordConstants(t, 854, 480, "")
	if got := c.Lookup("size.ground.front").Number; math.Abs(got-42.7) > 1e-4 {
		t.Errorf("Const(size.ground.front) = %v, want 42.7", got)
	}
}

func TestConstants_WidthOf320_IsTheUnscaledDefaults(t *testing.T) {
	scaled := localcoordConstants(t, 320, 240, "")
	plain := newDefaultConstants()
	for name, v := range plain.builtIn {
		if scaled.builtIn[name] != v {
			t.Errorf("Const(%s) at 320 = %v, want the default %v", name, scaled.builtIn[name], v)
		}
	}
}

// A width of 0 or less is not a space: Ikemen GO would divide by it, the engine
// reads the 320 default.
func TestConstants_WidthOfZero_ReadsTheDefaultSpace(t *testing.T) {
	c := localcoordConstants(t, 0, 0, "")
	if got := c.Lookup("size.ground.front").Number; got != 16 {
		t.Errorf("Const(size.ground.front) = %v, want 16", got)
	}
	if w, h := c.Localcoord(); w != 320 || h != 240 {
		t.Errorf("Localcoord() = %d, %d, want 320, 240", w, h)
	}
}

// bytecode.go:3432-3439 constp: value * localcoord width / the screen's width.
func TestEval_Const240pAnd480pAnd720p_ScaleByTheCharactersWidth(t *testing.T) {
	ctx := Context{Consts: localcoordConstants(t, 640, 480, "")}
	for expr, want := range map[string]float64{
		"Const240p(100)": 200, // 640 / 320 * 100
		"Const480p(100)": 100, // 640 / 640 * 100
		"Const720p(100)": 50,  // 640 / 1280 * 100
	} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

// char.go:6375-6383: ScreenWidth is the localcoord width, ScreenHeight that
// width over the fight's aspect (4:3 here), rounded.
func TestEval_ScreenWidthAndHeight_AreTheCharactersOwn(t *testing.T) {
	cases := []struct {
		width, height int
		wantH         float64
	}{{640, 480, 480}, {854, 480, 641}, {320, 240, 240}}
	for _, tc := range cases {
		ctx := Context{Consts: localcoordConstants(t, tc.width, tc.height, "")}
		if got := evalFloat(t, "screenwidth", ctx); got != float64(tc.width) {
			t.Errorf("width %d: screenwidth = %v", tc.width, got)
		}
		if got := evalFloat(t, "screenheight", ctx); got != tc.wantH {
			t.Errorf("width %d: screenheight = %v, want %v", tc.width, got, tc.wantH)
		}
		// Decimal numbers: Ash's explod at ceil(ScreenHeight / 2) is at 321 (ash-xiii-moves-ko, tick 609).
		if got := evalFloat(t, "screenheight / 2", ctx); got != tc.wantH/2 {
			t.Errorf("width %d: screenheight / 2 = %v, want %v", tc.width, got, tc.wantH/2)
		}
	}
}

// char.go:5786-5792: GameWidth is the localcoord width over the camera's
// scale: 640 / 1.25 = 512 and 480 / 1.25 = 384.
func TestEval_GameWidthAndHeight_AreTheCharactersScreenOverTheZoom(t *testing.T) {
	ctx := zoomedCameraCtx()
	ctx.Consts = localcoordConstants(t, 640, 480, "")
	for expr, want := range map[string]float64{"gamewidth": 512, "gameheight": 384} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

// 427 wide, 400 wide and 180 wide: the ratio is not a power of two. rawlocalscl
// 320 / 427 = 0.7494145 and 1 / it = 1.334375 in float32; 16 * 1.334375 = 21.35.
// 400: 16 * 1.25 = 20. 180 (above 1: 320 / 180): 16 * 0.5625 = 9.
func TestConstants_WidthsThatAreNotPowersOfTwo_ScaleTheDefaultsByTheirRatio(t *testing.T) {
	for width, want := range map[int]float64{427: 21.35, 400: 20, 180: 9} {
		c := localcoordConstants(t, width, width*3/4, "")
		if got := c.Lookup("size.ground.front").Number; math.Abs(got-want) > 1e-4 {
			t.Errorf("width %d: Const(size.ground.front) = %v, want %v", width, got, want)
		}
	}
}

// A MUGEN character that a bind holds counts its distances from where the bind will put it, not from where it still
// is (distX and distY, v1.0.0, char.go:8977-9012).
func TestEval_TheDistancesOfABoundCharacter_AreFromItsBinder(t *testing.T) {
	helper := Context{IsHelper: true, Bind: HelperBind{Root: true, Time: 1, Pos: [2]float64{5, -20}}}
	helper.Root = &Context{FighterState: match.FighterState{Position: match.Position{X: 50, Y: 10}}}
	helper.P2 = &Context{FighterState: match.FighterState{Position: match.Position{X: 100}}}
	free := helper
	free.Bind.Time = 0
	target := Context{}
	target.GetHit.Bind = TargetBind{Held: true, Slot: 1, X: 5, Y: 20}
	target.P2 = &Context{FighterState: match.FighterState{Position: match.Position{X: 100, Y: 10}}}
	ikemen := helper
	ikemen.IkemenChar = true
	for _, tt := range []struct {
		name string
		ctx  Context
		x, y float64
	}{
		{"a bound helper", helper, 45, 30},
		{"a helper that is free", free, 100, 0},
		{"a target its binder holds", target, -5, 20},
		{"a helper of an Ikemen GO character", ikemen, 100, 0},
	} {
		if x, y := evalFloat(t, "p2dist x", tt.ctx), evalFloat(t, "p2dist y", tt.ctx); x != tt.x || y != tt.y {
			t.Errorf("%s: p2dist %v, %v, want %v, %v", tt.name, x, y, tt.x, tt.y)
		}
	}
}

// So it is for one read through a redirection, whichever side it is on: its binder is the player that reads it.
func TestEval_TheDistancesOfAHeldEnemy_AreFromItsBinderForBothSides(t *testing.T) {
	for reader := range 2 {
		held := Context{FighterState: match.FighterState{Side: match.Side(1 - reader), Position: match.Position{X: 90}}, Team: TeamInfo{Slot: 1 - reader}}
		held.GetHit.Bind = TargetBind{Held: true, Slot: reader, X: 30}
		binder := Context{FighterState: match.FighterState{Side: match.Side(reader), Position: match.Position{X: 40}}, Team: TeamInfo{Slot: reader}}
		binder.P2, binder.P2Slot = &held, 1-reader
		if got := evalFloat(t, "enemy, p2dist x", binder); got != -30 {
			t.Errorf("read by player %d: enemy, p2dist x = %v, want -30", reader+1, got)
		}
	}
}
