package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// A ReversalDef's p2stateno goes through stateChange1 like a HitDef's
// (char.go:11597-11609): the attacker's number changes at the reversal, its
// movetype becomes H and control goes, but the state's header (here, its
// animation) runs at the start of its next tick.
func TestReverse_P2StateNo_IsPendedWithMoveTypeHAndNoControl(t *testing.T) {
	attr, err := evaluator.ParseAttr("SA, NA", false)
	if err != nil {
		t.Fatal(err)
	}
	hitAttr, err := evaluator.ParseAttr("S, NA", true)
	if err != nil {
		t.Fatal(err)
	}
	box := []air.ClsnBox{{Left: -10, Top: -60, Right: 40, Bottom: 0}}
	frame := air.Frame{Time: -1, Clsn1: box}
	var programs [match.MaxPlayers]FighterProgram
	var runtimes [match.MaxPlayers]FighterRuntime
	var frames [match.MaxPlayers]air.Frame
	reverserProg := FighterProgram{States: map[int]cns.StateDef{
		0:    {Number: 0, Type: cns.StateTypeStanding, Ctrl: true},
		7000: {Number: 7000, Type: cns.StateTypeStanding, Anim: 7000},
	}, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{frame}}, {Number: 7000, Frames: []air.Frame{frame}}}}
	attackerProg := FighterProgram{States: idleStates(), Animations: []air.Animation{{Number: 0, Frames: []air.Frame{frame}}}}
	programs[0], programs[1] = reverserProg, attackerProg
	var err2 error
	runtimes[0], err2 = reverserProg.NewRuntime(match.FighterState{Position: match.Position{X: 0}, Facing: match.FacingRight, Health: 1000})
	if err2 != nil {
		t.Fatal(err2)
	}
	runtimes[1], err2 = attackerProg.NewRuntime(match.FighterState{Side: match.SideP2, Position: match.Position{X: 20}, Facing: match.FacingLeft, Health: 1000})
	if err2 != nil {
		t.Fatal(err2)
	}
	frames[0], frames[1] = frame, frame
	rev := &runtimes[0].Context
	setReversalDef(rev, attr, map[string]string{"p2stateno": "7000"})
	att := &runtimes[1]
	att.Context.MoveType, att.Context.Ctrl = 'A', true
	setHitDef(&att.Context, hitAttr, nil)
	att.hitActive = true
	state, err := match.NewTeamState(1, 0, [2]match.Team{{Mode: match.TeamSingle, Size: 1}, {Mode: match.TeamSingle, Size: 1}}, runtimes[0].Context.FighterState, runtimes[1].Context.FighterState)
	if err != nil {
		t.Fatal(err)
	}
	reverseIn(state, &frames, &programs, &runtimes, 1)
	c := &att.Context
	if c.StateNo != 7000 || !c.InOpponentStates || c.StateOwner != 0 {
		t.Fatalf("attacker in state %d (opponent's states %v, owner %d), want 7000 in the reverser's", c.StateNo, c.InOpponentStates, c.StateOwner)
	}
	if c.MoveType != 'H' || c.Ctrl {
		t.Errorf("attacker's move type %c, control %v, want H and none", c.MoveType, c.Ctrl)
	}
	if !c.StateEntryPending || c.Anim == 7000 {
		t.Errorf("attacker's state entry pending %v, animation %d, want pending with its header not run yet", c.StateEntryPending, c.Anim)
	}
}

