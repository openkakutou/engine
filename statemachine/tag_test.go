package statemachine

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// tagContext is the fighter of slot 0 in a 2v2 Tag match; every slot holds a
// player, so playerID ids are 56 (slot 0), 57 (slot 2), 58 (slot 1), 59
// (slot 3) (initPlayerID, system.go:2235-2262).
func tagContext() evaluator.Context {
	players := make([]*evaluator.Context, match.MaxPlayers)
	for slot := 0; slot < 4; slot++ {
		players[slot] = &evaluator.Context{FighterState: match.FighterState{Side: match.SideOfSlot(slot)}, Team: evaluator.TeamInfo{Slot: slot}}
	}
	for _, player := range players[:4] {
		player.Players = players
	}
	return evaluator.Context{
		FighterState: match.FighterState{StateNo: 200},
		Team:         evaluator.TeamInfo{Slot: 0, Mode: match.TeamTag, Size: 2},
		Players:      players,
		Ctrl:         true,
	}
}

// teamCall is one step a Tag controller asked of the team, and the fighter it was asked on.
type teamCall struct {
	slot, serial int
	step         evaluator.TeamStep
}

// runTag runs one controller on tagContext, with the steps it asks of the team recorded and the given partner (slot 2) found
// for a TeamPartner, and gives the context, the steps in the order they were asked and the partner.
func runTag(t *testing.T, typ string, params map[string]string) (evaluator.Context, []teamCall, *evaluator.Context) {
	t.Helper()
	return runTagOn(t, nil, typ, params)
}

// runTagOn is runTag on a tagContext that prepare has changed.
func runTagOn(t *testing.T, prepare func(*evaluator.Context), typ string, params map[string]string) (evaluator.Context, []teamCall, *evaluator.Context) {
	t.Helper()
	ctx := tagContext()
	if prepare != nil {
		prepare(&ctx)
	}
	partner := ctx.Players[2]
	var calls []teamCall
	ctx.ActOnTeam = func(runner, on *evaluator.Context, step evaluator.TeamStep) *evaluator.Context {
		calls = append(calls, teamCall{slot: on.SelfSlot(), serial: on.HelperSerial, step: step})
		if step.Kind == evaluator.TeamPartner {
			return partner
		}
		return nil
	}
	if _, err := ApplyController(cns.Controller{Type: typ, Parameters: params}, &ctx, func(int) bool { return true }); err != nil {
		t.Fatalf("%s: %v", typ, err)
	}
	return ctx, calls, partner
}

func standby(slot, value int) teamCall {
	return teamCall{slot: slot, step: evaluator.TeamStep{Kind: evaluator.TeamStandby, Value: value}}
}

func wantCalls(t *testing.T, got, want []teamCall, why string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("steps %+v, want %+v (%s)", got, want, why)
	}
}

func TestTagOut_NoParameter_PutsItselfOnStandby(t *testing.T) {
	_, calls, _ := runTag(t, "TagOut", nil)
	wantCalls(t, calls, []teamCall{standby(0, 1)}, "bytecode.go:5413-5418: self defaults to 1")
}

func TestTagIn_NoParameter_BringsItselfIn(t *testing.T) {
	_, calls, _ := runTag(t, "TagIn", nil)
	wantCalls(t, calls, []teamCall{standby(0, 0)}, "bytecode.go:5334-5336")
}

func TestTagIn_SelfZero_LeavesStandbyAlone(t *testing.T) {
	_, calls, _ := runTag(t, "TagIn", map[string]string{"self": "0"})
	wantCalls(t, calls, nil, "an explicit self = 0 keeps the flag (bytecode.go:5306-5307, 5334)")
}

func TestTagIn_StateNoOnSelf_ChangesItsStateAtOnceAndBringsItIn(t *testing.T) {
	ctx, calls, _ := runTag(t, "TagIn", map[string]string{"stateno": "6565611"})
	if ctx.StateNo != 6565611 || ctx.PrevStateNo != 200 || ctx.Time != 0 || !ctx.StateChanged {
		t.Errorf("state %d (prev %d, time %d, changed %v), want 6565611 from 200 entered (bytecode.go:5289-5293)", ctx.StateNo, ctx.PrevStateNo, ctx.Time, ctx.StateChanged)
	}
	wantCalls(t, calls, []teamCall{standby(0, 0)}, "stateno implies self")
}

