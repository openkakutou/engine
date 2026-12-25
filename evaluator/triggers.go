package evaluator

import (
	"fmt"
	"math"
	"strings"

	"github.com/openkakutou/engine/v2/match"
)

// axisTriggers are the triggers written with an axis letter ("Pos Y").
var axisTriggers = map[string]bool{"pos": true, "vel": true, "p2dist": true, "p2bodydist": true, "camerapos": true,
	"parentdist": true, "rootdist": true, "screenpos": true, "hitvel": true}

// firstPlayerID is player 1's ID, Ikemen GO's default HelperMax.
const firstPlayerID = 56

// randomMax is Ikemen GO's IMax (common.go), the generator's modulus.
const randomMax = 2147483647

// evalFighterTrigger evaluates the argument-free triggers that read only the
// fighter itself and the match it is in. ok is false when name is not one of
// them. Grounded in Ikemen GO's bytecode.go (commit 54d4148a) at the
// OC_life, OC_power, OC_alive, OC_facing, OC_prevstateno, OC_roundstate,
// OC_ex_roundno and OC_random cases.
func evalFighterTrigger(name string, ctx *Context) (v Value, ok bool, err error) {
	switch name {
	case "life":
		return intValue(float64(ctx.Health)), true, nil
	case "power":
		return intValue(float64(ctx.Power)), true, nil
	case "alive":
		// shortcut: Ikemen GO reads its KO flag, set when life reaches 0;
		// health > 0 is the same until KO handling (item 026 area) exists.
		return boolValue(ctx.Health > 0), true, nil
	case "facing":
		if ctx.Facing == match.FacingRight {
			return intValue(1), true, nil
		}
		return intValue(-1), true, nil
	case "prevstateno":
		return intValue(float64(ctx.PrevStateNo)), true, nil
	case "roundno":
		return intValue(float64(ctx.Round)), true, nil
	case "roundstate":
		// sys.roundState (system.go:1908-1923), set by the engine each tick.
		return intValue(float64(ctx.RoundState)), true, nil
	case "backedgedist":
		// char.go:5641-5646, pushed as an int (bytecode.go:2531-2533).
		return intValue(math.Trunc(ctx.toReader(edgeDist(ctx, false)))), true, nil
	case "frontedgedist":
		return intValue(math.Trunc(ctx.toReader(edgeDist(ctx, true)))), true, nil // char.go:5779-5784, bytecode.go:2578-2580
	case "backedgebodydist":
		// char.go:5627-5639; widthEdge is the Width controller's.
		return intValue(math.Trunc(ctx.toReader(edgeDist(ctx, false) - ctx.WidthEdge[1] - mugenBodyOffset(ctx)))), true, nil
	case "frontedgebodydist":
		return intValue(math.Trunc(ctx.toReader(edgeDist(ctx, true) - ctx.WidthEdge[0] - mugenBodyOffset(ctx)))), true, nil // char.go:5766-5777
	case "frontedge", "backedge":
		// char.go:5759-5765, 5620-5626: the view's edge the fighter faces, or
		// its back.
		right := (name == "frontedge") == (ctx.Facing == match.FacingRight)
		return floatValue(ctx.toReader(viewEdge(ctx, right))), true, nil
	case "topedge":
		return floatValue(ctx.toReader(viewTop(ctx))), true, nil // char.go:6585-6587
	case "bottomedge":
		// char.go:5648-5650: the top plus the game height, the screen's over
		// the camera's scale.
		cam := viewCamera(ctx)
		return floatValue(ctx.toReader(viewTop(ctx) + float64(screenHeight(ctx))/cam.Zoom)), true, nil
	case "inguarddist":
		return boolValue(ctx.InGuardDist), true, nil
	case "tickspersecond":
		// Ikemen GO's game logic speed (sys.gameLogicSpeed), 60 at normal
		// speed.
		return intValue(60), true, nil
	case "gamemode":
		return Value{}, true, fmt.Errorf("evaluator: GameMode must be compared to a quoted name, e.g. GameMode = \"versus\"")
	case "redlife":
		// c.redLife (bytecode.go:3915); the life when the red life is off
		// (char.go:9005-9007).
		if ctx.NoRedLife {
			return intValue(float64(ctx.Health)), true, nil
		}
		return intValue(float64(ctx.RedLife)), true, nil
	case "gametime":
		// sys.gameTime (system.go:1892-1903): the match's ticks plus the
		// time before it; matchTime goes up after the fighters have acted
		// (system.go:3249), so the first tick reads 0. shortcut: the tick
		// count the caller gives (TickConfig.Tick, from 1) less one; the
		// time before the match is not counted.
		return intValue(float64(max(ctx.GameTime-1, 0))), true, nil
	case "pi":
		// compiler.go:4383-4386: float32 constants.
		return floatValue(float64(float32(math.Pi))), true, nil
	case "e":
		return floatValue(float64(float32(math.E))), true, nil
	case "roundsexisted":
		// sys.roundsExisted (char.go:6338-6343): the rounds finished, the
		// round number less one for a one-on-one fighter.
		return intValue(float64(max(ctx.Round-1, 0))), true, nil
	case "ishometeam":
		// teamside == sys.home (bytecode.go:3428-3429).
		return boolValue(int(ctx.Side) == ctx.HomeSide), true, nil
	case "win", "winko", "wintime", "winperfect", "lose", "loseko", "losetime":
		// char.go:5952-5957, 6597-6610: the decided round's winner and how
		// it was won.
		return boolValue(roundEndTrigger(name, ctx)), true, nil
	case "drawgame":
		return boolValue(ctx.RoundEnd.Decided && ctx.RoundEnd.Draw), true, nil
	case "matchover":
		return boolValue(ctx.RoundEnd.MatchOver), true, nil
	case "roundtime":
		// sys.tickCount (bytecode.go:3920-3921), 0 on the first tick of the
		// round (resetFrameTime, system.go:2695-2698); the tick count the
		// caller gives (TickConfig.Tick) starts at 1.
		return intValue(float64(max(ctx.GameTime-1, 0))), true, nil
	case "pausetime":
		return intValue(float64(ctx.PauseTrigger)), true, nil
	case "timeremaining":
		// system.go:3268-3273: the timer's ticks, -1 for an untimed round.
		if ctx.RoundTimerMax <= 0 {
			return intValue(-1), true, nil
		}
		return intValue(float64(ctx.RoundTimer)), true, nil
	case "timeelapsed":
		// system.go:3259-3266: the ticks the timer has counted.
		// shortcut: an untimed round reads 0, where Ikemen GO counts the
		// ticks played (curPlayTime), which the engine does not.
		if ctx.RoundTimerMax <= 0 {
			return intValue(0), true, nil
		}
		return intValue(float64(ctx.RoundTimerMax - ctx.RoundTimer)), true, nil
	case "winspecial", "winhyper", "winclutch":
		// shortcut: the finishing move's kind is not tracked.
		return boolValue(false), true, nil
	case "matchno":
		return intValue(1), true, nil
	case "lifemax":
		return intValue(float64(ctx.MaxLife())), true, nil
	case "powermax":
		return intValue(float64(ctx.PowerMax())), true, nil
	case "camerazoom":
		return floatValue(viewCamera(ctx).Zoom), true, nil // bytecode.go:2540-2541
	case "screenwidth":
		// char.go:6381-6383: the character's localcoord width.
		return intValue(float64(screenWidth(ctx))), true, nil
	case "screenheight":
		// char.go:6367-6379: the width over the fight's aspect.
		// shortcut: the aspect is 4:3.
		return intValue(float64(screenHeight(ctx))), true, nil
	case "gamewidth":
		// char.go:5790-5792: the screen's over the camera's scale, unless a
		// MUGEN 1.0 character asks for the unzoomed screen (bytecode.go:2591-2598).
		if legacyGameDistance(ctx) {
			return floatValue(float64(screenWidth(ctx))), true, nil
		}
		return floatValue(float64(screenWidth(ctx)) / viewCamera(ctx).Zoom), true, nil
	case "gameheight":
		// char.go:5786-5788, bytecode.go:2581-2590.
		if legacyGameDistance(ctx) {
			return floatValue(float64(screenHeight(ctx))), true, nil
		}
		return floatValue(float64(screenHeight(ctx)) / viewCamera(ctx).Zoom), true, nil
	case "hitcount":
		return intValue(float64(ctx.HitCount)), true, nil
	case "uniqhitcount":
		return intValue(float64(ctx.UniqHitCount)), true, nil
	case "guardcount":
		return intValue(float64(ctx.GuardCount)), true, nil
	case "teamside":
		// OC_teamside (bytecode.go:2735-2736): the side's team, 1 or 2; a
		// helper is on its player's.
		return intValue(float64(int(ctx.Side) + 1)), true, nil
	case "numpartner":
		return intValue(float64(ctx.NumPartner())), true, nil // bytecode.go:2661-2662
	case "teamsize":
		return intValue(float64(ctx.teamSize())), true, nil // bytecode.go:3940-3941
	case "teamleader":
		return intValue(float64(ctx.teamLeader())), true, nil // bytecode.go:3938-3939
	case "memberno":
		// bytecode.go:3883-3884: the member's place in its team.
		return intValue(float64(ctx.Team.MemberNo + 1)), true, nil
	case "playerno":
		return intValue(float64(ctx.Team.Slot + 1)), true, nil // bytecode.go:3902-3903
	case "numplayer":
		return intValue(float64(ctx.numPlayer())), true, nil
	case "numproj":
		// char.go:6186-6191 counts live projectiles.
		return intValue(float64(ctx.NumProjectiles)), true, nil
	case "hitpausetime":
		return intValue(float64(ctx.HitPauseTime)), true, nil // bytecode.go:2615-2616
	case "id":
		// The players' IDs start at HelperMax, 56, odd player numbers first
		// (initPlayerID, system.go:2235-2262).
		return intValue(float64(ctx.playerID())), true, nil
	case "standby":
		// bytecode.go:3936-3937 reads SCF_standby, which only Tag mode sets
		// (bytecode.go:5888-5894).
		return boolValue(ctx.Standby), true, nil
	case "ishelper":
		return boolValue(ctx.IsHelper), true, nil
	case "random":
		return intValue(float64(drawRandom(ctx))), true, nil
	case "ailevel":
		// Ikemen GO reads sys.aiLevel[playerNo] truncated (bytecode.go:2510-2515,
		// char.go:5529-5537), 0 for a human player or under noailevel.
		if ctx.Asserted.Has("noailevel") {
			return intValue(0), true, nil
		}
		return intValue(math.Trunc(ctx.AILevel)), true, nil
	case "ailevelf":
		if ctx.Asserted.Has("noailevel") {
			return floatValue(0), true, nil
		}
		return floatValue(ctx.AILevel), true, nil // bytecode.go:3654-3659
	case "palno":
		// bytecode.go:2671: the palette the game chose; 1 until it sets one
		// (char.go:4888-4913).
		if ctx.PalNo < 1 {
			return intValue(1), true, nil
		}
		return intValue(float64(ctx.PalNo)), true, nil
	case "p2stateno":
		return opponentInt(ctx, float64(ctx.P2.StateNo)), true, nil // bytecode.go:3341-3347
	case "p2life":
		return opponentInt(ctx, float64(ctx.P2.Health)), true, nil
	case "numenemy":
		return intValue(float64(ctx.numEnemy())), true, nil // char.go:6002-6012
	case "numtarget":
		return numTarget(ctx, -1), true, nil
	case "movecontact":
		// char.go:5967-5973: |mctime| unless the last contact was a reversal.
		return intValue(float64(ctx.MoveContactTime)), true, nil
	case "movehit":
		// char.go:5975-5980: the contact time of a contact that hit.
		if ctx.ContactGuarded {
			return intValue(0), true, nil
		}
		return intValue(float64(ctx.MoveContactTime)), true, nil
	case "moveguarded":
		// char.go:5981-5986: the contact time of a guarded contact.
		if !ctx.ContactGuarded {
			return intValue(0), true, nil
		}
		return intValue(float64(ctx.MoveContactTime)), true, nil
	case "firstattack":
		return boolValue(ctx.FirstAttack), true, nil
	case "movecountered":
		// char.go:5974-5979: |mctime| while the last hit was a counter hit.
		if !ctx.CounterHit {
			return intValue(0), true, nil
		}
		return intValue(float64(ctx.MoveContactTime)), true, nil
	case "hitoverridden":
		return boolValue(ctx.HitOverridden), true, nil
	case "combocount":
		return intValue(float64(ctx.ComboCount)), true, nil
	case "receiveddamage":
		return intValue(float64(ctx.ReceivedDamage)), true, nil
	case "receivedhits":
		return intValue(float64(ctx.ReceivedHits)), true, nil
	case "consecutivewins":
		// shortcut: the engine plays one match, with no win streak behind it.
		return intValue(0), true, nil
	case "dizzy", "guardbreak":
		// shortcut: the engine has no dizzy or guard break state (SCF_dizzy and
		// SCF_guardbreak are set by the dizzy and guard points it lacks).
		return boolValue(false), true, nil
	case "movereversed":
		// char.go:5993-5999: ticks since its move was reversed.
		return intValue(float64(ctx.MoveReversedTime)), true, nil
	case "hitfall":
		return boolValue(ctx.GetHit.Fall), true, nil
	case "canrecover":
		return boolValue(ctx.GetHit.FallRecover && ctx.GetHit.FallTime >= ctx.GetHit.FallRecoverTime), true, nil
	case "numhelper":
		// bytecode.go:2657-2660 counts the player's helpers.
		return intValue(float64(liveHelpers(ctx.Helpers, 0))), true, nil
	case "numexplod":
		// The fighter's own explods (char.go:7326-7350 getMultipleExplods).
		return intValue(float64(len(ctx.ExplodIDs))), true, nil
	}
	return Value{}, false, nil
}

