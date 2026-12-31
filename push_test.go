package engine

import (
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/stage"
)

// Item 063: player push, Ikemen GO's CharList.pushDetection (v1.0.0, char.go:
// 13846-14146). Fighters without Constants read Ikemen GO's
// default size (v1.0.0, char.go:352-357): ground front/back 16, air 12, height 60,
// weight 100, pushfactor 1.

// pushBody is a Clsn2 wide enough for any two fighters 40 apart to touch:
// Ikemen GO pushes only when the Clsn2 boxes overlap too (char.go:14000).
var pushBody = air.Frame{Clsn2: []air.ClsnBox{{Left: -20, Top: -60, Right: 20, Bottom: 0}}}

// pushCtx is a fighter on P1's side when it faces right, P2's when it faces
// left: the pairs below are enemies unless a test says otherwise.
func pushCtx(x, y float64, facing match.Facing, stateType byte) evaluator.Context {
	side := match.SideP1
	if facing == match.FacingLeft {
		side = match.SideP2
	}
	return evaluator.Context{
		FighterState: match.FighterState{Side: side, Position: match.Position{X: x, Y: y}, Facing: facing, Health: 1000},
		Body:         evaluator.Body{StateType: stateType},
		StateType:    stateType, MoveType: 'I', PlayerPush: true, PushAffectTeam: 1, StageBound: true,
	}
}

func runPush(p1, p2 evaluator.Context, bounds *stage.StageBoundaries) (float64, float64) {
	pushFighters(&p1, &p2, [2]air.Frame{pushBody, pushBody}, limitsOf(bounds), [2]float64{})
	return p1.Position.X, p2.Position.X
}

func wantXs(t *testing.T, gotP1, gotP2, wantP1, wantP2 float64) {
	t.Helper()
	if !approx(gotP1, wantP1) || !approx(gotP2, wantP2) {
		t.Errorf("X after push = %v, %v, want %v, %v", gotP1, gotP2, wantP1, wantP2)
	}
}

// Size boxes [-16, 16] at 0 and [4, 36] at 20 overlap by 12; equal weights
// and pushfactors split it: each moves 6 away (char.go:14013-14021, 14087-14104).
func TestPushFighters_OverlappingStandingFighters_SplitTheOverlap(t *testing.T) {
	p1, p2 := runPush(pushCtx(0, 0, match.FacingRight, 'S'), pushCtx(20, 0, match.FacingLeft, 'S'), testBounds())
	wantXs(t, p1, p2, -6, 26)
}

// P1 on the right of P2: the push goes the other way (distX sign,
// char.go:14055, 14087-14104).
func TestPushFighters_FirstFighterOnTheRight_IsPushedRight(t *testing.T) {
	p1, p2 := runPush(pushCtx(20, 0, match.FacingLeft, 'S'), pushCtx(0, 0, match.FacingRight, 'S'), testBounds())
	wantXs(t, p1, p2, 26, -6)
}

// Ground front 16 + front 16 = 32: at 32 the boxes only touch (overlap 0),
// a no-op (char.go:13994-13997); further apart nothing happens either.
func TestPushFighters_TouchingOrApart_DoesNotMove(t *testing.T) {
	for _, x := range []float64{32, 50} {
		p1, p2 := runPush(pushCtx(0, 0, match.FacingRight, 'S'), pushCtx(x, 0, match.FacingLeft, 'S'), testBounds())
		wantXs(t, p1, p2, 0, x)
	}
}

func TestPushFighters_EitherWithoutPlayerPush_DoesNotMove(t *testing.T) {
	for _, side := range []match.Side{match.SideP1, match.SideP2} {
		a, b := pushCtx(0, 0, match.FacingRight, 'S'), pushCtx(20, 0, match.FacingLeft, 'S')
		if side == match.SideP1 {
			a.PlayerPush = false
		} else {
			b.PlayerPush = false
		}
		p1, p2 := runPush(a, b, testBounds())
		wantXs(t, p1, p2, 0, 20)
	}
}

// Enemies are skipped when either pushes only its team (affectteam F, -1;
// char.go:13864-13869).
func TestPushFighters_AffectTeamFriendOnly_DoesNotPushTheEnemy(t *testing.T) {
	a, b := pushCtx(0, 0, match.FacingRight, 'S'), pushCtx(20, 0, match.FacingLeft, 'S')
	b.PushAffectTeam = -1
	p1, p2 := runPush(a, b, testBounds())
	wantXs(t, p1, p2, 0, 20)
}

