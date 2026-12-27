package main

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"

	"github.com/openkakutou/engine/v2/differential"
)

var errStoreFailed = errors.New("a match of the store is not what its baseline says")

// runCheck plays the matches of a store and prints what came of them; it
// fails when one is not what its baseline says.
func runCheck(args []string, stdout io.Writer) error {
	flags := newFlags("check")
	ref := flags.String("ref", filepath.Join("testdata", "reference"), "folder standing for Ikemen GO's data/")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if flags.NArg() != 1 {
		return fmt.Errorf("%w: check needs one store folder", errUsage)
	}
	report, err := differential.CheckStore(flags.Arg(0), *ref, differential.EveryMatch)
	if err != nil {
		return err
	}
	if err := report.Write(stdout); err != nil {
		return err
	}
	if report.Failed() {
		return errStoreFailed
	}
	return nil
}

// runNew writes a match folder of random inputs, ready to be recorded.
func runNew(args []string) error {
	flags := newFlags("new")
	dir := flags.String("match", "", "the match folder to make")
	p1 := flags.String("p1", "", "P1's .def: under chars/ (testdata/reference), or in the chars folder of the collection")
	p2 := flags.String("p2", "chars/kfm/kfm.def", "P2's .def")
	seed := flags.Int("seed", 1234, "the seed of the match and of its inputs")
	idle := flags.Int("idle", 210, "the frames without input before the fight")
	frames := flags.Int("frames", 1100, "the frames with inputs, of each part in a Turns match")
	p3 := flags.String("p3", "", "P1's partner, in a team match")
	p4 := flags.String("p4", "", "P2's partner")
	mode := flags.String("tmode", "", "the team mode of both sides: simul, tag or turns")
	seconds := flags.Int("time", 0, "the time of a round, 0 for none that runs out")
	level := flags.Int("ai2", 0, "the level of the computer that plays P2, 0 for random inputs")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if *dir == "" || *p1 == "" {
		return fmt.Errorf("%w: new needs -match and -p1", errUsage)
	}
	players := []string{*p1, *p2}
	if *p3 != "" || *p4 != "" {
		players = append(players, *p3, *p4)
	}
	return differential.RandomMatch{Players: players, Mode: *mode, Seed: int32(*seed), Idle: *idle, Frames: *frames, Time: *seconds, AI: *level}.Write(*dir)
}

// runInstall copies the match's characters of the collection into an unpacked
// Ikemen GO.
func runInstall(args []string) error {
	flags := newFlags("install")
	matchDir := flags.String("match", "", "match folder (match.json, inputs.txt)")
	ikemenDir := flags.String("ikemen", "", "the unpacked Ikemen GO folder")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if *matchDir == "" || *ikemenDir == "" {
		return fmt.Errorf("%w: install needs -match and -ikemen", errUsage)
	}
	m, err := differential.LoadMatch(*matchDir)
	if err != nil {
		return err
	}
	return differential.InstallContent(m, *ikemenDir)
}

// runChecksums records the characters of the collection a match is played with.
func runChecksums(args []string) error {
	flags := newFlags("checksums")
	matchDir := flags.String("match", "", "match folder (match.json, inputs.txt)")
	out := flags.String("out", "", "the folder to write them in")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if *matchDir == "" || *out == "" {
		return fmt.Errorf("%w: checksums needs -match and -out", errUsage)
	}
	m, err := differential.LoadMatch(*matchDir)
	if err != nil {
		return err
	}
	return differential.WriteChecksums(*out, m)
}
