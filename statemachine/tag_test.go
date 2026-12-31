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

func runTag(t *testing.T, typ string, params map[string]string) (evaluator.Context, evaluator.TagOp, bool) {
	t.Helper()
	ctx, _ := applyOnTagContext(t, typ, params)
	if len(ctx.TagOps) == 0 {
		return ctx, evaluator.TagOp{}, false
	}
	if len(ctx.TagOps) != 1 {
		t.Fatalf("%d tag ops, want at most 1", len(ctx.TagOps))
	}
	return ctx, ctx.TagOps[0], true
}

// applyOnTagContext runs one controller on tagContext.
func applyOnTagContext(t *testing.T, typ string, params map[string]string) (evaluator.Context, error) {
	t.Helper()
	ctx := tagContext()
	_, err := ApplyController(cns.Controller{Type: typ, Parameters: params}, &ctx, func(int) bool { return true })
	if err != nil {
		t.Fatalf("%s: %v", typ, err)
	}
	return ctx, nil
}

func TestTagOut_NoParameter_PutsItselfOnStandby(t *testing.T) {
	_, op, ok := runTag(t, "TagOut", nil)
	want := evaluator.TagOp{Target: 0, State: -1, Ctrl: -1, Standby: 1, Partner: -1, PartnerState: -1, PartnerCtrl: -1}
	if !ok || op != want {
		t.Errorf("op = %+v, want %+v (bytecode.go:5961-5967: self defaults to 1)", op, want)
	}
}

func TestTagIn_NoParameter_BringsItselfIn(t *testing.T) {
	_, op, _ := runTag(t, "TagIn", nil)
	if !op.In || op.Standby != 0 || op.Target != 0 {
		t.Errorf("op = %+v, want TagIn on self clearing standby (bytecode.go:5884-5890)", op)
	}
}

func TestTagIn_SelfZero_LeavesStandbyAlone(t *testing.T) {
	_, op, _ := runTag(t, "TagIn", map[string]string{"self": "0"})
	if op.Standby != -1 {
		t.Errorf("Standby = %d, want -1: an explicit self = 0 keeps the flag (bytecode.go:5859-5860, 5888)", op.Standby)
	}
}

func TestTagIn_StateNoOnSelf_ChangesItsStateAtOnceAndBringsItIn(t *testing.T) {
	ctx, op, _ := runTag(t, "TagIn", map[string]string{"stateno": "6565611"})
	if ctx.StateNo != 6565611 || ctx.PrevStateNo != 200 || ctx.Time != 0 || !ctx.StateChanged {
		t.Errorf("state %d (prev %d, time %d, changed %v), want 6565611 from 200 entered (bytecode.go:5840-5849)", ctx.StateNo, ctx.PrevStateNo, ctx.Time, ctx.StateChanged)
	}
	if op.State != -1 || op.Standby != 0 {
		t.Errorf("op = %+v, want the state already applied and standby cleared (stateno implies self)", op)
	}
}

func TestTagIn_StateNoAndRedirectID_SendsThatFighterToTheStateForTheEngine(t *testing.T) {
	ctx, op, _ := runTag(t, "TagIn", map[string]string{"stateno": "6565600", "redirectid": "57"})
	if ctx.StateNo != 200 {
		t.Errorf("own state = %d, want 200: the state is the redirected fighter's", ctx.StateNo)
	}
	if op.Target != 2 || op.State != 6565600 || op.Standby != 0 {
		t.Errorf("op = %+v, want target slot 2 (id 57), state 6565600, standby cleared", op)
	}
}

func TestTagIn_InvalidRedirectID_WarnsAndDoesNothing(t *testing.T) {
	ctx, _, ok := runTag(t, "TagIn", map[string]string{"redirectid": "999", "stateno": "5"})
	if ok || ctx.StateNo != 200 {
		t.Errorf("op ran (%v) or state changed to %d, want nothing (bytecode.go:5416-5431)", ok, ctx.StateNo)
	}
	if len(ctx.Warnings) != 1 || !strings.Contains(ctx.Warnings[0], "invalid RedirectID for TagIn: 999") {
		t.Errorf("warnings = %v, want Ikemen GO's \"invalid RedirectID for TagIn: 999\"", ctx.Warnings)
	}
}

func TestTagIn_NegativeStateNo_StopsReadingTheOtherParametersButStillBringsItIn(t *testing.T) {
	ctx, op, _ := runTag(t, "TagIn", map[string]string{"stateno": "-1", "memberno": "2", "leader": "3"})
	if ctx.StateNo != 200 || op.HasMember || op.HasLeader {
		t.Errorf("state %d, op %+v, want no state change and memberno and leader unread (bytecode.go:5848-5849 returns false)", ctx.StateNo, op)
	}
	if op.Standby != 0 {
		t.Errorf("Standby = %d, want 0: with no self or partner given the default self applies afterwards (bytecode.go:5884-5886)", op.Standby)
	}
}

