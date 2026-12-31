//go:build comparereadings

package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// This comparison goes away with backlog item 146.

// readingMatch is two players on the field, the first with a helper of serial 5 in StateNo 9 whose
// copy in its Context.Helpers says 4.
func readingMatch(t *testing.T) *[match.MaxPlayers]FighterRuntime {
	t.Helper()
	var runtimes [match.MaxPlayers]FighterRuntime
	for slot := range 2 {
		runtimes[slot].hooks = &turnHooks{slot: slot}
		runtimes[slot].Context.Team.Slot = slot
		runtimes[slot].Context.StateNo = 1
	}
	helper := Helper{Serial: 5}
	helper.Context.IsHelper, helper.Context.HelperSerial, helper.Context.StateNo = true, 5, 9
	helper.Context.Team.Slot = 0
	runtimes[0].Helpers = []Helper{helper}
	runtimes[0].Context.Helpers = []evaluator.Opponent{{Valid: true, IsHelper: true, HelperSerial: 5, FighterState: match.FighterState{StateNo: 4}}}
	noteTick(&runtimes, &[match.MaxPlayers]match.Position{})
	t.Cleanup(func() { noteTurnEnd(runtimes[0].hooks) })
	return &runtimes
}

func stateNoOf(t *testing.T, slot, serial int) int {
	t.Helper()
	o, ok := realOpponent(slot, serial)
	if !ok {
		t.Fatalf("fighter %d/%d: no real fighter", slot, serial)
	}
	return o.StateNo
}

func TestRealOpponent_TheFighterOfTheTurn_IsReadInItsRuntime(t *testing.T) {
	runtimes := readingMatch(t)
	noteTurnStart(runtimes[0].hooks, 0, 0)
	runtimes[0].Context.StateNo = 2
	if got := stateNoOf(t, 0, 0); got != 2 {
		t.Errorf("in the turn, StateNo = %d, want the runtime's 2", got)
	}
	noteTurnEnd(runtimes[0].hooks)
	runtimes[0].Context.StateNo = 3
	if got := stateNoOf(t, 0, 0); got != 3 {
		t.Errorf("after the turn, StateNo = %d, want the runtime's 3", got)
	}
}

func TestRealOpponent_AHelperMadeInTheTurn_IsFoundBeforeTheBatchIsTaken(t *testing.T) {
	runtimes := readingMatch(t)
	made := Helper{Serial: 6}
	made.Context.IsHelper, made.Context.HelperSerial, made.Context.StateNo = true, 6, 8
	hooks := runtimes[0].hooks
	hooks.started = true
	hooks.b.helpers = []Helper{made}
	noteTurnStart(hooks, 0, 0)
	if got := stateNoOf(t, 0, 6); got != 8 {
		t.Errorf("helper 6 of the batch, StateNo = %d, want 8", got)
	}
	o, _ := realOpponent(0, 0)
	if len(o.Helpers) != 2 || o.Helpers[1].HelperSerial != 6 {
		t.Errorf("the player's helpers = %d, want its own and the one made", len(o.Helpers))
	}
}

func TestRealOpponent_ATargetChangedInTheTurn_IsReadAsTheTurnLeftIt(t *testing.T) {
	runtimes := readingMatch(t)
	hooks := runtimes[0].hooks
	lent := lentTarget{ref: evaluator.TargetRef{Slot: 1}, changed: true}
	lent.ctx.Team.Slot, lent.ctx.StateNo = 1, 5110
	hooks.targets = []lentTarget{lent}
	noteTurnStart(hooks, 0, 0)
	if got := stateNoOf(t, 1, 0); got != 5110 {
		t.Errorf("target changed, StateNo = %d, want 5110", got)
	}
	hooks.targets[0].changed = false
	if got := stateNoOf(t, 1, 0); got != 1 {
		t.Errorf("target not changed, StateNo = %d, want the runtime's 1", got)
	}
}

