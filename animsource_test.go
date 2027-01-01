package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// The four fighters of these matches: slot 0 (player 1) is the enemy A, slot 1 (player 2) the fighter that shows an
// animation it does not own, slot 2 (player 3) the enemy B, slot 3 the fighter's partner. Animation 300 is in the tables
// of A (10 ticks), of B (20) and of the fighter (5), and only A has the animation 400.
const (
	ticksOfA        = 10
	ticksOfB        = 20
	ticksOfTheOwner = 5
)

// wideHurt is the hurt box of the animation 300 of A and farHurt that of B, which no hit of these matches reaches.
var (
	wideHurt = air.ClsnBox{Left: -300, Top: -50, Right: 300, Bottom: 0}
	farHurt  = air.ClsnBox{Left: 400, Top: -50, Right: 410, Bottom: 0}
)

func animation300(ticks int, hurt air.ClsnBox) air.Animation {
	return air.Animation{Number: 300, Frames: []air.Frame{{Time: ticks, Clsn2: []air.ClsnBox{hurt}}}}
}

// thrower is A: its state 900 gives the animation 300 of A with ChangeAnim2 and goes back to state 50 of the fighter's
// file, which has no animation of its own.
func thrower() FighterProgram {
	prog := bodyProgram()
	prog.States[900] = standing(900, ctrlWith("ChangeAnim2", "1", map[string]string{"value": "300"}), ctrlWith("SelfState", "1", map[string]string{"value": "50"}))
	prog.Animations = append(prog.Animations, animation300(ticksOfA, wideHurt), air.Animation{Number: 400, Frames: []air.Frame{{Time: -1}}})
	return prog
}

// otherEnemy is B, with the animation 300 too, which lasts longer and is hurt elsewhere, and a wider character.
func otherEnemy(t *testing.T) FighterProgram {
	t.Helper()
	wide, err := evaluator.ParseConstantFilesAt(640, 480)
	if err != nil {
		t.Fatal(err)
	}
	prog := bodyProgram()
	prog.Constants = wide
	prog.Animations = append(prog.Animations, animation300(ticksOfB, farHurt))
	return prog
}

// wideConstants are those of a character 640 wide.
func wideConstants() *evaluator.Constants {
	wide, err := evaluator.ParseConstantFilesAt(640, 480)
	if err != nil {
		panic(err)
	}
	return wide
}

// readsAnimation records in state 50 what the fighter reads of the animation it shows.
func readsAnimation() cns.StateDef {
	return standing(50, recordVar("1", "AnimLength"), recordVar("2", "AnimExist(400)"), recordVar("3", "AnimPlayerNo"), recordVar("4", "InCustomAnim"))
}

// sentToA is the fighter that goes to the states of A at the second tick, as a throw sends it.
func sentToA() FighterProgram {
	prog := hurtProgram()
	prog.Constants = wideConstants()
	prog.States = map[int]cns.StateDef{
		0:  standing(0, ctrlWith("SelfState", "Time = 1", map[string]string{"value": "900", "readplayerid": "Enemy(0), ID"})),
		50: readsAnimation(),
	}
	return prog
}

// enemiesOf builds the match: B stands nearer to the fighter, which faces left, than A.
func enemiesOf(t *testing.T, fighter, enemyB FighterProgram) *TeamMatch {
	t.Helper()
	return newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {thrower(), at(-300, match.FacingRight)},
		1: {fighter, at(0, match.FacingLeft)},
		2: {enemyB, at(-60, match.FacingRight)},
		3: {bodyProgram(), at(400, match.FacingLeft)},
	})
}

