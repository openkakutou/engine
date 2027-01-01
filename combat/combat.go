// Package combat applies hitdetect's HitEvents to actual match state:
// damage subtracted from the defender's health (never below zero) and a
// per-defender combo counter tracked across simulation ticks. Damage comes
// from a MUGEN HitDef state controller's raw, unevaluated "damage" string
// parameter -- interpreted numerically here for the first time in the
// backlog. This package takes only that string (DamageParams), not the
// full character/cns.Controller a HitDef is parsed into; the caller
// extracts it, keeping this package decoupled from a controller shape it
// otherwise never reads. This package does not drive any state-machine
// transition (e.g. a hit-reaction state) --
// no acceptance criterion of the item that introduced it asked for that,
// and it would require state-machine integration out of this item's own
// scope. See .vibe/decisions/010-combat-hit-dedup-scope-and-allocation-discipline.md
// for that scoping call, why multiple overlapping Clsn box pairs against
// the same defender count as one landed hit, and why this hot path (run
// twice per simulation tick, once per attacking side, for the whole match)
// holds to a zero-allocation, by-value-state discipline.
package combat

import (
	"math"
	"strconv"
	"strings"

	"github.com/openkakutou/engine/v2/hitdetect"
	"github.com/openkakutou/engine/v2/match"
)

// DefaultDamage is applied when a HitDef's own "damage" parameter is
// missing or not a valid integer, rather than crashing or applying an
// undefined amount.
const DefaultDamage = 0

// DamageParams is the subset of a HitDef controller's parameters ApplyHits
// actually reads: its raw, unevaluated "damage" string. Narrower than the
// full cns.Controller ApplyHits used to take, decoupling this package from
// a controller shape it doesn't need -- unlike statemachine.ApplyController
// and zssexec's own controller-call handling, which genuinely need the
// whole cns.Controller because they dispatch across multiple controller
// types, ApplyHits is already scoped by its caller to exactly one type
// (HitDef) and reads exactly one field. See this item's own backlog entry.
type DamageParams struct {
	// Damage is the HitDef's raw "damage" parameter, unevaluated. Empty
	// when the parameter was missing from the controller -- parseDamage
	// falls back to DefaultDamage for both a missing and an unparseable
	// value, so the zero value here is a valid "no damage declared" input,
	// not a special case callers need to guard against.
	Damage string
	// Guarded makes the hit take the guard damage (damage's second value).
	Guarded bool
	// Multiplier is the attacker's attack over the defender's final defence
	// (Ikemen GO atkmul / finalDefense, char.go:8897); 0 reads as 1.
	Multiplier float64
	// ZeroMultiplier is a multiplier of exactly 0 (an attack of 0): the hit takes no
	// damage, where a Multiplier of 0 not marked so reads as 1 (computeDamage returns 0 for
	// an atkmul of 0, char.go:8892).
	ZeroMultiplier bool
}

// ComboState tracks one fighter's (the defender's) combo progress across
// simulation ticks -- threaded by the caller between calls to ApplyHits,
// the same shape input.State is threaded through input.Step. Its zero
// value is a fresh, inactive combo (no hit landed yet).
type ComboState struct {
	// Count is the number of consecutive hits landed within comboWindow of
	// each other so far.
	Count int
	// LastHitTick is the simulation tick the most recent hit landed on.
	LastHitTick int
	// Active reports whether Count/LastHitTick are meaningful yet -- false
	// on the zero value and immediately after ResetCombo.
	Active bool
}

// HitResult reports what one ApplyHits call did. Hit is false, and every
// other field its zero value, when no event in that call matched the
// attacking side.
type HitResult struct {
	Hit      bool
	Defender match.Side
	Damage   int
	// GuardDamage is the HitDef's second damage value, kept for guarding.
	GuardDamage  int
	HealthBefore int
	HealthAfter  int
	ComboCount   int
	// TypeNone is set for a hit whose type is none for the defender's stance: its
	// hit result is negative (-1, or -2 when it was guarded), so it takes no life,
	// power or combo, and a guarded one no guard either (char.go:11507-11516).
	TypeNone bool
}