// The hit pause of a reversal follows the reverser's version for both
// fighters: pausetime itself for an Ikemen GO character or one of Mugen 1.x,
// one tick less for a WinMUGEN one (hpFix, char.go:14343, 14348).
func TestReverse_HitPause_FollowsTheReversersVersionForBothSides(t *testing.T) {
	cases := []struct {
		name                       string
		version                    [2]int
		wantReverser, wantAttacker int
	}{
		{"Mugen 1.0", [2]int{1, 0}, 5, 7},
		{"WinMugen", [2]int{0, 5}, 4, 6},
	}
	for _, c := range cases {
		attr, err := evaluator.ParseAttr("SA, NA", false)
		if err != nil {
			t.Fatal(err)
		}
		hitAttr, err := evaluator.ParseAttr("S, NA", true)
		if err != nil {
			t.Fatal(err)
		}
		frame := air.Frame{Time: -1, Clsn1: []air.ClsnBox{{Left: -10, Top: -60, Right: 40, Bottom: 0}}}
		var programs [match.MaxPlayers]FighterProgram
		var runtimes [match.MaxPlayers]FighterRuntime
		var frames [match.MaxPlayers]air.Frame
		prog := FighterProgram{States: idleStates(), Animations: []air.Animation{{Number: 0, Frames: []air.Frame{frame}}}}
		programs[0], programs[1] = prog, prog
		runtimes[0], err = prog.NewRuntime(match.FighterState{Position: match.Position{X: 0}, Facing: match.FacingRight, Health: 1000})
		if err != nil {
			t.Fatal(err)
		}
		runtimes[1], err = prog.NewRuntime(match.FighterState{Side: match.SideP2, Position: match.Position{X: 20}, Facing: match.FacingLeft, Health: 1000})
		if err != nil {
			t.Fatal(err)
		}
		frames[0], frames[1] = frame, frame
		rev := &runtimes[0].Context
		rev.MugenVersion = c.version
		setReversalDef(rev, attr, map[string]string{"pausetime": "4, 6"})
		att := &runtimes[1]
		att.Context.MoveType, att.Context.Ctrl = 'A', true
		setHitDef(&att.Context, hitAttr, nil)
		att.hitActive = true
		state, err := match.NewTeamState(1, 0, [2]match.Team{{Mode: match.TeamSingle, Size: 1}, {Mode: match.TeamSingle, Size: 1}}, runtimes[0].Context.FighterState, runtimes[1].Context.FighterState)
		if err != nil {
			t.Fatal(err)
		}
		reverseIn(state, &frames, &programs, &runtimes, 1)
		if runtimes[0].HitPause != c.wantReverser || runtimes[1].HitPause != c.wantAttacker {
			t.Errorf("%s: hit pause %d and %d, want %d and %d", c.name, runtimes[0].HitPause, runtimes[1].HitPause, c.wantReverser, c.wantAttacker)
		}
	}
}

// A successful ReversalDef gives the reverser its getpower on a hit (hitgetpower,
// char.go:14275), 0 without getpower or damage; the reversed attacker gets none.
func TestReverse_GivesTheReverserItsGetPower(t *testing.T) {
	for _, c := range []struct {
		name   string
		params map[string]string
		want   int
	}{
		{"getpower given", map[string]string{"getpower": "30, 10"}, 30},
		{"nothing given", map[string]string{}, 0},
	} {
		attr, err := evaluator.ParseAttr("SA, NA", false)
		if err != nil {
			t.Fatal(err)
		}
		hitAttr, err := evaluator.ParseAttr("S, NA", true)
		if err != nil {
			t.Fatal(err)
		}
		frame := air.Frame{Time: -1, Clsn1: []air.ClsnBox{{Left: -10, Top: -60, Right: 40, Bottom: 0}}}
		var programs [match.MaxPlayers]FighterProgram
		var runtimes [match.MaxPlayers]FighterRuntime
		var frames [match.MaxPlayers]air.Frame
		prog := FighterProgram{States: idleStates(), Animations: []air.Animation{{Number: 0, Frames: []air.Frame{frame}}}}
		programs[0], programs[1] = prog, prog
		runtimes[0], err = prog.NewRuntime(match.FighterState{Position: match.Position{X: 0}, Facing: match.FacingRight, Health: 1000})
		if err != nil {
			t.Fatal(err)
		}
		runtimes[1], err = prog.NewRuntime(match.FighterState{Side: match.SideP2, Position: match.Position{X: 20}, Facing: match.FacingLeft, Health: 1000})
		if err != nil {
			t.Fatal(err)
		}
		frames[0], frames[1] = frame, frame
		rev := &runtimes[0].Context
		setReversalDef(rev, attr, c.params)
		att := &runtimes[1]
		att.Context.MoveType, att.Context.Ctrl = 'A', true
		setHitDef(&att.Context, hitAttr, nil)
		att.hitActive = true
		state, err := match.NewTeamState(1, 0, [2]match.Team{{Mode: match.TeamSingle, Size: 1}, {Mode: match.TeamSingle, Size: 1}}, runtimes[0].Context.FighterState, runtimes[1].Context.FighterState)
		if err != nil {
			t.Fatal(err)
		}
		reverseIn(state, &frames, &programs, &runtimes, 1)
		if got := runtimes[0].Context.PendingHitPower; got != c.want {
			t.Errorf("%s: the reverser's pending power %d, want %d", c.name, got, c.want)
		}
		if got := runtimes[1].Context.PendingHitPower; got != 0 {
			t.Errorf("%s: the reversed attacker's pending power %d, want 0", c.name, got)
		}
	}
}

