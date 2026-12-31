# Module: engine/physics
**Role:** Ikemen GO's `posUpdate` for one fighter and one tick: position += velocity, then gravity subtracted from the vertical velocity (`Move`, what `Tick` runs). `Step` and `StepIn` also clamp the horizontal position to the stage's boundaries; `Tick` makes that clamp itself (`holdInside`, `camera.go`), since `ScreenBound`'s `stagebound` lifts it, see `.vibe/decisions/063`. No ground stop: the landing (state 52) is `Tick`'s. See `.vibe/decisions/029`. Player push, which also moves fighters and clamps them to the same bounds, is `Tick`'s (`push.go`, decision 031).
**Files:** `physics/physics.go`
**Exports:** `Step(f match.FighterState, bounds *stage.StageBoundaries, gravity float64) (match.FighterState, error)`, `StepIn` (a space of its own), `Move(f match.FighterState, gravity, push float64) match.FighterState`, `CheckBounds`
**Depends on:** `modules/match.md`, `github.com/openkakutou/stage` (external, tagged module — `StageBoundaries`)
