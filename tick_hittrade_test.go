package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
)

func hitDefWithPriority(priority string) cns.Controller {
	params := map[string]string{}
	if priority != "" {
		params["priority"] = priority
	}
	return cns.Controller{Type: "HitDef", Parameters: params}
}

// char.go:11222-11262 resolveHitTrade: two HitDefs that reach each other, the
// higher priority lands alone; with the same priority a Dodge lands nobody, a
// Miss loses to a Hit, two Misses land nobody, two Hits trade. The default is
// priority 4, Hit (char.go:755-756).
func TestResolveHitTrade_FollowsIkemenGOsRules(t *testing.T) {
	for _, tc := range []struct {
		name         string
		a, b         string
		wantA, wantB bool
	}{
		{"higher priority wins (kfm 230 against 400)", "", "3", true, false},
		{"lower priority loses", "2, Hit", "5, Hit", false, true},
		{"same priority, both Hit, trade", "3", "3, Hit", true, true},
		{"Miss loses to Hit", "3, Miss", "3, Hit", false, true},
		{"Miss against Miss, nobody", "1, Miss", "1, Miss", false, false},
		{"Dodge, nobody", "3, Dodge", "3, Hit", false, false},
		{"priority decides before the type", "5, Miss", "4, Hit", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gotA, gotB := new(hitPhase).resolveTrade(&FighterRuntime{HitDef: hitDefWithPriority(tc.a)}, &FighterRuntime{HitDef: hitDefWithPriority(tc.b)})
			if gotA != tc.wantA || gotB != tc.wantB {
				t.Fatalf("resolveTrade(%q, %q) = %v, %v; want %v, %v", tc.a, tc.b, gotA, gotB, tc.wantA, tc.wantB)
			}
		})
	}
}
