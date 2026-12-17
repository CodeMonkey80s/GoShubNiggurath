# Research: Two Modes for Monster Pods

## Goal

Give the player an incentive to keep moving forward. Today each pod spawns a
limited number of monsters (`total`) and is then spent. The proposal is to let
pods operate in two modes:

1. **Mode 1 (finite burst)** — unchanged from today: the pod spawns up to
   `total` monsters under the existing trigger rules.
2. **Mode 2 (endless)** — once `total` is exhausted, a surviving pod switches
   to an infinite loop and spawns a monster from a secondary list every
   `interval_min..interval_max` turns (for example, every 5–7 turns).

Destroying a pod in either mode permanently stops it.

## Config schema

Add an optional `[pods.endless]` table to each `[[pods]]` rule. Omitting it
preserves today’s behaviour: the pod is spent when `total` runs out.

```toml
[[pods]]
count = 8
monsters = [
    { name = "Zombie", weight = 95 },
    { name = "Bloater", weight = 5 },
]
total = 1

[pods.trigger]
chance = 0.7
line_of_sight = false
range = 20

# Mode 2: once this pod has exhausted `total`, it keeps spawning forever.
[pods.endless]
monsters = [
    { name = "Zombie", weight = 90 },
    { name = "Bloater", weight = 10 },
]
interval_min = 8
interval_max = 12
max_alive = 3
```

### Fields

- `monsters`: separate weighted list for mode 2. Required when
  `[pods.endless]` is present; validated the same way as the mode-1 list
  (names resolve against `monsters.toml`, weights positive and finite).
- `interval_min` / `interval_max`: inclusive turn range between endless
  spawns. Require `interval_min >= 1`; if `interval_max` is omitted, it
  defaults to `interval_min` (fixed cadence). Reject
  `interval_max < interval_min`.
- `max_alive`: maximum monsters from this rule alive at once while spawning
  endless monsters. Required and must be at least `1`; `0`/omitted is rejected.
  Validated for existence and range in config; applies to mode-2 spawns only.
  This is the main safety valve against abandoned pods flooding the map or
  tanking performance.
- `total = 0` remains “unlimited mode 1” for backward compatibility. Reject
  `[pods.endless]` when `total = 0`, since mode 2 would be unreachable.
- Reject `[pods.endless]` when `[pods.trigger]` is omitted, since the pod would
  never enter mode 1 or reach mode 2.

## Runtime semantics

- Each pod starts in mode 1 exactly as now: pre-rolled monster from
  `monsters`, gated by `trigger`.
- When the last finite spawn happens (`remaining` reaches 0) and `endless` is
  configured:
  - switch that pod to mode 2;
  - pre-allocate the next monster from `endless.monsters`;
  - set `nextSpawnTurn = currentTurn + random(interval_min..interval_max)`,
    inclusive.
- On `nextSpawnTurn`, if the pod is still alive:
  - ignore `trigger` entirely (`chance`, `range`, `line_of_sight`, `cooldown`,
    `min_turn`, `max_turn`);
  - still respect `destroyed`, `endless.max_alive`, and “do not spawn onto the
    player or an existing monster”;
  - if blocked, keep the due turn and retry next turn;
  - after spawning, roll the next interval and allocate the next held monster.
- Destroying a pod in either mode permanently stops it and kills its held
  monster, preserving the current bump/stomp counterplay.
- Keep `rule.alive` counting both modes; `trigger.max_alive` gates mode 1 and
  `endless.max_alive` gates mode 2.

## Implementation notes

- `internal/config/map.go`: add `Endless *Endless` to `PodRule`, plus
  validation/defaults. Extract shared monster-list validation.
- `internal/game/pods.go`:
  - store resolved endless choices/weights on `spawnRule`;
  - add explicit pod mode and `nextEndlessTurn` on `livePod`;
  - make `allocate` mode-aware;
  - restructure `tickPods`: current rule-level `min_turn` / `max_turn` /
    `max_alive` early-continues must only gate mode-1 pods, not skip mode-2
    pods;
  - add a random inclusive interval helper.
- Tests to add:
  - transition after `total`;
  - interval bounds;
  - destroyed pod stays silent;
  - ignored trigger gates in mode 2;
  - `max_alive`;
  - occupied-tile retry;
  - preallocated endless monster killed on destroy;
  - config validation/defaulting;
  - real-map resolution.

## Map adjustments

Every shipped map defines both modes. `max_alive` steps down along the map
progression (5 → 4 → 3 → 2 → 2) so later maps remain dangerous without
becoming endurance fights; the final map keeps only a couple of endless
monsters alive at once.

### `world/maps/01-Quarters.toml`

Tutorial map; slow pressure, mostly Zombies:

```toml
[pods.endless]
monsters = [
    { name = "Zombie", weight = 90 },
    { name = "Bloater", weight = 10 },
]
interval_min = 8
interval_max = 12
max_alive = 5
```

### `world/maps/02-UTurn.toml`

Slightly faster and tougher:

```toml
[pods.endless]
monsters = [
    { name = "Zombie", weight = 65 },
    { name = "Bloater", weight = 25 },
    { name = "Hound", weight = 10 },
]
interval_min = 7
interval_max = 10
max_alive = 4
```

### `world/maps/03-Corridor.toml`

Mid-run pressure with specials:

```toml
[pods.endless]
monsters = [
    { name = "Bloater", weight = 50 },
    { name = "Mindflyer", weight = 20 },
    { name = "Caustic", weight = 15 },
    { name = "Lurker", weight = 15 },
]
interval_min = 6
interval_max = 9
max_alive = 3
```

### `world/maps/04-Vivarium.toml`

Tighter cap than earlier maps:

```toml
[pods.endless]
monsters = [
    { name = "Lurker", weight = 45 },
    { name = "Zombie", weight = 35 },
    { name = "Hound", weight = 20 },
]
interval_min = 5
interval_max = 8
max_alive = 2
```

### `world/maps/05-Panopticon.toml`

Final-boss map; couple of endless monsters drawn from the full roster:

```toml
[pods.endless]
monsters = [
    { name = "Bloater", weight = 25 },
    { name = "Lurker", weight = 20 },
    { name = "Hound", weight = 15 },
    { name = "Caustic", weight = 20 },
    { name = "Mindflyer", weight = 20 },
]
interval_min = 4
interval_max = 7
max_alive = 2
```

Also update the pod comment block in `01-Quarters.toml` to explain both modes,
and fix the stale `count = 3` comment in `03-Corridor.toml` (actual value is
`5`).

These intervals are starting values; lowering them raises forward pressure,
while `max_alive` is the main safety valve against off-screen accumulation.
