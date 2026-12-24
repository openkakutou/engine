package input

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/engine/v2/match"
)

// corpusCmdDir is the local real-file corpus (~/workspace/ikemen-quick-versus),
// whose files cannot be committed; the test is skipped where it is absent.
func corpusCmdDir(t *testing.T) string {
	t.Helper()
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home directory")
	}
	dir := filepath.Join(home, "workspace", "ikemen-quick-versus", "chars")
	if _, err := os.Stat(dir); err != nil {
		t.Skip("corpus not found")
	}
	return dir
}

// oldMatcher is the matcher before the "~" and ">" semantics (decisions 006
// and 028): the modifiers stripped from a step, then matched as a press, or a
// hold with "/". It stays here to list what the new semantics change.
type oldStep struct {
	hold, dollar bool
	hasDir       bool
	dirs         directionSet
	buttons      []string
}

func oldParse(input string) []oldStep {
	var steps []oldStep
	for _, tok := range strings.Split(input, ",") {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		prefix := tok[:len(tok)-len(strings.TrimLeft(tok, "~$/>"))]
		tok = strings.TrimLeft(tok, "~$/>")
		s := oldStep{hold: strings.Contains(prefix, "/"), dollar: strings.Contains(prefix, "$")}
		for _, part := range strings.Split(tok, "+") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			if d, ok := directionCodes[part]; ok {
				s.hasDir = true
				s.dirs = directionSet{s.dirs.up || d.up, s.dirs.down || d.down, s.dirs.back || d.back, s.dirs.forward || d.forward}
				continue
			}
			s.buttons = append(s.buttons, strings.ToLower(part))
		}
		steps = append(steps, s)
	}
	return steps
}

type oldKeys struct {
	dirs, prevDirs       directionSet
	buttons, prevButtons map[string]bool
}

func oldDirsHeld(s oldStep, held directionSet) bool {
	if !s.dollar {
		return s.dirs == held
	}
	return (!s.dirs.up || held.up) && (!s.dirs.down || held.down) &&
		(!s.dirs.forward || held.forward) && (!s.dirs.back || held.back)
}

func oldMatches(s oldStep, k oldKeys) bool {
	if s.hasDir {
		if !oldDirsHeld(s, k.dirs) || (!s.hold && oldDirsHeld(s, k.prevDirs)) {
			return false
		}
	}
	for _, b := range s.buttons {
		if !k.buttons[b] || (!s.hold && k.prevButtons[b]) {
			return false
		}
	}
	return true
}

func oldDirToButton(cur, next oldStep) bool {
	if next.hold || len(cur.buttons) > 0 {
		return false
	}
	return !(cur.hasDir && next.hasDir && cur.dirs == next.dirs)
}

// oldRun runs seq through the old matcher and reports whether the command
// completed at any tick.
func oldRun(input string, window int, seq []TickInput) bool {
	steps := oldParse(input)
	if len(steps) == 0 {
		return false
	}
	var step, start int
	var prevDirs directionSet
	var prevButtons map[string]bool
	commit := func(tick, matched int) bool {
		if matched == 0 {
			start = tick
		}
		step = matched + 1
		if step == len(steps) {
			step = 0
			return true
		}
		return false
	}
	for i, in := range seq {
		tick := i + 1
		k := oldKeys{dirs: in.resolve(match.FacingRight), prevDirs: prevDirs, buttons: in.Buttons, prevButtons: prevButtons}
		prevDirs, prevButtons = k.dirs, in.Buttons
		if step > 0 && tick-start > window {
			step = 0
		}
		done := false
		switch {
		case oldMatches(steps[step], k):
			done = commit(tick, step)
			for !done && step > 0 && oldDirToButton(steps[step-1], steps[step]) && oldMatches(steps[step], k) {
				done = commit(tick, step)
			}
		case step > 0 && oldMatches(steps[0], k):
			done = commit(tick, 0)
			for !done && step > 0 && oldDirToButton(steps[step-1], steps[step]) && oldMatches(steps[step], k) {
				done = commit(tick, step)
			}
		}
		if done {
			return true
		}
	}
	return false
}

// corpusScripts builds the fixed input scripts a command is run against, from
// its new-semantics steps: each step's keys are held, then let go.
type corpusScript struct {
	name                 string
	firstHold, hold, gap int
	noise                bool
}

var corpusScripts = []corpusScript{
	{"tap", 2, 2, 1, false},
	{"no gap", 2, 2, 0, false},
	{"long first hold", 45, 2, 1, false},
	{"noise between steps", 2, 2, 1, true},
}

