package engine

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/stage"
)

func idleStates() map[int]cns.StateDef {
	return map[int]cns.StateDef{
		0: {Number: 0, Type: cns.StateTypeStanding, Anim: 0, Ctrl: true},
	}
}

// yaccel gives a runtime without constants the character yaccel y, gravity
// being the character's own (Ikemen GO char.go:9963-9965).
func yaccel(t *testing.T, rt *FighterRuntime, y float64) {
	t.Helper()
	if rt.Context.Consts != nil {
		return
	}
	c, err := evaluator.ParseConstants(strings.NewReader(fmt.Sprintf("[Movement]\nyaccel = %v\n", y)))
	if err != nil {
		t.Fatal(err)
	}
	rt.Context.Consts = c
}

func testBounds() *stage.StageBoundaries {
	return &stage.StageBoundaries{Left: -1000, Right: 1000}
}

func TestTick_AdvancesPhysics_WhenNoStateChangeOccurs(t *testing.T) {
	states := map[int]cns.StateDef{
		0: {Number: 0, Type: cns.StateTypeStanding, Physics: cns.PhysicsAir, Ctrl: true},
	}
	p1 := FighterProgram{States: states}
	p2 := FighterProgram{States: states}

	p1Fighter := match.FighterState{Side: match.SideP1, Position: match.Position{X: -10, Y: 5}, Health: 1000}
	p2Fighter := match.FighterState{Side: match.SideP2, Position: match.Position{X: 10}, Health: 1000}

	p1Runtime, err := NewFighterRuntime(p1Fighter, states)
	if err != nil {
		t.Fatalf("NewFighterRuntime(p1): %v", err)
	}
	yaccel(t, &p1Runtime, 1.0)
	p2Runtime, err := NewFighterRuntime(p2Fighter, states)
	if err != nil {
		t.Fatalf("NewFighterRuntime(p2): %v", err)
	}

	state, err := match.NewMatchState(1, 1000, p1Fighter, p2Fighter)
	if err != nil {
		t.Fatalf("NewMatchState: %v", err)
	}

	result, err := Tick(
		*state,
		[2]FighterProgram{match.SideP1: p1, match.SideP2: p2},
		[2]FighterRuntime{match.SideP1: p1Runtime, match.SideP2: p2Runtime},
		[2]input.TickInput{},
		TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60},
	)
	if err != nil {
		t.Fatalf("Tick returned an error: %v", err)
	}

	// Ikemen GO posUpdate (char.go:10102-10139): the position moves by the
	// velocity (0) first, then gravity takes the velocity to -1.0.
	got := result.State.Fighter(match.SideP1)
	if got.Position.Y != 5 || got.Velocity.Y != -1 {
		t.Errorf("P1 Position.Y, Velocity.Y = %v, %v, want 5, -1", got.Position.Y, got.Velocity.Y)
	}
	if result.Round.Outcome != round.OutcomeNone {
		t.Errorf("Round.Outcome = %v, want OutcomeNone", result.Round.Outcome)
	}
}

