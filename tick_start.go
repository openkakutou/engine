package engine

import (
	"slices"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// start is the first step of a tick: who is on the field, and what every fighter reads of this tick.
func (r *tickRun) start() {
	r.listFighters()
	r.fixScreen()
	r.markStartPositions()
	r.shareTickSettings()
}

// listFighters lists the slots on the field and links their fighters.
func (r *tickRun) listFighters() {
	state, runtimes := r.state, r.runtimes
	r.live = tickWork.liveBuf[:0]
	evaluator.ResetReading()
	for i := 0; i < match.MaxPlayers; i++ {
		if state.IsPresent(i) {
			r.live = append(r.live, i)
			// The helpers handed in stay as they were, for a match played again from them.
			runtimes[i].Helpers = slices.Clone(runtimes[i].Helpers)
			runtimes[i].Context.FighterState = state.Fighters[i]
		}
	}
	linkFighters(runtimes, r.live)
}

// fixScreen sets the edges of the screen of the tick, and gives the tick's copy of the configuration the stage
// edges its match information lacks.
func (r *tickRun) fixScreen() {
	r.screen = screenEdges(r.cfg)
	if edges := &r.cfg.MatchInfo.StageEdges; edges[0] >= edges[1] && r.cfg.Bounds != nil {
		*edges = r.cfg.limits()
	}
}

// markStartPositions keeps where every fighter stands as the tick begins, for the turns: each keeps it for the others to read.
func (r *tickRun) markStartPositions() {
	runtimes := r.runtimes
	for _, i := range r.live {
		runtimes[i].Context.TickStart, runtimes[i].Context.HasTickStart = runtimes[i].Context.Position, true
	}
}

// shareTickSettings gives every fighter and helper what is the same for the tick: the screen, the camera,
// the match information, the projectiles it has and the power of its team.
func (r *tickRun) shareTickSettings() {
	state, runtimes, cfg, screen := r.state, r.runtimes, &r.cfg, r.screen
	for _, i := range r.live {
		// The screen and the camera are the same for every fighter, whichever
		// acts first: the first one reads the others with them.
		runtimes[i].Context.ScreenLeft, runtimes[i].Context.ScreenRight = screen[0], screen[1]
		runtimes[i].Context.Camera = cfg.Camera
		runtimes[i].Context.HomeSide, runtimes[i].Context.MatchNo = cfg.HomeSide, cfg.MatchNo
		runtimes[i].Context.GameMode = cfg.GameMode
		runtimes[i].Context.MatchInfo = cfg.MatchInfo
		runtimes[i].Context.Ikemen100Bugs = cfg.Ikemen100Bugs
		setRoundProgress(&runtimes[i].Context, cfg.Round)
		for h := range runtimes[i].Helpers {
			helper := &runtimes[i].Helpers[h].Context
			helper.RoundState = runtimes[i].Context.RoundState
			helper.ScreenLeft, helper.ScreenRight, helper.Camera = screen[0], screen[1], cfg.Camera
			helper.HomeSide, helper.MatchNo = cfg.HomeSide, cfg.MatchNo
			helper.GameMode = cfg.GameMode
			helper.MatchInfo = cfg.MatchInfo
			helper.Ikemen100Bugs = cfg.Ikemen100Bugs
		}
		runtimes[i].Context.ProjectileTotal = len(runtimes[i].Projectiles)
		runtimes[i].Context.ProjectileIDs = activeProjectileIDs(runtimes[i].Projectiles)
		runtimes[i].Context.NumProjectiles = len(runtimes[i].Context.ProjectileIDs)
		setTeamPlace(state, &runtimes[i], i)
		pullPower(state, &runtimes[i], &r.given[i])
	}
	sharePowerMax(state, runtimes)
}

// setTeamPlace tells the fighter of slot where it stands in its team, what
// its life max starts as and which enemy is its target, for the team and LifeMax
// triggers.
func setTeamPlace(state *match.TeamState, rt *FighterRuntime, slot int) {
	team := state.Teams[match.SideOfSlot(slot)]
	rt.Context.Team = evaluator.TeamInfo{
		PowerMax: rt.Context.Team.PowerMax, // sharePowerMax gives it
		Slot:     slot, Mode: team.Effective(), Size: team.Size, Joined: state.Joined,
		LifeShare:         state.Options.LifeShare,
		TurnsRecoveryBase: state.Options.TurnsRecoveryBase, TurnsRecoveryBonus: state.Options.TurnsRecoveryBonus,
	}
	// The round's time is the match's: a turn that sets it shares it with the others (shareRoundTimer), and a helper takes it
	// as its own turn begins.
	rt.Context.RoundTimer = state.RoundTimer
	rt.Context.PauseTime, rt.Context.SuperTime = state.PauseTime, state.SuperTime
	rt.Context.PauseTrigger = pauseTrigger(state, rt)
	if rt.Context.LifeMax == 0 && state.LifeMax[slot] > 0 {
		// The life max the round starts with is given once: Context.LifeMax is the fighter's from then on, whatever a
		// ModifyPlayer makes of it. A match without teams tells none: a fighter keeps the one its host gave it.
		rt.Context.LifeMax = state.LifeMax[slot]
	}
	rt.Context.Standby = state.IsStandby(slot)
	rt.Context.Team.MemberNo = state.MemberNo[slot]
	rt.Context.Team.Leader = state.Leader[match.SideOfSlot(slot)]
}

// pauseTrigger is the PauseTime trigger, Ikemen GO's pauseTimeTrigger
// (char.go:6278-6286): the super pause, else the pause, the fighter is held by,
// the longer of the two.
func pauseTrigger(state *match.TeamState, rt *FighterRuntime) int {
	held := 0
	if state.SuperTime > 0 && rt.SuperMoveTime == 0 {
		held = state.SuperTime
	}
	if state.PauseTime > 0 && rt.PauseMoveTime == 0 && held < state.PauseTime {
		held = state.PauseTime
	}
	return held
}