// A ReversalDef's facings are asked like a hit's, for the end of the next action
// (char.go:12193-12209); its hit result is -1, so the reverser's own p1facing does
// not flip anything (byf is flipped only when hitResult == 1, char.go:11650-11656)
// and the reversed attacker's p2facing is read from the reverser's facing.
func TestReverse_FacingsAreAskedForTheNextActionAndP1FacingTurnsNobody(t *testing.T) {
	attr, err := evaluator.ParseAttr("SA, NA", false)
	if err != nil {
		t.Fatal(err)
	}
	hitAttr, err := evaluator.ParseAttr("S, NA", true)
	if err != nil {
		t.Fatal(err)
	}
	frame := air.Frame{Time: -1, Clsn1: []air.ClsnBox{{Left: -10, Top: -60, Right: 40, Bottom: 0}}}
	var programs [match.MaxPlayers]FighterProgram
	var runtimes [match.MaxPlayers]FighterRuntime
	var frames [match.MaxPlayers]air.Frame
	prog := FighterProgram{States: idleStates(), Animations: []air.Animation{{Number: 0, Frames: []air.Frame{frame}}}}
	programs[0], programs[1] = prog, prog
	runtimes[0], err = prog.NewRuntime(match.FighterState{Position: match.Position{X: 0}, Facing: match.FacingRight, Health: 1000})
	if err != nil {
		t.Fatal(err)
	}
	runtimes[1], err = prog.NewRuntime(match.FighterState{Side: match.SideP2, Position: match.Position{X: 20}, Facing: match.FacingLeft, Health: 1000})
	if err != nil {
		t.Fatal(err)
	}
	frames[0], frames[1] = frame, frame
	rev := &runtimes[0].Context
	setReversalDef(rev, attr, map[string]string{"p1facing": "-1", "p2facing": "-1"})
	att := &runtimes[1]
	att.Context.MoveType, att.Context.Ctrl = 'A', true
	setHitDef(&att.Context, hitAttr, nil)
	att.hitActive = true
	state, err := match.NewTeamState(1, 0, [2]match.Team{{Mode: match.TeamSingle, Size: 1}, {Mode: match.TeamSingle, Size: 1}}, runtimes[0].Context.FighterState, runtimes[1].Context.FighterState)
	if err != nil {
		t.Fatal(err)
	}
	reverseIn(state, &frames, &programs, &runtimes, 1)
	if rev.Facing != match.FacingRight || rev.PendingFacing != 0 {
		t.Errorf("reverser facing %v pending %d, want right and nothing asked", rev.Facing, rev.PendingFacing)
	}
	if att.Context.Facing != match.FacingLeft || att.Context.PendingFacing != 1 {
		t.Errorf("attacker facing %v pending %d, want left now and right (1) asked", att.Context.Facing, att.Context.PendingFacing)
	}
}

