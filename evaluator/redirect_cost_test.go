//go:build !comparereadings

package evaluator

import (
	"testing"
	"time"
)

// A trigger read on another fighter through the general path (a Context made from its copy, by
// enterRedirect) costs a multiple of the same read on the fighter itself. A throwaway benchmark of
// 2026-12-31 gave 180 ns against 10 ns, 18 times, for StateNo = 20 sent through that path.
// The limit is 100 times: a machine, or a load, moves both reads alike, so only a read that has
// become several times dearer than it was crosses it.
const (
	redirectCostRounds = 9
	redirectCostReads  = 20_000
	redirectCostLimit  = 100
)

// bestOfRounds is the shortest time a read took, over rounds of reads: the least disturbed by
// what else the machine runs.
func bestOfRounds(t *testing.T, expr string, ctx *Context) time.Duration {
	t.Helper()
	e, err := cachedParse(expr)
	if err != nil {
		t.Fatal(err)
	}
	best := time.Duration(1<<63 - 1)
	for range redirectCostRounds {
		begin := time.Now()
		for range redirectCostReads {
			if _, err := e.EvalMut(ctx); err != nil {
				t.Fatal(err)
			}
		}
		best = min(best, time.Since(begin)/redirectCostReads)
	}
	return best
}

func TestRedirectedRead_GeneralPath_CostsLessThanAHundredTimesTheFightersOwn(t *testing.T) {
	ctx := &Context{}
	ctx.Ctrl = true
	ctx.P2 = Opponent{Valid: true, Ctrl: true}
	// What the read makes of enterRedirect is told by the copies it counts: it must make one.
	copies := FighterCopies
	if v, _ := EvaluateMut("p2, Ctrl", ctx); !v.Bool() {
		t.Fatal("the redirected read does not read the copy's Ctrl")
	}
	if FighterCopies != copies+1 {
		t.Fatalf("the read made %d copies, not one: it did not go through enterRedirect, the test would time another path", FighterCopies-copies)
	}
	own := bestOfRounds(t, "Ctrl", ctx)
	redirected := bestOfRounds(t, "p2, Ctrl", ctx)
	if redirected > own*redirectCostLimit {
		t.Errorf("a read on another fighter takes %v, on the fighter itself %v: %d times, over %d times", redirected, own, redirected/max(own, 1), redirectCostLimit)
	}
	t.Logf("on another fighter %v, on itself %v", redirected, own)
}
