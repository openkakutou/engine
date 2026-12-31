package statemachine

import (
	"maps"
	"math"
	"strconv"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	registerActing("Explod", applyExplod)
	registerActing("RemoveExplod", applyRemoveExplod)
	registerActing("ModifyExplod", applyModifyExplod)
	registerActing("Trans", applyTrans)
}

// applyExplod is the Explod controller (bytecode.go:6186-7074, defaults
// char.go:1885-1930): it records an explod of the fighter on for the engine to make, its places in the space of on. anim
// defaults to 0, F names a common fightfx animation; postype p1, bindtime 1,
// removetime -2 (until the animation ends), facing and vfacing 1. The postype of a
// MUGEN 1.1 or an Ikemen GO character defaults to none.
// Its random parameter moves pos by a draw per part.
// Its layerno starts as the fighter's own and its palfx parameters, ownpal and
// remappal are kept for the game to draw with (readExplodColours).
// The parameters that draw a Random are evaluated in the compiler's order, those with no
// effect here too (drawnInOrder).
// shortcut: the interpolation, afterimage, xangle, yangle and the other Ikemen GO
// extensions are not applied; the draws ignore ExplodMax (512), past which
// Ikemen GO makes no explod and draws nothing.
func applyExplod(ctrl cns.Controller, runner, on *evaluator.Context) error {
	e := &readSpawn
	*e = evaluator.ExplodSpawn{PosType: "p1", Facing: 1, VFacing: 1, BindTime: 1, RemoveTime: -2, Scale: [2]float64{1, 1},
		PalFX: evaluator.NewPalFX(0), RemapPal: [2]int{-1, 0}, LayerNo: on.LayerNo, Reflection: -1}
	// Those of an Ikemen GO character too, whose mugenversion is 1.1 whatever it writes (v1.0.0,
	// bytecode.go:6202-6205, compiler.go:8152-8156).
	if runner.StatesMugenVersion() == [2]int{1, 1} {
		e.PosType = ""
	}
	if usesGoFx(ctrl) && runner.GoFxAnims == nil {
		reportUnsupported(runner, "explod:gofx")
		return nil
	}
	ctrl, err := drawnInOrder(ctrl, runner, explodBeforeRandom)
	if err != nil {
		return err
	}
	offset, err := drawRandomOffset(ctrl, runner, on)
	if err != nil {
		return err
	}
	ctrl, err = drawnInOrder(ctrl, runner, explodAfterRandom)
	if err != nil {
		return err
	}
	if err := readExplod(ctrl, runner, on, e); err != nil {
		return err
	}
	if err := readExplodColours(ctrl, runner, e, true); err != nil {
		return err
	}
	if _, ok := ctrl.Parameters["random"]; ok {
		// relativePos is a float32 (bytecode.go:6844).
		e.Pos[0] = float64(float32(e.Pos[0]) + float32(offset[0]))
		e.Pos[1] = float64(float32(e.Pos[1]) + float32(offset[1]))
	}
	e.ID = max(e.ID, 0)
	queueValid(e, on)
	return nil
}

// queueValid gives the explod to the engine, unless its animation does not exist: it is then invalid, after
// its random draws (commitExplod, char.go:7385-7394). A context that knows no animation, common or its
// character's, takes them all.
func queueValid(e *evaluator.ExplodSpawn, ctx *evaluator.Context) {
	if e.GoFx {
		if _, exists := ctx.GoFxAnims[e.Anim]; !exists {
			return
		}
	}
	if e.Common && !e.GoFx && ctx.CommonAnims != nil && !ctx.CommonAnims[e.Anim] {
		return
	}
	if _, own := ctx.Anims[e.Anim]; !e.Common && len(ctx.Anims) > 0 && !own {
		return
	}
	ctx.QueueExplod(*e)
}