func TestTagIn_CtrlOnSelf_SetsControlAndImpliesSelf(t *testing.T) {
	cases := []struct {
		value string
		want  bool
	}{{"1", true}, {"0", false}}
	for _, c := range cases {
		ctx := tagContext()
		ctx.Ctrl = !c.want
		_, err := ApplyController(cns.Controller{Type: "TagIn", Parameters: map[string]string{"ctrl": c.value}}, &ctx, func(int) bool { return true })
		if err != nil {
			t.Fatal(err)
		}
		if ctx.Ctrl != c.want || ctx.TagOps[0].Standby != 0 {
			t.Errorf("ctrl = %s: Ctrl %v, standby %d, want %v and 0", c.value, ctx.Ctrl, ctx.TagOps[0].Standby, c.want)
		}
	}
}

func TestTagIn_PartnerWithStateAndCtrl_TargetsThePartnerAndLeavesItselfAlone(t *testing.T) {
	_, op, _ := runTag(t, "TagIn", map[string]string{"partner": "0", "partnerstateno": "5", "partnerctrl": "1"})
	if op.Partner != 0 || op.PartnerState != 5 || op.PartnerCtrl != 1 || op.Standby != -1 {
		t.Errorf("op = %+v, want partner 0, state 5, ctrl 1, own standby untouched (bytecode.go:5884, 5893-5900)", op)
	}
}

func TestTagIn_NegativePartner_IsIgnoredAndDefaultsToSelf(t *testing.T) {
	_, op, _ := runTag(t, "TagIn", map[string]string{"partner": "-1"})
	if op.Partner != -1 || op.Standby != 0 {
		t.Errorf("op = %+v, want no partner and the self default (bytecode.go:5861-5867)", op)
	}
}

func TestTagIn_MemberNoAndLeader_AreTheOneBasedNumbersLessOne(t *testing.T) {
	_, op, _ := runTag(t, "TagIn", map[string]string{"memberno": "2", "leader": "3"})
	if !op.HasMember || op.Member != 1 || !op.HasLeader || op.Leader != 2 {
		t.Errorf("op = %+v, want member 1 and leader slot 2 (bytecode.go:5856-5858, 5876-5878)", op)
	}
}

func TestTagOut_PartnerStateNoAlone_LeavesItselfInTheFight(t *testing.T) {
	_, op, _ := runTag(t, "TagOut", map[string]string{"partnerstateno": "7"})
	if op.Standby != -1 || op.Partner != -1 {
		t.Errorf("op = %+v, want no standby change and no partner: partnerstateno alone does nothing (bytecode.go:5961-5964)", op)
	}
}

func TestTagOut_StateNo_ChangesStateAndPutsItOnStandby(t *testing.T) {
	ctx, op, _ := runTag(t, "TagOut", map[string]string{"stateno": "6565610"})
	if ctx.StateNo != 6565610 || op.Standby != 1 {
		t.Errorf("state %d, standby %d, want 6565610 and 1", ctx.StateNo, op.Standby)
	}
}

func TestTagOut_PartnerAndMemberNo_AreRecorded(t *testing.T) {
	_, op, _ := runTag(t, "TagOut", map[string]string{"partner": "1", "memberno": "2", "partnerstateno": "9"})
	if op.Partner != 1 || op.PartnerState != 9 || !op.HasMember || op.Member != 1 || op.Standby != -1 {
		t.Errorf("op = %+v, want partner 1, state 9, member 1, own standby untouched", op)
	}
}

// A redirectid may be the id of a helper, its own among them: the controller acts on that helper, not on its player
// (getRedirectedChar, v1.0.0, bytecode.go:4858-4874).
func TestRedirectID_OfAHelper_NamesThatHelper(t *testing.T) {
	const own, other = 58, 59
	helper := evaluator.Context{IsHelper: true, HelperSerial: 4, MadeOrder: 1}
	helper.P2 = &evaluator.Context{FighterState: match.FighterState{Side: match.SideP2}}
	helper.Helpers = []*evaluator.Context{{HelperSerial: 9, MadeOrder: 2}}
	for id, serial := range map[int]int{own: 4, other: 9} {
		ctx := helper
		redirect := strconv.Itoa(id)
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
		if op := ctx.TagOps[0]; op.Serial != serial || (ctx.StateNo == 300) != (id == own) {
			t.Errorf("id %d: TagIn on helper %d, own state %d", id, op.Serial, ctx.StateNo)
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
		params["redirectid"] = "-1"
		if err := applyCtrl(t, &ctx, kind, params); err != nil {
			t.Fatal(err)
		}
		messages := slices.DeleteFunc(ctx.Events, func(e evaluator.ControllerEvent) bool { return e.Type != "LifebarAction" })
		if len(ctx.TagOps) != 0 || len(ctx.PalRemapOps) != 0 || len(messages) != 0 || ctx.StateNo == 300 {
			t.Errorf("%s acted: %+v %+v %+v, state %d", kind, ctx.TagOps, ctx.PalRemapOps, messages, ctx.StateNo)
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