func (sc corpusScript) ticks(steps []step) []TickInput {
	noiseButton := "m"
	used := map[string]bool{}
	for _, s := range steps {
		for _, b := range s.buttons {
			used[b.name] = true
		}
	}
	for _, b := range strings.Split(buttonLetters, "") {
		if !used[b] {
			noiseButton = b
			break
		}
	}
	var seq []TickInput
	for i, s := range steps {
		in := TickInput{Up: s.dirs.up, Down: s.dirs.down, Left: s.dirs.back, Right: s.dirs.forward}
		if len(s.buttons) > 0 {
			in.Buttons = map[string]bool{}
			for _, b := range s.buttons {
				in.Buttons[b.name] = true
			}
		}
		hold := sc.hold
		if i == 0 {
			hold = sc.firstHold
		}
		for n := 0; n < hold; n++ {
			seq = append(seq, in)
		}
		for n := 0; n < sc.gap; n++ {
			seq = append(seq, TickInput{})
		}
		if sc.noise && i < len(steps)-1 {
			seq = append(seq, TickInput{Buttons: map[string]bool{noiseButton: true}}, TickInput{})
		}
	}
	return append(seq, TickInput{}, TickInput{}, TickInput{})
}

func newRun(c cmd.Command, window int, seq []TickInput) bool {
	cf := cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: window, BufferTime: 1}, Commands: []cmd.Command{{Name: "c", Input: c.Input, Time: window}}}
	var st State
	for i, in := range seq {
		var act map[string]bool
		st, act = Step(st, i+1, match.FacingRight, in, cf)
		if act["c"] {
			return true
		}
	}
	return false
}

type corpusChange struct{ gained, lost []string }

// corpusReport accumulates the comparison of the old and current matchers.
type corpusReport struct {
	total, parsed, files, unsupported, noWindow int
	changes                                     map[string]*corpusChange // by command string
	commandCount                                map[string]int
}

func newCorpusReport() *corpusReport {
	return &corpusReport{changes: map[string]*corpusChange{}, commandCount: map[string]int{}}
}

// add runs every command of cf against the scripts with both matchers.
func (r *corpusReport) add(cf cmd.CommandFile) {
	r.files++
	for _, c := range cf.Commands {
		r.total++
		steps := parseSteps(c.Input)
		if len(steps) == 0 {
			continue
		}
		window := c.Time
		if window == 0 {
			window = cf.Defaults.Time
		}
		if window == 0 {
			// No Time and no [Defaults]: character/cmd leaves 0 where Ikemen GO
			// defaults to 15 (input.go:2726), the matcher's default as well.
			window = defaultCommandTime
		}
		if window < 1 {
			r.noWindow++
			continue
		}
		if !knownButtons(steps) {
			// Ikemen GO rejects the token (input.go:2354-2357); N, L, R and
			// "start" are not matched by this package either way.
			r.unsupported++
			continue
		}
		r.parsed++
		r.commandCount[c.Input]++
		for _, sc := range corpusScripts {
			seq := sc.ticks(steps)
			before, after := oldRun(c.Input, window, seq), newRun(c, window, seq)
			if before == after {
				continue
			}
			ch := r.changes[c.Input]
			if ch == nil {
				ch = &corpusChange{}
				r.changes[c.Input] = ch
			}
			if after {
				ch.gained = append(ch.gained, sc.name)
			} else {
				ch.lost = append(ch.lost, sc.name)
			}
		}
	}
}

// The commands of testdata/plain.cmd -- shapes with no "~", ">", charge or
// repeated step -- give the same result with the old and the current matcher
// on every script: the plain-command invariant, without the corpus.
func TestPlainCommandFixture_MatchesAsBeforeTheModifiers(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "plain.cmd"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cf, err := cmd.Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	r := newCorpusReport()
	r.add(cf)
	if r.parsed < 5 {
		t.Fatalf("only %d plain commands ran", r.parsed)
	}
	for in, ch := range r.changes {
		t.Errorf("%q changed: %+v", in, ch)
	}
}

