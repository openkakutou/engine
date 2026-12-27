package differential

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/openkakutou/character"
	"github.com/openkakutou/engine/v2"
)

// CharacterCoverage is what the matches show of a character.
type CharacterCoverage struct {
	Def   string
	Moves Moves
	// Entered are the matches in which a player was in each attack state, by state.
	Entered map[int][]string
	// Touched are those in which the attack touched someone in that state.
	Touched map[int][]string
}

// Coverage is what a set of matches shows: the attacks of each character and
// the situations met, each with the matches that show it.
type Coverage struct {
	Matches    int
	Characters map[string]*CharacterCoverage
	Situations map[string][]string
}

// situations are what a fight goes through, in the order of the report.
var situations = []string{
	"KO", "several rounds", "time over", "simul", "tag", "turns", "computer player",
	"standing fighter hit", "crouching fighter hit", "fighter hit in the air", "attack guarded", "guarded standing", "guarded crouching", "guarded in the air",
	"helper", "projectile", "explod", "sound",
}

// MeasureCoverage reads the traces of the matches in the folders of dirs (a
// store, or testdata/differential). A match with a character this machine does
// not have is an error: its share cannot be told.
func MeasureCoverage(dirs []string, referenceDir string) (*Coverage, error) {
	coverage := &Coverage{Characters: map[string]*CharacterCoverage{}, Situations: map[string][]string{}}
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			match := filepath.Join(dir, entry.Name())
			_, err := os.Stat(filepath.Join(match, matchFile))
			if err != nil {
				continue
			}
			err = coverage.add(match, referenceDir)
			if err != nil {
				return nil, err
			}
		}
	}
	if coverage.Matches == 0 {
		return nil, fmt.Errorf("no match in %s", strings.Join(dirs, ", "))
	}
	return coverage, nil
}

// add reads one match folder.
func (c *Coverage) add(dir, referenceDir string) error {
	m, err := LoadMatch(dir)
	if err != nil {
		return err
	}
	frames, err := matchTrace(dir)
	if err != nil {
		return err
	}
	for _, def := range m.Characters() {
		err := c.addCharacter(m, def, referenceDir)
		if err != nil {
			return err
		}
	}
	c.Matches++
	name := filepath.Base(dir)
	for situation := range situationsOf(m, frames) {
		c.Situations[situation] = append(c.Situations[situation], name)
	}
	for _, frame := range frames {
		for player, fighter := range frame.P {
			c.Characters[playerCharacter(m, player)].see(fighter, name)
		}
	}
	return nil
}

func (c *Coverage) addCharacter(m Match, def, referenceDir string) error {
	if c.Characters[def] != nil {
		return nil
	}
	moves, err := loadMoves(m, def, referenceDir)
	if err != nil {
		return err
	}
	c.Characters[def] = &CharacterCoverage{Def: def, Moves: moves, Entered: map[int][]string{}, Touched: map[int][]string{}}
	return nil
}

func loadMoves(m Match, def, referenceDir string) (Moves, error) {
	path, err := m.characterPath(def, referenceDir)
	if err != nil {
		return Moves{}, err
	}
	ch, err := character.Load(path)
	if err != nil {
		return Moves{}, fmt.Errorf("loading %s: %w", def, err)
	}
	prog, _, err := engine.LoadFighterProgram(ch, path, referenceDir)
	if err != nil {
		return Moves{}, fmt.Errorf("loading the states of %s: %w", def, err)
	}
	return movesOf(ch, prog), nil
}

// playerCharacter is the character of a trace's player; a Turns match shows two
// at a time, taken for the first of each side.
func playerCharacter(m Match, player int) string {
	return m.Characters()[player]
}

func (c *CharacterCoverage) see(fighter Fighter, match string) {
	_, isAttack := slices.BinarySearch(c.Moves.Attacks, fighter.StateNo)
	if !isAttack {
		return
	}
	c.Entered[fighter.StateNo] = withMatch(c.Entered[fighter.StateNo], match)
	if fighter.MoveContact > 0 {
		c.Touched[fighter.StateNo] = withMatch(c.Touched[fighter.StateNo], match)
	}
}

