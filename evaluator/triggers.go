package evaluator

import (
	"fmt"
	"math"
	"strings"

	"github.com/openkakutou/engine/v2/match"
)

// axisTriggers are the triggers written with an axis letter ("Pos Y").
var axisTriggers = map[string]bool{"pos": true, "vel": true, "p2dist": true, "p2bodydist": true, "camerapos": true,
	"parentdist": true, "rootdist": true, "screenpos": true, "hitvel": true, "localcoord": true,
	"scale": true, "offset": true}

// firstPlayerID is player 1's ID, Ikemen GO's default HelperMax.
const firstPlayerID = 56

// randomMax is Ikemen GO's IMax (common.go), the generator's modulus.
const randomMax = 2147483647

// fighterTrigger is how the argument-free trigger called name is read: from the
// fighter itself and the match it is in, never failing. nil when name is not
// one of them. Grounded in Ikemen GO's bytecode.go (commit 54d4148a) at the
// OC_life, OC_power, OC_alive, OC_facing, OC_prevstateno, OC_roundstate,
// OC_ex_roundno and OC_random cases.
func fighterTrigger(name string) readFunc {
	switch name {
	case "alive":
		// The KO flag, not the life (v1.0.0, char.go:5225).
		return func(ctx *Context) Value { return boolValue(!ctx.KnockedOut) }
	case "facing":
		return func(ctx *Context) Value {
			if ctx.Facing == match.FacingRight {
				return intValue(1)
			}
			return intValue(-1)
		}
	case "backedgedist":
		// char.go:5641-5646, pushed as an int (bytecode.go:2531-2533).
		return func(ctx *Context) Value { return intValue(math.Trunc(ctx.toReader(edgeDist(ctx, false)))) }
	case "frontedgedist":
		// char.go:5779-5784, bytecode.go:2578-2580
		return func(ctx *Context) Value { return intValue(math.Trunc(ctx.toReader(edgeDist(ctx, true)))) }
	case "backedgebodydist":
		// char.go:5627-5639; widthEdge is the Width controller's.
		return func(ctx *Context) Value {
			return intValue(math.Trunc(ctx.toReader(edgeDist(ctx, false) - ctx.Body.Edge[1] - mugenBodyOffset(ctx))))
		}
	case "frontedgebodydist":
		// char.go:5766-5777
		return func(ctx *Context) Value {
			return intValue(math.Trunc(ctx.toReader(edgeDist(ctx, true) - ctx.Body.Edge[0] - mugenBodyOffset(ctx))))
		}
	case "frontedge", "backedge":
		// char.go:5759-5765, 5620-5626: the view's edge the fighter faces, or
		// its back.
		return func(ctx *Context) Value {
			right := (name == "frontedge") == (ctx.Facing == match.FacingRight)
			return floatValue(ctx.toReader(viewEdge(ctx, right)))
		}
	case "leftedge", "rightedge":
		// v1.0.0, char.go:5620-5622, 6091-6093.
		return func(ctx *Context) Value { return floatValue(ctx.toReader(viewEdge(ctx, name == "rightedge"))) }
	case "topbounddist", "topboundbodydist":
		// shortcut: the BodyDist ones have no depth of an edge taken off, which only the Depth controller gives
		// (v1.0.0, char.go:6349-6351).
		return func(ctx *Context) Value { return depthToBound(ctx, true) }
	case "botbounddist", "botboundbodydist":
		return func(ctx *Context) Value { return depthToBound(ctx, false) }
	case "groundangle":
		// shortcut: the slope of the platform under the fighter: the engine has no platforms.
		return func(*Context) Value { return floatValue(0) }
	case "index":
		return func(ctx *Context) Value { return intValue(float64(ctx.index())) }
	case "angle", "xangle", "yangle":
		return drawnAngle(name)
	case "groundlevel":
		// v1.0.0, bytecode.go:3631.
		return func(ctx *Context) Value { return floatValue(ctx.toReader(ctx.GroundLevelOffset)) }
	case "xshear":
		// shortcut: what only TransformSprite changes, which the engine does not know.
		return func(*Context) Value { return floatValue(0) }
	case "animplayerno":
		return func(ctx *Context) Value { return intValue(float64(ctx.animPlayerNo())) }
	case "spriteplayerno":
		// ChangeAnim2 keeps the character's own sprites (v1.0.0, char.go:4718-4724).
		// shortcut: animplayerno and spriteplayerno of ChangeAnim are not read by the engine.
		return func(ctx *Context) Value { return intValue(float64(ctx.selfSlot() + 1)) }
	case "lastplayerid":
		return func(ctx *Context) Value { return intValue(float64(ctx.lastID())) }
	case "introstate", "outrostate", "ishost":
		return hostNumber(name, "")
	case "airjumpcount":
		return func(ctx *Context) Value { return intValue(float64(ctx.AirJumpCount)) }
	case "attack":
		// attackTrigger, v1.0.0, char.go:8644-8655.
		return func(ctx *Context) Value {
			mul := 1.0
			if ctx.HasAttackMul {
				mul = float64(float32(ctx.AttackMul))
			}
			base := ctx.Consts.Lookup("data.attack").Number
			return floatValue(float64(float32(math.Round(base*mul*1e3) / 1e3)))
		}
	case "attackmul":
		// The damage's multiplier, 1 until AttackMulSet changes it (v1.0.0, bytecode.go:4214-4215).
		return func(ctx *Context) Value {
			if !ctx.HasAttackMul {
				return floatValue(1)
			}
			return floatValue(ctx.AttackMul)
		}
	case "prevanim":
		return func(ctx *Context) Value { return intValue(float64(ctx.PrevAnim)) }
	case "animlength":
		// -1 for an animation that ends held (v1.0.0, bytecode.go:3291-3292).
		return func(ctx *Context) Value { return intValue(float64(animLength(ctx))) }
	case "incustomanim":
		// v1.0.0, bytecode.go:3348-3349.
		return func(ctx *Context) Value { return boolValue(ctx.AnimFromOpponent) }
	case "numtext":
		return func(ctx *Context) Value { return intValue(float64(ctx.numText(-1))) }
	case "topedge":
		// char.go:6585-6587
		return func(ctx *Context) Value { return floatValue(ctx.toReader(viewTop(ctx))) }
	case "bottomedge":
		// char.go:5648-5650: the top plus the game height, the screen's over
		// the camera's scale.
		return func(ctx *Context) Value {
			cam := viewCamera(ctx)
			return floatValue(ctx.toReader(viewTop(ctx) + float64(screenHeight(ctx))/cam.Zoom))
		}
	case "inguarddist":
		return func(ctx *Context) Value { return boolValue(ctx.InGuardDist) }
	case "tickspersecond":
		// Ikemen GO's game logic speed (sys.gameLogicSpeed), 60 at normal
		// speed.
		return func(ctx *Context) Value { return intValue(60) }
	case "redlife":
		// c.redLife (bytecode.go:3915); the life when the red life is off
		// (char.go:9005-9007).
		return func(ctx *Context) Value {
			if ctx.NoRedLife {
				return intValue(float64(ctx.Health))
			}
			return intValue(float64(ctx.RedLife))
		}
	case "gametime":
		// sys.gameTime (system.go:1892-1903): the match's ticks plus the
		// time before it; matchTime goes up after the fighters have acted
		// (system.go:3249), so the first tick reads 0. shortcut: the tick
		// count the caller gives (TickConfig.Tick, from 1) less one; the
		// time before the match is not counted.
		return func(ctx *Context) Value { return intValue(float64(max(ctx.runner().GameTime-1, 0))) }
	case "pi":
		// compiler.go:4383-4386: float32 constants.
		return func(ctx *Context) Value { return floatValue(float64(float32(math.Pi))) }
	case "e":
		return func(ctx *Context) Value { return floatValue(float64(float32(math.E))) }
	case "roundsexisted":
		// sys.roundsExisted (char.go:6338-6343): the rounds finished, the
		// round number less one for a one-on-one fighter.
		return func(ctx *Context) Value { return intValue(float64(max(ctx.runner().Round-1, 0))) }
	case "roundswon":
		// The wins of the player's side, none for a fighter of no team (roundsWon, v1.0.0, char.go:6109-6114).
		return func(ctx *Context) Value {
			if ctx.Side < 0 {
				return intValue(0)
			}
			return intValue(float64(ctx.RoundEnd.Wins[ctx.Team.Slot&1]))
		}
	case "ishometeam":
		// teamside == sys.home (bytecode.go:3428-3429).
		return func(ctx *Context) Value { return boolValue(int(ctx.Side) == ctx.HomeSide) }
	case "win", "winko", "wintime", "winperfect", "winclutch", "winspecial", "winhyper", "lose", "loseko", "losetime":
		// char.go:5952-5957, 6597-6610: the decided round's winner and how
		// it was won.
		return func(ctx *Context) Value { return boolValue(roundEndTrigger(name, ctx)) }
	case "drawgame":
		// roundState >= 3 && winTeam < 0 (char.go:5428): the last decision of the round stays when the round goes on.
		return func(ctx *Context) Value {
			return boolValue(ctx.RoundState >= 3 && ctx.RoundEnd.Decided && ctx.RoundEnd.Draw)
		}
	case "matchover":
		return func(ctx *Context) Value { return boolValue(ctx.RoundEnd.MatchOver) }
	case "roundtime":
		// sys.tickCount (bytecode.go:3920-3921), 0 on the first tick of the
		// round (resetFrameTime, which resetRound calls, v1.0.0, system.go:2457, 2646); the tick
		// count the caller gives (TickConfig.Tick) starts at 1.
		return func(ctx *Context) Value {
			run := ctx.runner()
			return intValue(float64(max(run.GameTime-run.RoundStart-1, 0)))
		}
	case "pausetime":
		return func(ctx *Context) Value { return intValue(float64(ctx.PauseTrigger)) }
	case "timeremaining":
		// system.go:3268-3273: the timer's ticks, -1 for an untimed round.
		return func(ctx *Context) Value {
			run := ctx.runner()
			if run.RoundTimerMax <= 0 {
				return intValue(-1)
			}
			return intValue(float64(run.RoundTimer))
		}
	case "timeelapsed":
		// system.go:3259-3266: the ticks the timer has counted.
		// Without a time limit, those of the fight.
		return func(ctx *Context) Value {
			run := ctx.runner()
			if run.RoundTimerMax <= 0 {
				return intValue(float64(run.MatchInfo.TimePlayed))
			}
			return intValue(float64(run.RoundTimerMax - run.RoundTimer))
		}
	case "timetotal":
		return func(ctx *Context) Value { return intValue(float64(ctx.runner().MatchInfo.TimeTotal)) }
	case "fighttime":
		// sys.matchTime (v1.0.0, bytecode.go:3318-3319): GameTime less the time before the match, which
		// the engine does not count.
		return func(ctx *Context) Value { return intValue(float64(max(ctx.runner().GameTime-1, 0))) }
	case "stagetime":
		return func(ctx *Context) Value { return intValue(float64(ctx.runner().MatchInfo.StageTime)) }
	case "decisiveround":
		return func(ctx *Context) Value { return boolValue(ctx.runner().MatchInfo.DecisiveRound[ctx.Team.Slot&1]) }
	case "stagebackedgedist", "stagefrontedgedist", "stagebackedge", "stagefrontedge": // the last two are the old names
		return func(ctx *Context) Value {
			return intValue(math.Trunc(ctx.toReader(stageEdgeDist(ctx, strings.HasPrefix(name, "stagefront")))))
		}
	case "defence":
		// defenceTrigger, v1.0.0, char.go:8658-8663.
		return func(ctx *Context) Value {
			return floatValue(float64(float32(math.Round(ctx.shownDefence()*100*1e3) / 1e3)))
		}
	case "defencemul":
		// v1.0.0, bytecode.go:4216-4217.
		return func(ctx *Context) Value {
			base := ctx.Consts.Lookup("data.defence").Number
			return floatValue(float64(float32(ctx.shownDefence() / base * 100)))
		}
	case "sprpriority":
		return func(ctx *Context) Value { return intValue(float64(ctx.SprPriority)) }
	case "layerno":
		return func(ctx *Context) Value { return intValue(float64(ctx.LayerNo)) }
	case "matchno":
		// sys.matchNo, 1 for the first (v1.0.0, bytecode.go:3025-3026).
		return func(ctx *Context) Value { return intValue(float64(max(ctx.MatchNo, 1))) }
	case "lifemax":
		return func(ctx *Context) Value { return intValue(float64(ctx.MaxLife())) }
	case "powermax":
		return func(ctx *Context) Value { return intValue(float64(ctx.PowerMax())) }
	case "camerazoom":
		// bytecode.go:2540-2541
		return func(ctx *Context) Value { return floatValue(viewCamera(ctx).Zoom) }
	case "screenwidth":
		// char.go:6381-6383: the character's localcoord width, a decimal number: half of an odd
		// one has its half (OC_screenwidth, OC_screenheight, v1.0.0, bytecode.go:2336).
		return func(ctx *Context) Value { return floatValue(float64(screenWidth(ctx))) }
	case "screenheight":
		// char.go:6367-6379: the width over the fight's aspect.
		// shortcut: the aspect is 4:3.
		return func(ctx *Context) Value { return floatValue(float64(screenHeight(ctx))) }
	case "gamewidth":
		// char.go:5790-5792: the screen's over the camera's scale, unless a
		// MUGEN 1.0 character asks for the unzoomed screen (bytecode.go:2591-2598).
		return func(ctx *Context) Value {
			if legacyGameDistance(ctx) {
				return floatValue(float64(screenWidth(ctx)))
			}
			return floatValue(float64(screenWidth(ctx)) / viewCamera(ctx).Zoom)
		}
	case "gameheight":
		// char.go:5786-5788, bytecode.go:2581-2590.
		return func(ctx *Context) Value {
			if legacyGameDistance(ctx) {
				return floatValue(float64(screenHeight(ctx)))
			}
			return floatValue(float64(screenHeight(ctx)) / viewCamera(ctx).Zoom)
		}
	case "uniqhitcount":
		return func(ctx *Context) Value { return intValue(float64(ctx.UniqHitCount)) }
	case "guardcount":
		return func(ctx *Context) Value { return intValue(float64(ctx.GuardCount)) }
	case "teamside":
		// OC_teamside (bytecode.go:2735-2736): the side's team, 1 or 2; a
		// helper is on its player's.
		return func(ctx *Context) Value { return intValue(float64(int(ctx.Side) + 1)) }
	case "numpartner":
		// bytecode.go:2661-2662
		return func(ctx *Context) Value { return intValue(float64(ctx.NumPartner())) }
	case "teamsize":
		// bytecode.go:3940-3941
		return func(ctx *Context) Value { return intValue(float64(ctx.teamSize())) }
	case "teamleader":
		// bytecode.go:3938-3939
		return func(ctx *Context) Value { return intValue(float64(ctx.teamLeader())) }
	case "memberno":
		// bytecode.go:3883-3884: the member's place in its team.
		return func(ctx *Context) Value { return intValue(float64(ctx.Team.MemberNo + 1)) }
	case "playerno":
		// bytecode.go:3902-3903
		return func(ctx *Context) Value { return intValue(float64(ctx.Team.Slot + 1)) }
	case "runorder":
		// bytecode.go:3634-3635
		return func(ctx *Context) Value { return intValue(float64(ctx.RunOrder)) }
	case "numplayer":
		return func(ctx *Context) Value { return intValue(float64(ctx.numPlayer())) }
	case "numproj":
		// char.go:6186-6191 counts live projectiles.
		return func(ctx *Context) Value { return intValue(float64(ctx.NumProjectiles)) }
	case "id":
		// The players' IDs start at HelperMax, 56, odd player numbers first
		// (initPlayerID, system.go:2235-2262), then the helpers'.
		return func(ctx *Context) Value { return intValue(float64(ctx.playerID())) }
	case "standby":
		// bytecode.go:3936-3937 reads SCF_standby, which only Tag mode sets
		// (bytecode.go:5888-5894).
		return func(ctx *Context) Value { return boolValue(ctx.Standby) }
	case "ishelper":
		return func(ctx *Context) Value { return boolValue(ctx.IsHelper) }
	case "parentexist":
		// A player has none, nor a helper whose maker is gone (parentExist, v1.0.0, char.go:4877-4879).
		return func(ctx *Context) Value { return boolValue(ctx.IsHelper && ctx.Parent != nil && !ctx.Parent.Destroyed) }
	case "ailevel":
		// Ikemen GO reads sys.aiLevel[playerNo] truncated (bytecode.go:2510-2515,
		// char.go:5529-5537), 0 for a human player or under noailevel.
		return func(ctx *Context) Value {
			if ctx.Asserted.has(flagNoAILevel) {
				return intValue(0)
			}
			return intValue(math.Trunc(ctx.AILevel))
		}
	case "ailevelf":
		return func(ctx *Context) Value {
			if ctx.Asserted.has(flagNoAILevel) {
				return floatValue(0)
			}
			return floatValue(ctx.AILevel) // bytecode.go:3654-3659
		}
	case "palno":
		// bytecode.go:2671: the palette the game chose; 1 until it sets one
		// (char.go:4888-4913).
		return func(ctx *Context) Value {
			if ctx.PalNo < 1 {
				return intValue(1)
			}
			return intValue(float64(ctx.PalNo))
		}
	case "p2stateno":
		// bytecode.go:3341-3347
		return func(ctx *Context) Value { return opponentInt(ctx, func(p2 *Context) int { return p2.StateNo }) }
	case "p2life":
		return func(ctx *Context) Value { return opponentInt(ctx, func(p2 *Context) int { return p2.Health }) }
	case "numenemy":
		// char.go:6002-6012
		return func(ctx *Context) Value { return intValue(float64(ctx.numEnemy())) }
	case "numtarget":
		return func(ctx *Context) Value { return numTarget(ctx, -1) }
	case "movehit":
		// char.go:5975-5980: the contact time of a contact that hit.
		return func(ctx *Context) Value {
			if ctx.ContactGuarded {
				return intValue(0)
			}
			return intValue(float64(ctx.MoveContactTime))
		}
	case "moveguarded":
		// char.go:5981-5986: the contact time of a guarded contact.
		return func(ctx *Context) Value {
			if !ctx.ContactGuarded {
				return intValue(0)
			}
			return intValue(float64(ctx.MoveContactTime))
		}
	case "firstattack":
		return func(ctx *Context) Value { return boolValue(ctx.FirstAttack) }
	case "movecountered":
		// char.go:5974-5979: |mctime| while the last hit was a counter hit.
		return func(ctx *Context) Value {
			if !ctx.CounterHit {
				return intValue(0)
			}
			return intValue(float64(ctx.MoveContactTime))
		}
	case "hitoverridden":
		return func(ctx *Context) Value { return boolValue(ctx.HitOverridden) }
	case "combocount":
		return func(ctx *Context) Value {
			if player := ctx.Player(); player.Side >= 0 {
				return intValue(float64(player.ComboCount))
			}
			return intValue(0) // a neutral fighter has none (char.go:5336-5339)
		}
	case "receiveddamage":
		return func(ctx *Context) Value { return intValue(float64(ctx.ReceivedDamage)) }
	case "score":
		// char.go:8888-8893 (v1.0.0)
		return func(ctx *Context) Value {
			if ctx.Side < 0 {
				return floatValue(0)
			}
			return floatValue(float64(ctx.runner().Score[ctx.Side]))
		}
	case "scoretotal":
		// char.go:8902-8915 (v1.0.0): the points of a round go to those before it when the next one starts here, at the
		// round's end there, where they are no more added.
		return func(ctx *Context) Value {
			if ctx.Side < 0 {
				return floatValue(0)
			}
			run := ctx.runner()
			return floatValue(float64(run.ScoreBefore[ctx.Side] + run.Score[ctx.Side]))
		}
	case "receivedhits":
		return func(ctx *Context) Value { return intValue(float64(ctx.ReceivedHits)) }
	case "consecutivewins":
		// char.go:8916-8921 (v1.0.0).
		return func(ctx *Context) Value {
			if ctx.Side < 0 {
				return intValue(0)
			}
			return intValue(float64(ctx.RoundEnd.ConsecutiveWins[ctx.Side]))
		}
	case "dizzy", "guardbreak", "dizzypoints", "dizzypointsmax", "guardpoints", "guardpointsmax":
		return stunTrigger(name)
	case "movereversed":
		// char.go:5993-5999: ticks since its move was reversed.
		return func(ctx *Context) Value { return intValue(float64(ctx.MoveReversedTime)) }
	case "hitfall":
		return func(ctx *Context) Value { return boolValue(ctx.GetHit.Fall) }
	case "canrecover":
		return func(ctx *Context) Value {
			return boolValue(ctx.GetHit.FallRecover && ctx.GetHit.FallTime >= ctx.GetHit.FallRecoverTime)
		}
	case "numhelper":
		// bytecode.go:2657-2660 counts the player's helpers.
		return func(ctx *Context) Value { return intValue(float64(liveHelpers(ctx.Helpers, 0))) }
	case "numstagebg":
		return func(ctx *Context) Value { return countBackground(ctx, intValue(-1)) }
	case "numexplod":
		// The fighter's own explods (char.go:7326-7350 getMultipleExplods).
		return func(ctx *Context) Value { return intValue(float64(len(ctx.ExplodIDs))) }
	}
	return nil
}

