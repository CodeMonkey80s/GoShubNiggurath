# Research: Smashing Pods Mechanic

## Problem

Players can smash pods to stop them from spawning more monsters, but in certain
pod configurations this does not feel like there is an incentive to do so.

### Why smashing currently lacks incentive

- **Smashing destroys the held monster without a corpse.** `destroyPod` clears
  the pre-rolled monster and swaps the tile; no corpse or blood is created.
  Letting the pod spawn and killing the monster yields a corpse (`+1 AP` when
  consumed). For a `total = 1` pod, smashing trades a guaranteed future corpse
  for nothing and costs a full bump/turn.
- **Most pods are already one-shot or self-limiting.** `01-Quarters` and
  `02-BioTanks` use `total = 1`; `03-Corridor` uses `total = 2`. With
  `chance < 1` and range gating, the expected number of spawns you actually
  prevent is tiny.
- **Pod state is indistinguishable.** All `0` cells render as intact pods,
  including:
  - cells not selected by `count`,
  - pods with a `nil` trigger or inactive rules,
  - pods that have already spent their `remaining` count (the tile is not
    replaced when spent).

  Bumping a "useless" pod still costs a turn. `livePodAt` also returns spent
  pods until they are explicitly destroyed.

## Proposed adjustments

### 1. Give smashing a payoff (mechanical)

Make smashing a live pod with remaining spawns release its held monster as a
corpse on that tile (or an adjacent free tile), or grant `+1 AP` directly.
Optionally add a noise/aggro side effect so it is not strictly better than
fighting.

This flips the tradeoff: smashing becomes the fast, safe way to get biomass,
while letting it spawn is the risky way to get a corpse through combat. Only
pods with remaining spawns should pay out.

### 2. Telegraph pod state (mechanical/visual)

- Replace a pod's tile with a visibly empty/spent variant the moment
  `remaining` reaches `0`.
- Distinguish live pods from cells never chosen by `count` (for example, a
  dim/inert glyph), or only draw activated pods as live.
- Consider making bumping an already-spent/inert pod either free (no turn
  consumed) or non-interactive.

This is necessary for the player to make an informed choice instead of gambling
a turn.

### 3. Make pods recurring threats in config

For pods meant to create pressure, switch from finite one-shot spawns to
sustained suppression targets:

```toml
total = 0          # unlimited
cooldown = 6       # turns between spawns per pod
max_alive = 2      # cap concurrent monsters from the rule
chance = 1.0       # or keep lower; cooldown already paces it
```

Applied to `01-Quarters` and `02-BioTanks`, smashing now stops an ongoing stream
instead of saving one zombie. `03-Corridor` already has higher-value monsters
(Mindflyer, Caustic, Lurker), so either give it the same `total = 0` plus
cooldown treatment or raise `total` to 3–4.

### 4. Optional smash utility

If smashing should be tactically attractive even without loot:

- Have a smashed pod burst and damage/stun adjacent monsters (use the pod as a
  weapon).
- Make destroyed pods become walkable rubble, opening a shortcut or chokepoint.
- Make smashing not consume a full turn (or combine it with the move that bumps
  it).

## Recommended direction

Combine **1 + 2 + 3**:

- Smashing a live pod yields biomass/corpse (`+1 AP` equivalent).
- Spent/inactive pods are visually obvious and no longer waste turns.
- Pods use `total = 0`, cooldown, and `max_alive` to create ongoing pressure
  worth shutting down.

That gives both immediate reward (food/AP) and strategic value (stopping a
stream), regardless of pod configuration.


## Accepted design (implemented)

- Pods start empty and dim cyan; unselected, spent, and cooling-down pods are
  also dim cyan.
- Existing trigger conditions gate starting a charge. When a pod charges it
  turns light cyan, picks its monster, and waits 4 turns before spawning.
- Once charged, the 4-turn countdown continues regardless of range or line of
  sight. After spawning, the pod goes dim cyan, waits out cooldown if any, then
  can charge again.
- Smashing a charged pod kills the contained monster without blood or a corpse
  and grants +1 ability point (up to the AP cap).
- Smashing an empty dim-cyan pod is free (does not consume a turn), yields no
  AP, and prevents the pod from charging or spawning later.
- Destroyed pods are also rendered in dim cyan.
