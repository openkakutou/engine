package main

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/openkakutou/engine/v2/differential"
)

// runCoverage prints what the matches of one or several stores show of their
// characters and of a fight, what only one match shows with -adds, or the attacks of
// one character with -character.
func runCoverage(args []string, stdout io.Writer) error {
	flags := newFlags("coverage")
	ref := flags.String("ref", filepath.Join("testdata", "reference"), "folder standing for Ikemen GO's data/")
	adds := flags.String("adds", "", "a match of the stores: print what no other match shows")
	def := flags.String("character", "", "a character of the matches: print each of its attacks")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if flags.NArg() == 0 {
		return fmt.Errorf("%w: coverage needs at least one store folder", errUsage)
	}
	coverage, err := differential.MeasureCoverage(flags.Args(), *ref)
	if err != nil {
		return err
	}
	switch {
	case *adds != "":
		return printAdded(coverage, *adds, stdout)
	case *def != "":
		return coverage.WriteCharacter(stdout, *def)
	}
	return coverage.Write(stdout)
}

func printAdded(coverage *differential.Coverage, match string, stdout io.Writer) error {
	added := coverage.Added(match)
	for _, line := range added {
		fmt.Fprintln(stdout, line)
	}
	_, err := fmt.Fprintf(stdout, "%s adds %d\n", match, len(added))
	return err
}

// runBuild writes matches made to show the moves of a character, ready to be recorded.
func runBuild(args []string, stdout io.Writer) error {
	flags := newFlags("build")
	ref := flags.String("ref", filepath.Join("testdata", "reference"), "folder standing for Ikemen GO's data/")
	store := flags.String("store", filepath.Join("testdata", "collection"), "the folder to write the matches in")
	name := flags.String("name", "", "what the names of the matches begin with")
	p1 := flags.String("p1", "", "the character's .def, as in match.json")
	p2 := flags.String("p2", "chars/kfm/kfm.def", "the .def its moves are made on")
	seed := flags.Int("seed", 1234, "the seed of the matches")
	matches := flags.Int("matches", 4, "the most matches, one with little life apart")
	ticks := flags.Int("ticks", 3600, "the length of a match")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if *name == "" || *p1 == "" {
		return fmt.Errorf("%w: build needs -name and -p1", errUsage)
	}
	dirs, err := differential.BuildMatches(differential.BuildOptions{
		Dir: *store, Name: *name, P1: *p1, P2: *p2, ReferenceDir: *ref, Seed: int32(*seed), Matches: *matches, Ticks: *ticks,
	}, stdout)
	for _, dir := range dirs {
		fmt.Fprintln(stdout, dir)
	}
	return err
}