// v1.0.0 keeps with the animation the player it came from (animPN, char.go:4648-4740): a fighter back in its own states
// shows the animation of A whichever enemy is its P2, with the constants of A.
func TestTickTeams_AnimationOfAnEnemy_StaysThatOfItsOwnerWhenAnotherIsNearer(t *testing.T) {
	m := enemiesOf(t, sentToA(), otherEnemy(t))
	teamTicks(t, m, 6)
	ctx := &m.Runtimes[1].Context
	if ctx.StateNo != 50 || ctx.InOpponentStates || ctx.Anim != 300 {
		t.Fatalf("state %d, in the states of another %v, anim %d, want 50, false, 300", ctx.StateNo, ctx.InOpponentStates, ctx.Anim)
	}
	if got := ctx.Vars[1]; got != ticksOfA {
		t.Errorf("AnimLength = %d, want %d (the animation 300 of A, not the one of B, %d)", got, ticksOfA, ticksOfB)
	}
	if got := ctx.Vars[2]; got != 1 {
		t.Errorf("AnimExist(400) = %d, want 1 (only A has it)", got)
	}
	if got := ctx.Vars[3]; got != 1 {
		t.Errorf("AnimPlayerNo = %d, want 1 (A)", got)
	}
	if got := ctx.DrawScl(); got != 0.5 {
		t.Errorf("DrawScl = %v, want 0.5 (its own sprites, 640 wide, not the 320 of the animation of A)", got)
	}
	if got, want := ctx.Drawn, (evaluator.DrawnAnim{No: 300, Time: ctx.Drawn.Time, Source: evaluator.AnimSource{Anim: 1}}); got != want {
		t.Errorf("drawn %+v, want the animation 300 of player 1 (A)", got)
	}
	if got := ctx.Drawn.Source.AnimSlot(ctx.SelfSlot()); got != 0 {
		t.Errorf("slot the drawn animation comes from = %d, want 0 (A)", got)
	}
}

// The hit boxes of the tick are those of the frame of A too, whoever is the P2.
func TestTickTeams_AnimationOfAnEnemy_IsHurtAtTheBoxesOfItsOwner(t *testing.T) {
	enemy := timedHitProgram("Time = 8", nil)
	enemy.Animations = append(enemy.Animations, animation300(ticksOfB, farHurt))
	m := enemiesOf(t, sentToA(), enemy)
	teamTicks(t, m, 10)
	if got := m.State.Fighters[1].Health; got != 970 {
		t.Errorf("health of the fighter = %d, want 970: the box of the animation of A reaches B's hit, the one of B's own does not", got)
	}
}