// opponentInt is an opponent value as an int Value, 0 with no opponent.
func opponentInt(ctx *Context, v float64) Value {
	if !ctx.P2.Valid {
		return intValue(0)
	}
	return intValue(v)
}

// numTarget is Char.numTarget (char.go:6211-6224): how many targets the fighter has, or
// whose last hit carried HitDef id when id is not negative.
func numTarget(ctx *Context, id int) Value {
	if id < 0 {
		return intValue(float64(len(ctx.Targets)))
	}
	// The enemy an expression is redirected to, in a one-on-one match, has the reader's
	// player for a target, which has no snapshot of its own here.
	alone := len(ctx.Players) == 0 && !ctx.P2.Valid
	count := 0
	for _, ref := range ctx.Targets {
		if alone && ref.Serial == 0 {
			if ctx.ReaderHitID == id {
				count++
			}
			continue
		}
		if target, ok := ctx.charOf(ref); ok && target.GetHit.HitID == id {
			count++
		}
	}
	return intValue(float64(count))
}

// drawRandom advances ctx.RandSeed one step of Ikemen GO's generator
// (common.go Random: Park-Miller with Schrage's method) and returns
// Rand(0, 999).
func drawRandom(ctx *Context) int32 {
	return nextRandom(ctx) / (randomMax/1000 + 1)
}

