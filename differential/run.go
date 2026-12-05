package differential

import (
	"fmt"
	"path/filepath"

	"github.com/openkakutou/character"
	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/stage"
)

const (
	// defaultLife is a fighter's life when its constants give none.
	defaultLife = 1000
	// unlimitedTimer is a round timer that never runs out.
	unlimitedTimer = 999_999
)

// RunEngine plays the match's script through the engine's round runner (the
// team runner for a team match) and returns one frame per tick: tick k reads
// script frame k-1 and is compared with Ikemen GO's gameTime k. The run stops
// early when the round ends.
//
// Known limit: the screen edges are unset, so the stage bounds stand in for
// them (Ikemen GO's camera is not modelled here).
func RunEngine(m Match, referenceDir string) ([]Frame, error) {
	if m.IsTeam() {
		return runTeamEngine(m, referenceDir)
	}
	programs, err := loadPrograms(m, referenceDir)
	if err != nil {
		return nil, err
	}
	runner, err := engine.NewRoundRunner(programs, startingFighters(m, programs), unlimitedTimer, m.Timings.round(), m.Seed)
	if err != nil {
		return nil, err
	}
	// A one-round match ends with the round's decision.
	runner.EndsMatch = func(round.RoundResult) bool { return true }
	bounds := stage.StageBoundaries{Left: m.LeftBound, Right: m.RightBound}

	frames := make([]Frame, 0, len(m.Script))
	for tick := 1; tick <= len(m.Script) && !runner.Over; tick++ {
		inputs := [2]input.TickInput{m.Script[tick-1][0], m.Script[tick-1][1]}
		err := runner.Step(inputs, engine.TickConfig{Bounds: &bounds})
		if err != nil {
			return nil, fmt.Errorf("tick %d: %w", tick, err)
		}
		frames = append(frames, snapshot(tick, runner.Clock.State(), runner.Runtimes))
	}
	return frames, nil
}

func loadPrograms(m Match, referenceDir string) ([2]engine.FighterProgram, error) {
	var programs [2]engine.FighterProgram
	for i, def := range [2]string{m.P1, m.P2} {
		prog, err := loadProgram(def, referenceDir, engine.LoadFighterProgram)
		if err != nil {
			return programs, err
		}
		programs[i] = prog
	}
	return programs, nil
}

// programLoader is one of the engine's loaders of a fighter's program:
// LoadFighterProgram, LoadTagFighterProgram...
type programLoader func(ch *character.Character, defPath string, searchDirs ...string) (engine.FighterProgram, []string, error)

func loadProgram(def, referenceDir string, load programLoader) (engine.FighterProgram, error) {
	path := filepath.Join(referenceDir, def)
	ch, err := character.Load(path)
	if err != nil {
		return engine.FighterProgram{}, fmt.Errorf("loading %s: %w", def, err)
	}
	prog, missing, err := load(ch, path, referenceDir)
	if err != nil {
		return prog, fmt.Errorf("loading the states of %s: %w", def, err)
	}
	if len(missing) != 0 {
		return prog, fmt.Errorf("%s: state files not found: %v", def, missing)
	}
	return prog, nil
}

func startingFighters(m Match, programs [2]engine.FighterProgram) [2]match.FighterState {
	xs := [2]float64{m.P1X, m.P2X}
	var starts [2]match.FighterState
	for i := range starts {
		starts[i] = startingFighter(programs[i], match.Side(i), xs[i])
	}
	return starts
}

// startingFighter is a fighter at the start of a round: facing the other
// side, with its character's life.
func startingFighter(prog engine.FighterProgram, side match.Side, x float64) match.FighterState {
	facing := match.FacingRight
	if side == match.SideP2 {
		facing = match.FacingLeft
	}
	life := prog.Constants.Lookup("data.life").Int()
	if life <= 0 {
		life = defaultLife
	}
	return match.FighterState{Side: side, Position: match.Position{X: x}, Facing: facing, Health: life}
}

// snapshot is the frame after a tick, in Ikemen GO's conventions.
func snapshot(tick, roundState int, runtimes [2]engine.FighterRuntime) Frame {
	frame := Frame{Tick: tick, RoundState: roundState}
	for i := range runtimes {
		frame.P = append(frame.P, FighterOf(runtimes[i].Context))
	}
	return frame
}

// FighterOf converts a context to Ikemen GO's conventions: the engine's y
// and vertical velocity are positive upward, Ikemen GO's negative; Ikemen
// GO's velocity x is relative to the facing, the engine's is absolute. A
// caller running its own match (the game) builds its frames with it.
func FighterOf(ctx evaluator.Context) Fighter {
	velX := ctx.Velocity.X
	if ctx.Facing == match.FacingLeft {
		velX = 0 - velX
	}
	return Fighter{
		StateNo:     ctx.StateNo,
		Anim:        ctx.Anim,
		AnimElem:    dumpedAnimElem(ctx),
		X:           ctx.Position.X,
		Y:           0 - ctx.Position.Y,
		VelX:        velX,
		VelY:        0 - ctx.Velocity.Y,
		Life:        ctx.Health,
		Power:       ctx.Power,
		Ctrl:        ctx.Ctrl,
		MoveType:    letter(ctx.MoveType),
		StateType:   letter(ctx.StateType),
		MoveContact: triggerInt(ctx, "MoveContact"),
		MoveHit:     triggerInt(ctx, "MoveHit"),
		MoveGuarded: triggerInt(ctx, "MoveGuarded"),
	}
}

// dumpedAnimElem is the animation element Ikemen GO's dump reports. The dump
// runs at the end of the tick's action(), before the animation of that tick
// is stepped (Char.tick, char.go:13050-13062, runs from globalTick at
// tickNextFrame, system.go:2945-2947 and 3239-3241); the engine steps
// AnimElapsed at the end of the tick, so the dump shows the element AnimElapsed
// one tick earlier. The state machine reads the stepped value in both (a
// state leaving on AnimTime = 0 does so on the same tick in the recorded
// traces), so only this reading is shifted. A frozen fighter (pause, super
// pause, hit pause, and a defender's hit shake, which is a hitPauseTime too:
// char.go:13056, 14343) steps no animation in either, and is read as it is.
func dumpedAnimElem(ctx evaluator.Context) int {
	if ctx.AnimElapsed > 0 && !ctx.AnimFrozen {
		ctx.AnimElapsed--
	}
	return triggerInt(ctx, "AnimElemNo(0)")
}

// triggerInt is a trigger's value, so that the dump reads what a state
// machine reads; a trigger that fails to evaluate reads 0.
func triggerInt(ctx evaluator.Context, expr string) int {
	v, err := evaluator.Evaluate(expr, ctx)
	if err != nil {
		return 0
	}
	return v.Int()
}

// letter is a move or state type as a string, "" while unset.
func letter(b byte) string {
	if b == 0 {
		return ""
	}
	return string(b)
}
