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
//
// A match recorded on v1.0.0 plays its five bugs (engine.TickConfig.Ikemen100Bugs), one recorded on
// the nightly the corrected rules, as the game does.
func RunEngine(m Match, referenceDir string) ([]Frame, error) {
	if m.LeftBound >= m.RightBound {
		return nil, fmt.Errorf("the stage of the match is empty (left bound %v, right bound %v)", m.LeftBound, m.RightBound)
	}
	if m.IsTeam() {
		return runTeamEngine(m, referenceDir)
	}
	players, err := loadPlayers(m, referenceDir)
	if err != nil {
		return nil, err
	}
	duel, err := newDuel(m, players)
	if err != nil {
		return nil, err
	}
	frames := make([]Frame, 0, len(m.Script))
	line := 0
	for line < len(m.Script) && !duel.over {
		err := duel.step([2]input.TickInput{m.Script[line][0], m.Script[line][1]})
		if err != nil {
			return nil, err
		}
		line += duel.runner.Frames
		if line > len(m.Script) {
			break // the replay ends inside this tick, which the recording lacks
		}
		frames = append(frames, duel.frame())
	}
	return frames, nil
}

// duel is a one-on-one match being played, one tick after the other.
type duel struct {
	match   Match
	players [2]loaded
	runner  *engine.RoundRunner
	bounds  stage.StageBoundaries
	camera  matchCamera
	tick    int
	// over is set once a side has won the rounds the match is played to, and the tick after played.
	over bool
}

func newDuel(m Match, players [2]loaded) (*duel, error) {
	programs := [2]engine.FighterProgram{players[0].program, players[1].program}
	runner, err := engine.NewRoundRunner(programs, startingFighters(m, programs), roundTimer(m), m.Timings.round(), m.Seed)
	if err != nil {
		return nil, err
	}
	// The match ends when a side has won the rounds it is played to; nobody wins the first drawn round.
	progress, err := round.NewProgress(2*max(m.Rounds, 1) - 1)
	if err != nil {
		return nil, err
	}
	d := &duel{
		match: m, players: players, runner: runner, camera: matchCamera{stage: m.Camera},
		bounds: stage.StageBoundaries{Left: m.LeftBound, Right: m.RightBound},
	}
	runner.Before, runner.EndsMatch = progress, d.endsMatch
	for i := range runner.Runtimes {
		d.startRound(i)
		d.startMatch(i)
	}
	drawForMusic(m, &runner.State.RandSeed)
	return d, nil
}

func (d *duel) endsMatch(result round.RoundResult) bool {
	decided, _ := d.runner.Before.RecordRoundResult(result).MatchOutcome()
	return decided
}

// startRound gives a fighter what match.json sets of it for every round: the computer's level,
// its most life and the max power mode (v1.0.0, system.go:4190-4303).
func (d *duel) startRound(i int) {
	context := &d.runner.Runtimes[i].Context
	context.MaxPowerMode = d.match.MaxPower
	if d.match.AI[i] > 0 {
		context.AILevel = float64(d.match.AI[i])
		d.runner.Runtimes[i].JamAI = true
	}
	lifeMax := [2]int{d.match.P1LifeMax, d.match.P2LifeMax}[i]
	if lifeMax > 0 {
		context.LifeMax = lifeMax
		d.setLife(i, lifeMax)
	}
}

// startMatch gives a fighter what match.json sets of it for the first round: its life and its
// power (system.go:4321-4341).
func (d *duel) startMatch(i int) {
	context := &d.runner.Runtimes[i].Context
	life := [2]int{d.match.P1Life, d.match.P2Life}[i]
	if life > 0 {
		d.setLife(i, life)
	}
	context.Power = context.ClampPower([2]int{d.match.P1Power, d.match.P2Power}[i])
	d.runner.State.Fighters[i].Power = context.Power
}

func (d *duel) setLife(i, life int) {
	d.runner.State.Fighters[i].Health = life
	d.runner.Runtimes[i].Context.Health = life
}