// A helper that shows the animation of A keeps it as its player does.
func TestTickTeams_AnimationOfAnEnemyOnAHelper_StaysThatOfItsOwnerWhenAnotherIsNearer(t *testing.T) {
	fighter := hurtProgram()
	fighter.Constants = wideConstants()
	fighter.States = map[int]cns.StateDef{
		0:    standing(0, ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000"})),
		50:   readsAnimation(),
		1000: standing(1000, ctrlWith("SelfState", "Time = 1", map[string]string{"value": "900", "readplayerid": "Enemy(0), ID"})),
	}
	m := enemiesOf(t, fighter, otherEnemy(t))
	teamTicks(t, m, 8)
	helpers := m.Runtimes[1].Helpers
	if len(helpers) != 1 {
		t.Fatalf("%d helpers, want 1", len(helpers))
	}
	helper := &helpers[0]
	ctx := &helper.Context
	if ctx.StateNo != 50 || ctx.Anim != 300 {
		t.Fatalf("helper in state %d with anim %d, want 50 and 300", ctx.StateNo, ctx.Anim)
	}
	if got := ctx.Vars[1]; got != ticksOfA {
		t.Errorf("AnimLength = %d, want %d (the animation 300 of A, not the one of B, %d)", got, ticksOfA, ticksOfB)
	}
	if got := ctx.Vars[3]; got != 1 {
		t.Errorf("AnimPlayerNo = %d, want 1 (A)", got)
	}
	if got := ctx.DrawScl(); got != 0.5 {
		t.Errorf("DrawScl = %v, want 0.5 (its own sprites, 640 wide, not the 320 of the animation of A)", got)
	}
	if boxes := helper.Frame.Clsn2; len(boxes) != 1 || boxes[0] != wideHurt {
		t.Errorf("Clsn2 of the frame of the helper = %v, want the box of A's animation, %v", boxes, wideHurt)
	}
}

// changeAnimOf is a fighter whose state 0 runs controllers at Time = 1 and records what it reads of its animation from
// Time = 5: var(1) AnimPlayerNo, var(2) SpritePlayerNo, var(3) InCustomAnim, var(4) AnimLength, var(5) Anim.
func changeAnimOf(controllers ...cns.Controller) FighterProgram {
	prog := hurtProgram()
	prog.Animations = append(prog.Animations, animation300(ticksOfTheOwner, wideHurt))
	prog.States = map[int]cns.StateDef{0: standing(0, append(controllers,
		recordVar("1", "AnimPlayerNo", "Time >= 5"), recordVar("2", "SpritePlayerNo", "Time >= 5"), recordVar("3", "InCustomAnim", "Time >= 5"),
		recordVar("4", "AnimLength", "Time >= 5"), recordVar("5", "Anim", "Time >= 5"))...)}
	return prog
}

func changeAt(typ string, trigger string, params map[string]string) cns.Controller {
	return ctrlWith(typ, trigger, params)
}

// ChangeAnim and ChangeAnim2 say whose animation and sprites the fighter shows (changeAnim.Run and changeAnim2.Run,
// v1.0.0, bytecode.go:5480-5590, char.go:4648-4740): animplayerno and spriteplayerno, or readplayerid for both when neither
// is given; an invalid player is the fighter itself; an animation the owner does not have changes nothing, its player
// included; ChangeAnim2 has the animation of the owner of the state, or of readplayerid, with the sprites of the fighter.
func TestTickTeams_ChangeAnim_ShowsTheAnimationOfThePlayerItNames(t *testing.T) {
	const own = ticksOfTheOwner
	cases := []struct {
		name        string
		controllers []cns.Controller
		// want are the player numbers of the animation and the sprites, InCustomAnim, AnimLength and Anim.
		want [5]int
	}{
		{"animplayerno", []cns.Controller{changeAt("ChangeAnim", "Time = 1", map[string]string{"value": "300", "animplayerno": "1"})}, [5]int{1, 2, 1, ticksOfA, 300}},
		{"animplayerno and spriteplayerno", []cns.Controller{changeAt("ChangeAnim", "Time = 1", map[string]string{"value": "300", "animplayerno": "3", "spriteplayerno": "4"})}, [5]int{3, 4, 1, ticksOfB, 300}},
		{"spriteplayerno alone", []cns.Controller{changeAt("ChangeAnim", "Time = 1", map[string]string{"value": "300", "spriteplayerno": "1"})}, [5]int{2, 1, 0, own, 300}},
		{"readplayerid gives both", []cns.Controller{changeAt("ChangeAnim", "Time = 1", map[string]string{"value": "300", "readplayerid": "Enemy(0), ID"})}, [5]int{1, 1, 1, ticksOfA, 300}},
		{"readplayerid is not read with animplayerno", []cns.Controller{changeAt("ChangeAnim", "Time = 1", map[string]string{"value": "300", "animplayerno": "3", "readplayerid": "Enemy(0), ID"})}, [5]int{3, 2, 1, ticksOfB, 300}},
		{"readplayerid is not read with spriteplayerno", []cns.Controller{changeAt("ChangeAnim", "Time = 1", map[string]string{"value": "300", "spriteplayerno": "3", "readplayerid": "Enemy(0), ID"})}, [5]int{2, 3, 0, own, 300}},
		{"invalid numbers are the fighter's own", []cns.Controller{changeAt("ChangeAnim", "Time = 1", map[string]string{"value": "300", "animplayerno": "9", "spriteplayerno": "-4"})}, [5]int{2, 2, 0, own, 300}},
		{"0 is the fighter's own", []cns.Controller{changeAt("ChangeAnim", "Time = 1", map[string]string{"value": "300", "animplayerno": "0", "spriteplayerno": "0"})}, [5]int{2, 2, 0, own, 300}},
		{"a readplayerid nobody has changes nothing", []cns.Controller{changeAt("ChangeAnim", "Time = 1", map[string]string{"value": "300", "readplayerid": "999"})}, [5]int{2, 2, 0, 100, 0}},
		{"an animation the owner lacks changes nothing, its player included", []cns.Controller{
			changeAt("ChangeAnim", "Time = 1", map[string]string{"value": "300", "animplayerno": "1"}),
			changeAt("ChangeAnim", "Time = 3", map[string]string{"value": "400", "animplayerno": "3"}),
		}, [5]int{1, 2, 1, ticksOfA, 300}},
		{"a ChangeAnim without a player is back to the fighter's own", []cns.Controller{
			changeAt("ChangeAnim", "Time = 1", map[string]string{"value": "300", "animplayerno": "1"}),
			changeAt("ChangeAnim", "Time = 3", map[string]string{"value": "300"}),
		}, [5]int{2, 2, 0, own, 300}},
		{"ChangeAnim2 with readplayerid", []cns.Controller{changeAt("ChangeAnim2", "Time = 1", map[string]string{"value": "300", "readplayerid": "Enemy(0), ID"})}, [5]int{1, 2, 1, ticksOfA, 300}},
		{"ChangeAnim2 in its own states is its own", []cns.Controller{changeAt("ChangeAnim2", "Time = 1", map[string]string{"value": "300"})}, [5]int{2, 2, 0, own, 300}},
		{"ChangeAnim2 does not read animplayerno", []cns.Controller{changeAt("ChangeAnim2", "Time = 1", map[string]string{"value": "300", "animplayerno": "1"})}, [5]int{2, 2, 0, own, 300}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := enemiesOf(t, changeAnimOf(c.controllers...), otherEnemy(t))
			teamTicks(t, m, 7)
			ctx := &m.Runtimes[1].Context
			got := [5]int{ctx.Vars[1], ctx.Vars[2], ctx.Vars[3], ctx.Vars[4], ctx.Vars[5]}
			if got != c.want {
				t.Errorf("AnimPlayerNo, SpritePlayerNo, InCustomAnim, AnimLength, Anim = %v, want %v", got, c.want)
			}
		})
	}
}

