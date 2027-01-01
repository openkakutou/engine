package evaluator

import (
	"fmt"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/hitdetect"
	"github.com/openkakutou/engine/v2/match"
)

// ProjectileState is an active projectile as ProjVar and ProjClsnOverlap read it: as the controllers of the turn have
// left it, before it moves in the tick (Projectile, v1.0.0, char.go:2405-2475). Lengths are in its own space, y down.
type ProjectileState struct {
	ID, Anim int
	// AnimElapsed is how long its animation has played.
	AnimElapsed int
	// Time is how many ticks it has lived, those of a pause that holds it or of a hit pause left out.
	Time   int
	Facing match.Facing
	// Scl is the ratio of its space to the common one.
	Scl                             float64
	Pos, Vel, Accel, VelMul, RemVel [2]float64
	Scale                           [2]float64
	Angle                           float64
	HitAnim, RemAnim, CancelAnim    int
	Hits, HitsMax, Priority         int
	KeepsOnHit                      bool
	RemoveTime, MissTime            int
	PauseMoveTime, SuperMoveTime    int
	EdgeBound, StageBound           int
	HeightBound                     [2]int
	SprPriority, LayerNo            int
	Shadow                          [3]int
	Side                            match.Side
	// Attr is the attr of its HitDef, GuardFlag and HitFlag its flags (combat.HitHigh and the like).
	Attr, GuardFlag, HitFlag int32
	// Position and Space place its boxes.
	Position match.Position
	Space    hitdetect.Space
	// Remaps are the palette remaps it is drawn with.
	Remaps PalRemaps
}

// projectileReader reads one variable of a projectile for ctx, its owner.
type projectileReader func(ctx *Context, p *ProjectileState) Value

// compileProjVar is ProjVar(id, index, name): the active projectile of the player with that id, any for a negative one,
// index counting from 0 those that match in the order they were thrown. Without such a projectile it is undefined, as
// for a helper, whose projectiles are its player's (getSingleProj, v1.0.0, char.go:7664-7722, bytecode.go:3913-4049).
// The flags of attr, guardflag and hitflag are its fourth argument: the parser makes them of "= HLA".
func compileProjVar(n callNode) code {
	if len(n.args) < 3 {
		return failing(fmt.Errorf("evaluator: ProjVar() expects 3 arguments, got %d", len(n.args)))
	}
	name, ok := n.args[2].(identifierNode)
	if !ok {
		return failing(fmt.Errorf("evaluator: ProjVar() expects a variable name"))
	}
	read := projectileFlag(n)
	if read == nil {
		read = projectileVariable(name.name)
	}
	if read == nil {
		return failing(fmt.Errorf("evaluator: ProjVar: unknown variable %q", name.name))
	}
	return apply2To(n.args[0], n.args[1], func(ctx *Context, id, index Value) Value {
		p, found := ctx.projectileSeen(id.Int(), index.Int())
		if !found {
			return undefined
		}
		return read(ctx, &p)
	})
}

// projectileSeen is the active projectile of the fighter that id and index name, found false for none.
func (c *Context) projectileSeen(id, index int) (p ProjectileState, found bool) {
	run := c.runner()
	if c.IsHelper || index < 0 || run.SeeProjectile == nil {
		return ProjectileState{}, false
	}
	return run.SeeProjectile(run, c, id, index)
}

// projectileFlag reads the variables that are compared to flags, nil for another.
func projectileFlag(n callNode) projectileReader {
	if len(n.args) != 4 {
		return nil
	}
	mask, ok := n.args[3].(numberNode)
	if !ok {
		return nil
	}
	flags := int32(mask.value)
	switch n.args[2].(identifierNode).name {
	case "attr":
		return func(_ *Context, p *ProjectileState) Value { return boolValue(attrMatches(flags, p.Attr)) }
	case "guardflag":
		return func(_ *Context, p *ProjectileState) Value { return boolValue(p.GuardFlag&flags != 0) }
	case "hitflag":
		return func(_ *Context, p *ProjectileState) Value { return boolValue(p.HitFlag&flags != 0) }
	}
	return nil
}