// ApplyHits applies every hit event in events attributed to attacker to
// state, using hitDef's raw "damage" parameter, at the given tick.
// hitdetect.Detect checks both attack directions in one call; a caller
// invokes ApplyHits once per attacking side, passing that side's own
// currently active HitDef controller.
//
// Multiple events against the same defender in one call (several
// overlapping Clsn box pairs from the same attack) count as a single
// landed hit, not one hit per pair -- see this package's own decision
// record. combo is the defender's combo state entering this tick;
// comboWindow is the number of ticks since the last hit within which a
// further hit continues the same combo rather than starting a fresh one
// at count 1. Health never drops below zero.
//
// Returns the updated MatchState, the defender's updated ComboState, and
// the HitResult -- state and combo are returned unchanged, and a zero
// HitResult, when no event in events matches attacker.
func ApplyHits(
	state match.MatchState,
	events []hitdetect.HitEvent,
	attacker match.Side,
	hitDef DamageParams,
	combo ComboState,
	tick, comboWindow int,
) (match.MatchState, ComboState, HitResult) {
	defender, landed := findLandedHit(events, attacker)
	if !landed {
		return state, combo, HitResult{}
	}

	healthAfter, newCombo, hit := ApplyHit(state.Fighter(defender).Health, hitDef, combo, tick, comboWindow)
	state.Fighters[defender].Health = healthAfter
	hit.Defender = defender
	return state, newCombo, hit
}

// ApplyHit is ApplyHits for a defender known only by its health, whichever
// slot it holds: the health after the hit (never below zero), the advanced
// combo and the HitResult, whose Defender is left unset.
func ApplyHit(health int, hitDef DamageParams, combo ComboState, tick, comboWindow int) (int, ComboState, HitResult) {
	damage, guardDamage := Damages(hitDef)
	if hitDef.Guarded {
		damage = guardDamage
	}

	healthAfter := health - damage
	if healthAfter < 0 {
		healthAfter = 0
	}

	newCombo := advanceCombo(combo, tick, comboWindow)

	return healthAfter, newCombo, HitResult{
		Hit:          true,
		Damage:       damage,
		GuardDamage:  guardDamage,
		HealthBefore: health,
		HealthAfter:  healthAfter,
		ComboCount:   newCombo.Count,
	}
}

// ResetCombo returns a fresh, inactive ComboState -- the caller's own
// signal (e.g. it determined the defender's state changed to a recovered/
// non-hit one) that any in-progress combo has ended, independent of the
// time-based window ApplyHits enforces on its own.
func ResetCombo() ComboState {
	return ComboState{}
}

// findLandedHit reports the defender of the first event in events
// attributed to attacker, and whether one was found at all. A plain
// linear scan with an early return -- no set/map -- since a call is
// already scoped to one attacker and stops at the first match.
func findLandedHit(events []hitdetect.HitEvent, attacker match.Side) (match.Side, bool) {
	for _, e := range events {
		if e.Attacker == attacker {
			return e.Defender, true
		}
	}
	return 0, false
}

// Damages is the hit and guard damage of hitDef, each scaled by its
// Multiplier (computeDamage, char.go:8889-8917).
func Damages(hitDef DamageParams) (hit, guard int) {
	if hitDef.ZeroMultiplier {
		return 0, 0
	}
	hit, guard = parseDamage(hitDef)
	return scaledDamage(hit, hitDef.Multiplier), scaledDamage(guard, hitDef.Multiplier)
}

// scaledDamage is computeDamage's scaling (char.go:8889-8917): damage times
// mul, at least 1 when positive, rounded; mul 0 leaves damage as it is.
func scaledDamage(damage int, mul float64) int {
	if mul == 0 || damage == 0 {
		return damage
	}
	d := float64(damage) * mul
	if d > 0 && d < 1 {
		d = 1
	}
	return int(math.Round(d))
}

