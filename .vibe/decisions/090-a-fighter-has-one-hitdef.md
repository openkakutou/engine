---
date: 2027-01-01
status: accepted
---
# A fighter has one HitDef

**Context:** backlog item 162. Ikemen GO v1.0.0 keeps one `c.hitdef` per fighter: filled where the controller runs, read by everything, changed in place by `ModifyHitDef`. The engine kept the written parameters, the filled ones, the attr, the side, the guard distance and the ReversalDef in separate fields, and armed them at the end of the turn. A change had to reach each of them, and the matches recorded for `ModifyHitDef` showed the ones it missed.

**Decision:** one value, `evaluator.HitDef`, held by `Context.HitDef`, for a HitDef and for a ReversalDef.

```mermaid
flowchart LR
  C[HitDef or ReversalDef runs] -->|read, then filled once| H[Context.HitDef]
  M[ModifyHitDef,<br/>ModifyReversalDef] -->|writes only what it names| N[a new value]
  H --> N
  N -->|replaces| H
  A[AttackDist] -->|guard distance only| N
  H --> T[triggers: HitDefAttr, HitDefVar]
  H --> L[the landing, the reversal,<br/>the priority, the guard]
  L -->|it hit| S[spent: its attrs turn negative]
  S -->|replaces| H
```

- It is set where the controller runs, not at the end of the turn. What a HitDef clears (who it has hit) is cleared there too.
- The value is replaced, never changed in place: the clones of a match share it.
- A spent HitDef keeps its attrs, negative. A spent ReversalDef so keeps its targets (`dropTargets`, char.go:10089), and no `Modify...` reaches either.
- Spent or not matters to what reads the attr only. A spent HitDef still cancels projectiles (char.go:13776-13789) and still makes the opponent guard (13450-13486). One that was reversed has lost its `hitflag` (13559).
- It is filled with the constants of the fighter that receives it, its numbers read by the one that runs the controller (bytecode.go:7972-7997).
- A part left out of a value keeps what it was in `ModifyHitDef`. In `ModifyProjectile` it becomes 0 (decision 089).
- A projectile keeps the value of decision 089: it is thrown with its own HitDef, not the fighter's.

**What changes for a character**, each as v1.0.0 does: a HitDef without a valid `attr` arms nothing and forgets the one before; a ReversalDef whose `reversal.attr` is empty reverses nothing, and hits with the `attr` it writes, if any (v1.0.0 refuses to load a character that leaves the parameter out: the engine takes it as empty); a HitDef run in a negative state in the tick a waiting state is entered is cleared by that entry (char.go:11954); a negative `hitonce` counts as 1; a ReversalDef is filled like a HitDef.

**Rejected alternative:** keeping the separate fields and carrying a list of changes to the end of the turn (tried first in this item): a trigger read in the same turn saw the old values, and each new field was one more place to forget.

**Known limit:** a projectile that touches while its owner lies down changes the owner's attr in v1.0.0 (`ltypehit`, char.go:10814, 12542-12545). The engine only refuses the hit.

**Replaces** the field `Context.HitDefIkemen` of decision 085: the version is used as the HitDef is filled. The later use named by decision 089 is done.
