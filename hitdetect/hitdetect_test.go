package hitdetect

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/match"
)

// loadFixtureAnimations parses this package's own copy of character/air's
// real sample fixture -- see .vibe/decisions/009 for why a real .air
// fixture is used rather than hand-built ClsnBox literals.
func loadFixtureAnimations(t *testing.T) []air.Animation {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", "sample.air"))
	if err != nil {
		t.Fatalf("failed to open fixture: %v", err)
	}
	defer f.Close()

	anims, err := air.Parse(f)
	if err != nil {
		t.Fatalf("failed to parse fixture: %v", err)
	}
	return anims
}

// attackFrame is Action 200's frame index 2: Clsn1=[{-3,-73,15,-1}],
// Clsn2=[{-6,-92,6,0}] (the Clsn2Default inherited by every frame of the
// action) -- a frame with both an attack box and a vulnerable box.
func attackFrame(t *testing.T) air.Frame {
	t.Helper()
	anims := loadFixtureAnimations(t)
	for _, a := range anims {
		if a.Number == 200 {
			return a.Frames[2]
		}
	}
	t.Fatal("fixture is missing Action 200")
	return air.Frame{}
}

// defendFrame is Action 200's frame index 0: Clsn1=[] (no attack box),
// Clsn2=[{-6,-92,6,0}] -- a frame with only a vulnerable box.
func defendFrame(t *testing.T) air.Frame {
	t.Helper()
	anims := loadFixtureAnimations(t)
	for _, a := range anims {
		if a.Number == 200 {
			return a.Frames[0]
		}
	}
	t.Fatal("fixture is missing Action 200")
	return air.Frame{}
}

// blankFrame is Action 201's frame index 0: Clsn1=[], Clsn2=[] -- no
// collision boxes at all, a valid case (e.g. an idle frame).
func blankFrame(t *testing.T) air.Frame {
	t.Helper()
	anims := loadFixtureAnimations(t)
	for _, a := range anims {
		if a.Number == 201 {
			return a.Frames[0]
		}
	}
	t.Fatal("fixture is missing Action 201")
	return air.Frame{}
}

func fighter(side match.Side, x, y float64, facing match.Facing) match.FighterState {
	return match.FighterState{Side: side, Position: match.Position{X: x, Y: y}, Facing: facing}
}

func newState(t *testing.T, p1, p2 match.FighterState) *match.MatchState {
	t.Helper()
	ms, err := match.NewMatchState(1, 0, p1, p2)
	if err != nil {
		t.Fatalf("failed to build match state: %v", err)
	}
	return ms
}

func TestDetect_ReportsHitEvent_WhenAttackerClsn1OverlapsDefenderClsn2(t *testing.T) {
	p1 := fighter(match.SideP1, 0, 0, match.FacingRight)
	p2 := fighter(match.SideP2, 5, 0, match.FacingRight)
	state := newState(t, p1, p2)
	frames := [2]air.Frame{attackFrame(t), defendFrame(t)}

	events := Detect(state, frames)

	if len(events) != 1 {
		t.Fatalf("expected exactly 1 hit event, got %d: %+v", len(events), events)
	}
	got := events[0]
	if got.Attacker != match.SideP1 || got.Defender != match.SideP2 {
		t.Errorf("expected attacker=SideP1 defender=SideP2, got attacker=%v defender=%v", got.Attacker, got.Defender)
	}
	wantAttackerBox := air.ClsnBox{Left: -3, Top: -73, Right: 15, Bottom: -1}
	wantDefenderBox := air.ClsnBox{Left: -6, Top: -92, Right: 6, Bottom: 0}
	if got.AttackerBox != wantAttackerBox {
		t.Errorf("AttackerBox = %+v, want %+v", got.AttackerBox, wantAttackerBox)
	}
	if got.DefenderBox != wantDefenderBox {
		t.Errorf("DefenderBox = %+v, want %+v", got.DefenderBox, wantDefenderBox)
	}
}

func TestDetect_ReportsNoEvent_WhenBoxesDoNotOverlap(t *testing.T) {
	p1 := fighter(match.SideP1, 0, 0, match.FacingRight)
	p2 := fighter(match.SideP2, 200, 0, match.FacingRight)
	state := newState(t, p1, p2)
	frames := [2]air.Frame{attackFrame(t), defendFrame(t)}

	events := Detect(state, frames)

	if len(events) != 0 {
		t.Fatalf("expected no hit events for far-apart fighters, got %d: %+v", len(events), events)
	}
}

