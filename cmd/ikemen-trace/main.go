// Command ikemen-trace is the tooling of the differential comparison with
// Ikemen GO (docs/differential.md).
//
//	ikemen-trace replay -match DIR -out FILE
//	ikemen-trace extract -in STDOUT -out ikemen.jsonl [-frames N]
//	ikemen-trace setup -match DIR -ikemen DIR
//	ikemen-trace compare [-ref DIR] [-update-baseline [-allow-lower]] MATCHDIR...
//	ikemen-trace check [-ref DIR] STOREDIR
//	ikemen-trace new -match DIR -p1 DEF -p2 DEF [-seed N] [-idle N] [-frames N]
//	ikemen-trace install -match DIR -ikemen DIR
//	ikemen-trace checksums -match DIR -out DIR
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/openkakutou/engine/v2/differential"
)

const usage = `usage:
  ikemen-trace replay -match DIR -out FILE
  ikemen-trace extract -in STDOUT -out FILE [-frames N]
  ikemen-trace setup -match DIR -ikemen DIR
  ikemen-trace compare [-ref DIR] [-update-baseline [-allow-lower]] MATCHDIR...
  ikemen-trace check [-ref DIR] STOREDIR
  ikemen-trace new -match DIR -p1 DEF -p2 DEF [-seed N] [-idle N] [-frames N]
  ikemen-trace install -match DIR -ikemen DIR
  ikemen-trace checksums -match DIR -out DIR`

var errUsage = errors.New(usage)

func main() {
	err := run(os.Args[1:], os.Stdout)
	if err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, "ikemen-trace:", err)
	if errors.Is(err, errUsage) {
		os.Exit(2)
	}
	os.Exit(1)
}

// run is the command: args without the program name, results on stdout.
func run(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errUsage
	}
	switch args[0] {
	case "replay":
		return runReplay(args[1:], stdout)
	case "extract":
		return runExtract(args[1:])
	case "setup":
		return runSetup(args[1:], stdout)
	case "compare":
		return runCompare(args[1:], stdout)
	case "check":
		return runCheck(args[1:], stdout)
	case "new":
		return runNew(args[1:])
	case "install":
		return runInstall(args[1:])
	case "checksums":
		return runChecksums(args[1:])
	}
	return errUsage
}

func newFlags(name string) *flag.FlagSet {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	return flags
}

// runReplay writes the match's .replay file and prints its frame count.
func runReplay(args []string, stdout io.Writer) error {
	flags := newFlags("replay")
	matchDir := flags.String("match", "", "match folder (match.json, inputs.txt)")
	out := flags.String("out", "", "the .replay file to write")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if *matchDir == "" || *out == "" {
		return fmt.Errorf("%w: replay needs -match and -out", errUsage)
	}
	m, err := differential.LoadMatch(*matchDir)
	if err != nil {
		return err
	}
	replay := differential.EncodeReplay(m.Script, m.Seed, m.Syncs...)
	if err := os.WriteFile(*out, replay, 0o644); err != nil {
		return fmt.Errorf("writing replay: %w", err)
	}
	_, err = fmt.Fprintln(stdout, len(m.Script))
	return err
}

// runSetup checks an unpacked Ikemen GO against the match (its stage and
// round timings) and prints what the recorder passes to it, key=value lines:
// p1 to p4 (the players the match has), stage, tmode1 and tmode2 for a team
// match, rounds when it plays several, time when its rounds have one, and life1, life2, ai1 and ai2 for the
// fighters that have one.
func runSetup(args []string, stdout io.Writer) error {
	flags := newFlags("setup")
	matchDir := flags.String("match", "", "match folder (match.json, inputs.txt)")
	ikemenDir := flags.String("ikemen", "", "the unpacked Ikemen GO folder")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if *matchDir == "" || *ikemenDir == "" {
		return fmt.Errorf("%w: setup needs -match and -ikemen", errUsage)
	}
	m, err := differential.LoadMatch(*matchDir)
	if err != nil {
		return err
	}
	setup, err := differential.CheckSetup(m, *ikemenDir)
	if err != nil {
		return err
	}
	for player, def := range setup.Players {
		if def != "" {
			fmt.Fprintf(stdout, "p%d=%s\n", player+1, def)
		}
	}
	fmt.Fprintf(stdout, "stage=%s\n", setup.Stage)
	if m.IsTeam() {
		fmt.Fprintf(stdout, "tmode1=%d\ntmode2=%d\n", setup.TMode[0], setup.TMode[1])
	}
	if m.Rounds > 1 {
		fmt.Fprintf(stdout, "rounds=%d\n", m.Rounds)
	}
	if m.Time > 0 {
		fmt.Fprintf(stdout, "time=%d\n", m.Time)
	}
	for player, life := range [2]int{m.P1Life, m.P2Life} {
		if life > 0 {
			fmt.Fprintf(stdout, "life%d=%d\n", player+1, life)
		}
	}
	for player, level := range m.AI {
		if level > 0 {
			fmt.Fprintf(stdout, "ai%d=%d\n", player+1, level)
		}
	}
	return nil
}

// runExtract turns Ikemen GO's standard output into a trace; with -frames it
// fails unless the output holds exactly that many frames.
func runExtract(args []string) error {
	flags := newFlags("extract")
	in := flags.String("in", "", "Ikemen GO's standard output")
	out := flags.String("out", "", "the trace to write (ikemen.jsonl)")
	want := flags.Int("frames", 0, "the number of frames the output must hold (0: any)")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if *in == "" || *out == "" {
		return fmt.Errorf("%w: extract needs -in and -out", errUsage)
	}
	src, err := os.Open(*in)
	if err != nil {
		return err
	}
	defer src.Close()
	frames, err := differential.ParseStdout(src)
	if err != nil {
		return fmt.Errorf("%s: %w", *in, err)
	}
	if *want != 0 && len(frames) != *want {
		return fmt.Errorf("%s holds %d frames, the script has %d", *in, len(frames), *want)
	}
	return differential.WriteTraceFile(*out, frames)
}

// runCompare prints each match's report line; with -update-baseline it
// writes the figures to baseline.json, refusing to lower one unless
// -allow-lower is given.
func runCompare(args []string, stdout io.Writer) error {
	flags := newFlags("compare")
	ref := flags.String("ref", filepath.Join("testdata", "reference"), "folder standing for Ikemen GO's data/")
	update := flags.Bool("update-baseline", false, "write each match's figures to its baseline.json")
	allowLower := flags.Bool("allow-lower", false, "with -update-baseline: accept a figure lower than the baseline's")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if flags.NArg() == 0 {
		return fmt.Errorf("%w: compare needs at least one match folder", errUsage)
	}
	for _, dir := range flags.Args() {
		res, err := differential.CompareMatch(dir, *ref)
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "%s: %s\n", filepath.Base(dir), res)
		if *update {
			if err := updateBaseline(dir, res, *allowLower); err != nil {
				return err
			}
		}
	}
	return nil
}

func updateBaseline(dir string, res differential.Result, allowLower bool) error {
	next := differential.Baseline{IdenticalFrames: res.IdenticalFrames, MatchingFrames: res.MatchingFrames}
	current, ok, err := differential.ReadBaseline(dir)
	if err != nil {
		return err
	}
	lowers := ok && (next.IdenticalFrames < current.IdenticalFrames || next.MatchingFrames < current.MatchingFrames)
	if lowers && !allowLower {
		return fmt.Errorf("%s: the baseline would go down from %+v to %+v: a regression? if it is meant, add -allow-lower", dir, current, next)
	}
	return differential.WriteBaseline(dir, next)
}