// applyGameMakeAnim is GameMakeAnim, an explod of the fighter with the id 0, that NumExplod counts (gameMakeAnim.Run,
// v1.0.0, bytecode.go:7214-7271): its value is an animation of the common fightfx unless S is before it, at pos from the
// fighter less its size.draw.offset, over everything or, with under, among the fighters.
func applyGameMakeAnim(ctrl cns.Controller, runner, on *evaluator.Context) error {
	e := &readSpawn
	*e = evaluator.ExplodSpawn{PosType: "p1", Facing: 1, VFacing: 1, BindTime: 1, RemoveTime: -2, Scale: [2]float64{1, 1},
		PalFX: evaluator.NewPalFX(0), RemapPal: [2]int{-1, 0}, Reflection: -1, OwnPal: true, LayerNo: 1, SprPriority: math.MinInt32}
	scale := spaceScale(runner, on)
	for i, part := range evaluator.SplitList(ctrl.Parameters["pos"]) {
		if i >= len(e.Pos) || part == "" {
			break
		}
		v, err := evalPart(ctrl, "pos", part, runner)
		if err != nil {
			return err
		}
		e.Pos[i] = v.Float() * scale
	}
	offset, err := drawRandomOffset(ctrl, runner, on)
	if err != nil {
		return err
	}
	under, _, err := evalOptional(ctrl, "under", runner)
	if err != nil {
		return err
	}
	if under != 0 {
		e.LayerNo = 0
	}
	// Without a value it is the fighter's own animation 0 (compiler_functions.go:1183-1193: value is optional).
	if value := strings.TrimSpace(ctrl.Parameters["value"]); value != "" {
		prefix, number := splitAnimPrefix(value)
		e.Common = !strings.EqualFold(prefix, "s")
		v, err := evalPart(ctrl, "value", number, runner)
		if err != nil {
			return err
		}
		e.Anim = v.Int()
	}
	for i, key := range [2]string{"size.draw.offset.x", "size.draw.offset.y"} {
		drawn := float32(on.Consts.Lookup(key).Float())
		e.Pos[i] = float64(float32(e.Pos[i]) + float32(offset[i]) - drawn)
	}
	queueValid(e, on)
	return nil
}

// readSpawn and readModification are where an Explod and a ModifyExplod are read
// before they are queued: one value each, reused, since the simulation is
// single-threaded.
var (
	readSpawn        evaluator.ExplodSpawn
	readModification evaluator.ExplodModification
)

// readExplodColours reads into e what an Explod says of its colours: ownpal
// (which an animation of a prefix other than s turns on whatever it says, as
// anim is read after it, compiler_functions.go:1018, 1040; bytecode.go:6806-6820),
// remappal and the palfx parameters.
// shortcut: the interpolation of an explod's PalFX is not applied.
func readExplodColours(ctrl cns.Controller, ctx *evaluator.Context, e *evaluator.ExplodSpawn, palfx bool) error {
	own, ok, err := evalOptional(ctrl, "ownpal", ctx)
	if err != nil {
		return err
	}
	if ok {
		e.OwnPal = own != 0
	}
	if e.Common {
		e.OwnPal = true
	}
	remap, err := palFXList(ctrl, ctx, "remappal", 1)
	if err != nil {
		return err
	}
	// A common fightfx explod has no remap (char.go:7441-7442).
	if len(remap) > 0 && !e.Common {
		e.RemapPal = [2]int{remap[0], 0}
	}
	if len(remap) > 1 && !e.Common {
		e.RemapPal[1] = remap[1]
	}
	if !palfx {
		return nil
	}
	ops, err := palFXOps(ctrl, ctx, "palfx.")
	if err != nil {
		return err
	}
	e.PalFXOps = ops
	for _, op := range ops {
		evaluator.ApplyPalFXOp(&e.PalFX, op)
	}
	return nil
}

// usesGoFx reports an Explod whose anim names the GO fightfx, "GO 5", the
// prefix of Ikemen GO's data/gofx/gofx.def (defaultConfig.ini Common.Fx, used
// by tag.zss:46-60).
// The engine loads no gofx.def: without the animations a host gives (FighterProgram.GoFxAnimLengths) such an
// Explod is not made and is reported in Unsupported as "explod:gofx".
func usesGoFx(ctrl cns.Controller) bool {
	return hasGoFxPrefix(strings.TrimSpace(ctrl.Parameters["anim"]))
}