// RandomRange is Ikemen GO's RandI(lo, hi) (common.go:43-62) on the match's
// shared seed: an integer from lo to hi, either order.
func RandomRange(ctx *Context, lo, hi int32) int32 {
	if hi < lo {
		lo, hi = hi, lo
	}
	if uint32(hi-lo) > uint32(randomMax) {
		return int32(int64(lo) + int64(nextRandom(ctx))*(int64(hi)-int64(lo))/int64(randomMax))
	}
	return lo + nextRandom(ctx)/(randomMax/(hi-lo+1)+1)
}

// RandomFloat is Ikemen GO's RandF(lo, hi) (common.go:64-66) on the match's
// shared seed: a float32 from lo to hi, one draw, even when lo equals hi.
func RandomFloat(ctx *Context, lo, hi float32) float32 {
	return lo + float32(nextRandom(ctx))*(hi-lo)/float32(randomMax)
}

// RandomFloat32 is Ikemen GO's RandF32(lo, hi) (common.go:47-49) on the match's
// shared seed, one draw: not RandomFloat's formula.
func RandomFloat32(ctx *Context, lo, hi float32) float32 {
	return lo + float32(nextRandom(ctx))/(float32(randomMax)/(hi-lo+1.0)+1.0)
}

// nextRandom advances ctx.RandSeed one step of Ikemen GO's Random.
func nextRandom(ctx *Context) int32 {
	seed := ctx.RandSeed
	w := seed / 127773
	seed = (seed-w*127773)*16807 - w*2836
	if seed <= 0 {
		seed += randomMax
		if seed == randomMax { // the seed was 0
			seed--
		}
	}
	ctx.RandSeed = seed
	return seed
}

