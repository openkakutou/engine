package differential

import (
	"fmt"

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
	// ticksPerSecond is the ticks of a second of the round clock.
	ticksPerSecond = 60
)

// RunEngine plays the match's script through the engine's round runner (the
// team runner for a team match) and returns one frame per tick, compared with
// Ikemen GO's gameTime of the same number. A replay gives one script frame to
// each frame of the real program (ReplayFile.Update, netplay.go:1257-1280), and a
// tick reads the one of its first frame: script frame k-1 for tick k, and further
// on after a KO, whose slow motion takes several frames to a tick. The run stops
// with the script, or one tick after the match's end, which the real program still
// plays (runNextRound, system.go:4500-4504, then action before the loop ends).
//
// A one-on-one match plays with the horizontal camera of its stage (matchCamera): the
// fighters stay between its screen edges, which follow them as the game's do.
//
// A team match plays the camera as a one-on-one one does.
func RunEngine(m Match, referenceDir string) ([]Frame, error) {
	if m.IsTeam() {
		return runTeamEngine(m, referenceDir)
	}
	programs, err := loadPrograms(m, referenceDir)
	if err != nil {
		return nil, err
	}
	runner, err := engine.NewRoundRunner(programs, startingFighters(m, programs), roundTimer(m), m.Timings.round(), m.Seed)
	if err != nil {
		return nil, err
	}
	// The match ends when a side has won the rounds it is played to: a drawn round
	// (a double KO) awards no win, and the real program plays another round.
	rounds := max(m.Rounds, 1)
	progress, err := round.NewProgress(2*rounds - 1)
	if err != nil {
		return nil, err
	}
	runner.EndsMatch = func(result round.RoundResult) bool {
		decided, _ := progress.RecordRoundResult(result).MatchOutcome()
		return decided
	}
	for i, level := range m.AI {
		if level > 0 {
			runner.Runtimes[i].Context.AILevel = float64(level)
			runner.Runtimes[i].JamAI = true
		}
	}
	for i, life := range [2]int{m.P1Life, m.P2Life} {
		if life > 0 {
			runner.State.Fighters[i].Health = life
			runner.Runtimes[i].Context.Health = life
		}
	}
	bounds := stage.StageBoundaries{Left: m.LeftBound, Right: m.RightBound}
	drawForMusic(m, &runner.State.RandSeed)

	camera := matchCamera{stage: m.Camera}
	frames := make([]Frame, 0, len(m.Script))
	matchOver := false
	line := 0
	for tick := 1; line < len(m.Script) && !matchOver; tick++ {
		if runner.Over {
			progress = progress.RecordRoundResult(runner.Decided)
			matchOver, _ = progress.MatchOutcome()
			runner.Over = false
			if !matchOver {
				if err := runner.NextRound(); err != nil {
					return nil, fmt.Errorf("tick %d: %w", tick, err)
				}
				camera = camera.nextRound()
				drawForMusic(m, &runner.State.RandSeed)
			}
		}
		inputs := [2]input.TickInput{m.Script[line][0], m.Script[line][1]}
		err := runner.Step(inputs, engine.TickConfig{Bounds: &bounds, HomeSide: 1, ViewLimits: camera.limits(), Screen: camera.screen(), Camera: camera.view(), FollowCamera: func(targets [match.MaxPlayers]engine.CameraTarget) [2]float64 {
			camera.follow(targets)
			return camera.screen()
		}})
		if err != nil {
			return nil, fmt.Errorf("tick %d: %w", tick, err)
		}
		line += runner.Frames
		if line > len(m.Script) {
			break // the replay ends inside this tick, which the recording lacks
		}
		frames = append(frames, snapshot(tick, runner.Clock.State(), runner.Runtimes))
	}
	return frames, nil
}

// roundTimer is the ticks of the match's round clock.
func roundTimer(m Match) int {
	if m.Time == 0 {
		return unlimitedTimer
	}
	return m.Time * ticksPerSecond
}

// drawForMusic takes the random number Ikemen GO draws as it starts the
// stage's music at the beginning of a round (Match.StageMusic).
func drawForMusic(m Match, seed *int32) {
	if !m.StageMusic {
		return
	}
	draw := evaluator.Context{RandSeed: *seed}
	evaluator.RandomRange(&draw, 0, 0)
	*seed = draw.RandSeed
}

func loadPrograms(m Match, referenceDir string) ([2]engine.FighterProgram, error) {
	var programs [2]engine.FighterProgram
	for i, def := range [2]string{m.P1, m.P2} {
		prog, err := loadProgram(m, def, referenceDir, engine.LoadFighterProgram)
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

func loadProgram(m Match, def, referenceDir string, load programLoader) (engine.FighterProgram, error) {
	path, err := m.characterPath(def, referenceDir)
	if err != nil {
		return engine.FighterProgram{}, err
	}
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
	prog.CommonAnims = commonAnims()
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
	return match.FighterState{Side: side, Position: match.Position{X: prog.StartX(x)}, Facing: facing, Health: life}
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

// dumpedAnimElem is the animation element Ikemen GO's dump reports: its Lua
// animElemNo(0) is the trigger AnimElemNo(-1) (script.go:8059-8060), the
// element of the tick before, the last one on the first tick of the loop's
// first element (anim.go:636-651).
func dumpedAnimElem(ctx evaluator.Context) int {
	return triggerInt(ctx, "AnimElemNo(-1)")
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
