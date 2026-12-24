package differential

import (
	"fmt"
	"os"
	"testing"

	engine "github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/stage"
)

func TestZZFv(t *testing.T) {
	m, err := LoadMatch(os.Getenv("ZZ_MATCH"))
	if err != nil {
		t.Fatal(err)
	}
	programs, err := loadPrograms(m, os.Getenv("ZZ_REF"))
	if err != nil {
		t.Fatal(err)
	}
	runner, err := engine.NewRoundRunner(programs, startingFighters(m, programs), unlimitedTimer, m.Timings.round(), m.Seed)
	if err != nil {
		t.Fatal(err)
	}
	runner.EndsMatch = func(round.RoundResult) bool { return true }
	bounds := stage.StageBoundaries{Left: m.LeftBound, Right: m.RightBound}
	var camera xCamera
	for tick := 1; tick <= len(m.Script); tick++ {
		inputs := [2]input.TickInput{m.Script[tick-1][0], m.Script[tick-1][1]}
		if err := runner.Step(inputs, engine.TickConfig{Bounds: &bounds, Screen: camera.screen(), Camera: camera.view(), FollowCamera: func(targets [match.MaxPlayers]engine.CameraTarget) [2]float64 {
			camera.follow(targets)
			return camera.screen()
		}}); err != nil {
			t.Fatal(err)
		}
		a, b := runner.Runtimes[0].Context, runner.Runtimes[1].Context
		fmt.Printf("F %d %.0f %.0f %d %d %d %d\n", tick, a.SysFVars[4], b.SysFVars[4], a.GetHit.DownRecoverTime, b.GetHit.DownRecoverTime, a.StateNo, b.StateNo)
	}
}
