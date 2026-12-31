package samematch

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/openkakutou/character"
	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/stage"
)

// Mode is how a match is played.
type Mode int

const (
	// OneOnOne is engine.RoundRunner.
	OneOnOne Mode = iota
	// Simul and Tag are engine.TeamRunner on two sides of two.
	Simul
	Tag
)

// Spec is a match: who plays, how, and for how long.
type Spec struct {
	Name string
	Mode Mode
	// Chars are the .def paths, one per player slot (P1, P2, P3, P4). A path
	// starting with "chars/" is under testdata/reference; any other is under
	// the corpus, ~/workspace/ikemen-quick-versus/chars.
	Chars  []string
	Ticks  int
	Seed   int32
	Brings string
}

const (
	leftBound  = -1000
	rightBound = 1000
	roundTimer = 999_999
	teamSize   = 2
	screenEdge = 145
)

var startXs = [match.MaxPlayers]float64{-70, 70, -95, 95}

// CorpusDir is the real-character collection the corpus matches read, the one
// the other end-to-end tests of the engine use.
func CorpusDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "workspace", "ikemen-quick-versus", "chars"), nil
}

// Missing returns the first character of the match that is not on this
// machine, "" when all are.
func (s Spec) Missing(referenceDir string) string {
	for _, c := range s.Chars {
		path, err := charPath(c, referenceDir)
		if err != nil {
			return c
		}
		if _, err := os.Stat(path); err != nil {
			return c
		}
	}
	return ""
}

// Corpus reports that some character of the match is not in the repo.
func (s Spec) Corpus() bool {
	for _, c := range s.Chars {
		if len(c) < 6 || c[:6] != "chars/" {
			return true
		}
	}
	return false
}

func charPath(rel, referenceDir string) (string, error) {
	if len(rel) >= 6 && rel[:6] == "chars/" {
		return filepath.Join(referenceDir, rel), nil
	}
	dir, err := CorpusDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, rel), nil
}

func loadProgram(rel, referenceDir string, tag bool) (engine.FighterProgram, error) {
	path, err := charPath(rel, referenceDir)
	if err != nil {
		return engine.FighterProgram{}, err
	}
	return loadProgramFile(path, referenceDir, tag)
}

// loadProgramFile is loadProgram for a .def given by its own path.
func loadProgramFile(path, referenceDir string, tag bool) (engine.FighterProgram, error) {
	ch, err := character.Load(path)
	if err != nil {
		return engine.FighterProgram{}, fmt.Errorf("loading %s: %w", path, err)
	}
	load := engine.LoadFighterProgram
	if tag {
		load = engine.LoadTagFighterProgram
	}
	// A state file a corpus character lacks is not a failure here: the match
	// is the same on every run with the states it has.
	prog, _, err := load(ch, path, referenceDir)
	if err != nil {
		return prog, fmt.Errorf("loading the states of %s: %w", path, err)
	}
	return prog, nil
}

func startingFighter(prog engine.FighterProgram, side match.Side, x float64) match.FighterState {
	facing := match.FacingRight
	if side == match.SideP2 {
		facing = match.FacingLeft
	}
	life := prog.Constants.Lookup("data.life").Int()
	if life <= 0 {
		life = 1000
	}
	return match.FighterState{Side: side, Position: match.Position{X: x}, Facing: facing, Health: life}
}

// Run plays the match and returns the digest of its whole state after each
// tick, fewer when the round ends first.
func Run(s Spec, referenceDir string) ([]uint32, error) {
	return run(s, referenceDir, 0, nil)
}

// RunWithRollbacks is Run where every tick is played from a saved copy of the match, after the
// copy it was saved from went ahead ticks further on other inputs, as a rollback does.
func RunWithRollbacks(s Spec, referenceDir string, ahead int) ([]uint32, error) {
	return run(s, referenceDir, ahead, nil)
}

func run(s Spec, referenceDir string, ahead int, cost *meter) ([]uint32, error) {
	bounds := stage.StageBoundaries{Left: leftBound, Right: rightBound}
	script := newScript(s.Seed, s.Mode == Tag)
	if s.Mode == OneOnOne {
		return runRound(s, referenceDir, &bounds, script, ahead, cost)
	}
	return runTeam(s, referenceDir, &bounds, script, ahead, cost)
}