// parseDamage reads hitDef's Damage field as "hit[, guard]" (MUGEN 1.1 and
// Ikemen GO). Each value that is missing or not a valid integer falls back
// to DefaultDamage independently, so "15" and "15," give guard damage 0.
func parseDamage(hitDef DamageParams) (hit, guard int) {
	first, second := hitDef.Damage, ""
	if i := strings.IndexByte(first, ','); i >= 0 {
		first, second = first[:i], first[i+1:]
	}
	return atoiOrDefaultDamage(first), atoiOrDefaultDamage(second)
}

func atoiOrDefaultDamage(raw string) int {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		// Atoi allocates its error: keep the hit path allocation-free.
		return DefaultDamage
	}
	if strings.IndexFunc(raw, func(r rune) bool { return (r < '0' || r > '9') && r != '-' && r != '+' && r != '.' }) >= 0 {
		return DefaultDamage // ParseFloat allocates its error: keep the hit path allocation-free
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return DefaultDamage
	}
	return int(value) // truncated, as Ikemen GO's evalI
}

// advanceCombo returns combo advanced by one more landed hit at tick: a
// fresh count of 1 if combo wasn't active yet or the window since its last
// hit already lapsed, otherwise its count incremented by one.
func advanceCombo(combo ComboState, tick, comboWindow int) ComboState {
	if !combo.Active || tick-combo.LastHitTick > comboWindow {
		return ComboState{Count: 1, LastHitTick: tick, Active: true}
	}
	return ComboState{Count: combo.Count + 1, LastHitTick: tick, Active: true}
}

// Defaults for the HitDef parameters ParseHitDef reads, from the MUGEN 1.1
// state-controller documentation: pausetime 0,0; ground.hittime 0;
// ground.slidetime 0; air.hittime 20; animtype Light; ground.type High;
// air.type = ground.type.
const (
	animTypeBack       = 3
	animTypeUp         = 4
	defaultAirHitTime  = 20
	defaultDownHitTime = 20
	defaultGroundType  = 1
	// Ikemen GO's HitDef defaults (char.go:730-885, HitDef.reset): yaccel
	// 0.35, fall.yvelocity -4.5, fall.recover on, fall.recovertime 4.
	defaultYAccel          = 0.35
	defaultFallYVelocity   = -4.5
	defaultFallRecoverTime = 4
)

