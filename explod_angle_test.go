package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/match"
)

func TestTick_AnExplodKeepsTheAngleItsControllersGive(t *testing.T) {
	explod := func(params map[string]string) cns.Controller {
		params["anim"], params["removetime"], params["bindtime"] = "101", "-1", "0"
		return ctrlWith("Explod", "Time = 0", params)
	}
	prog := orderProgram(nil,
		explod(map[string]string{"id": "1", "angle": "30 + 15"}),
		explod(map[string]string{"id": "2", "angle": "10"}),
		explod(map[string]string{"id": "3"}),
		ctrlWith("ModifyExplod", "Time = 1", map[string]string{"id": "1", "scale": "2, 2"}),
		ctrlWith("ModifyExplod", "Time = 1", map[string]string{"id": "2", "angle": "-90"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 2)
	want := map[int]float64{1: 45, 2: -90, 3: 0}
	explods := all[1].Explods[match.SideP1]
	if len(explods) != len(want) {
		t.Fatalf("%d explods, want %d", len(explods), len(want))
	}
	for _, e := range explods {
		if e.Angle != want[e.ID] {
			t.Errorf("explod %d: angle %v, want %v", e.ID, e.Angle, want[e.ID])
		}
	}
}

func TestExplod_DrawnAngleTurnsTheOtherWayForAMirroredOne(t *testing.T) {
	for _, c := range []struct {
		facing match.Facing
		vflip  bool
		want   float64
	}{{match.FacingRight, false, 30}, {match.FacingLeft, false, -30}, {match.FacingRight, true, -30}, {match.FacingLeft, true, 30}} {
		e := Explod{Facing: c.facing, VFlip: c.vflip, Angle: 30}
		if got := e.DrawnAngle(); got != c.want {
			t.Errorf("facing %v, upside down %v: %v, want %v", c.facing, c.vflip, got, c.want)
		}
	}
}