// hasGoFxPrefix reports a value that starts with GO and no other letter.
func hasGoFxPrefix(raw string) bool {
	return len(raw) > 2 && strings.EqualFold(raw[:2], "go") && !isASCIILetter(raw[2])
}

// transAlpha is each trans type's default source and destination alpha
// (paramTrans, compiler.go:6874-6904).
var transAlpha = map[string][2]int{
	"default": {255, 0}, "none": {255, 0}, "add": {255, 255}, "add1": {255, 128},
	"addalpha": {255, 0}, "sub": {255, 255}, "subadd": {255, 255},
}

// readTrans reads trans and alpha (paramTrans): the type, its default alpha
// unless alpha gives one; a blank or unknown type, or alpha without trans,
// is ignored as Ikemen GO does in a CNS file.
func readTrans(ctrl cns.Controller, ctx *evaluator.Context, e *evaluator.ExplodSpawn) error {
	trans, alpha, ok, err := transOf(ctrl, ctx)
	if err != nil || !ok {
		return err
	}
	e.Trans, e.Alpha = trans, alpha
	return nil
}

// transOf is ctrl's trans type and alpha; ok is false without a known type.
func transOf(ctrl cns.Controller, ctx *evaluator.Context) (string, [2]int, bool, error) {
	raw, ok := ctrl.Parameters["trans"]
	trans := strings.ToLower(strings.TrimSpace(raw))
	alpha, known := transAlpha[trans]
	if !ok || !known {
		return "", [2]int{}, false, nil
	}
	// The alpha of "sub" is only read for a character of Ikemen GO (v1.0.0, compiler.go:6500).
	if trans == "sub" && !ctx.RunsIkemenStates() {
		return trans, alpha, true, nil
	}
	if a, ok := ctrl.Parameters["alpha"]; ok {
		for i, part := range evaluator.SplitList(a) {
			if i > 1 || part == "" {
				break
			}
			v, err := evalPart(ctrl, "alpha", part, ctx)
			if err != nil {
				return "", [2]int{}, false, err
			}
			alpha[i] = min(max(v.Int(), 0), 255)
		}
	}
	return trans, alpha, true, nil
}

// drawRandomOffset is the random parameter of Explod, ModifyExplod and
// GameMakeAnim (bytecode.go:6255-6261): for each part, up to three, v is
// evaluated and RandF(-v/2, v/2) drawn in the space of on, even for the third, which the engine
// has no depth to give to. It returns the first two draws.
func drawRandomOffset(ctrl cns.Controller, runner, on *evaluator.Context) ([2]float64, error) {
	var offset [2]float64
	raw, ok := ctrl.Parameters["random"]
	if !ok {
		return offset, nil
	}
	for i, part := range evaluator.SplitList(raw) {
		if i > 2 || part == "" {
			break
		}
		v, err := evalPart(ctrl, "random", part, runner)
		if err != nil {
			return offset, err
		}
		half := float32(v.Float()) / 2 * float32(spaceScale(runner, on))
		drawn := evaluator.RandomFloat(runner, -half, half)
		if i < 2 {
			offset[i] = float64(drawn)
		}
	}
	return offset, nil
}