// HitDefParams is the subset of a HitDef controller's parameters that drive
// hit pause and the defender's get-hit variables. AnimType and the two
// types carry MUGEN's numeric codes (animtype Light=0, Medium=1, Hard=2,
// Back=3, Up=4, DiagUp=5; type None=0, High=1, Low=2, Trip=3), the values
// GetHitVar reports. combat does not import evaluator: the root package
// maps this to evaluator.GetHit.
type HitDefParams struct {
	// PauseTime is {attacker freeze, defender shake} in ticks.
	PauseTime       [2]int
	GroundHitTime   int
	GroundSlideTime int
	AirHitTime      int
	AnimType        int
	GroundType      int
	AirType         int
	// AirAnimType and FallAnimType are air.animtype and fall.animtype, with
	// Ikemen GO's defaults (char.go:958-967), in the same codes as AnimType.
	AirAnimType, FallAnimType int
	// GroundVelocityY and AirVelocityY are the y of ground.velocity and
	// air.velocity, in the content's units (Y down); GroundVelocityX and
	// AirVelocityX their x, toward the attacker's front.
	GroundVelocityY, AirVelocityY float64
	GroundVelocityX, AirVelocityX float64
	// DownVelocityX and DownVelocityY are down.velocity, air.velocity where it is not written
	// (char.go:953-954), DownHitTime down.hittime and DownBounce down.bounce: what a hit gives a
	// fighter lying on the ground.
	DownVelocityX, DownVelocityY float64
	DownHitTime                  int
	DownBounce                   bool
	// YAccel is the defender's gravity while it is knocked about (yaccel).
	YAccel float64
	// GroundFall and AirFall are fall and air.fall; air.fall follows fall when
	// absent (Ikemen GO finalizeParams).
	GroundFall, AirFall bool
	// ForceStand and ForceCrouch are forcestand and forcecrouch: the defender's
	// state type is made standing or crouching before the get-hit change.
	// forcestand defaults to whether ground.velocity has a y component,
	// forcecrouch to false (char.go:972-973).
	ForceStand, ForceCrouch bool
	// MissOnOverride is missonoverride: 1 for any value but 0, 0, or -1 when not written.
	// See MissesOverride.
	MissOnOverride int
	// NumHits is numhits: the hits the HitDef counts for the combo and the
	// hits received (1 by default, char.go:820, 12084-12085).
	NumHits int
	// FallYVelocity, FallRecover and FallRecoverTime are fall.yvelocity,
	// fall.recover and fall.recovertime.
	FallYVelocity float64
	// FallXVelocity is fall.xvelocity when HasFallXVelocity (absent, the fall
	// keeps the x velocity: Ikemen GO's NaN); FallDamage and FallKill are
	// fall.damage and fall.kill (defaults 0 and true, char.go:846-851).
	FallXVelocity    float64
	HasFallXVelocity bool
	FallDamage       int
	FallKill         bool
	// FallEnvShakeTime, Freq, Ampl and Phase are fall.envshake.* (time 0,
	// freq 60, ampl -4, phase 0 by default, char.go:852-855).
	FallEnvShakeTime                   int
	FallEnvShakeFreq, FallEnvShakeAmpl float64
	FallEnvShakePhase                  float64
	// HasFallEnvShakePhase is that the phase is written: else the phase is left to the frequency when the shake runs (EnvShake.ShakePhase).
	HasFallEnvShakePhase bool
	FallRecover          bool
	FallRecoverTime      int
	// EnvShake is envshake.*, the shake the hit itself gives (v1.0.0, char.go:638-645,
	// 769-773, 11678-11690).
	EnvShake EnvShake
	// DownRecoverTime is down.recovertime, -1 when absent (the defender\'s
	// data.liedown.time then applies).
	DownRecoverTime int
	// DownRecover is down.recover, true by default: the defender can shorten
	// its lie-down by pressing a key.
	DownRecover bool
	// ForceNoFall is forcenofall: the fighter hit forgets that it was falling.
	ForceNoFall bool
	// GuardFlag is guardflag: how the HitDef can be guarded (GuardHigh
	// standing, GuardLow crouching, GuardAir in the air; M is high and low).
	GuardFlag int32
	// HitFlag is hitflag (HitHigh...HitPlus), "MAF" by default
	// (char.go:809-830).
	HitFlag int32
	// GuardPauseTime is guard.pausetime (pausetime by default);
	// GuardHitTime, GuardSlideTime and GuardCtrlTime are guard.hittime,
	// guard.slidetime and guard.ctrltime, -1 when absent (the engine chains
	// their defaults, char.go:935-946); AirGuardCtrlTime likewise.
	GuardPauseTime                              [2]int
	GuardHitTime, GuardSlideTime, GuardCtrlTime int
	AirGuardCtrlTime                            int
	// GuardVelocityX is guard.velocity (ground.velocity x by default);
	// AirGuardVelocityX/Y airguard.velocity (air.velocity times 1.5 and 0.5).
	GuardVelocityX                       float64
	AirGuardVelocityX, AirGuardVelocityY float64
	// GetPower and GivePower are getpower and givepower, {on hit, on guard}:
	// the power the attacker and the defender get. HasGetPower and
	// HasGivePower tell the first value is written; without it the default is
	// the damage times a constant of the attacker (char.go:1013-1044), which
	// the caller fills in. An absent second value is half the first.
	GetPower, GivePower [2]int
	// Score is what a hit gives the side of the attacker and that of the defender, 0 for a value that is not written
	// (hitDef.score, v1.0.0, char.go:674, 784).
	Score                     [2]float32
	HasGetPower, HasGivePower bool
	// RedLife is redlife, {on hit, on guard}: the red life the hit takes, each
	// value written when its Has is set (bytecode.go:8576-8580); the others are the
	// damage's share by default.lifetoredlifemul (char.go:1037-1040).
	RedLife    [2]int
	HasRedLife [2]bool
	// DizzyPoints is what a hit takes off the dizzy points and GuardPoints a guard off the guard points, Unwritten
	// for the damage's share by the constants of the attacker (v1.0.0, char.go:940-957).
	DizzyPoints, GuardPoints int
	// Kill is kill (true by default): a hit with kill 0 leaves one life.
	Kill bool
	// GuardKill is guard.kill (true by default).
	GuardKill bool
	// HitID is the HitDef's id, the one NumTarget(id) filters on.
	HitID int
	// ChainID is chainid, the id the fighter's last hit must have, and NoChainID nochainid,
	// the ids it must not have when this attacker gave it; -1 for none (char.go:826-828).
	ChainID   int
	NoChainID [8]int
	// AirJuggle is air.juggle, the juggle points a projectile costs (char.go:1080-1086).
	AirJuggle int
	// UnhittableTime is unhittabletime, the ticks a hit makes the attacker and the defender
	// unhittable, the tick of the hit counted; a value left out is Unwritten, for the engine,
	// which reads the attr, to fill (char.go:1062-1078).
	UnhittableTime [2]int
	// MinDist and MaxDist are mindist and maxdist, how near and how far from the attacker the
	// hit leaves the defender, x before it, y down, each with whether it is written; snap writes both
	// (char.go:1046-1054).
	MinDist, MaxDist       [2]float64
	HasMinDist, HasMaxDist [2]bool
	// Snap and HasSnap are snap as written: ParseHitDefAt turns each written part into mindist and maxdist (char.go:966-974),
	// and nothing reads them after that.
	Snap    [2]float64
	HasSnap [2]bool
	// P1StateNo and P2StateNo are the states the attacker and the defender
	// enter on a hit, the defender in the attacker's states; -1 for none
	// (char.go:809-810). P1Facing and P2Facing turn them: -1 turns the
	// attacker, 1 faces the defender to the attacker and -1 away; 0 leaves
	// them.
	P1StateNo, P2StateNo int
	P1Facing, P2Facing   int
	// P2GetP1State is p2getp1state as it is written, nil when it is not: the defender then gets the
	// attacker's states if p2stateno is written (v1.0.0, bytecode.go:7664-7668). See GetsStatesOfAttacker.
	// It is a pointer so that nil, the zero value, leaves the recorded digests as they are.
	P2GetP1State *bool
	// P1SprPriority is the draw priority the hit gives the attacker, p1sprpriority or DOS
	// Mugen's sprpriority, nil when neither is written; P2SprPriority the one it gives the
	// defender, 0 by default (char.go:807-808, compiler_functions.go:1918-1931).
	P1SprPriority *int
	P2SprPriority int
	// Attr is the HitDef's attr as the evaluator encodes it, set by the
	// engine (ParseHitDef leaves it 0), for HitOverride.
	Attr int32
	// CornerPushVelOff is the ground, air, down, guard and airguard .cornerpush.veloff as written, with
	// HasCornerPushVelOff telling which are written: CornerPush gives the defaults of the others.
	CornerPushVelOff    [5]float64
	HasCornerPushVelOff [5]bool
	// IkemenStates is that the states that ran the HitDef are an Ikemen GO character's, whose defaults it takes: the guard
	// times and the corner push distance (stWgi in the HitDef controller, v1.0.0, char.go:880, 923, 3679-3685). The one
	// that reads the HitDef sets it, from what it kept when the controller ran; ParseHitDef leaves it false.
	IkemenStates bool
	// unset is what the HitDef has not written among the values that no sentinel can stand for: ParseHitDefAt derives them.
	unset unsetFlags
}

