package evaluator

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// GetHitVar(attr) = attr compares the hit last taken, whatever the fighter does (v1.0.0, compiler.go:2746-2758,
// char.go:1239-1242); data/score.zss chooses the points of a hit with it.
func TestEvaluate_GetHitVarAttrComparesTheHitTaken(t *testing.T) {
	attr, err := ParseAttr("S, SA", true)
	if err != nil {
		t.Fatal(err)
	}
	hit := Context{GetHit: GetHit{Attr: attr}}
	for _, c := range []struct {
		expr string
		ctx  Context
		want bool
	}{
		{"GetHitVar(attr) = SCA, SA", hit, true},
		{"GetHitVar(attr) = SCA, NA, SA && 1", hit, true},
		{"GetHitVar(attr) = SCA, HA", hit, false},
		{"GetHitVar(attr) = CA, SA", hit, false},
		{"GetHitVar(attr) != SCA, SA", hit, false},
		{"GetHitVar(attr) = SCA, SA", Context{}, false},
		{"p2, GetHitVar(attr) = SCA, SA", Context{P2: hit.Snapshot()}, true},
	} {
		got, err := Evaluate(c.expr, c.ctx)
		if err != nil {
			t.Errorf("%s: %v", c.expr, err)
			continue
		}
		if got.Bool() != c.want {
			t.Errorf("%s = %v, want %v", c.expr, got.Bool(), c.want)
		}
	}
}

// GetHitVar(playerid) and (playerno) name who landed the hit (v1.0.0, bytecode.go:3168-3171, char.go:842-843).
func TestEvaluate_GetHitVarNamesWhoLandedTheHit(t *testing.T) {
	helper := Opponent{Valid: true, IsHelper: true, HelperSerial: 4, MadeOrder: 2}
	reader := func(hit GetHit) Context {
		return Context{P2: Opponent{Valid: true, FighterState: match.FighterState{Side: match.SideP2}, Helpers: []Opponent{helper}}, GetHit: hit}
	}
	for _, c := range []struct {
		name string
		hit  GetHit
		want map[string]int
	}{
		{"nobody", GetHit{}, map[string]int{"GetHitVar(playerid)": -1, "GetHitVar(playerno)": -1}},
		{"the enemy", GetHit{Active: true, HasStriker: true, StrikerSlot: 1}, map[string]int{"GetHitVar(playerid)": 57, "GetHitVar(id)": 57, "GetHitVar(playerno)": 2, "PlayerIDExist(GetHitVar(playerid))": 1}},
		{"its helper", GetHit{Active: true, HasStriker: true, StrikerSlot: 1, StrikerSerial: 4}, map[string]int{"GetHitVar(playerid)": 59, "GetHitVar(playerno)": 2, "PlayerIDExist(GetHitVar(playerid))": 1}},
		{"a helper that is gone", GetHit{Active: true, HasStriker: true, StrikerSlot: 1, StrikerSerial: 3}, map[string]int{"GetHitVar(playerno)": 2, "PlayerIDExist(GetHitVar(playerid))": 0}},
	} {
		for expr, want := range c.want {
			got, err := Evaluate(expr, reader(c.hit))
			if err != nil {
				t.Errorf("%s: %s: %v", c.name, expr, err)
				continue
			}
			if got.Int() != want {
				t.Errorf("%s: %s = %d, want %d", c.name, expr, got.Int(), want)
			}
		}
	}
}