func runRound(s Spec, referenceDir string, bounds *stage.StageBoundaries, script *script, ahead int, cost *meter) ([]uint32, error) {
	var programs [2]engine.FighterProgram
	var starts [2]match.FighterState
	for i := range programs {
		prog, err := loadProgram(s.Chars[i], referenceDir, false)
		if err != nil {
			return nil, err
		}
		programs[i] = prog
		starts[i] = startingFighter(prog, match.Side(i), startXs[i])
	}
	runner, err := engine.NewRoundRunner(programs, starts, roundTimer, round.DefaultTimings, s.Seed)
	if err != nil {
		return nil, err
	}
	runner.EndsMatch = func(round.RoundResult) bool { return true }
	var digests []uint32
	for tick := 1; tick <= s.Ticks && !runner.Over; tick++ {
		in := script.next()
		saved, clock := *runner, *runner.Clock
		for n := 0; n < ahead && !runner.Over; n++ {
			// The inputs swapped are the ones guessed wrong.
			if err := runner.Step([2]input.TickInput{in[1], in[0]}, engine.TickConfig{Bounds: bounds}); err != nil {
				return digests, fmt.Errorf("tick %d, ahead: %w", tick, err)
			}
		}
		*runner, *runner.Clock = saved, clock
		err := cost.step(tick, func() error {
			return runner.Step([2]input.TickInput{in[0], in[1]}, engine.TickConfig{Bounds: bounds})
		})
		if err != nil {
			return digests, fmt.Errorf("tick %d: %w", tick, err)
		}
		digests = append(digests, Digest(runner))
	}
	return digests, nil
}

func runTeam(s Spec, referenceDir string, bounds *stage.StageBoundaries, script *script, ahead int, cost *meter) ([]uint32, error) {
	var sides [2]engine.TeamSetup
	mode := match.TeamSimul
	if s.Mode == Tag {
		mode = match.TeamTag
	}
	for side := range sides {
		sides[side].Team = match.Team{Mode: mode, Size: teamSize}
		for member := 0; member < teamSize; member++ {
			slot := member*2 + side
			prog, err := loadProgram(s.Chars[slot], referenceDir, s.Mode == Tag)
			if err != nil {
				return nil, err
			}
			start := startingFighter(prog, match.Side(side), startXs[slot])
			sides[side].Members = append(sides[side].Members, engine.TeamMember{Program: prog, Start: start, LoseOnKO: mode == match.TeamSimul})
		}
	}
	runner, err := engine.NewTeamRunner(sides, match.DefaultTeamOptions(), roundTimer, round.DefaultTimings, s.Seed)
	if err != nil {
		return nil, err
	}
	runner.EndsMatch = func(round.RoundResult) bool { return true }
	var digests []uint32
	for tick := 1; tick <= s.Ticks && !runner.Over; tick++ {
		in := script.next()
		cfg := engine.TickConfig{Bounds: bounds, Screen: [2]float64{-screenEdge, screenEdge}}
		saved, clock := *runner, *runner.Clock
		for n := 0; n < ahead && !runner.Over; n++ {
			guessed := in
			guessed[0], guessed[1] = in[1], in[0]
			if err := runner.Step(guessed, cfg); err != nil {
				return digests, fmt.Errorf("tick %d, ahead: %w", tick, err)
			}
		}
		*runner, *runner.Clock = saved, clock
		err := cost.step(tick, func() error { return runner.Step(in, cfg) })
		if err != nil {
			return digests, fmt.Errorf("tick %d: %w", tick, err)
		}
		digests = append(digests, Digest(runner))
	}
	return digests, nil
}

// script is the seeded input of the four players: each holds a direction and
// some buttons for a few ticks, then another, from its own xorshift generator
// (not math/rand, so the same on every machine and Go version).
type script struct {
	state [match.MaxPlayers]uint64
	hold  [match.MaxPlayers]int
	cur   [match.MaxPlayers]input.TickInput
	tag   bool
}

func newScript(seed int32, tag bool) *script {
	s := &script{tag: tag}
	for i := range s.state {
		s.state[i] = uint64(uint32(seed))*0x9E3779B97F4A7C15 + uint64(i+1)*0xD1B54A32D192ED03
	}
	return s
}

func (s *script) rand(i int) uint64 {
	x := s.state[i]
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	s.state[i] = x
	return x
}

// next is the inputs of the next tick: the held ones of the ticks before until their
// time is up.
func (s *script) next() [match.MaxPlayers]input.TickInput {
	var out [match.MaxPlayers]input.TickInput
	for i := range out {
		if s.hold[i] <= 0 {
			s.cur[i] = s.draw(i)
			s.hold[i] = 4 + int(s.rand(i)%10)
		}
		s.hold[i]--
		held := s.cur[i]
		held.Buttons = map[string]bool{}
		for k, v := range s.cur[i].Buttons {
			held.Buttons[k] = v
		}
		out[i] = held
	}
	return out
}