func TestTick_StateTransition_ResetsAnimAndAnimTime_ToTheEnteredStatesOwn(t *testing.T) {
	states := map[int]cns.StateDef{
		0: {
			Number: 0, Type: cns.StateTypeStanding, Anim: 0, Ctrl: true,
			Controllers: []cns.Controller{
				{
					Type:       "ChangeState",
					Triggers:   []string{`Command = "atk"`},
					Parameters: map[string]string{"value": "200"},
				},
			},
		},
		200: {Number: 200, Type: cns.StateTypeStanding, Anim: 200, Ctrl: false},
	}
	commands := cmd.CommandFile{
		Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1},
		Commands: []cmd.Command{{Name: "atk", Input: "a"}},
	}
	prog := FighterProgram{States: states, Commands: commands}
	idleProg := FighterProgram{States: idleStates()}

	p1Fighter := match.FighterState{Side: match.SideP1, Health: 1000}
	p2Fighter := match.FighterState{Side: match.SideP2, Health: 1000}

	p1Runtime, err := NewFighterRuntime(p1Fighter, states)
	if err != nil {
		t.Fatalf("NewFighterRuntime(p1): %v", err)
	}
	p2Runtime, err := NewFighterRuntime(p2Fighter, idleStates())
	if err != nil {
		t.Fatalf("NewFighterRuntime(p2): %v", err)
	}

	state, err := match.NewMatchState(1, 1000, p1Fighter, p2Fighter)
	if err != nil {
		t.Fatalf("NewMatchState: %v", err)
	}

	p1Input := input.TickInput{Buttons: map[string]bool{"a": true}}

	result, err := Tick(
		*state,
		[2]FighterProgram{match.SideP1: prog, match.SideP2: idleProg},
		[2]FighterRuntime{match.SideP1: p1Runtime, match.SideP2: p2Runtime},
		[2]input.TickInput{match.SideP1: p1Input},
		TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60},
	)
	if err != nil {
		t.Fatalf("Tick returned an error: %v", err)
	}

	p1Ctx := result.Fighters[match.SideP1].Context
	if p1Ctx.StateNo != 200 {
		t.Fatalf("StateNo = %d, want 200", p1Ctx.StateNo)
	}
	if p1Ctx.Anim != 200 {
		t.Errorf("Anim = %d, want 200 (the entered state's own anim)", p1Ctx.Anim)
	}
	if p1Ctx.AnimElapsed != 1 {
		t.Errorf("AnimTime = %d, want 1 (restarted at 0, stepped once at the end of the change tick)", p1Ctx.AnimElapsed)
	}
	if p1Ctx.Time != 1 {
		t.Errorf("Time = %d, want 1 (the new state ran at Time 0 in the change tick)", p1Ctx.Time)
	}
	if p1Ctx.Ctrl {
		t.Errorf("Ctrl = true, want false (state 200's own declared ctrl)")
	}
}

func TestTick_AppliesActiveHitDef_ReducesDefenderHealthAndReportsKO(t *testing.T) {
	attackerStates := map[int]cns.StateDef{
		200: {
			Number: 200, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeAttack, Anim: 200, Ctrl: false,
			Controllers: []cns.Controller{
				{
					Type:       "HitDef",
					Triggers:   []string{"Time = 0"},
					Parameters: map[string]string{"damage": "30", "attr": "S, NA"},
				},
			},
		},
	}
	defenderStates := idleStates()

	attacker := FighterProgram{
		States: attackerStates,
		Animations: []air.Animation{
			{Number: 200, Frames: []air.Frame{{Time: 100, Clsn1: []air.ClsnBox{{Left: -5, Top: -50, Right: 5, Bottom: 0}}}}},
		},
	}
	defender := FighterProgram{
		States: defenderStates,
		Animations: []air.Animation{
			{Number: 0, Frames: []air.Frame{{Time: 100, Clsn2: []air.ClsnBox{{Left: -5, Top: -50, Right: 5, Bottom: 0}}}}},
		},
	}

	p1Fighter := match.FighterState{Side: match.SideP1, StateNo: 200, Health: 1000}
	p2Fighter := match.FighterState{Side: match.SideP2, StateNo: 0, Health: 20}

	p1Runtime, err := NewFighterRuntime(p1Fighter, attackerStates)
	if err != nil {
		t.Fatalf("NewFighterRuntime(p1): %v", err)
	}
	p2Runtime, err := NewFighterRuntime(p2Fighter, defenderStates)
	if err != nil {
		t.Fatalf("NewFighterRuntime(p2): %v", err)
	}

	state, err := match.NewMatchState(1, 1000, p1Fighter, p2Fighter)
	if err != nil {
		t.Fatalf("NewMatchState: %v", err)
	}

	result, err := Tick(
		*state,
		[2]FighterProgram{match.SideP1: attacker, match.SideP2: defender},
		[2]FighterRuntime{match.SideP1: p1Runtime, match.SideP2: p2Runtime},
		[2]input.TickInput{},
		TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60},
	)
	if err != nil {
		t.Fatalf("Tick returned an error: %v", err)
	}

	// The hit lands on tick 1; the life goes down, and the KO is decided, in the
	// defender's next action (char.go:12612-12617, 12775-12793).
	if result.Round.Outcome != round.OutcomeNone {
		t.Fatalf("tick 1: Round.Outcome = %v, want none", result.Round.Outcome)
	}
	result, err = Tick(result.State, [2]FighterProgram{match.SideP1: attacker, match.SideP2: defender}, result.Fighters, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 2, ComboWindow: 60})
	if err != nil {
		t.Fatalf("Tick 2 returned an error: %v", err)
	}
	if got := result.State.Fighter(match.SideP2).Health; got != 0 {
		t.Errorf("P2 health = %d, want 0 (20 - 30, floored)", got)
	}
	if result.Round.Outcome != round.OutcomeKO {
		t.Fatalf("Round.Outcome = %v, want OutcomeKO", result.Round.Outcome)
	}
	if result.Round.Winner != match.SideP1 {
		t.Errorf("Round.Winner = %v, want SideP1", result.Round.Winner)
	}
}