// changesAnimOfA is B: its hit is set at Time = 4 and at once it gives the fighter (slot 1) the animation 300 of A, whose
// hurt box the hit reaches, where the animation 300 of the fighter's own does not.
func changesAnimOfA(target string) FighterProgram {
	change := ctrlWith("ChangeAnim", "Time = 4", map[string]string{"value": "300", "animplayerno": "1", "redirectid": target})
	enemy := timedHitProgram("Time = 4", nil, change)
	enemy.Animations = append(enemy.Animations, animation300(ticksOfB, farHurt))
	return enemy
}

// The hit boxes of the tick are those of the animation a player was given after it acted, of the player it comes from.
func TestTickTeams_AnimationGivenToAPlayerAfterItActed_IsHurtAtTheBoxesOfItsOwner(t *testing.T) {
	fighter := hurtProgram()
	fighter.Animations = []air.Animation{{Number: 0, Frames: []air.Frame{{Time: 100, Clsn2: []air.ClsnBox{farHurt}}}}, animation300(ticksOfTheOwner, farHurt)}
	m := enemiesOf(t, fighter, changesAnimOfA("Enemy(0), ID"))
	// Time = 4 is the fifth tick, the damage is taken on the sixth; a hit a tick later is taken on the seventh.
	teamTicks(t, m, 6)
	if got := m.State.Fighters[1].Health; got != 970 {
		t.Errorf("health of the fighter = %d, want 970: the hit of the tick of the change reaches the box of the animation of A, not the one of the fighter's own", got)
	}
}

