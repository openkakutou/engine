package differential

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/openkakutou/character"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/character/zss"
	"github.com/openkakutou/engine/v2"
)

// The states a character's moves are numbered in: below firstMoveState are the stances and the
// guard, from firstHitState to lastHitState the common states of a fighter that is hit.
// Moves are usually under firstHitState; some characters have a whole mode above lastHitState.
const (
	firstMoveState = 200
	firstHitState  = 5000
	lastHitState   = 5999
)

func isMoveState(state int) bool {
	return state >= firstMoveState && (state < firstHitState || state > lastHitState)
}

// Access is how a fight gets into a state, as far as the character's files tell.
type Access int

const (
	// AccessNone is a state no controller names: nobody enters it, or a computed
	// number does that no literal of the files shows.
	AccessNone Access = iota
	// AccessComputer is one that only controllers asking for an AILevel lead to.
	AccessComputer
	// AccessVictim is one the character puts another fighter in (TargetState, p2stateno).
	AccessVictim
	// AccessHelper is one that only a helper enters.
	AccessHelper
	// AccessPlayer is one the player's own controllers lead to.
	AccessPlayer
)

// controllerCall is a controller of either format, with what tells where it leads.
type controllerCall struct {
	kind string
	// values are its parameters, by lower case name.
	values map[string]string
	// computerOnly is a controller that asks for a fighter played by the computer.
	computerOnly bool
	// commands are the commands its triggers name, during the states they name.
	commands []string
	during   []stateRange
}

// stateRange is a trigger's "stateno = 200" or "stateno = [200,299]".
type stateRange struct{ first, last int }

func (s stateRange) String() string {
	if s.first == s.last {
		return strconv.Itoa(s.first)
	}
	return fmt.Sprintf("%d-%d", s.first, s.last)
}

// lead is a way into a state: commands to give while in one of the states of during (in any
// that lets the fighter act, when it is empty).
type lead struct {
	during   []stateRange
	commands []string
}

// Moves are the attack states of a character and how each is entered.
type Moves struct {
	// Attacks are the states of movetype A among those of isMoveState, in order.
	Attacks []int
	Access  map[int]Access
	// leads are the ways of the player into each state that a command opens.
	leads map[int][]lead
	// commands are the names of the commands the player's controllers ask for.
	commands map[string]bool
}

// movesOf reads the moves of a loaded character.
func movesOf(ch *character.Character, prog engine.FighterProgram) Moves {
	calls := map[int][]controllerCall{}
	attacks := map[int]bool{}
	for number, def := range prog.CnsStates() {
		calls[number] = append(calls[number], callsOfState(def)...)
		attacks[number] = attacks[number] || isAttack(string(def.MoveType))
	}
	for _, script := range ch.Scripts {
		for _, block := range script.Script.Blocks {
			if block.Kind != zss.BlockKindStatedef {
				continue
			}
			_, declared := prog.States[block.Number]
			calls[block.Number] = append(calls[block.Number], callsOfScript(block.Body)...)
			if !declared {
				attacks[block.Number] = isAttack(block.HeaderParams["movetype"])
			}
		}
	}
	moves := Moves{Access: accessOf(calls), leads: leadsOf(calls), commands: commandsOf(calls)}
	for _, number := range slices.Sorted(maps.Keys(attacks)) {
		if attacks[number] && isMoveState(number) {
			moves.Attacks = append(moves.Attacks, number)
		}
	}
	return moves
}

// isAttack reads a movetype as Ikemen GO does, by its first letter in any case.
func isAttack(moveType string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(moveType)), "a")
}

func callsOfState(def cns.StateDef) []controllerCall {
	var calls []controllerCall
	for _, ctrl := range def.Controllers {
		call := controllerCall{kind: strings.ToLower(strings.TrimSpace(ctrl.Type)), values: map[string]string{}}
		for name, value := range ctrl.Parameters {
			call.values[strings.ToLower(name)] = value
		}
		call.computerOnly = asksForComputer(ctrl)
		call.commands, call.during = commandsAndStates(ctrl)
		calls = append(calls, call)
	}
	return calls
}

var scriptCall = regexp.MustCompile(`(\w+)\s*\{([^{}]*)\}`)

// callsOfScript finds the controllers of a .zss body, "Name{key: value; ...}". Which command
// leads to which is not told, but in a call of its own without a kind.
func callsOfScript(body string) []controllerCall {
	named := controllerCall{values: map[string]string{}}
	for _, found := range commandTrigger.FindAllStringSubmatch(body, -1) {
		named.commands = append(named.commands, found[1])
	}
	calls := []controllerCall{named}
	for _, found := range scriptCall.FindAllStringSubmatch(body, -1) {
		call := controllerCall{kind: strings.ToLower(found[1]), values: map[string]string{}}
		for _, param := range strings.Split(found[2], ";") {
			name, value, isParam := strings.Cut(param, ":")
			if isParam {
				call.values[strings.ToLower(strings.TrimSpace(name))] = value
			}
		}
		calls = append(calls, call)
	}
	return calls
}