func TestTick_AppliesPowerAdd_UpdatesFighterStatesPowerInResultState(t *testing.T) {
	// PowerAdd's effect lives on evaluator.Context (via its embedded
	// match.FighterState) during statemachine execution, exactly like
	// StateNo already did before this item -- Tick's own fighter-state
	// reconciliation must copy it back into result.State the same way it
	// already copies StateNo back, or the WASM contract would never
	// observe a fighter's power changing.
	attackerStates := map[int]cns.StateDef{
		200: {
			Number: 200, Type: cns.StateTypeStanding, Anim: 200, Ctrl: false,
			Controllers: []cns.Controller{
				{
					Type:       "PowerAdd",
					Triggers:   []string{"Time = 0"},
					Parameters: map[string]string{"value": "30"},
				},
			},
		},
	}
	defenderStates := idleStates()

	attacker := FighterProgram{
		States:     attackerStates,
		Animations: []air.Animation{{Number: 200, Frames: []air.Frame{{Time: 100}}}},
	}
	defender := FighterProgram{
		States:     defenderStates,
		Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: 100}}}},
	}

	p1Fighter := match.FighterState{Side: match.SideP1, StateNo: 200, Health: 1000}
	p2Fighter := match.FighterState{Side: match.SideP2, StateNo: 0, Health: 1000}

	p1Runtime, err := NewFighterRuntime(p1Fighter, attackerStates)
	if err != nil {
		t.Fatalf("NewFighterRuntime(p1): %v", err)
	}
	p2Runtime, err := NewFighterRuntime(p2Fighter, defenderStates)
	if err != nil {
		t.Fatalf("NewFighterRuntime(p2): %v", err)
	}

	state, err := match.NewMatchState(1, 1000, p1Fighter, p2Fighter)
	if err != nil {
		t.Fatalf("NewMatchState: %v", err)
	}

	result, err := Tick(
		*state,
		[2]FighterProgram{match.SideP1: attacker, match.SideP2: defender},
		[2]FighterRuntime{match.SideP1: p1Runtime, match.SideP2: p2Runtime},
		[2]input.TickInput{},
		TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60},
	)
	if err != nil {
		t.Fatalf("Tick returned an error: %v", err)
	}

	if got := result.State.Fighter(match.SideP1).Power; got != 30 {
		t.Errorf("P1 Power in result.State = %d, want 30", got)
	}
}

func TestTick_PlaySndController_RecordsEventForTriggeringFighterOnly(t *testing.T) {
	attackerStates := map[int]cns.StateDef{
		200: {
			Number: 200, Type: cns.StateTypeStanding, Anim: 200, Ctrl: false,
			Controllers: []cns.Controller{
				{
					Type:       "PlaySnd",
					Triggers:   []string{"Time = 0"},
					Parameters: map[string]string{"value": "1,3"},
				},
			},
		},
	}
	defenderStates := idleStates()

	attacker := FighterProgram{States: attackerStates, Animations: []air.Animation{{Number: 200, Frames: []air.Frame{{Time: 100}}}}}
	defender := FighterProgram{States: defenderStates, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: 100}}}}}

	p1Fighter := match.FighterState{Side: match.SideP1, StateNo: 200, Health: 1000}
	p2Fighter := match.FighterState{Side: match.SideP2, StateNo: 0, Health: 1000}

	p1Runtime, err := NewFighterRuntime(p1Fighter, attackerStates)
	if err != nil {
		t.Fatalf("NewFighterRuntime(p1): %v", err)
	}
	p2Runtime, err := NewFighterRuntime(p2Fighter, defenderStates)
	if err != nil {
		t.Fatalf("NewFighterRuntime(p2): %v", err)
	}

	state, err := match.NewMatchState(1, 1000, p1Fighter, p2Fighter)
	if err != nil {
		t.Fatalf("NewMatchState: %v", err)
	}

	result, err := Tick(
		*state,
		[2]FighterProgram{match.SideP1: attacker, match.SideP2: defender},
		[2]FighterRuntime{match.SideP1: p1Runtime, match.SideP2: p2Runtime},
		[2]input.TickInput{},
		TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60},
	)
	if err != nil {
		t.Fatalf("Tick returned an error: %v", err)
	}

	wantP1 := []evaluator.SoundEvent{{Group: 1, Sample: 3, Channel: -1}}
	if !sameSounds(result.Sounds[match.SideP1], wantP1) {
		t.Errorf("Sounds[SideP1] = %v, want %v", result.Sounds[match.SideP1], wantP1)
	}
	if len(result.Sounds[match.SideP2]) != 0 {
		t.Errorf("Sounds[SideP2] = %v, want none -- P2's state has no PlaySnd controller", result.Sounds[match.SideP2])
	}
}

