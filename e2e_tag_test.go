package engine

import (
	"path/filepath"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// loadTagReferenceProgram is loadReferenceProgram for a Tag fighter: the
// program also holds Ikemen GO's data/tag.zss, data/common.cmd and
// data/common.const (testdata/reference stands for data/).
func loadTagReferenceProgram(t *testing.T, defPath string) FighterProgram {
	t.Helper()
	path := filepath.Join(referenceDir, defPath)
	prog, missing, err := LoadTagFighterProgram(loadChar(t, path), path, referenceDir)
	if err != nil {
		t.Fatalf("LoadTagFighterProgram(%s): %v", defPath, err)
	}
	if len(missing) != 0 {
		t.Fatalf("LoadTagFighterProgram(%s): files not found: %v", defPath, missing)
	}
	return prog
}

// Ikemen GO's native Tag states (data/common.const:216-220).
const (
	stateTagEnteringScreen  = 6565600
	stateTagLeavingScreen   = 6565610
	stateTagWaitingOutside  = 6565611
	tagShiftFwdButton       = "w" // common.cmd:23-30: TagShiftFwd is the button w
	tagTestScreenHalfWidth  = 160
	tagTestRoundTimerFrames = 99 * 60
)

// tagE2E is a 2v2 Tag round of kfm_zss (P1 and P3 against P2 and P4), played
// through TeamRunner with the screen from -160 to 160.
type tagE2E struct {
	t    *testing.T
	r    *TeamRunner
	cfg  TickConfig
	tick int
}

func newTagE2E(t *testing.T) *tagE2E {
	t.Helper()
	return newTagE2EOf(t, kfmZssDef)
}

// newTagE2EOf is newTagE2E for the character of the given .def.
func newTagE2EOf(t *testing.T, defPath string) *tagE2E {
	t.Helper()
	prog := loadTagReferenceProgram(t, defPath)
	member := func(x float64, facing match.Facing) TeamMember {
		return TeamMember{Program: prog, Start: match.FighterState{Position: match.Position{X: x}, Facing: facing, Health: 1000}}
	}
	tag := match.Team{Mode: match.TeamTag, Size: 2}
	sides := [2]TeamSetup{
		{Team: tag, Members: []TeamMember{member(-70, match.FacingRight), member(-110, match.FacingRight)}},
		{Team: tag, Members: []TeamMember{member(70, match.FacingLeft), member(110, match.FacingLeft)}},
	}
	// The tests are about the tag, not about the round-start dialogue kfm_zss plays
	// (item 097): the motif's is off.
	timings := round.DefaultTimings
	timings.Dialogue = &round.DialogueInfo{Disabled: true}
	r, err := NewTeamRunner(sides, match.DefaultTeamOptions(), tagTestRoundTimerFrames, timings, 1)
	if err != nil {
		t.Fatal(err)
	}
	cfg := TickConfig{Bounds: testBounds(), Screen: [2]float64{-tagTestScreenHalfWidth, tagTestScreenHalfWidth}, ComboWindow: 60}
	return &tagE2E{t: t, r: r, cfg: cfg}
}

// step plays one tick with the button of slot 0's input given (empty for none).
func (e *tagE2E) step(button string) {
	e.t.Helper()
	var in [match.MaxPlayers]input.TickInput
	if button != "" {
		in[0] = input.TickInput{Buttons: map[string]bool{button: true}}
	}
	if err := e.r.Step(in, e.cfg); err != nil {
		e.t.Fatalf("tick %d: %v", e.tick, err)
	}
	e.tick++
}

func (e *tagE2E) until(limit int, what string, done func() bool) {
	e.t.Helper()
	for i := 0; !done(); i++ {
		if i > limit {
			e.t.Fatalf("%s not reached after %d ticks (tick %d)", what, limit, e.tick)
		}
		e.step("")
	}
}

func (e *tagE2E) fighter(slot int) match.FighterState { return e.r.Match.State.Fighters[slot] }

// At the start of the fight the non-leaders tag out by tag.zss (-2, the
// partners branch, tag.zss:313-322), leave the screen by StateTagLeavingScreen
// and wait outside; the leaders fight, with control.
//
// Expected values, from tag.zss and kfm_zss: the leaving state sets
// velSet x = min(max(velocity.run.fwd.x 4.6, 5), const240p(TagInVelX 12.5)) = 5
// (tag.zss:152) away from the centre, so the P3 starting at -110 is at -115 on
// the first tick it is in the state; it goes to StateTagWaitingOutside once
// backEdgeDist < -160 (tag.zss:154-156), i.e. past x = -320 for a fighter
// facing right on a screen from -160, and there posSet x = -480 * facing
// (tag.zss:178), so P3 stands at -480 and P4, facing left, at +480.
func TestE2E_Tag2v2_NonLeadersTagOutAtTheFightStartAndWaitOutsideTheScreen(t *testing.T) {
	e := newTagE2E(t)
	e.until(1000, "P3 leaving the screen", func() bool { return e.fighter(2).StateNo == stateTagLeavingScreen })
	if got := e.fighter(2).Position.X; got != -115 {
		t.Errorf("P3 X on its first tick leaving = %v, want -115 (-110 and 5 a tick)", got)
	}
	if !e.r.Match.State.IsStandby(2) || !e.r.Match.State.IsStandby(3) || e.r.Match.State.IsStandby(0) || e.r.Match.State.IsStandby(1) {
		t.Errorf("Standby = %04b, want P3 and P4 only (bytecode.go:5961-5967)", e.r.Match.State.Standby)
	}
	e.until(400, "P3 waiting outside", func() bool { return e.fighter(2).StateNo == stateTagWaitingOutside })
	e.step("")
	if x2, x4 := e.fighter(2).Position.X, e.fighter(3).Position.X; x2 != -480 || x4 != 480 {
		t.Errorf("waiting X of P3, P4 = %v, %v, want -480, 480 (tag.zss:178)", x2, x4)
	}
	for slot, ctrl := range map[int]bool{0: true, 1: true, 2: false, 3: false} {
		if got := e.r.Match.Runtimes[slot].Context.Ctrl; got != ctrl {
			t.Errorf("slot %d Ctrl = %v, want %v", slot, got, ctrl)
		}
	}
	e.r.Match.Link()
	if got, want := e.r.Match.Runtimes[0].Context.P2.Position, e.fighter(1).Position; got != want {
		t.Errorf("P1's P2 at %v, want P2's %v: the waiting enemy is nobody's enemy", got, want)
	}
}

// The leader, with control, takes the TagShiftFwd command (the button w of
// common.cmd) and tags out (tag.zss:271-309): the partner in waiting is
// tagged in to StateTagEnteringScreen and, at its first tick, becomes the
// leader (tagIn{leader: playerNo}, tag.zss:95).
//
// Expected values: the entering state moves the partner to
// posAdd x = -backEdgeDist - const240p(90): from -480 on a screen from -160,
// backEdgeDist is -320, so it adds 320 - 90 = 230 and the partner is at -250;
// then velSet x = min(12.5, |-250 - (-70)| / TagInTime 20) = 9 moves it to
// -241 the same tick (tag.zss:84-100); it keeps 9 a tick and
// reaches the leader's x = -70 after TagInTime = 20 ticks, where it goes to
// the stand state with control (tag.zss:110-113). The old leader leaves
// the screen by StateTagLeavingScreen, at 5 a tick (tag.zss:322).
func TestE2E_Tag2v2_ShiftCommandBringsThePartnerInAndTheLeaderOut(t *testing.T) {
	e := newTagE2E(t)
	e.until(1000, "P3 waiting outside", func() bool { return e.fighter(2).StateNo == stateTagWaitingOutside })
	for i := 0; i < 30; i++ {
		e.step("")
	}
	e.step(tagShiftFwdButton)
	st := e.r.Match.State
	if !st.IsStandby(0) || st.IsStandby(2) {
		t.Fatalf("Standby = %04b, want P1 out and P3 in on the tick of the command", st.Standby)
	}
	if got := e.fighter(2); got.StateNo != stateTagEnteringScreen || got.Position.X != -241 {
		t.Errorf("P3 state %d at X %v, want %d at -241", got.StateNo, got.Position.X, stateTagEnteringScreen)
	}
	if e.r.Match.Runtimes[2].Context.Ctrl {
		t.Error("P3 has control while entering, want none (tag.zss state header ctrl: 0)")
	}
	if st.Leader[0] != 1 || st.MemberNo[2] != 0 || st.MemberNo[0] != 1 {
		t.Errorf("leader member %d, MemberNo of P1, P3 = %d, %d, want 1, 1, 0 (changeTagLeader, char.go:6517-6582)", st.Leader[0], st.MemberNo[0], st.MemberNo[2])
	}
	e.step("")
	e.r.Match.Link()
	leader, err := evaluator.Evaluate("TeamLeader", e.r.Match.Runtimes[1].Context)
	if err != nil || leader.Int() != 2 {
		t.Errorf("TeamLeader read by P2 = %v, %v, want 2: its own side's leader is unchanged", leader, err)
	}
	own, err := evaluator.Evaluate("TeamLeader", e.r.Match.Runtimes[0].Context)
	if err != nil || own.Int() != 3 {
		t.Errorf("TeamLeader read by P1 = %v, %v, want 3, P3's player number", own, err)
	}
	p2, err := evaluator.Evaluate("P2,PlayerNo", e.r.Match.Runtimes[1].Context)
	if err != nil || p2.Int() != 3 {
		t.Errorf("P2's P2 is player %v, %v, want 3: P1 is on standby", p2, err)
	}
	for i := 0; i < 19; i++ {
		e.step("")
	}
	if got := e.fighter(2); got.StateNo != 0 || got.Position.X != -70 || !e.r.Match.Runtimes[2].Context.Ctrl {
		t.Errorf("P3 state %d X %v ctrl %v after 20 ticks, want the stand state at -70 with control", got.StateNo, got.Position.X, e.r.Match.Runtimes[2].Context.Ctrl)
	}
	e.until(400, "P1 waiting outside", func() bool { return e.fighter(0).StateNo == stateTagWaitingOutside })
	e.step("")
	if got := e.fighter(0).Position.X; got != -480 || !e.r.Match.State.IsStandby(0) {
		t.Errorf("P1 at X %v standby %v, want waiting at -480 on standby", got, e.r.Match.State.IsStandby(0))
	}
}

// kfm is a .cns character: its own Statedef -1 (in kfm.cmd) and -3 stand in
// the state table beside tag.zss's -4 and -2, which Ikemen GO appends to the
// character's negative states (compiler.go:8034-8049), so kfm tags like
// kfm_zss does: the partner leaves the screen at the start, comes in with the
// TagShiftFwd command and the leader goes out.
func TestE2E_Tag2v2WithACnsCharacter_TagsThroughTagZss(t *testing.T) {
	e := newTagE2EOf(t, kfmCnsDef)
	e.until(1000, "P3 waiting outside", func() bool { return e.fighter(2).StateNo == stateTagWaitingOutside })
	if !e.r.Match.State.IsStandby(2) || !e.r.Match.State.IsStandby(3) || e.r.Match.State.IsStandby(0) {
		t.Errorf("Standby = %04b, want P3 and P4 only", e.r.Match.State.Standby)
	}
	for i := 0; i < 30; i++ {
		e.step("")
	}
	e.step(tagShiftFwdButton)
	st := e.r.Match.State
	if !st.IsStandby(0) || st.IsStandby(2) || st.Leader[0] != 1 {
		t.Errorf("Standby = %04b leader member %d, want P1 out, P3 in and leading", st.Standby, st.Leader[0])
	}
	if got := e.fighter(2).StateNo; got != stateTagEnteringScreen {
		t.Errorf("P3 state = %d, want %d", got, stateTagEnteringScreen)
	}
	e.until(400, "P1 waiting outside", func() bool { return e.fighter(0).StateNo == stateTagWaitingOutside })
}
