package engine

import (
	"github.com/openkakutou/engine/v2/input"
	"strconv"
	"strings"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

func ctrlWith(typ string, triggers string, params map[string]string) cns.Controller {
	return cns.Controller{Type: typ, Triggers: []string{triggers}, Parameters: params}
}

// spawnerProgram: state 0 spawns helper 5 into state 1000 on its first tick,
// sets var(1) = 7 on its third; state 1000 moves forward 2 a tick and goes to
// 1001 once root,var(1) = 7; 1001 destroys the helper on its second tick.
// extra controllers go into state 0.
func spawnerProgram(helper map[string]string, extra ...cns.Controller) FighterProgram {
	h := map[string]string{"id": "5", "stateno": "1000", "pos": "30, 0"}
	for k, v := range helper {
		h[k] = v
	}
	zero := append([]cns.Controller{
		ctrlWith("Helper", "Time = 0", h),
		ctrlWith("VarSet", "Time = 2", map[string]string{"var(1)": "7"}),
	}, extra...)
	states := map[int]cns.StateDef{
		0: {Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: zero},
		1000: {Number: 1000, Type: cns.StateTypeStanding, Anim: 100, Controllers: []cns.Controller{
			ctrlWith("VelSet", "1", map[string]string{"x": "2"}),
			ctrlWith("ChangeState", "root,var(1) = 7", map[string]string{"value": "1001"}),
		}},
		1001: {Number: 1001, Type: cns.StateTypeStanding, Anim: 100, Controllers: []cns.Controller{
			ctrlWith("DestroySelf", "Time = 1", nil),
		}},
	}
	return FighterProgram{States: states, Animations: []air.Animation{
		{Number: 0, Frames: []air.Frame{{Time: -1}}},
		{Number: 100, Frames: []air.Frame{{Time: -1, Clsn1: projBox}}},
		{Number: 101, Frames: []air.Frame{{Time: -1}}},
	}}
}

// char.go:7214-7290 helperInit: at the spawner's position plus pos, its
// facing; the new helper runs in the same tick (actionPrepare, then
// charList.action), so it has already moved.
func TestTick_AHelperSpawnsAndRunsItsOwnStates(t *testing.T) {
	state, progs, rts := projMatch(t, spawnerProgram(nil), 900)
	_, all := runProj(t, state, progs, rts, 2)
	hs := all[0].Helpers[match.SideP1]
	if len(hs) != 1 {
		t.Fatalf("helpers after tick 1 = %d, want 1", len(hs))
	}
	h := hs[0].Context
	if !h.IsHelper || h.HelperID != 5 || h.StateNo != 1000 || h.Anim != 100 || h.Facing != match.FacingRight || h.Position.X != 32 {
		t.Errorf("helper = id %d state %d anim %d facing %v x %v, want 5, 1000, 100, right, 32", h.HelperID, h.StateNo, h.Anim, h.Facing, h.Position.X)
	}
	if x := all[1].Helpers[match.SideP1][0].Context.Position.X; x != 34 {
		t.Errorf("tick 2 x = %v, want 34", x)
	}
}

func TestTick_AHelperReadsItsRootAndDestroysItself(t *testing.T) {
	state, progs, rts := projMatch(t, spawnerProgram(nil), 900)
	_, all := runProj(t, state, progs, rts, 6)
	if hs := all[2].Helpers[match.SideP1]; len(hs) != 1 || hs[0].Context.StateNo != 1001 {
		t.Fatalf("tick 3 helpers = %d, want one in state 1001 (root,var(1) = 7 since the player's tick 3)", len(hs))
	}
	if n := len(all[3].Helpers[match.SideP1]); n != 0 {
		t.Errorf("tick 4 helpers = %d, want 0 after DestroySelf at Time = 1", n)
	}
}

func TestTick_AHelperWithANegativeFacingFacesAway(t *testing.T) {
	state, progs, rts := projMatch(t, spawnerProgram(map[string]string{"facing": "-1"}), 900)
	_, all := runProj(t, state, progs, rts, 1)
	h := all[0].Helpers[match.SideP1][0].Context
	if h.Facing != match.FacingLeft || h.Position.X != 28 {
		t.Errorf("helper facing %v x %v, want left, 28 (30 ahead, then 2 back toward its facing)", h.Facing, h.Position.X)
	}
}

func TestTick_AHelpersHitDefHitsTheOpponent(t *testing.T) {
	prog := spawnerProgram(nil)
	s := prog.States[1000]
	s.MoveType = cns.MoveTypeAttack
	s.Controllers = append(s.Controllers, ctrlWith("HitDef", "1", map[string]string{"attr": "S, SA", "damage": "25"}))
	prog.States[1000] = s
	state, progs, rts := projMatch(t, prog, 40)
	final, all := runProj(t, state, progs, rts, 2)
	// The damage of the hit of tick 1 is taken on tick 2 (char.go:12612-12617).
	if h := final.State.Fighters[match.SideP2].Health; h != 975 {
		t.Errorf("defender life = %d, want 975", h)
	}
	h := all[0].Helpers[match.SideP1][0].Context
	final = all[0]
	if h.MoveContactTime != 1 || final.Fighters[match.SideP1].Context.MoveContactTime != 0 {
		t.Errorf("contact: helper %d, player %d; want the helper's only", h.MoveContactTime, final.Fighters[match.SideP1].Context.MoveContactTime)
	}
}

func TestTick_AHelpersProjectileBelongsToThePlayer(t *testing.T) {
	prog := spawnerProgram(nil)
	s := prog.States[1000]
	s.Controllers = append([]cns.Controller{ctrlWith("Projectile", "Time = 0", map[string]string{"projanim": "100", "velocity": "1, 0"})}, s.Controllers...)
	prog.States[1000] = s
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 1)
	if n := len(all[0].Projectiles[match.SideP1]); n != 1 {
		t.Errorf("player projectiles = %d, want 1 (thrown by its helper)", n)
	}
}

// char.go:7172-7178: past HelperMax (56, defaultConfig.ini) a Helper
// controller does nothing but warn.
func TestTick_HelpersAreCappedAtHelperMax(t *testing.T) {
	prog := spawnerProgram(map[string]string{"stateno": "1001"})
	zero := prog.States[0]
	zero.Controllers[0].Triggers = []string{"1"}
	prog.States[0] = zero
	one := prog.States[1001]
	one.Controllers = nil // never destroyed
	prog.States[1001] = one
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 60)
	if n := len(all[59].Helpers[match.SideP1]); n != 56 {
		t.Errorf("helpers = %d, want 56", n)
	}
	warned := false
	for _, w := range all[56].Warnings[match.SideP1] {
		warned = warned || strings.Contains(w, "Reached limit of 56 helpers")
	}
	if !warned {
		t.Errorf("tick 57 warnings = %v, want the helper limit", all[56].Warnings[match.SideP1])
	}
}

// helperInit enters the state of the Helper controller with changeStateEx, which enters an empty state when the character lacks
// it, with a warning (char.go:6936-6939, 6636-6647): the helper exists and is counted from the tick it is made.
func TestTick_AHelperIntoAMissingStateIsMadeAndCounted(t *testing.T) {
	prog := spawnerProgram(map[string]string{"stateno": "4242"},
		ctrlWith("VarSet", "NumHelper = 1 && NumHelper(5) = 1", map[string]string{"var(4)": "1"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 1)
	if n := len(all[0].Helpers[match.SideP1]); n != 1 {
		t.Fatalf("helpers = %d, want 1", n)
	}
	if got := all[0].Fighters[match.SideP1].Context.Vars[4]; got != 1 {
		t.Errorf("var(4) = %d, want 1: NumHelper and NumHelper(5) count it in the tick it is made", got)
	}
	if got := all[0].Helpers[match.SideP1][0].Context.StateNo; got != 4242 {
		t.Errorf("StateNo = %d, want 4242", got)
	}
}

// The empty state has no controllers: the helper stays in it tick after tick.
func TestTick_AHelperInAMissingStateStaysThere(t *testing.T) {
	state, progs, rts := projMatch(t, spawnerProgram(map[string]string{"stateno": "4242"}), 900)
	_, all := runProj(t, state, progs, rts, 11)
	helpers := all[10].Helpers[match.SideP1]
	if len(helpers) != 1 {
		t.Fatalf("helpers = %d, want 1 ten ticks later", len(helpers))
	}
	if h := helpers[0].Context; h.StateNo != 4242 || h.Time != 11 {
		t.Errorf("state %d at time %d, want 4242 at 11 (it counts its first turn, the tick it is made)", h.StateNo, h.Time)
	}
}

// A ChangeState sent to it through redirectid takes it to a state that exists.
func TestTick_AHelperInAMissingStateLeavesByAChangeStateThroughRedirectID(t *testing.T) {
	prog := spawnerProgram(map[string]string{"stateno": "4242"},
		ctrlWith("ChangeState", "Time = 5", map[string]string{"value": "1002", "redirectid": "helper(5), ID"}))
	prog.States[1002] = cns.StateDef{Number: 1002, Type: cns.StateTypeStanding, Anim: 100}
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 9)
	if got := all[4].Helpers[match.SideP1][0].Context.StateNo; got != 4242 {
		t.Errorf("StateNo before the change = %d, want 4242", got)
	}
	if got := all[8].Helpers[match.SideP1][0].Context.StateNo; got != 1002 {
		t.Errorf("StateNo after the change = %d, want 1002", got)
	}
}

// The character of .zss states lacks the state as well, and the animation 0.
func TestTick_AZssHelperIntoAMissingStateIsMadeAndStaysThere(t *testing.T) {
	prog := zssProgram(t, "[Statedef 0; type: S; physics: S; ctrl: 1;]\n"+
		"if time = 0 {\n  helper{id: 5; stateno: 4242; pos: 30, 0}\n}\n")
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 11)
	helpers := all[10].Helpers[match.SideP1]
	if len(helpers) != 1 {
		t.Fatalf("helpers = %d, want 1", len(helpers))
	}
	if h := helpers[0].Context; h.StateNo != 4242 || h.Time != 11 {
		t.Errorf("state %d at time %d, want 4242 at 11 (it counts its first turn, the tick it is made)", h.StateNo, h.Time)
	}
}

// The warning is the one of any change to a state the character lacks, given once.
func TestTick_AHelperIntoAMissingStateWarnsOnce(t *testing.T) {
	state, progs, rts := projMatch(t, spawnerProgram(map[string]string{"stateno": "4242"}), 900)
	_, all := runProj(t, state, progs, rts, 5)
	n := 0
	for _, res := range all {
		for _, side := range res.Warnings {
			for _, w := range side {
				if w == "changed to invalid state 4242 (from state 0)" {
					n++
				}
			}
		}
	}
	if n != 1 {
		t.Errorf("%d warnings of state 4242 from state 0, want 1", n)
	}
}