func TestTick_NoPlaySndController_ReturnsNoSoundsForEitherFighter(t *testing.T) {
	states := idleStates()
	p1 := FighterProgram{States: states, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: 100}}}}}
	p2 := FighterProgram{States: states, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: 100}}}}}

	p1Fighter := match.FighterState{Side: match.SideP1, Health: 1000}
	p2Fighter := match.FighterState{Side: match.SideP2, Health: 1000}

	p1Runtime, err := NewFighterRuntime(p1Fighter, states)
	if err != nil {
		t.Fatalf("NewFighterRuntime(p1): %v", err)
	}
	p2Runtime, err := NewFighterRuntime(p2Fighter, states)
	if err != nil {
		t.Fatalf("NewFighterRuntime(p2): %v", err)
	}

	state, err := match.NewMatchState(1, 1000, p1Fighter, p2Fighter)
	if err != nil {
		t.Fatalf("NewMatchState: %v", err)
	}

	result, err := Tick(
		*state,
		[2]FighterProgram{match.SideP1: p1, match.SideP2: p2},
		[2]FighterRuntime{match.SideP1: p1Runtime, match.SideP2: p2Runtime},
		[2]input.TickInput{},
		TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60},
	)
	if err != nil {
		t.Fatalf("Tick returned an error: %v", err)
	}

	if len(result.Sounds[match.SideP1]) != 0 || len(result.Sounds[match.SideP2]) != 0 {
		t.Errorf("Sounds = %v, want none for either side on a tick with no PlaySnd controller", result.Sounds)
	}
}

func TestTick_BothFightersPlaySnd_EventsDoNotCrossSides(t *testing.T) {
	p1States := map[int]cns.StateDef{
		0: {
			Number: 0, Type: cns.StateTypeStanding, Anim: 0, Ctrl: true,
			Controllers: []cns.Controller{
				{Type: "PlaySnd", Triggers: []string{"Time = 0"}, Parameters: map[string]string{"value": "1,0"}},
			},
		},
	}
	p2States := map[int]cns.StateDef{
		0: {
			Number: 0, Type: cns.StateTypeStanding, Anim: 0, Ctrl: true,
			Controllers: []cns.Controller{
				{Type: "PlaySnd", Triggers: []string{"Time = 0"}, Parameters: map[string]string{"value": "9,9"}},
			},
		},
	}

	p1 := FighterProgram{States: p1States, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: 100}}}}}
	p2 := FighterProgram{States: p2States, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: 100}}}}}

	p1Fighter := match.FighterState{Side: match.SideP1, Health: 1000}
	p2Fighter := match.FighterState{Side: match.SideP2, Health: 1000}

	p1Runtime, err := NewFighterRuntime(p1Fighter, p1States)
	if err != nil {
		t.Fatalf("NewFighterRuntime(p1): %v", err)
	}
	p2Runtime, err := NewFighterRuntime(p2Fighter, p2States)
	if err != nil {
		t.Fatalf("NewFighterRuntime(p2): %v", err)
	}

	state, err := match.NewMatchState(1, 1000, p1Fighter, p2Fighter)
	if err != nil {
		t.Fatalf("NewMatchState: %v", err)
	}

	result, err := Tick(
		*state,
		[2]FighterProgram{match.SideP1: p1, match.SideP2: p2},
		[2]FighterRuntime{match.SideP1: p1Runtime, match.SideP2: p2Runtime},
		[2]input.TickInput{},
		TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60},
	)
	if err != nil {
		t.Fatalf("Tick returned an error: %v", err)
	}

	wantP1 := []evaluator.SoundEvent{{Group: 1, Sample: 0, Channel: -1}}
	wantP2 := []evaluator.SoundEvent{{Group: 9, Sample: 9, Channel: -1}}
	if !sameSounds(result.Sounds[match.SideP1], wantP1) {
		t.Errorf("Sounds[SideP1] = %v, want %v", result.Sounds[match.SideP1], wantP1)
	}
	if !sameSounds(result.Sounds[match.SideP2], wantP2) {
		t.Errorf("Sounds[SideP2] = %v, want %v", result.Sounds[match.SideP2], wantP2)
	}
}