func TestRealOpponent_TheHelpersOfAPlayer_AreTheHelpersAsTheyStand(t *testing.T) {
	readingMatch(t)
	o, ok := realOpponent(0, 0)
	if !ok || len(o.Helpers) != 1 || o.Helpers[0].StateNo != 9 {
		t.Errorf("helpers of player 0 = %+v, want one in StateNo 9, not the copy's 4", o.Helpers)
	}
	helper, _ := realOpponent(0, 5)
	if helper.RootSnap == nil || helper.RootSnap.StateNo != 1 || !helper.RootIsOwner {
		t.Errorf("root of helper 5 = %+v, want the player as it stands, owner", helper.RootSnap)
	}
}

func TestRealOpponent_AHelperNeverMadeAndASlotWithNoPlayer_AreNotFound(t *testing.T) {
	readingMatch(t)
	if _, ok := realOpponent(0, 7); ok {
		t.Error("helper 7 was never made and is found")
	}
	if _, ok := realOpponent(2, 0); ok {
		t.Error("a slot without a player is found")
	}
}

func TestReadingMoment_SaysWhoseTurnItIsAndWhoHasActed(t *testing.T) {
	runtimes := readingMatch(t)
	reader := &runtimes[0].Context
	read := &evaluator.Opponent{Valid: true, Team: evaluator.TeamInfo{Slot: 1}}
	if got, want := readingMoment(reader, read, evaluator.ReadsTarget), "outside a turn, read yet to act"; got != want {
		t.Errorf("moment = %q, want %q", got, want)
	}
	noteTurnStart(runtimes[0].hooks, 0, 0)
	if got, want := readingMoment(reader, read, evaluator.ReadsTarget), "turn of the reader, read yet to act"; got != want {
		t.Errorf("moment = %q, want %q", got, want)
	}
	noteTurnEnd(runtimes[0].hooks)
	noteTurnEnd(runtimes[1].hooks)
	if got, want := readingMoment(reader, read, evaluator.ReadsTarget), "outside a turn, read has acted"; got != want {
		t.Errorf("moment = %q, want %q", got, want)
	}
	noteTurnStart(runtimes[0].hooks, 0, 0)
	if got, want := readingMoment(reader, read, evaluator.ReadsTarget), "turn of the reader, read has acted"; got != want {
		t.Errorf("moment = %q, want %q", got, want)
	}
	for reads, want := range map[evaluator.Read]string{
		evaluator.ReadsItself:  "turn of the reader, itself",
		evaluator.ReadsNone:    "turn of the reader, no such fighter",
		evaluator.ReadsSeveral: "turn of the reader, several fighters",
	} {
		if got := readingMoment(reader, nil, reads); got != want {
			t.Errorf("reads %v: moment = %q, want %q", reads, got, want)
		}
	}
}

func TestReadingMoment_ATurnRunForAnotherAtTheEndOfItsTurn_IsNotAnActing(t *testing.T) {
	readingMatch(t)
	reader := &evaluator.Context{}
	read := &evaluator.Opponent{Valid: true, Team: evaluator.TeamInfo{Slot: 1}}
	named := &turnHooks{slot: 1}
	noteTurnStart(named, 1, 0)
	noteTurnEnd(named)
	if got, want := readingMoment(reader, read, evaluator.ReadsTarget), "outside a turn, read yet to act"; got != want {
		t.Errorf("moment = %q, want %q: the controller run in its place is not its turn", got, want)
	}
}

// A fighter that has not acted is the one the others read: its basic action and its flags are already made on it, so
// that the copy and the fighter read alike (actionPrepare, v1.0.0, char.go:11717-11870).
func TestReadings_AFighterThatHasNotActed_IsReadAsItIs(t *testing.T) {
	m := preparedMatch(t, true, "P2StateNo", "enemynear, StateNo", "P2, PrevStateNo", "P2, Time", "enemynear, IsAsserted(nojump)", "P2, Vel X")
	evaluator.ResetReadings()
	for tick := 1; tick <= 3; tick++ {
		tickTeams(t, m, tick, holdsForward)
	}
	for _, g := range evaluator.ReadingGroups() {
		t.Errorf("%d readings of %s through %q differ, %s: copy %v, fighter %v (%v)", g.Count, g.Trigger, g.Redirection, g.Moment, g.Copy, g.Direct, g.Fields)
	}
}