// numHelper reads sys.chars, which newHelper appends to at once
// (char.go:6162-6177, 7156-7210): a helper made earlier in the tick counts,
// so a "!numhelper(5)" guard makes only one.
func TestTick_AHelperMadeThisTickCountsForNumHelperAtOnce(t *testing.T) {
	prog := spawnerProgram(nil)
	zero := prog.States[0]
	guarded := ctrlWith("Helper", "!numhelper(5)", map[string]string{"id": "5", "stateno": "1000"})
	zero.Controllers = []cns.Controller{guarded}
	prog.States[0] = zero
	one := prog.States[1000]
	one.Controllers = append([]cns.Controller{ctrlWith("Helper", "!numhelper(5)", map[string]string{"id": "5", "stateno": "1000"})}, one.Controllers...)
	prog.States[1000] = one
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 3)
	if n := len(all[2].Helpers[match.SideP1]); n != 1 {
		t.Errorf("helpers = %d, want 1", n)
	}
}

// ParentVarAdd / ParentVarSet (bytecode.go): a helper's writes land in its
// parent's variables, the player's here; a player running one does nothing.
func TestTick_AHelperWritesItsParentsVariables(t *testing.T) {
	prog := spawnerProgram(nil, ctrlWith("ParentVarSet", "1", map[string]string{"var(9)": "99"}))
	st := prog.States[1000]
	st.Controllers = append(st.Controllers,
		ctrlWith("ParentVarAdd", "1", map[string]string{"var(3)": "1"}),
		ctrlWith("ParentVarSet", "1", map[string]string{"fv": "2", "value": "0.5"}))
	prog.States[1000] = st
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 2)
	p := all[1].Fighters[match.SideP1].Context
	if p.Vars[3] != 2 || p.FVars[2] != 0.5 {
		t.Errorf("player var(3) %d fvar(2) %v, want 2 (one add a tick) and 0.5", p.Vars[3], p.FVars[2])
	}
	if p.Vars[9] != 0 {
		t.Errorf("player var(9) = %d, want 0: a player's ParentVarSet does nothing", p.Vars[9])
	}
}

// bindToPlayer (char.go:10262-10312): a BindToParent helper stands at its
// parent plus pos, x toward the parent's facing, y down, for its time.
func TestTick_ABoundHelperFollowsItsParent(t *testing.T) {
	prog := spawnerProgram(nil, ctrlWith("VelSet", "1", map[string]string{"x": "3"}))
	st := prog.States[1000]
	st.Controllers = append(st.Controllers, ctrlWith("BindToParent", "1", map[string]string{"pos": "10, -20", "time": "-1", "facing": "-1"}))
	prog.States[1000] = st
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 3)
	p := all[2].Fighters[match.SideP1].Context
	h := all[2].Helpers[match.SideP1][0].Context
	if h.Position.X != p.Position.X+10 || h.Position.Y != p.Position.Y+20 {
		t.Errorf("helper at %v, player at %v, want the player plus 10, 20 up", h.Position, p.Position)
	}
	if h.Facing == p.Facing {
		t.Errorf("helper facing %v, want away from the player's %v (facing -1)", h.Facing, p.Facing)
	}
}

// A helper's bind is applied once everyone has acted (Char.update, char.go:12892-12894): an attacking helper,
// which acts before its idle player, stands where the player has walked to.
func TestTick_ABoundHelperThatActsFirstFollowsItsPlayersMoveOfTheTick(t *testing.T) {
	prog := spawnerProgram(nil, ctrlWith("VelSet", "1", map[string]string{"x": "3"}))
	st := prog.States[1000]
	st.MoveType = cns.MoveTypeAttack
	st.Controllers = []cns.Controller{ctrlWith("BindToRoot", "1", map[string]string{"pos": "10, 0", "time": "1"})}
	prog.States[1000] = st
	state, progs, rts := projMatch(t, prog, 900)
	res, _ := runProj(t, state, progs, rts, 3)
	p, h := res.Fighters[match.SideP1].Context, res.Helpers[match.SideP1][0].Context
	if p.Position.X != 9 || h.Position.X != 19 {
		t.Errorf("player at %v, helper at %v, want 9 and 19", p.Position.X, h.Position.X)
	}
}

// A helper bound to a player pushed in the tick is put back at its place before the hit detection
// (rebindIfPushed walks every char, char.go:14905-14918).
func TestTick_ABoundHelperFollowsItsPushedPlayerInTheSameTick(t *testing.T) {
	prog := spawnerProgram(nil)
	st := prog.States[1000]
	st.Controllers = []cns.Controller{ctrlWith("BindToRoot", "1", map[string]string{"pos": "10, 0", "time": "-1"})}
	prog.States[1000] = st
	for i := range prog.Animations {
		prog.Animations[i].Frames[0].Clsn2 = []air.ClsnBox{{Left: -10, Top: -50, Right: 10, Bottom: 0}}
	}
	state, progs, rts := projMatch(t, prog, 10)
	res, _ := runProj(t, state, progs, rts, 1)
	p, h := res.Fighters[match.SideP1].Context, res.Helpers[match.SideP1][0].Context
	if p.Position.X >= 0 {
		t.Fatalf("player at %v, want it pushed left of 0", p.Position.X)
	}
	if h.Position.X != p.Position.X+10 {
		t.Errorf("helper at %v with its player at %v, want 10 before it", h.Position.X, p.Position.X)
	}
}

// A helper has no command list in the tick it is made: it reads every command as false and its keys count from
// the next tick, whatever its player held (Char.tick makes c.cmd, char.go:13097-13109; command, 5672): Lei-Lei's
// helper took its player for a computer by a key it read alone. One without keyctrl never reads any.
func TestTick_AHelperReadsNoCommandInTheTickItIsMade(t *testing.T) {
	for _, c := range []struct {
		keyctrl string
		want    [3]int
	}{{"1", [3]int{0, 1, 1}}, {"0", [3]int{}}} {
		prog := spawnerProgram(map[string]string{"keyctrl": c.keyctrl})
		st := prog.States[1000]
		st.Controllers = []cns.Controller{ctrlWith("VarSet", "1", map[string]string{"var(1)": `command = "hold_a"`})}
		prog.States[1000] = st
		prog.Commands = cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1}, Commands: []cmd.Command{{Name: "hold_a", Input: "/a"}}}
		state, progs, rts := projMatch(t, prog, 900)
		s := *state
		var got [3]int
		for i := range got {
			hold := [2]input.TickInput{{Buttons: map[string]bool{"a": true}}}
			res, err := Tick(s, progs, rts, hold, TickConfig{Bounds: testBounds(), Tick: i + 1, ComboWindow: 60})
			if err != nil {
				t.Fatal(err)
			}
			s, rts = res.State, res.Fighters
			got[i] = res.Helpers[match.SideP1][0].Context.Vars[1]
		}
		if got != c.want {
			t.Errorf("keyctrl %s: the held key reads %v in the first ticks, want %v", c.keyctrl, got, c.want)
		}
	}
}

// helperHitter is spawnerProgram with a helper whose state 1000 lands a
// HitDef with params on its first tick, and an empty state 1002.
func helperHitter(params map[string]string) FighterProgram {
	prog := spawnerProgram(nil)
	s := prog.States[1000]
	s.MoveType = cns.MoveTypeAttack
	hd := map[string]string{"attr": "S, SA", "damage": "25"}
	for k, v := range params {
		hd[k] = v
	}
	s.Controllers = append(s.Controllers, ctrlWith("HitDef", "1", hd))
	prog.States[1000] = s
	prog.States[1002] = cns.StateDef{Number: 1002, Type: cns.StateTypeStanding, Anim: 100}
	return prog
}

// char.go:12194-12209: the hitting char is the helper, so p1stateno sends
// the helper, not the player, into that state.
func TestTick_AHelpersP1StateNoIsTheHelpers(t *testing.T) {
	state, progs, rts := projMatch(t, helperHitter(map[string]string{"p1stateno": "1002"}), 40)
	final, _ := runProj(t, state, progs, rts, 1)
	h := final.Helpers[match.SideP1][0].Context
	p := final.Fighters[match.SideP1].Context
	if h.StateNo != 1002 || p.StateNo != 0 {
		t.Errorf("states: helper %d, player %d; want 1002, 0", h.StateNo, p.StateNo)
	}
}

// char.go:13125-13129: the helper's hit adds to its own hit count.
func TestTick_AHelpersHitCountsForTheHelper(t *testing.T) {
	state, progs, rts := projMatch(t, helperHitter(nil), 40)
	final, _ := runProj(t, state, progs, rts, 1)
	h := final.Helpers[match.SideP1][0].Context
	p := final.Fighters[match.SideP1].Context
	if h.HitCount != 1 || p.HitCount != 0 {
		t.Errorf("hit counts: helper %d, player %d; want 1, 0", h.HitCount, p.HitCount)
	}
}

// char.go:12194-12198: p1facing -1 turns the helper that hit, not the player, at
// the end of the helper's next action (char.go:12591-12592).
func TestTick_AHelpersP1FacingTurnsTheHelper(t *testing.T) {
	state, progs, rts := projMatch(t, helperHitter(map[string]string{"p1facing": "-1"}), 40)
	final, _ := runProj(t, state, progs, rts, 2)
	h := final.Helpers[match.SideP1][0].Context
	p := final.Fighters[match.SideP1].Context
	if h.Facing != match.FacingLeft || p.Facing != match.FacingRight {
		t.Errorf("facing: helper %v, player %v; want left, right", h.Facing, p.Facing)
	}
}

// helperInit gives the helper control before its first state runs
// (changeStateEx(st, pn, 0, 1)); the state's header then takes it away.
func TestTick_AHelpersFirstStateHeaderSetsItsControl(t *testing.T) {
	for ctrl, want := range map[string]bool{"0": false, "": true} {
		prog := spawnerProgram(nil)
		s := prog.States[1000]
		s.Written = map[string]string{}
		if ctrl != "" {
			s.Written["ctrl"] = ctrl
		}
		prog.States[1000] = s
		state, progs, rts := projMatch(t, prog, 900)
		_, all := runProj(t, state, progs, rts, 1)
		if got := all[0].Helpers[match.SideP1][0].Context.Ctrl; got != want {
			t.Errorf("header ctrl %q: helper ctrl %v, want %v", ctrl, got, want)
		}
	}
}

