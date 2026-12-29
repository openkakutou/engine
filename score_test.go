package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

func scoreAdd(params ...string) cns.Controller {
	written := map[string]string{}
	for i := 0; i < len(params); i += 2 {
		written[params[i]] = params[i+1]
	}
	return ctrlWith("ScoreAdd", "1", written)
}

// scoreAdd.Run and Char.scoreAdd (v1.0.0, bytecode.go:12847-12860, char.go:8895-8900).
func TestTick_ScoreAddAddsToTheSideOfWhoItNames(t *testing.T) {
	noScore := ctrlWith("AssertSpecial", "1", map[string]string{"flag": "noscore"})
	for _, c := range []struct {
		name        string
		controllers []cns.Controller
		want        [2]float32
	}{
		{"its own", []cns.Controller{scoreAdd("value", "100.5")}, [2]float32{100.5, 0}},
		{"points taken away", []cns.Controller{scoreAdd("value", "-30")}, [2]float32{-30, 0}},
		{"the enemy named", []cns.Controller{scoreAdd("value", "40", "redirectid", "enemy,ID")}, [2]float32{0, 40}},
		{"itself named", []cns.Controller{scoreAdd("value", "40", "redirectid", "ID")}, [2]float32{40, 0}},
		{"nobody named", []cns.Controller{scoreAdd("value", "40", "redirectid", "9999")}, [2]float32{}},
		{"under noscore", []cns.Controller{noScore, scoreAdd("value", "40")}, [2]float32{}},
		{"its target", []cns.Controller{ctrlWith("TargetScoreAdd", "1", map[string]string{"value": "7.5"})}, [2]float32{0, 7.5}},
	} {
		t.Run(c.name, func(t *testing.T) {
			state, progs, rts := targetPair(t, c.controllers, nil)
			res, _ := runProj(t, state, progs, rts, 1)
			if res.State.Score != c.want {
				t.Errorf("score %v, want %v", res.State.Score, c.want)
			}
		})
	}
}

// Every value is read once (v1.0.0, bytecode.go:12847-12860, 13567-13582): a Random in it draws once.
func TestTick_AScoreIsEvaluatedOnce(t *testing.T) {
	seedAfter := func(name string, params map[string]string) int32 {
		state, progs, rts := targetPair(t, []cns.Controller{ctrlWith(name, "1", params)}, nil)
		state.RandSeed = 1234
		res, _ := runProj(t, state, progs, rts, 1)
		return res.State.RandSeed
	}
	oneDraw := seedAfter("VarSet", map[string]string{"var(3)": "Random"})
	for _, name := range []string{"ScoreAdd", "TargetScoreAdd"} {
		if got := seedAfter(name, map[string]string{"value": "0*Random+5"}); got != oneDraw {
			t.Errorf("%s leaves the seed at %d, want %d, one draw", name, got, oneDraw)
		}
	}
}

// A hit of type None names who landed it too (v1.0.0, char.go:10995-11000).
func TestTick_AHitOfTypeNoneNamesItsStriker(t *testing.T) {
	state, progs, rts := projMatch(t, timedHitProgram("Time = 0", map[string]string{"score": "30, 5", "ground.type": "None", "air.type": "None"}), 20)
	res, _ := runProj(t, state, progs, rts, 1)
	if want := [2]float32{30, 5}; res.State.Score != want {
		t.Errorf("score %v, want %v", res.State.Score, want)
	}
	for expr, want := range map[string]int{"GetHitVar(playerno)": 1, "GetHitVar(playerid)": 56} {
		got, err := evaluator.Evaluate(expr, res.Fighters[match.SideP2].Context)
		if err != nil {
			t.Fatal(err)
		}
		if got.Int() != want {
			t.Errorf("%s = %d, want %d", expr, got.Int(), want)
		}
	}
}

// A hit after the one that sent the fighter into a state gives it its damage and nothing else (ghvset, v1.0.0,
// char.go:10993-11068).
func TestApplyHitReaction_ALaterHitOfTheTickLeavesTheHitVariables(t *testing.T) {
	throw := map[string]string{"attr": "S, NT", "damage": "100", "p2stateno": "0"}
	state, progs, rts := projMatch(t, timedHitProgram("Time = 0", throw), 20)
	res, _ := runProj(t, state, progs, rts, 1)
	team := teamStateOf(res.State)
	var programs [match.MaxPlayers]FighterProgram
	var runtimes [match.MaxPlayers]FighterRuntime
	copy(programs[:], progs[:])
	copy(runtimes[:], res.Fighters[:])
	getter := &runtimes[match.SideP2]
	if !getter.sentByAHit() {
		t.Fatal("test setup: the throw sent the fighter nowhere")
	}
	before := getter.Context.GetHit
	attr, err := evaluator.ParseAttr("S, HA", true)
	if err != nil {
		t.Fatal(err)
	}
	by := striker{slot: 0, rt: &runtimes[0], serial: 7}
	params := combat.HitDefParams{Attr: attr, P1StateNo: -1, P2StateNo: -1}
	if err := applyHitReaction(&team, &programs, &runtimes, by, hitGetter{ref: evaluator.TargetRef{Slot: 1}, rt: getter}, params, combat.HitResult{Hit: true}, false); err != nil {
		t.Fatal(err)
	}
	after := getter.Context.GetHit
	if after.Attr != before.Attr || after.StrikerSerial != before.StrikerSerial || after.HitCount != before.HitCount {
		t.Errorf("attr %d, striker %d, %d hits, want %d, %d, %d", after.Attr, after.StrikerSerial, after.HitCount, before.Attr, before.StrikerSerial, before.HitCount)
	}
}

