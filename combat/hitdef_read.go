package combat

import (
	"math"
	"strings"
)

// A HitDef is read in two steps, as Ikemen GO does (hitDef.runSub, bytecode.go:7577, then HitDef.finalizeParams,
// char.go:831-1010): read gives a HitDefParams the values the controller writes and leaves the others as the seed
// has them, fill then works out from the values written the ones the controller left out. ModifyProjectile is a read
// on a HitDef that is already filled (modifyProjectile.Run, bytecode.go:8433-9560), with no fill after it.

var (
	unsetFloat     = math.NaN()
	defaultHitFlag = hitFlag("", false)
)

// modifyOmissions is what a part left out of a written value becomes when ModifyProjectile writes it: the value
// is declared with 0 for each part it does not give, and written (bytecode.go:8903-8932, 9107-9148, 9181-9193, 9249-9296, 9457-9466).
var modifyOmissions = HitDefParams{HasRedLife: [2]bool{true, true}, HasMinDist: [2]bool{true, true}, HasMaxDist: [2]bool{true, true}, HasSnap: [2]bool{true, true}}

// hitDefSeed is the HitDef of a controller that writes nothing, in a space of ratio originLs to the common one
// (HitDef.reset, char.go:685-829): the values fill works out are left unset.
func hitDefSeed(originLs float64) HitDefParams {
	return HitDefParams{
		AirHitTime: defaultAirHitTime, GroundType: defaultGroundType, AirType: Unwritten,
		AirAnimType: Unwritten, FallAnimType: Unwritten,
		DownVelocityX: unsetFloat, DownVelocityY: unsetFloat, DownHitTime: defaultDownHitTime,
		YAccel: atScale(defaultYAccel, originLs), FallYVelocity: atScale(defaultFallYVelocity, originLs),
		FallKill: true, DownRecoverTime: -1, DownRecover: true,
		FallEnvShakeFreq: 60, FallEnvShakeAmpl: -4,
		EnvShake:    EnvShake{Freq: 60, Ampl: -4, Mul: 1},
		FallRecover: true, FallRecoverTime: defaultFallRecoverTime,
		NumHits: 1, P1StateNo: -1, P2StateNo: -1, MissOnOverride: -1, HitFlag: defaultHitFlag,
		GuardPauseTime: [2]int{Unwritten, Unwritten},
		GuardHitTime:   -1, GuardSlideTime: -1, GuardCtrlTime: -1, AirGuardCtrlTime: -1,
		GuardVelocityX: unsetFloat, AirGuardVelocityX: unsetFloat, AirGuardVelocityY: unsetFloat,
		GetPower: [2]int{0, Unwritten}, GivePower: [2]int{0, Unwritten},
		DizzyPoints: Unwritten, GuardPoints: Unwritten, Kill: true, GuardKill: true, ChainID: -1,
		NoChainID:      [8]int{-1, -1, -1, -1, -1, -1, -1, -1},
		UnhittableTime: [2]int{Unwritten, Unwritten},
		unset:          unsetFlags{forceStand: true, airFall: true},
	}
}

// readHitDefAt gives the HitDef that params writes and leaves the rest of it unset, in a space of ratio originLs to the
// common one (the defaults yaccel and fall.yvelocity are its own lengths, divided by it, char.go:804, 818). fill
// works out the rest.
func readHitDefAt(params map[string]string, originLs float64) HitDefParams {
	p := hitDefSeed(originLs)
	omitted := p
	p.read(params, &omitted)
	return p
}

// Overlay gives p the values params writes, as a ModifyProjectile does: a part of a value that it leaves out becomes
// 0, and what it does not write stays as it is (bytecode.go:8433-9560).
func (p *HitDefParams) Overlay(params map[string]string) {
	p.read(params, &modifyOmissions)
}

// Change gives p the values params writes, as a ModifyHitDef does: hitDef.runSub on a HitDef that is already filled
// (modifyHitDef.Run, bytecode.go:8366-8383), with no fill after it. A part of a value it leaves out stays as it was, and
// what it does not write stays as it is.
func (p *HitDefParams) Change(params map[string]string) {
	current := *p
	p.read(params, &current)
}

