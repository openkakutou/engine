package statemachine

import (
	"slices"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	registerActing("Helper", applyHelper)
	registerActing("DestroySelf", applyDestroySelf)
}

// applyHelper is the Helper controller (Ikemen GO helper.Run,
// bytecode.go:5612-5800): it records a spawn the engine turns into a helper
// of the fighter on, running state stateno (0 by default) of the file of its player, at pos from postype (p1 by
// default) in the space of on, facing its way, or away with a negative facing.
// pausemovetime and supermovetime let it move during a pause.
// Its size.* parameters are kept for the helper's own constants.
// ownpal (false) and remappal ({-1, 0}) are kept for the game to draw with.
// shortcut: a name written without quotes is taken, which v1.0.0 leaves out (compiler_functions.go:663-670): the loader
// of a character's files has already taken the quotes off.
// shortcut: the Ikemen GO extensions immortal, standby... are not read; clsnproxy, preserve and ownprojectile are kept
// for HelperVar alone, as is the helpertype projectile, which Ikemen GO makes nothing of either.
func applyHelper(ctrl cns.Controller, runner, on *evaluator.Context) error {
	s := evaluator.HelperSpawn{PosType: "p1", Facing: 1, RemapPal: [2]int{-1, 0}, Name: strings.Trim(strings.TrimSpace(ctrl.Parameters["name"]), `"`), From: on.Position, FromFacing: on.Facing, P2From: on.PlaceOfP2()}
	s.ScreenLeft, s.ScreenRight = on.ViewEdges()
	// Without room for one more, newHelper comes back before any parameter is read (v1.0.0, bytecode.go:5625).
	if len(on.Helpers) < evaluator.HelperMax {
		if err := readHelper(ctrl, runner, on, &s); err != nil {
			return err
		}
	}
	s.PlayerType = strings.EqualFold(strings.TrimSpace(ctrl.Parameters["helpertype"]), "player")
	s.Params.IsProjectile = hasPrefixFold(ctrl.Parameters["helpertype"], "proj")
	s.RemapsBefore = len(on.PalRemapOps)
	if runner.SpawnHelper != nil {
		runner.SpawnHelper(runner, on, s)
		return nil
	}
	on.NewHelpers = append(on.NewHelpers, s)
	return nil
}

// readHelper reads the parameters of a Helper into s, in the order Ikemen GO's compiler writes
// them (v1.0.0, compiler_functions.go:631-810), which a Random in one shows. The new helper
// stands among the player's meanwhile, with the id 0 until its id is read: newHelper comes
// before the parameters (bytecode.go:5625), so a NumHelper in its pos counts it (match
// magneto-moves-1, tick 1626), when the runner is of the player that gets it. The values are read on runner; the
// places of the helper are in the space of on (bytecode.go:5691-5695), its size.* as written.
func readHelper(ctrl cns.Controller, runner, on *evaluator.Context, s *evaluator.HelperSpawn) error {
	made := &evaluator.Context{}
	if readsHelpers(ctrl) && on.SelfSlot() == runner.SelfSlot() {
		standing := runner.Helpers
		defer func() { runner.Helpers = standing }()
		runner.Helpers = append(slices.Clone(standing), made)
	}

	readBool := func(key string, dst *bool) error {
		v, ok, err := evalOptional(ctrl, key, runner)
		if err != nil {
			return err
		}
		if ok {
			*dst = v != 0
		}
		return nil
	}
	if err := readBool("clsnproxy", &s.Params.ClsnProxy); err != nil {
		return err
	}
	if err := readBool("ownpal", &s.OwnPal); err != nil {
		return err
	}
	if err := readHelperSize(ctrl, runner, s); err != nil {
		return err
	}
	readInt := func(key string, dst *int) error {
		v, ok, err := evalOptional(ctrl, key, runner)
		if err != nil {
			return err
		}
		if ok {
			*dst = int(v)
		}
		return nil
	}
	if err := readInt("stateno", &s.StateNo); err != nil {
		return err
	}
	// keyctrl lists the numbers 1 to 3, each turning one on (bytecode.go
	// helper_keyctrl).
	if raw, ok := ctrl.Parameters["keyctrl"]; ok {
		for _, part := range evaluator.SplitList(raw) {
			v, err := evalPart(ctrl, "keyctrl", part, runner)
			if err != nil {
				return err
			}
			if m := v.Int(); m >= 1 && m <= len(s.KeyCtrl) {
				s.KeyCtrl[m-1] = true
			}
		}
	}
	if err := readInt("id", &s.ID); err != nil {
		return err
	}
	made.HelperID = s.ID
	scale := spaceScale(runner, on)
	if raw, ok := ctrl.Parameters["postype"]; ok {
		s.PosType = posTypeOf(raw)
	}
	if raw, ok := ctrl.Parameters["pos"]; ok {
		for i, part := range evaluator.SplitList(raw) {
			if i > 1 || part == "" {
				break
			}
			v, err := evalPart(ctrl, "pos", part, runner)
			if err != nil {
				return err
			}
			s.Pos[i] = v.Float() * scale
		}
	}
	for _, p := range []struct {
		key string
		dst *int
	}{{"facing", &s.Facing}, {"pausemovetime", &s.PauseMoveTime}, {"supermovetime", &s.SuperMoveTime}} {
		if err := readInt(p.key, p.dst); err != nil {
			return err
		}
	}
	remap, err := palFXList(ctrl, runner, "remappal", 1)
	if err != nil {
		return err
	}
	if len(remap) > 0 {
		s.RemapPal = [2]int{remap[0], 0}
	}
	if len(remap) > 1 {
		s.RemapPal[1] = remap[1]
	}
	for _, p := range []struct {
		key string
		dst *bool
	}{{"preserve", &s.Params.Preserve}, {"ownclsnscale", &s.OwnClsnScale}, {"ownprojectile", &s.Params.OwnProjectile}} {
		if err := readBool(p.key, p.dst); err != nil {
			return err
		}
	}
	s.Params.OwnPal, s.Params.OwnClsnScale = s.OwnPal, s.OwnClsnScale
	return nil
}

