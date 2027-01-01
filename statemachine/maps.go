package statemachine

import (
	"fmt"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	for _, c := range []struct {
		name   string
		owners mapOwners
		add    bool
	}{
		{"MapSet", ownMaps, false}, {"MapAdd", ownMaps, true},
		{"ParentMapSet", parentMaps, false}, {"ParentMapAdd", parentMaps, true},
		{"RootMapSet", rootMaps, false}, {"RootMapAdd", rootMaps, true},
		{"TeamMapSet", teamMaps, false}, {"TeamMapAdd", teamMaps, true},
	} {
		registerNamingMap(c.name, func(ctrl cns.Controller, runner, on *evaluator.Context) error {
			return applyMapSet(ctrl, runner, on, c.owners, c.add)
		})
	}
	registerActing("MapReset", applyMapReset)
}

// registerNamingMap registers a controller that writes the map its parameters name, by a map(name) key or a map
// parameter (mapSetSub, compiler_functions.go:4785-4872). The registration is the one list of these types: what reads
// their parameters asks for it through namesMap.
func registerNamingMap(controllerType string, act ActFunc) {
	registerActing(controllerType, act)
	controllers[strings.ToLower(controllerType)].namesMap = true
	keywordParams[strings.ToLower(controllerType)+":map"] = 0
}

// namesMap reports whether a controller type (any case) writes the map its parameters name.
func namesMap(controllerType string) bool {
	e, ok := controllers[strings.ToLower(controllerType)]
	return ok && e.namesMap
}

// mapOwners are the maps a controller of the MapSet family writes, seen from the fighter that runs it or that its
// redirectid names. A map is shared by a fighter and everything that shows it (Context.Maps): a write is at once for all.
type mapOwners func(runner *evaluator.Context, of mapHolder) []map[string]evaluator.Value

// mapHolder is a fighter as the MapSet family sees it: its maps, and where its parent and its team are.
type mapHolder struct {
	maps     map[string]evaluator.Value
	parent   *evaluator.Context
	isHelper bool
	slot     int
}

func ownMaps(_ *evaluator.Context, of mapHolder) []map[string]evaluator.Value {
	return []map[string]evaluator.Value{of.maps}
}

// parentMaps is empty for a player, which has no parent, and for a helper whose parent is gone (v1.0.0,
// char.go:9563-9570).
func parentMaps(_ *evaluator.Context, of mapHolder) []map[string]evaluator.Value {
	if !of.isHelper || of.parent == nil {
		return nil
	}
	return []map[string]evaluator.Value{of.parent.Maps}
}

// rootMaps are the maps of the player a helper is of; a player has no root and writes nothing (v1.0.0,
// char.go:9571-9578, 4881-4891).
func rootMaps(runner *evaluator.Context, of mapHolder) []map[string]evaluator.Value {
	if !of.isHelper {
		return nil
	}
	return playerMaps(runner, of)
}

// playerMaps are the maps of the player of the fighter: its own, or its root's.
func playerMaps(runner *evaluator.Context, of mapHolder) []map[string]evaluator.Value {
	if player := playerOf(runner, of.slot); player != nil {
		return []map[string]evaluator.Value{player}
	}
	return nil
}

// teamMaps are those of every player of the side, helpers left out (v1.0.0, char.go:9579-9607).
// shortcut: a player of no side writes to its own alone, where Ikemen GO writes to every such player.
func teamMaps(runner *evaluator.Context, of mapHolder) []map[string]evaluator.Value {
	if len(runner.Players) == 0 || runner.Side < 0 {
		return playerMaps(runner, of)
	}
	var maps []map[string]evaluator.Value
	for slot := of.slot & 1; slot < len(runner.Players); slot += 2 {
		if player := playerOf(runner, slot); player != nil {
			maps = append(maps, player)
		}
	}
	return maps
}

// playerOf is the maps of the player of slot as ctx reaches them, nil for no player.
func playerOf(ctx *evaluator.Context, slot int) map[string]evaluator.Value {
	switch {
	case slot == ctx.SelfSlot() && !ctx.IsHelper:
		return ctx.Maps
	case slot == ctx.SelfSlot():
		return ctx.Root.Maps
	case len(ctx.Players) > slot && ctx.Players[slot] != nil:
		return ctx.Players[slot].Maps
	case slot == ctx.P2Slot && ctx.P2 != nil:
		return ctx.P2.Maps
	}
	return nil
}

// mapHolderOf is the fighter a controller of the MapSet family writes the maps of.
func mapHolderOf(on *evaluator.Context) mapHolder {
	if on.Maps == nil {
		on.Maps = make(map[string]evaluator.Value)
	}
	return mapHolder{maps: on.Maps, parent: on.Parent, isHelper: on.IsHelper, slot: on.SelfSlot()}
}