// readExplod reads into e the Explod parameters ctrl writes, leaving the
// others as they are.
func readExplod(ctrl cns.Controller, runner, on *evaluator.Context, e *evaluator.ExplodSpawn) error {
	if err := readTrans(ctrl, runner, e); err != nil {
		return err
	}
	if raw, ok := ctrl.Parameters["shadow"]; ok {
		for i, part := range evaluator.SplitList(raw) {
			if i > 2 || part == "" {
				break
			}
			v, err := evalPart(ctrl, "shadow", part, runner)
			if err != nil {
				return err
			}
			e.Shadow[i] = v.Int()
		}
	}
	if v, ok, err := evalOptional(ctrl, "reflection", runner); err != nil {
		return err
	} else if ok {
		e.Reflection = int(v)
	}
	if raw, ok := ctrl.Parameters["anim"]; ok {
		prefix, number := splitAnimPrefix(raw)
		e.GoFx = usesGoFx(ctrl)
		if e.GoFx || strings.EqualFold(prefix, "f") {
			e.Common = true
		}
		v, err := evaluator.EvaluateMut(number, runner)
		if err != nil {
			return err
		}
		e.Anim = v.Int()
	}
	ints := []struct {
		key string
		dst *int
	}{{"id", &e.ID}, {"bindtime", &e.BindTime}, {"removetime", &e.RemoveTime}, {"sprpriority", &e.SprPriority},
		{"supermovetime", &e.SuperMoveTime}, {"pausemovetime", &e.PauseMoveTime}}
	for _, p := range ints {
		v, ok, err := evalOptional(ctrl, p.key, runner)
		if err != nil {
			return err
		}
		if ok {
			*p.dst = int(v)
		}
	}
	if v, ok, err := evalOptional(ctrl, "ignorehitpause", runner); err != nil {
		return err
	} else if ok {
		e.HoldsInHitPause = v == 0
	}
	bindID, hasBind, err := evalOptional(ctrl, "bindid", runner)
	if err != nil {
		return err
	}
	if hasBind {
		e.HasBind = true
		e.BindID = int(bindID)
		e.Bind, e.BindExists = runner.RefOfID(e.BindID)
		if bindID == -1 {
			// The fighter itself (v1.0.0, bytecode.go:6398-6403, 7068-7075).
			e.Bind, e.BindExists = evaluator.TargetRef{Slot: on.SelfSlot(), Serial: on.HelperSerial}, true
		}
	}
	superMove, hasSuperMove, err := evalOptional(ctrl, "supermove", runner)
	if err != nil {
		return err
	}
	_, hasTime := ctrl.Parameters["supermovetime"]
	if hasSuperMove && superMove != 0 && !hasTime {
		e.SuperMoveTime = -1
	}
	flags := []struct {
		key string
		dst *int
	}{{"facing", &e.Facing}, {"vfacing", &e.VFacing}}
	for _, p := range flags {
		v, ok, err := evalOptional(ctrl, p.key, runner)
		if err != nil {
			return err
		}
		if ok && v < 0 {
			*p.dst = -1
		}
	}
	bools := []struct {
		key string
		dst *bool
	}{{"ontop", &e.OnTop}, {"removeongethit", &e.RemoveOnGetHit}}
	for _, p := range bools {
		v, ok, err := evalOptional(ctrl, p.key, runner)
		if err != nil {
			return err
		}
		if ok {
			*p.dst = v != 0
		}
	}
	if err := readExplodLayer(ctrl, runner, e); err != nil {
		return err
	}
	if raw, ok := ctrl.Parameters["postype"]; ok {
		e.PosType = posTypeOf(raw)
		if e.PosType == "none" {
			e.PosType = ""
		}
	}
	if raw, ok := ctrl.Parameters["space"]; ok {
		e.Space = explodSpace(raw)
	}
	scale := spaceScale(runner, on)
	pairs := []struct {
		key    string
		dst    *[2]float64
		factor float64
	}{{"pos", &e.Pos, scale}, {"vel", &e.Vel, scale}, {"accel", &e.Accel, scale}, {"scale", &e.Scale, 1}}
	for _, p := range pairs {
		raw, ok := ctrl.Parameters[p.key]
		// vel, else velocity (compiler_functions.go:894-906).
		if !ok && p.key == "vel" {
			raw, ok = ctrl.Parameters["velocity"]
		}
		if !ok {
			continue
		}
		for i, part := range evaluator.SplitList(raw) {
			if i > 1 || part == "" {
				break
			}
			v, err := evalPart(ctrl, p.key, part, runner)
			if err != nil {
				return err
			}
			p.dst[i] = v.Float() * p.factor
		}
	}
	angle, ok, err := evalOptional(ctrl, "angle", runner)
	if err != nil {
		return err
	}
	if ok {
		e.Angle = float64(float32(angle))
	}
	return nil
}