func TestCurrentFrame_AdvancesThroughFramesAndLoopsAtLoopStart(t *testing.T) {
	anim := air.Animation{
		Number: 0,
		Frames: []air.Frame{
			{Time: 2, Image: 0}, // ticks 0-1
			{Time: 3, Image: 1}, // ticks 2-4
			{Time: 1, Image: 2}, // tick 5
		},
		LoopStart: 1, // loop back to frame index 1 (Image 1), not 0
	}

	cases := []struct {
		animTime  int
		wantImage int
	}{
		{0, 0},  // first frame
		{1, 0},  // still first frame
		{2, 1},  // second frame begins
		{4, 1},  // still second frame
		{5, 2},  // third frame
		{6, 1},  // wrapped to LoopStart (index 1), not index 0
		{9, 2},  // one loop pass (Time 3+1=4) after the wrap, into the third frame again
		{10, 1}, // a full loop pass (4 ticks) after the wrap, back at LoopStart's own frame
	}
	for _, c := range cases {
		got := currentFrame(anim, c.animTime)
		if got.Image != c.wantImage {
			t.Errorf("currentFrame(animTime=%d).Image = %d, want %d", c.animTime, got.Image, c.wantImage)
		}
	}
}

func TestCurrentFrame_ReturnsZeroFrame_WhenAnimationHasNoFrames(t *testing.T) {
	got := currentFrame(air.Animation{}, 5)
	if !reflect.DeepEqual(got, air.Frame{}) {
		t.Errorf("currentFrame on an empty animation = %+v, want zero Frame", got)
	}
}

func TestTick_TickConfigAddsNoAllocationBeyondInputRecognition(t *testing.T) {
	states := idleStates()
	// Built as the loader builds them (NewFighterProgramFromFiles), with their
	// animation index.
	p1 := NewFighterProgram(states, nil, cmd.CommandFile{})
	p2 := NewFighterProgram(states, nil, cmd.CommandFile{})

	p1Fighter := match.FighterState{Side: match.SideP1, Position: match.Position{X: -10}, Health: 1000}
	p2Fighter := match.FighterState{Side: match.SideP2, Position: match.Position{X: 10}, Health: 1000}

	p1Runtime, err := NewFighterRuntime(p1Fighter, states)
	if err != nil {
		t.Fatalf("NewFighterRuntime(p1): %v", err)
	}
	p2Runtime, err := NewFighterRuntime(p2Fighter, states)
	if err != nil {
		t.Fatalf("NewFighterRuntime(p2): %v", err)
	}

	state, err := match.NewMatchState(1, 1000, p1Fighter, p2Fighter)
	if err != nil {
		t.Fatalf("NewMatchState: %v", err)
	}

	programs := [2]FighterProgram{match.SideP1: p1, match.SideP2: p2}
	// A runtime made without its program is given its states on its first tick, once: as after it here.
	p1Runtime.Context.OwnStates, p2Runtime.Context.OwnStates = programStates{p1}, programStates{p2}
	runtimes := [2]FighterRuntime{match.SideP1: p1Runtime, match.SideP2: p2Runtime}
	inputs := [2]input.TickInput{}
	bounds := testBounds()

	tick := 1
	allocs := testing.AllocsPerRun(100, func() {
		cfg := TickConfig{Bounds: bounds, Tick: tick, ComboWindow: 60}
		if _, err := Tick(*state, programs, runtimes, inputs, cfg); err != nil {
			t.Fatalf("Tick returned an error: %v", err)
		}
		tick++
	})

	// input.Step allocates its per-command progress slice fresh every call
	// -- 1 allocation per fighter (its active map is empty, never grown).
	// TickConfig itself is passed by value, so it must add nothing on top
	// of that baseline; a regression above 2 here would mean cfg started
	// escaping to the heap, exactly what TickConfig's own doc comment
	// warns against.
	const wantAllocs = 2
	if allocs != wantAllocs {
		t.Errorf("Tick allocated %v times per call across repeated ticks, want %d (see TickConfig's own doc comment)", allocs, wantAllocs)
	}
}

