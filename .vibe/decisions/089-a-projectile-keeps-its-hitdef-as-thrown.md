---
date: 2027-01-01
status: accepted
---
# A projectile keeps its HitDef as it was thrown

**Context:** backlog item 159. The engine kept the parameters a projectile's HitDef writes, and read them again at each landing. A `ModifyProjectile` that wrote one value so moved every value that depends on it. Ikemen GO v1.0.0 fills what is left out once, at the throw (`finalizeParams`, char.go:831-1010, called at bytecode.go:8333), and `modifyProjectile.Run` (bytecode.go:8433-9560) writes only what it names.

**Decision:** reading and filling are two steps, as in v1.0.0. One function reads the written parameters and serves both the throw and the change; another fills what is left out, at the throw only.

```mermaid
flowchart LR
  W[HitDef as written] -->|read| P[HitDefParams]
  P -->|fill what is left out,<br/>version and constants of the thrower| T[HitDef as thrown,<br/>kept by the projectile]
  M[ModifyProjectile] -->|read, what it names only| C[a changed copy]
  T --> C
  C --> H[the hit]
  T --> H
```

- The value a projectile points to is replaced, never changed in place: copies of a projectile share it.
- The map of written parameters stays the source of what the resolved HitDef has no field for: damage as written, sparks, sounds, priority, side, guard distance, and the letters of `guardflag` that `ProjVar` reads.
- A part left out of a value becomes 0 in a `ModifyProjectile` (`guard.pausetime = 3` gives 3, 0), but for `ground.velocity`, whose parts are parameters of their own. Parameters `modifyProjectile.Run` has no case for are ignored, `palfx.` among them.
- The default phase of `fall.envshake` is chosen as the shake runs, from the frequency it has then (bytecode.go:11115-11127).
- An ordinary HitDef and a ReversalDef go through the same two steps; what they give did not change (60,000 generated HitDefs compared).

**Rejected alternative:** fixing one family of values when the projectile is changed (the guard times alone, tried in item 151): about twenty-five values follow the same rule, and each would need its own exception.

**Later use:** `modifyHitDef.Run` (bytecode.go:8366-8383) does not fill again either, and there a part left out keeps what it was.