// Size boxes overlap but the Clsn2 boxes do not: MUGEN-style, no push
// (char.go:13999-14000).
func TestPushFighters_ClsnTwoApart_DoesNotMove(t *testing.T) {
	a, b := pushCtx(0, 0, match.FacingRight, 'S'), pushCtx(20, 0, match.FacingLeft, 'S')
	thin := air.Frame{Clsn2: []air.ClsnBox{{Left: -2, Top: -60, Right: 2, Bottom: 0}}}
	pushFighters(&a, &b, [2]air.Frame{thin, thin}, limitsOf(testBounds()), [2]float64{})
	wantXs(t, a.Position.X, b.Position.X, 0, 20)
	pushFighters(&a, &b, [2]air.Frame{}, limitsOf(testBounds()), [2]float64{})
	wantXs(t, a.Position.X, b.Position.X, 0, 20)
}

// The higher priority stays; the other takes the overlap times its own
// pushfactor (char.go:14006-14012, 14087-14104).
func TestPushFighters_HigherPriority_StaysPut(t *testing.T) {
	a, b := pushCtx(0, 0, match.FacingRight, 'S'), pushCtx(20, 0, match.FacingLeft, 'S')
	a.PushPriority = 1
	p1, p2 := runPush(a, b, testBounds())
	wantXs(t, p1, p2, 0, 32)
	a.PushPriority, b.PushPriority = 0, 1
	p1, p2 = runPush(a, b, testBounds())
	wantXs(t, p1, p2, -12, 20)
}

// Weights decide the split, the average pushfactor the amount
// (char.go:14013-14021): P1 weighs 300, P2 100, pushfactor (0.5 + 1) / 2:
// P1 moves 12 * .75 * 100/400 = 2.25, P2 12 * .75 * 300/400 = 6.75.
func TestPushFighters_WeightAndPushFactor_ShareTheOverlap(t *testing.T) {
	heavy, err := evaluator.ParseConstants(strings.NewReader("[Size]\nweight = 300\npushfactor = 0.5\n"))
	if err != nil {
		t.Fatal(err)
	}
	a, b := pushCtx(0, 0, match.FacingRight, 'S'), pushCtx(20, 0, match.FacingLeft, 'S')
	a.Consts = heavy
	p1, p2 := runPush(a, b, testBounds())
	wantXs(t, p1, p2, -2.25, 26.75)
}

// A fighter the stage's bound or the screen's edge holds does not move, the other takes its own
// half: xScreenBound clamps both after the push (v1.0.0, char.go:14104-14106, 10031-10052). One that
// asserted ScreenBound 0 is not held by the screen.
func TestPushFighters_OneHeldByTheEdge_TheOtherTakesItsOwnHalf(t *testing.T) {
	free := testBounds()
	narrow := &stage.StageBoundaries{Left: -100, Right: 20}
	for _, tc := range []struct {
		name         string
		bounds       *stage.StageBoundaries
		screen       [2]float64
		screenBound  bool
		wantX, other float64
	}{
		{"the stage's bound", narrow, [2]float64{}, false, -6, 20},
		{"the screen's edge", free, [2]float64{-200, 20}, true, -6, 20},
		{"the screen's edge, ScreenBound 0", free, [2]float64{-200, 20}, false, -6, 26},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := pushCtx(0, 0, match.FacingRight, 'S'), pushCtx(20, 0, match.FacingLeft, 'S')
			a.ScreenBound, b.ScreenBound = tc.screenBound, tc.screenBound
			pushFighters(&a, &b, [2]air.Frame{pushBody, pushBody}, limitsOf(tc.bounds), tc.screen)
			wantXs(t, a.Position.X, b.Position.X, tc.wantX, tc.other)
		})
	}
}

// Each pair is pushed twice a tick, once from each side (v1.0.0, char.go:13846-13856, 14196-14200):
// against a fighter the edge holds, the free one leaves half of the overlap of 12, then half of the 6
// that are left; what remains, 3, goes the same way at the next tick. Two free fighters have
// parted at the first push.
func TestTick_FighterHeldByTheEdge_IsLeftByThreeQuartersOfTheOverlapATick(t *testing.T) {
	narrow := &stage.StageBoundaries{Left: -100, Right: 20}
	for ticks, wantX := range map[int]float64{1: -9, 2: -11.25} {
		res := pushTickIn(t, [2]FighterProgram{pushProgram(), pushProgram()}, 0, 20, ticks, narrow)
		wantXs(t, res.State.Fighters[match.SideP1].Position.X, res.State.Fighters[match.SideP2].Position.X, wantX, 20)
	}
}

