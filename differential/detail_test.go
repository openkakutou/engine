package differential

import (
	"path/filepath"
	"strings"
	"testing"
)

func frameWith(detail *Detail) []Frame {
	return []Frame{{Tick: 1, RoundState: 2, P: []Fighter{{}, {}}, Detail: detail}}
}

func TestCompare_ReadsTheDetails(t *testing.T) {
	helper := Helper{P: 1, ID: 10, StateNo: 1000}
	moved := helper
	moved.X = 1
	first := Sound{P: 1, Channel: -1, Group: 5, Number: 2}
	cases := map[string]struct {
		ikemen, engine Detail
		field          string
	}{
		"a helper elsewhere":            {Detail{Helpers: []Helper{helper, helper}}, Detail{Helpers: []Helper{helper, moved}}, "h[1].x"},
		"a projectile that is not here": {Detail{Projectiles: []Projectile{{}}}, Detail{}, "pr"},
		"an explod too many":            {Detail{}, Detail{Explods: []Explod{{}}}, "ex"},
		"another sound":                 {Detail{Sounds: []Sound{first}}, Detail{Sounds: []Sound{{P: 1, Group: 5, Number: 3}}}, "snd"},
		"a sound of nobody":             {Detail{}, Detail{Sounds: []Sound{first}}, "snd"},
		"the same":                      {Detail{Helpers: []Helper{helper}}, Detail{Helpers: []Helper{helper}}, ""},
		"a sound Ikemen GO does not show": {
			Detail{Sounds: []Sound{first}}, Detail{Sounds: []Sound{{P: 1, Group: 5, Number: 2}, {P: 1, Group: 6, Number: 0}}}, "",
		},
	}
	for name, tc := range cases {
		res := Compare(frameWith(&tc.ikemen), frameWith(&tc.engine))
		field := ""
		if res.First != nil {
			field = res.First.Field
		}
		if field != tc.field {
			t.Errorf("%s: first divergence %q, want %q", name, field, tc.field)
		}
	}
}

// A trace recorded before the details were read is compared on the rest.
func TestCompare_ATraceWithoutDetailsStillCompares(t *testing.T) {
	res := Compare(frameWith(nil), frameWith(&Detail{Helpers: []Helper{{}}}))
	if res.First != nil {
		t.Errorf("divergence %+v, want none", res.First)
	}
}

func TestReadTrace_ReadsWithAndWithoutDetails(t *testing.T) {
	old := `{"t":1,"rs":0,"p":[]}`
	detailed := `{"t":2,"rs":0,"p":[],"d":{"h":[{"p":1,"id":3,"st":4,"an":5,"x":6,"y":7,"vx":8,"vy":9,"life":10,"mt":"I","sty":"S"}],"pr":[],"ex":[],"snd":[{"p":1,"c":-1,"g":5,"n":2}]}}`
	frames, err := ReadTrace(strings.NewReader(old + "\n" + detailed + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	if frames[0].Detail != nil {
		t.Errorf("the old frame has the detail %+v", frames[0].Detail)
	}
	if frames[1].Detail == nil || frames[1].Detail.Helpers[0].ID != 3 || frames[1].Detail.Sounds[0].Group != 5 {
		t.Errorf("detail = %+v", frames[1].Detail)
	}
}

// The projectiles of a drill are in the frames of the engine, and so are the sounds of a
// match of Kung Fu Man.
func TestRunEngine_TellsTheDetails(t *testing.T) {
	projectiles, _ := detailsOf(t, "drill-projectiles")
	_, sounds := detailsOf(t, "kfm-mirror")
	if projectiles == 0 || sounds == 0 {
		t.Errorf("%d projectiles and %d sounds, want some of both", projectiles, sounds)
	}
}

func detailsOf(t *testing.T, name string) (projectiles, sounds int) {
	t.Helper()
	m, err := LoadMatch(filepath.Join("../testdata/differential", name))
	if err != nil {
		t.Fatal(err)
	}
	frames, err := RunEngine(m, referenceDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, frame := range frames {
		projectiles += len(frame.Detail.Projectiles)
		sounds += len(frame.Detail.Sounds)
	}
	return projectiles, sounds
}