// projectileVariable reads the variables that are not flags, nil for an unknown one.
func projectileVariable(name string) projectileReader {
	if length := projectileLength(name); length != nil {
		return func(ctx *Context, p *ProjectileState) Value {
			return floatValue(float64(p.toReader(length(p), ctx)))
		}
	}
	if bound := projectileBound(name); bound != nil {
		return func(ctx *Context, p *ProjectileState) Value {
			return intValue(float64(int32(p.toReader(float64(bound(p)), ctx))))
		}
	}
	if number := projectileNumber(name); number != nil {
		return func(_ *Context, p *ProjectileState) Value { return intValue(float64(number(p))) }
	}
	switch name {
	case "pos x":
		return func(ctx *Context, p *ProjectileState) Value {
			x := float32(p.Pos[0])*float32(p.Scl) - float32(viewCamera(ctx).Pos[0])
			return floatValue(float64(x / float32(ctx.readerScl())))
		}
	case "animelem":
		return func(ctx *Context, p *ProjectileState) Value {
			elem, _ := ElementAt(ctx.Anims[p.Anim], p.AnimElapsed)
			return intValue(float64(elem + 1))
		}
	case "drawpal.group":
		return func(ctx *Context, p *ProjectileState) Value { return intValue(float64(ctx.effectDrawPal(p.Remaps, 0))) }
	case "drawpal.index":
		return func(ctx *Context, p *ProjectileState) Value { return intValue(float64(ctx.effectDrawPal(p.Remaps, 1))) }
	case "projremove":
		return func(_ *Context, p *ProjectileState) Value { return boolValue(!p.KeepsOnHit) }
	}
	ratio := projectileRatio(name)
	if ratio == nil {
		return nil
	}
	return func(_ *Context, p *ProjectileState) Value { return floatValue(match.Float32(ratio(p))) }
}

// toReader is a length of the projectile in the space of the fighter that reads it.
func (p *ProjectileState) toReader(length float64, ctx *Context) float32 {
	return float32(length) * float32(p.Scl) / float32(ctx.readerScl())
}

// projectileLength reads the variables that are lengths, nil for another.
func projectileLength(name string) func(p *ProjectileState) float64 {
	switch name {
	case "accel x":
		return func(p *ProjectileState) float64 { return p.Accel[0] }
	case "accel y":
		return func(p *ProjectileState) float64 { return p.Accel[1] }
	case "vel x":
		return func(p *ProjectileState) float64 { return p.Vel[0] }
	case "vel y":
		return func(p *ProjectileState) float64 { return p.Vel[1] }
	case "remvelocity x":
		return func(p *ProjectileState) float64 { return p.RemVel[0] }
	case "remvelocity y":
		return func(p *ProjectileState) float64 { return p.RemVel[1] }
	case "pos y":
		return func(p *ProjectileState) float64 { return p.Pos[1] }
	case "accel z", "vel z", "remvelocity z", "pos z":
		return func(*ProjectileState) float64 { return 0 }
	}
	return nil
}

// projectileBound reads the variables that are lengths cut to a whole number, nil for another.
func projectileBound(name string) func(p *ProjectileState) int {
	switch name {
	case "lowbound":
		return func(p *ProjectileState) int { return p.HeightBound[0] }
	case "highbound":
		return func(p *ProjectileState) int { return p.HeightBound[1] }
	case "projedgebound":
		return func(p *ProjectileState) int { return p.EdgeBound }
	case "projstagebound":
		return func(p *ProjectileState) int { return p.StageBound }
	}
	return nil
}

// projectileRatio reads the variables with decimals that are no lengths, nil for another.
// shortcut: the xangle, yangle and xshear of a projectile are not read by the engine: they are always those of one that
// writes none.
func projectileRatio(name string) func(p *ProjectileState) float64 {
	switch name {
	case "angle":
		return func(p *ProjectileState) float64 { return p.Angle }
	case "angle x", "angle y", "xshear":
		return func(*ProjectileState) float64 { return 0 }
	case "facing":
		return func(p *ProjectileState) float64 { return facingSign(p.Facing) }
	case "scale x":
		return func(p *ProjectileState) float64 { return p.Scale[0] }
	case "scale y":
		return func(p *ProjectileState) float64 { return p.Scale[1] }
	case "velmul x":
		return func(p *ProjectileState) float64 { return p.VelMul[0] }
	case "velmul y":
		return func(p *ProjectileState) float64 { return p.VelMul[1] }
	case "velmul z":
		return func(*ProjectileState) float64 { return 1 }
	}
	return nil
}

