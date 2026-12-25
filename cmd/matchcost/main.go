// Command matchcost plays characters against themselves, both driven by the
// engine's computer, and says what a tick costs in CPU time; with -digests it
// writes the digest of the whole state after every tick instead, so that two
// versions of the engine can be compared match by match (docs/tick-cost.md).
//
//	go run ./cmd/matchcost -reference testdata/reference CHAR.def...
//
// It builds for GOOS=js GOARCH=wasm too, for Node.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/pprof"
	"time"

	"github.com/openkakutou/engine/v2/samematch"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "matchcost:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("matchcost", flag.ContinueOnError)
	reference := flags.String("reference", "testdata/reference", "the directory of the common states (data/)")
	ticks := flags.Int("ticks", 1800, "ticks a match is played")
	warm := flags.Int("warm", 300, "first ticks left out of the cost")
	digests := flags.Bool("digests", false, "write the digest of every tick instead of the cost")
	profile := flags.String("cpuprofile", "", "write a CPU profile of the matches to this file")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() == 0 {
		return fmt.Errorf("no character .def given")
	}
	if !*digests && *ticks <= *warm {
		return fmt.Errorf("%d ticks, all of them left out by -warm %d", *ticks, *warm)
	}
	lines := bufio.NewWriter(out)
	defer lines.Flush()
	for _, def := range flags.Args() {
		match, err := samematch.NewComputerMatch(def, *reference)
		if err != nil {
			fmt.Fprintf(lines, "%s\trefused: %v\n", def, err)
			continue
		}
		if *digests {
			writeDigests(lines, def, match, *ticks)
			continue
		}
		if err := writeCost(lines, def, match, *warm, *ticks, *profile); err != nil {
			return err
		}
	}
	return nil
}

func writeDigests(out io.Writer, def string, match *samematch.ComputerMatch, ticks int) {
	fmt.Fprintf(out, "%s\t", def)
	for tick := 1; tick <= ticks; tick++ {
		if err := match.Step(); err != nil {
			fmt.Fprintf(out, " stopped at tick %d: %v", tick, err)
			break
		}
		fmt.Fprintf(out, "%08x", match.Digest())
	}
	fmt.Fprintln(out)
}

func writeCost(out io.Writer, def string, match *samematch.ComputerMatch, warm, ticks int, profile string) error {
	if err := play(match, warm); err != nil {
		return fmt.Errorf("%s: %w", def, err)
	}
	if profile != "" {
		file, err := os.Create(profile)
		if err != nil {
			return err
		}
		defer file.Close()
		if err := pprof.StartCPUProfile(file); err != nil {
			return err
		}
		defer pprof.StopCPUProfile()
	}
	before, err := cpuTime()
	if err != nil {
		return err
	}
	if err := play(match, ticks-warm); err != nil {
		return fmt.Errorf("%s: %w", def, err)
	}
	after, err := cpuTime()
	if err != nil {
		return err
	}
	perTick := (after - before) / time.Duration(ticks-warm)
	fmt.Fprintf(out, "%s\t%.4f ms\n", def, float64(perTick)/float64(time.Millisecond))
	return nil
}

func play(match *samematch.ComputerMatch, ticks int) error {
	for tick := 1; tick <= ticks; tick++ {
		if err := match.Step(); err != nil {
			return fmt.Errorf("tick %d: %w", tick, err)
		}
	}
	return nil
}