// The edge widths of a Width controller count there too, the front one against the edge the fighter faces and
// the back one against the other (v1.0.0, char.go:10035-10041), for one the screen holds.
func TestPushFighters_TheEdgeWidthsStopThePushShortOfTheScreen(t *testing.T) {
	for _, tc := range []struct {
		name        string
		facing      match.Facing
		screenBound bool
		want        float64
	}{
		{"facing the edge, the front width", match.FacingRight, true, 30 - 8},
		{"back to the edge, the back width", match.FacingLeft, true, 30 - 6},
		{"not held by the screen", match.FacingRight, false, 26},
	} {
		a, b := pushCtx(0, 0, match.FacingRight, 'S'), pushCtx(20, 0, tc.facing, 'S')
		a.ScreenBound, b.ScreenBound = tc.screenBound, tc.screenBound
		a.Side, b.Side = match.SideP1, match.SideP2
		b.Body.Edge = [2]float64{8, 6}
		pushFighters(&a, &b, [2]air.Frame{pushBody, pushBody}, limitsOf(testBounds()), [2]float64{-200, 30})
		if b.Position.X != tc.want {
			t.Errorf("%s: P2 at %v, want %v", tc.name, b.Position.X, tc.want)
		}
	}
}

// An airborne fighter uses the air box (12 back and front, v1.0.0,
// char.go:4064-4075): [8, 32] at 20 against [-16, 16] overlaps by 8. Above the other's
// height (60) the boxes miss.
func TestPushFighters_AirborneFighter_UsesTheAirBoxAndTheHeight(t *testing.T) {
	p1, p2 := runPush(pushCtx(0, 0, match.FacingRight, 'S'), pushCtx(20, 30, match.FacingLeft, 'A'), testBounds())
	wantXs(t, p1, p2, -4, 24)
	p1, p2 = runPush(pushCtx(0, 0, match.FacingRight, 'S'), pushCtx(20, 70, match.FacingLeft, 'A'), testBounds())
	wantXs(t, p1, p2, 0, 20)
}

// Same X: the tie-break pushes a hit fighter back along its facing
// (char.go:14057-14083).
func TestPushFighters_SamePosition_TieBreakOnMoveType(t *testing.T) {
	a, b := pushCtx(0, 0, match.FacingRight, 'S'), pushCtx(0, 0, match.FacingLeft, 'S')
	a.MoveType = 'H' // tmp = -c.facing = -1: P1 goes left
	p1, p2 := runPush(a, b, testBounds())
	wantXs(t, p1, p2, -16, 16)
}

// pushProgram is a standing fighter whose animation 0 has pushBody's Clsn2.
func pushProgram(ctrls ...cns.Controller) FighterProgram {
	return NewFighterProgram(map[int]cns.StateDef{0: standing(0, ctrls...)},
		[]air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1, Clsn2: pushBody.Clsn2}}}, {Number: 101, Frames: []air.Frame{{Time: -1}}}}, cmd.CommandFile{})
}

func pushTick(t *testing.T, progs [2]FighterProgram, x1, x2 float64, ticks int) TickResult {
	t.Helper()
	return pushTickIn(t, progs, x1, x2, ticks, testBounds())
}

// In a tick of several frames, the slow motion of a KO, every frame ends by holding the fighters on the screen and
// the last one has the push and the hits (v1.0.0, system.go:2888-2921): P1, which P2 holds 60 in front of it, past
// the edge at -20, pushes P2 from the edge then, and does not touch it in a tick of one frame.
func TestTick_OfSeveralFrames_PushesFromTheEdgeOfTheScreen(t *testing.T) {
	for frames, want := range map[int]float64{0: 0, 1: 0, 3: 9} {
		prog := pushProgram()
		progs := [2]FighterProgram{prog, prog}
		state := match.MatchState{Fighters: [2]match.FighterState{
			{Side: match.SideP1, Position: match.Position{X: -20}, Facing: match.FacingRight, Health: 1000},
			{Side: match.SideP2, Facing: match.FacingLeft, Health: 1000},
		}}
		var rts [2]FighterRuntime
		for i := range rts {
			rt, err := prog.NewRuntime(state.Fighters[i])
			if err != nil {
				t.Fatal(err)
			}
			rts[i] = rt
		}
		rts[0].Context.GetHit.Bind = evaluator.TargetBind{Held: true, Slot: 1, Time: -1, X: 60}
		rts[0].Context.MoveType = 'H'
		rts[1].Context.Targets = []evaluator.TargetRef{{Slot: 0}}
		// P1 acts first, so P2 puts it back past the edge once its action has clamped it.
		if err := rts[0].Context.Asserted.Set("runfirst", true); err != nil {
			t.Fatal(err)
		}
		res, err := Tick(state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Screen: [2]float64{-20, 300}, Tick: 1, ComboWindow: 60, Frames: frames})
		if err != nil {
			t.Fatal(err)
		}
		if x1, x2 := res.State.Fighters[0].Position.X, res.State.Fighters[1].Position.X; x1 != -20 || x2 != want {
			t.Errorf("%d frames: P1 at %v, P2 at %v, want -20 and %v", frames, x1, x2, want)
		}
	}
}