// opponentInt is an opponent value as an int Value, undefined without a P2.
func opponentInt(ctx *Context, of func(p2 *Context) int) Value {
	if !ctx.hasP2() {
		return undefined
	}
	return intValue(float64(of(ctx.p2())))
}

// numTarget is Char.numTarget (char.go:6211-6224): how many targets the fighter has, or
// whose last hit carried HitDef id when id is not negative.
func numTarget(ctx *Context, id int) Value {
	if id < 0 {
		return intValue(float64(len(ctx.Targets)))
	}
	// The enemy an expression is redirected to, in a one-on-one match, has the reader's
	// player for a target, which is not linked here.
	alone := len(ctx.Players) == 0 && ctx.p2() == nil
	count := 0
	for _, ref := range ctx.Targets {
		if alone && ref.Serial == 0 {
			if ctx.readerHitID() == id {
				count++
			}
			continue
		}
		target := ctx.charOf(ref)
		if target != nil && target.GetHit.HitID == id {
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

// nextRandom advances the RandSeed of the fighter whose expression is read one step of Ikemen GO's Random: a match has
// one seed, behind a redirection as well.
func nextRandom(ctx *Context) int32 {
	ctx = ctx.runner()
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

// compileComponent is "Pos X/Y/Z", "Vel X/Y/Z", "P2Dist X/Y/Z", "P2BodyDist
// X/Y/Z" and "CameraPos X/Y".
func compileComponent(n componentNode) code {
	switch n.name {
	case "p2dist", "p2bodydist":
		return compileP2Distance(n)
	case "parentdist":
		return compileOwnerDistance(n.axis, func(ctx *Context) *Context { return ctx.liveParent() })
	case "rootdist":
		return compileOwnerDistance(n.axis, func(ctx *Context) *Context { return ctx.Root })
	case "localcoord":
		return compileLocalCoord(n.axis)
	case "scale":
		return compileScale(n.axis)
	case "offset":
		return compileOffset(n.axis)
	}
	place := componentPlace(n.name)
	if place == nil {
		return failing(&UnknownTriggerError{Name: n.name})
	}
	switch n.axis {
	case 'x':
		return reading(func(ctx *Context) Value {
			x, _ := place(ctx)
			return floatValue(ctx.toReader(x))
		})
	case 'y':
		// MUGEN's Y axis points down, the engine's up (match.Position): a
		// fighter above the ground has a negative Pos Y.
		return reading(func(ctx *Context) Value {
			_, y := place(ctx)
			return floatValue(ctx.toReader(-y))
		})
	}
	// shortcut: fighters have no depth, so every Z reads 0, where it is
	// the z position of a stage with a z axis in Ikemen GO.
	return constant(floatValue(0))
}

// componentPlace is how the two axes of the trigger called name are read, y up;
// nil for no such trigger.
func componentPlace(name string) func(ctx *Context) (x, y float64) {
	switch name {
	case "pos":
		// x is less the camera's (bytecode.go:2675-2676), y less the ground level (bytecode.go:2310).
		return func(ctx *Context) (x, y float64) {
			return ctx.Position.X - ctx.CameraPosX(), ctx.Position.Y + ctx.GroundLevelOffset
		}
	case "screenpos":
		return screenPos
	case "hitvel":
		// ghv.xvel times the facing, ghv.yvel (bytecode.go:2619-2623).
		// shortcut: not rescaled to the localcoord of the state's owner.
		return func(ctx *Context) (x, y float64) {
			return ctx.GetHit.Xvel * facingSign(ctx.Facing), -ctx.GetHit.Yvel
		}
	case "camerapos":
		// sys.cam.Pos (bytecode.go:2536-2539), y with the aspect and zoom
		// anchor corrections; the content's y points down, so it is given up.
		return func(ctx *Context) (x, y float64) {
			cam := viewCamera(ctx)
			return match.FromCommon(cam.Pos[0], ctx.Scl()), -match.FromCommon(cam.Pos[1]+cam.YCorrection, ctx.Scl())
		}
	case "vel":
		// Vel X is relative to facing: positive is forward. The engine's
		// Velocity.X is in world space; Ikemen GO moves by vel[0]*facing
		// (char.go:10109), so Vel X is the world value times the facing sign.
		return func(ctx *Context) (x, y float64) {
			if ctx.Facing == match.FacingLeft {
				return -ctx.Velocity.X, ctx.Velocity.Y
			}
			return ctx.Velocity.X, ctx.Velocity.Y
		}
	}
	return nil
}

// compileOwnerDistance is the distance to the fighter's parent or root, x toward the
// fighter's facing, y down (char.go parentDist/rootDist), cut to a whole number in the
// reader's space (rdDistX, char.go:9318-9343); undefined without one.
func compileOwnerDistance(axis byte, ownerOf func(ctx *Context) *Context) code {
	distance := func(ctx *Context, owner *Context) float64 {
		return distXTo(ctx, owner) * facingSign(ctx.Facing)
	}
	switch axis {
	case 'x':
	case 'y':
		distance = distYTo
	default:
		// shortcut: fighters have no depth, so every Z reads 0.
		return constant(floatValue(0))
	}
	return reading(func(ctx *Context) Value {
		owner := ownerOf(ctx)
		if owner == nil {
			return undefined
		}
		return floatValue(legacyWholeDistance(ctx, ctx.toReader(distance(ctx, owner))))
	})
}

// compileFighterCall is the function-style triggers and the math functions.
// known is false when n.name is not one of them.
func compileFighterCall(n callNode) (c code, known bool) {
	switch n.name {
	case "ishelper":
		// isHelper (char.go:5841-5864): a helper, and with an id that helper
		// id. shortcut: the second, index argument is not read.
		if len(n.args) == 0 {
			return reading(func(ctx *Context) Value { return boolValue(ctx.IsHelper) }), true
		}
		return apply(compile(n.args[0]), func(ctx *Context, id Value) Value {
			if id.Int() < 0 {
				// A MUGEN character's isHelper(-1) is no helper (v1.0.0, char.go:5519-5526).
				return boolValue(ctx.IsHelper && ctx.RunsIkemenStates())
			}
			return boolValue(ctx.IsHelper && ctx.HelperID == id.Int())
		}), true
	case "numhelper":
		// numHelper (char.go:6162-6177): the player's helpers with that id, all
		// of them for an id of 0 or less.
		c := compileOptionalID(n, 0, func(ctx *Context, id Value) Value {
			return intValue(float64(liveHelpers(ctx.Helpers, id.Int())))
		})
		if len(n.args) == 1 {
			if id := compile(n.args[0]); id.constant {
				c.onOpponent = func(o *Context) Value { return intValue(float64(liveHelpers(o.Helpers, id.value.Int()))) }
			}
		}
		return c, true
	case "playeridexist", "playernoexist", "playerindexexist":
		return compilePlayerExists(n), true
	case "stagevar":
		return compileStageVar(n), true
	case "stageconst":
		return compileStageConst(n), true
	case "soundvar":
		return compileSoundVar(n), true
	case "alpha":
		return compileAlpha(n), true
	case "ikemenversion":
		return compileIkemenVersion(n), true
	case "helperindexexist":
		return compileUnary(n, func(ctx *Context, index Value) Value {
			if index.Kind == KindUndefined {
				return undefined
			}
			target, self := ctx.descendant(index.Int())
			return boolValue(self || target != nil)
		}), true
	case "numprojid":
		return compileUnary(n, func(ctx *Context, id Value) Value {
			count := 0
			for _, p := range ctx.ProjectileIDs {
				if p == id.Int() {
					count++
				}
			}
			return intValue(float64(count))
		}), true
	case "projhittime", "projguardedtime", "projcontacttime", "projcanceltime":
		kind := strings.TrimSuffix(strings.TrimPrefix(n.name, "proj"), "time")
		return compileUnary(n, func(ctx *Context, id Value) Value {
			return intValue(float64(projTime(ctx, kind, id.Int())))
		}), true
	case "numtarget":
		// The optional id picks the targets hit by the HitDef with that id
		// (compiler.go:3440-3445, char.go:6211-6224); none means every target.
		return compileOptionalID(n, -1, func(ctx *Context, id Value) Value { return numTarget(ctx, id.Int()) }), true
	case "numexplod":
		// The optional id picks which of the fighter's explods to count, all
		// for a negative one (compiler.go:3415-3425, Explod.matchId).
		return compileOptionalID(n, -1, countExplods), true
	case "numstagebg":
		return compileOptionalID(n, -1, countBackground), true
	case "stagebgvar":
		return compileStageBGVar(n), true
	case "numtext":
		// The optional id picks which of the fighter's texts to count (v1.0.0, compiler.go:3206-3210).
		return compileOptionalID(n, -1, func(ctx *Context, id Value) Value {
			return intValue(float64(ctx.numText(id.Int())))
		}), true
	case "animelemtime", "animelemno", "animexist", "selfanimexist":
		return compileAnimCall(n), true
	case "animelemvar":
		return compileAnimElemVar(n), true
	case "hitbyattr":
		return compileHitByAttr(n), true
	case "explodvar":
		return compileExplodVar(n), true
	case "clsnoverlap":
		return compileClsnOverlap(n), true
	case "movehitvar":
		return compileMoveHitVar(n), true
	case "helpervar":
		return compileHelperVar(n), true
	case "spritevar":
		return compileSpriteVar(n), true
	case "drawpal":
		return compileDrawPal(n), true
	case "envshakevar":
		return compileShakeVar(n), true
	case "zoomvar":
		return compileZoomVar(n), true
	case "hitdefvar":
		return compileHitDefVar(n), true
	case "clsnvar":
		return compileClsnVar(n), true
	case "projvar":
		return compileProjVar(n), true
	case "projclsnoverlap":
		return compileProjClsnOverlap(n), true
	case "selfstatenoexist":
		return compileSelfStateNoExist(n), true
	case "const240p":
		return compileConstScale(n, 320), true
	case "const480p":
		return compileConstScale(n, 640), true
	case "const720p":
		return compileConstScale(n, 1280), true
	case "const1080p":
		return compileConstScale(n, 1920), true
	case "min", "max":
		return compileMinMax(n), true
	case "atan2":
		return compileAtan2(n), true
	case "clamp":
		return compileOfThree(n, clamp), true
	case "lerp":
		return compileOfThree(n, lerp), true
	case "randomrange":
		return compileRandomRange(n), true
	case "round":
		return compileRound(n), true
	case "gameoption":
		return compileGameOption(n), true
	case "gamevar":
		return compileGameVar(n), true
	case "isasserted":
		return compileIsAsserted(n), true
	case "ln":
		return compileLn(n), true
	case "log":
		return compileLog(n), true
	}
	if f := mathFunction(n.name); f != nil {
		return compileMath(n, f), true
	}
	return code{}, false
}

// countExplods is NumExplod(id): the fighter's explods with that id, all for a
// negative one.
func countExplods(ctx *Context, id Value) Value {
	count := 0
	for _, e := range ctx.ExplodIDs {
		if id.Int() < 0 || e == id.Int() {
			count++
		}
	}
	return intValue(float64(count))
}

// compileUnary is a trigger of one argument, which the fighter's state reads
// with f; of an undefined one it is undefined (v1.0.0, char.go:5003-6147).
func compileUnary(n callNode, f func(ctx *Context, arg Value) Value) code {
	if len(n.args) != 1 {
		return failing(fmt.Errorf("evaluator: %s() expects 1 argument, got %d", n.name, len(n.args)))
	}
	return apply(compile(n.args[0]), ofDefined(f))
}

// ofDefined is f, undefined for an undefined argument.
func ofDefined(f func(ctx *Context, arg Value) Value) func(ctx *Context, arg Value) Value {
	return func(ctx *Context, arg Value) Value {
		if arg.Kind == KindUndefined {
			return undefined
		}
		return f(ctx, arg)
	}
}

// compileOptionalID is a trigger of an optional id, without for none; an undefined id
// makes it undefined.
func compileOptionalID(n callNode, without int, f func(ctx *Context, id Value) Value) code {
	if len(n.args) > 1 {
		return failing(fmt.Errorf("evaluator: %s() expects at most 1 argument, got %d", n.name, len(n.args)))
	}
	if len(n.args) == 0 {
		return apply(constant(IntValue(without)), f)
	}
	return apply(compile(n.args[0]), ofDefined(f))
}

// mathFunction is the function of one number called name, nil for none. Those
// of the trigonometry and Exp give a float32 (BytecodeExp.sin and friends call
// SetF(float32(...))). An undefined number stays so, but for Float.
func mathFunction(name string) func(Value) Value {
	switch name {
	case "abs":
		return func(a Value) Value {
			if a.Kind == KindFloat {
				return floatValue(math.Abs(a.Number))
			}
			return intValue(math.Abs(a.Number))
		}
	case "float":
		// compiler.go: float(x) makes the value a float, so that a division
		// does not truncate.
		return func(a Value) Value { return floatValue(a.Number) }
	case "floor":
		return func(a Value) Value { return roundedInt(a, math.Floor) }
	case "ceil":
		return func(a Value) Value { return roundedInt(a, math.Ceil) }
	case "sin":
		return func(a Value) Value { return floatValue(math.Sin(a.Number)) }
	case "cos":
		return func(a Value) Value { return floatValue(math.Cos(a.Number)) }
	case "tan":
		return func(a Value) Value { return floatValue(math.Tan(a.Number)) }
	case "asin":
		return func(a Value) Value { return floatValue(math.Asin(a.Number)) }
	case "acos":
		return func(a Value) Value { return floatValue(math.Acos(a.Number)) }
	case "atan":
		return func(a Value) Value { return floatValue(math.Atan(a.Number)) }
	case "exp":
		return func(a Value) Value { return floatValue(math.Exp(a.Number)) }
	case "rad":
		return func(a Value) Value { return floatValue(a.Number * math.Pi / 180) }
	case "deg":
		return func(a Value) Value { return floatValue(a.Number * 180 / math.Pi) }
	case "sign":
		return sign
	}
	return nil
}

func compileMath(n callNode, f func(Value) Value) code {
	if len(n.args) != 1 {
		return failing(fmt.Errorf("evaluator: %s() expects 1 argument, got %d", n.name, len(n.args)))
	}
	if n.name == "float" {
		return apply1(compile(n.args[0]), f)
	}
	return apply1(compile(n.args[0]), func(a Value) Value {
		if a.Kind == KindUndefined {
			return undefined
		}
		return f(a)
	})
}

// screenWidth is the character's localcoord width, Ikemen GO's screenWidth
// (char.go:6381-6383); Const240p and its siblings scale from it (char.go:5746).
// In the states of another it is that one's (stOgi, v1.0.0, char.go:3669, 6141-6143).
func screenWidth(ctx *Context) int32 {
	if ctx.InOpponentStates && ctx.LocalScl > 0 {
		return int32(math.Round(ScreenWidth / ctx.LocalScl))
	}
	width, _ := ctx.Consts.Localcoord()
	return int32(width)
}

// screenHeight is that width over the fight's aspect, rounded (char.go:6367-6379).
// shortcut: the aspect is 4:3 (320 by 240), as the camera's; upgrade with it.
func screenHeight(ctx *Context) int32 {
	aspect := float32(ScreenWidth) / float32(ScreenHeight)
	return int32(float32(screenWidth(ctx))/aspect + 0.5)
}

// compileConstScale is Const240p(v) and its siblings: v scaled from a screen of
// the given width to the character's own coordinates, in float32 as
// Ikemen GO's constp does (char.go:5746, bytecode.go:3432-3439).
func compileConstScale(n callNode, coordinate float32) code {
	if len(n.args) != 1 {
		return failing(fmt.Errorf("evaluator: %s() expects 1 argument, got %d", n.name, len(n.args)))
	}
	return apply(compile(n.args[0]), func(ctx *Context, v Value) Value {
		return floatValue(float64(float32(screenWidth(ctx)) / coordinate * float32(v.Number)))
	})
}

// roundedInt is Floor/Ceil: a float rounds to an int, an int stays.
func roundedInt(a Value, round func(float64) float64) Value {
	if a.Kind == KindFloat {
		return intValue(round(a.Number))
	}
	return a
}

// compileMinMax is Min(a, b) and Max(a, b), always a float: Max(7, 3) / 2 is 3.5
// (BytecodeExp.min, max, v1.0.0, bytecode.go:1790-1812).
func compileMinMax(n callNode) code {
	if len(n.args) != 2 {
		return failing(fmt.Errorf("evaluator: %s() expects 2 arguments, got %d", n.name, len(n.args)))
	}
	pick := math.Min
	if n.name == "max" {
		pick = math.Max
	}
	return apply2(compile(n.args[0]), compile(n.args[1]), func(a, b Value) Value {
		if a.Kind == KindUndefined || b.Kind == KindUndefined {
			return undefined
		}
		return floatValue(pick(a.Number, b.Number))
	})
}

// compileAtan2 is Atan2(y, x), the angle in radians (BytecodeExp.atan2, v1.0.0, bytecode.go:1845-1851).
func compileAtan2(n callNode) code {
	if len(n.args) != 2 {
		return failing(fmt.Errorf("evaluator: Atan2() expects 2 arguments, got %d", len(n.args)))
	}
	return apply2(compile(n.args[0]), compile(n.args[1]), func(y, x Value) Value {
		if y.Kind == KindUndefined || x.Kind == KindUndefined {
			return undefined
		}
		return floatValue(math.Atan2(y.Number, x.Number))
	})
}

// compileOfThree is a function of three numbers, undefined when one of them is.
func compileOfThree(n callNode, f func(a, b, c float64) float64) code {
	if len(n.args) != 3 {
		return failing(fmt.Errorf("evaluator: %s() expects 3 arguments, got %d", n.name, len(n.args)))
	}
	args := [3]func(ctx *Context) (Value, error){compile(n.args[0]).asRun(), compile(n.args[1]).asRun(), compile(n.args[2]).asRun()}
	return running(func(ctx *Context) (Value, error) {
		var numbers [3]float64
		known := true
		for i, arg := range args {
			v, err := arg(ctx)
			if err != nil {
				return Value{}, err
			}
			known = known && v.Kind != KindUndefined
			numbers[i] = v.Number
		}
		if !known {
			return undefined, nil
		}
		return floatValue(f(numbers[0], numbers[1], numbers[2])), nil
	})
}

// clamp is v kept from low to high, low first when they cross (BytecodeExp.clamp, v1.0.0, bytecode.go:1831-1843).
func clamp(v, low, high float64) float64 {
	if v <= low {
		return low
	}
	return math.Min(v, high)
}

// lerp goes from a to b as amount goes from 0 to 1, and no further (BytecodeExp.lerp, v1.0.0, bytecode.go:1880-1892).
func lerp(a, b, amount float64) float64 {
	return a + (b-a)*clamp(amount, 0, 1)
}

// sign is -1, 0 or 1 (BytecodeExp.sign, v1.0.0, bytecode.go:1853-1864).
func sign(a Value) Value {
	switch {
	case a.Number < 0:
		return intValue(-1)
	case a.Number > 0:
		return intValue(1)
	}
	return intValue(0)
}

// compileRandomRange is RandomRange(lo, hi), an int from lo to hi on the
// match's shared seed (bytecode.go:3908).
func compileRandomRange(n callNode) code {
	if len(n.args) != 2 {
		return failing(fmt.Errorf("evaluator: RandomRange() expects 2 arguments, got %d", len(n.args)))
	}
	lo, hi := compile(n.args[0]).asRun(), compile(n.args[1]).asRun()
	return running(func(ctx *Context) (Value, error) {
		low, err := lo(ctx)
		if err != nil {
			return Value{}, err
		}
		high, err := hi(ctx)
		if err != nil {
			return Value{}, err
		}
		if low.Kind == KindUndefined || high.Kind == KindUndefined {
			return undefined, nil
		}
		return intValue(float64(RandomRange(ctx, int32(low.Int()), int32(high.Int())))), nil
	})
}

// compileGameOption is GameOption(name) for the options the engine has,
// Options.Team.LifeShare (tag.zss:292) and Options.Turns.Recovery.Base and
// .Bonus (system.zss:55-56, v1.0.0); its argument is a name read as written, like
// Const's.
// shortcut: every other game option reads 0.
func compileGameOption(n callNode) code {
	if len(n.args) != 1 {
		return failing(fmt.Errorf("evaluator: GameOption() expects 1 argument, got %d", len(n.args)))
	}
	id, ok := n.args[0].(identifierNode)
	if !ok {
		return failing(fmt.Errorf("evaluator: GameOption() expects an option name, e.g. GameOption(Options.Team.LifeShare)"))
	}
	switch id.name {
	case "options.team.lifeshare":
		return reading(func(ctx *Context) Value {
			if ctx.Team.LifeShare {
				return intValue(1)
			}
			return intValue(0)
		})
	case "options.turns.recovery.base":
		return reading(func(ctx *Context) Value { return floatValue(ctx.Team.TurnsRecoveryBase) })
	case "options.turns.recovery.bonus":
		return reading(func(ctx *Context) Value { return floatValue(ctx.Team.TurnsRecoveryBonus) })
	}
	return constant(intValue(0))
}

// compileGameVar is GameVar(name) (compiler.go:4891-4920): the match's pause
// and super pause times; its argument is a name read as written.
// shortcut: every other game variable reads 0 (persistlife, introtime...).
func compileGameVar(n callNode) code {
	if len(n.args) != 1 {
		return failing(fmt.Errorf("evaluator: GameVar() expects 1 argument, got %d", len(n.args)))
	}
	id, ok := n.args[0].(identifierNode)
	if !ok {
		return failing(fmt.Errorf("evaluator: GameVar() expects a variable name, e.g. GameVar(PauseTime)"))
	}
	switch id.name {
	case "pausetime":
		return reading(func(ctx *Context) Value { return intValue(float64(ctx.PauseTime)) })
	case "superpausetime":
		return reading(func(ctx *Context) Value { return intValue(float64(ctx.SuperTime)) })
	}
	return compileHostVariable(n)
}

// compileIsAsserted is IsAsserted(flag) (v1.0.0, compiler.go:4720-4885): a flag of the whole match, asserted so far
// this tick by anyone, else the fighter's own. An unknown flag is an error there too.
func compileIsAsserted(n callNode) code {
	if len(n.args) != 1 {
		return failing(fmt.Errorf("evaluator: IsAsserted() expects 1 argument, got %d", len(n.args)))
	}
	id, ok := n.args[0].(identifierNode)
	if !ok {
		return failing(fmt.Errorf("evaluator: IsAsserted() expects an AssertSpecial flag, e.g. IsAsserted(NoWalk)"))
	}
	flag, known := assertFlagIndex(id.name)
	if !known {
		return failing(fmt.Errorf("evaluator: invalid AssertSpecial flag %q", id.name))
	}
	if OfTheMatch(id.name) {
		return reading(func(ctx *Context) Value { return boolValue(ctx.runner().SpecialFlags.has(flag)) })
	}
	return reading(func(ctx *Context) Value { return boolValue(ctx.Asserted.has(flag)) })
}

// compileRound is Round(value, places): the value rounded half up to that many
// decimals, as a float (BytecodeExp.round, bytecode.go:2165-2172).
func compileRound(n callNode) code {
	if len(n.args) != 2 {
		return failing(fmt.Errorf("evaluator: Round() expects 2 arguments, got %d", len(n.args)))
	}
	return apply2(compile(n.args[0]), compile(n.args[1]), func(value, places Value) Value {
		if value.Kind == KindUndefined || places.Kind == KindUndefined {
			return undefined
		}
		shift := math.Pow(10, places.Number)
		return floatValue(float64(float32(math.Floor(value.Number*shift+0.5) / shift)))
	})
}

// compileLn is Ln(a), undefined for a number that has none (v1.0.0, bytecode.go:1695-1705).
func compileLn(n callNode) code {
	if len(n.args) != 1 {
		return failing(fmt.Errorf("evaluator: %s() expects 1 argument, got %d", n.name, len(n.args)))
	}
	arg := compile(n.args[0]).asRun()
	return running(func(ctx *Context) (Value, error) {
		a, err := arg(ctx)
		if err != nil {
			return Value{}, err
		}
		if a.Number <= 0 {
			return undefined, nil
		}
		return floatValue(math.Log(a.Number)), nil
	})
}

// compileLog is Log(a, b): the logarithm of b in base a (BytecodeExp.log).
func compileLog(n callNode) code {
	if len(n.args) != 2 {
		return failing(fmt.Errorf("evaluator: Log() expects 2 arguments, got %d", len(n.args)))
	}
	first, second := compile(n.args[0]).asRun(), compile(n.args[1]).asRun()
	return running(func(ctx *Context) (Value, error) {
		base, err := first(ctx)
		if err != nil {
			return Value{}, err
		}
		arg, err := second(ctx)
		if err != nil {
			return Value{}, err
		}
		if base.Number <= 0 || arg.Number <= 0 {
			return undefined, nil
		}
		return floatValue(math.Log(arg.Number) / math.Log(base.Number)), nil
	})
}

// typeComparison recognizes "StateType = S" and "MoveType != H": a state or
// move type trigger compared to a bare letter. It returns the trigger name,
// the letter upper-cased, and true only for exactly that form.
func typeComparison(n binaryNode) (trigger string, letter byte, ok bool) {
	if n.op != "=" && n.op != "!=" {
		return "", 0, false
	}
	id, ok := n.left.(identifierNode)
	if !ok || !typeTriggers[id.name] {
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

// compileTypeComparison is the state or move type trigger compared to letter,
// or to any other with not.
func compileTypeComparison(trigger string, letter byte, not bool) code {
	valid := "SCAL"
	switch trigger {
	case "movetype", "p2movetype", "prevmovetype":
		valid = "IAH"
	case "physics":
		valid = "SCAN"
	}
	if strings.IndexByte(valid, letter) < 0 {
		return failing(fmt.Errorf("evaluator: %s cannot be compared to %q (expected one of %s)", trigger, string(letter), valid))
	}
	switch trigger {
	case "movetype":
		c := reading(func(ctx *Context) Value { return boolValue((ctx.MoveType == letter) != not) })
		c.onOpponent = func(o *Context) Value { return boolValue((o.MoveType == letter) != not) }
		return c
	case "p2statetype":
		return ofP2(func(p2 *Context) Value { return boolValue((p2.StateType == letter) != not) })
	case "p2movetype":
		return ofP2(func(p2 *Context) Value { return boolValue((p2.MoveType == letter) != not) })
	case "physics":
		return reading(func(ctx *Context) Value { return boolValue((ctx.Physics == letter) != not) })
	case "prevstatetype":
		return reading(func(ctx *Context) Value { return boolValue((ctx.PrevStateType == letter) != not) })
	case "prevmovetype":
		return reading(func(ctx *Context) Value { return boolValue((ctx.PrevMoveType == letter) != not) })
	}
	c := reading(func(ctx *Context) Value { return boolValue((ctx.StateType == letter) != not) })
	c.onOpponent = func(o *Context) Value { return boolValue((o.StateType == letter) != not) }
	return c
}

// ofP2 is a comparison on the fighter's P2, undefined without one.
func ofP2(f func(p2 *Context) Value) code {
	return reading(func(ctx *Context) Value {
		if !ctx.hasP2() {
			return undefined
		}
		return f(ctx.p2())
	})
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

// stageEdgeDist is edgeDist to the end of the stage (stageFrontEdgeDist, stageBackEdgeDist, v1.0.0, char.go:6155-6181),
// in float32 as Ikemen GO: the whole number the triggers cut it to reads the difference.
func stageEdgeDist(ctx *Context, front bool) float64 {
	right := ctx.Facing == match.FacingRight
	x := float32(ctx.Position.X)
	if front == right {
		return float64(float32(match.FromCommon(ctx.runner().MatchInfo.StageEdges[1], ctx.Scl())) - x)
	}
	return float64(x - float32(match.FromCommon(ctx.runner().MatchInfo.StageEdges[0], ctx.Scl())))
}

// mugenBodyOffset is how much nearer an edge a MUGEN character's body is in
// the air (0.5) or lying down (1), an undocumented MUGEN quirk Ikemen GO
// keeps for characters without an ikemenversion (char.go:5628-5637).
func mugenBodyOffset(ctx *Context) float64 {
	if ctx.RunsIkemenStates() {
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

// roundEndTrigger is Win, WinKO, WinTime, WinPerfect, WinClutch, WinSpecial, WinHyper, Lose, LoseKO or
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
	case "winclutch":
		return won && end.Clutch
	case "winspecial":
		return won && end.Special
	case "winhyper":
		return won && end.Hyper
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
// of the camera's zoom: a MUGEN 1.0 character with default.legacygamedistancespec
// (v1.0.0, bytecode.go:2225-2240).
func legacyGameDistance(ctx *Context) bool {
	return ctx.StatesMugenVersion() == [2]int{1, 0} && ctx.Consts.Lookup("default.legacygamedistancespec").Float() == 1
}

// liveHelpers counts the helpers with that id (all for an id of 0 or less) that have
// not destroyed themselves this tick: Ikemen GO skips them at once (numHelper,
// char.go:6162-6177).
func liveHelpers(helpers []*Context, id int) int {
	count := 0
	for _, h := range helpers {
		if !h.Destroyed && (id <= 0 || h.HelperID == id) {
			count++
		}
	}
	return count
}