// A helper that was given an animation after it acted has its boxes too, of the player it comes from.
func TestTickTeams_AnimationGivenToAHelperAfterItActed_HasTheBoxesOfItsOwner(t *testing.T) {
	fighter := hurtProgram()
	fighter.Animations = append(fighter.Animations, animation300(ticksOfTheOwner, farHurt))
	fighter.States = map[int]cns.StateDef{
		0:    standing(0, ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000"})),
		1000: standing(1000),
	}
	m := enemiesOf(t, fighter, changesAnimOfA("Enemy(0), Helper(5), ID"))
	teamTicks(t, m, 5)
	helpers := m.Runtimes[1].Helpers
	if len(helpers) != 1 {
		t.Fatalf("%d helpers, want 1", len(helpers))
	}
	if boxes := helpers[0].Frame.Clsn2; len(boxes) != 1 || boxes[0] != wideHurt {
		t.Errorf("Clsn2 of the frame of the helper = %v, want the box of A's animation, %v", boxes, wideHurt)
	}
}

// The turn of a fighter whose opponent is behind it gives it the turn animation of its own, whoever's animation it was
// showing (autoTurn, v1.0.0, char.go:6731-6745).
func TestTickTeams_AutomaticTurn_ShowsTheFightersOwnTurnAnimation(t *testing.T) {
	fighter := bodyProgram()
	fighter.Animations = append(fighter.Animations, air.Animation{Number: 5, Frames: []air.Frame{{Time: -1}}})
	fighter.States = map[int]cns.StateDef{0: standing(0,
		ctrlWith("ChangeAnim", "Time = 1", map[string]string{"value": "300", "animplayerno": "1"}),
		ctrlWith("Turn", "Time = 3", nil),
	)}
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {thrower(), at(-300, match.FacingRight)},
		1: {fighter, at(0, match.FacingLeft)},
		2: {bodyProgram(), at(-60, match.FacingRight)},
		3: {bodyProgram(), at(400, match.FacingLeft)},
	})
	teamTicks(t, m, 6)
	ctx := &m.Runtimes[1].Context
	if ctx.Anim != 5 || !ctx.AnimIsOwn() || ctx.AnimSource.Sprites != 0 || ctx.AnimCharacter.Anims != nil {
		t.Errorf("anim %d, source %+v, want the animation 5 of its own", ctx.Anim, ctx.AnimSource)
	}
}

// The size an AIR offset of a helper shows another's animation at reads its player's size.* (airOffsetFix,
// char.go:12946-12947), and a consumer reads it after the tick, when the links to the player are gone: a 640-wide
// player of size.xscale 2 with a helper of size.xscale 3 showing the animation of A, 320 wide.
func TestTickTeams_HelperShowingAnotherAnimation_KeepsItsPlayersSizeAfterTheTick(t *testing.T) {
	fighter := hurtProgram()
	fighter.Constants = wideConstants().WithSize(map[string]float64{"size.xscale": 2})
	fighter.States = map[int]cns.StateDef{
		0:    standing(0, ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000", "size.xscale": "3"})),
		50:   readsAnimation(),
		1000: standing(1000, ctrlWith("SelfState", "Time = 1", map[string]string{"value": "900", "readplayerid": "Enemy(0), ID"})),
	}
	m := enemiesOf(t, fighter, otherEnemy(t))
	teamTicks(t, m, 8)
	helpers := m.Runtimes[1].Helpers
	if len(helpers) != 1 {
		t.Fatalf("%d helpers, want 1", len(helpers))
	}
	ctx := &helpers[0].Context
	if ctx.Root != nil {
		t.Fatal("the helper still links its root after the tick")
	}
	if got := ctx.ShadowOffsetScale(); got != [2]float64{1.5, 1} {
		t.Errorf("ShadowOffsetScale = %v, want [1.5 1]: A's ratio and size 1 times the helper's 3 over its player's 2", got)
	}
}