// evalComponent evaluates "Pos X/Y/Z", "Vel X/Y/Z", "P2Dist X/Y/Z",
// "P2BodyDist X/Y/Z" and "CameraPos X/Y".
func evalComponent(n componentNode, ctx *Context) (Value, error) {
	var x, y float64
	switch n.name {
	case "p2dist", "p2bodydist":
		return evalP2Distance(n, ctx)
	case "pos":
		// x is less the camera's (bytecode.go:2675-2676).
		x, y = ctx.Position.X-ctx.CameraPosX(), ctx.Position.Y
	case "parentdist", "rootdist":
		// The parent's or root's distance, x toward the fighter's facing, y
		// down (char.go parentDist/rootDist); 0 without one.
		other := ctx.Parent
		if n.name == "rootdist" {
			other = ctx.Root
		}
		if !other.Valid {
			return floatValue(0), nil
		}
		// Cut to a whole number in the reader's space (rdDistX, char.go:9318-9343).
		switch n.axis {
		case 'x':
			return floatValue(legacyWholeDistance(ctx, ctx.toReader(distXTo(ctx, &other)*facingSign(ctx.Facing)))), nil
		case 'y':
			return floatValue(legacyWholeDistance(ctx, ctx.toReader(distYTo(ctx, &other)))), nil
		}
	case "screenpos":
		x, y = screenPos(ctx)
	case "hitvel":
		// ghv.xvel times the facing, ghv.yvel (bytecode.go:2619-2623).
		// shortcut: not rescaled to the localcoord of the state's owner.
		x, y = ctx.GetHit.Xvel*facingSign(ctx.Facing), -ctx.GetHit.Yvel
	case "camerapos":
		// sys.cam.Pos (bytecode.go:2536-2539), y with the aspect and zoom
		// anchor corrections; y goes through the flip below, so it is given
		// up.
		cam := viewCamera(ctx)
		x, y = match.FromCommon(cam.Pos[0], ctx.Scl()), -match.FromCommon(cam.Pos[1]+cam.YCorrection, ctx.Scl())
	case "vel":
		// Vel X is relative to facing: positive is forward. The engine's
		// Velocity.X is in world space; Ikemen GO moves by vel[0]*facing
		// (char.go:10109), so Vel X is the world value times the facing sign.
		x, y = ctx.Velocity.X, ctx.Velocity.Y
		if ctx.Facing == match.FacingLeft {
			x = -x
		}
	default:
		return Value{}, &UnknownTriggerError{Name: n.name}
	}
	switch n.axis {
	case 'x':
		return floatValue(ctx.toReader(x)), nil
	case 'y':
		// MUGEN's Y axis points down, the engine's up (match.Position): a
		// fighter above the ground has a negative Pos Y.
		return floatValue(ctx.toReader(-y)), nil
	default:
		// shortcut: fighters have no depth, so every Z reads 0, where it is
		// the z position of a stage with a z axis in Ikemen GO.
		return floatValue(0), nil
	}
}

