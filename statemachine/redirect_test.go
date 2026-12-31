package statemachine

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// call is what a controller function was given.
type call struct {
	count      int
	runner, on *evaluator.Context
}

func (c *call) record(runner, on *evaluator.Context) {
	c.count++
	c.runner, c.on = runner, on
}

// spyOn replaces the function a type runs by one that only records its call, for the length of the test.
func spyOn(t *testing.T, e *controllerEntry) *call {
	t.Helper()
	saved := *e
	t.Cleanup(func() { *e = saved })
	got := &call{}
	switch {
	case e.act != nil:
		e.act = func(_ cns.Controller, runner, on *evaluator.Context) error { got.record(runner, on); return nil }
	case e.resolvedAct != nil:
		e.resolvedAct = func(_ *ResolvedController, runner, on *evaluator.Context) error { got.record(runner, on); return nil }
	case e.forMatch != nil:
		e.forMatch = func(_ cns.Controller, ctx *evaluator.Context) error { got.record(ctx, ctx); return nil }
	case e.legacy.handler != nil:
		e.legacy.handler = func(_ cns.Controller, ctx *evaluator.Context) error { got.record(ctx, ctx); return nil }
	default:
		e.legacy.resolved = func(_ *ResolvedController, ctx *evaluator.Context) error { got.record(ctx, ctx); return nil }
	}
	return got
}

// redirectedPair is a fighter that runs a controller and the enemy it may name.
func redirectedPair() (runner, enemy *evaluator.Context) {
	enemy = &evaluator.Context{FighterState: match.FighterState{Side: match.SideP2}}
	return &evaluator.Context{P2Slot: 1, P2: enemy}, enemy
}

// runWith runs a controller of the type with a redirectid, none for "".
func runWith(t *testing.T, name string, e *controllerEntry, runner *evaluator.Context, redirectid string) {
	t.Helper()
	params := map[string]string{}
	if redirectid != "" {
		params["redirectid"] = redirectid
	}
	if err := e.runText(cns.Controller{Type: name, Parameters: params}, runner); err != nil {
		t.Fatalf("%s redirectid %q: %v", name, redirectid, err)
	}
}

// Every type is run through one function that resolves its redirectid (v1.0.0, getRedirectedChar,
// bytecode.go:4858-4874): a type that acts on the fighter named is given it, one that takes no redirectid in v1.0.0
// runs whatever it says, the others are reported and not run.
func TestControllers_RedirectIDIsResolvedForEveryType(t *testing.T) {
	var acting, unredirected, adapted, reading int
	for name, e := range controllers {
		if e.legacy.readsRedirect {
			reading++
			continue
		}
		moved := e.act != nil || e.resolvedAct != nil
		switch {
		case e.forMatch != nil:
			unredirected++
		case moved:
			acting++
		default:
			adapted++
		}
		t.Run(name, func(t *testing.T) {
			got := spyOn(t, e)
			runner, enemy := redirectedPair()
			runWith(t, name, e, runner, "")
			if got.count != 1 || got.on != runner {
				t.Fatalf("without a redirectid: %d calls on %p, want one on the runner %p", got.count, got.on, runner)
			}
			if e.forMatch != nil {
				for _, redirectid := range []string{"ID", "9999", "enemynear, ID"} {
					runWith(t, name, e, runner, redirectid)
				}
				if got.count != 4 || len(runner.Warnings) != 0 || len(runner.Unsupported) != 0 {
					t.Errorf("a redirectid written: %d calls, warnings %v, unsupported %v, want 4 calls in all, no warning: v1.0.0 does not read it", got.count, runner.Warnings, runner.Unsupported)
				}
				return
			}
			runWith(t, name, e, runner, "ID")
			if got.count != 2 || got.on != runner {
				t.Errorf("a redirectid naming itself: %d calls, want one more on the runner", got.count)
			}
			before := got.count
			runWith(t, name, e, runner, "9999")
			if got.count != before || len(runner.Warnings) != 1 {
				t.Errorf("an id nobody has: %d calls more, warnings %v, want none and one warning", got.count-before, runner.Warnings)
			}
			runWith(t, name, e, runner, "enemynear, ID")
			switch {
			case moved && (got.count != before+1 || got.runner != runner || got.on != enemy):
				t.Errorf("a redirectid naming the enemy: %d calls, run by %p on %p, want one by the runner %p on the enemy %p", got.count-before, got.runner, got.on, runner, enemy)
			case !moved && got.count != before:
				t.Errorf("a redirectid naming the enemy: %d calls, want none", got.count-before)
			case !moved && !slices.Contains(runner.Unsupported, name+":redirectid"):
				t.Errorf("unsupported %v, want %s:redirectid", runner.Unsupported, name)
			}
		})
	}
	if acting == 0 || unredirected == 0 || adapted == 0 || reading == 0 {
		t.Errorf("%d types act on the one named, %d take no redirectid, %d are adapted, %d read it themselves: want some of each", acting, unredirected, adapted, reading)
	}
}