// projectileNumber reads the variables that are whole numbers, nil for another.
func projectileNumber(name string) func(p *ProjectileState) int {
	switch name {
	case "anim":
		return func(p *ProjectileState) int { return p.Anim }
	case "pausemovetime":
		return func(p *ProjectileState) int { return p.PauseMoveTime }
	case "projcancelanim":
		return func(p *ProjectileState) int { return p.CancelAnim }
	case "projhitanim":
		return func(p *ProjectileState) int { return p.HitAnim }
	case "projhits":
		return func(p *ProjectileState) int { return p.Hits }
	case "projhitsmax":
		return func(p *ProjectileState) int { return p.HitsMax }
	case "projid":
		return func(p *ProjectileState) int { return p.ID }
	case "projlayerno":
		return func(p *ProjectileState) int { return p.LayerNo }
	case "projmisstime":
		return func(p *ProjectileState) int { return p.MissTime }
	case "projpriority":
		return func(p *ProjectileState) int { return p.Priority }
	case "projremanim":
		return func(p *ProjectileState) int { return p.RemAnim }
	case "projremovetime":
		return func(p *ProjectileState) int { return p.RemoveTime }
	case "projsprpriority":
		return func(p *ProjectileState) int { return p.SprPriority }
	case "shadow r":
		return func(p *ProjectileState) int { return p.Shadow[0] }
	case "shadow g":
		return func(p *ProjectileState) int { return p.Shadow[1] }
	case "shadow b":
		return func(p *ProjectileState) int { return p.Shadow[2] }
	case "supermovetime":
		return func(p *ProjectileState) int { return p.SuperMoveTime }
	case "teamside":
		return func(p *ProjectileState) int { return int(p.Side) + 1 }
	case "time":
		return func(p *ProjectileState) int { return p.Time }
	}
	return nil
}

// compileProjClsnOverlap is ProjClsnOverlap(index, id, box): whether a box of the fighter's index-th active projectile,
// Clsn1 or Clsn2, touches a box of that kind of the player or helper with that id (projClsnOverlapTrigger, v1.0.0,
// char.go:10386-10416).
// shortcut: the p2clsnrequire of the projectile, which it looks at too, is not read.
func compileProjClsnOverlap(n callNode) code {
	if len(n.args) != 3 {
		return failing(fmt.Errorf("evaluator: ProjClsnOverlap() expects 3 arguments, got %d", len(n.args)))
	}
	kind, err := boxKindOf(n.args[2])
	if err != nil {
		return failing(err)
	}
	return apply2To(n.args[0], n.args[1], func(ctx *Context, index, id Value) Value {
		return boolValue(ctx.projectileOverlaps(index.Int(), id.Int(), kind))
	})
}

func (c *Context) projectileOverlaps(index, id int, kind boxKind) bool {
	p, found := c.projectileSeen(-1, index)
	if !found {
		return false
	}
	other := c.runner().OfID(id)
	if other == nil || other.Standby || other.Destroyed {
		return false
	}
	anim := c.Anims[p.Anim]
	if len(anim.Frames) == 0 {
		return false
	}
	elem, _ := ElementAt(anim, p.AnimElapsed)
	frame := anim.Frames[elem]
	if other.Asserted.Has("projtypecollision") {
		kind = boxClsn2
		return withRedirect(other, c, noP2, func(read *Context) bool { return p.touches(frame.Clsn2, read, kind) })
	}
	return withRedirect(other, c, noP2, func(read *Context) bool {
		return p.touches(frame.Clsn1, read, kind) || p.touches(frame.Clsn2, read, kind)
	})
}

// touches is whether a box of the projectile, of the boxes given, touches one of that kind of the fighter read, its scale,
// its angle and its overridden boxes included, a size box taken away touching nothing (projClsnCheckSingle, v1.0.0,
// char.go:10300-10382).
func (p *ProjectileState) touches(boxes []air.ClsnBox, read *Context, kind boxKind) bool {
	theirs, ok := read.boxSide(kind)
	if !ok {
		return false
	}
	return BoxesTouch(ClsnSide{Position: p.Position, Facing: p.Facing, Space: p.Space, Boxes: boxes}, theirs)
}
