package statemachine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func applyMap(t *testing.T, ctx *evaluator.Context, typ string, params map[string]string) {
	t.Helper()
	if _, err := ApplyController(cns.Controller{Type: typ, Parameters: params}, ctx, func(int) bool { return true }); err != nil {
		t.Fatal(err)
	}
}

func mapValue(t *testing.T, ctx evaluator.Context, name string) float64 {
	t.Helper()
	v, err := evaluator.Evaluate("map("+name+")", ctx)
	if err != nil {
		t.Fatal(err)
	}
	return v.Number
}

// char.go:9808-9852 mapSetValue: MapSet stores the value under the
// lower-cased name, MapAdd adds to it (0 when unset); kfm_zss AI.zss uses
// both (mapSet{map: "gurt"; value: 10}, mapAdd{map: "gurt"; value: -1}).
func TestApplyController_MapSetAndMapAdd(t *testing.T) {
	var ctx evaluator.Context
	applyMap(t, &ctx, "MapSet", map[string]string{"map": `"Gurt"`, "value": "10"})
	if got := mapValue(t, ctx, "gurt"); got != 10 {
		t.Errorf("after MapSet gurt = %v, want 10", got)
	}
	applyMap(t, &ctx, "mapAdd", map[string]string{"map": `"gurt"`, "value": "-1"})
	if got := mapValue(t, ctx, "gurt"); got != 9 {
		t.Errorf("after MapAdd gurt = %v, want 9", got)
	}
	applyMap(t, &ctx, "MapAdd", map[string]string{"map": "fresh", "value": "2.5"})
	if got := mapValue(t, ctx, "fresh"); got != 2.5 {
		t.Errorf("MapAdd on an unset name = %v, want 2.5", got)
	}
}

func TestApplyController_MapSetWithoutNameOrValueFails(t *testing.T) {
	var ctx evaluator.Context
	if _, err := ApplyController(cns.Controller{Type: "MapSet", Parameters: map[string]string{"value": "1"}}, &ctx, func(int) bool { return true }); err == nil {
		t.Error("MapSet without map: want an error")
	}
	if _, err := ApplyController(cns.Controller{Type: "MapSet", Parameters: map[string]string{"map": "x"}}, &ctx, func(int) bool { return true }); err == nil {
		t.Error("MapSet without value: want an error")
	}
}

// mapSetSub (compiler_functions.go:4785-4806): a map(name) key is the map
// name, its value the value; the name keeps no surrounding space.
func TestApplyController_MapSetAndMapAddWithMapNameKey(t *testing.T) {
	var ctx evaluator.Context
	applyMap(t, &ctx, "MapSet", map[string]string{"map( score )": "4 + 1"})
	if got := mapValue(t, ctx, "score"); got != 5 {
		t.Errorf("after MapSet map(score) = 4 + 1, score = %v, want 5", got)
	}
	applyMap(t, &ctx, "MapAdd", map[string]string{"map(score)": "2"})
	if got := mapValue(t, ctx, "score"); got != 7 {
		t.Errorf("after MapAdd map(score) = 2, score = %v, want 7", got)
	}
}

// mapSetSub (compiler_functions.go:4826-4860): a "map" value written
// "map(name) := value" or "map(name) = value" assigns that map; .zss writes
// it mapSet{map: map(name) := value}.
func TestApplyController_MapSetWithAssignmentInMap(t *testing.T) {
	var ctx evaluator.Context
	applyMap(t, &ctx, "MapSet", map[string]string{"map": "map(Lives) := 2 * 3"})
	if got := mapValue(t, ctx, "lives"); got != 6 {
		t.Errorf("after map = map(Lives) := 2 * 3, lives = %v, want 6", got)
	}
	applyMap(t, &ctx, "MapAdd", map[string]string{"map": "map(lives) = 1"})
	if got := mapValue(t, ctx, "lives"); got != 7 {
		t.Errorf("after MapAdd map = map(lives) = 1, lives = %v, want 7", got)
	}
	applyMap(t, &ctx, "MapSet", map[string]string{"map": "map(lives) = map(lives) := 2"})
	if got := mapValue(t, ctx, "lives"); got != 2 {
		t.Errorf("after map = map(lives) = map(lives) := 2, lives = %v, want 2 (split after the closing parenthesis)", got)
	}
	applyMap(t, &ctx, "MapSet", map[string]string{"map": "map = lives", "value": "0"})
	if got := mapValue(t, ctx, "lives"); got != 0 {
		t.Errorf("after map = map = lives, value = 0, lives = %v, want 0", got)
	}
}

// mapSetSub: two map(...) keys fail ("MapSet can only set one map at a
// time", :4797-4799), an empty name fails (:4818-4820); an indexed map is not
// supported by the engine.
func TestApplyController_MapSetWithMapNameKey_Fails(t *testing.T) {
	cases := map[string]map[string]string{
		"two map keys":       {"map(a)": "1", "map(b)": "2"},
		"empty name":         {"map( )": "1"},
		"indexed map":        {"map(a, 2)": "1"},
		"indexed assignment": {"map": "map(a, 2) := 1"},
		"index parameter":    {"map": `"a"`, "value": "1", "index": "2"},
		"no parentheses":     {"map": "mapa = 1"},
		"another operator":   {"map": "map(a) + 1"},
	}
	for name, params := range cases {
		t.Run(name, func(t *testing.T) {
			var ctx evaluator.Context
			if _, err := ApplyController(cns.Controller{Type: "MapSet", Parameters: params}, &ctx, func(int) bool { return true }); err == nil {
				t.Errorf("MapSet %v: want an error", params)
			}
		})
	}
}
