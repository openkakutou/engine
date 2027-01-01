package evaluator

import (
	"fmt"
	"strings"
)

// redirectKinds are the redirection keywords.
var redirectKinds = map[string]bool{
	"p2": true, "enemy": true, "enemynear": true, "target": true,
	"root": true, "parent": true, "helper": true, "playerid": true,
	"player": true, "partner": true, "playerindex": true, "stateowner": true, "helperindex": true,
}

// IsRedirect reports whether word (any case) is a redirection keyword, which
// takes the comma after it (and after its "(index)") as its own.
func IsRedirect(word string) bool {
	_, ok := redirectKinds[strings.ToLower(word)]
	return ok
}

// redirectNode is "p2, trigger", "enemy(n), trigger", "enemyNear(n), trigger"
// or "target(id), trigger": the inner trigger read on another fighter. kind is
// lower-case, arg the optional index (nil when absent).
type redirectNode struct {
	kind  string
	arg   node
	inner node
	// reads is what inner reads of the enemies of the fighter it is redirected to.
	reads redirectedP2
}

func (redirectNode) isNode() {}

// hitDefAttrNode is "HitDefAttr = attr" or "HitDefAttr != attr", or the same comparison of another attr.
type hitDefAttrNode struct {
	attr int32
	not  bool
	of   attrSource
}

// attrSource is whose attr a hitDefAttrNode compares.
type attrSource int

const (
	attrOfHitDef      attrSource = iota // HitDefAttr
	attrOfReversalDef                   // Ikemen GO's ReversalDefAttr
	attrOfHitTaken                      // Ikemen GO's GetHitVar(attr)
)

func (hitDefAttrNode) isNode() {}

// compileRedirect reads n.inner on the fighter the redirection names. A
// redirection to a fighter that does not exist reads 0 (Ikemen GO's nil char,
// whose triggers are undefined, bytecode.go:2298-2308).
func compileRedirect(n redirectNode) code {
	if n.namesPlayer() && n.arg == nil {
		return failing(fmt.Errorf("evaluator: %s needs an argument", n.kind))
	}
	return redirectTo(n, compile(withReadersArgs(n.inner)), n.p2Kind())
}

// redirectedP2 is where the P2 of a fighter read through a redirection comes from.
type redirectedP2 int

const (
	// noP2 leaves it without one: the expression does not read it.
	noP2 redirectedP2 = iota
	// readersP2 is the reader's own: its root, parent and helpers face the same opponent in a
	// one-on-one match.
	readersP2
	// ownP2 is the enemy nearest to it, looked for from it (p2, v1.0.0, char.go:5136-5146).
	ownP2
	// ownEnemy is the same, KO or not (enemyNear, char.go:14290-14293).
	ownEnemy
)

func (n redirectNode) p2Kind() redirectedP2 {
	if n.kind == "root" || n.kind == "parent" || n.kind == "helper" || n.kind == "helperindex" {
		return readersP2
	}
	return n.reads
}

// namesPlayer reports a redirection to a player by its number, id or index.
func (n redirectNode) namesPlayer() bool {
	return n.kind == "playerid" || n.kind == "player" || n.kind == "playerindex" || n.kind == "helperindex"
}

// redirectTo is inner evaluated on the fighter n names, undefined when there is
// none. p2 is the P2 that fighter has meanwhile.
func redirectTo(n redirectNode, inner code, p2 redirectedP2) code {
	index := constant(intValue(0))
	if n.arg != nil {
		index = compile(n.arg)
	}
	if index.read != nil && inner.onOpponent != nil {
		return reading(func(ctx *Context) Value {
			target, self := redirectTarget(n, index.read(ctx).Int(), ctx)
			if self {
				return inner.read(ctx)
			}
			if target == nil {
				return undefined
			}
			return inner.onOpponent(target)
		})
	}
	if index.read != nil && inner.read != nil {
		return reading(func(ctx *Context) Value {
			target, self := redirectTarget(n, index.read(ctx).Int(), ctx)
			if self {
				return inner.read(ctx)
			}
			if target == nil {
				return undefined
			}
			return readRedirected(target, ctx, p2, inner.read)
		})
	}
	indexRun, innerRun := index.asRun(), inner.asRun()
	return running(func(ctx *Context) (Value, error) {
		idx, err := indexRun(ctx)
		if err != nil {
			return Value{}, err
		}
		target, self := redirectTarget(n, idx.Int(), ctx)
		if self {
			return innerRun(ctx)
		}
		if target == nil {
			return undefined, nil
		}
		return runRedirected(target, ctx, p2, innerRun)
	})
}