// evalFighterCall evaluates the function-style triggers: the math functions
// and IsHelper(...). ok is false when n.name is not one of them.
func evalFighterCall(n callNode, ctx *Context) (v Value, ok bool, err error) {
	switch n.name {
	case "ishelper":
		// isHelper (char.go:5841-5864): a helper, and with an id that helper
		// id. shortcut: the second, index argument is not read.
		if len(n.args) == 0 {
			return boolValue(ctx.IsHelper), true, nil
		}
		id, err := evalNode(n.args[0], ctx)
		if err != nil {
			return Value{}, true, err
		}
		if id.Int() < 0 {
			return boolValue(ctx.IsHelper), true, nil
		}
		return boolValue(ctx.IsHelper && ctx.HelperID == id.Int()), true, nil
	case "numhelper":
		// numHelper (char.go:6162-6177): the player's helpers with that id, all
		// of them for an id of 0 or less.
		if len(n.args) > 1 {
			return Value{}, true, fmt.Errorf("evaluator: numhelper() expects at most 1 argument, got %d", len(n.args))
		}
		id := 0
		for _, arg := range n.args {
			v, err := evalNode(arg, ctx)
			if err != nil {
				return Value{}, true, err
			}
			id = v.Int()
		}
		return intValue(float64(liveHelpers(ctx.Helpers, id))), true, nil
	case "playeridexist", "playernoexist", "playerindexexist":
		return evalPlayerExists(n, ctx)
	case "stagevar":
		// compiler.go:4044-4100. shortcut: the engine does not know the
		// stage's info or bounds here: a number reads 0 and a name "" (see
		// stageVarComparison).
		return intValue(0), true, nil
	case "numprojid":
		if len(n.args) != 1 {
			return Value{}, true, fmt.Errorf("evaluator: numprojid() expects 1 argument, got %d", len(n.args))
		}
		id, err := evalNode(n.args[0], ctx)
		if err != nil {
			return Value{}, true, err
		}
		count := 0
		for _, p := range ctx.ProjectileIDs {
			if p == id.Int() {
				count++
			}
		}
		return intValue(float64(count)), true, nil
	case "projhittime", "projguardedtime", "projcontacttime", "projcanceltime":
		if len(n.args) != 1 {
			return Value{}, true, fmt.Errorf("evaluator: %s() expects 1 argument, got %d", n.name, len(n.args))
		}
		id, err := evalNode(n.args[0], ctx)
		if err != nil {
			return Value{}, true, err
		}
		kind := strings.TrimSuffix(strings.TrimPrefix(n.name, "proj"), "time")
		return intValue(float64(projTime(ctx, kind, id.Int()))), true, nil
	case "numtarget":
		// The optional id picks the targets hit by the HitDef with that id
		// (compiler.go:3440-3445, char.go:6211-6224); none means every target.
		if len(n.args) > 1 {
			return Value{}, true, fmt.Errorf("evaluator: numtarget() expects at most 1 argument, got %d", len(n.args))
		}
		id := -1
		for _, arg := range n.args {
			v, err := evalNode(arg, ctx)
			if err != nil {
				return Value{}, true, err
			}
			id = v.Int()
		}
		return numTarget(ctx, id), true, nil
	case "numexplod":
		// The optional id picks which of the fighter's explods to count, all
		// for a negative one (compiler.go:3415-3425, Explod.matchId).
		if len(n.args) > 1 {
			return Value{}, true, fmt.Errorf("evaluator: numexplod() expects at most 1 argument, got %d", len(n.args))
		}
		id := -1
		for _, arg := range n.args {
			v, err := evalNode(arg, ctx)
			if err != nil {
				return Value{}, true, err
			}
			id = v.Int()
		}
		count := 0
		for _, e := range ctx.ExplodIDs {
			if id < 0 || e == id {
				count++
			}
		}
		return intValue(float64(count)), true, nil
	case "animelemtime", "animelemno", "animexist", "selfanimexist":
		return evalAnimCall(n, ctx)
	case "const240p":
		return evalConstScale(n, ctx, 320)
	case "const480p":
		return evalConstScale(n, ctx, 640)
	case "const720p":
		return evalConstScale(n, ctx, 1280)
	case "const1080p":
		return evalConstScale(n, ctx, 1920)
	case "min", "max":
		return evalMinMax(n, ctx)
	case "randomrange":
		return evalRandomRange(n, ctx)
	case "round":
		return evalRound(n, ctx)
	case "gameoption":
		return evalGameOption(n, ctx)
	case "gamevar":
		return evalGameVar(n, ctx)
	case "abs":
		return evalUnaryMath(n, ctx, func(a Value) (Value, error) {
			if a.Kind == KindFloat {
				return floatValue(math.Abs(a.Number)), nil
			}
			return intValue(math.Abs(a.Number)), nil
		})
	case "float":
		// compiler.go: float(x) makes the value a float, so that a division
		// does not truncate.
		return evalUnaryMath(n, ctx, func(a Value) (Value, error) { return floatValue(a.Number), nil })
	case "floor":
		return evalUnaryMath(n, ctx, func(a Value) (Value, error) { return roundedInt(a, math.Floor), nil })
	case "ceil":
		return evalUnaryMath(n, ctx, func(a Value) (Value, error) { return roundedInt(a, math.Ceil), nil })
	case "sin":
		return evalUnaryMath(n, ctx, floatFn(math.Sin))
	case "cos":
		return evalUnaryMath(n, ctx, floatFn(math.Cos))
	case "tan":
		return evalUnaryMath(n, ctx, floatFn(math.Tan))
	case "asin":
		return evalUnaryMath(n, ctx, floatFn(math.Asin))
	case "acos":
		return evalUnaryMath(n, ctx, floatFn(math.Acos))
	case "atan":
		return evalUnaryMath(n, ctx, floatFn(math.Atan))
	case "exp":
		return evalUnaryMath(n, ctx, floatFn(math.Exp))
	case "ln":
		return evalUnaryMath(n, ctx, func(a Value) (Value, error) {
			if a.Number <= 0 {
				return Value{}, fmt.Errorf("evaluator: Ln(%v): invalid logarithm", a.Number)
			}
			return floatValue(float64(float32(math.Log(a.Number)))), nil
		})
	case "log":
		return evalLog(n, ctx)
	}
	return Value{}, false, nil
}