func pushTickIn(t *testing.T, progs [2]FighterProgram, x1, x2 float64, ticks int, bounds *stage.StageBoundaries) TickResult {
	t.Helper()
	p1 := match.FighterState{Side: match.SideP1, Facing: match.FacingRight, Position: match.Position{X: x1}, Health: 1000}
	p2 := match.FighterState{Side: match.SideP2, Facing: match.FacingLeft, Position: match.Position{X: x2}, Health: 1000}
	rt1, err := progs[0].NewRuntime(p1)
	if err != nil {
		t.Fatal(err)
	}
	rt2, err := progs[1].NewRuntime(p2)
	if err != nil {
		t.Fatal(err)
	}
	st, err := match.NewMatchState(1, 0, p1, p2)
	if err != nil {
		t.Fatal(err)
	}
	runtimes := [2]FighterRuntime{rt1, rt2}
	var res TickResult
	for tick := 1; tick <= ticks; tick++ {
		res, err = Tick(*st, progs, runtimes, [2]input.TickInput{}, TickConfig{Bounds: bounds, Tick: tick, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		st, runtimes = &res.State, res.Fighters
	}
	return res
}

// Tick pushes after both fighters moved, before hit detection
// (v1.0.0, system.go:2681-2685, char.go:14193-14201), on the match state and the runtimes.
func TestTick_OverlappingFighters_ArePushedApart(t *testing.T) {
	res := pushTick(t, [2]FighterProgram{pushProgram(), pushProgram()}, 0, 20, 1)
	wantXs(t, res.State.Fighters[match.SideP1].Position.X, res.State.Fighters[match.SideP2].Position.X, -6, 26)
	wantXs(t, res.Fighters[match.SideP1].Context.Position.X, res.Fighters[match.SideP2].Context.Position.X, -6, 26)
}

// PlayerPush value = 0 lasts the tick it runs in: Ikemen GO sets playerpush
// again before every unfrozen tick's states (v1.0.0, char.go:11787-11797).
func TestTick_PlayerPushZero_LetsThemOverlapOnlyWhileItRuns(t *testing.T) {
	off := cns.Controller{Type: "PlayerPush", Triggers: []string{"Time < 2"}, Parameters: map[string]string{"value": "0"}}
	progs := [2]FighterProgram{pushProgram(off), pushProgram()}
	res := pushTick(t, progs, 0, 20, 2)
	wantXs(t, res.State.Fighters[match.SideP1].Position.X, res.State.Fighters[match.SideP2].Position.X, 0, 20)
	res = pushTick(t, progs, 0, 20, 3)
	wantXs(t, res.State.Fighters[match.SideP1].Position.X, res.State.Fighters[match.SideP2].Position.X, -6, 26)
}

// withoutPush adds PlayerPush value = 0 to every state of states: for the
// hand-built fixtures whose attacks reach less far than Ikemen GO's default
// size boxes (16 each side), where push would keep every hit from landing.
func withoutPush(states map[int]cns.StateDef) {
	off := cns.Controller{Type: "PlayerPush", Triggers: []string{"1"}, Parameters: map[string]string{"value": "0"}}
	for n, def := range states {
		def.Controllers = append([]cns.Controller{off}, def.Controllers...)
		states[n] = def
	}
}

// Partners are skipped only if both push enemies only (affectteam 1, the
// default; char.go:13858-13863): one asking for both (0) or its own team
// (-1) is enough.
func TestPushFighters_Partners_PushOnlyIfOneAffectsItsTeam(t *testing.T) {
	cases := []struct {
		name         string
		affectA, aff int
		want1, want2 float64
	}{
		{"both enemies only", 1, 1, 0, 20},
		{"one both", 0, 1, -6, 26},
		{"one friends only", 1, -1, -6, 26},
		{"both friends only", -1, -1, -6, 26},
	}
	for _, tc := range cases {
		a, b := pushCtx(0, 0, match.FacingRight, 'S'), pushCtx(20, 0, match.FacingRight, 'S')
		a.PushAffectTeam, b.PushAffectTeam = tc.affectA, tc.aff
		p1, p2 := runPush(a, b, testBounds())
		if !approx(p1, tc.want1) || !approx(p2, tc.want2) {
			t.Errorf("%s: X after push = %v, %v, want %v, %v", tc.name, p1, p2, tc.want1, tc.want2)
		}
	}
}

// Enemies are skipped when either pushes its own team only, whatever the
// other asks (char.go:13864-13869).
func TestPushFighters_EnemiesWhereOneAsksForBoth_StillPush(t *testing.T) {
	a, b := pushCtx(0, 0, match.FacingRight, 'S'), pushCtx(20, 0, match.FacingLeft, 'S')
	a.PushAffectTeam = 0
	p1, p2 := runPush(a, b, testBounds())
	wantXs(t, p1, p2, -6, 26)
}

// The first push of a pair has the fighter of the lower id as its getter and the other as its c
// (v1.0.0, char.go:14176-14200), and the ids go P1, P3, P5, P7 then P2, P4, P6, P8
// (system.go:2185-2193): P2 is c against P3, so on a tie it is P2's facing that picks the
// direction (char.go:14081-14083).
func TestTickTeams_PushPairOfP2AndP3_IsOrderedByPlayerIDNotBySlot(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {bodyProgram(), at(-300, match.FacingRight)},
		1: {bodyProgram(), at(0, match.FacingRight)},
		2: {bodyProgram(), at(0, match.FacingRight)},
		3: {bodyProgram(), at(300, match.FacingLeft)},
	})
	res := tickTeams(t, m, 1, noInput)
	p2, p3 := res.State.Fighters[1].Position.X, res.State.Fighters[2].Position.X
	if p3 <= 0 || p2 >= 0 {
		t.Errorf("P2 at %v, P3 at %v, want P2 pushed left and P3 right (P2 is the first push's c, facing right)", p2, p3)
	}
}