// ChangeState and SelfState are no registered type: they are tried by hand as the table above tries the others
// (bytecode.go:5196-5258). The state is read on the runner, whose TeamSide is not the enemy's.
func TestApplyController_ChangeStateAndSelfState_ActOnTheOneNamed(t *testing.T) {
	always := func(int) bool { return true }
	for _, name := range []string{"ChangeState", "SelfState"} {
		t.Run(name, func(t *testing.T) {
			ctrl := func(redirectid string) cns.Controller {
				params := map[string]string{"value": "Cond(TeamSide = 1, 3, 5)"}
				if redirectid != "" {
					params["redirectid"] = redirectid
				}
				return cns.Controller{Type: name, Parameters: params}
			}
			runner, enemy := redirectedPair()
			stop, err := ApplyController(ctrl("enemynear, ID"), runner, always)
			if err != nil || stop || enemy.StateNo != 3 || !enemy.StateEntryPending || runner.StateNo != 0 || runner.StateChanged {
				t.Errorf("naming the enemy: stop %v, error %v, enemy in state %d (entry pending %v), runner in state %d (changed %v), want no stop, the enemy in 3 and the runner where it was", stop, err, enemy.StateNo, enemy.StateEntryPending, runner.StateNo, runner.StateChanged)
			}
			runner, enemy = redirectedPair()
			stop, err = ApplyController(ctrl("9999"), runner, always)
			if err != nil || stop || enemy.StateNo != 0 || runner.StateNo != 0 || len(runner.Warnings) != 1 {
				t.Errorf("naming nobody: stop %v, error %v, states %d and %d, warnings %v, want no stop, nothing changed and one warning", stop, err, runner.StateNo, enemy.StateNo, runner.Warnings)
			}
			runner, enemy = redirectedPair()
			stop, err = ApplyController(ctrl(""), runner, always)
			if err != nil || !stop || runner.StateNo != 3 || !runner.StateChanged || enemy.StateNo != 0 {
				t.Errorf("naming nobody in particular: stop %v, error %v, runner in state %d, enemy in %d, want a stop and the runner in 3", stop, err, runner.StateNo, enemy.StateNo)
			}
		})
	}
}

// The controllers of v1.0.0 that never call getRedirectedChar: a redirectid written on them is not read
// (bytecode.go:6054, 6072, 10302, 10809, 11687, 14234, 15023, 12980).
func TestControllers_TheOnesWithoutRedirectIDRunWhateverItNames(t *testing.T) {
	for _, name := range []string{"AllPalFX", "BGPalFX", "EnvShake", "EnvColor", "Zoom", "ModifyStageVar", "ModifyStageBG", "ModifyBGCtrl", "Null"} {
		e := controllers[strings.ToLower(name)]
		if e == nil || e.forMatch == nil {
			t.Errorf("%s is not registered for the match: a redirectid written on it would refuse it", name)
		}
	}
}

// namedCase is what a type that acts on the fighter named does to it: runner is the one that runs the controller, whose
// side is 1, enemy the one named, whose side is 2. A parameter reads Cond(TeamSide = 1, 3, 5), worth 3 on the runner
// and 5 on the enemy, so that one read on the wrong fighter gives 5. observe lists what the test looks at on both, want
// is what it must be once the controller has run.
type namedCase struct {
	params  map[string]string
	prepare func(runner, enemy *evaluator.Context)
	observe func(runner, enemy *evaluator.Context) []any
	want    []any
}

// provedElsewhere are the types that act on the fighter named whose effect is tried, with a redirectid, by a test of
// their own: they act on its targets, its flags or its hits, which this table does not set up.
var provedElsewhere = map[string]string{
	"assertspecial": "assertops_test.go", "hitadd": "redirect_atonce_test.go", "remapsprite": "maps_test.go",
	"bindtotarget": "target_atonce_test.go", "targetbind": "target_atonce_test.go", "targetfacing": "target_atonce_test.go",
	"targetstate": "target_atonce_test.go", "targetlifeadd": "redirect_atonce_test.go", "targetredlifeadd": "target_atonce_test.go",
	"targetdizzypointsadd": "target_atonce_test.go", "targetguardpointsadd": "target_atonce_test.go",
	"targetpoweradd": "target_atonce_test.go", "targetscoreadd": "redirect_atonce_test.go", "targetvelset": "redirect_atonce_test.go",
	"targetveladd": "target_atonce_test.go", "targetdrop": "target_atonce_test.go", "targetadd": "redirect_atonce_test.go",
}

// namedCases has a case for every type of the families moved by backlog item 148, each by the lower-cased name.
var namedCases = map[string]namedCase{}

const differs = "Cond(TeamSide = 1, 3, 5)"

func mapOf(ctx *evaluator.Context, name string) any {
	return evaluator.MapValueIn(ctx.Maps, name).Float()
}

func bothMaps(runner, enemy *evaluator.Context) []any {
	return []any{mapOf(runner, "m"), mapOf(enemy, "m")}
}

