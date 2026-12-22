package evaluator

import "testing"

// system.go:3259-3273: a timed round reads the ticks left and the ticks the
// timer has counted; an untimed one reads -1 left.
func TestEval_TimeRemainingAndElapsed_ReadTheRoundTimer(t *testing.T) {
	ctx := Context{RoundTimer: 150, RoundTimerMax: 600}
	checkTriggers(t, ctx, map[string]float64{"timeremaining": 150, "timeelapsed": 450})
	untimed := Context{}
	checkTriggers(t, untimed, map[string]float64{"timeremaining": -1, "timeelapsed": 0})
}

// bytecode.go:3920-3921, system.go:2695-2698: the round's tick count, 0 on its
// first tick; PauseTime is the pause holding the fighter (char.go:6278-6286).
func TestEval_RoundTimeAndPauseTime_ReadTheTickAndTheHoldingPause(t *testing.T) {
	ctx := Context{GameTime: 1, PauseTrigger: 7}
	checkTriggers(t, ctx, map[string]float64{"roundtime": 0, "pausetime": 7})
	ctx.GameTime = 43
	checkTriggers(t, ctx, map[string]float64{"roundtime": 42})
}

func TestEval_GameVar_ReadsThePausesTheMatchIsIn(t *testing.T) {
	ctx := Context{PauseTime: 5, SuperTime: 9}
	checkTriggers(t, ctx, map[string]float64{"gamevar(pausetime)": 5, "gamevar(superpausetime)": 9, "gamevar(persistlife)": 0})
}

func TestEval_GameOption_ReadsTheTurnsRecovery(t *testing.T) {
	ctx := Context{Team: TeamInfo{TurnsRecoveryBase: 5, TurnsRecoveryBonus: 27.5, LifeShare: true}}
	checkTriggers(t, ctx, map[string]float64{
		"gameoption(options.turns.recovery.base)":  5,
		"gameoption(options.turns.recovery.bonus)": 27.5,
		"gameoption(options.team.lifeshare)":       1,
		"gameoption(options.something.else)":       0,
	})
}

// compiler.go:4461, bytecode.go:2165-2172: float() keeps a division from
// truncating; round() rounds half up to the places given, as a float.
func TestEval_FloatAndRound_FollowIkemenGO(t *testing.T) {
	checkTriggers(t, Context{}, map[string]float64{
		"float(3) / 4":      0.75,
		"3 / 4":             0,
		"round(68.75, 0)":   69,
		"round(66.4, 0)":    66,
		"round(2.5, 0)":     3,
		"round(-2.5, 0)":    -2,
		"round(1234.5, -1)": 1230,
	})
}

// system.go:1892-1903, 3249: GameTime is the match's ticks run so far; the
// counter goes up after the fighters have acted, so the first tick reads 0.
func TestEval_GameTime_IsZeroOnTheFirstTickAndCountsTheTicksRun(t *testing.T) {
	ctx := Context{GameTime: 1}
	checkTriggers(t, ctx, map[string]float64{"gametime": 0})
	ctx.GameTime = 234
	checkTriggers(t, ctx, map[string]float64{"gametime": 233, "gametime%2": 1})
}
