package statemachine

import (
	"fmt"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// ActFunc is the function of a controller that acts on the fighter its redirectid names, as v1.0.0's controllers do
// (getRedirectedChar, bytecode.go:4858-4874): runner is the fighter that runs the controller, whose parameters are read
// on it and whose are the match's values (the seed, the score, the flags); on is the fighter it acts on, runner itself
// without a redirectid. They are v1.0.0's c and crun.
type ActFunc func(ctrl cns.Controller, runner, on *evaluator.Context) error

// ResolvedActFunc is ActFunc for a controller type read through the parameter table.
type ResolvedActFunc func(c *ResolvedController, runner, on *evaluator.Context) error

// controllerEntry is how one controller type runs. A type acts on the fighter its redirectid names through act or
// resolvedAct; one that v1.0.0 does not redirect runs through forMatch; the others are still the handlers of legacy.go.
type controllerEntry struct {
	act         ActFunc
	resolvedAct ResolvedActFunc
	forMatch    ControllerHandler
	legacy      legacyHandlers
	// spec is the table of a type read through it.
	spec ControllerSpec
}

// controllers maps a lower-cased controller type name (ChangeState excepted: see ControllerHandler) to how it runs, each
// type registering itself from its own file's init. Unsynchronized like this package's other package-level state: engine
// targets a single-threaded GOOS=js GOARCH=wasm build with no goroutines in the simulation loop.
var controllers = map[string]*controllerEntry{}

// registerActing registers a controller type that acts on the fighter its redirectid names.
func registerActing(controllerType string, act ActFunc) {
	controllers[strings.ToLower(controllerType)] = &controllerEntry{act: act}
}

// registerResolvedActing is registerActing for a type read through the parameter table.
func registerResolvedActing(controllerType string, act ResolvedActFunc) {
	lower := strings.ToLower(controllerType)
	controllers[lower] = &controllerEntry{resolvedAct: act, spec: controllerSpecs[lower]}
}

// registerForMatch registers a controller type that takes no redirectid in v1.0.0 and acts on the match, or on the stage:
// a redirectid written on it is not read, and the controller runs (bytecode.go:6054, 6072, 10302, 10809, 11687,
// 14234, 12980).
func registerForMatch(controllerType string, handler ControllerHandler) {
	controllers[strings.ToLower(controllerType)] = &controllerEntry{forMatch: handler}
}

// isTable is whether the type is read through the parameter table.
func (e *controllerEntry) isTable() bool {
	return e.resolvedAct != nil || e.legacy.resolved != nil
}

// runText runs a controller handed in as text (a .zss statement, a caller's own) for runner.
func (e *controllerEntry) runText(ctrl cns.Controller, runner *evaluator.Context) error {
	if e.isTable() {
		resolveText(e.spec, ctrl, runner, &textResolved)
		return e.runResolved(&textResolved, runner)
	}
	if e.forMatch != nil {
		return e.forMatch(ctrl, runner)
	}
	if e.act == nil {
		return e.legacy.runText(ctrl, runner)
	}
	on, err := namedOnText(ctrl, runner)
	if err != nil || on == nil {
		return err
	}
	return e.act(ctrl, runner, on)
}

// runResolved runs a controller whose parameters are resolved, for runner.
func (e *controllerEntry) runResolved(c *ResolvedController, runner *evaluator.Context) error {
	if e.resolvedAct == nil {
		return e.legacy.runResolved(c, runner)
	}
	on, err := namedOnResolved(c, runner)
	if err != nil || on == nil {
		return err
	}
	return e.resolvedAct(c, runner, on)
}

// resolveText resolves a controller handed in as text, where the one value reused is, since the simulation is
// single-threaded and a function does not keep it.
func resolveText(spec ControllerSpec, ctrl cns.Controller, runner *evaluator.Context, into *ResolvedController) {
	parse := parseFunc(textParse)
	if runner.ZSS {
		parse = zssTextParse
	}
	resolve(spec, ctrl, runner.ZSS, parse, into)
}

// namedOnText is the fighter a controller written as text acts on: runner without a redirectid, nil for an id nobody has
// (getRedirectedChar warns and the controller does nothing).
func namedOnText(ctrl cns.Controller, runner *evaluator.Context) (*evaluator.Context, error) {
	id, written, err := evalOptional(ctrl, "redirectid", runner)
	if err != nil || !written {
		return runner, err
	}
	return namedByID(ctrl.Type, id, runner), nil
}

// namedOnResolved is namedOnText for a controller whose parameters are resolved.
func namedOnResolved(c *ResolvedController, runner *evaluator.Context) (*evaluator.Context, error) {
	id, written, err := c.evalParam(redirectIDIndex, runner)
	if err != nil || !written {
		return runner, err
	}
	return namedByID(c.typ, id, runner), nil
}

func namedByID(controllerType string, id float64, runner *evaluator.Context) *evaluator.Context {
	named := runner.OfID(int(id))
	if named == nil {
		runner.Warnings = append(runner.Warnings, fmt.Sprintf("invalid RedirectID for %s: %d", controllerType, int(id)))
	}
	return named
}

// spaceScale is what a place or a speed the runner writes is worth in the space of the fighter it acts on (redirscale,
// v1.0.0, bytecode.go:9969-9988 and the other controllers of the targets): 1 for the runner itself.
func spaceScale(runner, on *evaluator.Context) float64 {
	if on == runner {
		return 1
	}
	return match.ToCommon(1, runner.Scl()) / match.ToCommon(1, on.Scl())
}