// withRedirect is read on the fighter target, which an expression of ctx redirected to, with the reading state
// (reading.go) set for it. The reading before is put back when read returns, or panics.
func withRedirect[T any](target, ctx *Context, p2 redirectedP2, read func(*Context) T) T {
	entered := enterRedirect(target, ctx, p2)
	defer leaveRedirect()
	return read(entered)
}

// readRedirected and runRedirected are withRedirect for a trigger read through a redirection, the path every
// redirected expression takes: the reading is put back by the call itself, not by a defer, which costs 2 to 3 ns of the
// 25 ns of a read (BenchmarkRead_OnAnotherFighter). A panic leaves it to ResetReading, as the next tick begins.
func readRedirected(target, ctx *Context, p2 redirectedP2, read func(*Context) Value) Value {
	entered := enterRedirect(target, ctx, p2)
	v := read(entered)
	leaveRedirect()
	return v
}

// runRedirected is readRedirected for an expression that can fail.
func runRedirected(target, ctx *Context, p2 redirectedP2, run func(*Context) (Value, error)) (Value, error) {
	entered := enterRedirect(target, ctx, p2)
	v, err := run(entered)
	leaveRedirect()
	return v, err
}

// enterRedirect is the fighter an expression redirected to target reads: target itself, with the reading
// state (reading.go) set beside it: who reads and the P2 target has for this expression, which is what a
// redirection nested in it reads. Only the three functions above call it, each with leaveRedirect after it.
func enterRedirect(target *Context, ctx *Context, p2 redirectedP2) *Context {
	var targetP2 *Context
	switch {
	case p2 == readersP2:
		targetP2 = ctx.CurrentP2()
	case p2 != noP2:
		targetP2 = enemyOf(target, ctx, p2 == ownP2)
	}
	redirectStack = append(redirectStack, current)
	runner, reader := current.runner, current.reader
	if current.at != ctx {
		runner, reader = ctx, ctx
	}
	current = readState{
		at: target, runner: runner, reader: reader, scl: ctx.readerScl(), hitID: ctx.playerHitID(),
		isIkemen: ctx.readerIsIkemen(), p2: targetP2,
	}
	return target
}

// enemyOf is the enemy nearest to redirected, a fighter reader looks at: the player of the reader itself
// in a one-on-one match seen from the other side. With standing one that is KO does not count, as for
// the P2; none without such an enemy.
func enemyOf(redirected, reader *Context, standing bool) *Context {
	if len(reader.Players) == 0 {
		if redirected.selfSlot() == reader.selfSlot() {
			return reader.p2()
		}
		// The other player has the reader's player for an enemy when it is one (isEnemyOf, char.go:5178-5200).
		if !redirected.isEnemy(reader.Player()) {
			return nil
		}
		return playerOf(reader, standing)
	}
	slots, count := redirected.sortedEnemies(standing)
	if count == 0 {
		return nil
	}
	if slots[0] == reader.selfSlot() {
		return playerOf(reader, standing)
	}
	return reader.Players[slots[0]]
}

// playerOf is the player of the reader, its root for a helper, as it stands now; with standing, none
// once it is KO, which leaves it out of the P2 of its enemies.
func playerOf(reader *Context, standing bool) *Context {
	player := reader.Player()
	if standing && player.OverKO {
		return nil
	}
	return player
}

// playerHitID is the id of the hit the fighter, or a helper's player, last took.
func (c *Context) playerHitID() int {
	return c.Player().GetHit.HitID
}

// redirectStack is the reading each redirection in progress interrupted, innermost last.
// Unsynchronized: the simulation is single-threaded.
var redirectStack []readState