func TestSortSlots_EqualPriorities_FollowPlayerIDs(t *testing.T) {
	slots := []int{0, 1, 2, 3}
	sortSlots(slots, &[match.MaxPlayers]int{}, evaluator.JoinOrder{})
	// Ids run P1, P3, P2, P4 (initPlayerID, v1.0.0, system.go:2162-2194).
	if want := []int{0, 2, 1, 3}; !slices.Equal(slots, want) {
		t.Errorf("order = %v, want %v", slots, want)
	}
}

func TestSortSlots_HigherPriority_GoesFirstWhateverItsID(t *testing.T) {
	slots := []int{0, 1, 2, 3}
	sortSlots(slots, &[match.MaxPlayers]int{1: 5, 3: 5, 2: -100}, evaluator.JoinOrder{})
	if want := []int{1, 3, 0, 2}; !slices.Equal(slots, want) {
		t.Errorf("order = %v, want %v", slots, want)
	}
}

func TestRunPriority_ByAssertMoveTypeAndStateOfThePlayer(t *testing.T) {
	asserted := func(names ...string) evaluator.AssertFlags {
		var f evaluator.AssertFlags
		for _, n := range names {
			if err := f.Set(n, true); err != nil {
				t.Fatal(err)
			}
		}
		return f
	}
	tests := []struct {
		name string
		ctx  evaluator.Context
		want int
	}{
		{"runfirst", evaluator.Context{Asserted: asserted("runfirst"), MoveType: 'I'}, 100},
		{"runlast", evaluator.Context{Asserted: asserted("runlast"), MoveType: 'A'}, -100},
		{"both runfirst and runlast cancel out", evaluator.Context{Asserted: asserted("runfirst", "runlast"), MoveType: 'A'}, 5},
		{"attacking", evaluator.Context{MoveType: 'A'}, 5},
		{"idle", evaluator.Context{MoveType: 'I'}, 4},
		{"being hit", evaluator.Context{MoveType: 'H'}, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := runPriority(&tt.ctx); got != tt.want {
				t.Errorf("runPriority = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestPushPriority_ReversalBeforeHitDefBeforeNeither(t *testing.T) {
	tests := []struct {
		name string
		ctx  evaluator.Context
		want int
	}{
		{"reversaldef", evaluator.Context{ReversalAttr: 1, HitDefAttr: 1}, 2},
		{"hitdef", evaluator.Context{HitDefAttr: 1}, 1},
		{"neither", evaluator.Context{}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pushPriority(&tt.ctx); got != tt.want {
				t.Errorf("pushPriority = %d, want %d", got, tt.want)
			}
		})
	}
}

// Ikemen GO runs the getters of a pair in run order (v1.0.0, char.go:13322-13368,
// 14155-14200): a getter asserting runfirst is pushed against before the
// others. P1, 20 away from both P2 and P4, is pushed by each in turn: the
// overlap is 12 for the first (6 each), then 6 for the second (3 each).
func TestTickTeams_GetterAssertingRunfirst_IsPushedAgainstFirst(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {bodyProgram(), at(0, match.FacingRight)},
		1: {bodyProgram(), at(20, match.FacingLeft)},
		2: {bodyProgram(), at(-400, match.FacingRight)},
		3: {bodyProgram(), at(20, match.FacingLeft)},
	})
	if err := m.Runtimes[3].Context.Asserted.Set("runfirst", true); err != nil {
		t.Fatal(err)
	}
	res := tickTeams(t, m, 1, noInput)
	want := map[int]float64{0: -9, 1: 23, 3: 26}
	for slot, x := range want {
		if got := res.State.Fighters[slot].Position.X; got != x {
			t.Errorf("slot %d X = %v, want %v (P4, first in run order, takes the first 6)", slot, got, x)
		}
	}
}

// Two spaces. A is 640 wide (localscl 0.5) at x 100, facing right: size box
// +-32 own = [34, 66] common (position 50). B is 320 wide at 60, facing left:
// [44, 76]. Overlap 22, equal weights and pushfactors: 11 each. A is on B's left
// (50 < 60), so A goes left by 11 common = 22 in its own space (78), B right by
// 11 (71). In the common space they then touch: 39 + 16 = 55 = 71 - 16.
func TestPushFighters_TwoSpaces_SplitTheOverlapInTheCommonSpace(t *testing.T) {
	wide, err := evaluator.ParseConstantFilesAt(640, 480)
	if err != nil {
		t.Fatal(err)
	}
	a := pushCtx(100, 0, match.FacingRight, 'S')
	a.Consts = wide
	p1, p2 := runPush(a, pushCtx(60, 0, match.FacingLeft, 'S'), testBounds())
	wantXs(t, p1, p2, 78, 71)
}

// A Width controller's player width (player, and value, which sets both) widens
// the size box in front by its first number and behind by its second
// (setWidth, v1.0.0, char.go:7786-7794; Kung Fu Man's 1200 gives value = 20,0): two
// fighters 34 apart, whose boxes of 16 only touch, are pushed apart once the
// one facing the other has 4 more in front. Aino 2 against Kung Fu Man.
func TestPushFighters_PlayerWidthInFront_WidensTheSizeBox(t *testing.T) {
	p2 := pushCtx(34, 0, match.FacingLeft, 'S')
	p1, x2 := runPush(pushCtx(0, 0, match.FacingRight, 'S'), p2, testBounds())
	wantXs(t, p1, x2, 0, 34)

	p2.Body.Width = [2]float64{4, 0}
	p1, x2 = runPush(pushCtx(0, 0, match.FacingRight, 'S'), p2, testBounds())
	wantXs(t, p1, x2, -1, 35)
}

// The second number widens behind: a fighter that faces away from the other.
func TestPushFighters_PlayerWidthBehind_WidensTheSizeBoxBehind(t *testing.T) {
	p2 := pushCtx(34, 0, match.FacingRight, 'S')
	p2.Side = match.SideP2 // an enemy that faces the same way
	p2.Body.Width = [2]float64{0, 4}
	p1, x2 := runPush(pushCtx(0, 0, match.FacingRight, 'S'), p2, testBounds())
	wantXs(t, p1, x2, -1, 35)
}

// Height's first number raises the top of the size box, its second lowers the
// bottom (char.go:10191-10192): a fighter 61 higher is out of reach of a box 60
// tall, not of one 20 taller.
func TestPushFighters_PlayerHeight_RaisesTheTopOfTheSizeBox(t *testing.T) {
	tall := air.Frame{Clsn2: []air.ClsnBox{{Left: -20, Top: -200, Right: 20, Bottom: 0}}}
	push := func(p1 evaluator.Context) (float64, float64) {
		p2 := pushCtx(20, 61, match.FacingLeft, 'S')
		pushFighters(&p1, &p2, [2]air.Frame{tall, tall}, limitsOf(testBounds()), [2]float64{})
		return p1.Position.X, p2.Position.X
	}
	x1, x2 := push(pushCtx(0, 0, match.FacingRight, 'S'))
	wantXs(t, x1, x2, 0, 20)

	taller := pushCtx(0, 0, match.FacingRight, 'S')
	taller.Body.Height = [2]float64{20, 0}
	x1, x2 = push(taller)
	wantXs(t, x1, x2, -6, 26)
}

// Avdol's stand holds the enemy off: a helper pushes when its own controllers ask for it, and only then
// (v1.0.0, char.go:11787-11797, 13846-13856).
func TestTick_AHelperPushesOnlyWithPlayerPush(t *testing.T) {
	for _, c := range []struct {
		push    []cns.Controller
		x, want float64
	}{
		{nil, 200, 200},
		{[]cns.Controller{{Type: "PlayerPush", Triggers: []string{"1"}, Parameters: map[string]string{"value": "1"}}}, 200, 206},
	} {
		maker := pushProgram(cns.Controller{Type: "Helper", Triggers: []string{"Time = 0"}, Parameters: map[string]string{"id": "5", "stateno": "50", "postype": "p1", "pos": "180, 0"}})
		helper := standing(50, c.push...)
		maker.States[50] = helper
		res := pushTick(t, [2]FighterProgram{maker, pushProgram()}, 0, c.x, 1)
		if len(res.Fighters[0].Helpers) != 1 {
			t.Fatal("no helper")
		}
		if got := res.State.Fighters[1].Position.X; got != c.want {
			t.Errorf("push %v: the enemy at %v, want %v", c.push != nil, got, c.want)
		}
	}
}

// v1.0.0, char.go:13853: a char pushes the others in the order they ran in, sorted before anyone acted: a helper that
// turns to movetype A in the tick is pushed at its place all the same.
func TestTick_AHelperThatStartsToAttackKeepsItsPlaceInThePush(t *testing.T) {
	places := func(extra ...cns.Controller) (at [3]float64) {
		maker := pushProgram(ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "50", "pos": "100, 0"}),
			ctrlWith("Helper", "Time = 0", map[string]string{"id": "6", "stateno": "50", "pos": "106, 0"}))
		push := ctrlWith("PlayerPush", "Time = 1", map[string]string{"value": "1"})
		maker.States[50] = standing(50, append([]cns.Controller{push}, extra...)...)
		res := pushTick(t, [2]FighterProgram{maker, pushProgram()}, 0, 112, 2)
		helpers := res.Helpers[0]
		return [3]float64{res.Fighters[1].Context.Position.X, helpers[0].Context.Position.X, helpers[1].Context.Position.X}
	}
	idle, attacking := places(), places(ctrlWith("StateTypeSet", "Time = 1 && IsHelper(6)", map[string]string{"movetype": "A"}))
	if idle == [3]float64{112, 100, 106} || idle != attacking {
		t.Errorf("P2 and the helpers at %v, at %v when the second attacks, want them pushed the same", idle, attacking)
	}
}