func TestTagIn_StateNoAndRedirectID_SendsThatFighterToTheStateAtOnce(t *testing.T) {
	ctx, calls, _ := runTagOn(t, func(ctx *evaluator.Context) { ctx.Players[2].Ctrl = true }, "TagIn", map[string]string{"stateno": "6565600", "redirectid": "57"})
	if ctx.StateNo != 200 {
		t.Errorf("own state = %d, want 200: the state is the redirected fighter's", ctx.StateNo)
	}
	if got := ctx.Players[2].StateNo; got != 6565600 || !ctx.Players[2].StateEntryPending || !ctx.Players[2].Ctrl {
		t.Errorf("the fighter named is in state %d (entry pending %v, control %v), want 6565600 pending with its control", got, ctx.Players[2].StateEntryPending, ctx.Players[2].Ctrl)
	}
	wantCalls(t, calls, []teamCall{standby(2, 0)}, "the standby of the fighter named, after its state")
}

func TestTagIn_InvalidRedirectID_WarnsAndDoesNothing(t *testing.T) {
	ctx, calls, _ := runTag(t, "TagIn", map[string]string{"redirectid": "999", "stateno": "5"})
	if len(calls) != 0 || ctx.StateNo != 200 {
		t.Errorf("steps %+v or state changed to %d, want nothing (bytecode.go:4858-4874)", calls, ctx.StateNo)
	}
	if len(ctx.Warnings) != 1 || !strings.Contains(ctx.Warnings[0], "invalid RedirectID for TagIn: 999") {
		t.Errorf("warnings = %v, want Ikemen GO's \"invalid RedirectID for TagIn: 999\"", ctx.Warnings)
	}
}

func TestTagIn_NegativeStateNo_StopsReadingTheOtherParametersButStillBringsItIn(t *testing.T) {
	ctx, calls, _ := runTag(t, "TagIn", map[string]string{"stateno": "-1", "memberno": "2", "leader": "3"})
	if ctx.StateNo != 200 {
		t.Errorf("state %d, want no state change (bytecode.go:5291-5293 returns false)", ctx.StateNo)
	}
	wantCalls(t, calls, []teamCall{standby(0, 0)}, "memberno and leader unread; with no self or partner given the default self applies afterwards (bytecode.go:5329-5331)")
}

func TestTagIn_CtrlOnSelf_SetsControlAndImpliesSelf(t *testing.T) {
	for _, c := range []struct {
		value string
		want  bool
	}{{"1", true}, {"0", false}} {
		ctx := tagContext()
		ctx.Ctrl = !c.want
		if _, err := ApplyController(cns.Controller{Type: "TagIn", Parameters: map[string]string{"ctrl": c.value}}, &ctx, func(int) bool { return true }); err != nil {
			t.Fatal(err)
		}
		if ctx.Ctrl != c.want {
			t.Errorf("ctrl = %s: Ctrl %v, want %v", c.value, ctx.Ctrl, c.want)
		}
	}
	_, calls, _ := runTag(t, "TagIn", map[string]string{"ctrl": "1"})
	wantCalls(t, calls, []teamCall{standby(0, 0)}, "ctrl implies self")
}

func TestTagIn_CtrlOnAnother_SetsItsControlAtOnce(t *testing.T) {
	ctx, _, _ := runTag(t, "TagIn", map[string]string{"ctrl": "0", "redirectid": "57"})
	if !ctx.Ctrl {
		t.Error("the control of the running fighter changed, want the one named")
	}
	if ctx.Players[2].Ctrl {
		t.Error("the fighter named has control, want it taken at once (crun.setCtrl, bytecode.go:5316-5317)")
	}
}

func TestTagIn_PartnerWithStateAndCtrl_TargetsThePartnerAndLeavesItselfAlone(t *testing.T) {
	_, calls, partner := runTag(t, "TagIn", map[string]string{"partner": "0", "partnerstateno": "5", "partnerctrl": "1"})
	wantCalls(t, calls, []teamCall{
		{step: evaluator.TeamStep{Kind: evaluator.TeamPartner, Value: 0}},
		standby(2, 0),
	}, "the partner comes in, its own standby untouched (bytecode.go:5331-5336, 5339-5352)")
	if partner.StateNo != 5 || !partner.Ctrl {
		t.Errorf("the partner is in state %d with control %v, want 5 and partnerctrl = 1 given at once", partner.StateNo, partner.Ctrl)
	}
}