// A ReversalDef that has reversed an attack keeps its attr and so its fighter's targets: the
// reversed attacker, not in a hit state, stays the target at the start of the next tick
// (NumTarget), and the same ReversalDef does not reverse a second time (dropTargets,
// char.go:10387-10388; hitonce -1). Chaka's counter changes its state on `numtarget, movehit`
// the tick after (scan 2 p08).
func TestTick_AReversalDefKeepsItsTargetOutOfAHitStateWhileItStands(t *testing.T) {
	for _, armed := range []bool{true, false} {
		state, progs, rts := projMatch(t, FighterProgram{States: idleStates()}, 20)
		if armed {
			setReversalDef(&rts[0].Context, 1, nil)
			rts[0].Context.ReversedSlots = 1 << 1
		}
		rts[0].Context.Targets = []evaluator.TargetRef{{Slot: 1}}
		_, all := runProj(t, state, progs, rts, 1)
		ctx := all[0].Fighters[0].Context
		v, err := evaluator.EvaluateMut("numtarget", &ctx)
		if err != nil {
			t.Fatal(err)
		}
		want := 0
		if armed {
			want = 1
		}
		if v.Int() != want {
			t.Errorf("ReversalDef standing %v: NumTarget %d, want %d", armed, v.Int(), want)
		}
	}
}

// A ReversalDef has hitonce 0 (char.go:832, 909): it refuses only the attacker it already reversed
// (hitdefTargets, char.go:11194), not every later one.
func TestReverse_ASecondAttackerIsReversedByTheSameReversalDef(t *testing.T) {
	attr, err := evaluator.ParseAttr("SA, NA", false)
	if err != nil {
		t.Fatal(err)
	}
	hitAttr, err := evaluator.ParseAttr("S, NA", true)
	if err != nil {
		t.Fatal(err)
	}
	box := []air.ClsnBox{{Left: -10, Top: -60, Right: 40, Bottom: 0}}
	frame := air.Frame{Time: -1, Clsn1: box}
	var programs [match.MaxPlayers]FighterProgram
	var runtimes [match.MaxPlayers]FighterRuntime
	var frames [match.MaxPlayers]air.Frame
	prog := FighterProgram{States: map[int]cns.StateDef{
		0:    {Number: 0, Type: cns.StateTypeStanding, Ctrl: true},
		7000: {Number: 7000, Type: cns.StateTypeStanding, Anim: 7000},
	}, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{frame}}, {Number: 7000, Frames: []air.Frame{frame}}}}
	for slot := range 3 {
		side := match.SideP1
		facing := match.FacingRight
		if slot > 0 {
			side, facing = match.SideP2, match.FacingLeft
		}
		programs[slot] = prog
		frames[slot] = frame
		rt, err := prog.NewRuntime(match.FighterState{Side: side, Position: match.Position{X: float64(20 * min(slot, 1))}, Facing: facing, Health: 1000})
		if err != nil {
			t.Fatal(err)
		}
		runtimes[slot] = rt
	}
	setReversalDef(&runtimes[0].Context, attr, map[string]string{"p2stateno": "7000"})
	for slot := 1; slot <= 2; slot++ {
		runtimes[slot].Context.MoveType, runtimes[slot].Context.Ctrl = 'A', true
		setHitDef(&runtimes[slot].Context, hitAttr, nil)
		runtimes[slot].hitActive = true
	}
	state, err := match.NewTeamState(1, 0, [2]match.Team{{Mode: match.TeamSingle, Size: 1}, {Mode: match.TeamSingle, Size: 1}}, runtimes[0].Context.FighterState, runtimes[1].Context.FighterState)
	if err != nil {
		t.Fatal(err)
	}
	for _, attacker := range []int{1, 2} {
		reverseIn(state, &frames, &programs, &runtimes, attacker)
		if got := runtimes[attacker].Context.StateNo; got != 7000 {
			t.Errorf("attacker %d: state %d, want 7000 (reversed)", attacker, got)
		}
	}
}