// A regression guard plus a report, not a conformance check: every command of
// every real .cmd file of the corpus is run against four scripted input
// sequences with the matcher before the "~" and ">" semantics (kept in this
// file) and with the current one. It asserts only that a command with none of
// "~", ">" or a repeated step never changes, and lists (go test -v) the
// commands whose result does; whether those results are Ikemen GO's is what
// the matcher tests, derived from its source, pin.
func TestCorpus_RegressionGuardAndChangeReport(t *testing.T) {
	root := corpusCmdDir(t)
	r := newCorpusReport()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".cmd") {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer f.Close()
		cf, err := cmd.Parse(f)
		if err != nil {
			return nil
		}
		r.add(cf)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	total, parsed, files, unsupported, noWindow := r.total, r.parsed, r.files, r.unsupported, r.noWindow
	changes, commandCount := r.changes, r.commandCount
	type change = corpusChange
	if parsed == 0 {
		t.Fatal("the corpus holds no command")
	}

	inputs := make([]string, 0, len(changes))
	changedCommands, gainedCommands, lostCommands := 0, 0, 0
	for in, ch := range changes {
		inputs = append(inputs, in)
		changedCommands += commandCount[in]
		if len(ch.gained) > 0 {
			gainedCommands += commandCount[in]
		}
		if len(ch.lost) > 0 {
			lostCommands += commandCount[in]
		}
	}
	sort.Slice(inputs, func(i, j int) bool {
		if commandCount[inputs[i]] != commandCount[inputs[j]] {
			return commandCount[inputs[i]] > commandCount[inputs[j]]
		}
		return inputs[i] < inputs[j]
	})
	t.Logf("corpus: %d .cmd files, %d commands, %d skipped (a token no command string has), %d skipped (no recognition window), %d run (%d distinct strings), %d scripts each", files, total, unsupported, noWindow, parsed, len(commandCount), len(corpusScripts))
	t.Logf("match result changed for %d commands (%d distinct strings): %d match on a script they did not, %d no longer match on one", changedCommands, len(inputs), gainedCommands, lostCommands)
	kinds := classify(inputs, commandCount)
	names := make([]string, 0, len(kinds))
	for kind := range kinds {
		names = append(names, kind)
	}
	sort.Strings(names)
	for _, kind := range names {
		t.Logf("  changed commands with %s: %d", kind, kinds[kind])
	}
	logTop := func(title string, keep func(*change) bool) {
		t.Logf("%s:", title)
		shown := 0
		for _, in := range inputs {
			ch := changes[in]
			if !keep(ch) {
				continue
			}
			if shown == 12 {
				t.Logf("  ...")
				return
			}
			shown++
			t.Logf("  x%-3d %-30q now matches: %-18v no longer matches: %v", commandCount[in], in, uniq(ch.gained), uniq(ch.lost))
		}
	}
	logTop("most frequent strings that match on a script they did not", func(ch *change) bool { return len(ch.gained) > 0 })
	logTop("most frequent strings that no longer match on a script", func(ch *change) bool { return len(ch.lost) > 0 })

	for _, in := range inputs {
		if plainDistinct(in) && !writesSeveralKeys(in) {
			t.Errorf("%q has no \"~\", \">\" or repeated step yet its match result changed: %+v", in, changes[in])
		}
	}
}

// writesSeveralKeys reports a command string with a "+" part of several keys
// ("/$BD", "D DF"), of which only the first is read (firstKey): what it matched
// before is not what the old matcher, which read the whole part as one name, did.
func writesSeveralKeys(in string) bool {
	for _, tok := range strings.Split(in, ",") {
		for _, part := range strings.Split(tok, "+") {
			_, body := parsePrefix(strings.TrimSpace(part))
			if body != "" && firstKey(body) != body {
				return true
			}
		}
	}
	return false
}

// plainDistinct reports a command string with no "~", ">", charge, nor any
// two equal steps: the matchers can only differ on it through a model detail
// (Ikemen GO keeps every attempt of a sequence running, the old matcher one).
func plainDistinct(in string) bool {
	if strings.ContainsAny(in, "~>") {
		return false
	}
	seen := map[string]bool{}
	for _, tok := range strings.Split(in, ",") {
		tok = strings.TrimSpace(tok)
		if seen[tok] {
			return false
		}
		seen[tok] = true
	}
	return true
}

// knownButtons reports every button of steps one of the ten a command string
// can name.
func knownButtons(steps []step) bool {
	for _, s := range steps {
		for _, b := range s.buttons {
			if buttonIndex(b.name) < 0 {
				return false
			}
		}
	}
	return true
}

// classify counts the changed commands by the modifier that explains the
// change; a command with several is counted under each.
func classify(inputs []string, count map[string]int) map[string]int {
	out := map[string]int{}
	for _, in := range inputs {
		steps := parseSteps(in)
		if strings.ContainsAny(in, "~") {
			out["release (~)"] += count[in]
		}
		for _, s := range steps {
			if s.dirCharge > 1 {
				out["charge (~30B)"] += count[in]
				break
			}
		}
		if strings.Contains(in, ">") {
			out["strict (>)"] += count[in]
		}
		if len(steps) != len(oldParse(in)) {
			out["repeated direction (F, F)"] += count[in]
		}
	}
	return out
}

func uniq(names []string) string {
	seen := map[string]bool{}
	var out []string
	for _, n := range names {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return fmt.Sprint(out)
}