func TestDetect_MirrorsAttackerBox_WhenFacingLeft(t *testing.T) {
	// Defender sits to the attacker's left. The attacker's Clsn1 box
	// ([-3,15] on X) only reaches that far once mirrored by FacingLeft
	// (becoming [-15,3]) -- isolating the facing-mirror behavior from
	// plain position overlap.
	p1Right := fighter(match.SideP1, 0, 0, match.FacingRight)
	p1Left := fighter(match.SideP1, 0, 0, match.FacingLeft)
	p2 := fighter(match.SideP2, -10, 0, match.FacingRight)
	frames := [2]air.Frame{attackFrame(t), defendFrame(t)}

	stateFacingRight := newState(t, p1Right, p2)
	if events := Detect(stateFacingRight, frames); len(events) != 0 {
		t.Fatalf("facing right: expected no hit event (box not mirrored toward defender), got %d: %+v", len(events), events)
	}

	stateFacingLeft := newState(t, p1Left, p2)
	events := Detect(stateFacingLeft, frames)
	if len(events) != 1 {
		t.Fatalf("facing left: expected 1 hit event (box mirrored toward defender), got %d: %+v", len(events), events)
	}
	if events[0].Attacker != match.SideP1 || events[0].Defender != match.SideP2 {
		t.Errorf("expected attacker=SideP1 defender=SideP2, got attacker=%v defender=%v", events[0].Attacker, events[0].Defender)
	}
}

func TestDetect_ReportsNoEvent_WhenFrameHasNoClsnBoxes(t *testing.T) {
	p1 := fighter(match.SideP1, 0, 0, match.FacingRight)
	p2 := fighter(match.SideP2, 0, 0, match.FacingRight)
	state := newState(t, p1, p2)
	// Same position, so any non-empty boxes would trivially overlap --
	// the blank frame having zero boxes is what must produce zero events,
	// not distance.
	frames := [2]air.Frame{blankFrame(t), blankFrame(t)}

	events := Detect(state, frames)

	if len(events) != 0 {
		t.Fatalf("expected no hit events for boxless frames, got %d: %+v", len(events), events)
	}
}

func TestDetect_ReportsBothDirections_WhenBothFightersAttackEachOther(t *testing.T) {
	p1 := fighter(match.SideP1, 0, 0, match.FacingRight)
	p2 := fighter(match.SideP2, 5, 0, match.FacingRight)
	state := newState(t, p1, p2)
	// Both fighters use the frame that has both an attack and a
	// vulnerable box, so each should land a hit on the other.
	frames := [2]air.Frame{attackFrame(t), attackFrame(t)}

	events := Detect(state, frames)

	if len(events) != 2 {
		t.Fatalf("expected 2 hit events (one per direction), got %d: %+v", len(events), events)
	}
	sides := map[match.Side]match.Side{}
	for _, e := range events {
		sides[e.Attacker] = e.Defender
	}
	if sides[match.SideP1] != match.SideP2 || sides[match.SideP2] != match.SideP1 {
		t.Errorf("expected one event per direction, got %+v", events)
	}
}

func TestDetect_AllocatesNothing_OnAZeroHitTick(t *testing.T) {
	p1 := fighter(match.SideP1, 0, 0, match.FacingRight)
	p2 := fighter(match.SideP2, 200, 0, match.FacingRight)
	state := newState(t, p1, p2)
	frames := [2]air.Frame{attackFrame(t), defendFrame(t)}

	allocs := testing.AllocsPerRun(100, func() {
		Detect(state, frames)
	})

	if allocs != 0 {
		t.Errorf("expected 0 allocations on a zero-hit tick, got %v", allocs)
	}
}

func TestDetectPair_ReportsHitEvent_WhenAttackerClsn1OverlapsDefenderClsn2(t *testing.T) {
	attacker := fighter(match.SideP2, 0, 0, match.FacingRight)
	defender := fighter(match.SideP1, 5, 0, match.FacingRight)

	events := DetectPair(nil, attacker, defender, attackFrame(t), defendFrame(t))

	if len(events) != 1 {
		t.Fatalf("expected exactly 1 hit event, got %d: %+v", len(events), events)
	}
	got := events[0]
	if got.Attacker != match.SideP2 || got.Defender != match.SideP1 {
		t.Errorf("expected attacker=SideP2 defender=SideP1 (the fighters' own sides), got attacker=%v defender=%v", got.Attacker, got.Defender)
	}
	wantAttackerBox := air.ClsnBox{Left: -3, Top: -73, Right: 15, Bottom: -1}
	wantDefenderBox := air.ClsnBox{Left: -6, Top: -92, Right: 6, Bottom: 0}
	if got.AttackerBox != wantAttackerBox || got.DefenderBox != wantDefenderBox {
		t.Errorf("boxes = %+v / %+v, want %+v / %+v", got.AttackerBox, got.DefenderBox, wantAttackerBox, wantDefenderBox)
	}
}

func TestDetectPair_AppendsToTheGivenEvents_WithoutDroppingThem(t *testing.T) {
	attacker := fighter(match.SideP1, 0, 0, match.FacingRight)
	defender := fighter(match.SideP2, 5, 0, match.FacingRight)
	earlier := HitEvent{Attacker: match.SideP2, Defender: match.SideP1}

	events := DetectPair([]HitEvent{earlier}, attacker, defender, attackFrame(t), defendFrame(t))

	if len(events) != 2 || events[0] != earlier || events[1].Attacker != match.SideP1 {
		t.Errorf("events = %+v, want the earlier event then the new P1 -> P2 one", events)
	}
}