func init() {
	for _, name := range []string{"MapSet", "MapAdd", "TeamMapSet", "TeamMapAdd"} {
		namedCases[strings.ToLower(name)] = namedCase{
			params: map[string]string{"map(m)": differs},
			prepare: func(runner, enemy *evaluator.Context) {
				runner.Maps, enemy.Maps = map[string]evaluator.Value{}, map[string]evaluator.Value{}
			},
			observe: bothMaps,
			want:    []any{0.0, 3.0},
		}
	}
	for _, name := range []string{"ParentMapSet", "ParentMapAdd"} {
		namedCases[strings.ToLower(name)] = namedCase{
			params: map[string]string{"map(m)": differs},
			prepare: func(runner, enemy *evaluator.Context) {
				enemy.IsHelper = true
				enemy.Parent = &evaluator.Context{Maps: map[string]evaluator.Value{}}
			},
			observe: func(runner, enemy *evaluator.Context) []any {
				return []any{mapOf(runner, "m"), mapOf(enemy.Parent, "m")}
			},
			want: []any{0.0, 3.0},
		}
	}
	// The root of a helper is the player of its slot, which for the runner is its P2: the enemy itself here.
	for _, name := range []string{"RootMapSet", "RootMapAdd"} {
		namedCases[strings.ToLower(name)] = namedCase{
			params:  map[string]string{"map(m)": differs},
			prepare: func(runner, enemy *evaluator.Context) { enemy.IsHelper = true },
			observe: bothMaps,
			want:    []any{0.0, 3.0},
		}
	}
	namedCases["lifeadd"] = namedCase{
		params:  map[string]string{"value": "Cond(TeamSide = 1, -3, -5)", "absolute": "1"},
		prepare: func(runner, enemy *evaluator.Context) { runner.Health, enemy.Health = 100, 100 },
		observe: func(runner, enemy *evaluator.Context) []any { return []any{runner.Health, enemy.Health} },
		want:    []any{100, 97},
	}
	namedCases["redlifeadd"] = namedCase{
		params:  map[string]string{"value": "Cond(TeamSide = 1, -3, -5)", "absolute": "1"},
		prepare: func(runner, enemy *evaluator.Context) { runner.RedLife, enemy.RedLife = 100, 100 },
		observe: func(runner, enemy *evaluator.Context) []any { return []any{runner.RedLife, enemy.RedLife} },
		want:    []any{100, 97},
	}
	// Family 3, the variables: bytecode.go:9626, 11233, 11373, char.go:8064-8080.
	bothVars := func(runner, enemy *evaluator.Context) []any { return []any{runner.Vars[3], enemy.Vars[3]} }
	for _, name := range []string{"VarSet", "VarAdd"} {
		namedCases[strings.ToLower(name)] = namedCase{params: map[string]string{"var(3)": differs}, observe: bothVars, want: []any{0, 3}}
	}
	for _, name := range []string{"ParentVarSet", "ParentVarAdd"} {
		namedCases[strings.ToLower(name)] = namedCase{
			params: map[string]string{"var(3)": differs},
			prepare: func(runner, enemy *evaluator.Context) {
				enemy.IsHelper = true
				enemy.Parent = &evaluator.Context{}
			},
			observe: func(runner, enemy *evaluator.Context) []any {
				return []any{runner.Vars[3], enemy.Vars[3], enemy.Parent.Vars[3]}
			},
			want: []any{0, 0, 3},
		}
	}
	for _, name := range []string{"RootVarSet", "RootVarAdd"} {
		namedCases[strings.ToLower(name)] = namedCase{
			params: map[string]string{"var(3)": differs},
			prepare: func(runner, enemy *evaluator.Context) {
				enemy.IsHelper = true
				enemy.Root = &evaluator.Context{}
			},
			observe: func(runner, enemy *evaluator.Context) []any {
				return []any{runner.Vars[3], enemy.Vars[3], enemy.Root.Vars[3]}
			},
			want: []any{0, 0, 3},
		}
	}
	namedCases["varrangeset"] = namedCase{params: map[string]string{"first": "3", "last": "3", "value": differs}, observe: bothVars, want: []any{0, 3}}
	namedCases["varrandom"] = namedCase{params: map[string]string{"v": "3", "range": differs + ", " + differs}, observe: bothVars, want: []any{0, 3}}
	// Family 4, the plain fields: each parameter is read on the runner and written on the one named.
	flag := "Cond(TeamSide = 1, 1, 0)"
	bothOf := func(read func(*evaluator.Context) any) func(runner, enemy *evaluator.Context) []any {
		return func(runner, enemy *evaluator.Context) []any { return []any{read(runner), read(enemy)} }
	}
	namedCases["ctrlset"] = namedCase{params: map[string]string{"value": flag}, observe: bothOf(func(c *evaluator.Context) any { return c.Ctrl }), want: []any{false, true}}
	namedCases["turn"] = namedCase{
		prepare: func(runner, enemy *evaluator.Context) {
			runner.Facing, enemy.Facing = match.FacingRight, match.FacingRight
		},
		observe: bothOf(func(c *evaluator.Context) any { return c.Facing }),
		want:    []any{match.FacingRight, match.FacingLeft},
	}
	namedCases["gravity"] = namedCase{
		prepare: func(runner, enemy *evaluator.Context) { runner.YAccel, enemy.YAccel = 0.5, 0.25 },
		observe: bothOf(func(c *evaluator.Context) any { return c.Velocity.Y }),
		want:    []any{0.0, -0.25},
	}
	namedCases["velmul"] = namedCase{
		params:  map[string]string{"x": differs},
		prepare: func(runner, enemy *evaluator.Context) { runner.Velocity.X, enemy.Velocity.X = 10, 10 },
		observe: bothOf(func(c *evaluator.Context) any { return c.Velocity.X }),
		want:    []any{10.0, 30.0},
	}
	atTen := func(runner, enemy *evaluator.Context) {
		runner.Health, enemy.Health, runner.RedLife, enemy.RedLife, runner.LifeMax, enemy.LifeMax = 10, 10, 10, 10, 1000, 1000
	}
	namedCases["lifeset"] = namedCase{params: map[string]string{"value": differs}, prepare: atTen, observe: bothOf(func(c *evaluator.Context) any { return c.Health }), want: []any{10, 3}}
	namedCases["redlifeset"] = namedCase{
		params:  map[string]string{"value": "Cond(TeamSide = 1, 30, 50)"},
		prepare: atTen,
		observe: bothOf(func(c *evaluator.Context) any { return c.RedLife }),
		want:    []any{10, 30},
	}
	namedCases["dizzyset"] = namedCase{params: map[string]string{"value": flag}, observe: bothOf(func(c *evaluator.Context) any { return c.Dizzy }), want: []any{false, true}}
	namedCases["guardbreakset"] = namedCase{params: map[string]string{"value": flag}, observe: bothOf(func(c *evaluator.Context) any { return c.GuardBreak }), want: []any{false, true}}
	withStun := func(runner, enemy *evaluator.Context) {
		for _, c := range []*evaluator.Context{runner, enemy} {
			c.CountsDizzyPoints, c.CountsGuardPoints, c.DizzyPointsMax, c.GuardPointsMax = true, true, 1000, 1000
		}
	}
	for name, read := range map[string]func(*evaluator.Context) any{
		"dizzypointsadd": func(c *evaluator.Context) any { return c.DizzyPoints }, "dizzypointsset": func(c *evaluator.Context) any { return c.DizzyPoints },
		"guardpointsadd": func(c *evaluator.Context) any { return c.GuardPoints }, "guardpointsset": func(c *evaluator.Context) any { return c.GuardPoints },
	} {
		namedCases[name] = namedCase{params: map[string]string{"value": differs, "absolute": "1"}, prepare: withStun, observe: bothOf(read), want: []any{0, 3}}
	}
	namedCases["attackmulset"] = namedCase{params: map[string]string{"value": differs}, observe: bothOf(func(c *evaluator.Context) any { return c.AttackMul }), want: []any{0.0, 3.0}}
	namedCases["movehitreset"] = namedCase{
		prepare: func(runner, enemy *evaluator.Context) { runner.MoveContactTime, enemy.MoveContactTime = 5, 5 },
		observe: bothOf(func(c *evaluator.Context) any { return c.MoveContactTime }),
		want:    []any{5, 0},
	}
	namedCases["statetypeset"] = namedCase{
		params:  map[string]string{"statetype": "C"},
		prepare: func(runner, enemy *evaluator.Context) { runner.StateType, enemy.StateType = 'S', 'S' },
		observe: bothOf(func(c *evaluator.Context) any { return c.StateType }),
		want:    []any{byte('S'), byte('C')},
	}
	for _, name := range []string{"HitBy", "NotHitBy"} {
		namedCases[strings.ToLower(name)] = namedCase{
			params:  map[string]string{"value": "SCA", "time": differs},
			observe: bothOf(func(c *evaluator.Context) any { return c.HitBy[0].Time }),
			want:    []any{0, 3},
		}
	}
	namedCases["hitoverride"] = namedCase{
		params:  map[string]string{"attr": "SCA, AA", "time": differs},
		observe: bothOf(func(c *evaluator.Context) any { return c.HitOverrides[0].Time }),
		want:    []any{0, 3},
	}
	namedCases["hitvelset"] = namedCase{
		params: map[string]string{"x": flag},
		prepare: func(runner, enemy *evaluator.Context) {
			runner.Facing, enemy.Facing = match.FacingRight, match.FacingRight
			runner.GetHit.Xvel, enemy.GetHit.Xvel = 9, 7
		},
		observe: bothOf(func(c *evaluator.Context) any { return c.Velocity.X }),
		want:    []any{0.0, 7.0},
	}
	held := func(runner, enemy *evaluator.Context) { enemy.TargetedBy = []evaluator.TargetedBy{{}} }
	namedCases["hitfallset"] = namedCase{
		params:  map[string]string{"value": flag, "xvel": differs, "yvel": differs},
		prepare: held,
		observe: func(runner, enemy *evaluator.Context) []any {
			return []any{runner.GetHit.Fall, runner.GetHit.FallXvel, enemy.GetHit.Fall, enemy.GetHit.FallXvel, enemy.GetHit.FallYvel}
		},
		want: []any{false, 0.0, true, 3.0, 3.0},
	}
	namedCases["hitfallvel"] = namedCase{
		prepare: func(runner, enemy *evaluator.Context) {
			for _, c := range []*evaluator.Context{runner, enemy} {
				c.MoveType, c.Facing, c.GetHit.HasFallXvel = 'H', match.FacingRight, true
			}
			runner.GetHit.FallXvel, enemy.GetHit.FallXvel = 9, 4
		},
		observe: bothOf(func(c *evaluator.Context) any { return c.Velocity.X }),
		want:    []any{0.0, 4.0},
	}
	namedCases["hitfalldamage"] = namedCase{
		prepare: func(runner, enemy *evaluator.Context) {
			atTen(runner, enemy)
			runner.MoveType, enemy.MoveType = 'H', 'H'
			runner.GetHit.FallDamage, enemy.GetHit.FallDamage = 9, 4
			runner.Health, enemy.Health = 100, 100
		},
		observe: bothOf(func(c *evaluator.Context) any { return c.Health }),
		want:    []any{100, 96},
	}
	namedCases["screenbound"] = namedCase{params: map[string]string{"value": flag}, observe: bothOf(func(c *evaluator.Context) any { return c.ScreenBound }), want: []any{false, true}}
	for name, want := range map[string]float64{"angleset": 3, "angleadd": 5, "anglemul": 6} {
		namedCases[name] = namedCase{
			params:  map[string]string{"value": differs},
			prepare: func(runner, enemy *evaluator.Context) { runner.Angle, enemy.Angle = 2, 2 },
			observe: bothOf(func(c *evaluator.Context) any { return c.Angle }),
			want:    []any{2.0, want},
		}
	}
	namedCases["angledraw"] = namedCase{
		params: map[string]string{"value": differs},
		observe: func(runner, enemy *evaluator.Context) []any {
			return []any{runner.Angle, runner.AngleDraw, enemy.Angle, enemy.AngleDraw}
		},
		want: []any{0.0, false, 3.0, true},
	}
	namedCases["trans"] = namedCase{
		params: map[string]string{"trans": "add", "alpha": differs + ", " + differs},
		observe: func(runner, enemy *evaluator.Context) []any {
			return []any{runner.Trans, runner.TransAlpha, enemy.Trans, enemy.TransAlpha}
		},
		want: []any{"", [2]int{}, "add", [2]int{3, 3}},
	}
	namedCases["sprpriority"] = namedCase{
		params: map[string]string{"value": differs, "layerno": differs},
		observe: func(runner, enemy *evaluator.Context) []any {
			return []any{runner.SprPriority, runner.LayerNo, enemy.SprPriority, enemy.LayerNo}
		},
		want: []any{0, 0, 3, 3},
	}
	namedCases["mapreset"] = namedCase{
		params: map[string]string{"exclude": `"keep"`},
		prepare: func(runner, enemy *evaluator.Context) {
			runner.Maps = map[string]evaluator.Value{"m": evaluator.FloatValue(1)}
			enemy.Maps = map[string]evaluator.Value{"m": evaluator.FloatValue(1)}
		},
		observe: bothMaps,
		want:    []any{1.0, 0.0},
	}
	namedCases["scoreadd"] = namedCase{
		params:  map[string]string{"value": differs},
		observe: func(runner, enemy *evaluator.Context) []any { return []any{runner.Score} },
		want:    []any{[2]float32{0, 3}},
	}
	namedCases["remappal"] = namedCase{
		params: map[string]string{"source": differs + ", 0", "dest": "1, 1"},
		observe: func(runner, enemy *evaluator.Context) []any {
			if len(runner.PalRemapOps) == 0 {
				return []any{evaluator.PalRemapOp{}}
			}
			return []any{runner.PalRemapOps[0]}
		},
		want: []any{evaluator.PalRemapOp{Target: 1, Source: [2]int{3, 0}, Dest: [2]int{1, 1}}},
	}
	namedCases["lifebaraction"] = namedCase{
		params: map[string]string{"time": differs},
		observe: func(runner, enemy *evaluator.Context) []any {
			if len(runner.Events) == 0 {
				return []any{-1.0, 0.0}
			}
			event := runner.Events[len(runner.Events)-1]
			return []any{event.Number("time", -1), event.Number("side", 0)}
		},
		want: []any{3.0, 2.0},
	}
	// Family 5, prepared before anyone acts: the lengths of Width and Height are times the ratio of the two characters' own
	// scales (bytecode.go:9554), those of ModifyShadow times the ratio of the spaces the two are in.
	ownScales := func(runner, enemy *evaluator.Context) {
		runner.Consts, enemy.Consts = evaluator.DefaultConstantsAt(1280, 960), evaluator.DefaultConstantsAt(640, 480)
	}
	namedCases["posfreeze"] = namedCase{params: map[string]string{"value": flag}, observe: bothOf(func(c *evaluator.Context) any { return c.PosFreeze }), want: []any{false, true}}
	namedCases["playerpush"] = namedCase{
		params: map[string]string{"value": flag, "priority": differs, "affectteam": "F"},
		observe: func(runner, enemy *evaluator.Context) []any {
			return []any{runner.PlayerPush, runner.PushPriority, runner.PushAffectTeam, enemy.PlayerPush, enemy.PushPriority, enemy.PushAffectTeam}
		},
		want: []any{false, 0, 0, true, 3, -1},
	}
	namedCases["width"] = namedCase{
		params:  map[string]string{"edge": differs + ", " + differs, "player": "Cond(TeamSide = 1, 8, 6), 4"},
		prepare: ownScales,
		observe: func(runner, enemy *evaluator.Context) []any {
			return []any{runner.Body.Edge, runner.Body.Width, enemy.Body.Edge, enemy.Body.Width}
		},
		want: []any{[2]float64{}, [2]float64{}, [2]float64{1.5, 1.5}, [2]float64{4, 2}},
	}
	namedCases["height"] = namedCase{
		params:  map[string]string{"value": differs + ", 8"},
		prepare: ownScales,
		observe: bothOf(func(c *evaluator.Context) any { return c.Body.Height }),
		want:    []any{[2]float64{}, [2]float64{1.5, 4}},
	}
	inSpaces := func(runner, enemy *evaluator.Context) { runner.LocalScl, enemy.LocalScl = 0.5, 0.25 }
	for name, read := range map[string]func(*evaluator.Context) *evaluator.ShadowModifiers{
		"modifyshadow":     func(c *evaluator.Context) *evaluator.ShadowModifiers { return &c.Shadow },
		"modifyreflection": func(c *evaluator.Context) *evaluator.ShadowModifiers { return &c.Reflection },
	} {
		namedCases[name] = namedCase{
			params:  map[string]string{"offset": differs + ", 4", "window": "1, 2, 3, " + differs, "xscale": differs, "anim": differs},
			prepare: inSpaces,
			observe: func(runner, enemy *evaluator.Context) []any {
				on := read(enemy)
				return []any{read(runner).Offset, on.Offset, on.Window, on.XScale, on.AnimNo, on.AnimPlayerNo, on.SpritePlayerNo}
			},
			want: []any{[2]float64{}, [2]float64{6, 8}, [4]float64{2, 4, 6, 6}, 3.0, 3, 1, 1},
		}
	}
	// Family 6, in the space of the one named: the runner's 0.5 over its 0.25 makes every length twice as long, and
	// the facing of the one named gives the side (bytecode.go:5786-5904, 10977, 11632).
	facingLeft := func(runner, enemy *evaluator.Context) {
		inSpaces(runner, enemy)
		runner.Facing, enemy.Facing = match.FacingRight, match.FacingLeft
	}
	bothVel := bothOf(func(c *evaluator.Context) any { return c.Velocity })
	namedCases["velset"] = namedCase{params: map[string]string{"x": differs, "y": differs}, prepare: facingLeft, observe: bothVel, want: []any{match.Velocity{}, match.Velocity{X: -6, Y: -6}}}
	namedCases["veladd"] = namedCase{
		params: map[string]string{"x": differs, "y": differs},
		prepare: func(runner, enemy *evaluator.Context) {
			facingLeft(runner, enemy)
			enemy.Velocity = match.Velocity{X: 1, Y: 1}
		},
		observe: bothVel,
		want:    []any{match.Velocity{}, match.Velocity{X: -5, Y: -5}},
	}
	// The camera is read in the space of the one named: 8 over 0.25 is 32, and it is where it is drawn and followed at once.
	namedCases["posset"] = namedCase{
		params: map[string]string{"x": differs, "y": differs},
		prepare: func(runner, enemy *evaluator.Context) {
			facingLeft(runner, enemy)
			enemy.Camera = evaluator.Camera{Zoom: 1, Pos: [2]float64{8, 0}}
		},
		observe: bothOf(func(c *evaluator.Context) any { return [3]match.Position{c.Position, c.InterPos, c.HeldPos} }),
		want: []any{
			[3]match.Position{}, [3]match.Position{{X: 38, Y: -6}, {X: 38, Y: -6}, {X: 38, Y: -6}},
		},
	}
	namedCases["posadd"] = namedCase{
		params: map[string]string{"x": differs, "y": differs},
		prepare: func(runner, enemy *evaluator.Context) {
			facingLeft(runner, enemy)
			enemy.Position, enemy.InterPos = match.Position{X: 10, Y: 10}, match.Position{X: 10, Y: 10}
		},
		observe: bothOf(func(c *evaluator.Context) any { return [2]match.Position{c.Position, c.InterPos} }),
		want: []any{
			[2]match.Position{}, [2]match.Position{{X: 4, Y: 4}, {X: 4, Y: 4}},
		},
	}
	namedCases["attackdist"] = namedCase{
		params:  map[string]string{"value": differs + ", " + differs},
		prepare: inSpaces,
		observe: bothOf(func(c *evaluator.Context) any { return c.HitDefGuardDist }),
		want:    []any{[2]float64{}, [2]float64{6, 6}},
	}
	namedCases["offset"] = namedCase{
		params:  map[string]string{"x": differs, "y": differs},
		prepare: inSpaces,
		observe: bothOf(func(c *evaluator.Context) any { return c.DrawOffset }),
		want:    []any{[2]float64{}, [2]float64{6, 6}},
	}
	// The defaults of an Ikemen GO character, the runner's, are not those of a MUGEN one, the enemy's (bytecode.go:11067-11071).
	namedCases["defencemulset"] = namedCase{
		params:  map[string]string{"value": differs},
		prepare: func(runner, enemy *evaluator.Context) { runner.IkemenChar = true },
		observe: bothOf(func(c *evaluator.Context) any { return [2]any{c.CustomDefence, c.DefenceMulOnHit} }),
		want:    []any{[2]any{0.0, false}, [2]any{3.0, false}},
	}
	for _, name := range []string{"PowerSet", "PowerAdd"} {
		namedCases[strings.ToLower(name)] = namedCase{
			params:  map[string]string{"value": differs},
			observe: bothOf(func(c *evaluator.Context) any { return c.Power }),
			want:    []any{0, 3},
		}
	}
	for _, name := range []string{"BindToParent", "BindToRoot"} {
		namedCases[strings.ToLower(name)] = namedCase{
			params: map[string]string{"pos": differs + ", " + differs, "time": differs},
			prepare: func(runner, enemy *evaluator.Context) {
				inSpaces(runner, enemy)
				enemy.IsHelper = true
			},
			observe: bothOf(func(c *evaluator.Context) any { return c.Bind }),
			want:    []any{evaluator.HelperBind{}, evaluator.HelperBind{Root: name == "BindToRoot", Pos: [2]float64{6, 6}, Time: 3}},
		}
	}
	namedCases["modifyplayer"] = namedCase{
		params: map[string]string{"lifemax": "Cond(TeamSide = 1, 700, 650)", "dizzypointsmax": differs},
		prepare: func(runner, enemy *evaluator.Context) {
			runner.Health, enemy.Health, runner.LifeMax, enemy.LifeMax = 800, 800, 1000, 1000
		},
		observe: func(runner, enemy *evaluator.Context) []any {
			return []any{runner.LifeMax, runner.Health, runner.DizzyPointsMax, enemy.LifeMax, enemy.Health, enemy.DizzyPointsMax}
		},
		want: []any{1000, 800, 0, 700, 700, 3},
	}
	namedCases["gethitvarset"] = namedCase{
		params:  map[string]string{"xvel": differs, "fall.yvel": differs, "fall.xvel": differs, "fall.damage": differs, "yaccel": differs, "fall": flag},
		prepare: inSpaces,
		observe: bothOf(func(c *evaluator.Context) any {
			return [7]any{c.GetHit.Xvel, c.GetHit.FallYvel, c.GetHit.FallXvel, c.GetHit.HasFallXvel, c.GetHit.FallDamage, c.GetHit.Yaccel, c.GetHit.Fall}
		}),
		want: []any{[7]any{0.0, 0.0, 0.0, false, 0, 0.0, false}, [7]any{6.0, 6.0, 6.0, true, 3, 6.0, true}},
	}
	// Family 8, animation and colours.
	namedCases["changeanim"] = namedCase{
		params:  map[string]string{"value": differs},
		observe: bothOf(func(c *evaluator.Context) any { return [2]any{c.Anim, c.AnimFromOpponent} }),
		want:    []any{[2]any{0, false}, [2]any{3, false}},
	}
	// ChangeAnim2 shows the animation of the owner of the states of the one named: another's, for the one in them.
	namedCases["changeanim2"] = namedCase{
		params:  map[string]string{"value": differs},
		prepare: func(runner, enemy *evaluator.Context) { enemy.InOpponentStates = true },
		observe: bothOf(func(c *evaluator.Context) any { return [2]any{c.Anim, c.AnimFromOpponent} }),
		want:    []any{[2]any{0, false}, [2]any{3, true}},
	}
	// The effect is written on the one named, the version that gives the default blend is the runner's (bytecode.go:6035-6040).
	namedCases["palfx"] = namedCase{
		params:  map[string]string{"time": differs},
		prepare: func(runner, enemy *evaluator.Context) { runner.MugenVersion = [2]int{1, 1} },
		observe: bothOf(func(c *evaluator.Context) any { return [2]int{c.PalFX.Time, c.PalFX.InvertBlend} }),
		want:    []any{[2]int{}, [2]int{3, -2}},
	}
	trailOf := func(c *evaluator.Context) any {
		if len(c.Events) == 0 {
			return [2]any{"", 0.0}
		}
		return [2]any{c.Events[0].Type, c.Events[0].Number("time", -1)}
	}
	for _, name := range []string{"AfterImage", "AfterImageTime"} {
		namedCases[strings.ToLower(name)] = namedCase{
			params:  map[string]string{"time": differs},
			observe: bothOf(trailOf),
			want:    []any{[2]any{"", 0.0}, [2]any{name, 3.0}},
		}
	}
}