// getTarget (char.go:8561-8586) is any char's: a helper that threw the
// enemy moves it on with its own TargetState.
func TestTick_AHelpersTargetStateMovesTheEnemyItHit(t *testing.T) {
	prog := spawnerProgram(nil)
	s := prog.States[1000]
	s.MoveType = cns.MoveTypeAttack
	s.Controllers = []cns.Controller{
		ctrlWith("VelSet", "1", map[string]string{"x": "2"}),
		ctrlWith("HitDef", "Time = 0", map[string]string{"attr": "S, NT", "hitflag": "MAF", "p2stateno": "850"}),
		ctrlWith("TargetState", "NumTarget", map[string]string{"value": "851"}),
	}
	prog.States[1000] = s
	for _, n := range []int{850, 851} {
		prog.States[n] = cns.StateDef{Number: n, Type: cns.StateTypeAir, MoveType: "H", Physics: "N"}
	}
	state, progs, rts := projMatch(t, prog, 40)
	_, all := runProj(t, state, progs, rts, 4)
	c := all[3].Fighters[match.SideP2].Context
	if c.StateNo != 851 || !c.InOpponentStates {
		t.Errorf("enemy in state %d (opponent's %v), want 851 of the helper's player", c.StateNo, c.InOpponentStates)
	}
}

// char.go:7197, 7262: a helper is written in the spawner's space, and a postype p2
// origin is the opponent's place converted to it. The spawner is 320 wide, the
// opponent 640 wide at x 100 (50 in the common space) facing right: pos 10 gives
// 100 * (0.5 / 1) + 10 = 60, and the helper's localscl is the spawner's, 1.
func TestSpawnHelpers_PostypeP2OfAnotherSpace_IsConvertedToTheSpawnersSpace(t *testing.T) {
	wide, err := evaluator.ParseConstantFilesAt(640, 480)
	if err != nil {
		t.Fatal(err)
	}
	prog := FighterProgram{States: map[int]cns.StateDef{1000: standing(1000)}}
	rt := FighterRuntime{}
	opponent := &evaluator.Context{Consts: wide, FighterState: match.FighterState{Position: match.Position{X: 100}, Facing: match.FacingRight}}
	spawner := &evaluator.Context{NewHelpers: []evaluator.HelperSpawn{{ID: 1, StateNo: 1000, PosType: "p2", Pos: [2]float64{10, 0}, Facing: 1, P2From: evaluator.P2Place{Valid: true, Position: opponent.Position, Facing: opponent.Facing, Scl: opponent.Scl()}}}}
	spawnHelpers(&rt, spawner, 0, prog, nil, new(int32))
	if len(rt.Helpers) != 1 {
		t.Fatalf("%d helpers, want 1", len(rt.Helpers))
	}
	if got := rt.Helpers[0].Context.Position.X; got != 60 {
		t.Errorf("helper x = %v, want 60", got)
	}
}

// char.go:10272-10282: a helper of a 320-wide spawner bound to a 640-wide parent at
// x 100 with pos 5: 100 * 0.5 + 5 = 55.
func TestBindHelper_ParentOfAnotherSpace_IsReadInTheHelpersSpace(t *testing.T) {
	wide, err := evaluator.ParseConstantFilesAt(640, 480)
	if err != nil {
		t.Fatal(err)
	}
	rt := FighterRuntime{Context: evaluator.Context{Consts: wide, FighterState: match.FighterState{Position: match.Position{X: 100}, Facing: match.FacingRight}}}
	h := Helper{}
	h.Context.Bind = evaluator.HelperBind{Time: 1, Pos: [2]float64{5, 0}}
	bindHelper(&rt, &h)
	if h.Context.Position.X != 55 {
		t.Errorf("helper x = %v, want 55", h.Context.Position.X)
	}
}

// hitDetectionPlayer (char.go:14122-14376) runs once for each char, helpers
// included, so two helpers that touch the enemy in one tick both hit it in
// that tick, their damage adding up (ghv.damage +=, char.go:11977).
func TestTick_TwoHelpersTouchingTheEnemyBothHitItInTheSameTick(t *testing.T) {
	prog := helperHitter(nil)
	zero := prog.States[0]
	zero.Controllers = append(zero.Controllers, ctrlWith("Helper", "Time = 0", map[string]string{"id": "6", "stateno": "1000", "pos": "30, 0"}))
	prog.States[0] = zero
	state, progs, rts := projMatch(t, prog, 40)
	final, all := runProj(t, state, progs, rts, 2)
	helpers := all[0].Helpers[match.SideP1]
	if len(helpers) != 2 {
		t.Fatalf("helpers after tick 1 = %d, want 2", len(helpers))
	}
	for _, h := range helpers {
		if h.Context.MoveContactTime != 1 {
			t.Errorf("helper %d contact time after tick 1 = %d, want 1 (it hit in the tick it appeared)", h.Context.HelperID, h.Context.MoveContactTime)
		}
	}
	// The damage of the hits of tick 1 is taken on tick 2 (char.go:12612-12617).
	if life := final.State.Fighters[match.SideP2].Health; life != 950 {
		t.Errorf("defender life after tick 2 = %d, want 950 (two hits of 25)", life)
	}
}