// unsetFlags tells which of the boolean values derived from others the HitDef left out.
type unsetFlags struct{ forceStand, airFall bool }

// CornerPush is the five corner push distances of the HitDef
// (ground, air, down, guard, airguard), their absent distances filled as Ikemen GO
// does when it finishes the HitDef (v1.0.0, char.go:919-933), by the version of the
// states that ran it (IkemenStates): an attack in the air (airAttr) has none. On the
// ground a MUGEN character takes 1.3 times guard.velocity, an Ikemen GO one the
// ground velocity. The other groups take the ground's. The numbers are float32.
// v1.0.0 has no multiplier parameter: the multiplier is the default of the version of the one that pushes, as it
// pushes (posUpdate, char.go:9746-9761).
func (p HitDefParams) CornerPush(airAttr bool) (off [5]float64) {
	off = p.CornerPushVelOff
	if !p.HasCornerPushVelOff[0] {
		switch {
		case airAttr:
			off[0] = 0
		case p.IkemenStates:
			off[0] = float64(float32(p.GroundVelocityX))
		default:
			off[0] = float64(float32(p.GuardVelocityX) * float32(1.3))
		}
	}
	for i := 1; i < len(off); i++ {
		if !p.HasCornerPushVelOff[i] {
			off[i] = off[0]
		}
	}
	return off
}