// Each type moved acts on the one its redirectid names, with the parameters read on the one that runs it: the
// fighters are seen before and after, the one named changes as v1.0.0's source says, the runner does not.
func TestControllers_ActOnTheOneNamed(t *testing.T) {
	for name, e := range controllers {
		moved := e.act != nil || e.resolvedAct != nil
		_, hasCase := namedCases[name]
		_, elsewhere := provedElsewhere[name]
		if moved && !hasCase && !elsewhere {
			t.Errorf("%s acts on the fighter named and has no case in namedCases", name)
		}
	}
	for name, c := range namedCases {
		t.Run(name, func(t *testing.T) {
			e := controllers[name]
			if e == nil || (e.act == nil && e.resolvedAct == nil) {
				t.Fatalf("%s does not act on the fighter named", name)
			}
			runner, enemy := redirectedPair()
			if c.prepare != nil {
				c.prepare(runner, enemy)
			}
			before := c.observe(runner, enemy)
			if slices.Equal(before, c.want) {
				t.Fatalf("the case proves nothing: %v is what it starts from", before)
			}
			params := map[string]string{"redirectid": "enemynear, ID"}
			maps.Copy(params, c.params)
			if err := e.runText(cns.Controller{Type: name, Parameters: params}, runner); err != nil {
				t.Fatal(err)
			}
			if got := c.observe(runner, enemy); !slices.Equal(got, c.want) {
				t.Errorf("after the controller: %v, want %v", got, c.want)
			}
		})
	}
}