var (
	aiLevel        = regexp.MustCompile(`(?i)ailevel`)
	withoutAILevel = regexp.MustCompile(`(?i)!\s*ailevel|ailevel\s*(=\s*0|<\s*1|<=\s*0)`)
)

// asksForComputer reports a controller that needs an AILevel in every way it can run.
func asksForComputer(ctrl cns.Controller) bool {
	if slices.ContainsFunc(ctrl.TriggerAll, asksForAILevel) {
		return true
	}
	if len(ctrl.TriggerGroups) == 0 {
		return false
	}
	for _, group := range ctrl.TriggerGroups {
		if !slices.ContainsFunc(group, asksForAILevel) {
			return false
		}
	}
	return true
}

func asksForAILevel(trigger string) bool {
	return aiLevel.MatchString(trigger) && !withoutAILevel.MatchString(trigger) && !strings.Contains(trigger, "||")
}

var (
	commandTrigger = regexp.MustCompile(`(?i)command\s*=\s*"([^"]+)"`)
	stateTrigger   = regexp.MustCompile(`(?i)(?:^|[^v])stateno\s*=\s*(\d+|\[\s*\d+\s*,\s*\d+)`)
)

// commandsAndStates are the commands and the states a controller's triggers name.
func commandsAndStates(ctrl cns.Controller) (commands []string, states []stateRange) {
	lines := slices.Clone(ctrl.TriggerAll)
	for _, group := range ctrl.TriggerGroups {
		lines = append(lines, group...)
	}
	for _, line := range lines {
		for _, found := range commandTrigger.FindAllStringSubmatch(line, -1) {
			commands = append(commands, found[1])
		}
		for _, found := range stateTrigger.FindAllStringSubmatch(line, -1) {
			ends := literals(found[1])
			states = append(states, stateRange{ends[0], ends[len(ends)-1]})
		}
	}
	return commands, states
}

func commandsOf(calls map[int][]controllerCall) map[string]bool {
	names := map[string]bool{}
	for _, stateCalls := range calls {
		for _, call := range stateCalls {
			for _, name := range call.commands {
				names[name] = names[name] || !call.computerOnly
			}
		}
	}
	return names
}

// leadsOf are the ways into each state that a command opens, from the negative states or
// from the state that listens to it.
func leadsOf(calls map[int][]controllerCall) map[int][]lead {
	leads := map[int][]lead{}
	for state, stateCalls := range calls {
		for _, call := range stateCalls {
			if call.kind != "changestate" || len(call.commands) == 0 || call.computerOnly {
				continue
			}
			during := call.during
			if state >= 0 {
				during = []stateRange{{state, state}}
			}
			for _, target := range literals(call.values["value"]) {
				leads[target] = append(leads[target], lead{during: during, commands: call.commands})
			}
		}
	}
	return leads
}

// statesNamed are the parameters that name a state, by controller, and who enters it.
var statesNamed = map[string]map[string]Access{
	"changestate": {"value": AccessPlayer},
	"selfstate":   {"value": AccessPlayer},
	"helper":      {"stateno": AccessHelper},
	"targetstate": {"value": AccessVictim},
	"hitdef":      {"p1stateno": AccessPlayer, "p2stateno": AccessVictim},
	"reversaldef": {"p1stateno": AccessPlayer, "p2stateno": AccessVictim},
	"projectile":  {"p1stateno": AccessPlayer, "p2stateno": AccessVictim},
	"hitoverride": {"stateno": AccessPlayer},
}

// accessOf follows the controllers from the states a fighter is always in: the
// negative ones and those of the stances, the guard and the hits.
func accessOf(calls map[int][]controllerCall) map[int]Access {
	access := map[int]Access{}
	var open []int
	enter := func(state int, how Access) {
		_, exists := calls[state]
		if exists && how > access[state] {
			access[state] = how
			open = append(open, state)
		}
	}
	for state := range calls {
		if !isMoveState(state) {
			enter(state, AccessPlayer)
		}
	}
	for len(open) > 0 {
		state := open[0]
		open = open[1:]
		for _, call := range calls[state] {
			for parameter, how := range statesNamed[call.kind] {
				// Whoever is in this state enters the next one: a helper's ChangeState is a helper's.
				entered := min(how, access[state])
				if how < AccessPlayer {
					entered = how
				}
				if call.computerOnly {
					entered = min(entered, AccessComputer)
				}
				for _, target := range literals(call.values[parameter]) {
					enter(target, entered)
				}
			}
		}
	}
	return access
}

var wholeNumber = regexp.MustCompile(`\d+`)

// literals are the whole numbers written in an expression: the state it names,
// or those an ifelse chooses from.
func literals(expression string) []int {
	var numbers []int
	for _, text := range wholeNumber.FindAllString(expression, -1) {
		number, err := strconv.Atoi(text)
		if err == nil {
			numbers = append(numbers, number)
		}
	}
	return numbers
}