// playStance plays 60 ticks of a stance of P1 (its controllers given) against P2 running a new HitDef on ticks 1,
// 21 and 41 of its state.
func playStance(t *testing.T, stance ...cns.Controller) []TickResult {
	t.Helper()
	return playStanceAgainst(t, nil, stance...)
}

// playStanceAgainst is playStance with the controllers attacking P2 runs too, after its HitDef.
func playStanceAgainst(t *testing.T, attacking []cns.Controller, stance ...cns.Controller) []TickResult {
	t.Helper()
	box := []air.ClsnBox{{Left: -10, Top: -60, Right: 40, Bottom: 0}}
	animations := []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1, Clsn1: box, Clsn2: box}}}}
	reverser := FighterProgram{Animations: animations, States: map[int]cns.StateDef{
		0:    {Number: 0, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeAttack, Controllers: stance},
		5000: {Number: 5000, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeHit},
	}}
	attacker := FighterProgram{Animations: animations, States: map[int]cns.StateDef{
		0: {Number: 0, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeAttack, Controllers: append([]cns.Controller{
			{Type: "HitDef", Triggers: []string{"Time % 20 = 1"}, Parameters: map[string]string{"attr": "S, NA", "damage": "30"}},
		}, attacking...)},
	}}
	state, progs, _ := projMatch(t, reverser, 30)
	progs[1] = attacker
	var rts [2]FighterRuntime
	for i := range rts {
		rt, err := progs[i].NewRuntime(state.Fighters[i])
		if err != nil {
			t.Fatal(err)
		}
		rts[i] = rt
	}
	_, all := runProj(t, state, progs, rts, 60)
	return all
}

// reversedAt gives the ticks of playStance P2's move was reversed on and P1's life at the end.
func reversedAt(t *testing.T, stance ...cns.Controller) (reversals []int, life int) {
	t.Helper()
	return reversedAgainst(t, nil, stance...)
}

// reversedAgainst is reversedAt with the controllers P2 runs after its HitDef.
func reversedAgainst(t *testing.T, attacking []cns.Controller, stance ...cns.Controller) (reversals []int, life int) {
	t.Helper()
	all := playStanceAgainst(t, attacking, stance...)
	previous := 0
	for i, res := range all {
		reversed := res.Fighters[1].Context.MoveReversedTime
		if reversed == 1 && previous != 1 {
			reversals = append(reversals, i+1)
		}
		previous = reversed
	}
	return reversals, all[len(all)-1].State.Fighters[0].Health
}

// reversedPair is the two fighters of playStance on the tick of the reversal.
func reversedPair(t *testing.T, stance cns.Controller) (reverser, attacker evaluator.Context) {
	t.Helper()
	for _, res := range playStance(t, stance) {
		if res.Fighters[1].Context.MoveReversedTime > 0 {
			return res.Fighters[0].Context, res.Fighters[1].Context
		}
	}
	t.Fatal("nothing was reversed")
	return evaluator.Context{}, evaluator.Context{}
}

func reversalDef(trigger string) cns.Controller {
	return cns.Controller{Type: "ReversalDef", Triggers: []string{trigger}, Parameters: map[string]string{"reversal.attr": "SCA, AA"}}
}

// The attackers a ReversalDef has reversed are in the reverser's own list (hasTargetOfHitdef,
// char.go:11194, filled at 11615), which the attacker's next HitDef does not clear: a stance that
// ran its ReversalDef once reverses P2's first HitDef, and the next one hits.
func TestTick_AReversalDefDoesNotReverseTheSameAttackersNextHitDef(t *testing.T) {
	reversals, life := reversedAt(t, reversalDef("Time = 0"))
	if len(reversals) != 1 {
		t.Errorf("reversed on ticks %v, want once", reversals)
	}
	if life == 1000 {
		t.Error("P1's life is 1000, want P2's later HitDefs to have hit")
	}
}

