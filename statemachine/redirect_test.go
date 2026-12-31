package statemachine

import (
	"slices"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// call is what a controller function was given.
type call struct {
	count      int
	runner, on *evaluator.Context
}

func (c *call) record(runner, on *evaluator.Context) {
	c.count++
	c.runner, c.on = runner, on
}

// spyOn replaces the function a type runs by one that only records its call, for the length of the test.
func spyOn(t *testing.T, e *controllerEntry) *call {
	t.Helper()
	saved := *e
	t.Cleanup(func() { *e = saved })
	got := &call{}
	switch {
	case e.act != nil:
		e.act = func(_ cns.Controller, runner, on *evaluator.Context) error { got.record(runner, on); return nil }
	case e.resolvedAct != nil:
		e.resolvedAct = func(_ *ResolvedController, runner, on *evaluator.Context) error { got.record(runner, on); return nil }
	case e.legacy.handler != nil:
		e.legacy.handler = func(_ cns.Controller, ctx *evaluator.Context) error { got.record(ctx, ctx); return nil }
	default:
		e.legacy.resolved = func(_ *ResolvedController, ctx *evaluator.Context) error { got.record(ctx, ctx); return nil }
	}
	return got
}

// redirectedPair is a fighter that runs a controller and the enemy it may name.
func redirectedPair() (runner, enemy *evaluator.Context) {
	enemy = &evaluator.Context{FighterState: match.FighterState{Side: match.SideP2}}
	return &evaluator.Context{P2Slot: 1, P2: enemy}, enemy
}

// runWith runs a controller of the type with a redirectid, none for "".
func runWith(t *testing.T, name string, e *controllerEntry, runner *evaluator.Context, redirectid string) {
	t.Helper()
	params := map[string]string{}
	if redirectid != "" {
		params["redirectid"] = redirectid
	}
	if err := e.runText(cns.Controller{Type: name, Parameters: params}, runner); err != nil {
		t.Fatalf("%s redirectid %q: %v", name, redirectid, err)
	}
}

// Every type that does not read redirectid itself has it resolved in one place: a type that acts on the fighter named
// is given it, one that does not is reported and not run (v1.0.0, getRedirectedChar, bytecode.go:4858-4874).
func TestControllers_RedirectIDIsResolvedForEveryType(t *testing.T) {
	var acting, adapted, reading int
	for name, e := range controllers {
		if e.legacy.readsRedirect {
			reading++
			continue
		}
		moved := e.act != nil || e.resolvedAct != nil
		if moved {
			acting++
		} else {
			adapted++
		}
		t.Run(name, func(t *testing.T) {
			got := spyOn(t, e)
			runner, enemy := redirectedPair()
			runWith(t, name, e, runner, "")
			if got.count != 1 || got.on != runner {
				t.Fatalf("without a redirectid: %d calls on %p, want one on the runner %p", got.count, got.on, runner)
			}
			runWith(t, name, e, runner, "ID")
			if got.count != 2 || got.on != runner {
				t.Errorf("a redirectid naming itself: %d calls, want one more on the runner", got.count)
			}
			before := got.count
			runWith(t, name, e, runner, "9999")
			if got.count != before || len(runner.Warnings) != 1 {
				t.Errorf("an id nobody has: %d calls more, warnings %v, want none and one warning", got.count-before, runner.Warnings)
			}
			runWith(t, name, e, runner, "enemynear, ID")
			switch {
			case moved && (got.count != before+1 || got.runner != runner || got.on != enemy):
				t.Errorf("a redirectid naming the enemy: %d calls, run by %p on %p, want one by the runner %p on the enemy %p", got.count-before, got.runner, got.on, runner, enemy)
			case !moved && got.count != before:
				t.Errorf("a redirectid naming the enemy: %d calls, want none", got.count-before)
			case !moved && !slices.Contains(runner.Unsupported, name+":redirectid"):
				t.Errorf("unsupported %v, want %s:redirectid", runner.Unsupported, name)
			}
		})
	}
	if acting == 0 || adapted == 0 || reading == 0 {
		t.Errorf("%d types act on the one named, %d are adapted, %d read it themselves: want some of each", acting, adapted, reading)
	}
}