func TestNewFighterProgram_AnimationLookup_ReturnsMatchingAnimation(t *testing.T) {
	anims := []air.Animation{
		{Number: 0, LoopStart: 0},
		{Number: 5, LoopStart: 2},
		{Number: 200, LoopStart: 9},
	}
	prog := NewFighterProgram(idleStates(), anims, cmd.CommandFile{})

	got := findAnimation(prog, 5)
	want := anims[1]
	if !reflect.DeepEqual(got, want) {
		t.Errorf("findAnimation(prog, 5) = %+v, want %+v", got, want)
	}
}

func TestNewFighterProgram_AnimationLookup_ReturnsZeroAnimation_WhenNumberNotFound(t *testing.T) {
	anims := []air.Animation{{Number: 0}, {Number: 5}}
	prog := NewFighterProgram(idleStates(), anims, cmd.CommandFile{})

	got := findAnimation(prog, 999)
	if !reflect.DeepEqual(got, air.Animation{}) {
		t.Errorf("findAnimation(prog, 999) = %+v, want zero Animation (number not loaded)", got)
	}
}

// TestNewFighterProgram_DuplicateAnimationNumbers_FirstOccurrenceWins pins
// the precomputed index to the same "first match in declaration order
// wins" semantics the original linear scan had -- a naive map-build loop
// that simply overwrites on every insert would silently flip this to
// last-occurrence-wins instead, with no compiler error to catch it.
func TestNewFighterProgram_DuplicateAnimationNumbers_FirstOccurrenceWins(t *testing.T) {
	anims := []air.Animation{
		{Number: 5, LoopStart: 1},
		{Number: 5, LoopStart: 2},
	}
	prog := NewFighterProgram(idleStates(), anims, cmd.CommandFile{})

	got := findAnimation(prog, 5)
	if got.LoopStart != 1 {
		t.Errorf("findAnimation(prog, 5).LoopStart = %d, want 1 (first-declared animation wins, matching the pre-existing linear-scan behavior)", got.LoopStart)
	}
}

// TestFindAnimation_FallsBackToLinearScan_ForRawStructLiteral confirms a
// FighterProgram built via a raw struct literal (this file's and
// integration_test.go's own pre-existing pattern, with no precomputed
// index) still finds the right animation, so none of those existing tests
// need to change to build through NewFighterProgram instead.
func TestFindAnimation_FallsBackToLinearScan_ForRawStructLiteral(t *testing.T) {
	prog := FighterProgram{
		States: idleStates(),
		Animations: []air.Animation{
			{Number: 0},
			{Number: 5, LoopStart: 3},
		},
	}

	got := findAnimation(prog, 5)
	if got.LoopStart != 3 {
		t.Errorf("findAnimation(prog, 5).LoopStart = %d, want 3 (fallback linear scan over prog.Animations)", got.LoopStart)
	}
}

func TestTick_RunsAsAnEmptyState_WhenAFightersCurrentStateIsNotInItsLoadedStates(t *testing.T) {
	states := idleStates()
	// Built as the loader builds them (NewFighterProgramFromFiles), with their
	// animation index.
	p1 := NewFighterProgram(states, nil, cmd.CommandFile{})
	p2 := NewFighterProgram(states, nil, cmd.CommandFile{})

	p1Fighter := match.FighterState{Side: match.SideP1, StateNo: 999, Health: 1000}
	p2Fighter := match.FighterState{Side: match.SideP2, Health: 1000}

	p2Runtime, err := NewFighterRuntime(p2Fighter, states)
	if err != nil {
		t.Fatalf("NewFighterRuntime(p2): %v", err)
	}

	state, err := match.NewMatchState(1, 1000, p1Fighter, p2Fighter)
	if err != nil {
		t.Fatalf("NewMatchState: %v", err)
	}

	// p1Runtime is built by hand (not via NewFighterRuntime, which would
	// itself reject StateNo 999) to exercise Tick's own error path when a
	// caller-supplied runtime references a state absent from the loaded
	// character.
	p1Runtime := FighterRuntime{}
	p1Runtime.Context.FighterState = p1Fighter

	_, err = Tick(
		*state,
		[2]FighterProgram{match.SideP1: p1, match.SideP2: p2},
		[2]FighterRuntime{match.SideP1: p1Runtime, match.SideP2: p2Runtime},
		[2]input.TickInput{},
		TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60},
	)
	if err != nil {
		t.Fatalf("Tick: %v, want none: a fighter in a state the character lacks runs it as an empty state", err)
	}
}

