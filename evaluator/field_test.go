package evaluator

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/openkakutou/engine/v2/internal/testfill"
)

// The value each int trigger has when every int of the Context is another number.
func TestIntTriggers_ReadTheFieldOfTheirName(t *testing.T) {
	var ctx Context
	counter := 0
	testfill.NonZero(reflect.ValueOf(&ctx).Elem(), &counter, 0)
	want := map[string]int{
		"time": ctx.Time, "statetime": ctx.Time, "stateno": ctx.StateNo, "prevstateno": ctx.PrevStateNo, "anim": ctx.Anim,
		"life": ctx.Health, "power": ctx.Power, "roundno": ctx.Round, "roundstate": ctx.RoundState,
		"hitcount": ctx.HitCount, "hitpausetime": ctx.HitPauseTime, "movecontact": ctx.MoveContactTime,
		"var(0)": ctx.Vars[0], "var(59)": ctx.Vars[59], "sysvar(0)": ctx.SysVars[0], "sysvar(4)": ctx.SysVars[4],
	}
	for name := range intTriggers {
		if _, listed := want[name]; !listed {
			t.Errorf("%s has no expected value in this test", name)
		}
	}
	for expr, n := range want {
		if got := evalInt(t, expr, &ctx); got != n {
			t.Errorf("%s = %d, want %d", expr, got, n)
		}
		if got := evalInt(t, fmt.Sprintf("%s = %d", expr, n), &ctx); got != 1 {
			t.Errorf("%s = %d reads %d, want 1", expr, n, got)
		}
	}
}

// What a redirection reads straight from a snapshot is what it reads through the
// Context made from it.
func TestRedirect_ReadFromTheSnapshot_IsTheSameAsThroughItsContext(t *testing.T) {
	var o Opponent
	counter := 0
	testfill.NonZero(reflect.ValueOf(&o).Elem(), &counter, 0)
	o.StateType, o.MoveType = 'C', 'H'
	o.Helpers = []Opponent{{Valid: true, HelperID: 7}, {Valid: true, HelperID: 7, Destroyed: true}, {Valid: true, HelperID: 8}}
	var ctx Context
	o.fillContext(&ctx)
	exprs := []string{"var(0)", "var(59)", "fvar(0)", "fvar(39)", "statetype = C", "statetype != C", "movetype = H", "movetype != A",
		"numhelper(7)", "numhelper(0)", "sysvar(1)", "sysfvar(1)"}
	for name := range intTriggers {
		exprs = append(exprs, name)
	}
	direct := 0
	for _, expr := range exprs {
		e, err := Parse(expr)
		if err != nil {
			t.Fatal(err)
		}
		if e.code.onOpponent == nil {
			continue
		}
		direct++
		if got, want := e.code.onOpponent(&o), e.code.read(&ctx); got != want {
			t.Errorf("%s read from the snapshot = %v, through its Context %v", expr, got, want)
		}
	}
	if direct < 18 {
		t.Errorf("%d of %d expressions are read from the snapshot, want most of them", direct, len(exprs))
	}
}
