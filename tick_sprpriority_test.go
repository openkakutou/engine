package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/character/zss"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// headerState is state number with a header writing sprpriority, a literal or an expression as character
// parses them.
func headerState(number int, sprpriority string, literal int, controllers ...cns.Controller) cns.StateDef {
	def := cns.StateDef{Number: number, Type: cns.StateTypeStanding, Controllers: controllers,
		Written: map[string]string{"sprpriority": sprpriority}, SprPriority: literal}
	if literal == 0 && sprpriority != "0" {
		def.HeaderExprs = map[string]string{"sprpriority": sprpriority}
	}
	return def
}

func changeStateAt(time, value string) cns.Controller {
	return ctrlWith("ChangeState", "Time = "+time, map[string]string{"value": value})
}

// A Statedef's sprpriority is the fighter's draw priority from the entry of the state, on layer 0, and a header
// that does not write it leaves both (bytecode.go:5469-5471, compiler.go:7091).
func TestTick_AStatedefsSprPriorityIsTheFightersOnEntry(t *testing.T) {
	raise := ctrlWith("SprPriority", "Time = 0", map[string]string{"value": "5", "layerno": "1"})
	unwritten := standing(200)
	unwritten.Written = map[string]string{}
	turning := headerState(200, "facing * 4", 0)
	turning.Written["facep2"], turning.FaceP2 = "1", true
	for _, c := range []struct {
		name            string
		entered         cns.StateDef
		priority, layer int
	}{
		{"a number", headerState(200, "2", 2), 2, 0},
		{"zero", headerState(200, "0", 0), 0, 0},
		{"an expression", headerState(200, "1-(prevstateno=0)*2", 0), -1, 0},
		{"read before facep2 turns the fighter", turning, -4, 0},
		{"nothing written", unwritten, 5, 1},
	} {
		prog := FighterProgram{States: map[int]cns.StateDef{0: standing(0, raise, changeStateAt("1", "200")), 200: c.entered}}
		state, progs, rts := projMatch(t, prog, 60)
		rts[0].Context.Ctrl = false // so that only facep2 turns the fighter
		rts[0].Context.Facing, state.Fighters[0].Facing = match.FacingLeft, match.FacingLeft
		res, _ := runProj(t, state, progs, rts, 4)
		ctx := res.Fighters[0].Context
		if ctx.StateNo != 200 {
			t.Fatalf("%s: state %d, want 200", c.name, ctx.StateNo)
		}
		if ctx.SprPriority != c.priority || ctx.LayerNo != c.layer {
			t.Errorf("%s: SprPriority %d on layer %d, want %d on %d", c.name, ctx.SprPriority, ctx.LayerNo, c.priority, c.layer)
		}
	}
}

// The header of a .zss state sets it too.
func TestTick_AZssStatedefsSprPriorityIsTheFightersOnEntry(t *testing.T) {
	prog := FighterProgram{States: map[int]cns.StateDef{0: standing(0, changeStateAt("1", "200"))}}.WithScripts([]zss.Script{
		mustScript(t, "[StateDef 200; type: S; movetype: I; physics: S; sprpriority: 1 + 2;]\n"),
	})
	state, progs, rts := projMatch(t, prog, 60)
	res, _ := runProj(t, state, progs, rts, 4)
	if ctx := res.Fighters[0].Context; ctx.StateNo != 200 || ctx.SprPriority != 3 {
		t.Errorf("state %d with SprPriority %d, want 200 with 3", ctx.StateNo, ctx.SprPriority)
	}
}