// tickOnce runs one Tick over idle fighters with the given health and round
// timer, returning the result.
func tickOnce(t *testing.T, roundTimer, p1Health, p2Health int) TickResult {
	t.Helper()
	states := idleStates()
	p1Fighter := match.FighterState{Side: match.SideP1, Position: match.Position{X: -10}, Health: p1Health}
	p2Fighter := match.FighterState{Side: match.SideP2, Position: match.Position{X: 10}, Health: p2Health}
	p1Runtime, err := NewFighterRuntime(p1Fighter, states)
	if err != nil {
		t.Fatalf("NewFighterRuntime(p1): %v", err)
	}
	p2Runtime, err := NewFighterRuntime(p2Fighter, states)
	if err != nil {
		t.Fatalf("NewFighterRuntime(p2): %v", err)
	}
	state, err := match.NewMatchState(1, roundTimer, p1Fighter, p2Fighter)
	if err != nil {
		t.Fatalf("NewMatchState: %v", err)
	}
	result, err := Tick(
		*state,
		[2]FighterProgram{match.SideP1: {States: states}, match.SideP2: {States: states}},
		[2]FighterRuntime{match.SideP1: p1Runtime, match.SideP2: p2Runtime},
		[2]input.TickInput{},
		TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60},
	)
	if err != nil {
		t.Fatalf("Tick returned an error: %v", err)
	}
	return result
}

func TestTick_DecrementsRoundTimerByOne(t *testing.T) {
	result := tickOnce(t, 5, 1000, 1000)

	if result.State.RoundTimer != 4 {
		t.Errorf("RoundTimer = %d, want 4", result.State.RoundTimer)
	}
	if result.Round.Outcome != round.OutcomeNone {
		t.Errorf("Round.Outcome = %v, want OutcomeNone while time remains", result.Round.Outcome)
	}
}

func TestTick_RoundTimerReachingZero_EndsRoundWithTimeoutForHealthier(t *testing.T) {
	result := tickOnce(t, 1, 700, 900)

	if result.State.RoundTimer != 0 {
		t.Errorf("RoundTimer = %d, want 0", result.State.RoundTimer)
	}
	if result.Round.Outcome != round.OutcomeTimeout || result.Round.Winner != match.SideP2 {
		t.Errorf("Round = %+v, want OutcomeTimeout won by SideP2 (more health)", result.Round)
	}
}

func TestTick_RoundTimerReachingZero_WithEqualHealthIsATimeoutDraw(t *testing.T) {
	result := tickOnce(t, 1, 800, 800)

	if result.Round.Outcome != round.OutcomeTimeoutDraw {
		t.Errorf("Round.Outcome = %v, want OutcomeTimeoutDraw", result.Round.Outcome)
	}
}

func TestTick_UntimedRound_NeverEndsOnTime(t *testing.T) {
	result := tickOnce(t, 0, 700, 900)

	if result.State.RoundTimer != 0 {
		t.Errorf("RoundTimer = %d, want 0 (untimed stays at 0)", result.State.RoundTimer)
	}
	if result.Round.Outcome != round.OutcomeNone {
		t.Errorf("Round.Outcome = %v, want OutcomeNone for an untimed round", result.Round.Outcome)
	}
}

func TestTick_KOOnTheSameTickTheTimerExpires_IsAKO(t *testing.T) {
	result := tickOnce(t, 1, 0, 900)

	if result.Round.Outcome != round.OutcomeKO || result.Round.Winner != match.SideP2 {
		t.Errorf("Round = %+v, want OutcomeKO won by SideP2", result.Round)
	}
}