// fill works out the values the HitDef left out from the ones it wrote (char.go:831-1010). What depends on the
// version of the states, on the attr or on the damage is left to the engine.
func (p *HitDefParams) fill() {
	p.fillFall()
	p.fillTypes()
	p.fillVelocities()
	for i := range p.GuardPauseTime {
		if p.GuardPauseTime[i] == Unwritten {
			p.GuardPauseTime[i] = p.PauseTime[i]
		}
	}
	if p.GetPower[1] == Unwritten {
		p.GetPower[1] = HalfPower(p.GetPower[0])
	}
	if p.GivePower[1] == Unwritten {
		p.GivePower[1] = HalfPower(p.GivePower[0])
	}
	for i := range p.HasSnap {
		if p.HasSnap[i] {
			p.MinDist[i], p.MaxDist[i], p.HasMinDist[i], p.HasMaxDist[i] = p.Snap[i], p.Snap[i], true, true
		}
	}
}

// fillFall sets what a fall that is not written takes from the others.
func (p *HitDefParams) fillFall() {
	if p.unset.airFall {
		p.AirFall, p.unset.airFall = p.GroundFall, false
	}
}

// fillTypes sets the types and the animation types that are not written (char.go:900-912).
func (p *HitDefParams) fillTypes() {
	if p.AirType == Unwritten {
		p.AirType = p.GroundType
	}
	if p.AirAnimType == Unwritten {
		p.AirAnimType = p.AnimType
	}
	if p.FallAnimType == Unwritten {
		p.FallAnimType = animTypeBack
		if p.AirAnimType >= animTypeUp {
			p.FallAnimType = p.AirAnimType
		}
	}
}

// fillVelocities sets the velocities that are not written (char.go:890-897, 914).
func (p *HitDefParams) fillVelocities() {
	if p.unset.forceStand {
		p.ForceStand, p.unset.forceStand = p.GroundVelocityY != 0, false
	}
	if math.IsNaN(p.GuardVelocityX) {
		p.GuardVelocityX = p.GroundVelocityX
	}
	// Each part not written keeps its own default (v1.0.0, char.go:892-893).
	if math.IsNaN(p.AirGuardVelocityX) {
		p.AirGuardVelocityX = p.AirVelocityX * 1.5
	}
	if math.IsNaN(p.AirGuardVelocityY) {
		p.AirGuardVelocityY = p.AirVelocityY * 0.5
	}
	if math.IsNaN(p.DownVelocityX) {
		p.DownVelocityX = p.AirVelocityX
	}
	if math.IsNaN(p.DownVelocityY) {
		p.DownVelocityY = p.AirVelocityY
	}
}

// read gives p what params writes. omitted holds what a part left out of a written value takes.
func (p *HitDefParams) read(params map[string]string, omitted *HitDefParams) {
	p.readTimes(params, omitted)
	p.readAnimTypes(params)
	p.readHitAndFall(params, omitted)
	p.readGuard(params, omitted)
	p.readScoreAndChains(params, omitted)
	p.readDistances(params, omitted)
	p.readFall(params)
	p.readIdentity(params, omitted)
	p.EnvShake.read(params)
}

// setInt sets dst to the integer key writes, when it does.
func setInt(params map[string]string, key string, dst *int) {
	if raw, written := params[key]; written {
		*dst = parseIntOr(raw, *dst)
	}
}

// setFloat sets dst to the number key writes, when it does.
func setFloat(params map[string]string, key string, dst *float64) {
	if raw, written := params[key]; written {
		*dst = parseFloatOr(raw, *dst)
	}
}

// setFlag sets dst to the boolean key writes, when it does.
func setFlag(params map[string]string, key string, dst *bool) {
	if raw, written := params[key]; written {
		*dst = parseIntOr(raw, boolInt(*dst)) != 0
	}
}

// readTimes reads the pause, hit and slide times.
func (p *HitDefParams) readTimes(params map[string]string, omitted *HitDefParams) {
	if raw, written := params["pausetime"]; written {
		first, second, hasSecond := strings.Cut(raw, ",")
		// A negative pause time is meaningless (and would leave a defender shaking forever): clamp to 0.
		p.PauseTime[0] = max(parseIntOr(first, 0), 0)
		p.PauseTime[1] = omitted.PauseTime[1]
		if hasSecond {
			p.PauseTime[1] = max(parseIntOr(second, 0), 0)
		}
	}
	setInt(params, "ground.hittime", &p.GroundHitTime)
	setInt(params, "ground.slidetime", &p.GroundSlideTime)
	setInt(params, "air.hittime", &p.AirHitTime)
}

