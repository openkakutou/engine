package statemachine

import (
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// Everything that follows is the adapter of the controller types that act on the fighter that runs them: they are
// not given the redirectid, and are reported in Unsupported, as "<type>:redirectid", when it names another fighter.
// Backlog item 148 moves them to ActFunc, family by family, and deletes this file: a registration left behind does not
// compile.

// legacyHandlers is what a type that has not moved runs: handler, or resolved for a type read through the parameter table.
type legacyHandlers struct {
	handler  ControllerHandler
	resolved ResolvedHandler
	// readsRedirect is a type whose handler reads the redirectid itself.
	readsRedirect bool
}

// RegisterController associates a controller type name (matched case-insensitively, matching real .cns files'
// inconsistent casing) with the handler that applies its effect on the fighter that runs it. Re-registering the same
// type name replaces its previous handler. Does not accept ChangeState; see ControllerHandler's doc comment.
func RegisterController(controllerType string, handler ControllerHandler) {
	controllers[strings.ToLower(controllerType)] = &controllerEntry{legacy: legacyHandlers{handler: handler}}
}

// registerReadingRedirect is RegisterController for a handler that reads the controller's redirectid itself.
func registerReadingRedirect(controllerType string, handler ControllerHandler) {
	controllers[strings.ToLower(controllerType)] = &controllerEntry{legacy: legacyHandlers{handler: handler, readsRedirect: true}}
}

// registerResolved registers the handler of a controller type read through the parameter table: the compile resolves
// its parameters once, and ApplyController, which is handed a controller as text (a .zss statement, a caller's own),
// resolves it at each call.
func registerResolved(controllerType string, handler ResolvedHandler) {
	lower := strings.ToLower(controllerType)
	controllers[lower] = &controllerEntry{legacy: legacyHandlers{resolved: handler}, spec: controllerSpecs[lower]}
}

// registerResolvedReadingRedirect is registerResolved for a handler that reads the redirectid itself.
func registerResolvedReadingRedirect(controllerType string, handler ResolvedHandler) {
	lower := strings.ToLower(controllerType)
	controllers[lower] = &controllerEntry{legacy: legacyHandlers{resolved: handler, readsRedirect: true}, spec: controllerSpecs[lower]}
}

func (l *legacyHandlers) runText(ctrl cns.Controller, runner *evaluator.Context) error {
	if l.readsRedirect {
		return l.handler(ctrl, runner)
	}
	on, err := namedOnText(ctrl, runner)
	if err != nil || on == nil {
		return err
	}
	if on != runner {
		reportUnsupported(runner, lowerType(ctrl.Type)+":redirectid")
		return nil
	}
	return l.handler(ctrl, runner)
}

func (l *legacyHandlers) runResolved(c *ResolvedController, runner *evaluator.Context) error {
	if l.readsRedirect {
		return l.resolved(c, runner)
	}
	on, err := namedOnResolved(c, runner)
	if err != nil || on == nil {
		return err
	}
	if on != runner {
		reportUnsupported(runner, lowerType(c.typ)+":redirectid")
		return nil
	}
	return l.resolved(c, runner)
}
