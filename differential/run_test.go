package differential

import (
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const referenceDir = "../testdata/reference"

// fixtureScript is the input script the real Ikemen GO output in
// testdata/differential/fixtures was recorded with: nothing for 300 frames,
// P1 walks right, jumps forward, then punches.
const fixtureScript = "300 - -\n60 R -\n2 UR -\n80 - -\n2 a -\n60 - -\n"

func fixtureMatch(t *testing.T) Match {
	t.Helper()
	m, err := LoadMatch(filepath.Join("..", "testdata", "differential", "kfm-mirror"))
	if err != nil {
		t.Fatal(err)
	}
	m.P2 = m.P1
	m.Script, err = ParseScript(strings.NewReader(fixtureScript))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestRunEngine_OneFramePerScriptFrame(t *testing.T) {
	m := fixtureMatch(t)
	got, err := RunEngine(m, referenceDir)
	if err != nil {
		t.Fatalf("RunEngine: %v", err)
	}
	if len(got) != len(m.Script) {
		t.Fatalf("got %d frames, want %d", len(got), len(m.Script))
	}
	for i, fr := range got {
		if fr.Tick != i+1 {
			t.Fatalf("frame %d has tick %d, want %d", i, fr.Tick, i+1)
		}
	}
}

// The real Ikemen GO output starts with the intro: both kfm in state 191
// playing animation 190, round state 0 then 1 from t=30. The engine gives the
// same state, animation, element and round state on the first 95 frames; at
// t=96 Ikemen GO leaves the intro state one tick before the engine does (its
// round state steps before the fighters in a tick, the game's order is the
// other way), and its fight only starts at t=208 for the round announcement.
// The figure pins the tick alignment and the round clock against recorded
// data; it may rise when those differences are fixed.
func TestRunEngine_MatchesRealIkemenThroughTheIntro(t *testing.T) {
	f, err := os.Open(stdoutFixture)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ikemen, err := ParseStdout(f)
	if err != nil {
		t.Fatal(err)
	}
	got, err := RunEngine(fixtureMatch(t), referenceDir)
	if err != nil {
		t.Fatal(err)
	}
	const wantIdentical = 95
	res := Compare(ikemen, got)
	if res.IdenticalFrames < wantIdentical {
		t.Errorf("identical frames = %d, want at least %d: %s", res.IdenticalFrames, wantIdentical, res)
	}
}

func TestRunEngine_PlayerWalksInTheDirectionOfTheScript(t *testing.T) {
	m := fixtureMatch(t)
	got, err := RunEngine(m, referenceDir)
	if err != nil {
		t.Fatal(err)
	}
	// R is pressed from replay frame 300 (t=301): state 20, Ikemen's x and
	// velocity signs (forward positive for a fighter facing right).
	at := got[301] // t=302
	if at.P[0].StateNo != 20 || at.P[0].VelX <= 0 || at.P[0].X <= -70 {
		t.Errorf("t=302 P1 = %+v, want walking forward from -70", at.P[0])
	}
	if at.P[1].StateNo != 0 || at.P[1].X != 70 {
		t.Errorf("t=302 P2 = %+v, want idle at 70", at.P[1])
	}
}

func TestRunEngine_UsesIkemenSignsInTheAir(t *testing.T) {
	m := fixtureMatch(t)
	got, err := RunEngine(m, referenceDir)
	if err != nil {
		t.Fatal(err)
	}
	// "2 UR -" starts at replay frame 360: the jump is in the air a few
	// frames later. Ikemen reports y negative above the ground and vy
	// positive while falling (see the fixture); never positive y.
	sawAir := false
	for _, fr := range got[362:420] {
		if fr.P[0].Y > 0 {
			t.Fatalf("t=%d P1 y = %v, want never above 0 (Ikemen's y is negative in the air)", fr.Tick, fr.P[0].Y)
		}
		if fr.P[0].Y < 0 {
			sawAir = true
		}
	}
	if !sawAir {
		t.Error("P1 never left the ground during the jump")
	}
}

func committedMatch(t *testing.T, name string) Match {
	t.Helper()
	m, err := LoadMatch(filepath.Join("..", "testdata", "differential", name))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// Inputs held through the intro do nothing: the fighters have no control
// until the fight starts.
func TestRunEngine_HeldInputsDoNothingBeforeTheFight(t *testing.T) {
	m := fixtureMatch(t)
	m.Script, _ = ParseScript(strings.NewReader("200 Ra Lb\n"))
	got, err := RunEngine(m, referenceDir)
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, fr := range got {
		if fr.RoundState == 2 {
			break
		}
		checked++
		if fr.P[0].X != -70 || fr.P[1].X != 70 || fr.P[0].StateNo == 20 || fr.P[0].Ctrl {
			t.Fatalf("t=%d: P1 %+v P2 x %v, want both still at +-70 and P1 without control", fr.Tick, fr.P[0], fr.P[1].X)
		}
	}
	if checked < 100 {
		t.Errorf("only %d frames before the fight, want the whole intro", checked)
	}
}

// Both fighters walk towards each other from mirrored places: whatever the
// facing, Ikemen GO's vx is positive going forward, and x is the stage x.
func TestRunEngine_MirroredWalkGivesMirroredFrames(t *testing.T) {
	m := fixtureMatch(t)
	m.Script, _ = ParseScript(strings.NewReader("210 - -\n15 R L\n"))
	got, err := RunEngine(m, referenceDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, fr := range got[210:] {
		p1, p2 := fr.P[0], fr.P[1]
		if p1.VelX <= 0 || p1.VelX != p2.VelX || p1.X != -p2.X {
			t.Fatalf("t=%d: P1 vx %v x %v, P2 vx %v x %v; want equal positive vx and opposite x", fr.Tick, p1.VelX, p1.X, p2.VelX, p2.X)
		}
	}
	if last := got[len(got)-1]; last.P[1].X >= 70 {
		t.Errorf("P2 x = %v, want it to have walked left of 70", last.P[1].X)
	}
}

// A jump rises (vy negative, y negative) then falls (vy positive), the
// signs of Ikemen GO's dump.
func TestRunEngine_JumpRisesThenFalls(t *testing.T) {
	m := fixtureMatch(t)
	m.Script, _ = ParseScript(strings.NewReader("210 - -\n2 U -\n80 - -\n"))
	got, err := RunEngine(m, referenceDir)
	if err != nil {
		t.Fatal(err)
	}
	rose, fell := 0, 0
	for _, fr := range got[210:] {
		p := fr.P[0]
		if p.VelY < 0 && p.Y < 0 && fell == 0 {
			rose = fr.Tick
		}
		if p.VelY > 0 && p.Y < 0 && rose > 0 && fell == 0 {
			fell = fr.Tick
		}
	}
	if rose == 0 || fell <= rose {
		t.Errorf("rose at %d, fell at %d, want a rise (vy<0, y<0) before a fall (vy>0, y<0)", rose, fell)
	}
}

// Ikemen GO's MoveHit is the contact time of a hit and MoveGuarded that of a
// guarded contact (char.go:5967-5986): exactly one of them follows
// MoveContact, and the defender loses life only on a hit. In the committed
// script P1's first punch is guarded and a later one hits.
func TestRunEngine_ContactFieldsOfAGuardAndAHit(t *testing.T) {
	m := committedMatch(t, "kfm-mirror")
	got, err := RunEngine(m, referenceDir)
	if err != nil {
		t.Fatal(err)
	}
	var guard, hit *Frame
	hitIndex := 0
	for i, fr := range got {
		p := fr.P[0]
		if p.MoveContact != p.MoveHit+p.MoveGuarded {
			t.Fatalf("t=%d: mc %d, mh %d, mg %d: want mc = mh + mg", fr.Tick, p.MoveContact, p.MoveHit, p.MoveGuarded)
		}
		if p.MoveContact == 1 && p.MoveGuarded == 1 && guard == nil {
			guard = &got[i]
		}
		if p.MoveContact == 1 && p.MoveHit == 1 && hit == nil {
			hit, hitIndex = &got[i], i
		}
	}
	if guard == nil || hit == nil || guard.Tick >= hit.Tick {
		t.Fatalf("guard %v, hit %v: want a guarded contact then a hit", guard, hit)
	}
	if guard.P[1].Life != 1000 {
		t.Errorf("guarded: P2 life = %d, want 1000", guard.P[1].Life)
	}
	// The defender's life goes down in its next action (char.go:12612-12617).
	if hit.P[1].Life != 1000 || got[hitIndex+1].P[1].Life >= 1000 {
		t.Errorf("hit: P2 life = %d then %d, want 1000 then below", hit.P[1].Life, got[hitIndex+1].P[1].Life)
	}
}

// copyReferenceWithLife copies kfm and the common states to a temp folder,
// with kfm's life set to life.
func copyReferenceWithLife(t *testing.T, life string) string {
	t.Helper()
	dst := t.TempDir()
	if err := os.CopyFS(filepath.Join(dst, "chars", "kfm"), os.DirFS(filepath.Join(referenceDir, "chars", "kfm"))); err != nil {
		t.Fatal(err)
	}
	common, err := os.ReadFile(filepath.Join(referenceDir, "common1.cns"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dst, "common1.cns"), common, 0o644); err != nil {
		t.Fatal(err)
	}
	cns := filepath.Join(dst, "chars", "kfm", "kfm.cns")
	raw, err := os.ReadFile(cns)
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(string(raw), "life = 1000", "life = "+life, 1)
	if edited == string(raw) {
		t.Fatal("kfm.cns has no 'life = 1000' line to edit")
	}
	if err := os.WriteFile(cns, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	return dst
}

// With a fighter that dies in one hit and short round-end timings, the run
// stops when the clock ends the round, before the end of the script.
func TestRunEngine_StopsWhenTheRoundIsOver(t *testing.T) {
	ref := copyReferenceWithLife(t, "1")
	m := committedMatch(t, "kfm-mirror")
	m.Timings.OverWaitTime, m.Timings.OverWinTime, m.Timings.OverTime = 5, 5, 5
	got, err := RunEngine(m, ref)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) >= len(m.Script) {
		t.Fatalf("got %d frames for a script of %d, want the run to stop early", len(got), len(m.Script))
	}
	last := got[len(got)-1]
	if last.P[1].Life != 0 && last.P[0].Life != 0 {
		t.Errorf("last frame lives %d, %d: want one fighter KO'd", last.P[0].Life, last.P[1].Life)
	}
}

func TestRunEngine_Errors(t *testing.T) {
	m := fixtureMatch(t)
	m.P1 = "chars/nobody/nobody.def"
	if _, err := RunEngine(m, referenceDir); err == nil || !strings.Contains(err.Error(), "nobody.def") {
		t.Errorf("error = %v, want one naming the missing character", err)
	}
	m = fixtureMatch(t)
	m.LeftBound, m.RightBound = 5, 5
	if _, err := RunEngine(m, referenceDir); err == nil {
		t.Error("an empty stage must fail")
	}
}

func TestFighterOf_UsesIkemenConventions(t *testing.T) {
	var ctx evaluator.Context
	ctx.StateNo, ctx.Anim, ctx.Health, ctx.Power, ctx.Ctrl = 40, 41, 900, 250, true
	ctx.MoveType, ctx.StateType = 'A', 'A'
	ctx.Facing = match.FacingLeft
	ctx.Position = match.Position{X: 12.5, Y: 30}
	ctx.Velocity = match.Velocity{X: -2, Y: 4}

	got := FighterOf(ctx)

	want := Fighter{StateNo: 40, Anim: 41, X: 12.5, Y: -30, VelX: 2, VelY: -4, Life: 900, Power: 250, Ctrl: true, MoveType: "A", StateType: "A"}
	if got != want {
		t.Fatalf("FighterOf = %+v, want %+v", got, want)
	}
}

func TestFighterOf_UnsetTypesAreEmpty(t *testing.T) {
	got := FighterOf(evaluator.Context{})

	if got.MoveType != "" || got.StateType != "" {
		t.Fatalf("move type %q, state type %q, want both empty", got.MoveType, got.StateType)
	}
}

func TestRunEngine_SimulGivesFourFightersAtTheirStartsAndOnePunchHitsBothEnemies(t *testing.T) {
	m := committedMatch(t, "kfm-simul")
	got, err := RunEngine(m, referenceDir)
	if err != nil {
		t.Fatalf("RunEngine: %v", err)
	}
	if len(got) != len(m.Script) {
		t.Fatalf("got %d frames, want %d", len(got), len(m.Script))
	}
	first := got[0].P
	if len(first) != 4 {
		t.Fatalf("frame 1 has %d fighters, want 4", len(first))
	}
	for player, want := range []float64{-70, 70, -95, 95} {
		if first[player].X != want {
			t.Errorf("P%d starts at x %v, want %v", player+1, first[player].X, want)
		}
	}
	// P1's punch (script frame 235) hits both enemies at once, in the
	// recorded Ikemen GO trace as here (P2 and P4 at 974 from tick 241, one tick
	// before the engine); nobody hits a teammate: P3 stays at full life.
	after := got[250].P
	if after[1].Life != 974 || after[3].Life != 974 || after[0].Life != 1000 || after[2].Life != 1000 {
		t.Errorf("lives at tick 251 = %d %d %d %d, want 1000 974 1000 974", after[0].Life, after[1].Life, after[2].Life, after[3].Life)
	}
}

// In the recorded Tag trace the partners leave at the fight start and wait at
// x -480 and 480 (tag.zss:178) in StateTagWaitingOutside, from tick 254.
func TestRunEngine_TagPartnersWaitOutsideTheScreen(t *testing.T) {
	got, err := RunEngine(committedMatch(t, "kfm_zss-tag"), referenceDir)
	if err != nil {
		t.Fatalf("RunEngine: %v", err)
	}
	waiting := got[259].P
	if waiting[2].StateNo != 6565611 || waiting[3].StateNo != 6565611 || waiting[2].X != -480 || waiting[3].X != 480 {
		t.Errorf("P3 %d at %v, P4 %d at %v, want state 6565611 at -480 and 480", waiting[2].StateNo, waiting[2].X, waiting[3].StateNo, waiting[3].X)
	}
	if waiting[0].StateNo == 6565611 || waiting[1].StateNo == 6565611 {
		t.Errorf("the leaders are outside too: P1 %d, P2 %d", waiting[0].StateNo, waiting[1].StateNo)
	}
}

func TestRunEngine_TeamMatchWithAMissingPartnerFails(t *testing.T) {
	m := committedMatch(t, "kfm-simul")
	m.P4 = "chars/absent/absent.def"
	_, err := RunEngine(m, referenceDir)
	if err == nil || !strings.Contains(err.Error(), "absent.def") {
		t.Errorf("error = %v, want one naming absent.def", err)
	}
}

// The dump's animElemNo(0) is the trigger AnimElemNo(-1) (script.go:8059-8060),
// which names the element the animation was in one tick earlier
// (Animation.AnimElemNo, anim.go:636-651): undefined on the animation's first
// tick (char.go:5567), the element before on the first tick of an element, and
// the last element on the first tick of the loop. Two elements of 3 ticks,
// read at each tick since the animation began: 0, then 1 for ticks 1 to 3,
// 2 for ticks 4 to 6 (the 7th being the loop's first), and 1 again.
func TestFighterOf_AnimElemIsTheElementOfTheTickBefore(t *testing.T) {
	anim := air.Animation{Number: 1, Frames: []air.Frame{{Time: 3}, {Time: 3}}}
	want := []int{0, 1, 1, 1, 2, 2, 2, 1}
	for elapsed, w := range want {
		ctx := evaluator.Context{Anim: 1, AnimElapsed: elapsed, Anims: map[int]air.Animation{1: anim}}
		if got := FighterOf(ctx).AnimElem; got != w {
			t.Errorf("AnimElapsed %d: AnimElem = %d, want %d", elapsed, got, w)
		}
	}
}

// The real program the traces are recorded on has Ikemen GO's stock fightfx.air,
// whose actions are the only F animations an Explod can make (commitExplod,
// char.go:7385-7394): 60 is a hit dust of it, 701 is not there.
func TestLoadProgram_KnowsTheAnimationsOfIkemenGOsStockFightFx(t *testing.T) {
	kfm, err := loadPlayer(Match{}, "chars/kfm/kfm.def", referenceDir, engine.LoadFighterProgram)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		anim int
		want bool
	}{{60, true}, {100, true}, {130, true}, {701, false}, {13, false}} {
		if got := kfm.program.CommonAnims[tc.anim]; got != tc.want {
			t.Errorf("F%d made = %v, want %v", tc.anim, got, tc.want)
		}
	}
}

// A match of two rounds goes on with the next round when the first is over: its
// frames come back to the intro (RoundState 0) at full life, and the winner
// keeps the power it had (Ikemen GO resets power in round 1 only,
// system.go:4425-4435), the loser the power it had too.
func TestRunEngine_ASecondRoundKeepsThePowerAndStartsTheIntroAgain(t *testing.T) {
	ref := copyReferenceWithLife(t, "1")
	m := committedMatch(t, "kfm-mirror")
	m.Timings.OverWaitTime, m.Timings.OverWinTime, m.Timings.OverTime = 5, 5, 5
	m.Rounds = 2
	got, err := RunEngine(m, ref)
	if err != nil {
		t.Fatal(err)
	}
	end := -1
	for i, f := range got {
		if i > 0 && f.RoundState == 0 && got[i-1].RoundState != 0 {
			end = i
			break
		}
	}
	if end < 0 {
		t.Fatal("the frames never come back to the intro")
	}
	before, after := got[end-1], got[end]
	if before.P[0].Power == 0 && before.P[1].Power == 0 {
		t.Fatalf("no fighter had power at the end of round 1 (frame %d): the test pins nothing", end)
	}
	for side := range before.P {
		if after.P[side].Power != before.P[side].Power {
			t.Errorf("side %d: power %d in round 2, want the %d it had at the end of round 1", side, after.P[side].Power, before.P[side].Power)
		}
		if after.P[side].Life != 1 {
			t.Errorf("side %d: life %d at the start of round 2, want 1 (the character's own)", side, after.P[side].Life)
		}
	}
}

func TestRunEngine_LifeOverridesApplyToRound1Only(t *testing.T) {
	m := committedMatch(t, "kfm-mirror")
	m.P2Life = 77
	got, err := RunEngine(m, referenceDir)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].P[0].Life != 1000 || got[0].P[1].Life != 77 {
		t.Errorf("lives %d and %d in round 1, want 1000 and 77", got[0].P[0].Life, got[0].P[1].Life)
	}
}
