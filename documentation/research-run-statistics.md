# Research: Run Statistics & Telemetry

## Goal

Persist a statistical record of every completed gameplay session so the game's
balance and player behaviour can be measured over time. After each run, write a
single per-run JSON file into `world/runs/` and roll its numbers into an
aggregate `world/runs/all.json`.

Every metric below already has a single, well-defined hook point in the game
code; the work is mostly plumbing a counter struct through `Game` and deciding
the file format. This document fixes the file format, lists additional metrics
worth capturing, and points at the exact instrumentation sites.

Death-cause classification is implemented and covered in
`research-death-causes.md`; it records the cause in `Game.deathCause` /
`Game.deathMonster`. This document owns recording the run outcome, all JSON
schemas, and aggregate persistence, consuming that in-memory death-cause state
when finalizing a run.

## Storage & configuration

- Directory: reuse the existing (currently empty) `world/runs/`.
- Add a config field so the path is not hard-coded:

  ```toml
  runs_path = "world/runs"
  ```

  Backed by `Config.RunsPath string `toml:"runs_path"`` in
  `internal/config/config.go`. When empty, default to `world/runs` (or disable
  persistence entirely if the field is blank — decide below).

### Filename

Use a timestamp filename — a date alone would collide when two runs happen on
the same day (the game is a short microrogue; several runs per session are
normal). The name still sorts by date:

```
runs/2026-12-17T143005.json
```

(`2006-01-02T150405` of the run's *start* wall-clock time. If sub-second
uniqueness ever matters, append the seed or a sequence suffix, but per-second
is enough for one windowed session.)

## Per-run schema — `runs/<timestamp>.json`

One file per completed run. Numbers are per-run absolute values.

```json
{
  "schema_version": 1,

  "identity": {
    "version": "v7",
    "seed": "0x3f2a1c",
    "player_name": "shub-...",
    "started_at": "2026-12-17T14:30:05Z",
    "ended_at": "2026-12-17T14:33:41Z",
    "duration_seconds": 216
  },

  "outcome": {
    "result": "win",              // "win" | "death" | "quit"
    "death_cause": "",            // "" for win; "suicide" | "monster" | "acid" | "hazard"
    "death_monster": "",          // monsters.toml name only when death_cause == "monster"
    "turns": 412,                 // lifetime turns (NOT g.turn, see below)
    "maps_visited": ["01-Quarters", "02-UTurn"],
    "final_map": "02-UTurn"
  },

  "combat": {
    "damage_dealt": 17,
    "damage_dealt_by_source": {
      "attack": 14, "frenzy_execute": 2, "teleport_kill": 1
    },
    "damage_received": 9,
    "damage_received_by_source": {
      "monster": 8, "acid": 1, "hazard": 0
    },
    "damage_received_by_monster": { "Caustic": 2, "Zombie": 6 },
    "kills_total": 16,
    "kills_by_monster": { "Zombie": 8, "Bloater": 3, "Hound": 5 },
    "executions": 2,               // frenzy executes of stunned/confused
    "monsters_spawned": 21,
    "monsters_spawned_by_type": { "Zombie": 12, "Hound": 9 },
    "max_monsters_alive": 7
  },

  "abilities": {
    "used": { "mutate": 2, "stomp": 3, "teleport": 4, "bleat": 1,
              "frenzy": 2, "regenerate": 3 },
    "ap_spent": 18,
    "ap_gained": 6,                // corpses + charged-pod smashes
    "ap_drained": 2,               // Mindflyer contact
    "stuns_applied": 9,
    "confusions_applied": 4
  },

  "economy": {
    "healed_hp": 6,
    "corpses_consumed": 4,
    "corpse_piles_consumed": 1,
    "pods_smashed_empty": 5,
    "pods_smashed_charged": 2,
    "terminals_destroyed": 1
  },

  "movement": {
    "tiles_walked": 173,
    "tiles_teleported": 12,
    "bumps": 11,                   // blocked moves / attacks that stay put
    "waits": 8                     // idle waitPlayer (no consume, no move)
  },

  "final_vitals": {
    "hp": 3, "max_hp": 5,
    "ap": 2, "max_ap": 4,
    "mutations": 3
  }
}
```

Notes:

- `outcome.turns` must be a **lifetime** counter incremented in
  `advanceTurn`, because `enterMap` resets `g.turn = 0` (`travel.go:191`).
