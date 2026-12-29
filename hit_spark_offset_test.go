package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// sparksOf are the HitSpark events among events.
func sparksOf(events []evaluator.ControllerEvent) []evaluator.ControllerEvent {
	var sparks []evaluator.ControllerEvent
	for _, e := range events {
		if e.Type == "HitSpark" {
			sparks = append(sparks, e)
		}
	}
	return sparks
}

// v1.0.0, char.go:1768-1777, 11468-11525: a hit's spark is an explod of the char that hits, moved by its own drawing
// offset and facing as it does: here the helper's, turned and moved apart from its player.
func TestTick_TheSparkOfAHelpersHitCountsTheHelpersOffsetAndFacing(t *testing.T) {
	spark := func(offset string) (x, y, facing float64) {
		prog := helperHitter(map[string]string{"sparkno": "1"})
		s := prog.States[1000]
		if offset != "" {
			s.Controllers = append(s.Controllers, ctrlWith("Offset", "1", map[string]string{"x": offset, "y": "-6"}))
		}
		s.Controllers = append(s.Controllers, ctrlWith("Turn", "Time = 0", nil))
		prog.States[1000] = s
		state, progs, rts := projMatch(t, prog, 40)
		result, _ := runProj(t, state, progs, rts, 1)
		sparks := sparksOf(result.Events[match.SideP1])
		if len(sparks) != 1 {
			t.Fatalf("%d sparks, want one", len(sparks))
		}
		return sparks[0].Param("x").Values[0], sparks[0].Param("y").Values[0], sparks[0].Param("facing").Values[0]
	}
	plainX, plainY, _ := spark("")
	x, y, facing := spark("4")
	if x != plainX+4 || y != plainY+6 {
		t.Errorf("spark moved by %v, %v; want 4, 6 (the helper's Offset)", x-plainX, y-plainY)
	}
	if facing != -1 {
		t.Errorf("spark facing %v, want -1, the helper's", facing)
	}
}

// v1.0.0, char.go:11541-11542: a ReversalDef's spark is placed on the fighter it reverses, with the offset and the facing
// of that one, in the space of the reverser, whose explod it is.
func TestReversalSpark_CountsTheOffsetOfTheFighterReversed(t *testing.T) {
	reverser := &evaluator.Context{FighterState: match.FighterState{Facing: match.FacingRight}, LocalScl: 1}
	attacker := &FighterRuntime{Context: evaluator.Context{FighterState: match.FighterState{Position: match.Position{X: 60}, Facing: match.FacingLeft}, InterPos: match.Position{X: 60}, LocalScl: 0.5}}
	plain := reversalSpark(reverser, attacker, map[string]string{})
	attacker.Context.DrawOffset = [2]float64{8, -10}
	reverser.DrawOffset = [2]float64{100, 100}
	moved := reversalSpark(reverser, attacker, map[string]string{})
	dx, dy := moved.Param("x").Values[0]-plain.Param("x").Values[0], moved.Param("y").Values[0]-plain.Param("y").Values[0]
	if dx != 4 || dy != 5 {
		t.Errorf("spark moved by %v, %v; want 4, 5", dx, dy)
	}
	if facing := moved.Param("facing").Values[0]; facing != -1 {
		t.Errorf("spark facing %v, want -1, that of the fighter reversed", facing)
	}
}

// The spark of a projectile is its player's, whichever way the projectile flies (v1.0.0, char.go:1768-1777).
func TestPlaceSpark_OfAProjectile_TakesThePlayersFacingAndOffset(t *testing.T) {
	player := &evaluator.Context{FighterState: match.FighterState{Facing: match.FacingLeft}, DrawOffset: [2]float64{3, 0}}
	flying := *player
	flying.Facing = match.FacingRight
	spark := hitSpark(&flying, &evaluator.Context{}, map[string]string{}, false, true)
	before := spark.Param("x").Values[0]
	placed := placeSpark(spark, player, 1)
	if got := placed.Param("x").Values[0] - before; got != 3 {
		t.Errorf("spark moved by %v, want 3", got)
	}
	if facing := placed.Param("facing").Values[0]; facing != -1 {
		t.Errorf("spark facing %v, want -1, the player's", facing)
	}
}

// A fighter pushed in the tick before is drawn where its movement started (spd = 0, v1.0.0, char.go:12431-12441), and the
// spark of its hit with it (char.go:1990): the last blow of Kakou's super, which jumps as it lands.
func TestPlaceSpark_IsWhereTheFighterIsDrawnWhenItWasPushed(t *testing.T) {
	jumping := &evaluator.Context{FighterState: match.FighterState{Position: match.Position{X: 5, Y: 30}, Facing: match.FacingRight}}
	spark := hitSpark(jumping, &evaluator.Context{}, map[string]string{}, false, false)
	x, y := spark.Param("x").Values[0], spark.Param("y").Values[0]
	placed := placeSpark(spark, jumping, 1)
	dx, dy := placed.Param("x").Values[0]-x, placed.Param("y").Values[0]-y
	if dx != -5 || dy != -30 {
		t.Errorf("spark moved by %v, %v; want -5, -30", dx, dy)
	}
}