// A new ReversalDef starts a new list (hitdef.reset, char.go:867-871, bytecode.go:8682).
func TestTick_ANewReversalDefReversesTheSameAttackerAgain(t *testing.T) {
	reversals, life := reversedAt(t, reversalDef("Time % 20 = 1"))
	if len(reversals) != 3 {
		t.Errorf("reversed on ticks %v, want three times", reversals)
	}
	if life != 1000 {
		t.Errorf("P1's life is %d, want 1000", life)
	}
}

// A HitDef takes the ReversalDef's place (hitdef.reset, char.go:867-871, clears reversal_attr):
// nothing is reversed after it.
func TestTick_AHitDefEndsTheReversalDefBeforeIt(t *testing.T) {
	own := cns.Controller{Type: "HitDef", Triggers: []string{"Time = 0"}, Parameters: map[string]string{"attr": "S, NA", "hitflag": "A", "damage": "0"}}
	if reversals, _ := reversedAt(t, reversalDef("Time = 0"), own); len(reversals) != 0 {
		t.Errorf("reversed on ticks %v, want never", reversals)
	}
}

// reverseIn has the ReversalDef of P1 look at the HitDef of the player in slot attacker.
func reverseIn(state *match.TeamState, frames *[match.MaxPlayers]air.Frame, programs *[match.MaxPlayers]FighterProgram, runtimes *[match.MaxPlayers]FighterRuntime, attacker int) {
	var sounds [match.MaxPlayers][]evaluator.SoundEvent
	phase := hitPhase{state: state, programs: programs, runtimes: runtimes, frames: frames, sounds: &sounds, hitLists: &hitLists{}}
	phase.reverse(phase.char(evaluator.TargetRef{}), phase.char(evaluator.TargetRef{Slot: attacker}))
}

// What a ReversalDef may take (attrCheck, v1.0.0, char.go:10610-10664): not the HitDef of a fighter that cannot
// be hit, nor one with ignorereversaldef, and only the guard flags asked for.
func TestReversible_FollowsTheAttackersHitDefAndGuardFlags(t *testing.T) {
	attr, err := evaluator.ParseAttr("SCA, AA", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name             string
		reversal, hitDef map[string]string
		change           func(*FighterRuntime)
		want             bool
	}{
		{name: "a plain attack", want: true},
		{name: "unhittable", change: func(rt *FighterRuntime) { rt.Context.UnhittableTime = 1 }},
		{name: "no longer attacking", change: func(rt *FighterRuntime) { rt.hitActive = false }},
		{name: "ignorereversaldef", hitDef: map[string]string{"ignorereversaldef": "1"}},
		{name: "the guard flag asked for", reversal: map[string]string{"reversal.guardflag": "L"}, hitDef: map[string]string{"guardflag": "L"}, want: true},
		{name: "another guard flag", reversal: map[string]string{"reversal.guardflag": "L"}, hitDef: map[string]string{"guardflag": "H"}},
		{name: "a guard flag refused", reversal: map[string]string{"reversal.guardflag.not": "L"}, hitDef: map[string]string{"guardflag": "L"}},
		{name: "a guard flag not refused", reversal: map[string]string{"reversal.guardflag.not": "L"}, hitDef: map[string]string{"guardflag": "H"}, want: true},
	} {
		reverser, attacker := &FighterRuntime{}, &FighterRuntime{hitActive: true}
		setReversalDef(&reverser.Context, attr, c.reversal)
		params := map[string]string{"attr": "S, NA"}
		for key, value := range c.hitDef {
			params[key] = value
		}
		hitAttr, err := evaluator.ParseAttr("S, NA", true)
		if err != nil {
			t.Fatal(err)
		}
		setHitDef(&attacker.Context, hitAttr, params)
		if c.change != nil {
			c.change(attacker)
		}
		if got := reversible(reverser, attacker); got != c.want {
			t.Errorf("%s: reversible %v, want %v", c.name, got, c.want)
		}
	}
}