// GetsStatesOfAttacker reports whether the defender is put in the states of the attacker, for p2stateno and for the
// common get-hit states of a hit that is not guarded, and not in its own (p2getp1state, v1.0.0, char.go:10973-10976,
// 12571-12573). Writing p2stateno makes it true, and a p2getp1state written after it is its own.
func (p HitDefParams) GetsStatesOfAttacker() bool {
	if p.P2GetP1State != nil {
		return *p.P2GetP1State
	}
	return p.P2StateNo >= 0
}

// MissesOverride reports whether the hit misses a fighter whose HitOverride catches it: with
// missonoverride 1, and by default when the HitDef, not a projectile's, puts either fighter in a
// state of its own (Ikemen GO v1.0.0, char.go:10930-10935).
func (p HitDefParams) MissesOverride(projectile bool) bool {
	if p.MissOnOverride != -1 {
		return p.MissOnOverride == 1
	}
	return !projectile && (p.P1StateNo >= 0 || p.P2StateNo >= 0)
}

// cornerPushKeys are the parameters of the corner push groups, in the order of
// HitDefParams.CornerPushVelOff.
var cornerPushKeys = [5]string{"ground.cornerpush.veloff", "air.cornerpush.veloff", "down.cornerpush.veloff", "guard.cornerpush.veloff", "airguard.cornerpush.veloff"}

// ParseHitDef reads a HitDef controller's raw, lower-cased parameter map
// (as character/cns stores it). Every value must be a plain integer or a
// known enum name; anything else -- a missing parameter, or an expression
// such as "var(0)" -- falls back to that parameter's default, the same
// stance parseDamage takes (documented divergence: MUGEN evaluates
// expressions here, see .vibe/decisions/018). Allocation-free: it runs on
// the hit path of the per-tick hot loop.
func ParseHitDef(params map[string]string) HitDefParams {
	return ParseHitDefAt(params, 1)
}

// Unwritten stands for an integer value the HitDef does not write. ParseHitDefAt replaces it but in UnhittableTime, DizzyPoints
// and GuardPoints, which the engine fills from the attr and the damage.
const Unwritten = math.MinInt

// HalfPower is the power on guard when only the one on hit is given
// (char.go:1043-1044).
func HalfPower(onHit int) int { return int(float32(onHit) * 0.5) }

// The guardflag bits (Ikemen GO HF_H, HF_L, HF_A).
const (
	GuardHigh int32 = 1 << iota
	GuardLow
	GuardAir
)

