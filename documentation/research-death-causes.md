# Research: Death Causes

## Goal

Track why a run ends in memory on `Game`, distinguishing suicide (ESC during
play), monster kills, acid, and hazards. This document owns only the
classification and attribution of death causes. Persistence, per-run JSON,
aggregate `all.json` counters, and run-result recording are owned by
`research-run-statistics.md`, which is implemented after this work.

## Death cause taxonomy

`killPlayer` (`internal/game/ai.go:604`) is shared by the ESC quit and real
death, and `attackPlayerOnTurn` does not know what hit the player. Classify
every player death with a cause:

| cause     | trigger                                           | attribution  |
|-----------|---------------------------------------------------|--------------|
| `suicide` | ESC during play (`scene.go:169`)                  | —            |
| `monster` | generic melee `ai.go:156` (Zombie/Bloater/Slough) | monster name |
| `monster` | Hound melee `hound.go:69`                         | Hound        |
| `monster` | Lurker melee `ai.go:322`                          | Lurker       |
| `monster` | Caustic shot `ai.go:503`                          | Caustic      |
| `monster` | Red Ivy shot `ivy.go:126`                         | Ivy (Red)    |
| `acid`    | acid pool contact `acid.go:49`                    | —            |
| `hazard`  | barrier bump `player.go:656/665`                  | —            |

ESC on the title screen is not a run end and records no cause. The `win`
outcome is not a death cause and is handled by `research-run-statistics.md`.

Refactor: give `attackPlayer`/`attackPlayerOnTurn` an optional source (an
`attacker *monster` or a `damageSource` enum) and set the death cause before
`killPlayer`. Generic melee, Hound, Lurker, Caustic, and Red Ivy pass the
attacking monster/name; acid and barrier damage pass the `acid`/`hazard`
source.

Attribution rule: a **Bloater counts as the killer only when it directly kills
the player** (melee: `deathCause = "monster"`, `deathMonster = "Bloater"`).
Damage from its acid pool is `deathCause = "acid"` with no monster. Acid pools
store only an expiry turn (`map[pos]int`), so we never infer the Bloater that
left the pool.

## In-memory state

Track the cause on `Game` alongside the run state:

- `deathCause`: `"" | "suicide" | "monster" | "acid" | "hazard"`
- `deathMonster`: `monsters.toml` name only when `deathCause == "monster"`,
  otherwise empty.

Reset both when a new run starts. No JSON or file output is written in this
phase; `research-run-statistics.md` reads these fields when finalizing a run.

## Kill and quit paths

- ESC during play routes through `scene.go:169` -> `killPlayer`. `killPlayer`
  sets `deathCause = "suicide"` only when no cause was already set; it must not
  overwrite a `monster`, `acid`, or `hazard` cause set by
  `attackPlayerOnTurn`.
- Reaching 0 HP through `attackPlayerOnTurn` sets `"monster"`, `"acid"`, or
  `"hazard"` before calling `killPlayer`.
- Title-screen ESC exits without recording a cause or a run.
- Win/final-exit handling (`travel.go:153`) belongs to
  `research-run-statistics.md`.

## Instrumentation

| Metric                     | Hook                          | Location                |
|----------------------------|-------------------------------|-------------------------|
| death cause + attacker     | `attackPlayerOnTurn` (source) | `ai.go:572`             |
| suicide cause              | ESC -> `killPlayer`           | `scene.go:169` / `ai.go:604` |
| Hound melee source         | `actHoundHunt`                | `hound.go:69`           |
| Lurker melee source        | `actLurker`                   | `ai.go:322`             |
| Caustic shot source        | `causticFire`                 | `ai.go:503`             |
| Red Ivy shot source        | `ivyFire`                     | `ivy.go:126`            |
| acid source                | `triggerAcid`                 | `acid.go:49`            |
| hazard source              | barrier bump                  | `player.go:656/665`     |

## Implementation notes

- `internal/game/ai.go`: thread a damage source (an `attacker *monster` or a
  `damageSource` enum) into `attackPlayer`/`attackPlayerOnTurn`; set
  `deathCause`/`deathMonster` there before `killPlayer`.
- `internal/game/hound.go`: pass the Hound as attacker on its melee call.
- `scene.go` ESC path: mark the cause `suicide`; `killPlayer` must preserve an
  already-set cause.
- Acid pools store only an expiry turn (`map[pos]int`), so acid deaths are
  `acid` with no monster; never infer the Bloater that left the pool.
- Do not add JSON schemas, persistence, or aggregate counters in this phase.

## Tests to add

- Death-cause classification: ESC -> `suicide`; generic melee -> `monster` +
  monster name; Hound melee -> `monster` + `Hound`; Lurker -> `monster` +
  `Lurker`; Caustic shot -> `monster` + `Caustic`; Red Ivy -> `monster` +
  `Ivy (Red)`; acid -> `acid`; barrier -> `hazard`.
- Bloater direct melee kill -> `deathMonster = "Bloater"`; Bloater acid kill ->
  `deathCause = "acid"`, empty `deathMonster`.
- Shared `killPlayer` path preserves a pre-set `monster`/`acid`/`hazard` cause
  and defaults to `suicide` only for the ESC path.