// screenWidth is the character's localcoord width, Ikemen GO's screenWidth
// (char.go:6381-6383); Const240p and its siblings scale from it (char.go:5746).
func screenWidth(ctx *Context) int32 {
	width, _ := ctx.Consts.Localcoord()
	return int32(width)
}

// screenHeight is that width over the fight's aspect, rounded (char.go:6367-6379).
// shortcut: the aspect is 4:3 (320 by 240), as the camera's; upgrade with it.
func screenHeight(ctx *Context) int32 {
	aspect := float32(ScreenWidth) / float32(ScreenHeight)
	return int32(float32(screenWidth(ctx))/aspect + 0.5)
}

// evalConstScale is Const240p(v) and its siblings: v scaled from a screen of
// the given width to the character's own coordinates, in float32 as
// Ikemen GO's constp does (char.go:5746, bytecode.go:3432-3439).
func evalConstScale(n callNode, ctx *Context, coordinate float32) (Value, bool, error) {
	if len(n.args) != 1 {
		return Value{}, true, fmt.Errorf("evaluator: %s() expects 1 argument, got %d", n.name, len(n.args))
	}
	a, err := evalNode(n.args[0], ctx)
	if err != nil {
		return Value{}, true, err
	}
	return floatValue(float64(float32(screenWidth(ctx)) / coordinate * float32(a.Number))), true, nil
}

// floatFn lifts a float64 function to a Value function with Ikemen GO's
// float32 result (BytecodeExp.sin and friends call SetF(float32(...))).
func floatFn(f func(float64) float64) func(Value) (Value, error) {
	return func(a Value) (Value, error) { return floatValue(float64(float32(f(a.Number)))), nil }
}

// roundedInt is Floor/Ceil: a float rounds to an int, an int stays.
func roundedInt(a Value, round func(float64) float64) Value {
	if a.Kind == KindFloat {
		return intValue(round(a.Number))
	}
	return a
}

func evalUnaryMath(n callNode, ctx *Context, f func(Value) (Value, error)) (Value, bool, error) {
	if len(n.args) != 1 {
		return Value{}, true, fmt.Errorf("evaluator: %s() expects 1 argument, got %d", n.name, len(n.args))
	}
	a, err := evalNode(n.args[0], ctx)
	if err != nil {
		return Value{}, true, err
	}
	v, err := f(a)
	return v, true, err
}

// evalMinMax is Min(a, b) and Max(a, b): an int when both are ints, else a
// float (BytecodeExp.min, max).
func evalMinMax(n callNode, ctx *Context) (Value, bool, error) {
	if len(n.args) != 2 {
		return Value{}, true, fmt.Errorf("evaluator: %s() expects 2 arguments, got %d", n.name, len(n.args))
	}
	a, err := evalNode(n.args[0], ctx)
	if err != nil {
		return Value{}, true, err
	}
	b, err := evalNode(n.args[1], ctx)
	if err != nil {
		return Value{}, true, err
	}
	result := math.Min(a.Number, b.Number)
	if n.name == "max" {
		result = math.Max(a.Number, b.Number)
	}
	if a.Kind == KindFloat || b.Kind == KindFloat {
		return floatValue(result), true, nil
	}
	return intValue(result), true, nil
}

// evalRandomRange is RandomRange(lo, hi), an int from lo to hi on the match's
// shared seed (bytecode.go:3908).
func evalRandomRange(n callNode, ctx *Context) (Value, bool, error) {
	if len(n.args) != 2 {
		return Value{}, true, fmt.Errorf("evaluator: RandomRange() expects 2 arguments, got %d", len(n.args))
	}
	lo, err := evalNode(n.args[0], ctx)
	if err != nil {
		return Value{}, true, err
	}
	hi, err := evalNode(n.args[1], ctx)
	if err != nil {
		return Value{}, true, err
	}
	return intValue(float64(RandomRange(ctx, int32(lo.Int()), int32(hi.Int())))), true, nil
}

// evalGameOption is GameOption(name) for the options the engine has,
// Options.Team.LifeShare (tag.zss:292) and Options.Turns.Recovery.Base and
// .Bonus (system.zss:71-72); its argument is a name read as written, like
// Const's.
// shortcut: every other game option reads 0.
func evalGameOption(n callNode, ctx *Context) (Value, bool, error) {
	if len(n.args) != 1 {
		return Value{}, true, fmt.Errorf("evaluator: GameOption() expects 1 argument, got %d", len(n.args))
	}
	id, ok := n.args[0].(identifierNode)
	if !ok {
		return Value{}, true, fmt.Errorf("evaluator: GameOption() expects an option name, e.g. GameOption(Options.Team.LifeShare)")
	}
	switch id.name {
	case "options.team.lifeshare":
		if ctx.Team.LifeShare {
			return intValue(1), true, nil
		}
		return intValue(0), true, nil
	case "options.turns.recovery.base":
		return floatValue(ctx.Team.TurnsRecoveryBase), true, nil
	case "options.turns.recovery.bonus":
		return floatValue(ctx.Team.TurnsRecoveryBonus), true, nil
	}
	return intValue(0), true, nil
}