// helperInit places the helper from the spawner's position when the Helper
// controller runs (helperPos, char.go:7214-7215, 7256): the spawner's own
// movement comes after its states (posUpdate, char.go:12583).
func TestTick_AHelperIsPlacedWhereItsSpawnerStoodWhenTheControllerRan(t *testing.T) {
	prog := spawnerProgram(nil, ctrlWith("VelSet", "Time = 0", map[string]string{"x": "3"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 1)
	spawner := all[0].Fighters[match.SideP1].Context
	if spawner.Position.X != 3 {
		t.Fatalf("spawner x after tick 1 = %v, want 3 (it moved after the controller)", spawner.Position.X)
	}
	if x := all[0].Helpers[match.SideP1][0].Context.Position.X; x != 32 {
		t.Errorf("helper x after tick 1 = %v, want 32 (spawner at 0 when the controller ran, 30 ahead, then its own 2)", x)
	}
}

// A helper's Clsn boxes are scaled by the size.xscale of the character whose
// animation it shows, its player's, not by the helper's own size.xscale, which
// only draws it smaller, unless the Helper writes ownclsnscale (clsnScaleLocal,
// char.go:8070-8082).
func TestTick_AHelpersHitBoxFollowsItsPlayersSizeUnlessOwnClsnScale(t *testing.T) {
	for _, tc := range []struct {
		name  string
		extra map[string]string
		want  int
	}{
		{"its player's scale", map[string]string{"size.xscale": "0.2"}, 975},
		{"its own scale with ownclsnscale", map[string]string{"size.xscale": "0.2", "ownclsnscale": "1"}, 1000},
	} {
		prog := helperHitter(nil)
		for k, v := range tc.extra {
			prog.States[0].Controllers[0].Parameters[k] = v
		}
		// The helper stands at 32 with a box of 5 either side of it: touching
		// the defender's box (35 to 45) at full size, not at a fifth of it.
		state, progs, rts := projMatch(t, prog, 40)
		final, _ := runProj(t, state, progs, rts, 2)
		if life := final.State.Fighters[match.SideP2].Health; life != tc.want {
			t.Errorf("%s: defender life = %d, want %d", tc.name, life, tc.want)
		}
	}
}

// A helper's ParentVarSet acts at once (bytecode.go ParentVarSet writes the
// parent's variable): the controllers after it in the same tick read it,
// as Kira's AI helper does when it destroys itself on the root's var(58) it
// has just set.
func TestTick_AHelpersParentVarSetIsReadByItsLaterControllersInTheSameTick(t *testing.T) {
	prog := spawnerProgram(nil)
	s := prog.States[1000]
	s.Controllers = append(s.Controllers,
		ctrlWith("ParentVarSet", "1", map[string]string{"var(9)": "99"}),
		ctrlWith("VarSet", "1", map[string]string{"var(1)": "root,var(9)"}),
		ctrlWith("VarSet", "1", map[string]string{"var(2)": "parent,var(9)"}),
	)
	prog.States[1000] = s
	state, progs, rts := projMatch(t, prog, 900)
	final, _ := runProj(t, state, progs, rts, 1)
	h := final.Helpers[match.SideP1][0].Context
	if h.Vars[1] != 99 || h.Vars[2] != 99 {
		t.Errorf("the helper read root,var(9) = %d and parent,var(9) = %d after writing 99, want 99 and 99", h.Vars[1], h.Vars[2])
	}
}

// targetState only queues the change (stateChange1, char.go:8739-8749): the
// target's animation of the state it leaves steps with the tick's, and the
// new one starts at the target's next action, at element time 0.
func TestTick_AHelpersTargetStateLeavesTheTargetsNewAnimationAtItsStart(t *testing.T) {
	prog := spawnerProgram(nil)
	s := prog.States[1000]
	s.MoveType = cns.MoveTypeAttack
	s.Controllers = []cns.Controller{
		ctrlWith("VelSet", "1", map[string]string{"x": "2"}),
		ctrlWith("HitDef", "Time = 0", map[string]string{"attr": "S, NT", "hitflag": "MAF", "p2stateno": "850"}),
		ctrlWith("TargetState", "NumTarget", map[string]string{"value": "851"}),
	}
	prog.States[1000] = s
	for _, n := range []int{850, 851} {
		prog.States[n] = cns.StateDef{Number: n, Type: cns.StateTypeAir, MoveType: "H", Physics: "N", Anim: 100}
	}
	state, progs, rts := projMatch(t, prog, 40)
	_, all := runProj(t, state, progs, rts, 6)
	for i, res := range all {
		c := res.Fighters[match.SideP2].Context
		if c.StateNo == 851 && c.Time == 0 {
			if c.AnimElapsed != 0 {
				t.Errorf("tick %d: target entered 851 with animation time %d, want 0", i+1, c.AnimElapsed)
			}
			return
		}
	}
	t.Skip("no tick shows the target at time 0 of 851")
}

// A HitOverride's stateno is queued as a TargetState's is (char.go:13205-13212):
// the animation the fighter shows steps with the tick's as any does (Char.tick, char.go:13049-13062),
// and that of the state entered starts when the fighter acts. Mr X goes on to the next element of its
// walk in the tick its armor catches a hit.
func TestTick_AHitOverridesStateLeavesTheFightersNewAnimationAtItsStart(t *testing.T) {
	state, progs, rts := projMatch(t, helperHitter(nil), 40)
	defender := hurtProgram(ctrlWith("HitOverride", "1", map[string]string{"attr": "SCA, SA", "stateno": "851", "time": "10"}))
	defender.States[851] = cns.StateDef{Number: 851, Type: cns.StateTypeStanding, MoveType: "H", Anim: 100}
	defender.Animations = append(defender.Animations, air.Animation{Number: 100, Frames: []air.Frame{{Time: -1}}})
	progs[1] = defender
	rt, err := defender.NewRuntime(state.Fighters[match.SideP2])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt
	_, all := runProj(t, state, progs, rts, 6)
	for i, res := range all[:len(all)-1] {
		c, next := res.Fighters[match.SideP2].Context, all[i+1].Fighters[match.SideP2].Context
		if c.StateNo != 851 {
			continue
		}
		if c.Anim != 0 || c.AnimElapsed != i+1 {
			t.Errorf("tick %d: animation %d at time %d as the hit is caught, want 0 at %d", i+1, c.Anim, c.AnimElapsed, i+1)
		}
		if next.Anim != 100 || next.AnimElapsed != 1 {
			t.Errorf("tick %d: animation %d at time %d, want 100 at 1", i+2, next.Anim, next.AnimElapsed)
		}
		return
	}
	t.Fatal("the fighter never entered 851")
}

// A fighter hit in the tick still looks idle to a second hit of that tick
// (hittmp -1, char.go:14339-14341, 11108-11115): two helpers whose HitDefs
// hit only a fighter that is not in a hit ("-") both hit it.
func TestTick_TwoHelpersWithTheMinusHitFlagBothHitAnIdleEnemyInTheSameTick(t *testing.T) {
	prog := helperHitter(map[string]string{"hitflag": "M-"})
	zero := prog.States[0]
	zero.Controllers = append(zero.Controllers, ctrlWith("Helper", "Time = 0", map[string]string{"id": "6", "stateno": "1000", "pos": "30, 0"}))
	prog.States[0] = zero
	state, progs, rts := projMatch(t, prog, 40)
	final, _ := runProj(t, state, progs, rts, 2)
	if life := final.State.Fighters[match.SideP2].Health; life != 950 {
		t.Errorf("defender life after tick 2 = %d, want 950 (both hits)", life)
	}
}

// A fighter thrown in the tick takes no other hit of it (char.go:11458-11461).
func TestTick_AHelpersThrowKeepsTheSecondHelperOfTheTickFromHittingTheVictim(t *testing.T) {
	prog := helperHitter(map[string]string{"attr": "S, NT"})
	zero := prog.States[0]
	zero.Controllers = append(zero.Controllers, ctrlWith("Helper", "Time = 0", map[string]string{"id": "6", "stateno": "1000", "pos": "30, 0"}))
	prog.States[0] = zero
	state, progs, rts := projMatch(t, prog, 40)
	final, _ := runProj(t, state, progs, rts, 2)
	if life := final.State.Fighters[match.SideP2].Health; life != 975 {
		t.Errorf("defender life after tick 2 = %d, want 975 (one throw only)", life)
	}
}

// GetHitVar(damage) is the sum of the tick's hits (ghv.damage +=, char.go:11977).
func TestTick_GetHitVarDamageAddsUpTheHitsOfTheTick(t *testing.T) {
	prog := helperHitter(nil)
	zero := prog.States[0]
	zero.Controllers = append(zero.Controllers, ctrlWith("Helper", "Time = 0", map[string]string{"id": "6", "stateno": "1000", "pos": "30, 0"}))
	prog.States[0] = zero
	state, progs, rts := projMatch(t, prog, 40)
	_, all := runProj(t, state, progs, rts, 1)
	if d := all[0].Fighters[match.SideP2].Context.GetHit.Damage; d != 50 {
		t.Errorf("get hit damage after tick 1 = %d, want 50", d)
	}
}

// A helper whose parent helper is gone has no parent: its ParentVarSet does nothing, it does not write its player's
// variable (char.go:5188-5199, 8288-8298).
func TestTick_AHelperWhoseParentHelperIsGone_WritesNothingInItsPlayer(t *testing.T) {
	prog := spawnerProgram(nil)
	prog.States[1000] = standing(1000,
		ctrlWith("Helper", "Time = 0", map[string]string{"id": "6", "stateno": "2000"}),
		ctrlWith("DestroySelf", "Time = 1", nil))
	prog.States[2000] = standing(2000, ctrlWith("ParentVarSet", "1", map[string]string{"var(9)": "99"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 6)
	if got := all[5].Fighters[match.SideP1].Context.Vars[9]; got != 0 {
		t.Errorf("player var(9) = %d, want 0", got)
	}
	children := all[5].Helpers[match.SideP1]
	if len(children) != 1 || children[0].Context.HelperID != 6 {
		t.Fatalf("helpers at tick 6 = %d, want the child alone", len(children))
	}
}

// A helper writes in each kind of variable of its root, set and added, past the slots too.
func TestTick_AHelperWritesEveryKindOfVariableOfItsRoot(t *testing.T) {
	prog := spawnerProgram(nil)
	prog.States[1000] = standing(1000,
		ctrlWith("RootVarSet", "1", map[string]string{"var(9)": "99"}),
		ctrlWith("RootVarSet", "1", map[string]string{"sysvar(2)": "5"}),
		ctrlWith("RootVarSet", "1", map[string]string{"fvar(3)": "0.5"}),
		ctrlWith("RootVarSet", "1", map[string]string{"sysfvar(1)": "1.5"}),
		ctrlWith("RootVarSet", "1", map[string]string{"var(100)": "5"}),
		ctrlWith("RootVarAdd", "1", map[string]string{"var(100)": "3"}),
		ctrlWith("RootVarAdd", "1", map[string]string{"var(9)": "1"}))
	state, progs, rts := projMatch(t, prog, 900)
	final, _ := runProj(t, state, progs, rts, 1)
	root := final.Fighters[match.SideP1].Context
	if root.Vars[9] != 100 || root.SysVars[2] != 5 || root.FVars[3] != 0.5 || root.SysFVars[1] != 1.5 || extraVar(&root, 100) != 8 {
		t.Errorf("var(9) %d, sysvar(2) %d, fvar(3) %v, sysfvar(1) %v, var(100) %d, want 100, 5, 0.5, 1.5 and 8", root.Vars[9], root.SysVars[2], root.FVars[3], root.SysFVars[1], extraVar(&root, 100))
	}
}

// A helper writes in the map of its root, by a controller and by an assignment in an expression: the player reads it.
func TestTick_AHelperWritesTheMapOfItsRoot(t *testing.T) {
	prog := spawnerProgram(nil, recordVar("5", "map(x)", "Time = 1"), recordVar("6", "map(y)", "Time = 1"))
	prog.States[1000] = standing(1000,
		ctrlWith("RootMapSet", "Time = 0", map[string]string{"map(x)": "3"}),
		recordVar("1", "root, map(y) := 4", "Time = 0"))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 3)
	player := all[2].Fighters[match.SideP1].Context
	if got := evaluator.MapValueIn(player.Maps, "x").Number; got != 3 {
		t.Errorf("map(x) of the player = %v, want 3", got)
	}
	if got := evaluator.MapValueIn(player.Maps, "y").Number; got != 4 {
		t.Errorf("map(y) of the player = %v, want 4", got)
	}
	if player.Vars[5] != 3 || player.Vars[6] != 4 {
		t.Errorf("the player read map(x) as %d and map(y) as %d at its next turn, want 3 and 4", player.Vars[5], player.Vars[6])
	}
}

// A helper made in the turn is written in the turn it is made, and writes its parent helper, which is not its player.
func TestTick_AHelperMadeInTheTurn_IsWrittenAndWritesItsParentHelper(t *testing.T) {
	prog := spawnerProgram(nil)
	prog.States[1000] = standing(1000,
		ctrlWith("Helper", "Time = 0", map[string]string{"id": "6", "stateno": "2000"}),
		recordVar("1", "helper(6), var(2) := 8"))
	prog.States[2000] = standing(2000,
		ctrlWith("ParentVarSet", "1", map[string]string{"var(9)": "5"}),
		recordVar("3", "var(2)"))
	state, progs, rts := projMatch(t, prog, 900)
	final, _ := runProj(t, state, progs, rts, 1)
	var parent, child *evaluator.Context
	for _, h := range final.Helpers[match.SideP1] {
		switch h.Context.HelperID {
		case 5:
			parent = &h.Context
		case 6:
			child = &h.Context
		}
	}
	if parent == nil || child == nil {
		t.Fatalf("helpers = %d, want 5 and 6", len(final.Helpers[match.SideP1]))
	}
	if child.Vars[2] != 8 || child.Vars[3] != 8 {
		t.Errorf("the new helper has var(2) = %d and read var(2) = %d on its first turn, want 8 and 8", child.Vars[2], child.Vars[3])
	}
	if parent.Vars[9] != 5 || final.Fighters[match.SideP1].Context.Vars[9] != 0 {
		t.Errorf("var(9) of the parent helper %d, of the player %d, want 5 and 0", parent.Vars[9], final.Fighters[match.SideP1].Context.Vars[9])
	}
}

// The round clock is the match's: a helper reads the same TimeRemaining as its
// player (system.go:3259-3273).
func TestTick_AHelperReadsTheRoundClockOfItsPlayer(t *testing.T) {
	prog := spawnerProgram(nil, ctrlWith("VarSet", "1", map[string]string{"var(2)": "TimeRemaining"}))
	s := prog.States[1000]
	s.Controllers = append(s.Controllers, ctrlWith("VarSet", "1", map[string]string{"var(1)": "TimeRemaining"}))
	prog.States[1000] = s
	state, progs, rts := projMatch(t, prog, 900)
	state.RoundTimer = 500
	res, err := Tick(*state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60, Round: &RoundProgress{State: 2, TimerMax: 600}})
	if err != nil {
		t.Fatal(err)
	}
	player := res.Fighters[match.SideP1].Context.Vars[2]
	helper := res.Helpers[match.SideP1][0].Context.Vars[1]
	if player != 500 || helper != 500 {
		t.Errorf("TimeRemaining read: player %d, helper %d; want 500, 500", player, helper)
	}
}

// A helper of postype p2 is placed from where the P2 stood when the controller
// ran (helperPos, char.go:7260-7269), not from where it stands when the tick
// ends: P2, acting after P1, moves by its own velocity in the tick.
func TestTick_AHelperOfPostypeP2IsPlacedWhereTheEnemyStoodWhenTheControllerRan(t *testing.T) {
	prog := spawnerProgram(map[string]string{"postype": "p2", "pos": "0, 0"})
	state, progs, rts := projMatch(t, prog, 300)
	progs[1] = hurtProgram(ctrlWith("VelSet", "1", map[string]string{"x": "-5"}))
	rt, err := progs[1].NewRuntime(state.Fighters[match.SideP2])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt
	_, all := runProj(t, state, progs, rts, 1)
	enemy := all[0].Fighters[match.SideP2].Context.Position.X
	helper := all[0].Helpers[match.SideP1][0].Context.Position.X
	// The helper moves 2 by its own state in its tick (facing the enemy's, left).
	if enemy == 300 || helper != 300-2 {
		t.Errorf("enemy ended at %v, helper at %v; want the enemy moved and the helper at 298 (300, then its own 2 toward the enemy's facing)", enemy, helper)
	}
}

// A Projectile controller puts the projectile where its thrower stands as the
// controller runs, then the thrower moves (commitProjectile, char.go:7868-7875,
// helperPos at that moment; the movement comes after the states, char.go:
// 12583). Recorded in Sagat (CVS2) against Kung Fu Man, tick 632: his
// projectile's helper moves 4 a tick and its projectile, thrown each tick,
// stood 4 ahead of the helper's place at the controller, so a hit that the real
// program guarded missed by 1.64 units.
func TestTick_AProjectileStartsWhereItsThrowerStoodAsTheControllerRan(t *testing.T) {
	prog := spawnerProgram(nil)
	s := prog.States[1000]
	s.Controllers = append([]cns.Controller{ctrlWith("Projectile", "Time = 1", map[string]string{"projanim": "100", "velocity": "0, 0", "offset": "3, 0"})}, s.Controllers...)
	prog.States[1000] = s
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 2)
	// The helper starts at 30, moves 2 in the tick it is made (32), the
	// controller runs on its second tick before the move to 34.
	views := all[1].Projectiles[match.SideP1]
	if len(views) != 1 {
		t.Fatalf("player projectiles = %d, want 1", len(views))
	}
	if x := views[0].Position.X; x != 35 {
		t.Errorf("projectile x = %v, want 35 (the helper at 32, plus the offset 3)", x)
	}
}

// helperInit (char.go:7213-7237) names the helper, then changeStateEx enters its
// first state: the header reads IsHelper(id) as the helper's own, its root and
// parent, the enemy, and draws Random from the match's one seed. Dark Phoenix's
// two wings are one state whose anim is "24110 + IsHelper(24111)".
func TestTick_AHelpersFirstStateHeaderKnowsWhoItIs(t *testing.T) {
	cases := []struct {
		name, anim string
		want       int
	}{
		{"its own id", "100 + IsHelper(5)", 101},
		{"another id", "100 + IsHelper(6)", 100},
		{"its root", "ifElse(root,StateNo = 0 && root,Pos X = 0, 101, 100)", 101},
		{"its parent", "ifElse(parent,Time >= 0 && parent,Facing = 1, 101, 100)", 101},
		{"the enemy", "ifElse(P2BodyDist X > 500, 101, 100)", 101},
	}
	for _, c := range cases {
		prog := spawnerProgram(nil)
		s := prog.States[1000]
		s.HeaderExprs = map[string]string{"anim": c.anim}
		prog.States[1000] = s
		state, progs, rts := projMatch(t, prog, 900)
		_, all := runProj(t, state, progs, rts, 1)
		hs := all[0].Helpers[match.SideP1]
		if len(hs) != 1 {
			t.Errorf("%s: %d helpers, want 1; warnings %v", c.name, len(hs), all[0].Warnings)
			continue
		}
		if got := hs[0].Context.Anim; got != c.want {
			t.Errorf("%s: anim = %d, want %d", c.name, got, c.want)
		}
	}
}

func TestTick_AHelpersFirstStateHeaderDrawsFromTheMatchsSeed(t *testing.T) {
	seedAfter := func(anim string) int32 {
		prog := spawnerProgram(nil)
		s := prog.States[1000]
		s.HeaderExprs = map[string]string{"anim": anim}
		prog.States[1000] = s
		state, progs, rts := projMatch(t, prog, 900)
		state.RandSeed = 12345
		_, all := runProj(t, state, progs, rts, 1)
		return all[0].State.RandSeed
	}
	once := evaluator.Context{RandSeed: seedAfter("100")}
	if _, err := evaluator.EvaluateMut("random", &once); err != nil {
		t.Fatal(err)
	}
	if got := seedAfter("100 + 0 * random"); got != once.RandSeed {
		t.Errorf("seed after the tick = %d, want %d: one draw more than without random", got, once.RandSeed)
	}
}

// A helper counts for NumHelper from the Helper controller that made it
// (newHelper appends it to sys.chars, char.go:6162-6177, 7156-7172): a later
// Helper controller of the same tick that wants no helper 5 makes none. Sagat's
// gauge (id 8200, "triggerall = !NumHelper(8200)", then `ifelse(NumHelper(8100)...`)
// is not made at the first tick by Ikemen GO and was by the engine.
func TestTick_AHelperMadeEarlierInTheTickCountsForNumHelper(t *testing.T) {
	second := ctrlWith("Helper", "Time = 0 && NumHelper(5) = 0", map[string]string{"id": "6", "stateno": "1000", "pos": "30, 0"})
	state, progs, rts := projMatch(t, spawnerProgram(nil, second), 900)
	_, all := runProj(t, state, progs, rts, 1)
	hs := all[0].Helpers[match.SideP1]
	if len(hs) != 1 || hs[0].Context.HelperID != 5 {
		t.Errorf("helpers after tick 1 = %d (first id %d), want only helper 5", len(hs), hs[0].Context.HelperID)
	}
}

// Ikemen GO runs players and helpers in one order: attacking chars first, helpers
// among them, then the idle players, then the idle helpers (updateRunOrder,
// char.go:14012-14063). An attacking helper draws its Random before the idle
// players do (Sagat's helper 6000 at tick 439 of the recording with the probe).
func TestTick_AnAttackingHelperActsBeforeTheIdlePlayers(t *testing.T) {
	drawInto := func(v string) cns.Controller {
		return ctrlWith("VarSet", "1", map[string]string{v: "random"})
	}
	p1 := FighterProgram{States: map[int]cns.StateDef{
		0: {Number: 0, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeIdle, Ctrl: true, Controllers: []cns.Controller{
			ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000"}),
			drawInto("var(2)"),
		}},
		1000: {Number: 1000, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeAttack, Anim: 100, Controllers: []cns.Controller{drawInto("var(1)")}},
	}, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}, {Number: 100, Frames: []air.Frame{{Time: -1}}}}}
	p2 := FighterProgram{States: map[int]cns.StateDef{
		0: {Number: 0, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeIdle, Ctrl: true, Controllers: []cns.Controller{drawInto("var(3)")}},
	}, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}}}
	f1 := match.FighterState{Side: match.SideP1, Position: match.Position{X: 0}, Facing: match.FacingRight, Health: 1000}
	f2 := match.FighterState{Side: match.SideP2, Position: match.Position{X: 200}, Facing: match.FacingLeft, Health: 1000}
	r1, err := p1.NewRuntime(f1)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := p2.NewRuntime(f2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := match.NewMatchState(1, 0, f1, f2)
	if err != nil {
		t.Fatal(err)
	}
	state.RandSeed = 1234
	_, all := runProj(t, state, [2]FighterProgram{p1, p2}, [2]FighterRuntime{r1, r2}, 2)
	// Ikemen GO's Random: seed = (seed - w*127773)*16807 - w*2836, w = seed/127773;
	// random is that seed over IMax/1000 + 1. Tick 1 draws three (the player,
	// its new helper, the other player); tick 2 draws the helper, then the
	// players in turn: the fourth to sixth values of the sequence from 1234.
	want := [3]int{}
	seed := int64(1234)
	for k := 1; k <= 6; k++ {
		w := seed / 127773
		seed = (seed-w*127773)*16807 - w*2836
		if seed <= 0 {
			seed += 2147483647
		}
		if k >= 4 {
			want[k-4] = int(seed / (2147483647/1000 + 1))
		}
	}
	got := all[1]
	helperVar := got.Helpers[match.SideP1][0].Context.Vars[1]
	if helperVar != want[0] || got.Fighters[match.SideP1].Context.Vars[2] != want[1] || got.Fighters[match.SideP2].Context.Vars[3] != want[2] {
		t.Errorf("tick 2 draws: helper %d, P1 %d, P2 %d, want %v (the helper first)", helperVar, got.Fighters[match.SideP1].Context.Vars[2], got.Fighters[match.SideP2].Context.Vars[3], want)
	}
}