func withMatch(matches []string, match string) []string {
	if len(matches) > 0 && matches[len(matches)-1] == match {
		return matches
	}
	return append(matches, match)
}

// situationsOf is what the match goes through.
func situationsOf(m Match, frames []Frame) map[string]bool {
	seen := map[string]bool{}
	for _, mode := range m.TModes() {
		if mode != "" {
			seen[mode] = true
		}
	}
	if m.AI[0] > 0 || m.AI[1] > 0 {
		seen["computer player"] = true
	}
	inFight := false
	knockedOut := false
	for i, frame := range frames {
		if frame.RoundState == 2 {
			inFight, knockedOut = true, false
		}
		for player, fighter := range frame.P {
			if frame.RoundState >= 2 && fighter.Life <= 0 {
				seen["KO"], knockedOut = true, true
			}
			seeHit(seen, frames, i, player, fighter)
		}
		if frame.Detail != nil {
			seen["helper"] = seen["helper"] || len(frame.Detail.Helpers) > 0
			seen["projectile"] = seen["projectile"] || len(frame.Detail.Projectiles) > 0
			seen["explod"] = seen["explod"] || len(frame.Detail.Explods) > 0
			seen["sound"] = seen["sound"] || len(frame.Detail.Sounds) > 0
		}
		if frame.RoundState == 3 && inFight && !knockedOut && m.Time > 0 {
			seen["time over"] = true
		}
		if inFight && frame.RoundState < 2 {
			seen["several rounds"] = true
		}
	}
	maps.DeleteFunc(seen, func(_ string, met bool) bool { return !met })
	return seen
}

// guardStates are the first and last states of a fighter that guards a hit.
const firstGuardHitState, lastGuardHitState = 150, 155

// seeHit notes the stance of a fighter the tick it is hit or guards: the one it
// had the tick before.
func seeHit(seen map[string]bool, frames []Frame, i, player int, fighter Fighter) {
	if i == 0 || player >= len(frames[i-1].P) {
		return
	}
	before := frames[i-1].P[player]
	guards := func(state int) bool { return state >= firstGuardHitState && state <= lastGuardHitState }
	if guards(fighter.StateNo) && !guards(before.StateNo) {
		seen["attack guarded"] = true
		seen[map[string]string{"S": "guarded standing", "C": "guarded crouching", "A": "guarded in the air"}[fighter.StateType]] = true
		return
	}
	if fighter.MoveType != "H" || before.MoveType == "H" || guards(fighter.StateNo) {
		return
	}
	stance := map[string]string{"S": "standing fighter hit", "C": "crouching fighter hit", "A": "fighter hit in the air"}[before.StateType]
	if stance != "" {
		seen[stance] = true
	}
}

// CoverageCount is how many of a character's attacks are shown.
type CoverageCount struct {
	Entered, Touched, Attacks int
}

// Percent is the share of the attacks entered.
func (n CoverageCount) Percent() float64 {
	if n.Attacks == 0 {
		return 0
	}
	return 100 * float64(n.Entered) / float64(n.Attacks)
}

// Count counts the attacks of a character that a filter keeps.
func (c *CharacterCoverage) Count(kept func(state int) bool) CoverageCount {
	var count CoverageCount
	for _, state := range c.Moves.Attacks {
		if !kept(state) {
			continue
		}
		count.Attacks++
		if len(c.Entered[state]) > 0 {
			count.Entered++
		}
		if len(c.Touched[state]) > 0 {
			count.Touched++
		}
	}
	return count
}

// Usual keeps the attacks numbered 200 to 4999, Special those of them numbered 1000 and more.
func Usual(state int) bool { return state < firstHitState }

func Special(state int) bool { return state >= 1000 && Usual(state) }

// ByPlayer keeps the attacks the player's own controllers lead to.
func (c *CharacterCoverage) ByPlayer(state int) bool {
	return c.Moves.Access[state] == AccessPlayer
}

// Total sums a count over the characters.
func (c *Coverage) Total(count func(*CharacterCoverage) CoverageCount) CoverageCount {
	var total CoverageCount
	for _, character := range c.Characters {
		one := count(character)
		total.Entered += one.Entered
		total.Touched += one.Touched
		total.Attacks += one.Attacks
	}
	return total
}

