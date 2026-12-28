package differential

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
)

// randomDirections are what a player holds in a random match, "" for nothing.
var randomDirections = []string{"U", "D", "L", "R", "UL", "UR", "DL", "DR", ""}

// randomMotions are the motions most special moves ask for, toward the right;
// the button comes with the last step.
var randomMotions = [][]string{
	{"D", "DR", "R"}, {"D", "DL", "L"}, {"R", "D", "DR"}, {"D", "DR", "R", "D", "DR", "R"}, {"R", "DR", "D", "DL", "L"},
}

// RandomMatch is a match of random inputs to make, on Ikemen GO's stage0 with its own
// fight.def's timings.
type RandomMatch struct {
	// Players are the .def paths of the two players, or of the four of a team match, P1 first.
	Players []string
	// Mode is the team mode of both sides, "" in a one-on-one match.
	Mode string
	Seed int32
	// Idle are the frames without inputs before the fight, Frames those with some: of each
	// part in a Turns match, whose members follow each other.
	Idle, Frames int
	// Time is the round's time in seconds and AI the level of P2's computer, 0 for none.
	Time, AI int
}

// turnsParts is the most rounds a Turns match of two against two has.
const turnsParts = 3

// Write makes the match folder. It refuses one that has a match.
func (r RandomMatch) Write(dir string) error {
	file := filepath.Join(dir, matchFile)
	_, err := os.Stat(file)
	if err == nil {
		return fmt.Errorf("%s is there already", file)
	}
	settings, err := r.settings()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	return errors.Join(
		os.WriteFile(file, append(raw, '\n'), 0o644),
		os.WriteFile(filepath.Join(dir, inputsFile), []byte(r.script()), 0o644))
}

func (r RandomMatch) settings() (map[string]any, error) {
	isTeam := len(r.Players) == MaxPlayers
	if (!isTeam && len(r.Players) != 2) || isTeam != (r.Mode != "") {
		return nil, fmt.Errorf("a match is of 2 players, or of %d and a team mode", MaxPlayers)
	}
	settings := map[string]any{
		"p1": r.Players[0], "p2": r.Players[1], "stage": "stages/stage0.def", "seed": r.Seed,
		"p1x": -70, "p2x": 70, "leftbound": -1000, "rightbound": 1000,
		"timings": map[string]int{"startWaitTime": 30, "ctrlTime": 50, "overTime": 300},
	}
	if isTeam {
		settings["p3"], settings["p4"], settings["p3x"], settings["p4x"] = r.Players[2], r.Players[3], -95, 95
		settings["tmode1"], settings["tmode2"] = r.Mode, r.Mode
	}
	if r.Time > 0 {
		settings["time"] = r.Time
	}
	if r.AI > 0 {
		settings["ai"] = [2]int{0, r.AI}
	}
	return settings, nil
}

// script is inputs.txt: the players hold a direction and some buttons for
// a few frames, and now and then P1 does a motion.
func (r RandomMatch) script() string {
	random := rand.New(rand.NewPCG(uint64(uint32(r.Seed)), 0))
	var script strings.Builder
	fmt.Fprintf(&script, "# random, seed %d\n", r.Seed)
	parts := 1
	if r.Mode == tmodeTurns {
		parts = turnsParts
	}
	for part := range parts {
		if part > 0 {
			fmt.Fprintln(&script, syncLine)
		}
		r.writePart(&script, random)
	}
	return script.String()
}

func (r RandomMatch) writePart(script *strings.Builder, random *rand.Rand) {
	const announced, pressed = 100, 2
	idle := r.Idle
	if r.Mode != "" {
		// The round announcement of a team match waits for a button (docs/differential.md, Team matches).
		fmt.Fprintf(script, "%d - -\n%d z -\n", announced, pressed)
		idle -= announced + pressed
	}
	fmt.Fprintf(script, "%d - -\n", idle)
	for done := 0; done < r.Frames; {
		if random.IntN(8) == 0 {
			done += writeMotion(script, random)
			continue
		}
		held := 2 + random.IntN(13)
		fmt.Fprintf(script, "%d", held)
		for range r.Players {
			fmt.Fprintf(script, " %s", r.keys(random))
		}
		fmt.Fprintln(script)
		done += held
	}
}

// keys are a player's random keys; in a Tag match the partner is called now and then.
func (r RandomMatch) keys(random *rand.Rand) string {
	const callsOneIn = 12
	if r.Mode == tmodeTag && random.IntN(callsOneIn) == 0 {
		return "w"
	}
	return randomKeys(random)
}

// writeMotion writes a motion of P1, to either side, and returns its frames.
func writeMotion(script *strings.Builder, random *rand.Rand) int {
	const stepFrames, restFrames = 2, 3
	steps := randomMotions[random.IntN(len(randomMotions))]
	toTheLeft := random.IntN(2) == 0
	for i, step := range steps {
		if toTheLeft {
			step = strings.NewReplacer("L", "R", "R", "L").Replace(step)
		}
		if i == len(steps)-1 {
			step += string("abcxyz"[random.IntN(6)])
		}
		fmt.Fprintf(script, "%d %s %s\n", stepFrames, step, randomKeys(random))
	}
	fmt.Fprintf(script, "%d - -\n", restFrames)
	return len(steps)*stepFrames + restFrames
}

// randomKeys is a direction and at most two buttons, "-" for nothing.
func randomKeys(random *rand.Rand) string {
	keys := randomDirections[random.IntN(len(randomDirections))]
	buttons := []byte("abcxyz")
	random.Shuffle(len(buttons), func(i, j int) { buttons[i], buttons[j] = buttons[j], buttons[i] })
	keys += string(buttons[:max(0, random.IntN(5)-2)])
	if keys == "" {
		return "-"
	}
	return keys
}