// A helper's power is its root's (powerOwner, char.go:5486-5495): a helper's
// state header with poweradd gives the player the power, and the helper's own
// PowerAdd too. Ranko's state 1040 makes helper 1112, whose header has poweradd = 50
// (+50 from state 1040's own: 100 at the real program, 50 in the engine).
func TestTick_AHelpersPoweraddGoesToItsRoot(t *testing.T) {
	prog := spawnerProgram(nil)
	s := prog.States[1000]
	s.PowerAdd = 50
	s.Written = map[string]string{"poweradd": "50"}
	prog.States[1000] = s
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 1)
	if got := all[0].Fighters[match.SideP1].Context.Power; got != 50 {
		t.Errorf("the player's power after its helper's header = %d, want 50", got)
	}
	if got := all[0].State.Fighters[match.SideP1].Power; got != 50 {
		t.Errorf("the player's power in the match state = %d, want 50", got)
	}
}

// A helper made by a helper starts from the power its maker has now, its own
// PowerAdd included (the maker's power is the player's, powerOwner,
// char.go:5486-5495): PowerAdd 500, then a helper whose header has poweradd -300,
// leave the player 200.
func TestTick_AHelperMadeByAHelperStartsFromItsMakersPower(t *testing.T) {
	prog := spawnerProgram(nil)
	one := prog.States[1000]
	one.Controllers = append(one.Controllers,
		ctrlWith("PowerAdd", "Time = 1", map[string]string{"value": "500"}),
		ctrlWith("Helper", "Time = 1", map[string]string{"id": "6", "stateno": "1002", "pos": "0, 0"}))
	prog.States[1000] = one
	two := cns.StateDef{Number: 1002, Type: cns.StateTypeStanding, Anim: 100, PowerAdd: -300, Written: map[string]string{"poweradd": "-300"}}
	prog.States[1002] = two
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 2)
	if got := all[1].Fighters[match.SideP1].Context.Power; got != 200 {
		t.Errorf("the player's power = %d, want 200", got)
	}
}