// Added is what only one match shows: attacks "<character> <state>" and situations.
func (c *Coverage) Added(match string) []string {
	var added []string
	only := func(matches []string) bool { return len(matches) == 1 && matches[0] == match }
	for def, character := range c.Characters {
		for state, matches := range character.Entered {
			if only(matches) {
				added = append(added, fmt.Sprintf("%s: attack %d entered", def, state))
			}
		}
		for state, matches := range character.Touched {
			if only(matches) {
				added = append(added, fmt.Sprintf("%s: attack %d touches", def, state))
			}
		}
	}
	for situation, matches := range c.Situations {
		if only(matches) {
			added = append(added, "situation: "+situation)
		}
	}
	slices.Sort(added)
	return added
}

// Write prints the report: a line for each character, the least shown first, the
// totals, then the situations.
func (c *Coverage) Write(w io.Writer) error {
	report := &strings.Builder{}
	defs := slices.Collect(maps.Keys(c.Characters))
	slices.SortFunc(defs, func(a, b string) int {
		return cmp.Or(cmp.Compare(c.Characters[a].Count(Usual).Percent(), c.Characters[b].Count(Usual).Percent()), cmp.Compare(a, b))
	})
	fmt.Fprintln(report, "attacks 200 to 4999 entered/defined | all those the player's own controllers lead to: entered, touching/defined | character")
	for _, def := range defs {
		character := c.Characters[def]
		every, own := character.Count(Usual), character.Count(character.ByPlayer)
		fmt.Fprintf(report, "%4d/%-4d %3.0f%% | %4d, %4d/%-4d %3.0f%% | %s\n", every.Entered, every.Attacks, every.Percent(), own.Entered, own.Touched, own.Attacks, own.Percent(), def)
	}
	unseen := 0
	for _, character := range c.Characters {
		if character.Count(Usual).Entered == 0 {
			unseen++
		}
	}
	every := c.Total(func(one *CharacterCoverage) CoverageCount { return one.Count(Usual) })
	special := c.Total(func(one *CharacterCoverage) CoverageCount { return one.Count(Special) })
	own := c.Total(func(one *CharacterCoverage) CoverageCount { return one.Count(one.ByPlayer) })
	fmt.Fprintf(report, "%d matches, %d characters, %d with no attack entered\n", c.Matches, len(defs), unseen)
	fmt.Fprintf(report, "attacks 200 to 4999: %d of %d (%.0f%%), 1000 to 4999: %d of %d (%.0f%%)\n", every.Entered, every.Attacks, every.Percent(), special.Entered, special.Attacks, special.Percent())
	fmt.Fprintf(report, "all the attacks the player's own controllers lead to: %d of %d (%.0f%%), %d of them touching\n", own.Entered, own.Attacks, own.Percent(), own.Touched)
	for _, access := range []Access{AccessHelper, AccessVictim, AccessComputer, AccessNone} {
		others := c.Total(func(one *CharacterCoverage) CoverageCount {
			return one.Count(func(state int) bool { return one.Moves.Access[state] == access })
		})
		fmt.Fprintf(report, "attacks of the others, %s: %d\n", accessNames[access], others.Attacks)
	}
	for _, situation := range situations {
		fmt.Fprintf(report, "%s: %d matches\n", situation, len(c.Situations[situation]))
	}
	_, err := io.WriteString(w, report.String())
	return err
}

// accessNames say how a state is entered, in the report of a character.
var accessNames = map[Access]string{
	AccessNone: "no controller names it", AccessComputer: "the computer only", AccessVictim: "another fighter is put in it",
	AccessHelper: "a helper only", AccessPlayer: "the player",
}

// WriteCharacter prints each attack of a character: who enters it, and in which matches.
func (c *Coverage) WriteCharacter(w io.Writer, def string) error {
	character := c.Characters[def]
	if character == nil {
		return fmt.Errorf("%s plays in no match", def)
	}
	report := &strings.Builder{}
	for _, state := range character.Moves.Attacks {
		fmt.Fprintf(report, "%d: %s; entered in %d matches, touching in %d\n", state, accessNames[character.Moves.Access[state]], len(character.Entered[state]), len(character.Touched[state]))
	}
	_, err := io.WriteString(w, report.String())
	return err
}