// A ReversalDef of teamside = 0 belongs to no team (TeamSideParam gives side -1): its reversal counts no combo and does not
// panic (addComboHits, v1.0.0, fightscreen.go:6059-6061: a side below 0 returns).
func TestAddComboHits_ANeutralSide_CountsNothing(t *testing.T) {
	var players [match.MaxPlayers]FighterRuntime
	state := &match.TeamState{Present: 1<<0 | 1<<1}
	addComboHits(state, &players, match.Side(-1), 2)
	for slot := range players {
		if got := players[slot].Context.ComboCount; got != 0 {
			t.Errorf("slot %d combo count = %d, want 0", slot, got)
		}
	}
}

func TestTick_AReversalDefOfTeamSideZero_ReversesAndCountsNoCombo(t *testing.T) {
	neutral := reversalDef("1")
	neutral.Parameters["teamside"] = "0"
	reversals, _ := reversedAt(t, neutral)
	if len(reversals) == 0 {
		t.Fatal("nothing was reversed")
	}
	for _, res := range playStance(t, neutral) {
		for slot, f := range res.Fighters {
			if f.Context.ComboCount != 0 {
				t.Fatalf("fighter %d combo count = %d, want 0", slot, f.Context.ComboCount)
			}
		}
	}
}

// The boxes a ReversalDef looks at are the changed ones, of the reverser and of the attacker: an OverrideClsn that takes the
// Clsn1 of either away leaves the attack unreversed, and one that only moves it where it still touches the other changes
// nothing (clsnCheck of the two attack boxes, v1.0.0, char.go:13519-13616, 10417-10520).
func TestTick_AReversalDefLooksAtTheOverriddenClsn1OfBoth(t *testing.T) {
	away := map[string]string{"group": "Clsn1", "index": "-1", "rect": "0, 0, 0, 0"}
	moved := map[string]string{"group": "Clsn1", "index": "0", "rect": "-10, -60, 40, 0"}
	for _, c := range []struct {
		name        string
		stance      []cns.Controller
		attacking   []cns.Controller
		wantReverse bool
	}{
		{"none", nil, nil, true},
		{"its own taken away", []cns.Controller{ctrlWith("OverrideClsn", "1", away)}, nil, false},
		{"the attacker's taken away", nil, []cns.Controller{ctrlWith("OverrideClsn", "1", away)}, false},
		{"its own moved far off", []cns.Controller{ctrlWith("OverrideClsn", "1", map[string]string{"group": "Clsn1", "index": "0", "rect": "200, -60, 240, 0"})}, nil, false},
		{"the attacker's moved where it still touches", nil, []cns.Controller{ctrlWith("OverrideClsn", "1", moved)}, true},
	} {
		stance := append([]cns.Controller{reversalDef("Time = 0")}, c.stance...)
		reversals, _ := reversedAgainst(t, c.attacking, stance...)
		if reversed := len(reversals) > 0; reversed != c.wantReverse {
			t.Errorf("%s: reversed on ticks %v, want reversed %v", c.name, reversals, c.wantReverse)
		}
	}
}

// The getpower of a hit a helper reverses is given to its player in the helper's next action, once (ghv.power and mhv.power
// are added for every char, v1.0.0, char.go:12162-12169). markReversed leaves it in PendingHitPower, as this does.
func TestTick_AHelperThatReverses_GivesItsPlayerTheGetPowerOnce(t *testing.T) {
	state, progs, rts := projMatch(t, spawnerProgram(nil), 900)
	gave := func(tick int, _ *match.MatchState, rts *[2]FighterRuntime) {
		if tick == 3 {
			rts[0].Helpers[0].Context.PendingHitPower = 50
		}
	}
	all := runProjWith(t, state, progs, rts, make([]evaluator.Camera, 5), gave)
	power := func(i int) int { return all[i].Fighters[0].Context.Power }
	if got := power(2) - power(1); got != 50 {
		t.Errorf("the player's power rose by %d in the helper's next action, want 50", got)
	}
	if got := power(3) - power(2); got != 0 {
		t.Errorf("the player's power rose by %d a tick later, want it given once", got)
	}
}