// With PowerShare the PowerAdd of a helper's turn joins the team's power once:
// the helper handing its power to its player and the settling of the team's power both added it.
func TestTickTeams_PowerShare_AHelpersHeaderPowerAddCountsOnce(t *testing.T) {
	spawner := spawnerProgram(nil)
	s := spawner.States[1000]
	s.Controllers = append(s.Controllers, ctrlWith("PowerAdd", "Time = 1", map[string]string{"value": "50"}))
	spawner.States[1000] = s
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {spawner, at(-300, match.FacingRight)},
		1: {FighterProgram{States: idleStates()}, at(300, match.FacingLeft)},
		2: {bodyProgram(), at(-200, match.FacingRight)},
		3: {bodyProgram(), at(200, match.FacingLeft)},
	})
	var res TeamTickResult
	for tick := 1; tick <= 2; tick++ {
		res = tickTeams(t, m, tick, &[match.MaxPlayers]input.TickInput{})
	}
	for _, slot := range []int{0, 2} {
		if got := res.State.Fighters[slot].Power; got != 50 {
			t.Errorf("slot %d power = %d, want 50, once", slot, got)
		}
	}
}

// One run order for every char, the helpers of different players among them
// (char.go:14012-14090): the idle helper P2 made at the tick before acts before the
// helper P1 makes at this tick, which goes to the end; helpers by player did the
// reverse.
func TestTick_AHelperMadeInTheTickActsAfterTheOlderHelpersOfEveryPlayer(t *testing.T) {
	draw := cns.StateDef{Number: 1000, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeIdle, Anim: 100, Controllers: []cns.Controller{
		ctrlWith("VarSet", "1", map[string]string{"var(1)": "random"}),
	}}
	anims := []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}, {Number: 100, Frames: []air.Frame{{Time: -1}}}}
	p1 := FighterProgram{States: map[int]cns.StateDef{
		0:    {Number: 0, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeIdle, Ctrl: true, Controllers: []cns.Controller{ctrlWith("Helper", "Time = 1", map[string]string{"id": "5", "stateno": "1000"})}},
		1000: draw,
	}, Animations: anims}
	p2 := FighterProgram{States: map[int]cns.StateDef{
		0:    {Number: 0, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeIdle, Ctrl: true, Controllers: []cns.Controller{ctrlWith("Helper", "Time = 0", map[string]string{"id": "6", "stateno": "1000"})}},
		1000: draw,
	}, Animations: anims}
	f1 := match.FighterState{Side: match.SideP1, Position: match.Position{X: 0}, Facing: match.FacingRight, Health: 1000}
	f2 := match.FighterState{Side: match.SideP2, Position: match.Position{X: 200}, Facing: match.FacingLeft, Health: 1000}
	r1, err := p1.NewRuntime(f1)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := p2.NewRuntime(f2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := match.NewMatchState(1, 0, f1, f2)
	if err != nil {
		t.Fatal(err)
	}
	state.RandSeed = 1234
	_, all := runProj(t, state, [2]FighterProgram{p1, p2}, [2]FighterRuntime{r1, r2}, 2)
	// Tick 1: P2's helper draws the first value; tick 2: its own helper draws the
	// second, P1's new helper the third.
	var want [3]int
	seed := int64(1234)
	for k := 0; k < 3; k++ {
		w := seed / 127773
		seed = (seed-w*127773)*16807 - w*2836
		if seed <= 0 {
			seed += 2147483647
		}
		want[k] = int(seed / (2147483647/1000 + 1))
	}
	older := all[1].Helpers[match.SideP2][0].Context.Vars[1]
	newer := all[1].Helpers[match.SideP1][0].Context.Vars[1]
	if older != want[1] || newer != want[2] {
		t.Errorf("tick 2 draws: P2's older helper %d, P1's new helper %d, want %d and %d", older, newer, want[1], want[2])
	}
}

// A helper that acts before its own player (an attacking helper, the player idle)
// still changes the team's power: the pool settles after the helper's turn, or the
// player's own pull of the pool wipes the change (powerOwner, char.go:5486-5495).
func TestTickTeams_PowerShare_AHelperActingBeforeItsPlayerStillChangesTheTeamPower(t *testing.T) {
	spawner := spawnerProgram(nil)
	s := spawner.States[1000]
	s.MoveType = cns.MoveTypeAttack
	s.Controllers = append(s.Controllers, ctrlWith("PowerAdd", "Time = 2", map[string]string{"value": "100"}))
	spawner.States[1000] = s
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {spawner, at(-300, match.FacingRight)},
		1: {FighterProgram{States: idleStates()}, at(300, match.FacingLeft)},
		2: {bodyProgram(), at(-200, match.FacingRight)},
		3: {bodyProgram(), at(200, match.FacingLeft)},
	})
	var res TeamTickResult
	for tick := 1; tick <= 4; tick++ {
		res = tickTeams(t, m, tick, &[match.MaxPlayers]input.TickInput{})
	}
	for _, slot := range []int{0, 2} {
		if got := res.State.Fighters[slot].Power; got != 100 {
			t.Errorf("slot %d power = %d, want 100", slot, got)
		}
	}
}

// The helpers of one priority act in the order they were made, whoever made them
// (the char ids Ikemen GO gives in creation order, char.go:7187, 14057): P2, acting
// first as an attacker, makes its helper before P1 makes its own, and the next tick
// P2's helper acts first, though P1 has the lower slot.
func TestTick_HelpersMadeInOneTickActInTheOrderTheyWereMade(t *testing.T) {
	draw := cns.StateDef{Number: 1000, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeIdle, Anim: 100, Controllers: []cns.Controller{
		ctrlWith("VarSet", "1", map[string]string{"var(1)": "random"}),
	}}
	anims := []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}, {Number: 100, Frames: []air.Frame{{Time: -1}}}}
	maker := func(moveType cns.MoveType) FighterProgram {
		return FighterProgram{States: map[int]cns.StateDef{
			0:    {Number: 0, Type: cns.StateTypeStanding, MoveType: moveType, Ctrl: true, Controllers: []cns.Controller{ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000"})}},
			1000: draw,
		}, Animations: anims}
	}
	p1, p2 := maker(cns.MoveTypeIdle), maker(cns.MoveTypeAttack)
	f1 := match.FighterState{Side: match.SideP1, Position: match.Position{X: 0}, Facing: match.FacingRight, Health: 1000}
	f2 := match.FighterState{Side: match.SideP2, Position: match.Position{X: 200}, Facing: match.FacingLeft, Health: 1000}
	r1, err := p1.NewRuntime(f1)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := p2.NewRuntime(f2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := match.NewMatchState(1, 0, f1, f2)
	if err != nil {
		t.Fatal(err)
	}
	state.RandSeed = 1234
	_, all := runProj(t, state, [2]FighterProgram{p1, p2}, [2]FighterRuntime{r1, r2}, 2)
	var want [4]int
	seed := int64(1234)
	for k := 0; k < 4; k++ {
		w := seed / 127773
		seed = (seed-w*127773)*16807 - w*2836
		if seed <= 0 {
			seed += 2147483647
		}
		want[k] = int(seed / (2147483647/1000 + 1))
	}
	first := all[1].Helpers[match.SideP2][0].Context.Vars[1]
	second := all[1].Helpers[match.SideP1][0].Context.Vars[1]
	if first != want[2] || second != want[3] {
		t.Errorf("tick 2 draws: P2's helper %d, P1's helper %d, want %d and %d", first, second, want[2], want[3])
	}
}

// A player that acts after its helper reads the helper as it now stands
// (helper(id) is the live char, char.go:6162-6177), not as the tick began.
func TestTick_APlayerActingAfterItsHelperReadsTheHelperAsItNowStands(t *testing.T) {
	anims := []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}, {Number: 100, Frames: []air.Frame{{Time: -1}}}}
	p1 := FighterProgram{States: map[int]cns.StateDef{
		0: {Number: 0, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeIdle, Ctrl: true, Controllers: []cns.Controller{
			ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000"}),
			ctrlWith("VarSet", "1", map[string]string{"var(2)": "helper(5),var(0)"}),
		}},
		1000: {Number: 1000, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeAttack, Anim: 100, Controllers: []cns.Controller{
			ctrlWith("VarSet", "Time = 1", map[string]string{"var(0)": "7"}),
		}},
	}, Animations: anims}
	state, progs, rts := projMatch(t, p1, 900)
	_, all := runProj(t, state, progs, rts, 2)
	if got := all[1].Fighters[match.SideP1].Context.Vars[2]; got != 7 {
		t.Errorf("tick 2: the player read helper(5),var(0) = %d, want 7 (the helper, acting before it, had set it)", got)
	}
}

// A helper of postype front, back, left or right is placed from the screen's
// edge, not from its spawner (helperPos, char.go:7255-7300): back and front by
// the spawner's facing, pos x turned by it, y being pos y; left and right at the
// left or right edge plus pos, facing right unless facing is negative.
// Recorded in Blanka (SFA), whose truck is a helper "postype = back, pos = -62, -70"
// that Ikemen GO puts 62 behind the screen's left edge.
func TestTick_AHelperOfPostypeBackFrontLeftRightIsPlacedFromTheScreenEdge(t *testing.T) {
	camera := []evaluator.Camera{{Pos: [2]float64{50}, Zoom: 1, GroundLevel: evaluator.DefaultGroundLevel}}
	left, right := camera[0].Left(), camera[0].Left()+evaluator.ScreenWidth
	for _, tc := range []struct {
		postype string
		pos     string
		x       float64
		facing  match.Facing
	}{
		{"back", "-62, -70", left - 62, match.FacingRight},
		{"front", "-10, -70", right - 10, match.FacingRight},
		{"left", "30, -70", left + 30, match.FacingRight},
		{"right", "-30, -70", right - 30, match.FacingRight},
	} {
		prog := spawnerProgram(map[string]string{"postype": tc.postype, "pos": tc.pos})
		// The helper then moves 2 forward in its own state, in the tick it is made.
		state, progs, rts := projMatch(t, prog, 900)
		all := runProjWith(t, state, progs, rts, camera, nil)
		h := all[0].Helpers[match.SideP1][0].Context
		if h.Position.X != tc.x+2 || h.Position.Y != 70 || h.Facing != tc.facing {
			t.Errorf("%s: helper at %v,%v facing %v, want %v,70 facing %v", tc.postype, h.Position.X, h.Position.Y, h.Facing, tc.x+2, tc.facing)
		}
	}
}