func hasPrefixFold(text, prefix string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(text)), prefix)
}

// readsHelpers reports a controller one of whose parameters may count the player's helpers or read one.
func readsHelpers(ctrl cns.Controller) bool {
	for key, raw := range ctrl.Parameters {
		if key == "name" {
			continue
		}
		if strings.Contains(strings.ToLower(raw), "helper") {
			return true
		}
	}
	return false
}

// applyDestroySelf is DestroySelf (bytecode.go:5443-5470, char.go:7125-7150): it removes the helper on
// at the end of the tick and, like ChangeState, ends its state's run when it is the runner's own
// (ApplyController reports it); a player ignores it, as does a helper under
// AssertSpecial nodestroyself.
// removeexplods (false) removes the helper's explods, those it made earlier in the
// tick included (char.go:7132-7134), removetexts (false) its texts.
// shortcut: recursive is not read.
func applyDestroySelf(ctrl cns.Controller, runner, on *evaluator.Context) error {
	if !on.IsHelper || on.Asserted.Has("nodestroyself") {
		return nil
	}
	on.Destroyed = true
	remove, ok, err := evalOptional(ctrl, "removeexplods", runner)
	if err != nil {
		return err
	}
	if ok && remove != 0 {
		on.QueueExplodRemoval(evaluator.ExplodRemoval{ID: -1, Index: -1})
	}
	remove, ok, err = evalOptional(ctrl, "removetexts", runner)
	if err != nil {
		return err
	}
	if ok && remove != 0 {
		on.RemoveTexts(-1, -1)
	}
	return nil
}

// readHelperSize keeps the size.* parameters of a Helper under the names of
// the constants they replace (bytecode.go:6191-6226).
func readHelperSize(ctrl cns.Controller, ctx *evaluator.Context, s *evaluator.HelperSpawn) error {
	for _, key := range evaluator.HelperSizeKeys() {
		param := "size." + key
		raw, found := ctrl.Parameters[param]
		if !found {
			continue
		}
		names, ok := evaluator.HelperSizeNames(key)
		if !ok {
			continue
		}
		for i, part := range evaluator.SplitList(raw) {
			if i >= len(names) || part == "" {
				break
			}
			v, err := evalPart(ctrl, param, part, ctx)
			if err != nil {
				return err
			}
			if s.Size == nil {
				s.Size = map[string]float64{}
			}
			s.Size[names[i]] = v.Float()
		}
	}
	return nil
}