// A variable written in another fighter is in the fighter itself, not only in the copy of the writer, as it is read in the
// same turn: the one a player writes in its enemy, and the one a helper writes in its root.
func TestReadings_AVariableWrittenInAnotherFighter_IsReadAsItIsInTheSameTurn(t *testing.T) {
	m := lifeless(t, "")
	m.State.Fighters[1].Health = 1000
	spawn := ctrlWith("Helper", "!NumHelper(5)", map[string]string{"id": "5", "stateno": "1000", "pos": "0, 0"})
	m.Programs[0] = hurtProgramWith(spawn,
		recordVar("0", "enemynear, var(11) := 7"), recordVar("1", "enemynear, var(11)"), recordVar("2", "P2, Var(11)"))
	m.Programs[0].States[1000] = standing(1000,
		ctrlWith("RootVarSet", "1", map[string]string{"var(9)": "3"}),
		recordVar("0", "root, var(9)"), recordVar("1", "parent, var(9)"))
	evaluator.ResetReadings()
	for tick := 1; tick <= 3; tick++ {
		tickTeams(t, m, tick, noInput)
	}
	if len(m.Runtimes[0].Helpers) != 1 {
		t.Fatalf("helpers = %d, want 1", len(m.Runtimes[0].Helpers))
	}
	for _, g := range evaluator.ReadingGroups() {
		t.Errorf("%d readings of %s through %q differ, %s: copy %v, fighter %v (%v)", g.Count, g.Trigger, g.Redirection, g.Moment, g.Copy, g.Direct, g.Fields)
	}
}

// A projectile a helper throws is counted in its root as the controller runs: what the helper reads of the root and of
// its parent, and what a helper that acts after it reads, is the root as it stands.
func TestReadings_AProjectileAHelperThrows_IsCountedInItsRootAsItIsRead(t *testing.T) {
	throwing := ctrlWith("Projectile", "Time = 0", map[string]string{"projid": "7", "projanim": "100", "velocity": "1, 0"})
	reads := []cns.Controller{recordVar("0", "root, NumProj"), recordVar("1", "root, NumProjID(7)"), recordVar("2", "parent, NumProj")}
	m := lifeless(t, "")
	m.Programs[0] = hurtProgramWith(
		ctrlWith("Helper", "!NumHelper(5)", map[string]string{"id": "5", "stateno": "1000", "pos": "0, 0"}),
		ctrlWith("Helper", "!NumHelper(6)", map[string]string{"id": "6", "stateno": "1100", "pos": "0, 0"}))
	m.Programs[0].States[1000] = standing(1000, append([]cns.Controller{throwing}, reads...)...)
	m.Programs[0].States[1100] = standing(1100, reads...)
	evaluator.ResetReadings()
	for tick := 1; tick <= 3; tick++ {
		tickTeams(t, m, tick, noInput)
	}
	if got := varsOf(m, 0, 1); len(m.Runtimes[0].Helpers) != 2 || m.Runtimes[0].Helpers[1].Context.Vars[1] != 1 {
		t.Fatalf("helpers = %d, the second reads root,NumProjID(7) %d, want 2 and 1 (%v)", len(m.Runtimes[0].Helpers), m.Runtimes[0].Helpers[1].Context.Vars[1], got)
	}
	for _, g := range evaluator.ReadingGroups() {
		t.Errorf("%d readings of %s through %q differ, %s: copy %v, fighter %v (%v)", g.Count, g.Trigger, g.Redirection, g.Moment, g.Copy, g.Direct, g.Fields)
	}
}