// The random number of a VarRandom is the match's: the seed that moves is the one of the runner (bytecode.go:11373-11402).
func TestControllers_VarRandomForAnother_DrawsOnTheSeedOfTheRunner(t *testing.T) {
	runner, enemy := redirectedPair()
	runner.RandSeed, enemy.RandSeed = 1234, 1234
	params := map[string]string{"redirectid": "enemynear, ID", "v": "3", "range": "0, 1000"}
	if err := controllers["varrandom"].runText(cns.Controller{Type: "VarRandom", Parameters: params}, runner); err != nil {
		t.Fatal(err)
	}
	if runner.RandSeed == 1234 || enemy.RandSeed != 1234 {
		t.Errorf("seeds %d on the runner and %d on the enemy, want the runner's moved and the enemy's still 1234", runner.RandSeed, enemy.RandSeed)
	}
}

// A plain SelfState goes to the file of the player of the fighter, whether the fighter is a player or a helper (char.go:6762-6771):
// it never puts the fighter in the states of another.
func TestApplyController_SelfState_NeverPutsTheFighterInTheStatesOfAnother(t *testing.T) {
	for name, helper := range map[string]bool{"player": false, "helper": true} {
		t.Run(name, func(t *testing.T) {
			root := &evaluator.Context{}
			ctx := evaluator.Context{IsHelper: helper, Root: root}
			ctx.InOpponentStates = true
			ctrl := cns.Controller{Type: "SelfState", Parameters: map[string]string{"value": "5"}}
			if _, err := ApplyController(ctrl, &ctx, func(int) bool { return true }); err != nil {
				t.Fatal(err)
			}
			if ctx.InOpponentStates || ctx.StateNo != 5 {
				t.Errorf("in the states of another %v, state %d, want false and 5", ctx.InOpponentStates, ctx.StateNo)
			}
		})
	}
}