// evalGameVar is GameVar(name) (compiler.go:4891-4920): the match's pause and
// super pause times; its argument is a name read as written.
// shortcut: every other game variable reads 0 (persistlife, introtime...).
func evalGameVar(n callNode, ctx *Context) (Value, bool, error) {
	if len(n.args) != 1 {
		return Value{}, true, fmt.Errorf("evaluator: GameVar() expects 1 argument, got %d", len(n.args))
	}
	id, ok := n.args[0].(identifierNode)
	if !ok {
		return Value{}, true, fmt.Errorf("evaluator: GameVar() expects a variable name, e.g. GameVar(PauseTime)")
	}
	switch id.name {
	case "pausetime":
		return intValue(float64(ctx.PauseTime)), true, nil
	case "superpausetime":
		return intValue(float64(ctx.SuperTime)), true, nil
	}
	return intValue(0), true, nil
}

// evalRound is Round(value, places): the value rounded half up to that many
// decimals, as a float (BytecodeExp.round, bytecode.go:2165-2172).
func evalRound(n callNode, ctx *Context) (Value, bool, error) {
	if len(n.args) != 2 {
		return Value{}, true, fmt.Errorf("evaluator: Round() expects 2 arguments, got %d", len(n.args))
	}
	value, err := evalNode(n.args[0], ctx)
	if err != nil {
		return Value{}, true, err
	}
	places, err := evalNode(n.args[1], ctx)
	if err != nil {
		return Value{}, true, err
	}
	shift := math.Pow(10, places.Number)
	return floatValue(float64(float32(math.Floor(value.Number*shift+0.5) / shift))), true, nil
}

// evalLog is Log(a, b): the logarithm of b in base a (BytecodeExp.log).
func evalLog(n callNode, ctx *Context) (Value, bool, error) {
	if len(n.args) != 2 {
		return Value{}, true, fmt.Errorf("evaluator: Log() expects 2 arguments, got %d", len(n.args))
	}
	base, err := evalNode(n.args[0], ctx)
	if err != nil {
		return Value{}, true, err
	}
	arg, err := evalNode(n.args[1], ctx)
	if err != nil {
		return Value{}, true, err
	}
	if base.Number <= 0 || arg.Number <= 0 {
		return Value{}, true, fmt.Errorf("evaluator: Log(%v, %v): invalid logarithm", base.Number, arg.Number)
	}
	return floatValue(float64(float32(math.Log(arg.Number) / math.Log(base.Number)))), true, nil
}

// typeComparison recognizes "StateType = S" and "MoveType != H": a state or
// move type trigger compared to a bare letter. It returns the trigger name,
// the letter upper-cased, and true only for exactly that form.
func typeComparison(n binaryNode) (trigger string, letter byte, ok bool) {
	if n.op != "=" && n.op != "!=" {
		return "", 0, false
	}
	id, ok := n.left.(identifierNode)
	if !ok || (id.name != "statetype" && id.name != "movetype" && id.name != "p2statetype" && id.name != "p2movetype") {
		return "", 0, false
	}
	l, ok := n.right.(identifierNode)
	if !ok || len(l.name) != 1 {
		return "", 0, false
	}
	letter = l.name[0]
	if letter >= 'a' && letter <= 'z' {
		letter -= 'a' - 'A'
	}
	return id.name, letter, true
}

func evalTypeComparison(n binaryNode, ctx *Context) (Value, bool, error) {
	trigger, letter, ok := typeComparison(n)
	if !ok {
		return Value{}, false, nil
	}
	valid, current := "SCAL", ctx.StateType
	switch trigger {
	case "movetype":
		valid, current = "IAH", ctx.MoveType
	case "p2statetype":
		current = ctx.P2.StateType
	case "p2movetype":
		valid, current = "IAH", ctx.P2.MoveType
	}
	if strings.IndexByte(valid, letter) < 0 {
		return Value{}, true, fmt.Errorf("evaluator: %s cannot be compared to %q (expected one of %s)", trigger, string(letter), valid)
	}
	same := current == letter
	if n.op == "!=" {
		same = !same
	}
	return boolValue(same), true, nil
}

// edgeDist is the distance from the fighter to the screen edge in front of
// it (front) or behind it.
func edgeDist(ctx *Context, front bool) float64 {
	right := ctx.Facing == match.FacingRight
	if front == right {
		return match.FromCommon(ctx.ScreenRight, ctx.Scl()) - ctx.Position.X
	}
	return ctx.Position.X - match.FromCommon(ctx.ScreenLeft, ctx.Scl())
}