// Score and ScoreTotal (v1.0.0, char.go:8888-8915), read by the one who scored, by who acts after it and through a redirection.
func TestTick_TheScoreIsReadInTheTickItChanges(t *testing.T) {
	read := func(expr string) cns.Controller {
		return ctrlWith("VarSet", "1", map[string]string{"var(1)": expr})
	}
	total := ctrlWith("VarSet", "1", map[string]string{"var(2)": "ScoreTotal"})
	state, progs, rts := targetPair(t, []cns.Controller{scoreAdd("value", "100"), read("Score"), total}, []cns.Controller{read("enemy,Score"), total})
	state.ScoreBefore = [2]float32{5000, 20}
	res, _ := runProj(t, state, progs, rts, 1)
	p1, p2 := res.Fighters[match.SideP1].Context.Vars, res.Fighters[match.SideP2].Context.Vars
	if p1[1] != 100 || p1[2] != 5100 {
		t.Errorf("P1 reads %d and %d in all, want 100 and 5100", p1[1], p1[2])
	}
	if p2[1] != 100 || p2[2] != 20 {
		t.Errorf("P2 reads %d for its enemy and %d in all for itself, want 100 and 20", p2[1], p2[2])
	}
}

// The score of a HitDef (v1.0.0, char.go:11448-11466): a hit gives it, a guard does not.
func TestTick_AHitGivesItsScore(t *testing.T) {
	for _, c := range []struct {
		name       string
		score      string
		guarding   bool
		want       [2]float32
		wantGetHit float32
	}{
		{"both values", "30, 5.5", false, [2]float32{30, 5.5}, 30},
		{"the first alone", "30", false, [2]float32{30, 0}, 30},
		{"a guard", "30, 5", true, [2]float32{}, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			state, progs, rts := projMatch(t, timedHitProgram("Time = 0", map[string]string{"score": c.score, "guardflag": "MA"}), 20)
			if c.guarding {
				rts[1].Context.StateNo, rts[1].Context.Guarding = 130, true
				state.Fighters[1] = rts[1].Context.FighterState
			}
			res, _ := runProj(t, state, progs, rts, 1)
			hit := res.Fighters[match.SideP2].Context.GetHit
			if !hit.Active || hit.Guarded != c.guarding {
				t.Fatalf("test setup: hit %v, guarded %v", hit.Active, hit.Guarded)
			}
			if res.State.Score != c.want || hit.Score != c.wantGetHit {
				t.Errorf("score %v and GetHitVar %v, want %v and %v", res.State.Score, hit.Score, c.want, c.wantGetHit)
			}
		})
	}
}

func TestTick_AHelpersScoreIsItsPlayers(t *testing.T) {
	prog := bodyProgram()
	prog.States[0] = cns.StateDef{Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{
		ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000"}),
	}}
	prog.States[1000] = cns.StateDef{Number: 1000, Type: cns.StateTypeStanding, Anim: 100, Controllers: []cns.Controller{
		ctrlWith("ScoreAdd", "Time = 1", map[string]string{"value": "12"}),
	}}
	state, progs, rts := projMatch(t, prog, 200)
	res, _ := runProj(t, state, progs, rts, 4)
	if want := [2]float32{12, 0}; res.State.Score != want {
		t.Errorf("score %v, want %v", res.State.Score, want)
	}
}

// The points of a round go to those before it, and the next one starts from 0 (v1.0.0, system.go:2469, 4364).
func TestRoundRunner_NextRoundKeepsTheScoreOfTheRoundPlayed(t *testing.T) {
	r := timerRunner(t, 60)
	r.State.ScoreBefore = [2]float32{1000, 0}
	for range 2 {
		r.State.Score = [2]float32{50, 7}
		for step := 0; !r.Over; step++ {
			if step > 2000 {
				t.Fatal("the round never ended")
			}
			if err := r.Step([2]input.TickInput{}, TickConfig{Bounds: testBounds()}); err != nil {
				t.Fatal(err)
			}
		}
		if err := r.NextRound(); err != nil {
			t.Fatal(err)
		}
	}
	if r.State.Score != [2]float32{} || r.State.ScoreBefore != [2]float32{1100, 14} {
		t.Errorf("round %v, before %v, want none, 1100 and 14", r.State.Score, r.State.ScoreBefore)
	}
}

// The same in a team match, with the next member of a Turns side coming in: the points are the side's.
func TestTeamRunner_NextRoundKeepsTheScoreOfTheRoundPlayed(t *testing.T) {
	r := punchTurnsRunner(t, 1000)
	r.Match.State.ScoreBefore = [2]float32{1000, 0}
	r.Match.State.Score = [2]float32{50, 7}
	playPunchRound(t, r, 400, 150)
	if err := r.NextRound(); err != nil {
		t.Fatal(err)
	}
	if r.MemberOnField(match.SideP2) != 1 {
		t.Fatal("test setup: the second member did not come in")
	}
	if got := r.Match.State; got.Score != [2]float32{} || got.ScoreBefore != [2]float32{1050, 7} {
		t.Errorf("round %v, before %v, want none, 1050 and 7", got.Score, got.ScoreBefore)
	}
}