// readAnimTypes reads the animation types of the hit, in the air and in a fall.
func (p *HitDefParams) readAnimTypes(params map[string]string) {
	for _, animType := range []struct {
		key string
		dst *int
	}{{"animtype", &p.AnimType}, {"air.animtype", &p.AirAnimType}, {"fall.animtype", &p.FallAnimType}} {
		if raw, written := params[animType.key]; written {
			*animType.dst = animTypeCode(raw)
		}
	}
}

// readHitAndFall reads the hit types, the velocities, the fall and the forced stances.
func (p *HitDefParams) readHitAndFall(params map[string]string, omitted *HitDefParams) {
	if raw, written := params["ground.type"]; written {
		p.GroundType = hitTypeCode(raw, p.GroundType)
	}
	if raw, written := params["air.type"]; written {
		p.AirType = hitTypeCode(raw, p.AirType)
	}
	// ground.velocity gives its parts one by one: a part left out stays as it is (compiler_functions.go:2073-2122).
	if raw, written := params["ground.velocity"]; written {
		p.GroundVelocityX = parseFloatOr(velocityXRaw(raw), p.GroundVelocityX)
		p.GroundVelocityY = parseFloatOr(velocityYRaw(raw), p.GroundVelocityY)
	}
	if raw, written := params["air.velocity"]; written {
		p.AirVelocityX = parseFloatOr(velocityXRaw(raw), omitted.AirVelocityX)
		p.AirVelocityY = parseFloatOr(velocityYRaw(raw), omitted.AirVelocityY)
	}
	if raw, written := params["down.velocity"]; written {
		p.DownVelocityX = parseFloatOr(velocityXRaw(raw), omitted.DownVelocityX)
		p.DownVelocityY = parseFloatOr(velocityYRaw(raw), omitted.DownVelocityY)
	}
	if v, written := parseFloatWritten(params["fall.xvelocity"]); written {
		p.FallXVelocity, p.HasFallXVelocity = v, true
	}
	setInt(params, "down.hittime", &p.DownHitTime)
	setFlag(params, "down.bounce", &p.DownBounce)
	setFlag(params, "fall", &p.GroundFall)
	if v := parseIntOr(params["forcestand"], Unwritten); v != Unwritten {
		p.ForceStand, p.unset.forceStand = v != 0, false
	}
	setFlag(params, "forcecrouch", &p.ForceCrouch)
	if v := parseIntOr(params["air.fall"], Unwritten); v != Unwritten {
		p.AirFall, p.unset.airFall = v != 0, false
	}
}

// readGuard reads what the guard of the HitDef changes: its flags, pause, times and velocities, and the override it misses on.
func (p *HitDefParams) readGuard(params map[string]string, omitted *HitDefParams) {
	if value, written := parseFloatWritten(params["missonoverride"]); written {
		p.MissOnOverride = boolInt(value != 0) // evalB, v1.0.0, bytecode.go:7669-7670
	}
	if raw, written := params["guardflag"]; written {
		p.GuardFlag = ParseGuardFlag(raw)
	}
	if raw, written := params["hitflag"]; written {
		p.HitFlag = hitFlag(raw, true)
	}
	if raw, written := params["guard.pausetime"]; written {
		first, second, hasSecond := strings.Cut(raw, ",")
		p.GuardPauseTime[0] = max(parseIntOr(first, 0), 0)
		p.GuardPauseTime[1] = omitted.GuardPauseTime[1]
		if hasSecond {
			p.GuardPauseTime[1] = max(parseIntOr(second, 0), 0)
		}
	}
	setInt(params, "guard.hittime", &p.GuardHitTime)
	setInt(params, "guard.slidetime", &p.GuardSlideTime)
	setInt(params, "guard.ctrltime", &p.GuardCtrlTime)
	setInt(params, "airguard.ctrltime", &p.AirGuardCtrlTime)
	if raw, written := params["guard.velocity"]; written {
		p.GuardVelocityX = parseFloatOr(velocityXRaw(raw), p.GuardVelocityX)
	}
	if raw, written := params["airguard.velocity"]; written {
		p.AirGuardVelocityX = parseFloatOr(velocityXRaw(raw), omitted.AirGuardVelocityX)
		p.AirGuardVelocityY = parseFloatOr(velocityYRaw(raw), omitted.AirGuardVelocityY)
	}
}