// A state a TargetState sends the target to, and a helper's first state, set theirs.
func TestTick_AStatedefsSprPriorityIsSetByTargetStateAndOnAHelper(t *testing.T) {
	prog := FighterProgram{States: map[int]cns.StateDef{
		0: standing(0,
			ctrlWith("TargetState", "Time = 1", map[string]string{"value": "820"}),
			ctrlWith("Helper", "Time = 1", map[string]string{"stateno": "900"})),
		820: headerState(820, "-3", -3),
		900: headerState(900, "4", 4),
	}}
	state, progs, rts := projMatch(t, prog, 60)
	rts[0].Context.Targets, rts[1].Context.MoveType = []evaluator.TargetRef{{Slot: 1}}, 'H'
	res, _ := runProj(t, state, progs, rts, 3)
	if ctx := res.Fighters[1].Context; ctx.StateNo != 820 || ctx.SprPriority != -3 {
		t.Errorf("target in state %d with SprPriority %d, want 820 with -3", ctx.StateNo, ctx.SprPriority)
	}
	helpers := res.Fighters[0].Helpers
	if len(helpers) != 1 || helpers[0].Context.SprPriority != 4 {
		t.Errorf("helpers %d, want one with SprPriority 4", len(helpers))
	}
}

// A hit gives the fighter it lands on the HitDef's p2sprpriority, 0 when not written, and its own the
// p1sprpriority (or DOS Mugen's sprpriority) when written; a guarded one too, and a projectile's leaves the
// thrower's (char.go:807-808, 11637-11640; compiler_functions.go:1918-1931).
func TestHit_GivesTheFightersTheirSprPriorities(t *testing.T) {
	for _, c := range []struct {
		name         string
		params       map[string]string
		guards       bool
		wantA, wantD int
	}{
		{"nothing written", nil, false, 2, 0},
		{"both written", map[string]string{"p1sprpriority": "3", "p2sprpriority": "-1"}, false, 3, -1},
		{"the old name", map[string]string{"sprpriority": "4"}, false, 4, 0},
		{"p1sprpriority over the old name", map[string]string{"sprpriority": "4", "p1sprpriority": "3"}, false, 3, 0},
		{"guarded", map[string]string{"p1sprpriority": "3"}, true, 3, 0},
	} {
		s := colourHitScenario(t, c.params, c.guards)
		s.runtimes[0].Context.SprPriority, s.runtimes[1].Context.SprPriority = 2, 2
		s.step()
		if d := s.ctx(match.SideP2); d.GetHit.Guarded != c.guards || !(c.guards || d.StateNo == 5000) {
			t.Fatalf("%s: defender in state %d, guarded %v", c.name, d.StateNo, d.GetHit.Guarded)
		}
		a, d := s.ctx(match.SideP1).SprPriority, s.ctx(match.SideP2).SprPriority
		if a != c.wantA || d != c.wantD {
			t.Errorf("%s: SprPriority %d and %d, want %d and %d", c.name, a, d, c.wantA, c.wantD)
		}
	}
}

func TestProjectileHit_GivesOnlyTheFighterItHitsItsSprPriority(t *testing.T) {
	state, progs, rts := projMatch(t, casterProgram(map[string]string{"p1sprpriority": "3", "p2sprpriority": "-1"}), 30)
	rts[0].Context.SprPriority, rts[1].Context.SprPriority = 2, 2
	res, _ := runProj(t, state, progs, rts, 4)
	if res.State.Fighters[1].Health == 1000 {
		t.Fatal("the projectile did not hit")
	}
	if a, d := res.Fighters[0].Context.SprPriority, res.Fighters[1].Context.SprPriority; a != 2 || d != -1 {
		t.Errorf("SprPriority %d and %d, want 2 (the thrower's own) and -1", a, d)
	}
}

// colourHitScenario is a hit scenario whose HitDef has params, the defender guarding it when guards.
func colourHitScenario(t *testing.T, params map[string]string, guards bool) *hitScenario {
	t.Helper()
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		for k, v := range params {
			setHitDefParam(a, k, v)
		}
		if guards {
			setHitDefParam(a, "guardflag", "MA")
			d[150] = cns.StateDef{Number: 150, Type: cns.StateTypeStanding}
		}
	})
	if guards {
		defender := &s.runtimes[match.SideP2].Context
		defender.StateNo, defender.Ctrl = 150, false
		s.state.Fighters[match.SideP2].StateNo = 150
		s.in[match.SideP2] = input.TickInput{Right: true}
	}
	return s
}