// applyMapSet is a controller of the MapSet family (mapSetSub, compiler_functions.go; mapSet, v1.0.0,
// char.go:9553-9609): the map is named by a map(name) key, a "map: map(name) := expr" value, or "map: name" with
// "value: expr" (see mapTarget); add adds to the current value, 0 when unset.
// shortcut: indexed maps (map(name, index)) are not read.
func applyMapSet(ctrl cns.Controller, runner, on *evaluator.Context, owners mapOwners, add bool) error {
	name, raw, err := mapTarget(ctrl)
	if err != nil {
		return err
	}
	v, err := evaluator.EvaluateMut(raw, runner)
	if err != nil {
		return fmt.Errorf("%s value %q: %w", ctrl.Type, raw, err)
	}
	for _, maps := range owners(runner, mapHolderOf(on)) {
		written := v
		if add {
			written, err = evaluator.Add(evaluator.MapValueIn(maps, name), v)
			if err != nil {
				return err
			}
		}
		evaluator.SetMapIn(maps, name, written)
	}
	return nil
}

// applyMapReset is mapReset (v1.0.0, char.go:9612-9668): the maps go, but those whose name holds one of the texts of
// exclude and exclude2 to exclude8.
// shortcut: the defaults a character writes in the [Map] section of its .def are not read, by this one nor at the start.
func applyMapReset(ctrl cns.Controller, _, on *evaluator.Context) error {
	holder := mapHolderOf(on)
	var kept []string
	for i := 1; i <= 8; i++ {
		key := "exclude"
		if i > 1 {
			key = fmt.Sprintf("exclude%d", i)
		}
		text := strings.ToLower(strings.Trim(strings.TrimSpace(ctrl.Parameters[key]), `"`))
		if text != "" {
			kept = append(kept, text)
		}
	}
	for name := range holder.maps {
		if !holdsOneOf(name, kept) {
			delete(holder.maps, name)
		}
	}
	return nil
}

func holdsOneOf(name string, texts []string) bool {
	for _, text := range texts {
		if strings.Contains(name, text) {
			return true
		}
	}
	return false
}

// mapTarget returns the map name and value expression of a MapSet or MapAdd,
// read as mapSetSub does (compiler_functions.go:4785-4900): a single
// map(name) key first, then a "map" value written "map(name) := expr" (or
// "="), then "map: name" with "value: expr".
func mapTarget(ctrl cns.Controller) (name, raw string, err error) {
	var keys []string
	for k := range ctrl.Parameters {
		if strings.HasPrefix(k, "map(") && strings.HasSuffix(k, ")") {
			keys = append(keys, k)
		}
	}
	if len(keys) > 1 {
		return "", "", fmt.Errorf("%s can only set one map at a time", ctrl.Type)
	}
	if len(keys) == 1 {
		call, err := parseMapCall(keys[0])
		if err != nil {
			return "", "", fmt.Errorf("%s: %w", ctrl.Type, err)
		}
		return mapCallTarget(ctrl.Type, call, ctrl.Parameters[keys[0]])
	}
	param := ctrl.Parameters["map"]
	call, ok, err := mapAssignment(param)
	if err != nil {
		return "", "", fmt.Errorf("%s: %w", ctrl.Type, err)
	}
	if ok {
		return mapCallTarget(ctrl.Type, call, call.rest)
	}
	if repeated, found := mapNameRepeated(param); found {
		param = repeated
	}
	if strings.TrimSpace(ctrl.Parameters["index"]) != "" {
		return "", "", fmt.Errorf("%s: indexed map %q is not supported", ctrl.Type, strings.TrimSpace(param))
	}
	name = strings.Trim(strings.TrimSpace(param), `"`)
	if name == "" {
		return "", "", fmt.Errorf("%s needs a map name", ctrl.Type)
	}
	raw, ok = ctrl.Parameters["value"]
	if !ok {
		return "", "", fmt.Errorf("%s needs a value", ctrl.Type)
	}
	return name, raw, nil
}

// mapCallTarget checks a map(name) target and pairs its name with value.
func mapCallTarget(controllerType string, call mapCall, value string) (name, raw string, err error) {
	if call.index != "" {
		return "", "", fmt.Errorf("%s: indexed map %q is not supported", controllerType, call.name)
	}
	if call.name == "" {
		return "", "", fmt.Errorf("%s needs a map name", controllerType)
	}
	if strings.TrimSpace(value) == "" {
		return "", "", fmt.Errorf("%s needs a value", controllerType)
	}
	return call.name, value, nil
}