// redirectTarget is the fighter a redirection of the given index names, nil for
// none. self is a player, playerid or playerindex that names the fighter itself,
// which reads its own Context.
//
// With one opponent, p2 and enemy(0) and enemyNear(0) are it, enemy(n)
// and enemyNear(n) for n > 0 do not exist (char.go:5428-5462), and target(id)
// is it while it is a target (see Context.target); in a team match the enemies
// and partners come from Players (see Context.nthEnemy, nthNearest, partner).
func redirectTarget(n redirectNode, index int, ctx *Context) (target *Context, self bool) {
	switch n.kind {
	case "playerid", "player", "playerindex":
		return playerRedirectTarget(n.kind, index, ctx)
	case "stateowner":
		return ctx.stateOwner()
	case "helperindex":
		return ctx.descendant(index)
	case "enemy":
		if len(ctx.Players) > 0 {
			return ctx.nthEnemy(index), false
		}
		if index != 0 {
			return nil, false
		}
	case "enemynear":
		if len(ctx.Players) > 0 {
			return ctx.nthNearest(index, false), false
		}
		if index != 0 {
			return nil, false
		}
	case "target":
		if n.arg == nil {
			index = -1
		}
		return ctx.target(index), false
	case "partner":
		return ctx.partner(index), false
	case "parent":
		return ctx.liveParent(), false
	case "root":
		return ctx.Root, false
	case "helper":
		// helper(id) is the first of the fighter's helpers with that id, helper
		// the first of them (char.go:5383-5410).
		for _, h := range ctx.Helpers {
			if !h.Destroyed && (n.arg == nil || index <= 0 || h.HelperID == index) {
				return h, false
			}
		}
		return nil, false
	}
	return ctx.p2(), false
}

// CurrentP2 is the fighter's P2, nil when it has none (p2, v1.0.0, char.go:5178-5188).
func (c *Context) CurrentP2() *Context { return c.p2() }

func (c *Context) hasP2() bool { return c.p2() != nil }

// playerRedirectTarget is player(n) (the player of that number, char.go:
// 5496-5503), playerid(id) (system.go:1732-1749) and playerindex(i)
// (system.go:1760-1780): the fighter itself (self), its root for a helper, or
// another player, nil for any other. playerid also names a helper, of any player.
func playerRedirectTarget(kind string, value int, ctx *Context) (target *Context, self bool) {
	found := false
	switch kind {
	case "player":
		target, self, found = ctx.rootAt(value - 1)
	case "playerindex":
		target, self, found = ctx.playerIndex(value)
	default:
		slot, ok := slotOfID(value, ctx.presentSlots(), ctx.Team.Joined)
		if !ok {
			return ctx.helperOfID(value)
		}
		target, self, found = ctx.rootAt(slot)
	}
	if !found {
		return nil, false
	}
	if self && ctx.IsHelper {
		return ctx.Root, false
	}
	return target, self
}

// target is the fighter's first target whose last hit carried HitDef id, any when id is
// negative (targetTrigger, char.go:5359-5382), whatever it does in the tick: the engine
// drops those that left their hit states (char.go:10386-10438). It is nil when there is none.
func (c *Context) target(id int) *Context {
	for _, ref := range c.Targets {
		target := c.charOf(ref)
		if target != nil && (id < 0 || target.GetHit.HitID == id) {
			return target
		}
	}
	return nil
}

// charOf is the char a TargetRef names as the fighter reads it, nil for none. In a
// one-on-one match the other player is its P2.
func (c *Context) charOf(ref TargetRef) *Context {
	player := c.p2()
	var helpers []*Context
	if player != nil {
		helpers = player.Helpers
	}
	switch {
	case len(c.Players) > 0:
		player, helpers = c.Players[ref.Slot], nil
		if player != nil {
			helpers = player.Helpers
		}
	case ref.Slot == c.selfSlot():
		player, helpers = c.Root, c.Helpers
	}
	if ref.Serial == 0 {
		return player
	}
	for _, h := range helpers {
		if h.HelperSerial == ref.Serial && !h.Destroyed {
			return h
		}
	}
	return nil
}

// liveParent is the parent of a helper another reads through a redirection, undefined once it was destroyed
// (v1.0.0, char.go:5181).
func (c *Context) liveParent() *Context {
	if current.at == c && c.Parent != nil && c.Parent.Destroyed {
		return nil
	}
	return c.Parent
}