func TestDetectPair_ReportsNoEvent_WhenBoxesDoNotOverlap(t *testing.T) {
	attacker := fighter(match.SideP1, 0, 0, match.FacingRight)
	defender := fighter(match.SideP2, 200, 0, match.FacingRight)

	events := DetectPair(nil, attacker, defender, attackFrame(t), defendFrame(t))

	if len(events) != 0 {
		t.Errorf("expected no hit events for far-apart fighters, got %+v", events)
	}
}

func TestDetectPair_ReportsNoEvent_WhenAttackerFrameHasNoHitBoxes(t *testing.T) {
	attacker := fighter(match.SideP1, 0, 0, match.FacingRight)
	defender := fighter(match.SideP2, 5, 0, match.FacingRight)

	events := DetectPair(nil, attacker, defender, defendFrame(t), defendFrame(t))

	if len(events) != 0 {
		t.Errorf("expected no hit events from a frame without Clsn1, got %+v", events)
	}
}

func TestDetectPair_ReportsNoEvent_WhenDefenderFrameHasNoHurtBoxes(t *testing.T) {
	attacker := fighter(match.SideP1, 0, 0, match.FacingRight)
	defender := fighter(match.SideP2, 5, 0, match.FacingRight)

	events := DetectPair(nil, attacker, defender, attackFrame(t), blankFrame(t))

	if len(events) != 0 {
		t.Errorf("expected no hit events against a frame without Clsn2, got %+v", events)
	}
}

// char.go:10943-10948: a fighter of 640 (scale 0.5) at x 100 facing right with a
// hit box 0..60 holds common 50..80; a fighter of 320 at x 85 facing left with a
// hurt box -10..10 holds 75..95: they overlap, though 100..160 against 75..95 in
// raw numbers do not. At x 100 it holds 90..110: no overlap, though raw 100..160
// against 90..110 do.
func TestDetectPairIn_TwoSpaces_MeetInTheCommonSpace(t *testing.T) {
	attacker := match.FighterState{Side: match.SideP1, Position: match.Position{X: 100}, Facing: match.FacingRight}
	hit := air.Frame{Clsn1: []air.ClsnBox{{Left: 0, Top: -10, Right: 60, Bottom: 0}}}
	hurt := air.Frame{Clsn2: []air.ClsnBox{{Left: -10, Top: -10, Right: 10, Bottom: 0}}}
	for x, want := range map[float64]int{85: 1, 100: 0} {
		defender := match.FighterState{Side: match.SideP2, Position: match.Position{X: x}, Facing: match.FacingLeft}
		if got := len(DetectPairIn(nil, attacker, Space{Pos: 0.5, Anim: 0.5, XScale: 1, YScale: 1}, defender, Unscaled, hit, hurt)); got != want {
			t.Errorf("defender at %v: %d events, want %d", x, got, want)
		}
	}
}

// common.go:325-356 RectIntersectAABB: boxes that only touch overlap, by 0; 0.5 apart they do not.
func TestBoxesOverlap_TouchingEdgesCount(t *testing.T) {
	box := []air.ClsnBox{{Left: -10, Top: -10, Right: 10, Bottom: 0}}
	for place, want := range map[match.Position]bool{{X: 20}: true, {X: 20.5}: false, {Y: 10}: true, {Y: 10.5}: false, {X: 20, Y: 10}: true} {
		if got := BoxesOverlap(match.Position{}, match.FacingRight, box, place, match.FacingLeft, box); got != want {
			t.Errorf("boxes 20 wide and 10 high at 0 and %v: overlap %v, want %v", place, got, want)
		}
	}
}

// size.xscale (char.go:10601-10616): Clsn boxes are scaled by the character's xscale
// and yscale before the common space. A fighter at x 100 facing right with a hit
// box 0..60 and xscale 1.2 holds 100..172: a hurt box at 150..170 overlaps it, and
// does not overlap 100..160 at scale 1.
func TestDetectPairIn_SizeXscale_ScalesTheClsnBoxes(t *testing.T) {
	attacker := match.FighterState{Side: match.SideP1, Position: match.Position{X: 100}, Facing: match.FacingRight}
	hit := air.Frame{Clsn1: []air.ClsnBox{{Left: 0, Top: -10, Right: 60, Bottom: 0}}}
	hurt := air.Frame{Clsn2: []air.ClsnBox{{Left: -10, Top: -10, Right: 10, Bottom: 0}}}
	defender := match.FighterState{Side: match.SideP2, Position: match.Position{X: 171}, Facing: match.FacingRight}
	if got := len(DetectPairIn(nil, attacker, Space{Pos: 1, Anim: 1, XScale: 1, YScale: 1}, defender, Unscaled, hit, hurt)); got != 0 {
		t.Errorf("xscale 1: %d events, want 0 (box 100..160 against 161..181)", got)
	}
	if got := len(DetectPairIn(nil, attacker, Space{Pos: 1, Anim: 1, XScale: 1.2, YScale: 1}, defender, Unscaled, hit, hurt)); got != 1 {
		t.Errorf("xscale 1.2: %d events, want 1 (box 100..172 against 161..181)", got)
	}
}
