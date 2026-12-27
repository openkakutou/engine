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

// NewRandomMatch makes a match folder: Ikemen GO's stage0, its own fight.def's
// timings, and inputs drawn from seed, after idle frames without any. It
// refuses a folder that has a match.
func NewRandomMatch(dir, p1, p2 string, seed int32, idle, frames int) error {
	file := filepath.Join(dir, matchFile)
	_, err := os.Stat(file)
	if err == nil {
		return fmt.Errorf("%s is there already", file)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	m := map[string]any{
		"p1": p1, "p2": p2, "stage": "stages/stage0.def", "seed": seed,
		"p1x": -70, "p2x": 70, "leftbound": -1000, "rightbound": 1000,
		"timings": map[string]int{"startWaitTime": 30, "ctrlTime": 50, "overTime": 300},
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return errors.Join(
		os.WriteFile(file, append(raw, '\n'), 0o644),
		os.WriteFile(filepath.Join(dir, inputsFile), []byte(randomScript(seed, idle, frames)), 0o644))
}

// randomScript is inputs.txt: both players hold a direction and some buttons for
// a few frames, and now and then P1 does a motion.
func randomScript(seed int32, idle, frames int) string {
	random := rand.New(rand.NewPCG(uint64(uint32(seed)), 0))
	var script strings.Builder
	fmt.Fprintf(&script, "# random, seed %d\n%d - -\n", seed, idle)
	for done := 0; done < frames; {
		if random.IntN(8) == 0 {
			done += writeMotion(&script, random)
			continue
		}
		held := 2 + random.IntN(13)
		fmt.Fprintf(&script, "%d %s %s\n", held, randomKeys(random), randomKeys(random))
		done += held
	}
	return script.String()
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