// char.go:10322-10336: a ScreenBound value 0 lets the fighter past the
// screen edge for that tick; the next tick it is bound again.
func TestTick_ScreenBoundZeroLetsTheFighterLeaveTheScreen(t *testing.T) {
	states := map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, Physics: cns.PhysicsNone, Controllers: []cns.Controller{
		ctrlWith("ScreenBound", "Time < 2", map[string]string{"value": "0"}),
		ctrlWith("VelSet", "1", map[string]string{"x": "-10"}),
	}}}
	sp, progs, rts := projMatch(t, FighterProgram{States: states}, 900)
	state := *sp
	cfg := TickConfig{Bounds: testBounds(), Screen: [2]float64{-100, 100}}
	state.Fighters[0].Position.X = -95
	rts[0].Context.Position.X = -95
	x := []float64{}
	for i := range 3 {
		cfg.Tick = i + 1
		res, err := Tick(state, progs, rts, [2]input.TickInput{}, cfg)
		if err != nil {
			t.Fatal(err)
		}
		state, rts = res.State, res.Fighters
		x = append(x, state.Fighters[0].Position.X)
	}
	if x[0] >= -100 || x[1] >= -100 || x[2] != -100 {
		t.Errorf("x over 3 ticks = %v, want past -100 twice, then back at the edge", x)
	}
}

// char.go:12427: a Trans lasts the tick it runs in.
func TestTick_TransLastsItsTick(t *testing.T) {
	states := map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, Controllers: []cns.Controller{
		ctrlWith("Trans", "Time = 0", map[string]string{"trans": "add"}),
	}}}
	sp, progs, rts := projMatch(t, FighterProgram{States: states}, 900)
	_, all := runProj(t, sp, progs, rts, 2)
	if got := all[0].Fighters[0].Context.Trans; got != "add" {
		t.Errorf("tick 1 trans %q, want add", got)
	}
	if got := all[1].Fighters[0].Context.Trans; got != "" {
		t.Errorf("tick 2 trans %q, want back to the animation's blend", got)
	}
}

// char.go:8870, 11977: AttackMulSet multiplies the damage a fighter deals.
func TestDamageMultiplier_AppliesAttackMulSet(t *testing.T) {
	attacker, defender := evaluator.Context{}, evaluator.Context{}
	if got := damageMultiplier(&attacker, &defender); got != 1 {
		t.Fatalf("plain multiplier %v, want 1", got)
	}
	attacker.AttackMul, attacker.HasAttackMul = 0.5, true
	if got := damageMultiplier(&attacker, &defender); got != 0.5 {
		t.Errorf("AttackMulSet 0.5: multiplier %v, want 0.5", got)
	}
}

// char.go:13055-13061: the animation steps after every tick, so a new
// animation shows 1 tick of play at the end of the tick that set it, by a
// ChangeAnim or a ChangeState's header alike (item 045).
func TestTick_ANewAnimationHasPlayedOneTickAtTheEndOfItsTick(t *testing.T) {
	anims := []air.Animation{
		{Number: 0, Frames: []air.Frame{{Time: -1}}},
		{Number: 100, Frames: []air.Frame{{Time: 5}, {Time: 5}}},
	}
	for name, states := range map[string]map[int]cns.StateDef{
		"ChangeAnim": {0: {Number: 0, Type: cns.StateTypeStanding, Controllers: []cns.Controller{
			ctrlWith("ChangeAnim", "Time = 0", map[string]string{"value": "100"}),
		}}},
		"ChangeState": {
			0: {Number: 0, Type: cns.StateTypeStanding, Controllers: []cns.Controller{
				ctrlWith("ChangeState", "Time = 0", map[string]string{"value": "1"}),
			}},
			1: {Number: 1, Type: cns.StateTypeStanding, Anim: 100},
		},
	} {
		sp, progs, rts := projMatch(t, FighterProgram{States: states, Animations: anims}, 900)
		_, all := runProj(t, sp, progs, rts, 1)
		c := all[0].Fighters[0].Context
		if c.Anim != 100 || c.AnimElapsed != 1 {
			t.Errorf("%s: anim %d elapsed %d, want 100 and 1", name, c.Anim, c.AnimElapsed)
		}
	}
}