// step plays the next tick, starting the next round when one is over.
func (d *duel) step(inputs [2]input.TickInput) error {
	d.tick++
	if d.runner.Over {
		d.over, _ = d.runner.Progress().MatchOutcome()
		d.runner.Over = false
		if !d.over {
			if err := d.runner.NextRound(); err != nil {
				return fmt.Errorf("tick %d: %w", d.tick, err)
			}
			for i := range d.runner.Runtimes {
				d.startRound(i)
			}
			d.camera = d.camera.nextRound()
			drawForMusic(d.match, &d.runner.State.RandSeed)
		}
	}
	err := d.runner.Step(inputs, engine.TickConfig{Ikemen100Bugs: d.match.onV100(), Bounds: &d.bounds, HomeSide: 1, ViewLimits: d.camera.limits(), Screen: d.camera.screen(), Camera: d.camera.view(), FollowCamera: func(targets [match.MaxPlayers]engine.CameraTarget) [2]float64 {
		d.camera.follow(targets)
		return d.camera.screen()
	}})
	if err != nil {
		return fmt.Errorf("tick %d: %w", d.tick, err)
	}
	return nil
}

// frame is what the trace holds of the tick just played. The one after the match's end has no
// Detail: Ikemen GO has taken the helpers and the explods away before it plays it (chaka-moves-ko).
func (d *duel) frame() Frame {
	frame := Frame{Tick: d.tick, RoundState: d.runner.Clock.State()}
	if !d.over {
		frame.Detail = &Detail{}
		if d.match.Score {
			points := d.runner.State.Score
			frame.Detail.Score = &[2]float64{float64(points[0]), float64(points[1])}
		}
	}
	for i := range d.runner.Runtimes {
		runtime := &d.runner.Runtimes[i]
		frame.P = append(frame.P, FighterOf(runtime.Context))
		if d.over {
			continue
		}
		playerDetail{player: i + 1, runtime: runtime, sounds: d.runner.Last.Sounds[i], held: d.players[i].sounds}.addTo(frame.Detail)
	}
	return frame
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

// loaded is a character as a run needs it: its program and the sounds its file holds.
type loaded struct {
	program engine.FighterProgram
	sounds  map[soundID]bool
}

func loadPlayers(m Match, referenceDir string) ([2]loaded, error) {
	var players [2]loaded
	load := programLoader(engine.LoadFighterProgram)
	if m.Score {
		load = engine.LoadActionFighterProgram
	}
	for i, def := range [2]string{m.P1, m.P2} {
		player, err := loadPlayer(m, def, referenceDir, load)
		if err != nil {
			return players, err
		}
		players[i] = player
	}
	return players, nil
}

// programLoader is one of the engine's loaders of a fighter's program:
// LoadFighterProgram, LoadTagFighterProgram...
type programLoader func(ch *character.Character, defPath string, searchDirs ...string) (engine.FighterProgram, []string, error)

func loadPlayer(m Match, def, referenceDir string, load programLoader) (loaded, error) {
	path, err := m.characterPath(def, referenceDir)
	if err != nil {
		return loaded{}, err
	}
	ch, err := character.Load(path)
	if err != nil {
		return loaded{}, fmt.Errorf("loading %s: %w", def, err)
	}
	prog, missing, err := load(ch, path, referenceDir)
	if err != nil {
		return loaded{}, fmt.Errorf("loading the states of %s: %w", def, err)
	}
	if len(missing) != 0 {
		return loaded{}, fmt.Errorf("%s: state files not found: %v", def, missing)
	}
	prog.CommonAnims, prog.CommonAnimLengths = commonAnims(), ikemenFightFx
	prog.GoFxAnimLengths = ikemenGoFx
	return loaded{program: prog, sounds: soundsHeldBy(ch)}, nil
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
		Power:       ctx.Player().Power,
		Ctrl:        ctx.HasControl(),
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