func (s *script) draw(i int) input.TickInput {
	r := s.rand(i)
	in := input.TickInput{Buttons: map[string]bool{}}
	switch r % 8 {
	case 0, 1, 2:
		in.Right = true
	case 3, 4:
		in.Left = true
	case 5:
		in.Down = true
	case 6:
		in.Up = true
	}
	if r>>8%4 == 0 {
		in.Down = true
	}
	for b, name := range []string{"a", "b", "c", "x", "y", "z"} {
		if (r>>(16+b*4))%16 < 5 {
			in.Buttons[name] = true
		}
	}
	if s.tag && (r>>48)%24 == 0 {
		in.Buttons["w"] = true
	}
	return in
}

// Specs are the matches of the check. Every one is player 2 kfm unless it
// says otherwise: the real characters of the collection against the reference
// Kung Fu Man, plus the matches that reach what those do not.
func Specs() []Spec {
	const kfm, kfmZss = "chars/kfm/kfm.def", "chars/kfm_zss/kfm_zss.def"
	vs := func(name, def, brings string) Spec {
		return Spec{Name: name, Chars: []string{def, kfm}, Ticks: 600, Seed: 1234, Brings: brings}
	}
	return []Spec{
		{Name: "kfm-mirror", Chars: []string{kfm, kfm}, Ticks: 600, Seed: 1234, Brings: "the reference character in MUGEN's .cns, the common states of common1.cns"},
		{Name: "kfm_zss-mirror", Chars: []string{kfmZss, kfmZss}, Ticks: 600, Seed: 1234, Brings: "the .zss reference character, Ikemen GO's common1.cns.zss"},
		{Name: "kfm-simul", Mode: Simul, Chars: []string{kfm, kfm, kfmZss, kfmZss}, Ticks: 600, Seed: 1234, Brings: "a Simul team match of 2v2, a .cns and a .zss team"},
		{Name: "kfm_zss-tag", Mode: Tag, Chars: []string{kfmZss, kfmZss, kfmZss, kfmZss}, Ticks: 600, Seed: 1234, Brings: "a Tag team match (tag.zss, the tag command in the input)"},
		vs("felicia", "Darkstalkers/Felicia/Felicia.def", "helpers that throw projectiles by the hundred (items 108, 109), a state that changes to itself in one tick"),
		vs("morrigan", "Darkstalkers/Morrigan/Morrigan.def", "helpers, no explods and no projectiles"),
		vs("demitri", "Darkstalkers/Demitri/Demitri.def", "explods and helpers"),
		vs("baiken", "Guilty Gear/Baiken/Baiken.def", "explods, a Guilty Gear character"),
		vs("jojo", "Jojo's Bizarre Adventure/Jojo/Jojo.def", "helpers and explods, a stand"),
		vs("athena", "King of Fighters/Athena (98)/Athena.def", "explods and projectiles, no helper"),
		vs("ant-man", "Marvel/Ant Man/Ant Man.def", "explods and projectiles"),
		vs("hiryu", "Capcom/Hiryu/Hiryu.def", "plain states, no explod, no projectile"),
		vs("amaterasu", "Capcom/Amaterasu/Amaterasu.def", "a few explods and helpers"),
		vs("naruto", "Naruto/Naruto/Naruto.def", "clones as helpers"),
		vs("naruto-sennin", "Naruto/Naruto Sennin/Naruto Sennin.def", "explods and projectiles"),
		vs("rock-lee", "Naruto/Rock Lee/Rock Lee.def", "many explods"),
		vs("sasuke", "Naruto/Sasuke (Taka)/Sasuke.def", "the most explods and projectiles of the set"),
		vs("blanka", "Street Fighter/Blanka (CVS2)/Blanka.def", "helpers and explods, Capcom vs SNK 2 states"),
		{Name: "simul-corpus", Mode: Simul, Chars: []string{"Naruto/Sasuke (Taka)/Sasuke.def", "Darkstalkers/Felicia/Felicia.def", "Marvel/Ant Man/Ant Man.def", "Darkstalkers/Morrigan/Morrigan.def"}, Ticks: 600, Seed: 1234, Brings: "a Simul match of real characters with explods, projectiles and helpers, whose redirections and targets cross four slots"},
	}
}