// mugenBodyOffset is how much nearer an edge a MUGEN character's body is in
// the air (0.5) or lying down (1), an undocumented MUGEN quirk Ikemen GO
// keeps for characters without an ikemenversion (char.go:5628-5637).
func mugenBodyOffset(ctx *Context) float64 {
	if ctx.IkemenChar {
		return 0
	}
	switch ctx.StateType {
	case 'A':
		return match.FromCommon(0.5, ctx.Scl())
	case 'L':
		return match.FromCommon(1, ctx.Scl())
	}
	return 0
}

// constOr is a [Data] constant, def when the character has none.
func constOr(ctx *Context, name string, def int) int {
	if ctx.Consts == nil {
		return def
	}
	v := ctx.Consts.Lookup(name)
	if v.Int() == 0 {
		return def
	}
	return v.Int()
}

// roundEndTrigger is Win, WinKO, WinTime, WinPerfect, Lose, LoseKO or
// LoseTime on the decided round (char.go:5952-5957, 6597-6620). The side is
// the player number's (playerNo&1), not the team a ModifyPlayer teamside gave
// the fighter, and a neutral fighter neither wins nor loses.
func roundEndTrigger(name string, ctx *Context) bool {
	end := ctx.RoundEnd
	if !end.Decided || end.Draw || ctx.Side < 0 {
		return false
	}
	won := end.Winner == match.Side(ctx.Team.Slot&1)
	if strings.HasPrefix(name, "lose") {
		won = !won
	}
	switch name {
	case "winko", "loseko":
		return won && end.KO
	case "wintime", "losetime":
		return won && !end.KO
	case "winperfect":
		return won && end.Perfect
	}
	return won
}

// CameraPosX is the camera's x in the fighter's space, the camera the caller
// gave or the default one (sys.cam.Pos[0] over the fighter's localscl): what
// Pos X is read less and PosSet's x is added to.
func (c *Context) CameraPosX() float64 {
	return match.FromCommon(viewCamera(c).Pos[0], c.Scl())
}

// viewCamera is the camera the camera triggers read: the caller's, or the
// default one.
func viewCamera(ctx *Context) Camera {
	return ctx.Camera.OrDefault(ctx.ScreenLeft, ctx.ScreenRight)
}

// screenPos is ScreenPos X and Y with y up, the engine's axis (char.go:6355-
// 6365): the fighter's place from the camera's left, Pos[0] less half the
// screen over the scale, and top, (Pos[1] less the ground level) over the
// scale.
// shortcut: a caller that gave no camera has the fighter measured from the
// left screen edge, and from a top 220 above the ground, as before cameras
// were given.
func screenPos(ctx *Context) (x, y float64) {
	if ctx.Camera.Zoom <= 0 {
		return ctx.Position.X - ctx.ScreenLeft, ctx.Position.Y - DefaultGroundLevel
	}
	cam := ctx.Camera
	// char.go:6361-6365: (resultPos[1] less the ground level) over the scale. The ground
	// level is 0 before the match's first camera step (differential/camera.go).
	top := match.FromCommon((cam.Pos[1]-cam.GroundLevel)/cam.Zoom, ctx.Scl())
	return ctx.Position.X - match.FromCommon(cam.Left(), ctx.Scl()), ctx.Position.Y + top
}

// viewEdge is the view's right or left edge, Ikemen GO's ScreenPos[0] (the
// camera's left, char.go:5948-5950) plus, for the right one, the game width
// (the screen's over the scale, char.go:5790-5792, 6334-6336).
func viewEdge(ctx *Context, right bool) float64 {
	cam := viewCamera(ctx)
	left := match.FromCommon(cam.Left(), ctx.Scl())
	if right {
		return left + float64(screenWidth(ctx))/cam.Zoom
	}
	return left
}

// ViewEdges are the screen's left and right edges in the fighter's own units,
// where a helper of postype left, right, front or back is placed (leftEdge and
// rightEdge, char.go:5948, 5790).
func (c *Context) ViewEdges() (left, right float64) {
	return viewEdge(c, false), viewEdge(c, true)
}

// viewTop is the view's top edge, Ikemen GO's ScreenPos[1]: the camera's
// height less the ground level over the scale (camera.go:233-234), y down.
func viewTop(ctx *Context) float64 {
	cam := viewCamera(ctx)
	return match.FromCommon(cam.Pos[1]-cam.GroundLevel/cam.Zoom, ctx.Scl())
}

// legacyGameDistance is the exception that keeps GameWidth and GameHeight out
// of the camera's zoom: a MUGEN 1.0 character with legacy.gamedistancespec
// (bytecode.go:2582-2584).
func legacyGameDistance(ctx *Context) bool {
	return ctx.MugenVersion == [2]int{1, 0} && ctx.Consts.Lookup("legacy.gamedistancespec").Float() == 1
}

// liveHelpers counts the helpers with that id (all for an id of 0 or less) that have
// not destroyed themselves this tick: Ikemen GO skips them at once (numHelper,
// char.go:6162-6177).
func liveHelpers(helpers []Opponent, id int) int {
	count := 0
	for _, h := range helpers {
		if !h.Destroyed && (id <= 0 || h.HelperID == id) {
			count++
		}
	}
	return count
}