// The power is the player's: a helper named gives it to its player, whose file of states and constants are not those of
// the runner (powerOwner, v1.0.0, char.go:8796-8821).
func TestControllers_PowerForAHelper_GoesToItsPlayer(t *testing.T) {
	for _, name := range []string{"PowerSet", "PowerAdd"} {
		t.Run(name, func(t *testing.T) {
			runner, enemy := redirectedPair()
			helper := &evaluator.Context{IsHelper: true, Root: enemy, FighterState: match.FighterState{Side: match.SideP2}}
			runner.P2 = helper
			params := map[string]string{"redirectid": "enemynear, ID", "value": differs}
			if err := controllers[strings.ToLower(name)].runText(cns.Controller{Type: name, Parameters: params}, runner); err != nil {
				t.Fatal(err)
			}
			if runner.Power != 0 || helper.Power != 0 || enemy.Power != 3 {
				t.Errorf("powers %d of the runner, %d of the helper named, %d of its player, want 0, 0 and 3", runner.Power, helper.Power, enemy.Power)
			}
		})
	}
}

// A helper that shares the effect of its maker has none of its own to write (bytecode.go:6026-6028).
func TestControllers_PalFXForAHelperWithoutOwnPal_ChangesNothing(t *testing.T) {
	runner, enemy := redirectedPair()
	enemy.SharesPalFX = true
	params := map[string]string{"redirectid": "enemynear, ID", "time": differs}
	if err := controllers["palfx"].runText(cns.Controller{Type: "PalFX", Parameters: params}, runner); err != nil {
		t.Fatal(err)
	}
	if enemy.PalFX.Time != 0 {
		t.Errorf("the effect of the one named lasts %d, want nothing written", enemy.PalFX.Time)
	}
}