// Ikemen GO evaluates the numbers of every HitDef that runs (bytecode.go:8631-8650),
// the last one replacing the others: two HitDefs of one tick that both write
// `sparkno = s1+(random%8)` draw twice. Recorded in Sagat (CVS2), state 240, whose
// elements 3 and 4 start two HitDefs on one tick: the real program drew one more
// Random there than the engine did, and its next draws were all different from tick 1239.
func TestTick_EveryHitDefThatRunsDrawsItsRandom(t *testing.T) {
	hit := func() cns.Controller {
		return ctrlWith("HitDef", "Time = 0", map[string]string{"attr": "S, NA", "damage": "10", "sparkno": "s1+(random%8)"})
	}
	prog := orderProgram(nil, hit(), hit())
	state, progs, rts := projMatch(t, prog, 900)
	state.RandSeed = 12345
	start := state.RandSeed
	_, all := runProj(t, state, progs, rts, 1)
	seed := start
	for i := 0; i < 2; i++ {
		w := seed / 127773
		seed = (seed-w*127773)*16807 - w*2836
		if seed <= 0 {
			seed += 2147483647
		}
	}
	if got := all[0].State.RandSeed; got != seed {
		t.Errorf("seed after the tick %d, want %d (two draws from %d)", got, seed, start)
	}
}

// A helper that attacks runs before an idle one made earlier (the run order puts
// movetype A first, char.go:14012-14063), and a helper that destroyed itself in the
// tick does not count in numhelper any more (char.go:6162-6177): the idle one, whose
// DestroySelf waits for the attacker to be gone, goes in the same tick. Recorded in
// Sagat (CVS2): helper 15906 (idle) and helper 6000 (attacking).
func TestTick_AnIdleHelperSeesAnAttackingOneGoneInTheSameTick(t *testing.T) {
	prog := spawnerProgram(nil)
	prog.States[0] = cns.StateDef{Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{
		ctrlWith("Helper", "Time = 0", map[string]string{"id": "1", "stateno": "1001"}),
		ctrlWith("Helper", "Time = 0", map[string]string{"id": "2", "stateno": "1002"}),
	}}
	prog.States[1001] = cns.StateDef{Number: 1001, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeIdle, Anim: 100, Controllers: []cns.Controller{
		ctrlWith("DestroySelf", "!root,numhelper(2) && Time >= 1", nil),
	}}
	prog.States[1002] = cns.StateDef{Number: 1002, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeAttack, Anim: 100, Controllers: []cns.Controller{
		ctrlWith("DestroySelf", "Time = 2", nil),
	}}
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 5)
	var counts []int
	for _, r := range all {
		counts = append(counts, len(r.Helpers[match.SideP1]))
	}
	// Made on tick 1; the attacker's Time is 2 on tick 3, when both go.
	want := []int{2, 2, 0, 0, 0}
	for i := range want {
		if counts[i] != want[i] {
			t.Errorf("helpers after tick %d = %d, want %d (all: %v)", i+1, counts[i], want[i], counts)
		}
	}
}

// Ikemen GO evaluates a HitDef's numbers where its controller runs (hitDef.Run,
// bytecode.go:8631-8650), with what the controllers before it left, not after the
// whole state: `damage = var(1)` ahead of a VarAdd reads the old value, and the
// draws of Random of a HitDef come before those of the controllers that follow it.
func TestTick_AHitDefIsEvaluatedWhereItsControllerRuns(t *testing.T) {
	prog := orderProgram(nil,
		ctrlWith("VarSet", "Time = 0", map[string]string{"var(1)": "3"}),
		ctrlWith("HitDef", "Time = 0", map[string]string{"attr": "S, NA", "damage": "var(1), random%1000"}),
		ctrlWith("VarAdd", "Time = 0", map[string]string{"var(1)": "4"}),
		ctrlWith("VarSet", "Time = 0", map[string]string{"var(5)": "random%1000"}),
	)
	state, progs, rts := projMatch(t, prog, 900)
	state.RandSeed = 12345
	_, all := runProj(t, state, progs, rts, 1)
	rt := all[0].Fighters[match.SideP1]
	// The HitDef drew first, the VarSet second.
	draw := func(seed int32) (int32, int32) {
		w := seed / 127773
		seed = (seed-w*127773)*16807 - w*2836
		if seed <= 0 {
			seed += 2147483647
		}
		return seed, seed / (2147483647/1000 + 1)
	}
	seed, first := draw(12345)
	_, second := draw(seed)
	if got := writtenHitDef(&rt)["damage"]; got != "3,"+strconv.Itoa(int(first)) {
		t.Errorf("damage = %q, want 3,%d (var(1) before the VarAdd, the first draw)", got, first)
	}
	if got := rt.Context.Vars[5]; got != int(second) {
		t.Errorf("var(5) = %d, want %d (the second draw)", got, second)
	}
}

// hitsound and guardsound (`S5, random%3`) and the value of priority are evaluated
// when the HitDef runs, with the draws it makes there (hitDefSub,
// compiler_functions.go:1863, 1870, 1877), not when the hit lands.
func TestTick_AHitDefsSoundsAndPriorityAreEvaluatedWhereItRuns(t *testing.T) {
	prog := orderProgram(nil,
		ctrlWith("VarSet", "Time = 0", map[string]string{"var(1)": "2"}),
		ctrlWith("HitDef", "Time = 0", map[string]string{"attr": "S, NA", "hitsound": "S5, random%3", "guardsound": "s6, var(1)", "priority": "var(1)+3, Dodge"}),
		ctrlWith("VarAdd", "Time = 0", map[string]string{"var(1)": "4"}),
	)
	state, progs, rts := projMatch(t, prog, 900)
	state.RandSeed = 12345
	_, all := runProj(t, state, progs, rts, 1)
	got := writtenHitDef(&all[0].Fighters[match.SideP1])
	w := int32(12345) / 127773
	seed := (12345-w*127773)*16807 - w*2836
	draw := int(seed/(2147483647/1000+1)) % 3
	if got["hitsound"] != "S5,"+strconv.Itoa(draw) || got["guardsound"] != "s6,2" || got["priority"] != "5,Dodge" {
		t.Errorf("hitsound %q guardsound %q priority %q, want S5,%d s6,2 5,Dodge", got["hitsound"], got["guardsound"], got["priority"], draw)
	}
}

// A HitDef then a ChangeState into a state with hitdefpersist = 1 keeps the HitDef: the entry
// resets it only without the flag (bytecode.go:5460-5468).
func TestTick_AHitDefThenAChangeStateIntoAHitDefPersistStateIsKept(t *testing.T) {
	for _, persist := range []bool{true, false} {
		states := map[int]cns.StateDef{
			0: {Number: 0, Controllers: []cns.Controller{
				{Type: "HitDef", Triggers: []string{"Time = 0"}, Parameters: map[string]string{"attr": "S, NA", "damage": "10"}},
				{Type: "ChangeState", Triggers: []string{"Time = 0"}, Parameters: map[string]string{"value": "200"}},
			}},
			200: {Number: 200, HitDefPersist: persist},
		}
		prog := FighterProgram{States: states}
		state, progs, rts := projMatch(t, prog, 900)
		_, all := runProj(t, state, progs, rts, 1)
		rt := all[0].Fighters[match.SideP1]
		if got := rt.armed(); got != persist {
			t.Errorf("hitdefpersist %v: HitDef kept %v, want %v", persist, got, persist)
		}
	}
}

// The match a tick hands back holds no link to a fighter: the Contexts it points to live in the memory of the tick, and
// the next tick sets them again.
func TestTick_TheMatchHandedBackHoldsNoLink(t *testing.T) {
	prog := FighterProgram{States: map[int]cns.StateDef{
		0:  standing(0, ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "50"})),
		50: standing(50, ctrlWith("Helper", "Time = 0", map[string]string{"id": "6", "stateno": "60"})),
		60: {Number: 60, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeAttack},
	}, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}}}
	state, progs, rts := projMatch(t, prog, 300)
	_, all := runProj(t, state, progs, rts, 5)
	linked := func(ctx *evaluator.Context) bool {
		return ctx.P2 != nil || ctx.Parent != nil || ctx.Root != nil || ctx.Helpers != nil || ctx.Players != nil
	}
	helpers := 0
	for _, fighter := range all[4].Fighters {
		if linked(&fighter.Context) {
			t.Errorf("a fighter handed back holds a link")
		}
		for _, h := range fighter.Helpers {
			helpers++
			if linked(&h.Context) {
				t.Errorf("a helper handed back holds a link")
			}
		}
	}
	if helpers == 0 {
		t.Fatal("no helper was handed back, the test shows nothing")
	}
}

// A tick leaves the helpers of the runtimes it is given as they were, so that a match saved can be played again.
func TestTick_TheHelpersHandedInStayAsTheyWere(t *testing.T) {
	state, progs, rts := projMatch(t, spawnerProgram(nil), 900)
	res, _ := runProj(t, state, progs, rts, 1)
	saved := res.Fighters
	saved[0].Helpers[0].Context.UnhittableTime = 5
	for range 2 {
		again, _ := runProj(t, &res.State, progs, saved, 1)
		if got := again.Helpers[0][0].Context.UnhittableTime; got != 4 || saved[0].Helpers[0].Context.UnhittableTime != 5 {
			t.Fatalf("the helper's unhittable time is %d after the tick, %d in the runtime saved before it, want 4 and 5", got, saved[0].Helpers[0].Context.UnhittableTime)
		}
	}
}

// The helpers of a round take the ids after the last player's (56 and 57 one on one), in the order they are
// made (newCharId, v1.0.0, system.go:2196-2265): PlayerIDExist and playerid(n) find them until they are
// destroyed. A character that keeps a list of its helpers' ids reads them so (Chaka, in chaka-moves-1).
func TestTick_AHelperHasAPlayerIDOfItsOwn(t *testing.T) {
	prog := spawnerProgram(nil,
		ctrlWith("Helper", "Time = 1", map[string]string{"id": "6", "stateno": "1002", "pos": "0, 0"}),
		ctrlWith("VarSet", "1", map[string]string{"var(3)": "playeridexist(58) + 10 * playeridexist(59) + 100 * playeridexist(60)"}),
		ctrlWith("VarSet", "1", map[string]string{"var(4)": "helper(6), ID"}),
		ctrlWith("VarSet", "1", map[string]string{"var(5)": "playerid(59), var(6)"}),
		ctrlWith("VarSet", "1", map[string]string{"var(7)": "ID"}),
	)
	prog.States[1002] = cns.StateDef{Number: 1002, Type: cns.StateTypeStanding, Anim: 100, Controllers: []cns.Controller{
		ctrlWith("VarSet", "1", map[string]string{"var(6)": "ID"}),
	}}
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 6)
	third, last := all[2].Fighters[match.SideP1].Context.Vars, all[5].Fighters[match.SideP1].Context.Vars
	if third[3] != 11 || third[4] != 59 || third[5] != 59 || third[7] != 56 {
		t.Errorf("tick 3: ids found %d, helper(6) is %d, playerid(59) reads its own as %d, the player is %d; want 11, 59, 59 and 56", third[3], third[4], third[5], third[7])
	}
	if last[3] != 10 {
		t.Errorf("tick 6: ids found %d, want 10: the first helper is destroyed", last[3])
	}
}