// readScoreAndChains reads the score, the life and power taken and given, the chain ids and the juggle points.
func (p *HitDefParams) readScoreAndChains(params map[string]string, omitted *HitDefParams) {
	if raw, written := params["score"]; written {
		p.Score = scorePair(raw, omitted.Score)
	}
	if raw, written := params["redlife"]; written {
		p.readRedLife(raw, omitted)
	}
	setInt(params, "dizzypoints", &p.DizzyPoints)
	setInt(params, "guardpoints", &p.GuardPoints)
	if raw, written := params["getpower"]; written {
		readPower(raw, &p.GetPower, &p.HasGetPower, omitted.GetPower)
	}
	if raw, written := params["givepower"]; written {
		readPower(raw, &p.GivePower, &p.HasGivePower, omitted.GivePower)
	}
	setFlag(params, "kill", &p.Kill)
	setInt(params, "chainid", &p.ChainID)
	// The ids are given one by one: one not given stays as it is (bytecode.go:7629-7632).
	raw := params["nochainid"]
	for i := 0; i < len(p.NoChainID) && raw != ""; i++ {
		var part string
		part, raw, _ = strings.Cut(raw, ",")
		p.NoChainID[i] = parseIntOr(part, -1)
	}
	setInt(params, "air.juggle", &p.AirJuggle)
}

// readRedLife reads redlife's "hit[, guard]": each value is written when it is a number.
func (p *HitDefParams) readRedLife(raw string, omitted *HitDefParams) {
	first, second, hasSecond := strings.Cut(raw, ",")
	if v := parseIntOr(first, Unwritten); v != Unwritten {
		p.RedLife[0], p.HasRedLife[0] = v, true
	}
	p.RedLife[1], p.HasRedLife[1] = omitted.RedLife[1], omitted.HasRedLife[1]
	if v := parseIntOr(second, Unwritten); hasSecond && v != Unwritten {
		p.RedLife[1], p.HasRedLife[1] = v, true
	}
}

// readPower reads "hit[, guard]" of getpower or givepower. It is written when the first value is a number, else the
// default applies; a guard value left out is omitted's.
func readPower(raw string, pair *[2]int, written *bool, omitted [2]int) {
	first, second, hasSecond := strings.Cut(raw, ",")
	onHit := parseIntOr(first, Unwritten)
	if onHit == Unwritten {
		return
	}
	pair[0], *written = onHit, true
	pair[1] = omitted[1]
	if hasSecond {
		pair[1] = parseIntOr(second, omitted[1])
	}
}

// readDistances reads the distances the HitDef holds the defender at (mindist, maxdist, snap).
func (p *HitDefParams) readDistances(params map[string]string, omitted *HitDefParams) {
	readDistance(params["mindist"], &p.MinDist, &p.HasMinDist, omitted.MinDist, omitted.HasMinDist)
	readDistance(params["maxdist"], &p.MaxDist, &p.HasMaxDist, omitted.MaxDist, omitted.HasMaxDist)
	readDistance(params["snap"], &p.Snap, &p.HasSnap, omitted.Snap, omitted.HasSnap)
}

// readDistance reads the x and y of a mindist, maxdist or snap, and which are written; a part left out is omitted's.
// An empty raw is a parameter not written.
func readDistance(raw string, dst *[2]float64, written *[2]bool, omittedValue [2]float64, omittedWritten [2]bool) {
	if raw == "" {
		return
	}
	x, rest, _ := strings.Cut(raw, ",")
	y, _, _ := strings.Cut(rest, ",")
	for i, part := range [2]string{x, y} {
		if v, ok := parseFloatWritten(part); ok {
			dst[i], written[i] = v, true
		} else {
			dst[i], written[i] = omittedValue[i], omittedWritten[i]
		}
	}
}