// v1.0.0, char.go:11787-11797: a player pushes in the round states 1 to 3, one knocked out with a partner never; that one, lying
// in 5150, is not held on the screen either.
func TestTick_WhoPushesFollowsTheRoundAndTheKO(t *testing.T) {
	single := [2]match.Team{{Mode: match.TeamSingle, Size: 1}, {Mode: match.TeamSingle, Size: 1}}
	for _, c := range []struct {
		roundState, life int
		teams            [2]match.Team
		pushes           bool
	}{
		{0, 1000, simul2v2, false}, {1, 1000, simul2v2, true}, {3, 1000, simul2v2, true}, {4, 1000, simul2v2, false},
		{3, 0, simul2v2, false}, {3, 0, single, true},
	} {
		slots := map[int]teamSlot{0: {pushProgram(), at(0, match.FacingRight)}, 1: {pushProgram(), at(20, match.FacingLeft)}}
		if c.teams == simul2v2 {
			slots[2], slots[3] = teamSlot{pushProgram(), at(-900, match.FacingRight)}, teamSlot{pushProgram(), at(900, match.FacingLeft)}
		}
		m := newTeamMatch(t, c.teams, slots)
		m.State.Fighters[0].Health, m.State.Fighters[0].KnockedOut = c.life, c.life == 0
		res, err := TickTeams(m, noInput, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60, Round: &RoundProgress{State: c.roundState}})
		if err != nil {
			t.Fatal(err)
		}
		if got := res.State.Fighters[1].Position.X != 20; got != c.pushes {
			t.Errorf("round state %d, life %d, teams %v: pushed %v, want %v", c.roundState, c.life, c.teams, got, c.pushes)
		}
	}
	lying := pushProgram()
	lying.States[5150] = cns.StateDef{Number: 5150, Type: cns.StateTypeLiedown, MoveType: "H"}
	fallen := at(400, match.FacingRight)
	fallen.Health, fallen.KnockedOut, fallen.StateNo = 0, true, 5150
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{0: {lying, fallen}, 1: {pushProgram(), at(20, match.FacingLeft)}, 2: {pushProgram(), at(-90, match.FacingRight)}, 3: {pushProgram(), at(90, match.FacingLeft)}})
	res, err := TickTeams(m, noInput, TickConfig{Bounds: testBounds(), Screen: [2]float64{-160, 160}, Tick: 1, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.State.Fighters[0].Position.X; got != 400 {
		t.Errorf("the fighter knocked out at 400 is brought to %v, want left there", got)
	}
}

// The edges of the bodies are float32, whose step doubles at 256: two bodies that overlap by less than that step touch
// and are not pushed (v1.0.0, char.go:13893-13916; the match babidiz2-vs-erza of the store, tick 710).
func TestPushFighters_AnOverlapUnderTheStepOfAFloat32IsNone(t *testing.T) {
	const x = 242.00001525878906
	p1, p2 := runPush(pushCtx(x, 0, match.FacingRight, 'S'), pushCtx(274, 0, match.FacingLeft, 'S'), testBounds())
	if p1 != x || p2 != 274 {
		t.Errorf("positions %v and %v, want %v and 274", p1, p2, x)
	}
}

func limitsOf(bounds *stage.StageBoundaries) [2]float64 {
	cfg := TickConfig{Bounds: bounds}
	return cfg.limits()
}

// A stage finer than the common space has limits between two of its units.
func TestTickConfig_LimitsKeepTheirDecimals(t *testing.T) {
	cfg := TickConfig{Bounds: &stage.StageBoundaries{Left: -8, Right: 8}, Limits: &[2]float64{-7.5, 7.5}}
	ctx := evaluator.Context{StageBound: true}
	ctx.Position.X = 20
	if x := heldX(&ctx, cfg.limits(), [2]float64{}); x != 7.5 {
		t.Errorf("held at %v, want 7.5", x)
	}
}

// A helper of helpertype = player is prepared as soon as it is made (helperInit ends with actionPrepare, v1.0.0,
// char.go:6948, which sets CSF_playerpush for a player type, 11787-11800): it pushes the enemy in the tick it is made, a
// plain helper does not (Dhalsim's helpers of state 1205, corpus fight 495).
func TestTick_APlayerTypeHelperPushesInTheTickItIsMade(t *testing.T) {
	for _, c := range []struct {
		params  map[string]string
		x, want float64
	}{
		{map[string]string{"id": "5", "stateno": "50", "pos": "180, 0", "helpertype": "player"}, 200, 206},
		{map[string]string{"id": "5", "stateno": "50", "pos": "180, 0"}, 200, 200},
	} {
		maker := pushProgram(ctrlWith("Helper", "Time = 0", c.params))
		maker.States[50] = standing(50)
		p1 := match.FighterState{Side: match.SideP1, Facing: match.FacingRight, Health: 1000}
		p2 := match.FighterState{Side: match.SideP2, Facing: match.FacingLeft, Position: match.Position{X: c.x}, Health: 1000}
		progs := [2]FighterProgram{maker, pushProgram()}
		rt1, err := progs[0].NewRuntime(p1)
		if err != nil {
			t.Fatal(err)
		}
		rt2, err := progs[1].NewRuntime(p2)
		if err != nil {
			t.Fatal(err)
		}
		st, err := match.NewMatchState(1, 0, p1, p2)
		if err != nil {
			t.Fatal(err)
		}
		res, err := Tick(*st, progs, [2]FighterRuntime{rt1, rt2}, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60, Round: &RoundProgress{State: 2}})
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Fighters[0].Helpers) != 1 {
			t.Fatal("no helper")
		}
		if got := res.State.Fighters[1].Position.X; got != c.want {
			t.Errorf("helper %v: the enemy at %v, want %v", c.params["helpertype"], got, c.want)
		}
	}
}