// A match of two gives no life max: a fighter keeps the one its host gave it, and its helpers have it too
// (helperInit, v1.0.0, char.go:6900).
func TestTick_KeepsTheLifeMaxItsHostGave(t *testing.T) {
	state, progs, rts := projMatch(t, spawnerProgram(nil), 900)
	rts[match.SideP1].Context.LifeMax = 20000
	_, all := runProj(t, state, progs, rts, 2)
	if got := all[1].Fighters[match.SideP1].Context.LifeMax; got != 20000 {
		t.Errorf("life max = %d, want 20000", got)
	}
	if got := all[1].Helpers[match.SideP1][0].Context.Health; got != 20000 {
		t.Errorf("the helper's life = %d, want 20000", got)
	}
}

// The place a helper is made at is a float32, as every position of v1.0.0 (Char.pos): its distance to what made it
// is then a whole number when its pos is one (tag-riesz-kirby-kfm-chaka, tick 1063).
func TestSpawnHelpers_ThePlaceIsAFloat32(t *testing.T) {
	prog := spawnerProgram(map[string]string{})
	var rt FighterRuntime
	from := match.FighterState{Position: match.Position{X: 0.1, Y: 0.1}}
	spawner := &evaluator.Context{NewHelpers: []evaluator.HelperSpawn{{ID: 1, StateNo: 1000, PosType: "p1", Pos: [2]float64{0, -28.5}, Facing: 1, From: from.Position}}}
	spawnHelpers(&rt, spawner, 0, prog, nil, new(int32))
	got := rt.Helpers[0].Context.Position
	if want := (match.Position{X: float64(float32(0.1)), Y: float64(float32(28.6))}); got != want {
		t.Errorf("place %v, want %v", got, want)
	}
}

// A bound helper is drawn at its own place when its binder was updated before it, even while the push of the tick
// before holds what the binder is drawn at (interPos); updated first, it keeps that hold (Char.update, v1.0.0,
// char.go:9981-10015, 12431-12470).
func TestBindHelpers_TheInterPosFollowsTheHoldOfABinderUpdatedAfter(t *testing.T) {
	player, helper := actor{slot: 0}, actor{slot: 0, serial: 1}
	for _, tt := range []struct {
		name   string
		actors []actor
		want   float64
	}{
		{"binder first", []actor{player, helper}, 49.25},
		{"helper first", []actor{helper, player}, 39.5},
	} {
		var runtimes [match.MaxPlayers]FighterRuntime
		c := &runtimes[0].Context
		c.Position.Y, c.InterPos.Y = 58.25, 48.5
		h := Helper{Serial: 1}
		h.Context.Bind = evaluator.HelperBind{Pos: [2]float64{0, 9}, Time: 1}
		runtimes[0].Helpers = []Helper{h}
		bindHelpers(&runtimes, tt.actors)
		got := runtimes[0].Helpers[0].Context
		if got.Position.Y != 49.25 || got.InterPos.Y != tt.want {
			t.Errorf("%s: at %v, drawn at %v, want 49.25 and %v", tt.name, got.Position.Y, got.InterPos.Y, tt.want)
		}
	}
}

// The P2 of a bound helper is the enemy nearest to the place its bind gives it (enemyNear, v1.0.0,
// char.go:14294-14302, by distX, 8977-8992).
func TestP2OfABoundHelper_IsTheNearestToItsBinder(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {bodyProgram(), at(0, match.FacingRight)},
		1: {bodyProgram(), at(300, match.FacingLeft)},
		2: {bodyProgram(), at(-200, match.FacingRight)},
		3: {bodyProgram(), at(30, match.FacingLeft)},
	})
	h := &Helper{Serial: 1}
	h.Context.Position.X = 290
	for time, want := range map[int]int{1: 3, 0: 1} {
		h.Context.Bind = evaluator.HelperBind{Time: time}
		x := distanceX(&m.Runtimes, &m.Runtimes[0], h)
		if got := p2SlotAt(&m.State, &m.Runtimes, 0, m.Runtimes[0].Context.Side, x, match.FacingRight); got != want {
			t.Errorf("bind time %d: P2 is slot %d, want %d", time, got, want)
		}
	}
}

// The power of a helper's hit is read until the end of its next turn, under a pause that holds it as well (actionRun,
// v1.0.0, char.go:12166-12169).
func TestTick_AHelpersMoveHitPowerIsClearedAtItsTurn(t *testing.T) {
	maker := pushProgram(ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "50"}))
	maker.States[50] = cns.StateDef{Number: 50, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeIdle}
	for _, pause := range []int{0, 5} {
		m := newTeamMatch(t, simul2v2, map[int]teamSlot{
			0: {maker, at(-60, match.FacingRight)},
			1: {pushProgram(), at(0, match.FacingLeft)},
			2: {pushProgram(), at(-900, match.FacingRight)},
			3: {pushProgram(), at(900, match.FacingLeft)},
		})
		for tick := 1; tick <= 3; tick++ {
			tickTeams(t, m, tick, noInput)
		}
		helper := &m.Runtimes[0].Helpers[0]
		helper.Context.MoveHit.Power = 5
		m.State.PauseTime = pause
		tickTeams(t, m, 4, noInput)
		if got := m.Runtimes[0].Helpers[0]; got.Context.MoveHit.Power != 0 || got.heldByPause != (pause > 0) {
			t.Errorf("pause %d: power %d, held %v, want 0 and held by the pause alone", pause, got.Context.MoveHit.Power, got.heldByPause)
		}
	}
}

// A helper asserts a command in the lists of its player when it has no keyctrl (it shares them, char.go:12534), and in none at its
// first action, which has no list yet (12524-12536): the player reads it from the tick after that action. A keyctrl helper's
// assertion is in its own lists, which its player does not read.
func TestTick_AHelpersAssertCommand_IsReadByItsPlayerOnlyWithoutKeyCtrl(t *testing.T) {
	for _, c := range []struct {
		keyctrl string
		want    [4]int
	}{{"0", [4]int{0, 0, 1, 1}}, {"1", [4]int{}}} {
		prog := spawnerProgram(map[string]string{"keyctrl": c.keyctrl},
			ctrlWith("VarSet", "1", map[string]string{"var(2)": `command = "x"`}))
		st := prog.States[1000]
		st.Controllers = []cns.Controller{ctrlWith("AssertCommand", "1", map[string]string{"name": "x", "buffer.time": "3"})}
		prog.States[1000] = st
		prog.Commands = cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1}, Commands: []cmd.Command{{Name: "x", Input: "/a"}}}
		state, progs, rts := projMatch(t, prog, 900)
		s := *state
		var got [4]int
		for i := range got {
			res, err := Tick(s, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: i + 1, ComboWindow: 60})
			if err != nil {
				t.Fatal(err)
			}
			s, rts = res.State, res.Fighters
			got[i] = rts[match.SideP1].Context.Vars[2]
		}
		if got != c.want {
			t.Errorf("keyctrl %s: the player reads x as %v over four ticks, want %v", c.keyctrl, got, c.want)
		}
	}
}

// A helper that sets the round's time sets the match's: the state, its player and the other fighter read it in the same tick
// (sys.curRoundTime, v1.0.0, bytecode.go:12596-12609).
func TestTick_AHelperThatSetsTheClock_SetsItForEveryone(t *testing.T) {
	prog := spawnerProgram(nil)
	st := prog.States[1000]
	st.Controllers = []cns.Controller{ctrlWith("RoundTimeSet", "1", map[string]string{"value": "40"})}
	prog.States[1000] = st
	state, progs, rts := projMatch(t, prog, 900)
	state.RoundTimer = 6000
	res, err := Tick(*state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60, Round: &RoundProgress{State: 2, TimerMax: 6000}})
	if err != nil {
		t.Fatal(err)
	}
	helper := res.Helpers[match.SideP1][0].Context
	if res.State.RoundTimer != 40 || res.Fighters[match.SideP1].Context.RoundTimer != 40 || res.Fighters[match.SideP2].Context.RoundTimer != 40 || helper.RoundTimer != 40 {
		t.Errorf("time read: state %d, P1 %d, P2 %d, helper %d, want 40 everywhere", res.State.RoundTimer, res.Fighters[match.SideP1].Context.RoundTimer, res.Fighters[match.SideP2].Context.RoundTimer, helper.RoundTimer)
	}
}

// A negative stateno is state 0, with a warning, whatever the character has (stateChange1, char.go:6569, 6617-6622).
func TestTick_AHelperIntoANegativeStateGoesToStateZeroWithAWarning(t *testing.T) {
	for _, stateno := range []string{"-5", "-2"} {
		prog := spawnerProgram(map[string]string{"stateno": stateno})
		zero := prog.States[0]
		zero.Controllers[0].Triggers = []string{"Time = 0 && !IsHelper"}
		prog.States[0] = zero
		prog.States[-2] = cns.StateDef{Number: -2, Type: cns.StateTypeStanding}
		state, progs, rts := projMatch(t, prog, 900)
		_, all := runProj(t, state, progs, rts, 3)
		helpers := all[2].Helpers[match.SideP1]
		if len(helpers) != 1 || helpers[0].Context.StateNo != 0 {
			t.Fatalf("stateno %s: helpers %d, want 1 in state 0", stateno, len(helpers))
		}
		if helpers[0].Context.Vars[1] != 7 {
			t.Errorf("stateno %s: var(1) = %d, want 7: the helper runs state 0", stateno, helpers[0].Context.Vars[1])
		}
		n := 0
		for _, res := range all {
			for _, w := range res.Warnings[match.SideP1] {
				if w == "attempted to change to negative state" {
					n++
				}
			}
		}
		if n != 1 {
			t.Errorf("stateno %s: %d warnings, want 1", stateno, n)
		}
	}
}