// readFall reads the parameters of the fall.
func (p *HitDefParams) readFall(params map[string]string) {
	setFloat(params, "yaccel", &p.YAccel)
	setFloat(params, "fall.yvelocity", &p.FallYVelocity)
	setInt(params, "fall.damage", &p.FallDamage)
	setFlag(params, "fall.kill", &p.FallKill)
	setInt(params, "down.recovertime", &p.DownRecoverTime)
	setFlag(params, "down.recover", &p.DownRecover)
	setInt(params, "fall.envshake.time", &p.FallEnvShakeTime)
	setFloat(params, "fall.envshake.freq", &p.FallEnvShakeFreq)
	setFloat(params, "fall.envshake.ampl", &p.FallEnvShakeAmpl)
	if v, written := parseFloatWritten(params["fall.envshake.phase"]); written {
		p.FallEnvShakePhase, p.HasFallEnvShakePhase = v, true
	}
	setFlag(params, "fall.recover", &p.FallRecover)
	setInt(params, "fall.recovertime", &p.FallRecoverTime)
}

// readP2StateNo reads p2stateno and p2getp1state, in the order v1.0.0 does: writing p2stateno makes p2getp1state true
// and writing p2getp1state sets it (bytecode.go:7664-7668, 8996-9003).
func (p *HitDefParams) readP2StateNo(params map[string]string) {
	if _, written := params["p2stateno"]; written {
		setInt(params, "p2stateno", &p.P2StateNo)
		p.P2GetP1State = nil
		if p.P2StateNo < 0 {
			// Written, though it names no state: p2getp1state is true all the same.
			follows := true
			p.P2GetP1State = &follows
		}
	}
	if _, written := params["p2getp1state"]; written {
		value := false
		setFlag(params, "p2getp1state", &value)
		p.P2GetP1State = &value
	}
}

// readIdentity reads the parameters that tell the HitDef apart and what it does to the fighters in its states.
func (p *HitDefParams) readIdentity(params map[string]string, omitted *HitDefParams) {
	setInt(params, "id", &p.HitID)
	setInt(params, "p1stateno", &p.P1StateNo)
	p.readP2StateNo(params)
	setInt(params, "p1facing", &p.P1Facing)
	setInt(params, "p2facing", &p.P2Facing)
	if priority := attackerSprPriority(params); priority != nil {
		p.P1SprPriority = priority
	}
	setInt(params, "p2sprpriority", &p.P2SprPriority)
	setInt(params, "numhits", &p.NumHits)
	if raw, written := params["unhittabletime"]; written {
		first, second, hasSecond := strings.Cut(raw, ",")
		p.UnhittableTime = [2]int{parseIntOr(first, Unwritten), omitted.UnhittableTime[1]}
		if hasSecond {
			p.UnhittableTime[1] = parseIntOr(second, Unwritten)
		}
	}
	setFlag(params, "guard.kill", &p.GuardKill)
	setFlag(params, "forcenofall", &p.ForceNoFall)
	for i, key := range cornerPushKeys {
		if v, written := parseFloatWritten(params[key]); written {
			p.CornerPushVelOff[i], p.HasCornerPushVelOff[i] = v, true
		}
	}
}

// read gives the shake the envshake.* parameters write (hitDef.runSub, v1.0.0, bytecode.go:7865-7880). diradd and decay
// are read there and never used: the shake of a hit turns by 0 and decays by 1 (char.go:11685-11686).
func (e *EnvShake) read(params map[string]string) {
	setInt(params, "envshake.time", &e.Time)
	setInt(params, "envshake.ampl", &e.Ampl)
	if raw, written := params["envshake.freq"]; written {
		e.Freq = max(parseFloatOr(raw, e.Freq), 0)
	}
	if v, written := parseFloatWritten(params["envshake.phase"]); written {
		e.Phase, e.HasPhase = v, true
	}
	setFloat(params, "envshake.mul", &e.Mul)
	setFloat(params, "envshake.dir", &e.Dir)
}

// ParseHitDefAt is ParseHitDef for a HitDef whose owner is written in a space of
// ratio originLs to the common one: the defaults yaccel and fall.yvelocity are
// its own lengths, divided by it (char.go:804, 818; HitDef.reset). 1 is
// ParseHitDef's. It is readHitDefAt then fill.
func ParseHitDefAt(params map[string]string, originLs float64) HitDefParams {
	p := readHitDefAt(params, originLs)
	p.fill()
	return p
}