func TestTagIn_NegativePartner_IsIgnoredAndDefaultsToSelf(t *testing.T) {
	_, calls, _ := runTag(t, "TagIn", map[string]string{"partner": "-1"})
	wantCalls(t, calls, []teamCall{standby(0, 0)}, "no partner and the self default (bytecode.go:5309-5313)")
}

func TestTagIn_MemberNoAndLeader_AreTheOneBasedNumbersLessOne(t *testing.T) {
	_, calls, _ := runTag(t, "TagIn", map[string]string{"memberno": "2", "leader": "3"})
	wantCalls(t, calls, []teamCall{
		{step: evaluator.TeamStep{Kind: evaluator.TeamOrder, Value: 1}},
		{step: evaluator.TeamStep{Kind: evaluator.TeamLeader, Value: 2}},
		standby(0, 0),
	}, "bytecode.go:5303-5306, 5323-5326, in the order of the parameters")
}

func TestTagOut_PartnerStateNoAlone_LeavesItselfInTheFight(t *testing.T) {
	_, calls, _ := runTag(t, "TagOut", map[string]string{"partnerstateno": "7"})
	wantCalls(t, calls, nil, "partnerstateno alone does nothing (bytecode.go:5413-5418)")
}

func TestTagOut_StateNo_ChangesStateAndPutsItOnStandby(t *testing.T) {
	ctx, calls, _ := runTag(t, "TagOut", map[string]string{"stateno": "6565610"})
	if ctx.StateNo != 6565610 {
		t.Errorf("state %d, want 6565610", ctx.StateNo)
	}
	wantCalls(t, calls, []teamCall{standby(0, 1)}, "bytecode.go:5413-5418")
}

func TestTagOut_PartnerAndMemberNo_ActInTheOrderRead(t *testing.T) {
	_, calls, partner := runTag(t, "TagOut", map[string]string{"partner": "1", "memberno": "2", "partnerstateno": "9"})
	wantCalls(t, calls, []teamCall{
		{step: evaluator.TeamStep{Kind: evaluator.TeamOrder, Value: 1}},
		{step: evaluator.TeamStep{Kind: evaluator.TeamPartner, Value: 1}},
		standby(2, 1),
	}, "the partner leaves, its own standby untouched")
	if partner.StateNo != 9 {
		t.Errorf("the partner is in state %d, want 9", partner.StateNo)
	}
}

func TestTagIn_WithoutATeam_ChangesTheStateAndControlAlone(t *testing.T) {
	ctx := tagContext()
	if _, err := ApplyController(cns.Controller{Type: "TagIn", Parameters: map[string]string{"stateno": "300", "ctrl": "0", "memberno": "2", "partner": "0"}}, &ctx, func(int) bool { return true }); err != nil {
		t.Fatal(err)
	}
	if ctx.StateNo != 300 || ctx.Ctrl {
		t.Errorf("state %d, control %v, want 300 and none: no team steps without ActOnTeam", ctx.StateNo, ctx.Ctrl)
	}
}