// The hitflag letters (Ikemen GO HF_*, hitFlagMask, bytecode.go:142-167).
const (
	HitHigh int32 = 1 << iota
	HitLow
	HitAir
	HitFall
	HitDown
	HitP
	HitMinus
	HitPlus
)

// hitFlag is hitFlagMask for hitflag, "MAF" when not written.
func hitFlag(raw string, written bool) int32 {
	if !written {
		raw = "MAF"
	}
	flags, _ := ParseFlags(raw)
	return flags
}

// ParseFlags is the letters of a hitflag or a guardflag; ok is false when one of them is none, the others being read
// all the same.
func ParseFlags(raw string) (flags int32, ok bool) {
	ok = true
	for _, c := range raw {
		switch c {
		case 'H', 'h':
			flags |= HitHigh
		case 'L', 'l':
			flags |= HitLow
		case 'M', 'm':
			flags |= HitHigh | HitLow
		case 'A', 'a':
			flags |= HitAir
		case 'F', 'f':
			flags |= HitFall
		case 'D', 'd':
			flags |= HitDown
		case 'P', 'p':
			flags |= HitP
		case '-':
			flags |= HitMinus
		case '+':
			flags |= HitPlus
		default:
			ok = false
		}
	}
	return flags, ok
}

// HitFlagAllows reports whether a HitDef of this hitflag can hit a fighter
// of state type stateType (S, C, A or L) whose hit state is hitTmp (Ikemen
// GO's hittmp: 0 not hit, 1 hit, 2 hit and falling), as char.go:11100-11118
// checks it.
func HitFlagAllows(flag int32, stateType byte, hitTmp int) bool {
	switch {
	case flag&HitHigh == 0 && stateType == 'S',
		flag&HitLow == 0 && stateType == 'C',
		flag&HitAir == 0 && stateType == 'A',
		flag&HitDown == 0 && stateType == 'L':
		return false
	case flag&HitFall == 0 && hitTmp >= 2:
		return false
	case flag&HitMinus != 0 && hitTmp > 0:
		return false
	case flag&HitPlus != 0 && hitTmp <= 0:
		return false
	}
	return true
}

// ParseGuardFlag is hitFlagMask (bytecode.go:142-167) for the guard letters.
func ParseGuardFlag(raw string) int32 {
	var f int32
	for _, c := range raw {
		switch c {
		case 'H', 'h':
			f |= GuardHigh
		case 'L', 'l':
			f |= GuardLow
		case 'M', 'm':
			f |= GuardHigh | GuardLow
		case 'A', 'a':
			f |= GuardAir
		}
	}
	return f
}

// velocityXRaw is the x part of a velocity parameter as written.
func velocityXRaw(raw string) string {
	x, _, _ := strings.Cut(raw, ",")
	return x
}

// velocityYRaw is the y part of an "x, y" or "x, y, z" velocity parameter as written.
func velocityYRaw(raw string) string {
	_, rest, _ := strings.Cut(raw, ",")
	y, _, _ := strings.Cut(rest, ",")
	return y
}

// parseFloatOr parses s as a decimal number, returning def when s is empty or
// not one. The empty check comes first so that a missing parameter, the common
// case, never reaches strconv's allocating error path.
func parseFloatOr(s string, def float64) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return def
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return def
	}
	return v
}