- `outcome.result` is `"win" | "death" | "quit"` (`quit` is the death-by-quit
  case). `death_cause` comes from `Game.deathCause` in
  `research-death-causes.md`: `"suicide"` for a quit, `"monster"` / `"acid"` /
  `"hazard"` for deaths, empty for a win. `death_monster` is set only when
  `death_cause == "monster"`; it is empty for acid, hazard, suicide, and wins.
- `damage_received_by_source` mirrors the implemented `damageSource` enum
  (`monster`, `acid`, `hazard`); `damage_received_by_monster` keys on
  `attacker.def.Name` for monster-sourced hits. The finer melee/caustic/ivy
  split is not tracked by the current death-cause machinery.
- `kills_total` counts only spawned monsters removed via `killMonsterOnTurn`.
  A charged pod smash removes a *held* (never-spawned) monster in `destroyPod`
  and is tracked under `pods_smashed_charged` / `ap_gained`, not `kills`.
- Monster/ability/map names come from `monsters.toml` names and `abilityDefs`,
  so the `*_by_monster` / `used` maps are keyed by stable string IDs.

## Aggregate schema — `runs/all.json`

One file, rewritten after every run by loading the previous aggregate, adding
the new run, and writing back. It carries both the totals of every per-run
metric and the cross-run counters you listed.

```json
{
  "schema_version": 1,
  "updated_at": "2026-12-17T14:33:41Z",
  "total_runs": 42,

  "outcomes": {
    "wins": 11,
    "deaths": 24,
    "quits": 7,
    "win_rate": 0.26,
    "deaths_by_monster": { "Caustic": 6, "Zombie": 4, "Bloater": 3, "Hound": 2 },
    "deaths_by_cause": { "monster": 15, "acid": 5, "hazard": 4 },
    "deaths_by_map": { "01-Quarters": 9, "02-UTurn": 15 }
  },

  "totals": {
    "damage_dealt": 402,
    "damage_received": 318,
    "healed_hp": 121,
    "ap_spent": 355,
    "kills_total": 388,
    "kills_by_monster": { "Zombie": 210, "Hound": 87 },
    "abilities_used": { "stomp": 71, "teleport": 63, "regenerate": 49 },
    "tiles_walked": 8240,
    "corpses_consumed": 96,
    "turns": 11250,
    "duration_seconds": 6274
  },

  "averages": {
    "turns_per_run": 268,
    "duration_seconds_per_run": 149,
    "damage_dealt_per_run": 9.6,
    "damage_received_per_run": 7.6,
    "turns_per_win": 231,
    "maps_visited_per_run": 2.1
  },

  "bests": {
    "most_kills": 34,
    "fastest_win_turns": 118,
    "longest_survival_turns": 673,
    "most_damage_dealt": 61
  },

  "maps": {
    "01-Quarters": { "visits": 42, "deaths": 9 },
    "02-UTurn":    { "visits": 40, "deaths": 15 }
  },

  "last_run": {
    "seed": "0x3f2a1c",
    "result": "win",
    "ended_at": "2026-12-17T14:33:41Z"
  }
}
```

Outcome counters:

- `quits` — runs with `result == "quit"` (death cause `suicide`).
- `deaths` — runs with `result == "death"`.
- `wins` / `win_rate` — complete the win/death/quit split; `win_rate` is
  `wins / total_runs`.
- `deaths_by_monster` — `death_cause == "monster"` deaths keyed by
  `death_monster`.
- `deaths_by_cause` — non-win, non-quit deaths keyed by `death_cause`
  (`monster`, `acid`, `hazard`); suicides are counted under `quits`.
- `deaths_by_map` — deaths keyed by the run's `final_map`; it matches the
  per-map `maps[*].deaths` counters.

Every aggregate bucket is additive from the per-run numbers, so a missing
feature (e.g. a new monster) degrades gracefully to an absent key.

## Instrumentation points

Add a `runStats` struct (new file `internal/game/stats.go`) held on `Game` and
increment it at these exact sites:

| Metric | Hook | Location |
|--------|------|----------|
| damage dealt (attack) | `attackMonsterOnTurn` | `monster.go:208` |
| damage dealt (frenzy exec) | `frenzyPlayer` execute branch | `player.go:487` |
| damage dealt (teleport kill) | `teleportPlayer` | `player.go:574` |
| damage received | `attackPlayerOnTurn(hitTurn, source, attacker)` | `ai.go:590` |
| healed HP | `regeneratePlayer` | `player.go:503` |
| AP spent | `activateAbility` | `player.go:386` |
| ability used | `activateAbility` | `player.go:365` |
| kills + per-type | `killMonsterOnTurn` | `monster.go:241` |
| monsters spawned | `spawnMonster` | `monster.go:166` |
| tiles walked | `movePlayer` success branch | `player.go:658` |
| tiles teleported | `teleportPlayer` | `player.go:577` |
| bumps | `movePlayer` blocked branch | `player.go:634/637` |
| waits | `waitPlayerWithSound` (no exit) | `player.go:331` |
| corpses consumed | `consumePlayer` (`consumed`) | `player.go:515` |
| corpse pile consumed | `consumePlayer` (`count >= 2`) | `player.go:526` |
| AP gained | `consumePlayer` + `destroyPod` | `player.go:531` / `pods.go:443` |
| AP drained | `drainPlayerAbility` | `ai.go:589` |
| pods smashed | `destroyPod` | `pods.go:422` |
| terminals destroyed | `damageTerminal` | `terminals.go:87` |
| stuns applied | `stunMonster` / `stunPlayer` | `monster.go:146` / `player.go:293` |
| confusions applied | `monster.confuse` | `monster.go:136` |
| turns | `advanceTurn` (lifetime counter) | `game.go:405` |
| mutations / final vitals | snapshot at run end | — |

## When to save

- Finalize once, when the run loop exits (`Game.run` in `game.go:307`), plus
  guard against double-save. Death/win scenes keep looping until a key press,
  so writing at scene transition would duplicate.
- Only persist once `scene` has reached `scenePlaying` at least once, so
  aborted-before-start sessions (title-screen ESC) do not pollute `all.json`.
- Record the outcome once at loop exit using the in-memory death-cause state
  from `research-death-causes.md`: `sceneWin` -> `result: "win"`;
  `deathCause == "suicide"` (ESC during play) -> `result: "quit"`; any other
  death cause -> `result: "death"`. Window close while playing
  (`sdl.QuitEvent`) sets `running = false` without calling `killPlayer`, so
  `deathCause` stays empty; the finalize step must treat that as
  `result: "quit"`, `death_cause: "suicide"`.

## Atomicity & concurrency

- Per-run file: write to `runs/.tmp-<ts>` then `os.Rename` into place.
- `all.json`: read existing (tolerate missing/corrupt → start fresh), mutate,
  write to temp, rename. The process is single-instance (SDL window), but the
  read-modify-write must still be atomic so a crash never leaves a truncated
  aggregate. Log (slog) a warning on any save failure — telemetry must never
  abort a run.

## Implementation notes

- `internal/config/config.go`: add `RunsPath` and its TOML tag.
- New `internal/game/stats.go`: `runStats` struct + JSON marshalling of the two
  schemas, plus `saveRun(path)` and `updateAggregate(path)` helpers using
  `encoding/json`, `os.MkdirAll`, temp-file + rename.
- `internal/game/game.go`: add `stats runStats` and `runStarted bool` to `Game`;
  call finalize at the end of `run()`; seed `identity` from `g.seed`,
  `g.version`, `player.Name` and wall-clock times captured at `newGame`; build
  `outcome` from the in-memory state set up by `research-death-causes.md`
  (`result`, `death_cause`, `death_monster`, `turns`, `maps_visited`,
  `final_map`).
- Keep the recorder logic decoupled from SDL so the headless harness in
  `research-playtesting-headless.md` can write runs without a display; the
  config-level toggle (`runs_path` blank = disabled) also keeps unit tests free
  of disk writes unless they opt in.

## Tests to add

- JSON schema round-trips for both files (marshal → unmarshal → compare).
- A full fixture run increments each counter exactly once (attack, ability,
  consume, walk, kill-by-type).
- Aggregate: two synthetic runs produce correct totals and averages.
- Aggregate outcomes: synthetic runs produce correct `wins`, `quits`, `deaths`,
  `win_rate`, `deaths_by_monster`, `deaths_by_cause`, `deaths_by_map`; a quit
  run serializes `result: "quit"`, `death_cause: "suicide"`, and empty
  `death_monster`; a win serializes empty `death_cause` and `death_monster`.
- Missing/corrupt `all.json` is rebuilt without error.
- `runs_path` blank disables writes; a real temp dir writes both files and
  updates `all.json` in place.
