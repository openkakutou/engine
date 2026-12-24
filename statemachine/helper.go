package statemachine

import (
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	RegisterController("Helper", applyHelper)
	RegisterController("DestroySelf", applyDestroySelf)
}

// applyHelper is the Helper controller (Ikemen GO helper.Run,
// bytecode.go:6161-6300): it records a spawn the engine turns into a helper
// running state stateno (0 by default) at pos from postype (p1 by default),
// facing the spawner's way, or away with a negative facing.
// pausemovetime and supermovetime let it move during a pause.
// Its size.* parameters are kept for the helper's own constants.
// ownpal (false) and remappal ({-1, 0}) are kept for the game to draw with.
// shortcut: the Ikemen GO extensions (immortal, preserve, standby...) are not read.
func applyHelper(ctrl cns.Controller, ctx *evaluator.Context) error {
	s := evaluator.HelperSpawn{PosType: "p1", Facing: 1, RemapPal: [2]int{-1, 0}, Name: strings.Trim(strings.TrimSpace(ctrl.Parameters["name"]), `"`), From: ctx.Position, FromFacing: ctx.Facing, P2From: ctx.P2}
	s.ScreenLeft, s.ScreenRight = ctx.ViewEdges()
	ints := []struct {
		key string
		dst *int
	}{{"id", &s.ID}, {"stateno", &s.StateNo}, {"facing", &s.Facing},
		{"pausemovetime", &s.PauseMoveTime}, {"supermovetime", &s.SuperMoveTime}}
	for _, p := range ints {
		v, ok, err := evalOptional(ctrl, p.key, ctx)
		if err != nil {
			return err
		}
		if ok {
			*p.dst = int(v)
		}
	}
	// keyctrl lists the numbers 1 to 3, each turning one on (bytecode.go
	// helper_keyctrl).
	if raw, ok := ctrl.Parameters["keyctrl"]; ok {
		for _, part := range evaluator.SplitList(raw) {
			v, err := evalPart(ctrl, "keyctrl", part, ctx)
			if err != nil {
				return err
			}
			if m := v.Int(); m >= 1 && m <= len(s.KeyCtrl) {
				s.KeyCtrl[m-1] = true
			}
		}
	}
	if raw, ok := ctrl.Parameters["postype"]; ok {
		s.PosType = strings.ToLower(strings.TrimSpace(raw))
	}
	if raw, ok := ctrl.Parameters["pos"]; ok {
		for i, part := range evaluator.SplitList(raw) {
			if i > 1 || part == "" {
				break
			}
			v, err := evalPart(ctrl, "pos", part, ctx)
			if err != nil {
				return err
			}
			s.Pos[i] = v.Float()
		}
	}
	own, hasOwn, err := evalOptional(ctrl, "ownpal", ctx)
	if err != nil {
		return err
	}
	if hasOwn {
		s.OwnPal = own != 0
	}
	ownScale, hasOwnScale, err := evalOptional(ctrl, "ownclsnscale", ctx)
	if err != nil {
		return err
	}
	if hasOwnScale {
		s.OwnClsnScale = ownScale != 0
	}
	remap, err := palFXList(ctrl, ctx, "remappal", 1)
	if err != nil {
		return err
	}
	if len(remap) > 0 {
		s.RemapPal = [2]int{remap[0], 0}
	}
	if len(remap) > 1 {
		s.RemapPal[1] = remap[1]
	}
	if err := readHelperSize(ctrl, ctx, &s); err != nil {
		return err
	}
	s.RemapsBefore = len(ctx.PalRemapOps)
	if ctx.SpawnHelper != nil {
		ctx.SpawnHelper(ctx, s)
		return nil
	}
	ctx.NewHelpers = append(ctx.NewHelpers, s)
	return nil
}

// applyDestroySelf is DestroySelf (char.go:7125-7150): it removes a helper
// at the end of the tick and, like ChangeState, ends its state's run
// (ApplyController reports it); a player ignores it, as does a helper under
// AssertSpecial nodestroyself.
// removeexplods (false) removes the helper's explods, those it made earlier in the
// tick included (char.go:7132-7134).
// shortcut: recursive and removetexts are not read.
func applyDestroySelf(ctrl cns.Controller, ctx *evaluator.Context) error {
	if !ctx.IsHelper || ctx.Asserted.Has("nodestroyself") {
		return nil
	}
	ctx.Destroyed = true
	remove, ok, err := evalOptional(ctrl, "removeexplods", ctx)
	if err != nil {
		return err
	}
	if ok && remove != 0 {
		ctx.QueueExplodRemoval(evaluator.ExplodRemoval{ID: -1})
	}
	return nil
}

// readHelperSize keeps the size.* parameters of a Helper under the names of
// the constants they replace (bytecode.go:6191-6226).
func readHelperSize(ctrl cns.Controller, ctx *evaluator.Context, s *evaluator.HelperSpawn) error {
	for param, raw := range ctrl.Parameters {
		key, found := strings.CutPrefix(param, "size.")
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