// parseFloatWritten reads a number, written false when it is absent or not one.
func parseFloatWritten(s string) (v float64, written bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// attackerSprPriority is HitDefParams.P1SprPriority.
func attackerSprPriority(params map[string]string) *int {
	raw, written := params["p1sprpriority"]
	if !written {
		raw, written = params["sprpriority"]
	}
	if !written {
		return nil
	}
	priority := parseIntOr(raw, 0)
	return &priority
}

// parseIntOr parses s as a decimal integer (optional sign, surrounding
// space allowed), returning def when s is empty or not one -- an
// expression, for instance. Hand-rolled rather than strconv.Atoi, whose
// error path allocates a *NumError on every missing or non-literal value.
func parseIntOr(s string, def int) int {
	s = strings.TrimSpace(s)
	neg := false
	if s != "" && (s[0] == '-' || s[0] == '+') {
		neg = s[0] == '-'
		s = s[1:]
	}
	if s == "" {
		return def
	}
	// A decimal value is truncated, as Ikemen GO's evalI does: an expression
	// evaluated when the HitDef ran may give one, of any number of digits.
	if whole, _, found := strings.Cut(s, "."); found {
		s = whole
	}
	if s == "" {
		return 0
	}
	// Up to 9 digits cannot overflow an int on any target (WASM is 32-bit
	// ints in some toolchains); a longer value is not a sane tick count.
	if len(s) > 9 {
		return def
	}
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return def
		}
		n = n*10 + int(s[i]-'0')
	}
	if neg {
		return -n
	}
	return n
}

// firstLetter returns the upper-cased first non-space ASCII letter of s, or
// 0 when there is none. The enum parameters are decided from that letter
// alone (see .vibe/decisions/018: unverified against Ikemen GO's source).
func firstLetter(s string) byte {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == ' ' || c == '\t' {
			continue
		}
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		return c
	}
	return 0
}

// animTypeCode maps an animtype to MUGEN's code from its first letter,
// case-insensitive (L 0, M 1, H 2, B 3, U 4, D 5), Light (0) when missing
// or unknown. "Heavy", as real characters (kfm.cns) write it, is H = Hard.
func animTypeCode(s string) int {
	switch firstLetter(s) {
	case 'M':
		return 1
	case 'H':
		return 2
	case 'B':
		return 3
	case 'U':
		return 4
	case 'D':
		return 5
	default:
		return 0
	}
}

// hitTypeCode maps a ground.type/air.type to MUGEN's code from its first
// letter, case-insensitive (N 0, H 1, L 2, T 3), def when missing or unknown.
func hitTypeCode(s string, def int) int {
	switch firstLetter(s) {
	case 'N':
		return 0
	case 'H':
		return 1
	case 'L':
		return 2
	case 'T':
		return 3
	default:
		return def
	}
}

// atScale is a default length of the common space in a space of ratio scl: v /
// scl in float32, v itself for 1.
func atScale(v, scl float64) float64 {
	if scl == 1 {
		return v
	}
	return float64(float32(v) / float32(scl))
}

// DefaultYAccel is yaccel as a get-hit variable starts, before any hit, and as a HitDef
// not giving it has it (GetHitVar.reset, char.go:1214-1216), in the units of a character
// whose origin scale is originLs.
func DefaultYAccel(originLs float64) float64 { return atScale(defaultYAccel, originLs) }

// DefaultFallYVelocity is the same for fall.yvelocity (v1.0.0, char.go:1141).
func DefaultFallYVelocity(originLs float64) float64 { return atScale(defaultFallYVelocity, originLs) }

// scorePair reads score's "attacker[, defender]", 0 for a value that is not a number and omitted's for a defender's that is left out.
func scorePair(raw string, omitted [2]float32) [2]float32 {
	first, second, hasSecond := strings.Cut(raw, ",")
	pair := [2]float32{scoreOf(first), omitted[1]}
	if hasSecond {
		pair[1] = scoreOf(second)
	}
	return pair
}

func scoreOf(raw string) float32 {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	value, err := strconv.ParseFloat(raw, 32)
	if err != nil {
		return 0
	}
	return float32(value)
}

// EnvShake is the envshake.* parameters of a HitDef: Time 0 when it asks for no shake, Freq 60,
// Ampl -4 and Mul 1 by default, HasPhase false when the phase is left to the frequency.
type EnvShake struct {
	Time, Ampl       int
	Freq, Phase, Mul float64
	Dir              float64
	HasPhase         bool
}