// readExplodLayer reads ontop, under and layerno in the order Ikemen GO
// compiles them (compiler_functions.go:979-991): ontop is layer 1 with a
// sprpriority of 0, not ontop is layer 0, and a written layerno then decides
// the layer, -1, 0 or 1 (bytecode.go:6900-6923).
func readExplodLayer(ctrl cns.Controller, ctx *evaluator.Context, e *evaluator.ExplodSpawn) error {
	if _, ok := ctrl.Parameters["ontop"]; ok {
		e.LayerNo = 0
		if e.OnTop {
			e.LayerNo, e.SprPriority = 1, 0
		}
	}
	under, ok, err := evalOptional(ctrl, "under", ctx)
	if err != nil {
		return err
	}
	if ok {
		e.Under = under != 0
	}
	layer, ok, err := evalOptional(ctrl, "layerno", ctx)
	if err != nil {
		return err
	}
	if ok {
		e.LayerNo = min(max(int(layer), -1), 1)
	}
	return nil
}

// explodSpace is the space parameter (paramSpace, compiler.go:6771-6797):
// "stage" or "screen" in any case; none and anything else are the unset
// space, which Ikemen GO takes from the postype.
func explodSpace(raw string) string {
	space := strings.ToLower(strings.TrimSpace(raw))
	if space == "stage" || space == "screen" {
		return space
	}
	return ""
}

// posTypeOf reads a postype by its first letter, "p2" apart: a character that writes
// "postype = L" means left (paramPostype, v1.0.0, compiler.go:6270-6297).
func posTypeOf(raw string) string {
	written := strings.ToLower(strings.TrimSpace(raw))
	if strings.HasPrefix(written, "p2") {
		return "p2"
	}
	for _, name := range []string{"p1", "front", "back", "left", "right", "none"} {
		if written != "" && written[0] == name[0] {
			return name
		}
	}
	return written
}

// applyRemoveExplod is RemoveExplod (bytecode.go:12321-12340): it removes
// the fighter's explods with that id, all without one, or the one of them that
// index names.
func applyRemoveExplod(ctrl cns.Controller, runner, on *evaluator.Context) error {
	id := -1
	v, ok, err := evalOptional(ctrl, "id", runner)
	if err != nil {
		return err
	}
	if ok {
		id = int(v)
	}
	index := -1
	if v, ok, err = evalOptional(ctrl, "index", runner); err != nil {
		return err
	}
	if ok {
		index = int(v)
	}
	on.QueueExplodRemoval(evaluator.ExplodRemoval{ID: id, Index: index})
	return nil
}

