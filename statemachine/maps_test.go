package statemachine

import (
	"strings"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

func mapsOf(values ...any) map[string]evaluator.Value {
	m := map[string]evaluator.Value{}
	for i := 0; i < len(values); i += 2 {
		m[values[i].(string)] = evaluator.IntValue(values[i+1].(int))
	}
	return m
}

func wantMap(t *testing.T, who string, m map[string]evaluator.Value, name string, want float64) {
	t.Helper()
	if got := evaluator.MapValueIn(m, name).Number; got != want {
		t.Errorf("map(%s) of %s = %v, want %v", name, who, got, want)
	}
}

// v1.0.0, char.go:9563-9578: a helper made by a helper writes to the one that made it and to its player, whose own
// reads see it at once: they share the map.
func TestApplyController_ParentAndRootMaps(t *testing.T) {
	root, parent := mapsOf("shadows", 1), mapsOf()
	ctx := evaluator.Context{IsHelper: true, HelperSerial: 2, Root: &evaluator.Context{Maps: root},
		Parent: &evaluator.Context{IsHelper: true, HelperSerial: 1, Maps: parent}}
	applyMap(t, &ctx, "ParentMapSet", map[string]string{"map": `"Follower"`, "value": "3"})
	applyMap(t, &ctx, "ParentMapAdd", map[string]string{"map(follower)": "2"})
	applyMap(t, &ctx, "RootMapAdd", map[string]string{"map": `"shadows"`, "value": "1"})
	applyMap(t, &ctx, "RootMapSet", map[string]string{"map(rank)": "7"})
	wantMap(t, "the parent", parent, "follower", 5)
	wantMap(t, "the player", root, "shadows", 2)
	wantMap(t, "the player", root, "rank", 7)
	wantMap(t, "the helper", ctx.Maps, "shadows", 0)
}

func TestApplyController_ParentAndRootMapsOfAPlayer(t *testing.T) {
	ctx := evaluator.Context{Maps: mapsOf()}
	applyMap(t, &ctx, "ParentMapSet", map[string]string{"map": "x", "value": "3"})
	wantMap(t, "a player without a parent", ctx.Maps, "x", 0)
	applyMap(t, &ctx, "RootMapSet", map[string]string{"map": "x", "value": "3"})
	wantMap(t, "a player, which has no root", ctx.Maps, "x", 0)
}

// The parent of a helper may be gone: nothing is written (parent(true) is nil).
func TestApplyController_MapOfAParentThatIsGone(t *testing.T) {
	ctx := evaluator.Context{IsHelper: true, HelperSerial: 2}
	applyMap(t, &ctx, "ParentMapSet", map[string]string{"map": "x", "value": "3"})
	wantMap(t, "the helper", ctx.Maps, "x", 0)
}

// v1.0.0, char.go:9579-9607: every player of the side, not the other side, nor the helper that runs it.
func TestApplyController_TeamMaps(t *testing.T) {
	all := make([]*evaluator.Context, 4)
	for i := range all {
		all[i] = &evaluator.Context{Maps: mapsOf("together", 1)}
	}
	ctx := evaluator.Context{IsHelper: true, HelperSerial: 1, Players: all, Root: all[0]}
	applyMap(t, &ctx, "TeamMapAdd", map[string]string{"map": "together", "value": "2"})
	for i, want := range []float64{3, 1, 3, 1} {
		wantMap(t, "a player", all[i].Maps, "together", want)
	}
	wantMap(t, "the helper", ctx.Maps, "together", 0)
	alone := evaluator.Context{Maps: mapsOf()}
	applyMap(t, &alone, "TeamMapSet", map[string]string{"map": "together", "value": "4"})
	wantMap(t, "a player alone", alone.Maps, "together", 4)
}

// v1.0.0, char.go:9612-9668.
func TestApplyController_MapReset(t *testing.T) {
	ctx := evaluator.Context{Maps: mapsOf("walls", 1, "wallsused", 2, "shadows", 3, "rank", 4)}
	applyMap(t, &ctx, "MapReset", map[string]string{"exclude": `"WALL"`, "exclude2": `"rank"`})
	wantMap(t, "the fighter", ctx.Maps, "wallsused", 2)
	wantMap(t, "the fighter", ctx.Maps, "rank", 4)
	wantMap(t, "the fighter", ctx.Maps, "shadows", 0)
	applyMap(t, &ctx, "MapReset", nil)
	if len(ctx.Maps) != 0 {
		t.Errorf("maps left by a MapReset: %v", ctx.Maps)
	}
}

// getRedirectedChar: the value is worth what the one that runs it reads, the map is the one's its redirectid names; an
// id nobody has does nothing.
func TestApplyController_MapSetForAnother(t *testing.T) {
	enemy := mapsOf()
	ctx := evaluator.Context{P2Slot: 1, P2: &evaluator.Context{Maps: enemy, FighterState: match.FighterState{Side: match.SideP2}}, Maps: mapsOf("mine", 6)}
	applyMap(t, &ctx, "MapSet", map[string]string{"map": "x", "value": "map(mine)", "redirectid": "enemynear, ID"})
	wantMap(t, "the enemy", enemy, "x", 6)
	applyMap(t, &ctx, "MapSet", map[string]string{"map": "y", "value": "1", "redirectid": "999"})
	wantMap(t, "the fighter", ctx.Maps, "y", 0)
	if len(ctx.Warnings) != 1 {
		t.Errorf("warnings %v, want one for the id nobody has", ctx.Warnings)
	}
}

// v1.0.0, char.go:9530-9538, anim.go:677-681.
func TestApplyController_RemapSprite(t *testing.T) {
	var ctx evaluator.Context
	shown := func(group, image int) [2]int {
		g, i := ctx.SpriteRemaps.Shown(group, image)
		return [2]int{g, i}
	}
	applyMap(t, &ctx, "RemapSprite", map[string]string{"source": "0, 0", "dest": "5000, 20"})
	before := ctx.SpriteRemaps
	applyMap(t, &ctx, "RemapSprite", map[string]string{"source": "5000, 20", "dest": "7, 7"})
	if got := shown(0, 0); got != [2]int{5000, 20} {
		t.Errorf("0,0 shows %v, want 5000,20: a remap is not followed by another", got)
	}
	if got := shown(0, 1); got != [2]int{0, 1} {
		t.Errorf("0,1 shows %v, want itself", got)
	}
	if g, i := before.Shown(5000, 20); g != 5000 || i != 20 {
		t.Errorf("what was drawn with the first remaps shows %d,%d", g, i)
	}
	applyMap(t, &ctx, "RemapSprite", map[string]string{"reset": "1", "source": "3", "dest": "4, 4"})
	if got := shown(0, 0); got != [2]int{0, 0} || ctx.SpriteRemaps != nil {
		t.Errorf("after a reset 0,0 shows %v; a source of one number remaps nothing", got)
	}
}

// A preset is a [RemapPreset] section of the constants file: v1.0.0, char.go:4231-4249 and 9540-9550, bytecode.go:12534-12555.
func TestApplyController_RemapSpritePreset(t *testing.T) {
	consts, err := evaluator.ParseConstants(strings.NewReader("[RemapPreset Red]\n0,0 = 5000,20\n9000,0 = 9000,2\n"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := evaluator.Context{Consts: consts}
	wantShown := func(when string, source, want [2]int) {
		t.Helper()
		group, image := ctx.SpriteRemaps.Shown(source[0], source[1])
		if got := [2]int{group, image}; got != want {
			t.Errorf("%s: %v shows %v, want %v", when, source, got, want)
		}
	}
	applyMap(t, &ctx, "RemapSprite", map[string]string{"source": "1, 1", "dest": "2, 2"})
	applyMap(t, &ctx, "RemapSprite", map[string]string{"preset": "Red", "source": "0, 0", "dest": "7, 7"})
	wantShown("the preset", [2]int{9000, 0}, [2]int{9000, 2})
	wantShown("source and dest come after the preset", [2]int{0, 0}, [2]int{7, 7})
	wantShown("a remap there was before", [2]int{1, 1}, [2]int{2, 2})
	applyMap(t, &ctx, "RemapSprite", map[string]string{"reset": "1", "preset": `"Red"`})
	wantShown("a reset comes before the preset", [2]int{1, 1}, [2]int{1, 1})
	wantShown("a name between quotes, as in a .zss", [2]int{0, 0}, [2]int{5000, 20})
	applyMap(t, &ctx, "RemapSprite", map[string]string{"reset": "1", "preset": "red"})
	wantShown("a name in another case names nothing", [2]int{0, 0}, [2]int{0, 0})
}

// redirectid: v1.0.0, bytecode.go:12527-12531: the one named is remapped, with the presets of its own constants.
func TestApplyController_RemapSpriteOfAnother(t *testing.T) {
	consts, err := evaluator.ParseConstants(strings.NewReader("[RemapPreset Red]\n9000,0 = 9000,2\n"))
	if err != nil {
		t.Fatal(err)
	}
	named := evaluator.Context{FighterState: match.FighterState{Side: match.SideP2}, Consts: consts}
	ctx := evaluator.Context{P2Slot: 1, P2: &named}
	applyMap(t, &ctx, "RemapSprite", map[string]string{"preset": "Red", "source": "0, 0", "dest": "7, 5 + 2", "redirectid": "enemynear, ID"})
	if ctx.SpriteRemaps != nil {
		t.Errorf("the fighter that ran it has remaps %v, want none", ctx.SpriteRemaps)
	}
	for source, want := range map[[2]int][2]int{{0, 0}: {7, 7}, {9000, 0}: {9000, 2}} {
		if group, image := named.SpriteRemaps.Shown(source[0], source[1]); [2]int{group, image} != want {
			t.Errorf("the one named shows %v as %d,%d, want %v", source, group, image, want)
		}
	}
}

// Every type that writes the map its parameters name is registered so (registerNamingMap), and no other is: each
// registered type is run with a map(m) key, a helper that has a parent, a root and an enemy all with their own maps,
// and the type is said to name a map exactly when one of those maps got a value. A type added to the family without the
// registration, which would not be inspected for its map(name) keys, fails here.
func TestControllers_TheTypesThatWriteAMapAreRegisteredAsNamingOne(t *testing.T) {
	for name, e := range controllers {
		t.Run(name, func(t *testing.T) {
			enemy := &evaluator.Context{Maps: map[string]evaluator.Value{}}
			parent := &evaluator.Context{Maps: map[string]evaluator.Value{}}
			root := &evaluator.Context{Maps: map[string]evaluator.Value{}}
			runner := &evaluator.Context{IsHelper: true, Parent: parent, Root: root, Maps: map[string]evaluator.Value{}, P2Slot: 1, P2: enemy}
			// A controller that cannot run on such a context says so by its error, which is no write.
			_ = e.runText(cns.Controller{Type: name, Parameters: map[string]string{"map(m)": "3"}}, runner)
			wrote := false
			for _, ctx := range []*evaluator.Context{runner, parent, root, enemy} {
				wrote = wrote || len(ctx.Maps) > 0
			}
			if wrote != e.namesMap {
				t.Errorf("a map(m) key: a map written = %v, registered as naming a map = %v", wrote, e.namesMap)
			}
		})
	}
	for _, e := range controllers {
		if e.namesMap {
			return
		}
	}
	t.Error("no type is registered as naming a map")
}