// A redirectid may be the id of a helper, its own among them: the controller acts on that helper, not on its player
// (getRedirectedChar, v1.0.0, bytecode.go:4858-4874).
func TestRedirectID_OfAHelper_NamesThatHelper(t *testing.T) {
	const own, other = 58, 59
	helper := evaluator.Context{IsHelper: true, HelperSerial: 4, MadeOrder: 1}
	helper.P2 = &evaluator.Context{FighterState: match.FighterState{Side: match.SideP2}}
	helper.Helpers = []*evaluator.Context{{HelperSerial: 9, MadeOrder: 2, OwnStates: knownStates{}}}
	for id, serial := range map[int]int{own: 4, other: 9} {
		ctx := helper
		redirect := strconv.Itoa(id)
		var calls []teamCall
		ctx.ActOnTeam = func(runner, on *evaluator.Context, step evaluator.TeamStep) *evaluator.Context {
			calls = append(calls, teamCall{slot: on.SelfSlot(), serial: on.HelperSerial, step: step})
			return nil
		}
		if err := applyCtrl(t, &ctx, "TagIn", map[string]string{"stateno": "300", "redirectid": redirect}); err != nil {
			t.Fatal(err)
		}
		if err := applyCtrl(t, &ctx, "RemapPal", map[string]string{"source": "1, 1", "dest": "1, 2", "redirectid": redirect}); err != nil {
			t.Fatal(err)
		}
		if err := applyCtrl(t, &ctx, "LifebarAction", map[string]string{"text": "hit", "redirectid": redirect}); err != nil {
			t.Fatal(err)
		}
		if len(ctx.Warnings) != 0 {
			t.Fatalf("id %d: warnings %v", id, ctx.Warnings)
		}
		if (ctx.StateNo == 300) != (id == own) {
			t.Errorf("id %d: own state %d", id, ctx.StateNo)
		}
		if id == other && !slices.ContainsFunc(calls, func(c teamCall) bool { return c.serial == serial }) {
			t.Errorf("id %d: TagIn steps %+v, none on helper %d", id, calls, serial)
		}
		if op := ctx.PalRemapOps[0]; op.Target != 0 || op.Serial != serial {
			t.Errorf("id %d: RemapPal on %d of player %d", id, op.Serial, op.Target)
		}
		if events := ctx.Events[len(ctx.Events)-1:]; !sameValues(events[0].Param("side").Values, []float64{1}) {
			t.Errorf("id %d: LifebarAction for %v, want side 1", id, events)
		}
	}
}

// -1 is nobody's id: as a redirectid it warns and does nothing (playerID, v1.0.0, system.go:1643-1646), where as the
// bindid of an Explod it is the fighter itself (bytecode.go:6398-6403).
func TestRedirectID_OfMinusOne_IsNobody(t *testing.T) {
	for kind, params := range map[string]map[string]string{
		"TagIn":         {"stateno": "300"},
		"TagOut":        {"stateno": "300"},
		"RemapPal":      {"source": "1, 1", "dest": "1, 2"},
		"LifebarAction": {"text": "hit"},
	} {
		ctx := evaluator.Context{}
		called := false
		ctx.ActOnTeam = func(runner, on *evaluator.Context, step evaluator.TeamStep) *evaluator.Context {
			called = true
			return nil
		}
		params["redirectid"] = "-1"
		if err := applyCtrl(t, &ctx, kind, params); err != nil {
			t.Fatal(err)
		}
		messages := slices.DeleteFunc(ctx.Events, func(e evaluator.ControllerEvent) bool { return e.Type != "LifebarAction" })
		if called || len(ctx.PalRemapOps) != 0 || len(messages) != 0 || ctx.StateNo == 300 {
			t.Errorf("%s acted: team %v, %+v %+v, state %d", kind, called, ctx.PalRemapOps, messages, ctx.StateNo)
		}
		if len(ctx.Warnings) != 1 {
			t.Errorf("%s: warnings %v, want one", kind, ctx.Warnings)
		}
	}
	ctx := evaluator.Context{}
	if err := applyCtrl(t, &ctx, "Explod", map[string]string{"anim": "0", "bindid": "-1"}); err != nil {
		t.Fatal(err)
	}
	if !ctx.NewExplods[0].BindExists {
		t.Error("a bindid of -1 names nobody, want the fighter itself")
	}
}

// knownStates is a character that has every state.
type knownStates struct{}

func (knownStates) HasState(int) bool { return true }

// A state the fighter named lacks is entered empty, with the warning of stateChange1 (char.go:6639-6647), as a ChangeState does.
func TestTagIn_StateNoTheFighterNamedLacks_WarnsAndEntersItEmpty(t *testing.T) {
	ctx, _, _ := runTag(t, "TagIn", map[string]string{"stateno": "999", "redirectid": "57"})
	if got := ctx.Players[2].StateNo; got != 999 {
		t.Errorf("the fighter named is in state %d, want 999", got)
	}
	if len(ctx.Warnings) != 1 || !strings.Contains(ctx.Warnings[0], "changed to invalid state 999") {
		t.Errorf("warnings %v, want the invalid state warning", ctx.Warnings)
	}
}