// applyModifyExplod is ModifyExplod (bytecode.go:7158-7560): the fighter's
// explods with that id (all without one) take the parameters it writes; a
// MUGEN character's pos, vel, accel, facing and vfacing need a postype too;
// an Ikemen GO character's positive bindtime and removetime count from the
// explod's age.
// shortcut: the parameters Explod does not read are ignored.
func applyModifyExplod(ctrl cns.Controller, runner, on *evaluator.Context) error {
	m := &readModification
	*m = evaluator.ExplodModification{Relative: runner.RunsIkemenStates()}
	m.Index = -1
	m.ID, m.Facing, m.VFacing, m.Scale = -1, 1, 1, [2]float64{1, 1}
	m.RemapPal = [2]int{-1, 0}
	// the index, remappal and the id first, and nothing more without an explod of it. The others in the
	// compiler's order, but for those a MUGEN character may not change without a postype (v1.0.0,
	// bytecode.go:6596-6640, 6684-6900; compiler_functions.go:858-863).
	index, hasIndex, err := evalOptional(ctrl, "index", runner)
	if err != nil {
		return err
	}
	if hasIndex {
		m.Index = int(index)
	}
	if ctrl, err = drawnInOrder(ctrl, runner, []string{"remappal"}); err != nil {
		return err
	}
	id, hasID, err := evalOptional(ctrl, "id", runner)
	if err != nil {
		return err
	}
	if hasID {
		ctrl.Parameters = maps.Clone(ctrl.Parameters)
		ctrl.Parameters["id"] = strconv.Itoa(int(id))
		m.ID = int(id)
	}
	if !on.HasExplod(m.ID, m.Index) {
		return nil
	}
	_, hasPosType := ctrl.Parameters["postype"]
	unlocked := runner.RunsIkemenStates() || hasPosType
	if !unlocked {
		ctrl.Parameters = maps.Clone(ctrl.Parameters)
		for _, key := range [...]string{"space", "facing", "vfacing", "pos", "random", "vel", "velocity", "accel"} {
			delete(ctrl.Parameters, key)
		}
	}
	if ctrl, err = drawnInOrder(ctrl, runner, explodBeforeRandom); err != nil {
		return err
	}
	if m.PosOffset, err = drawRandomOffset(ctrl, runner, on); err != nil {
		return err
	}
	if ctrl, err = drawnInOrder(ctrl, runner, explodAfterRandom); err != nil {
		return err
	}
	if err := readExplod(ctrl, runner, on, &m.ExplodSpawn); err != nil {
		return err
	}
	if err := readExplodColours(ctrl, runner, &m.ExplodSpawn, false); err != nil {
		return err
	}
	// The palfx parameters are read once for each explod reached that has a palette
	// of its own, none when there is none: what they draw or assign follows
	// (bytecode.go:7710-7717).
	if writesPalFX(ctrl) {
		for _, own := range on.ExplodsWithOwnPal(m.ID, m.Index) {
			var ops []evaluator.PalFXOp
			if own {
				var err error
				if ops, err = palFXOps(ctrl, runner, "palfx."); err != nil {
					return err
				}
			}
			m.PalFXOpsEach = append(m.PalFXOpsEach, ops)
		}
	}
	has := func(key string) bool {
		_, ok := ctrl.Parameters[key]
		return ok
	}
	m.SetPosType = has("postype")
	m.SetPos = has("pos")
	m.SetVel = has("vel") || has("velocity")
	m.SetAccel = has("accel")
	m.SetFacing = has("facing")
	m.SetVFacing = has("vfacing")
	m.SetBindTime, m.SetRemoveTime, m.SetSprPriority = has("bindtime"), has("removetime"), has("sprpriority")
	m.SetOnTop, m.SetRemoveOnGetHit = has("ontop"), has("removeongethit")
	// A MUGEN character could not modify the anim (bytecode.go:7498-7502).
	m.SetAnim = runner.RunsIkemenStates() && has("anim")
	m.SetScale, m.SetAngle = has("scale"), has("angle")
	m.SetRemapPal = has("remappal")
	m.SetReflection = has("reflection")
	if raw, ok := ctrl.Parameters["shadow"]; ok {
		m.ShadowSet = min(len(evaluator.SplitList(raw)), 3)
	}
	m.SetLayerNo, m.SetUnder = has("layerno"), has("under")
	m.SetSpace = has("space")
	m.ResetPlacement = !runner.RunsIkemenStates() && m.SetPosType
	m.SetTrans = m.Trans != ""
	m.SetHoldsInHitPause = has("ignorehitpause")
	m.SetSuperMoveTime, m.SetPauseMoveTime = has("supermove") || has("supermovetime"), has("pausemovetime")
	on.QueueExplodModification(*m)
	return nil
}

// applyTrans is the Trans controller (bytecode.go trans.Run): the fighter
// is drawn with that trans type and alpha this tick.
func applyTrans(ctrl cns.Controller, runner, on *evaluator.Context) error {
	trans, alpha, ok, err := transOf(ctrl, runner)
	if err != nil || !ok {
		return err
	}
	on.Trans, on.TransAlpha = trans, alpha
	return nil
}
